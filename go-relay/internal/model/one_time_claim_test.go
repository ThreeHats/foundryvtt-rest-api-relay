package model

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"
)

// claimConcurrently starts n goroutines on a shared gate and runs fn in each.
func claimConcurrently(n int, fn func() error) []error {
	start := make(chan struct{})
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			errs[i] = fn()
		}(i)
	}
	close(start)
	wg.Wait()
	return errs
}

// assertOneWinner requires that exactly one claim succeeded and every other
// claim returned ErrStateConflict.
func assertOneWinner(t *testing.T, errs []error) {
	t.Helper()
	winners, conflicts := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			winners++
		case errors.Is(err, ErrStateConflict):
			conflicts++
		default:
			t.Fatalf("unexpected claim error: %v", err)
		}
	}
	if winners != 1 || conflicts != len(errs)-1 {
		t.Fatalf("winners = %d, conflicts = %d, want exactly one winner", winners, conflicts)
	}
}

func runOneTimeClaimSuite(t *testing.T, dbType string) {
	db := openMigratedTestDB(t, dbType)
	// Production gives SQLite one connection. Postgres keeps its pool, thus
	// the claim UPDATEs of two goroutines run on two connections.
	if dbType == "sqlite" {
		db.SetMaxOpenConns(1)
	}
	ctx := context.Background()
	future := NewSQLiteTime(time.Now().Add(10 * time.Minute))

	t.Run("pairing code is claimed once", func(t *testing.T) {
		store := &SQLPairingCodeStore{DB: db, DBType: dbType}
		pc := &PairingCode{UserID: 1, Code: "CLAIMME1", ExpiresAt: future}
		if err := store.Create(ctx, pc); err != nil {
			t.Fatalf("create: %v", err)
		}
		assertOneWinner(t, claimConcurrently(2, func() error {
			return store.MarkUsed(ctx, pc.ID)
		}))
		if err := store.MarkUsed(ctx, pc.ID); !errors.Is(err, ErrStateConflict) {
			t.Errorf("second claim: got %v, want ErrStateConflict", err)
		}
	})

	t.Run("key request is exchanged once and the secret is wiped", func(t *testing.T) {
		store := &SQLKeyRequestStore{DB: db, DBType: dbType}
		req := &KeyRequest{
			Code: "KRCODE01", AppName: "app", RequestedScopes: "read",
			Status: KeyRequestStatusPending, ExpiresAt: future,
		}
		if err := store.Create(ctx, req); err != nil {
			t.Fatalf("create: %v", err)
		}
		if err := store.UpdateStatus(ctx, req.ID, KeyRequestStatusPending, KeyRequestStatusApproved, map[string]any{
			"approvedKeyId":      1,
			"encryptedApiKey":    "ct",
			"encryptedApiKeyIv":  "iv",
			"encryptedApiKeyTag": "tag",
		}); err != nil {
			t.Fatalf("approve: %v", err)
		}
		// A second approval of the same request must conflict.
		if err := store.UpdateStatus(ctx, req.ID, KeyRequestStatusPending, KeyRequestStatusApproved, nil); !errors.Is(err, ErrStateConflict) {
			t.Errorf("re-approve: got %v, want ErrStateConflict", err)
		}
		wipe := func() map[string]any {
			return map[string]any{"encryptedApiKey": nil, "encryptedApiKeyIv": nil, "encryptedApiKeyTag": nil}
		}
		assertOneWinner(t, claimConcurrently(2, func() error {
			return store.UpdateStatus(ctx, req.ID, KeyRequestStatusApproved, KeyRequestStatusExchanged, wipe())
		}))
		got, err := store.FindByCode(ctx, req.Code)
		if err != nil || got == nil {
			t.Fatalf("reload: %v", err)
		}
		if got.Status != KeyRequestStatusExchanged {
			t.Errorf("status = %q, want %q", got.Status, KeyRequestStatusExchanged)
		}
		if got.EncryptedApiKey.Valid || got.EncryptedApiKeyIv.Valid || got.EncryptedApiKeyTag.Valid {
			t.Error("the claim did not wipe the encrypted key columns")
		}
	})

	t.Run("pair request approve and exchange are one-time", func(t *testing.T) {
		store := &SQLPairRequestStore{DB: db, DBType: dbType}
		req := &PairRequest{Code: "PRCODE01", WorldID: "w", Status: PairRequestStatusPending, ExpiresAt: future}
		if err := store.Create(ctx, req); err != nil {
			t.Fatalf("create: %v", err)
		}
		if err := store.SetApproved(ctx, req.ID, "PAIRCODE", 1); err != nil {
			t.Fatalf("approve: %v", err)
		}
		if err := store.SetApproved(ctx, req.ID, "PAIRCOD2", 1); !errors.Is(err, ErrStateConflict) {
			t.Errorf("re-approve: got %v, want ErrStateConflict", err)
		}
		assertOneWinner(t, claimConcurrently(2, func() error {
			return store.SetStatus(ctx, req.ID, PairRequestStatusApproved, PairRequestStatusExchanged)
		}))
		if err := store.SetStatus(ctx, req.ID, PairRequestStatusPending, PairRequestStatusDenied); !errors.Is(err, ErrStateConflict) {
			t.Errorf("deny after exchange: got %v, want ErrStateConflict", err)
		}
	})
}

func TestOneTimeClaims_SQLite(t *testing.T) { runOneTimeClaimSuite(t, "sqlite") }

func TestOneTimeClaims_Postgres(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres dialect check")
	}
	runOneTimeClaimSuite(t, "postgres")
}
