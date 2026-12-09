package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
)

func batchRequest(body string, knownLength bool) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/batch", strings.NewReader(body))
	if !knownLength {
		r.Body = io.NopCloser(strings.NewReader(body))
		r.ContentLength = -1
	}
	return r
}

func TestPeekBodyClientIDKeepsTheBody(t *testing.T) {
	body := `{"clientId":"world-a","operations":[{"type":"get-world-info"}]}`
	r := batchRequest(body, true)

	if got := peekBodyClientID(r); got != "world-a" {
		t.Fatalf("got %q, want world-a", got)
	}
	rest, _ := io.ReadAll(r.Body)
	if string(rest) != body {
		t.Fatalf("the handler would read %q", rest)
	}
}

func TestPeekBodyClientIDGivesUpOnALargeBody(t *testing.T) {
	body := `{"pad":"` + strings.Repeat("a", routingBodyPeekLimit) + `","clientId":"world-a"}`

	for _, knownLength := range []bool{true, false} {
		r := batchRequest(body, knownLength)
		if got := peekBodyClientID(r); got != "" {
			t.Errorf("knownLength=%v: got %q, want an empty string", knownLength, got)
		}
		rest, _ := io.ReadAll(r.Body)
		if string(rest) != body {
			t.Errorf("knownLength=%v: the handler would read %d bytes of %d", knownLength, len(rest), len(body))
		}
	}
}

// The old code took a fixed 1 MB for every body, thus a 200-byte request bought
// a 1 MB allocation with no API key and no rate limit.
func TestPeekBodyClientIDAllocationTracksTheBody(t *testing.T) {
	const runs = 100
	body := `{"clientId":"world-a"}`

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for range runs {
		peekBodyClientID(batchRequest(body, true))
	}
	runtime.ReadMemStats(&after)

	perCall := (after.TotalAlloc - before.TotalAlloc) / runs
	if perCall > 16<<10 {
		t.Fatalf("%d bytes per call for a %d-byte body", perCall, len(body))
	}
}
