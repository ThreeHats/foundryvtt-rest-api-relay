package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/cors"
)

func corsTestHandler() http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders: corsAllowedHeaders,
		ExposedHeaders: corsExposedHeaders,
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
}

// TestCORSPreflightAllowsTheSessionHeaders: the session start route reads
// three custom headers, thus a browser must be able to send them.
func TestCORSPreflightAllowsTheSessionHeaders(t *testing.T) {
	r := httptest.NewRequest(http.MethodOptions, "/session/start", nil)
	r.Header.Set("Origin", "https://app.example")
	r.Header.Set("Access-Control-Request-Method", "POST")
	r.Header.Set("Access-Control-Request-Headers", "x-api-key, x-foundry-url, x-username, x-world-name")
	w := httptest.NewRecorder()
	corsTestHandler().ServeHTTP(w, r)

	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatalf("the preflight was refused: %v", w.Header())
	}
	allowed := strings.ToLower(strings.Join(w.Header().Values("Access-Control-Allow-Headers"), ","))
	for _, h := range []string{"x-foundry-url", "x-username", "x-world-name"} {
		if !strings.Contains(allowed, h) {
			t.Errorf("the preflight does not allow %s: %q", h, allowed)
		}
	}
}

// TestCORSExposesTheLimitHeaders: a browser hides a response header that is
// not in Access-Control-Expose-Headers.
func TestCORSExposesTheLimitHeaders(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/get", nil)
	r.Header.Set("Origin", "https://app.example")
	w := httptest.NewRecorder()
	corsTestHandler().ServeHTTP(w, r)

	exposed := strings.ToLower(strings.Join(w.Header().Values("Access-Control-Expose-Headers"), ","))
	for _, h := range []string{
		"X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset",
		"X-RateLimit-Monthly-Limit", "X-RateLimit-Monthly-Remaining", "Retry-After",
		"Content-Disposition", "X-Image-Width",
	} {
		if !strings.Contains(exposed, strings.ToLower(h)) {
			t.Errorf("%s is not exposed: %q", h, exposed)
		}
	}
}
