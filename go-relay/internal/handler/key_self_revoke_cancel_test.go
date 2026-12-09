package handler

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestKeySelfRevokeCleansUpAfterTheCallerLeaves: the caller closes the
// connection just after the key row is deleted. The webhooks of the key must
// still go, because no key can delete them later.
func TestKeySelfRevokeCleansUpAfterTheCallerLeaves(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	wh := &model.Webhook{UserID: user.ID, URL: "https://example.com/hook", Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	wh.ApiKeyID = sql.NullInt64{Int64: key.ID, Valid: true}
	if err := db.WebhookStore().Create(ctx, wh); err != nil {
		t.Fatalf("create webhook: %v", err)
	}

	// The handler publishes the auth eviction after it deletes the key row and
	// before it deletes the webhooks. The request context ends at that point.
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	appmw.SetAuthInvalidationPublisher(func(int64, string) { cancel() })
	t.Cleanup(func() { appmw.SetAuthInvalidationPublisher(nil) })

	req := httptest.NewRequest(http.MethodDelete, "/key", nil).WithContext(reqCtx)
	req.Header.Set("x-api-key", plaintext)
	appmw.AuthMiddleware(db, nil)(keySelfRevokeHandler(db)).ServeHTTP(httptest.NewRecorder(), req)

	if got, _ := db.ApiKeyStore().FindByID(ctx, key.ID); got != nil {
		t.Fatal("the key row stays")
	}
	if got, _ := db.WebhookStore().FindByID(ctx, wh.ID); got != nil {
		t.Error("the webhook of the deleted key stays")
	}
}
