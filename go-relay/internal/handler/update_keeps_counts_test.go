package handler

import (
	"context"
	"testing"
)

// TestUpdateDoesNotWriteBackOldRequestCounts: an edit reads the row, changes
// one field and writes the row. Requests counted between the read and the
// write must stay counted, or the monthly limit is reached late.
func TestUpdateDoesNotWriteBackOldRequestCounts(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	key, _ := seedScopedKey(t, db, user)

	// Both rows are read here, before the requests arrive.
	staleUser, err := db.UserStore().FindByID(ctx, user.ID)
	if err != nil || staleUser == nil {
		t.Fatalf("find user: %v", err)
	}
	staleKey, err := db.ApiKeyStore().FindByID(ctx, key.ID)
	if err != nil || staleKey == nil {
		t.Fatalf("find key: %v", err)
	}

	if err := db.UserStore().IncrementRequestsBy(ctx, user.ID, 40); err != nil {
		t.Fatalf("count account requests: %v", err)
	}
	if err := db.ApiKeyStore().IncrementMonthlyRequestsBy(ctx, key.ID, 40); err != nil {
		t.Fatalf("count key requests: %v", err)
	}

	staleUser.Disabled = true
	if err := db.UserStore().Update(ctx, staleUser); err != nil {
		t.Fatalf("update user: %v", err)
	}
	staleKey.Name = "a new name"
	if err := db.ApiKeyStore().Update(ctx, staleKey); err != nil {
		t.Fatalf("update key: %v", err)
	}

	gotUser, err := db.UserStore().FindByID(ctx, user.ID)
	if err != nil || gotUser == nil {
		t.Fatalf("find user: %v", err)
	}
	if !gotUser.Disabled {
		t.Error("the user update did not write its own field")
	}
	if gotUser.RequestsThisMonth != 40 || gotUser.RequestsToday != 40 {
		t.Errorf("account counts after an edit = %d this month, %d today, want 40 and 40",
			gotUser.RequestsThisMonth, gotUser.RequestsToday)
	}
	gotKey, err := db.ApiKeyStore().FindByID(ctx, key.ID)
	if err != nil || gotKey == nil {
		t.Fatalf("find key: %v", err)
	}
	if gotKey.Name != "a new name" {
		t.Error("the key update did not write its own field")
	}
	if gotKey.RequestsThisMonth != 40 {
		t.Errorf("key count after an edit = %d, want 40", gotKey.RequestsThisMonth)
	}
}
