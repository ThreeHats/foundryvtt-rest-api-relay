package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// sendHTTP sends one request through the chain of an API route: auth, the
// per-minute limit, then the usage count.
func sendHTTP(rawKey string, freeTierLimit int) *httptest.ResponseRecorder {
	chain := AuthMiddleware(nil, nil)(APIKeyRateLimiter.APIKeyMiddleware(TrackAPIUsage(freeTierLimit, nil)(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))))
	r := httptest.NewRequest(http.MethodGet, "/world-info", nil)
	r.Header.Set("x-api-key", rawKey)
	w := httptest.NewRecorder()
	chain.ServeHTTP(w, r)
	return w
}

// TestClientAPIUsageSharesTheKeyMonthlyLimitWithHTTP: one request on each
// transport must count toward the same monthly limit of the key.
func TestClientAPIUsageSharesTheKeyMonthlyLimitWithHTTP(t *testing.T) {
	const rawKey = "ws-shared-monthly-key"
	const keyID = 61
	t.Cleanup(func() { InvalidateCachedAuthLocal(model.HashAPIKey(rawKey)); scopedUsageReset(keyID) })
	setCachedAuth(model.HashAPIKey(rawKey), verifiedUser(), limitedKey(keyID, 0, 3), authCacheGeneration())
	RequestCounts.Flush(context.Background(), &fakeUserStore{counts: map[int64]int{}})

	if w := sendHTTP(rawKey, 0); w.Code != http.StatusOK {
		t.Fatalf("HTTP request 1 of a limit of 3: status %d", w.Code)
	}
	for i := 2; i <= 3; i++ {
		if refusal := ClientAPIUsage(context.Background(), nil, 0, rawKey); refusal != nil {
			t.Fatalf("/ws/api action %d of a limit of 3 was refused: %+v", i, refusal)
		}
	}
	if got := scopedUsageSince(keyID); got != 3 {
		t.Fatalf("the count of the key = %d, want 3: one HTTP request and two /ws/api actions", got)
	}

	refusal := ClientAPIUsage(context.Background(), nil, 0, rawKey)
	if refusal == nil || refusal.Status != http.StatusTooManyRequests || refusal.Message != scopedKeyMonthlyLimitMessage {
		t.Fatalf("/ws/api action 4 of a limit of 3: refusal = %+v, want 429 with the key limit message", refusal)
	}
	if refusal.RetryAfterSeconds != 0 {
		t.Errorf("a monthly refusal has a retry time of %d s, want none", refusal.RetryAfterSeconds)
	}
	if w := sendHTTP(rawKey, 0); w.Code != http.StatusTooManyRequests {
		t.Fatalf("an HTTP request after the /ws/api actions used the limit: status %d, want 429", w.Code)
	}
	if got := ClientAPIMonthlyLimitReached(context.Background(), nil, 0, rawKey); got != scopedKeyMonthlyLimitMessage {
		t.Errorf("ClientAPIMonthlyLimitReached = %q, want the key limit message", got)
	}

	// A refused action is not counted, and the account counter got each call
	// that went through.
	if got := scopedUsageSince(keyID); got != 3 {
		t.Errorf("the count of the key after the refusals = %d, want 3", got)
	}
	store := &fakeUserStore{counts: map[int64]int{}}
	RequestCounts.Flush(context.Background(), store)
	if store.counts[11] != 3 {
		t.Errorf("the account counter got %d calls, want 3", store.counts[11])
	}
}

