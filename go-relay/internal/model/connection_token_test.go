package model

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
)

// runConnectionTokenDeleteSuite proves that Delete is owner-scoped. Token ids
// are sequential integers, so without the owner predicate any account could
// revoke another account's token and disconnect their live world.
func runConnectionTokenDeleteSuite(t *testing.T, dbType string) {
	db := openMigratedTestDB(t, dbType)
	store := &SQLConnectionTokenStore{DB: db, DBType: dbType}
	ctx := context.Background()

	const ownerID, attackerID = int64(41), int64(42)
	victim := &ConnectionToken{UserID: ownerID, TokenHash: "hash-victim", Name: "victim world"}
	if err := store.Create(ctx, victim); err != nil {
		t.Fatalf("create victim token: %v", err)
	}

	// Another account must not delete this token, and must not learn that it
	// exists: the answer is the same one a missing id gets.
	err := store.Delete(ctx, victim.ID, attackerID)
	if !errors.Is(err, ErrConnectionTokenNotFound) {
		t.Fatalf("delete by another user = %v, want ErrConnectionTokenNotFound", err)
	}
	missing := store.Delete(ctx, victim.ID+1000, attackerID)
	if !errors.Is(missing, ErrConnectionTokenNotFound) {
		t.Fatalf("delete of a missing id = %v, want ErrConnectionTokenNotFound", missing)
	}

	survivor, err := store.FindByID(ctx, victim.ID)
	if err != nil || survivor == nil {
		t.Fatalf("the token was deleted by another account: %v", err)
	}

	// The owner deletes it.
	if err := store.Delete(ctx, victim.ID, ownerID); err != nil {
		t.Fatalf("owner delete: %v", err)
	}
	gone, err := store.FindByID(ctx, victim.ID)
	if err != nil || gone != nil {
		t.Fatalf("token still present after the owner deleted it: %v", err)
	}
}

func TestConnectionTokenDeleteOwnership_SQLite(t *testing.T) {
	runConnectionTokenDeleteSuite(t, "sqlite")
}

func TestConnectionTokenDeleteOwnership_Postgres(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres dialect check")
	}
	runConnectionTokenDeleteSuite(t, "postgres")
}

// TestConnectionTokenDeleteConcurrent runs the owner and another account at the
// same time. Exactly one delete may report success, and it must be the owner's.
func TestConnectionTokenDeleteConcurrent(t *testing.T) {
	db := openMigratedTestDB(t, "sqlite")
	// Production limits SQLite to one writer; without that the two goroutines
	// below race for the write lock and one gets SQLITE_BUSY.
	db.SetMaxOpenConns(1)
	store := &SQLConnectionTokenStore{DB: db, DBType: "sqlite"}
	ctx := context.Background()

	const ownerID, attackerID = int64(7), int64(8)
	token := &ConnectionToken{UserID: ownerID, TokenHash: "hash-race", Name: "race"}
	if err := store.Create(ctx, token); err != nil {
		t.Fatalf("create: %v", err)
	}

	var wg sync.WaitGroup
	results := make([]error, 2)
	callers := []int64{attackerID, ownerID}
	wg.Add(len(callers))
	for i, caller := range callers {
		go func(i int, caller int64) {
			defer wg.Done()
			results[i] = store.Delete(ctx, token.ID, caller)
		}(i, caller)
	}
	wg.Wait()

	if !errors.Is(results[0], ErrConnectionTokenNotFound) {
		t.Errorf("the other account's delete = %v, want ErrConnectionTokenNotFound", results[0])
	}
	if results[1] != nil {
		t.Errorf("the owner's delete = %v, want success", results[1])
	}
}

// runConnectionTokenBindSuite proves the connect path can bind an unbound token
// once, and never re-point a bound one. A token that keeps no clientId lets any
// world of the account claim any id, and the cross-world tunnel reads its whole
// authorization from that id.
func runConnectionTokenBindSuite(t *testing.T, dbType string) {
	db := openMigratedTestDB(t, dbType)
	store := &SQLConnectionTokenStore{DB: db, DBType: dbType}
	ctx := context.Background()

	headless := &ConnectionToken{UserID: 1, TokenHash: "hash-unbound", Name: "headless"}
	if err := store.Create(ctx, headless); err != nil {
		t.Fatalf("create unbound token: %v", err)
	}

	bound, err := store.BindClientID(ctx, headless.ID, "fvtt_first")
	if err != nil || !bound {
		t.Fatalf("first bind = %v %v, want true", bound, err)
	}
	got, err := store.FindByID(ctx, headless.ID)
	if err != nil || got == nil || got.ClientID != "fvtt_first" {
		t.Fatalf("clientId = %v (%v), want fvtt_first", got, err)
	}

	// The second world must not take the id of the first.
	rebound, err := store.BindClientID(ctx, headless.ID, "fvtt_second")
	if err != nil {
		t.Fatalf("second bind: %v", err)
	}
	if rebound {
		t.Fatal("a bound token was re-pointed at another client")
	}
	after, err := store.FindByID(ctx, headless.ID)
	if err != nil || after == nil || after.ClientID != "fvtt_first" {
		t.Fatalf("clientId = %v (%v) after the second bind, want fvtt_first", after, err)
	}
}

func TestConnectionTokenBindClientID_SQLite(t *testing.T) {
	runConnectionTokenBindSuite(t, "sqlite")
}

func TestConnectionTokenBindClientID_Postgres(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres dialect check")
	}
	runConnectionTokenBindSuite(t, "postgres")
}
