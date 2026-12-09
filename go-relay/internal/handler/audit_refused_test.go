package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// auditRows collects the rows that the routes give to the audit recorder.
type auditRows struct {
	mu   sync.Mutex
	rows []*model.ApiAuditLog
}

func (a *auditRows) record(e *model.ApiAuditLog) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.rows = append(a.rows, e)
}

func (a *auditRows) withStatus(status int) []*model.ApiAuditLog {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []*model.ApiAuditLog
	for _, e := range a.rows {
		if e.Status == status {
			out = append(out, e)
		}
	}
	return out
}

// auditedAPIRouter mounts the real API routes with the real auth and usage
// middleware. accountLimit is the monthly limit of a free account, 0 for none.
func auditedAPIRouter(t *testing.T, db *database.DB, accountLimit int) (http.Handler, *auditRows) {
	t.Helper()
	appmw.ResetRefusedAuditGate()
	rows := &auditRows{}
	router := chi.NewRouter()
	RegisterAPIRoutes(router,
		ws.NewClientManager(nil, "audit-refused"),
		ws.NewPendingRequests(),
		nil, db, helpers.NewSSEManager(), nil, nil, nil, rows.record,
		appmw.AuthMiddleware(db, nil), appmw.TrackAPIUsage(accountLimit, db),
	)
	return router, rows
}