// TestClientAPIUsageSharesThePerMinuteLimitWithHTTP: the two transports draw
// from one bucket of the key, and the refusal names the limit and the retry
// time.
func TestClientAPIUsageSharesThePerMinuteLimitWithHTTP(t *testing.T) {
	const rawKey = "ws-shared-minute-key"
	const keyID = 62
	prev := APIKeyRateLimiter
	ctx, cancel := context.WithCancel(context.Background())
	APIKeyRateLimiter = NewRateLimiter(ctx, time.Minute, 2, "Too many API requests, please slow down")
	t.Cleanup(func() {
		cancel()
		APIKeyRateLimiter = prev
		InvalidateCachedAuthLocal(model.HashAPIKey(rawKey))
		scopedUsageReset(keyID)
	})
	setCachedAuth(model.HashAPIKey(rawKey), verifiedUser(), limitedKey(keyID, 0, 1000), authCacheGeneration())

	if w := sendHTTP(rawKey, 0); w.Code != http.StatusOK {
		t.Fatalf("HTTP request 1 of 2 each minute: status %d", w.Code)
	}
	if refusal := ClientAPIUsage(context.Background(), nil, 0, rawKey); refusal != nil {
		t.Fatalf("/ws/api action 2 of 2 each minute was refused: %+v", refusal)
	}

	refusal := ClientAPIUsage(context.Background(), nil, 0, rawKey)
	if refusal == nil || refusal.Status != http.StatusTooManyRequests {
		t.Fatalf("/ws/api action 3 of 2 each minute: refusal = %+v, want 429", refusal)
	}
	if refusal.RetryAfterSeconds != 30 {
		t.Errorf("retry time = %d s, want 30 for 2 requests each minute", refusal.RetryAfterSeconds)
	}
	if !strings.Contains(refusal.Message, "Per-minute request limit") || !strings.Contains(refusal.Message, "30 s") {
		t.Errorf("message = %q, want the name of the limit and the retry time", refusal.Message)
	}
	if got := scopedUsageSince(keyID); got != 2 {
		t.Errorf("the monthly count of the key = %d, want 2: the refused action must not count", got)
	}
	if w := sendHTTP(rawKey, 0); w.Code != http.StatusTooManyRequests {
		t.Fatalf("an HTTP request after the /ws/api actions emptied the bucket: status %d, want 429", w.Code)
	}

	// A limit of 0 turns the check off, as on HTTP.
	APIKeyRateLimiter = NewRateLimiter(ctx, time.Minute, 0, "")
	for range 5 {
		if refusal := ClientAPIUsage(context.Background(), nil, 0, rawKey); refusal != nil {
			t.Fatalf("an action was refused with the per-minute limit off: %+v", refusal)
		}
	}
}

// TestClientAPIUsageAppliesTheAccountMonthlyLimit: a free account at its limit
// is refused, and an account with a subscription is not.
func TestClientAPIUsageAppliesTheAccountMonthlyLimit(t *testing.T) {
	const freeKey, paidKey = "ws-account-limit-free", "ws-account-limit-paid"
	t.Cleanup(func() {
		InvalidateCachedAuthLocal(model.HashAPIKey(freeKey))
		InvalidateCachedAuthLocal(model.HashAPIKey(paidKey))
		scopedUsageReset(63)
		scopedUsageReset(64)
	})
	free := verifiedUser()
	free.RequestsThisMonth = 5
	paid := verifiedUser()
	paid.ID = 12
	paid.RequestsThisMonth = 5
	paid.SubscriptionStatus = sql.NullString{String: "active", Valid: true}
	unlimited := func(id int64) *model.ApiKey {
		return &model.ApiKey{ID: id, UserID: 11, Enabled: true}
	}
	setCachedAuth(model.HashAPIKey(freeKey), free, unlimited(63), authCacheGeneration())
	setCachedAuth(model.HashAPIKey(paidKey), paid, unlimited(64), authCacheGeneration())

	refusal := ClientAPIUsage(context.Background(), nil, 5, freeKey)
	if refusal == nil || refusal.Status != http.StatusTooManyRequests || refusal.Message != accountMonthlyLimitMessage {
		t.Fatalf("free account at its limit: refusal = %+v, want 429 with the account limit message", refusal)
	}
	if w := sendHTTP(freeKey, 5); w.Code != http.StatusTooManyRequests {
		t.Fatalf("the HTTP chain gives %d for the same account, want 429", w.Code)
	}
	if got := ClientAPIMonthlyLimitReached(context.Background(), nil, 5, freeKey); got != accountMonthlyLimitMessage {
		t.Errorf("ClientAPIMonthlyLimitReached = %q, want the account limit message", got)
	}
	if refusal := ClientAPIUsage(context.Background(), nil, 0, freeKey); refusal != nil {
		t.Errorf("a relay with no account limit refused the action: %+v", refusal)
	}
	if refusal := ClientAPIUsage(context.Background(), nil, 5, paidKey); refusal != nil {
		t.Errorf("an account with a subscription was refused: %+v", refusal)
	}
	if got := ClientAPIMonthlyLimitReached(context.Background(), nil, 5, paidKey); got != "" {
		t.Errorf("ClientAPIMonthlyLimitReached = %q for an account with a subscription, want none", got)
	}
}

// TestClientAPIUsageRefusesAKeyItCannotFind: with no cache entry and no
// database the function has no row to read a limit from. It must refuse.
func TestClientAPIUsageRefusesAKeyItCannotFind(t *testing.T) {
	refusal := ClientAPIUsage(context.Background(), nil, 0, "ws-unknown-key")
	if refusal == nil || refusal.Status != http.StatusUnauthorized {
		t.Fatalf("refusal = %+v, want 401", refusal)
	}
	if got := ClientAPIMonthlyLimitReached(context.Background(), nil, 0, "ws-unknown-key"); got != "" {
		t.Errorf("ClientAPIMonthlyLimitReached = %q for a check that cannot run, want none", got)
	}
}
