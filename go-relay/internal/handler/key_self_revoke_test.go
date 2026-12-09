package handler

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// TestKeySelfRevoke deletes a key with its own header. After the call the key
// gets 401, its SSE stream is closed, and its webhook is gone. The stream and
// the webhook of a second key on the same account stay.
func TestKeySelfRevoke(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	other, otherPlaintext := seedScopedKey(t, db, user)

	seedHook := func(keyID int64) *model.Webhook {
		wh := &model.Webhook{UserID: user.ID, URL: "https://example.com/hook", Secret: "s", Enabled: true}
		wh.SetEvents([]string{model.WebhookEventRoll})
		wh.ApiKeyID = sql.NullInt64{Int64: keyID, Valid: true}
		if err := db.WebhookStore().Create(ctx, wh); err != nil {
			t.Fatalf("create webhook: %v", err)
		}
		return wh
	}
	hook := seedHook(key.ID)
	otherHook := seedHook(other.ID)

	sseMgr := helpers.NewSSEManager()
	prev := ws.CloseSSEForScopedKey
	ws.CloseSSEForScopedKey = sseMgr.CloseForScopedKey
	t.Cleanup(func() { ws.CloseSSEForScopedKey = prev })
	streamCtx, cancelStream := context.WithCancel(ctx)
	defer cancelStream()
	otherCtx, cancelOther := context.WithCancel(ctx)
	defer cancelOther()
	sseMgr.RegisterSSECancel("fvtt_a", key.ID, cancelStream)
	sseMgr.RegisterSSECancel("fvtt_a", other.ID, cancelOther)

	usage := 0
	count := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			usage++
			next.ServeHTTP(w, r)
		})
	}
	router := chi.NewRouter()
	RegisterAPIRoutes(router,
		ws.NewClientManager(nil, "key-self-revoke"),
		ws.NewPendingRequests(),
		nil, db, sseMgr, nil, nil, nil, nil,
		appmw.AuthMiddleware(db, nil), count,
	)
	call := func(method, apiKey string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/key", nil)
		req.Header.Set("x-api-key", apiKey)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// Fill the auth cache, so the test proves the delete clears it.
	if rec := call(http.MethodGet, plaintext); rec.Code != http.StatusOK {
		t.Fatalf("GET /key before the delete: %d %s", rec.Code, rec.Body.String())
	}

	rec := call(http.MethodDelete, plaintext)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /key: %d %s", rec.Code, rec.Body.String())
	}
	if usage != 0 {
		t.Errorf("usage middleware ran %d times, want 0", usage)
	}

	if rec := call(http.MethodGet, plaintext); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /key after the delete: %d, want 401", rec.Code)
	}
	if rec := call(http.MethodDelete, plaintext); rec.Code != http.StatusUnauthorized {
		t.Errorf("second DELETE /key: %d, want 401", rec.Code)
	}
	if gone, err := db.ApiKeyStore().FindByID(ctx, key.ID); err != nil || gone != nil {
		t.Errorf("the key is still in the database: %v", err)
	}
	if streamCtx.Err() == nil {
		t.Error("the SSE stream of the deleted key is still open")
	}
	if gone, _ := db.WebhookStore().FindByID(ctx, hook.ID); gone != nil {
		t.Error("the webhook of the deleted key is still in the database")
	}

	if rec := call(http.MethodGet, otherPlaintext); rec.Code != http.StatusOK {
		t.Errorf("the other key: %d, want 200", rec.Code)
	}
	if otherCtx.Err() != nil {
		t.Error("the SSE stream of the other key was closed")
	}
	if kept, err := db.WebhookStore().FindByID(ctx, otherHook.ID); err != nil || kept == nil {
		t.Errorf("the webhook of the other key was deleted: %v", err)
	}
}