func callAPI(h http.Handler, method, path, apiKey string) int {
	req := httptest.NewRequest(method, path, nil)
	if apiKey != "" {
		req.Header.Set("x-api-key", apiKey)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

// assertOneRefusedRow checks that the calls of one key left one 429 row.
func assertOneRefusedRow(t *testing.T, rows *auditRows, user *model.User, key *model.ApiKey, path string) {
	t.Helper()
	got := rows.withStatus(http.StatusTooManyRequests)
	if len(got) != 1 {
		t.Fatalf("%d audit rows with 429, want 1", len(got))
	}
	row := got[0]
	if row.UserID != user.ID || !row.KeyID.Valid || row.KeyID.Int64 != key.ID || row.Path != path || row.Method != http.MethodGet {
		t.Errorf("row = %+v, want GET %s for user %d and key %d", row, path, user.ID, key.ID)
	}
	if row.KeyPrefix == "" || row.KeyPrefix == key.Key {
		t.Errorf("row key prefix = %q, want the prefix of the key and not the key", row.KeyPrefix)
	}
}

// A key at its monthly limit gets 429 from the auth middleware. The owner must
// see that in the audit log, and a flood of refused calls must not fill it.
func TestAuditLogRecordsACallRefusedByTheKeyLimit(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	key.MonthlyLimit.Int64, key.MonthlyLimit.Valid = 1, true
	if err := db.ApiKeyStore().Update(context.Background(), key); err != nil {
		t.Fatalf("set the limit: %v", err)
	}
	countOneRequest(t, db.ApiKeyStore(), key)
	appmw.InvalidateCachedAuthForUser(user.ID)

	router, rows := auditedAPIRouter(t, db, 0)
	// The first call takes the path with no cache entry, the others the cached path.
	for i := range 5 {
		if code := callAPI(router, http.MethodGet, "/clients", plaintext); code != http.StatusTooManyRequests {
			t.Fatalf("call %d = %d, want 429", i+1, code)
		}
	}
	assertOneRefusedRow(t, rows, user, key, "/clients")
}

// The per-minute limit of a key answers 429 after the auth.
func TestAuditLogRecordsACallRefusedByThePerMinuteLimit(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	other, otherPlaintext := seedScopedKey(t, db, user)

	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	prev := appmw.APIKeyRateLimiter
	appmw.APIKeyRateLimiter = appmw.NewRateLimiter(ctx, time.Minute, 1, "slow down")
	t.Cleanup(func() { appmw.APIKeyRateLimiter = prev })

	router, rows := auditedAPIRouter(t, db, 0)
	if code := callAPI(router, http.MethodGet, "/world-info", plaintext); code == http.StatusTooManyRequests {
		t.Fatal("the first call of the minute got 429")
	}
	for i := range 4 {
		if code := callAPI(router, http.MethodGet, "/world-info", plaintext); code != http.StatusTooManyRequests {
			t.Fatalf("call %d over the limit = %d, want 429", i+1, code)
		}
	}
	assertOneRefusedRow(t, rows, user, key, "/world-info")

	// The one row for each minute is for one key: a second key gets its own.
	callAPI(router, http.MethodGet, "/world-info", otherPlaintext)
	callAPI(router, http.MethodGet, "/world-info", otherPlaintext)
	got := rows.withStatus(http.StatusTooManyRequests)
	if len(got) != 2 || got[1].KeyID.Int64 != other.ID {
		t.Fatalf("after the second key: %d rows with 429, want 2 with the last for key %d", len(got), other.ID)
	}

	// The call that passed has its normal row, one time.
	all := 0
	rows.mu.Lock()
	for _, e := range rows.rows {
		if e.Status != http.StatusTooManyRequests {
			all++
		}
	}
	rows.mu.Unlock()
	if all != 2 {
		t.Errorf("%d rows for the two calls that passed the limit, want 2", all)
	}
}

// The monthly limit of the account answers 429 in the usage middleware.
func TestAuditLogRecordsACallRefusedByTheAccountLimit(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	if err := db.UserStore().IncrementRequestsBy(context.Background(), user.ID, 5); err != nil {
		t.Fatalf("count requests: %v", err)
	}
	appmw.InvalidateCachedAuthForUser(user.ID)

	router, rows := auditedAPIRouter(t, db, 5)
	for i := range 3 {
		if code := callAPI(router, http.MethodGet, "/world-info", plaintext); code != http.StatusTooManyRequests {
			t.Fatalf("call %d = %d, want 429", i+1, code)
		}
	}
	assertOneRefusedRow(t, rows, user, key, "/world-info")
}

// A call with no valid key has no identity, thus it gets no row.
func TestAuditLogHasNoRowForACallWithNoValidKey(t *testing.T) {
	db := newRevocationTestDB(t)
	router, rows := auditedAPIRouter(t, db, 0)
	if code := callAPI(router, http.MethodGet, "/world-info", "not-a-key"); code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", code)
	}
	if code := callAPI(router, http.MethodGet, "/world-info", ""); code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", code)
	}
	rows.mu.Lock()
	defer rows.mu.Unlock()
	if len(rows.rows) != 0 {
		t.Fatalf("%d audit rows for calls with no valid key, want 0", len(rows.rows))
	}
}

// DELETE /key deletes a credential, thus it leaves a row. GET /key does not.
func TestAuditLogRecordsAKeyThatDeletesItself(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	router, rows := auditedAPIRouter(t, db, 0)

	if code := callAPI(router, http.MethodGet, "/key", plaintext); code != http.StatusOK {
		t.Fatalf("GET /key = %d, want 200", code)
	}
	rows.mu.Lock()
	n := len(rows.rows)
	rows.mu.Unlock()
	if n != 0 {
		t.Fatalf("GET /key left %d audit rows, want 0", n)
	}

	if code := callAPI(router, http.MethodDelete, "/key", plaintext); code != http.StatusOK {
		t.Fatalf("DELETE /key = %d, want 200", code)
	}
	got := rows.withStatus(http.StatusOK)
	if len(got) != 1 {
		t.Fatalf("DELETE /key left %d audit rows, want 1", len(got))
	}
	row := got[0]
	if row.Method != http.MethodDelete || row.Path != "/key" || row.UserID != user.ID || row.KeyID.Int64 != key.ID {
		t.Errorf("row = %+v, want DELETE /key for user %d and key %d", row, user.ID, key.ID)
	}
}
