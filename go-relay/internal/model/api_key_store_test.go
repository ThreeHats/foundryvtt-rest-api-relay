package model

import (
	"context"
	"os"
	"testing"
)

func runApiKeyStoreSuite(t *testing.T, dbType string) {
	db := openMigratedTestDB(t, dbType)
	store := &SQLApiKeyStore{DB: db, DBType: dbType}
	ctx := context.Background()

	k1 := &ApiKey{UserID: 1, Name: "first", Scopes: "read", Enabled: true}
	if err := store.Create(ctx, k1); err != nil {
		t.Fatalf("create: %v", err)
	}
	plaintext := k1.Key
	if plaintext == "" {
		t.Fatal("Create did not generate a plaintext key")
	}
	if k1.KeyPrefix != plaintext[:8] {
		t.Errorf("KeyPrefix = %q, want %q", k1.KeyPrefix, plaintext[:8])
	}

	var stored struct {
		Key       string `db:"key"`
		KeyHash   string `db:"keyHash"`
		KeyPrefix string `db:"keyPrefix"`
	}
	rowQuery := `SELECT key, "keyHash", "keyPrefix" FROM "ApiKeys" WHERE id = $1`
	if err := db.GetContext(ctx, &stored, rowQuery, k1.ID); err != nil {
		t.Fatalf("read row: %v", err)
	}
	if stored.Key == plaintext {
		t.Error("plaintext key was persisted in the key column")
	}
	if stored.KeyHash != HashAPIKey(plaintext) {
		t.Error("stored keyHash does not match the plaintext hash")
	}
	if stored.KeyPrefix != plaintext[:8] {
		t.Errorf("stored keyPrefix = %q, want %q", stored.KeyPrefix, plaintext[:8])
	}
	if !IsKeyPlaceholder(stored.Key) {
		t.Errorf("key column = %q, want a placeholder", stored.Key)
	}
	if stored.Key == stored.KeyHash {
		t.Error("the key column holds a copy of the hash")
	}

	// The stored hash must not work as a credential. Anyone who reads the
	// database gets it, so it must not authenticate as the key it stands for.
	if hijacked, err := store.FindByKey(ctx, stored.KeyHash); err != nil || hijacked != nil {
		t.Errorf("the stored hash authenticated: key=%v err=%v", hijacked, err)
	}
	// Same for the placeholder in the legacy key column.
	if hijacked, err := store.FindByKey(ctx, stored.Key); err != nil || hijacked != nil {
		t.Errorf("the key column placeholder authenticated: key=%v err=%v", hijacked, err)
	}
	// An empty key must never match a row whose hash column is empty.
	db.MustExec(`INSERT INTO "ApiKeys" ("userId", key, "keyHash", name, scopes, "requestsThisMonth") VALUES (9, 'blank-hash-row', '', 'blank', 'read', 0)`)
	if hijacked, err := store.FindByKey(ctx, ""); err != nil || hijacked != nil {
		t.Errorf("an empty key authenticated: key=%v err=%v", hijacked, err)
	}

	// A second key must not collide with the first on the UNIQUE key column.
	k2 := &ApiKey{UserID: 1, Name: "second", Scopes: "read", Enabled: true}
	if err := store.Create(ctx, k2); err != nil {
		t.Fatalf("second create: %v", err)
	}

	// FindByKey looks up by hash and restores the plaintext in memory.
	found, err := store.FindByKey(ctx, plaintext)
	if err != nil || found == nil {
		t.Fatalf("FindByKey: %v", err)
	}
	if found.ID != k1.ID {
		t.Errorf("FindByKey id = %d, want %d", found.ID, k1.ID)
	}
	if found.Key != plaintext {
		t.Errorf("FindByKey did not restore the plaintext: %q", found.Key)
	}

	// Legacy row: plaintext in the key column, no hash. FindByKey matches on
	// the hash column alone, so this row does not authenticate until the
	// startup backfill gives it a hash (backfillAPIKeyHashes). The plaintext
	// column must never be a lookup path: that is what let the stored hash
	// stand in for the key.
	legacyKey := "legacyplaintextkey1234567890abcdef"
	db.MustExec(`INSERT INTO "ApiKeys" ("userId", key, name, scopes, "requestsThisMonth") VALUES (2, $1, 'legacy', 'read', 0)`, legacyKey)
	if legacy, err := store.FindByKey(ctx, legacyKey); err != nil || legacy != nil {
		t.Errorf("a plaintext-only row authenticated: key=%v err=%v", legacy, err)
	}
	// With the hash in place the same key works.
	db.MustExec(`UPDATE "ApiKeys" SET "keyHash" = $1 WHERE key = $2`, HashAPIKey(legacyKey), legacyKey)
	legacy, err := store.FindByKey(ctx, legacyKey)
	if err != nil || legacy == nil {
		t.Fatalf("legacy FindByKey after backfill: %v", err)
	}
	if legacy.Key != legacyKey {
		t.Errorf("legacy FindByKey did not restore the plaintext: %q", legacy.Key)
	}

	// RegenerateKey stores the new hash and prefix, not the new plaintext.
	newKey, err := store.RegenerateKey(ctx, k1.ID)
	if err != nil {
		t.Fatalf("regenerate: %v", err)
	}
	if err := db.GetContext(ctx, &stored, rowQuery, k1.ID); err != nil {
		t.Fatalf("read regenerated row: %v", err)
	}
	if stored.Key == newKey {
		t.Error("regenerated plaintext key was persisted in the key column")
	}
	if !IsKeyPlaceholder(stored.Key) || stored.Key == stored.KeyHash {
		t.Errorf("regenerated key column = %q, want a placeholder", stored.Key)
	}
	if hijacked, err := store.FindByKey(ctx, stored.KeyHash); err != nil || hijacked != nil {
		t.Errorf("the regenerated hash authenticated: key=%v err=%v", hijacked, err)
	}
	if stored.KeyHash != HashAPIKey(newKey) {
		t.Error("regenerated keyHash does not match the new plaintext hash")
	}
	if stored.KeyPrefix != newKey[:8] {
		t.Errorf("regenerated keyPrefix = %q, want %q", stored.KeyPrefix, newKey[:8])
	}

	// IncrementMonthlyRequestsBy adds exactly n in one statement, and it keeps
	// the bookkeeping columns that the monthly reset cron reads.
	if err := store.IncrementMonthlyRequests(ctx, k2.ID); err != nil {
		t.Fatalf("increment: %v", err)
	}
	if err := store.IncrementMonthlyRequestsBy(ctx, k2.ID, 7); err != nil {
		t.Fatalf("increment by 7: %v", err)
	}
	for _, n := range []int{0, -4} {
		if err := store.IncrementMonthlyRequestsBy(ctx, k2.ID, n); err != nil {
			t.Fatalf("increment by %d: %v", n, err)
		}
	}
	var counted struct {
		Requests      int         `db:"requestsThisMonth"`
		LastResetDate *SQLiteTime `db:"lastResetDate"`
	}
	if err := db.GetContext(ctx, &counted,
		`SELECT "requestsThisMonth", "lastResetDate" FROM "ApiKeys" WHERE id = $1`, k2.ID); err != nil {
		t.Fatalf("read counters: %v", err)
	}
	if counted.Requests != 8 {
		t.Errorf("requestsThisMonth = %d, want 8", counted.Requests)
	}
	if counted.LastResetDate == nil || !counted.LastResetDate.Valid {
		t.Error("IncrementMonthlyRequestsBy did not set lastResetDate")
	}
}

func TestApiKeyStoreKeyAtRest_SQLite(t *testing.T) { runApiKeyStoreSuite(t, "sqlite") }

func TestApiKeyStoreKeyAtRest_Postgres(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres dialect check")
	}
	runApiKeyStoreSuite(t, "postgres")
}
