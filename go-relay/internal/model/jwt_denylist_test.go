package model

// Tests for the blanket admin-session denial. A stolen admin cookie mints a new
// jti on every sliding refresh, thus a denial keyed on one token leaves the
// stolen chain alive. The blanket row denies every session that began at or
// before it, and lets a later login through.

import (
	"context"
	"os"
	"testing"
	"time"
)

func runBlanketDenialSuite(t *testing.T, dbType string) {
	store := &SQLJWTDenylistStore{DB: openMigratedTestDB(t, dbType), DBType: dbType}
	ctx := context.Background()
	key := AdminBlanketDenyKey("42")

	if entry, err := store.FindEntry(ctx, key); err != nil || entry != nil {
		t.Fatalf("an account with no denial reports one: %v %v", entry, err)
	}

	if err := store.DenyAll(ctx, key, time.Now().Add(72*time.Hour)); err != nil {
		t.Fatalf("first denial: %v", err)
	}
	first, err := store.FindEntry(ctx, key)
	if err != nil || first == nil {
		t.Fatalf("the denial did not come back: %v %v", first, err)
	}
	if !first.CreatedAt.Valid {
		t.Fatal("createdAt did not survive the round trip; the epoch check would let every session through")
	}
	if drift := time.Since(first.CreatedAt.Time); drift < -time.Minute || drift > time.Minute {
		t.Fatalf("createdAt is %v away from now; the epoch is unusable", drift)
	}

	// A second revoke must move the mark, not fail on the UNIQUE index.
	time.Sleep(1100 * time.Millisecond)
	if err := store.DenyAll(ctx, key, time.Now().Add(72*time.Hour)); err != nil {
		t.Fatalf("second denial: %v", err)
	}
	second, err := store.FindEntry(ctx, key)
	if err != nil || second == nil {
		t.Fatalf("the second denial did not come back: %v %v", second, err)
	}
	if !second.CreatedAt.Time.After(first.CreatedAt.Time) {
		t.Fatalf("the mark did not move: %v then %v", first.CreatedAt.Time, second.CreatedAt.Time)
	}
	if second.ID != first.ID {
		t.Fatalf("the second denial made a new row (%d then %d); one key must hold one row", first.ID, second.ID)
	}

	// The blanket key must not answer a jti lookup, and the reverse.
	if denied, err := store.IsDenied(ctx, "a-session-id"); err != nil || denied {
		t.Fatalf("a jti that was never denied reports denied: %v %v", denied, err)
	}
	if entry, err := store.FindEntry(ctx, AdminBlanketDenyKey("43")); err != nil || entry != nil {
		t.Fatalf("the denial of account 42 reached account 43: %v %v", entry, err)
	}
}

func TestBlanketAdminDenial_SQLite(t *testing.T) {
	runBlanketDenialSuite(t, "sqlite")
}

func TestBlanketAdminDenial_Postgres(t *testing.T) {
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres dialect check")
	}
	runBlanketDenialSuite(t, "postgres")
}
