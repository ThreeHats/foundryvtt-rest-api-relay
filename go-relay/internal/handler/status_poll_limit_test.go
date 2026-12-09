package handler

// The unauthenticated status polls on key requests and pair requests share one
// limiter builder. A burst inside the limit must pass; the next request must
// get 429.

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func pollOnce(t *testing.T, h http.Handler) int {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/pair-request/abcd1234/status", nil))
	return w.Code
}

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

func TestStatusPollLimiterDefault(t *testing.T) {
	for _, envVar := range []string{"KEY_REQUEST_STATUS_RATE_LIMIT", "PAIR_REQUEST_STATUS_RATE_LIMIT"} {
		t.Run(envVar, func(t *testing.T) {
			t.Setenv(envVar, "") // Unset value: use the 120/min default.
			h := newStatusPollLimiter(envVar).Middleware(okHandler())

			// A 3s poll sends 20/min, thus 120 is far above one flow.
			for i := 1; i <= 120; i++ {
				if code := pollOnce(t, h); code != http.StatusOK {
					t.Fatalf("request %d = %d, want 200", i, code)
				}
			}
			if code := pollOnce(t, h); code != http.StatusTooManyRequests {
				t.Fatalf("request 121 = %d, want 429", code)
			}
		})
	}
}

func TestStatusPollLimiterEnvOverride(t *testing.T) {
	t.Setenv("PAIR_REQUEST_STATUS_RATE_LIMIT", "2")
	h := newStatusPollLimiter("PAIR_REQUEST_STATUS_RATE_LIMIT").Middleware(okHandler())

	for i := 1; i <= 2; i++ {
		if code := pollOnce(t, h); code != http.StatusOK {
			t.Fatalf("request %d = %d, want 200", i, code)
		}
	}
	if code := pollOnce(t, h); code != http.StatusTooManyRequests {
		t.Fatalf("request 3 = %d, want 429", code)
	}
}
