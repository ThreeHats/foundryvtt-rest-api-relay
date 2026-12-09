package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func TestLastUsedThrottleAllowsOneWritePerMinute(t *testing.T) {
	th := &lastUsedThrottle{seen: make(map[int64]time.Time)}
	if !th.due(1) {
		t.Fatal("the first use must be due")
	}
	if th.due(1) {
		t.Fatal("a second use within the minute must not be due")
	}
	if !th.due(2) {
		t.Fatal("another row must have its own window")
	}
	th.seen[1] = time.Now().Add(-2 * time.Minute)
	if !th.due(1) {
		t.Fatal("a use after the minute must be due")
	}
}

func TestTrackAPIUsageWritesTheAccountLastUsedTime(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SQLITE_PATH", filepath.Join(dir, "last-used.db"))
	db, err := database.New(&config.Config{DBType: "sqlite", DataDir: dir})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	ctx := context.Background()
	masterKey, err := model.GenerateAPIKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	user := &model.User{
		Email:              "last-used-" + masterKey[:8] + "@example.com",
		Password:           "not-a-real-hash",
		APIKey:             masterKey,
		SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		EmailVerified:      true,
	}
	if err := db.UserStore().Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	key := &model.ApiKey{UserID: user.ID, Name: "last used", Scopes: model.ScopeWorldInfo, Enabled: true}
	if err := db.ApiKeyStore().Create(ctx, key); err != nil {
		t.Fatalf("create key: %v", err)
	}

	rc := &helpers.RequestContext{User: user, ScopedKey: &helpers.ScopedKeyInfo{ID: key.ID}}
	r := httptest.NewRequest(http.MethodGet, "/world-info", nil)
	r = r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc))
	TrackAPIUsage(0, db)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(httptest.NewRecorder(), r)

	deadline := time.Now().Add(3 * time.Second)
	for {
		got, err := db.UserStore().FindByID(ctx, user.ID)
		if err != nil {
			t.Fatalf("find user: %v", err)
		}
		if got.LastUsedAt != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("lastUsedAt of the account is still empty after an API call")
		}
		time.Sleep(20 * time.Millisecond)
	}
}
