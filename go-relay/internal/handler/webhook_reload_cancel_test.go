package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/go-chi/chi/v5"
)

// leaveBeforeReloadStore ends the request just before the dispatcher reads the
// rows for its needs cache. That read comes after the write of the handler.
type leaveBeforeReloadStore struct {
	model.WebhookStore
	leave func()
}

func (s *leaveBeforeReloadStore) FindEnabledByUser(ctx context.Context, userID int64) ([]*model.Webhook, error) {
	if s.leave != nil {
		s.leave()
	}
	return s.WebhookStore.FindEnabledByUser(ctx, userID)
}

// TestWebhookWriteReloadsTheNeedsAfterTheCallerLeaves: the caller closes the
// connection after the handler wrote the row. The needs cache must still get
// the new state, because nothing reloads it later.
func TestWebhookWriteReloadsTheNeedsAfterTheCallerLeaves(t *testing.T) {
	key := &helpers.ScopedKeyInfo{ID: 1, KeyPrefix: "keyA0000", Scopes: webhookKeyScopes}
	cfg := &config.Config{WebhookURLAllowlist: urlguard.ParseAllowlist("*"), CredentialsEncryptionKey: testEncryptionKey}

	cases := []struct {
		name string
		// seed tells if the account has one roll webhook before the call.
		seed   bool
		method string
		body   string
		// channel must be needed (or not needed) after the call.
		channel string
		needed  bool
	}{
		{"create", false, http.MethodPost, `{"url":"https://example.com/hook","events":["chat"]}`, "chat-events", true},
		{"change events", true, http.MethodPatch, `{"events":["chat"]}`, "chat-events", true},
		{"delete", true, http.MethodDelete, ``, "roll-events", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newWebhookTestDB(t)
			path := "/webhooks"
			if c.seed {
				wh := seedWebhook(t, db, key.ID, "https://example.com/hook")
				path += "/" + strconv.FormatInt(wh.ID, 10)
			}
			store := &leaveBeforeReloadStore{WebhookStore: db.WebhookStore()}
			disp := service.NewWebhookDispatcher(store, db.UserStore(), db.ApiKeyStore(), cfg.WebhookURLAllowlist, "")
			appCtx, stop := context.WithCancel(context.Background())
			defer stop()
			disp.Start(appCtx)

			reqCtx, leave := context.WithCancel(context.WithValue(context.Background(), helpers.RequestContextKey,
				&helpers.RequestContext{User: &model.User{ID: webhookOwnerUserID}, ScopedKey: key}))
			defer leave()
			store.leave = leave

			var h http.Handler
			switch c.method {
			case http.MethodPost:
				h = webhookCreateHandler(db, cfg, disp)
			case http.MethodPatch:
				h = webhookUpdateHandler(db, cfg, disp)
			default:
				h = webhookDeleteHandler(db, disp)
			}
			router := chi.NewRouter()
			router.Method(c.method, "/webhooks", h)
			router.Method(c.method, "/webhooks/{webhookId}", h)
			router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(c.method, path, strings.NewReader(c.body)).WithContext(reqCtx))

			if reqCtx.Err() == nil {
				t.Fatal("the dispatcher did not read the rows: the test did not end the request")
			}
			if got := disp.NeedsChannel(webhookOwnerUserID, c.channel); got != c.needed {
				t.Errorf("NeedsChannel(%q) = %v after the call, want %v: the cache has the old state", c.channel, got, c.needed)
			}
		})
	}
}
