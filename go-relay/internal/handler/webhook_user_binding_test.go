package handler

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
)

// A webhook delivers GM-level events, thus a key that is bound to a Foundry
// user must not create one, and must not hold webhooks:manage at all.

func TestUserBoundKeyCannotCreateOrChangeWebhooks(t *testing.T) {
	cases := map[string]*helpers.ScopedKeyInfo{
		"one user":        {ID: 3, KeyPrefix: "bound000", ScopedUserID: "Xb3kP9qL2mN8vR1t"},
		"user per client": {ID: 3, KeyPrefix: "bound000", ScopedUserIDs: map[string]string{"foundry-x": "Xb3kP9qL2mN8vR1t"}},
	}
	for name, key := range cases {
		t.Run(name, func(t *testing.T) {
			db := newWebhookTestDB(t)
			wh := seedWebhook(t, db, 3, "https://example.com/hook")
			h := webhookRouter(t, db, key)
			path := "/webhooks/" + strconv.FormatInt(wh.ID, 10)

			rec := doWebhookRequest(t, h, http.MethodPost, "/webhooks",
				`{"url":"https://example.com/new","events":["roll"]}`)
			if rec.Code != http.StatusForbidden {
				t.Fatalf("create = %d, want 403: %s", rec.Code, rec.Body.String())
			}
			for _, body := range []string{`{"enabled":true}`, `{"url":"https://example.com/moved"}`} {
				if rec := doWebhookRequest(t, h, http.MethodPatch, path, body); rec.Code != http.StatusForbidden {
					t.Fatalf("PATCH %s = %d, want 403: %s", body, rec.Code, rec.Body.String())
				}
			}
			stored, _ := db.WebhookStore().FindByID(context.Background(), wh.ID)
			if stored.URL != "https://example.com/hook" {
				t.Fatalf("URL = %q, the refused PATCH changed it", stored.URL)
			}

			if rec := doWebhookRequest(t, h, http.MethodDelete, path, ""); rec.Code != http.StatusOK {
				t.Fatalf("DELETE = %d, want 200: %s", rec.Code, rec.Body.String())
			}
		})
	}
}

// jsonSessionRequest runs one request with a JSON body and a bearer session.
func jsonSessionRequest(router chi.Router, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestKeyCreateRefusesWebhooksScopeWithUserBinding(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)

	refused := []string{
		`{"name":"bound","scopes":["webhooks:manage","events:subscribe"],"scopedUserId":"Xb3kP9qL2mN8vR1t"}`,
		`{"name":"bound","scopes":["webhooks:manage"],"scopedUserIds":{"foundry-x":"Xb3kP9qL2mN8vR1t"}}`,
	}
	for _, body := range refused {
		rec := jsonSessionRequest(router, http.MethodPost, "/auth/api-keys", token, body)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "webhooks:manage") {
			t.Errorf("create %s = %d, want 400 for webhooks:manage: %s", body, rec.Code, rec.Body.String())
		}
	}
	keys, _ := db.ApiKeyStore().FindAllByUser(context.Background(), user.ID)
	if len(keys) != 0 {
		t.Fatalf("a refused create stored %d key(s)", len(keys))
	}

	allowed := []string{
		`{"name":"gm","scopes":["webhooks:manage","events:subscribe"]}`,
		`{"name":"player","scopes":["entity:read"],"scopedUserId":"Xb3kP9qL2mN8vR1t"}`,
	}
	for _, body := range allowed {
		if rec := jsonSessionRequest(router, http.MethodPost, "/auth/api-keys", token, body); rec.Code != http.StatusCreated {
			t.Errorf("create %s = %d, want 201: %s", body, rec.Code, rec.Body.String())
		}
	}
}

