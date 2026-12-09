package handler

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// seedKeyWithWebhook makes a scoped key and one webhook that the key owns.
func seedKeyWithWebhook(t *testing.T, db *database.DB, user *model.User) (*model.ApiKey, *model.Webhook) {
	t.Helper()
	key, _ := seedScopedKey(t, db, user)
	wh := &model.Webhook{UserID: user.ID, URL: "https://example.com/hook", Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	wh.ApiKeyID = sql.NullInt64{Int64: key.ID, Valid: true}
	if err := db.WebhookStore().Create(context.Background(), wh); err != nil {
		t.Fatalf("create webhook: %v", err)
	}
	return key, wh
}

// cancelAtTheAuthEviction gives a context that ends when a handler publishes
// the auth eviction, which each key delete does just after the row is gone.
func cancelAtTheAuthEviction(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	appmw.SetAuthInvalidationPublisher(func(int64, string) { cancel() })
	t.Cleanup(func() { appmw.SetAuthInvalidationPublisher(nil); cancel() })
	return ctx
}

func checkKeyAndWebhookAreGone(t *testing.T, db *database.DB, key *model.ApiKey, wh *model.Webhook) {
	t.Helper()
	ctx := context.Background()
	if got, _ := db.ApiKeyStore().FindByID(ctx, key.ID); got != nil {
		t.Fatal("the key row stays")
	}
	if got, _ := db.WebhookStore().FindByID(ctx, wh.ID); got != nil {
		t.Error("the webhook of the deleted key stays")
	}
}

// TestDashboardKeyDeleteCleansUpAfterTheCallerLeaves: the browser closes the
// connection just after the key row is deleted. The webhooks of the key must
// still go, because no key can delete them later.
func TestDashboardKeyDeleteCleansUpAfterTheCallerLeaves(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	key, wh := seedKeyWithWebhook(t, db, user)
	router := approveRouter(t, db)

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/auth/api-keys/%d", key.ID), nil).
		WithContext(cancelAtTheAuthEviction(t))
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(httptest.NewRecorder(), req)

	checkKeyAndWebhookAreGone(t, db, key, wh)
}

func TestAdminKeyDeleteCleansUpAfterTheCallerLeaves(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key, wh := seedKeyWithWebhook(t, db, user)

	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/%d", key.ID), nil).
		WithContext(cancelAtTheAuthEviction(t))
	AdminKeysRouter(db).ServeHTTP(httptest.NewRecorder(), req)

	checkKeyAndWebhookAreGone(t, db, key, wh)
}
