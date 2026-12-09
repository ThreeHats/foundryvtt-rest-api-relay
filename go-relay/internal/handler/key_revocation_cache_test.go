package handler

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// newRevocationTestDB opens a migrated SQLite database in a temp directory.
func newRevocationTestDB(t *testing.T) *database.DB {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("SQLITE_PATH", filepath.Join(dir, "revocation.db"))
	db, err := database.New(&config.Config{DBType: "sqlite", DataDir: dir})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// seedUser creates a verified account and returns it.
func seedUser(t *testing.T, db *database.DB) *model.User {
	t.Helper()
	masterKey, err := model.GenerateAPIKey()
	if err != nil {
		t.Fatalf("generate master key: %v", err)
	}
	user := &model.User{
		Email:              "revoke-" + masterKey[:8] + "@example.com",
		Password:           "not-a-real-hash",
		APIKey:             masterKey,
		SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		EmailVerified:      true,
	}
	if err := db.UserStore().Create(context.Background(), user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

// seedScopedKey creates one scoped API key and returns it with its plaintext.
func seedScopedKey(t *testing.T, db *database.DB, user *model.User) (*model.ApiKey, string) {
	t.Helper()
	key := &model.ApiKey{
		UserID:  user.ID,
		Name:    "revocation test",
		Scopes:  model.ScopeWorldInfo,
		Enabled: true,
	}
	if err := db.ApiKeyStore().Create(context.Background(), key); err != nil {
		t.Fatalf("create scoped key: %v", err)
	}
	return key, key.Key
}

// seedSession creates a dashboard session and returns its bearer token.
func seedSession(t *testing.T, db *database.DB, user *model.User) string {
	t.Helper()
	raw, hash, err := model.GenerateSessionToken()
	if err != nil {
		t.Fatalf("generate session token: %v", err)
	}
	session := &model.Session{
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: model.NewSQLiteTime(time.Now().Add(time.Hour)),
	}
	if err := db.SessionStore().Create(context.Background(), session); err != nil {
		t.Fatalf("create session: %v", err)
	}
	return raw
}

// authStatus sends one request through the real auth middleware and reports the
// status code. A 200 means the key authenticated, from the database or from the
// auth cache.
func authStatus(t *testing.T, db *database.DB, plaintext string) int {
	t.Helper()
	handler := appmw.AuthMiddleware(db, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/world-info", nil)
	req.Header.Set("x-api-key", plaintext)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code
}

// authRouter mounts the dashboard routes at /auth.
func authRouter(t *testing.T, db *database.DB) chi.Router {
	t.Helper()
	router := chi.NewRouter()
	router.Mount("/auth", AuthRouter(db, &config.Config{}, nil))
	return router
}

// sessionRequest runs one request against the router with a bearer session.
func sessionRequest(router chi.Router, method, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// TestAdminKeyRevokeClearsAuthCache proves that a revoked key stops working at
// once. The auth cache holds a key for its TTL, so a delete that skips the
// cache leaves the revoked key in service for up to a minute.
func TestAdminKeyRevokeClearsAuthCache(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)

	if code := authStatus(t, db, plaintext); code != http.StatusOK {
		t.Fatalf("the new key did not authenticate: status %d", code)
	}

	router := chi.NewRouter()
	router.Mount("/admin/api/keys", AdminKeysRouter(db))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete,
		"/admin/api/keys/"+strconv.FormatInt(key.ID, 10), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("revoke returned %d: %s", rec.Code, rec.Body.String())
	}

	if code := authStatus(t, db, plaintext); code == http.StatusOK {
		t.Error("the revoked key still authenticates: the auth cache was not cleared")
	}
}

// TestUserKeyDeleteClearsAuthCache is the same check for the dashboard route
// that a key's own owner uses.
func TestUserKeyDeleteClearsAuthCache(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	token := seedSession(t, db, user)

	if code := authStatus(t, db, plaintext); code != http.StatusOK {
		t.Fatalf("the new key did not authenticate: status %d", code)
	}

	rec := sessionRequest(authRouter(t, db), http.MethodDelete,
		"/auth/api-keys/"+strconv.FormatInt(key.ID, 10), token)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete returned %d: %s", rec.Code, rec.Body.String())
	}

	if code := authStatus(t, db, plaintext); code == http.StatusOK {
		t.Error("the deleted key still authenticates: the auth cache was not cleared")
	}
}

// TestConnectionTokenDeleteIsOwnerOnly drives the dashboard route. Token ids
// are sequential integers, so without an ownership check any account could
// revoke another account's token and disconnect their live world.
func TestConnectionTokenDeleteIsOwnerOnly(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	owner := seedUser(t, db)
	other := seedUser(t, db)
	ownerToken := seedSession(t, db, owner)
	otherToken := seedSession(t, db, other)

	token := &model.ConnectionToken{
		UserID:    owner.ID,
		TokenHash: model.HashAPIKey("connection-token-plaintext"),
		Name:      "owner world",
		ClientID:  "client-owner",
	}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create connection token: %v", err)
	}

	router := authRouter(t, db)
	path := "/auth/connection-tokens/" + strconv.FormatInt(token.ID, 10)

	rec := sessionRequest(router, http.MethodDelete, path, otherToken)
	if rec.Code != http.StatusNotFound {
		t.Errorf("another account's delete returned %d, want 404: %s", rec.Code, rec.Body.String())
	}
	survivor, err := db.ConnectionTokenStore().FindByID(ctx, token.ID)
	if err != nil || survivor == nil {
		t.Fatalf("another account deleted the token: %v", err)
	}

	rec = sessionRequest(router, http.MethodDelete, path, ownerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("the owner's delete returned %d: %s", rec.Code, rec.Body.String())
	}
	gone, err := db.ConnectionTokenStore().FindByID(ctx, token.ID)
	if err != nil || gone != nil {
		t.Fatalf("the token survived the owner's delete: %v", err)
	}
}

// TestAdminUserDeleteClearsAuthCache proves that deleting an account stops its
// scoped keys at once. An operator deletes an account during an incident, so a
// key that keeps working for the life of a cache entry defeats the response.
func TestAdminUserDeleteClearsAuthCache(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	_, plaintext := seedScopedKey(t, db, user)

	if code := authStatus(t, db, plaintext); code != http.StatusOK {
		t.Fatalf("the new key did not authenticate: status %d", code)
	}

	router := chi.NewRouter()
	router.Mount("/admin/api/users", AdminUsersRouter(db, &config.Config{}, nil))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete,
		"/admin/api/users/"+strconv.FormatInt(user.ID, 10), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("delete returned %d: %s", rec.Code, rec.Body.String())
	}

	if code := authStatus(t, db, plaintext); code == http.StatusOK {
		t.Error("a key of the deleted account still authenticates: the auth cache was not cleared")
	}
}

