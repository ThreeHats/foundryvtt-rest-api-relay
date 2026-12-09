package middleware

// Tests for the X-RateLimit-* headers on the per-minute API key limiter:
// Limit is the configured burst, Remaining counts down per request, Reset is
// a plausible epoch, and a denied request gets 429 + Retry-After while the
// headers are still present.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func doLimited(t *testing.T, rl *RateLimiter, key string) *httptest.ResponseRecorder {
	t.Helper()
	handler := rl.APIKeyMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	r := httptest.NewRequest(http.MethodGet, "/anything", nil)
	if key != "" {
		r.Header.Set("X-API-Key", key)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w
}

func headerInt(t *testing.T, w *httptest.ResponseRecorder, name string) int {
	t.Helper()
	v := w.Header().Get(name)
	if v == "" {
		t.Fatalf("header %s missing (headers=%v)", name, w.Header())
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		t.Fatalf("header %s = %q, not an integer", name, v)
	}
	return n
}

func TestAPIKeyRateLimitHeaders(t *testing.T) {
	rl := NewRateLimiter(context.Background(), time.Minute, 5, "slow down")

	w := doLimited(t, rl, "key-headers")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := headerInt(t, w, "X-RateLimit-Limit"); got != 5 {
		t.Fatalf("X-RateLimit-Limit = %d, want 5", got)
	}
	first := headerInt(t, w, "X-RateLimit-Remaining")
	if first != 4 {
		t.Fatalf("X-RateLimit-Remaining = %d, want 4 after first request", first)
	}
	reset := int64(headerInt(t, w, "X-RateLimit-Reset"))
	now := time.Now().Unix()
	if reset < now || reset > now+120 {
		t.Fatalf("X-RateLimit-Reset = %d, not within [%d, %d]", reset, now, now+120)
	}

	// Remaining counts down monotonically.
	w = doLimited(t, rl, "key-headers")
	if second := headerInt(t, w, "X-RateLimit-Remaining"); second >= first {
		t.Fatalf("remaining did not decrease: %d -> %d", first, second)
	}
}

func TestAPIKeyRateLimitDenialHeaders(t *testing.T) {
	rl := NewRateLimiter(context.Background(), time.Minute, 2, "slow down")

	doLimited(t, rl, "key-denied")
	doLimited(t, rl, "key-denied")
	w := doLimited(t, rl, "key-denied")

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", w.Code)
	}
	if got := headerInt(t, w, "X-RateLimit-Remaining"); got != 0 {
		t.Fatalf("X-RateLimit-Remaining on denial = %d, want 0", got)
	}
	if got := headerInt(t, w, "Retry-After"); got < 1 {
		t.Fatalf("Retry-After = %d, want >= 1", got)
	}
	headerInt(t, w, "X-RateLimit-Limit")
	headerInt(t, w, "X-RateLimit-Reset")
}

func TestRateLimitHeadersSkippedWhenDisabledOrKeyless(t *testing.T) {
	// Disabled limiter (max 0) passes everything through with no headers.
	disabled := NewRateLimiter(context.Background(), time.Minute, 0, "unused")
	w := doLimited(t, disabled, "any-key")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if w.Header().Get("X-RateLimit-Limit") != "" {
		t.Fatal("disabled limiter must not emit rate limit headers")
	}

	// No API key header: middleware passes through without headers.
	enabled := NewRateLimiter(context.Background(), time.Minute, 5, "slow down")
	w = doLimited(t, enabled, "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if w.Header().Get("X-RateLimit-Limit") != "" {
		t.Fatal("keyless request must not emit rate limit headers")
	}
}

func TestIndependentKeysHaveIndependentBudgets(t *testing.T) {
	rl := NewRateLimiter(context.Background(), time.Minute, 2, "slow down")

	doLimited(t, rl, "key-a")
	doLimited(t, rl, "key-a")
	if w := doLimited(t, rl, "key-a"); w.Code != http.StatusTooManyRequests {
		t.Fatalf("key-a should be limited, got %d", w.Code)
	}
	if w := doLimited(t, rl, "key-b"); w.Code != http.StatusOK {
		t.Fatalf("key-b should be unaffected, got %d", w.Code)
	}
}

func doIPLimited(rl *RateLimiter, remoteAddr string) int {
	handler := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	r := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	r.RemoteAddr = remoteAddr
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	return w.Code
}

// TestIPLimiterCountsOneIPv6NetworkAsOneCaller: one IPv6 customer holds a /64,
// thus a new address for each request must not give a new bucket.
func TestIPLimiterCountsOneIPv6NetworkAsOneCaller(t *testing.T) {
	rl := NewRateLimiter(context.Background(), time.Minute, 2, "slow down")
	for i, addr := range []string{"[2001:db8:1:2::1]:4000", "[2001:db8:1:2:aaaa:bbbb:cccc:dddd]:4001"} {
		if code := doIPLimited(rl, addr); code != http.StatusOK {
			t.Fatalf("request %d: status = %d, want 200", i+1, code)
		}
	}
	if code := doIPLimited(rl, "[2001:db8:1:2:ffff::9]:4002"); code != http.StatusTooManyRequests {
		t.Fatalf("a third address of the same /64: status = %d, want 429", code)
	}
	// A different /64 is a different caller.
	if code := doIPLimited(rl, "[2001:db8:1:3::1]:4000"); code != http.StatusOK {
		t.Fatalf("a different /64: status = %d, want 200", code)
	}
}

// TestIPLimiterKeepsIPv4AddressesApart: an IPv4 address is one caller, with
// and without a port, and in its IPv6-mapped form.
func TestIPLimiterKeepsIPv4AddressesApart(t *testing.T) {
	rl := NewRateLimiter(context.Background(), time.Minute, 1, "slow down")
	if code := doIPLimited(rl, "203.0.113.7:4000"); code != http.StatusOK {
		t.Fatalf("first address: status = %d, want 200", code)
	}
	if code := doIPLimited(rl, "203.0.113.8:4000"); code != http.StatusOK {
		t.Fatalf("a different IPv4 address: status = %d, want 200", code)
	}
	if code := doIPLimited(rl, "203.0.113.7:5000"); code != http.StatusTooManyRequests {
		t.Fatalf("the first address on a new port: status = %d, want 429", code)
	}
	if code := doIPLimited(rl, "[::ffff:203.0.113.7]:5000"); code != http.StatusTooManyRequests {
		t.Fatalf("the first address in its IPv6-mapped form: status = %d, want 429", code)
	}
}