// TestKeyEditChecksTheStateAfterThePatch covers both orders: a binding added
// to a key with webhooks:manage, and webhooks:manage added to a bound key.
func TestKeyEditChecksTheStateAfterThePatch(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	ctx := context.Background()

	gmKey := &model.ApiKey{UserID: user.ID, Name: "gm", Scopes: "webhooks:manage,events:subscribe", Enabled: true}
	boundKey := &model.ApiKey{UserID: user.ID, Name: "player", Scopes: "entity:read", Enabled: true,
		ScopedUserID: sql.NullString{String: "Xb3kP9qL2mN8vR1t", Valid: true}}
	for _, k := range []*model.ApiKey{gmKey, boundKey} {
		if err := db.ApiKeyStore().Create(ctx, k); err != nil {
			t.Fatalf("create key: %v", err)
		}
	}

	cases := []struct {
		key  *model.ApiKey
		body string
		want int
	}{
		{gmKey, `{"scopedUserIds":{"foundry-x":"Xb3kP9qL2mN8vR1t"}}`, http.StatusBadRequest},
		{gmKey, `{"scopedUserId":"Xb3kP9qL2mN8vR1t"}`, http.StatusBadRequest},
		{boundKey, `{"scopes":["entity:read","webhooks:manage"]}`, http.StatusBadRequest},
		{boundKey, `{"scopes":["webhooks:manage"],"scopedUserId":null}`, http.StatusOK},
	}
	for _, c := range cases {
		path := "/auth/api-keys/" + strconv.FormatInt(c.key.ID, 10)
		if rec := jsonSessionRequest(router, http.MethodPatch, path, token, c.body); rec.Code != c.want {
			t.Errorf("PATCH %s on %q = %d, want %d: %s", c.body, c.key.Name, rec.Code, c.want, rec.Body.String())
		}
	}

	stored, _ := db.ApiKeyStore().FindByID(ctx, gmKey.ID)
	if stored.IsUserBound() {
		t.Error("a refused PATCH stored the user binding")
	}
}

func TestAdminKeyEditRefusesWebhooksScopeOnBoundKey(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key := &model.ApiKey{UserID: user.ID, Name: "player", Scopes: "entity:read", Enabled: true,
		ScopedUserIDs: sql.NullString{String: `{"foundry-x":"Xb3kP9qL2mN8vR1t"}`, Valid: true}}
	if err := db.ApiKeyStore().Create(context.Background(), key); err != nil {
		t.Fatalf("create key: %v", err)
	}

	router := chi.NewRouter()
	router.Mount("/admin/api/keys", AdminKeysRouter(db))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/admin/api/keys/"+strconv.FormatInt(key.ID, 10),
		strings.NewReader(`{"scopes":["entity:read","webhooks:manage"]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("admin PATCH = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	stored, _ := db.ApiKeyStore().FindByID(context.Background(), key.ID)
	if model.HasScope(stored.GetScopes(), model.ScopeWebhooksManage) {
		t.Error("the refused admin PATCH stored webhooks:manage")
	}
}

// A key from before the rule can hold both webhooks:manage and a binding. The
// owner and the admin must still be able to disable it. Enabling it again goes
// through the same check.

func seedLegacyBoundWebhookKey(t *testing.T, db *database.DB, userID int64) *model.ApiKey {
	t.Helper()
	key := &model.ApiKey{UserID: userID, Name: "legacy", Scopes: "webhooks:manage,events:subscribe", Enabled: true,
		ScopedUserID: sql.NullString{String: "Xb3kP9qL2mN8vR1t", Valid: true}}
	if err := db.ApiKeyStore().Create(context.Background(), key); err != nil {
		t.Fatalf("create key: %v", err)
	}
	return key
}

func TestKeyEditCanDisableLegacyBoundWebhookKey(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	key := seedLegacyBoundWebhookKey(t, db, user.ID)
	path := "/auth/api-keys/" + strconv.FormatInt(key.ID, 10)

	if rec := jsonSessionRequest(router, http.MethodPatch, path, token, `{"enabled":false}`); rec.Code != http.StatusOK {
		t.Fatalf("PATCH enabled=false = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	stored, _ := db.ApiKeyStore().FindByID(context.Background(), key.ID)
	if stored.Enabled {
		t.Fatal("the key is still enabled after the PATCH")
	}

	if rec := jsonSessionRequest(router, http.MethodPatch, path, token, `{"enabled":true}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("PATCH enabled=true = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	stored, _ = db.ApiKeyStore().FindByID(context.Background(), key.ID)
	if stored.Enabled {
		t.Error("the refused PATCH enabled the key")
	}
}

func TestAdminKeyEditCanDisableLegacyBoundWebhookKey(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key := seedLegacyBoundWebhookKey(t, db, user.ID)
	router := chi.NewRouter()
	router.Mount("/admin/api/keys", AdminKeysRouter(db))
	path := "/admin/api/keys/" + strconv.FormatInt(key.ID, 10)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, path, strings.NewReader(`{"enabled":false}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("admin PATCH enabled=false = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	stored, _ := db.ApiKeyStore().FindByID(context.Background(), key.ID)
	if stored.Enabled {
		t.Fatal("the key is still enabled after the admin PATCH")
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, path, strings.NewReader(`{"enabled":true}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("admin PATCH enabled=true = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	stored, _ = db.ApiKeyStore().FindByID(context.Background(), key.ID)
	if stored.Enabled {
		t.Error("the refused admin PATCH enabled the key")
	}
}