// TestAdminUserDeleteCleansUpLikeSelfDelete: an admin delete removes the
// connection tokens and the webhooks of the account, and ends the streams of
// its keys, as a delete by the owner does.
func TestAdminUserDeleteCleansUpLikeSelfDelete(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	key, _ := seedScopedKey(t, db, user)

	token := &model.ConnectionToken{UserID: user.ID, TokenHash: model.HashAPIKey("admin-delete-token"), Name: "w", ClientID: "c-admin-delete"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	wh := &model.Webhook{UserID: user.ID, URL: "https://example.com/hook", Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	wh.ApiKeyID = sql.NullInt64{Int64: key.ID, Valid: true}
	if err := db.WebhookStore().Create(ctx, wh); err != nil {
		t.Fatalf("create webhook: %v", err)
	}

	sseMgr := helpers.NewSSEManager()
	prev := ws.CloseSSEForScopedKey
	ws.CloseSSEForScopedKey = sseMgr.CloseForScopedKey
	t.Cleanup(func() { ws.CloseSSEForScopedKey = prev })
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	sseMgr.RegisterSSECancel("c-admin-delete", key.ID, cancel)

	router := chi.NewRouter()
	router.Mount("/admin/api/users", AdminUsersRouter(db, &config.Config{}, nil))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/admin/api/users/"+strconv.FormatInt(user.ID, 10), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("delete returned %d: %s", rec.Code, rec.Body.String())
	}

	if got, _ := db.ConnectionTokenStore().FindByID(ctx, token.ID); got != nil {
		t.Error("the connection token survived the admin delete")
	}
	if got, _ := db.WebhookStore().FindByID(ctx, wh.ID); got != nil {
		t.Error("the webhook survived the admin delete")
	}
	if streamCtx.Err() == nil {
		t.Error("the stream of a key of the deleted account is still open")
	}
	if got, _ := db.UserStore().FindByID(ctx, user.ID); got != nil {
		t.Error("the user survived the admin delete")
	}
}
