package middleware

// The monthly limit of a scoped key must hold on a cache hit too. The cached
// row freezes requestsThisMonth, thus the middleware adds the requests served
// since that row was read.

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func limitedKey(id int64, used int, limit int64) *model.ApiKey {
	return &model.ApiKey{
		ID:                id,
		UserID:            11,
		Enabled:           true,
		RequestsThisMonth: used,
		MonthlyLimit:      sql.NullInt64{Int64: limit, Valid: true},
	}
}

func TestCachedScopedKeyAtItsMonthlyLimitIsRefused(t *testing.T) {
	const rawKey = "cached-over-budget-key"
	t.Cleanup(func() { InvalidateCachedAuthLocal(model.HashAPIKey(rawKey)); scopedUsageReset(41) })

	setCachedAuth(model.HashAPIKey(rawKey), verifiedUser(), limitedKey(41, 5, 5), authCacheGeneration())

	w := recordAuth(t, rawKey)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429 (body=%s)", w.Code, w.Body.String())
	}
}

func TestCachedScopedKeyCountsRequestsServedSinceTheDatabaseRead(t *testing.T) {
	const rawKey = "cached-delta-key"
	t.Cleanup(func() { InvalidateCachedAuthLocal(model.HashAPIKey(rawKey)); scopedUsageReset(42) })

	// The stored count is 0 of 2, so the first two requests pass.
	setCachedAuth(model.HashAPIKey(rawKey), verifiedUser(), limitedKey(42, 0, 2), authCacheGeneration())

	if w := recordAuth(t, rawKey); w.Code != http.StatusOK {
		t.Fatalf("first request: status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	scopedUsageAdd(42)
	if w := recordAuth(t, rawKey); w.Code != http.StatusOK {
		t.Fatalf("second request: status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	scopedUsageAdd(42)

	if w := recordAuth(t, rawKey); w.Code != http.StatusTooManyRequests {
		t.Fatalf("third request: status = %d, want 429 (body=%s)", w.Code, w.Body.String())
	}
}

func TestScopedUsageResetFollowsAFreshDatabaseRow(t *testing.T) {
	t.Cleanup(func() { scopedUsageReset(43) })
	scopedUsageAdd(43)
	scopedUsageAdd(43)
	if got := scopedUsageSince(43); got != 2 {
		t.Fatalf("delta = %d, want 2", got)
	}
	scopedUsageReset(43)
	if got := scopedUsageSince(43); got != 0 {
		t.Fatalf("delta after reset = %d, want 0", got)
	}
}

func TestAKeyWithNoMonthlyLimitIsNeverRefused(t *testing.T) {
	k := &model.ApiKey{ID: 44, Enabled: true, RequestsThisMonth: 1000}
	if scopedMonthlyExceeded(k) {
		t.Fatal("a key with no monthly limit must never be over budget")
	}
	if scopedMonthlyExceeded(nil) {
		t.Fatal("a nil key must never be over budget")
	}
}

// TestBatchedCallsCountTowardTheCachedLimit: a batch of 4 operations uses 4
// requests of the limit also while the key row is cached.
func TestBatchedCallsCountTowardTheCachedLimit(t *testing.T) {
	const rawKey = "cached-batch-key"
	t.Cleanup(func() { InvalidateCachedAuthLocal(model.HashAPIKey(rawKey)); scopedUsageReset(44) })
	setCachedAuth(model.HashAPIKey(rawKey), verifiedUser(), limitedKey(44, 0, 4), authCacheGeneration())

	if w := recordAuth(t, rawKey); w.Code != http.StatusOK {
		t.Fatalf("batch request: status = %d, want 200", w.Code)
	}
	scopedUsageAdd(44) // TrackAPIUsage counts the HTTP request

	r := httptest.NewRequest(http.MethodPost, "/batch", nil)
	r = r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey,
		&helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{ID: 44}}))
	RecordBatchedCalls(r, nil, 3) // the other 3 operations of the batch

	if w := recordAuth(t, rawKey); w.Code != http.StatusTooManyRequests {
		t.Fatalf("request after a batch of 4 on a limit of 4: status = %d, want 429", w.Code)
	}
}

// TestMonthlyHeadersShowTheTighterLimit: the key limit is 1000 with 990 left,
// the account limit is 100 with 10 left. The headers show the account limit.
func TestMonthlyHeadersShowTheTighterLimit(t *testing.T) {
	user := verifiedUser()
	user.RequestsThisMonth = 90
	rc := &helpers.RequestContext{User: user, SubscriptionStatus: "free",
		ScopedKey: &helpers.ScopedKeyInfo{ID: 45, MonthlyLimit: 1000, MonthlyLimitSet: true, RequestsThisMonth: 10}}
	t.Cleanup(func() { scopedUsageReset(45) })

	r := httptest.NewRequest(http.MethodGet, "/world-info", nil)
	r = r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc))
	w := httptest.NewRecorder()
	TrackAPIUsage(100, nil)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(w, r)

	if got := w.Header().Get("X-RateLimit-Monthly-Limit"); got != "100" {
		t.Errorf("X-RateLimit-Monthly-Limit = %q, want 100", got)
	}
	if got := w.Header().Get("X-RateLimit-Monthly-Remaining"); got != "10" {
		t.Errorf("X-RateLimit-Monthly-Remaining = %q, want 10", got)
	}
}

// TestAStoredLimitOfZeroNeverBlocksAKey: 0 means no limit. A row from an older
// release can hold 0 or a negative number, and that key must still work.
func TestAStoredLimitOfZeroNeverBlocksAKey(t *testing.T) {
	for i, limit := range []int64{0, -1} {
		id := int64(46 + i)
		rawKey := "cached-zero-limit-key-" + string(rune('a'+i))
		t.Cleanup(func() { InvalidateCachedAuthLocal(model.HashAPIKey(rawKey)); scopedUsageReset(id) })
		setCachedAuth(model.HashAPIKey(rawKey), verifiedUser(), limitedKey(id, 5, limit), authCacheGeneration())

		if w := recordAuth(t, rawKey); w.Code != http.StatusOK {
			t.Errorf("stored limit %d: status = %d, want 200 (body=%s)", limit, w.Code, w.Body.String())
		}
	}
}

// TestAStoredLimitOfZeroSendsNoMonthlyHeader: the headers show a limit only
// when the key has one.
func TestAStoredLimitOfZeroSendsNoMonthlyHeader(t *testing.T) {
	const rawKey = "cached-zero-limit-header-key"
	t.Cleanup(func() { InvalidateCachedAuthLocal(model.HashAPIKey(rawKey)); scopedUsageReset(48) })
	setCachedAuth(model.HashAPIKey(rawKey), verifiedUser(), limitedKey(48, 5, 0), authCacheGeneration())

	r := httptest.NewRequest(http.MethodGet, "/world-info", nil)
	r.Header.Set("x-api-key", rawKey)
	w := httptest.NewRecorder()
	AuthMiddleware(nil, nil)(TrackAPIUsage(0, nil)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))).ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-RateLimit-Monthly-Limit"); got != "" {
		t.Errorf("X-RateLimit-Monthly-Limit = %q, want no header", got)
	}
}
