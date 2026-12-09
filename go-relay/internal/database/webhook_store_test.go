package database

import (
	"context"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestWebhookAutoDisableCounter drives the consecutive-failure bookkeeping on
// a real (SQLite) store: failures accumulate, success resets, and the webhook
// is auto-disabled exactly when the threshold is reached.
func TestWebhookAutoDisableCounter(t *testing.T) {
	db := newSQLiteTestDB(t)
	migrateTwice(t, db)
	ctx := context.Background()

	if err := db.CreateAdminUser("webhook-store@migtest.local", "AdminMigTest1!"); err != nil {
		t.Fatalf("CreateAdminUser: %v", err)
	}
	user, err := db.UserStore().FindByEmail(ctx, "webhook-store@migtest.local")
	if err != nil || user == nil {
		t.Fatalf("FindByEmail: %v", err)
	}

	store := db.WebhookStore()
	wh := &model.Webhook{
		UserID:  user.ID,
		URL:     "https://example.com/hook",
		Events:  "roll",
		Secret:  "s3cret",
		Enabled: true,
	}
	if err := store.Create(ctx, wh); err != nil {
		t.Fatalf("Create: %v", err)
	}

	const threshold = 10

	// 9 failures: counter climbs, webhook stays enabled.
	for i := 1; i <= threshold-1; i++ {
		disabled, err := store.RecordFailure(ctx, wh.ID, 500, "boom", threshold)
		if err != nil {
			t.Fatalf("RecordFailure #%d: %v", i, err)
		}
		if disabled {
			t.Fatalf("webhook disabled early at failure #%d", i)
		}
	}
	got, _ := store.FindByID(ctx, wh.ID)
	if got.ConsecutiveFailures != threshold-1 || !got.Enabled {
		t.Fatalf("after %d failures: failures=%d enabled=%v", threshold-1, got.ConsecutiveFailures, got.Enabled)
	}
	if !got.LastError.Valid || got.LastError.String != "boom" {
		t.Errorf("lastError not recorded: %+v", got.LastError)
	}
	if !got.LastStatus.Valid || got.LastStatus.Int64 != 500 {
		t.Errorf("lastStatus not recorded: %+v", got.LastStatus)
	}

	// A success resets the counter and clears the error.
	if err := store.RecordSuccess(ctx, wh.ID, 204); err != nil {
		t.Fatalf("RecordSuccess: %v", err)
	}
	got, _ = store.FindByID(ctx, wh.ID)
	if got.ConsecutiveFailures != 0 || got.LastError.Valid || got.LastStatus.Int64 != 204 {
		t.Fatalf("after success: failures=%d lastError=%+v lastStatus=%+v", got.ConsecutiveFailures, got.LastError, got.LastStatus)
	}

	// threshold consecutive failures auto-disable, exactly on the last one.
	for i := 1; i <= threshold; i++ {
		disabled, err := store.RecordFailure(ctx, wh.ID, 0, "connection refused", threshold)
		if err != nil {
			t.Fatalf("RecordFailure #%d: %v", i, err)
		}
		if disabled != (i == threshold) {
			t.Fatalf("failure #%d: disabled=%v", i, disabled)
		}
	}
	got, _ = store.FindByID(ctx, wh.ID)
	if got.Enabled {
		t.Fatal("webhook still enabled after reaching the threshold")
	}
	if got.ConsecutiveFailures != threshold {
		t.Fatalf("failures=%d, want %d", got.ConsecutiveFailures, threshold)
	}
	// A status of 0 (request never completed) stays NULL.
	if got.LastStatus.Valid {
		t.Errorf("lastStatus should be NULL for transport failures, got %+v", got.LastStatus)
	}

	// Already-disabled webhooks are excluded from the enabled queries.
	enabled, err := store.FindEnabledByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("FindEnabledByUser: %v", err)
	}
	if len(enabled) != 0 {
		t.Fatalf("disabled webhook returned by FindEnabledByUser: %d", len(enabled))
	}
	all, err := store.FindAllEnabled(ctx)
	if err != nil {
		t.Fatalf("FindAllEnabled: %v", err)
	}
	if len(all) != 0 {
		t.Fatalf("disabled webhook returned by FindAllEnabled: %d", len(all))
	}
}
