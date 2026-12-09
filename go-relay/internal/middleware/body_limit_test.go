package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A limit of 0 or less means no limit. Before, 0 refused each body, and a
// negative value refused each request, also one with no body.
func TestBodyLimitOfZeroOrLessIsNoLimit(t *testing.T) {
	var read int
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		read = len(data)
	})
	body := strings.Repeat("a", 3<<20)
	for _, limit := range []int64{0, -1, -10 << 20} {
		h := BodyLimit(limit)(next)

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("limit %d: GET with no body got %d, want 200", limit, rec.Code)
		}

		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/create", strings.NewReader(body)))
		if rec.Code != http.StatusOK || read != len(body) {
			t.Errorf("limit %d: POST with Content-Length got %d and read %d bytes, want 200 and %d", limit, rec.Code, read, len(body))
		}

		// No Content-Length: only MaxBytesReader can stop this body.
		req := httptest.NewRequest(http.MethodPost, "/create", io.NopCloser(strings.NewReader(body)))
		req.ContentLength = -1
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || read != len(body) {
			t.Errorf("limit %d: chunked POST got %d and read %d bytes, want 200 and %d", limit, rec.Code, read, len(body))
		}
	}
}

func TestBodyLimitStillRefusesALargeBody(t *testing.T) {
	h := BodyLimit(10)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/create", strings.NewReader("more than ten bytes")))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("got %d, want 413", rec.Code)
	}
}
