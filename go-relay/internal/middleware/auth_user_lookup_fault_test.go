package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/jmoiron/sqlx"
)

// A database fault in the account lookup is a server fault. A 401 tells the
// caller that a good key is bad, and it ends each SSE stream of the key.
func TestAuthAnswers500WhenTheAccountLookupFails(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SQLITE_PATH", filepath.Join(dir, "lookup-fault.db"))
	db, err := database.New(&config.Config{DBType: "sqlite", DataDir: dir})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	ctx := context.Background()
	accountKey, err := model.GenerateAPIKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	user := &model.User{
		Email:              "lookup-fault-" + accountKey[:8] + "@example.com",
		Password:           "not-a-real-hash",
		APIKey:             accountKey,
		SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		EmailVerified:      true,
	}
	if err := db.UserStore().Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	key := &model.ApiKey{UserID: user.ID, Name: "lookup fault", Scopes: model.ScopeWorldInfo, Enabled: true}
	if err := db.ApiKeyStore().Create(ctx, key); err != nil {
		t.Fatalf("create key: %v", err)
	}
	rawKey := key.Key

	call := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/world-info", nil)
		r.Header.Set("x-api-key", rawKey)
		w := httptest.NewRecorder()
		AuthMiddleware(db, ws.NewClientManager(nil, "test-instance"))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})).ServeHTTP(w, r)
		return w
	}

	// The key row reads correctly, and the read of the Users table fails.
	if err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
		_, err := tx.ExecContext(ctx, "ALTER TABLE Users RENAME TO UsersAway")
		return err
	}); err != nil {
		t.Fatalf("rename Users: %v", err)
	}
	if w := call(); w.Code != http.StatusInternalServerError {
		t.Fatalf("status with a failed account lookup = %d, want 500 (body=%s)", w.Code, w.Body.String())
	}
}
