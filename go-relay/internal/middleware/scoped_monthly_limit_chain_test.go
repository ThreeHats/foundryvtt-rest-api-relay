package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestUsageMiddlewareCountsTowardTheCachedKeyLimit sends each request through
// AuthMiddleware and TrackAPIUsage, as the route tree does. The key row stays
// in the auth cache with a count of 0, thus only the count that TrackAPIUsage
// makes can refuse the third request.
func TestUsageMiddlewareCountsTowardTheCachedKeyLimit(t *testing.T) {
	const rawKey = "cached-chain-key"
	const keyID = 46
	t.Cleanup(func() { InvalidateCachedAuthLocal(model.HashAPIKey(rawKey)); scopedUsageReset(keyID) })
	setCachedAuth(model.HashAPIKey(rawKey), verifiedUser(), limitedKey(keyID, 0, 2), authCacheGeneration())

	served := 0
	chain := AuthMiddleware(nil, nil)(TrackAPIUsage(0, nil)(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			served++
			w.WriteHeader(http.StatusOK)
		})))
	send := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/world-info", nil)
		r.Header.Set("x-api-key", rawKey)
		w := httptest.NewRecorder()
		chain.ServeHTTP(w, r)
		return w
	}

	for i := 1; i <= 2; i++ {
		if w := send(); w.Code != http.StatusOK {
			t.Fatalf("request %d of a limit of 2: status = %d, want 200 (body=%s)", i, w.Code, w.Body.String())
		}
	}
	if got := scopedUsageSince(keyID); got != 2 {
		t.Fatalf("the count since the database read = %d, want 2", got)
	}
	if w := send(); w.Code != http.StatusTooManyRequests {
		t.Fatalf("request 3 of a limit of 2: status = %d, want 429 (body=%s)", w.Code, w.Body.String())
	}
	if served != 2 {
		t.Fatalf("the handler ran %d times, want 2", served)
	}
}
