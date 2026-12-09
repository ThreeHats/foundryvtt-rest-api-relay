package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
)

// unknownLength hides the length of a body, as chunked transfer encoding does.
type unknownLength struct{ io.Reader }

// TestBodyLimitByPathAtTheLimit sends a body of the limit and of the limit plus
// one byte to each class of path, with a known length and with no length.
func TestBodyLimitByPathAtTheLimit(t *testing.T) {
	// The handler reads the body, as each real handler does. A body with no
	// length passes the header check, thus only the read can refuse it.
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mw := bodyLimitByPath(appmw.BodyLimit(1000), appmw.BodyLimit(100), appmw.BodyLimit(10))(next)

	limits := []struct {
		path  string
		limit int
	}{
		{"/auth/register", 10},
		{"/batch", 100},
		{"/upload", 1000},
	}
	for _, l := range limits {
		for _, chunked := range []bool{false, true} {
			for _, extra := range []int{0, 1} {
				size := l.limit + extra
				want := http.StatusOK
				if extra > 0 {
					want = http.StatusRequestEntityTooLarge
				}
				var body io.Reader = strings.NewReader(strings.Repeat("a", size))
				if chunked {
					body = unknownLength{body}
				}
				req := httptest.NewRequest(http.MethodPost, l.path, body)
				rec := httptest.NewRecorder()
				mw.ServeHTTP(rec, req)
				if rec.Code != want {
					t.Errorf("POST %s with %d bytes (limit %d, length unknown: %v): got %d, want %d",
						l.path, size, l.limit, chunked, rec.Code, want)
				}
			}
		}
	}
}
