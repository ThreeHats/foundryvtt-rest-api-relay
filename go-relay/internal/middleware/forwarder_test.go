package middleware

// Tests for the forwarder's routing clientId. POST /batch accepts a clientId
// in its JSON body, so routing on the query string alone sends a batch to an
// instance that does not hold the target world.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
)

func TestClientIDForRouting(t *testing.T) {
	tests := []struct {
		name   string
		method string
		url    string
		body   string
		want   string
	}{
		{
			name: "query clientId wins", method: "POST", url: "/batch?clientId=from-query",
			body: `{"clientId":"from-body","operations":[]}`, want: "from-query",
		},
		{
			name: "batch body clientId is read", method: "POST", url: "/batch",
			body: `{"clientId":"from-body","operations":[{"type":"world-info"}]}`, want: "from-body",
		},
		{
			name: "batch body with no clientId", method: "POST", url: "/batch",
			body: `{"operations":[{"type":"world-info"}]}`, want: "",
		},
		{
			name: "a body on another route is not read", method: "POST", url: "/create",
			body: `{"clientId":"from-body"}`, want: "",
		},
		{
			name: "a GET body is not read", method: "GET", url: "/batch",
			body: `{"clientId":"from-body"}`, want: "",
		},
		{
			name: "invalid JSON yields no clientId", method: "POST", url: "/batch",
			body: `{"clientId":`, want: "",
		},
		{
			name: "an empty body yields no clientId", method: "POST", url: "/batch",
			body: "", want: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.url, strings.NewReader(tc.body))
			got := clientIDForRouting(r)
			if got != tc.want {
				t.Fatalf("clientId = %q, want %q", got, tc.want)
			}
			// The handler downstream must still read the whole body.
			rest, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatalf("reading the restored body: %v", err)
			}
			if string(rest) != tc.body {
				t.Fatalf("restored body = %q, want %q", rest, tc.body)
			}
		})
	}
}

// TestClientIDForRoutingGivesUpOnAHugeBody proves the peek is bounded and
// still hands the whole body downstream.
func TestClientIDForRoutingGivesUpOnAHugeBody(t *testing.T) {
	filler := strings.Repeat("x", routingBodyPeekLimit+1024)
	body := `{"pad":"` + filler + `","clientId":"from-body"}`

	r := httptest.NewRequest("POST", "/batch", strings.NewReader(body))
	if got := clientIDForRouting(r); got != "" {
		t.Fatalf("clientId = %q, want \"\" for a body past the peek limit", got)
	}
	rest, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("reading the restored body: %v", err)
	}
	if string(rest) != body {
		t.Fatalf("restored body length = %d, want %d", len(rest), len(body))
	}
}

// forwardRequest also sets the read and write deadlines of a forwarded /upload
// to this timeout. httptest.ResponseRecorder does not support deadlines, and
// the target URL is a Fly.io private address, thus no test here checks them.
func TestForwarderTimeoutFor(t *testing.T) {
	f := NewRequestForwarder(nil, &config.Config{MaxUploadSizeMB: 500})
	cases := []struct {
		path string
		want time.Duration
	}{
		{"/upload", 1600 * time.Second},
		{"/batch", 550 * time.Second},
		{"/download", 65 * time.Second},
		{"/get", 65 * time.Second},
	}
	for _, c := range cases {
		if got := f.timeoutFor(c.path, -1); got != c.want {
			t.Errorf("timeoutFor(%s) = %v, want %v", c.path, got, c.want)
		}
	}
}

// With no upload limit the forwarder used the values of a 500 MB limit: a
// larger upload was cut at that time, and a larger download at 1000 MB.
func TestForwarderWithNoUploadLimit(t *testing.T) {
	for _, limit := range []int{0, -4} {
		f := NewRequestForwarder(nil, &config.Config{MaxUploadSizeMB: limit})
		if f.maxCopyBytes < 1<<50 {
			t.Errorf("limit %d: maxCopyBytes = %d, want no cap", limit, f.maxCopyBytes)
		}
		cases := []struct {
			name          string
			contentLength int64
			want          time.Duration
		}{
			{"2000 MB declared", 2000 << 20, 6100 * time.Second},
			{"1 byte declared", 1, 103 * time.Second},
			{"no length", -1, 1600 * time.Second},
		}
		for _, c := range cases {
			if got := f.timeoutFor("/upload", c.contentLength); got != c.want {
				t.Errorf("limit %d, %s: timeoutFor = %v, want %v", limit, c.name, got, c.want)
			}
		}
		if got := f.timeoutFor("/get", 2000<<20); got != 65*time.Second {
			t.Errorf("limit %d: timeoutFor(/get) = %v, want 65s", limit, got)
		}
	}
}

// swapForwardClients makes both forward clients answer with the given peer
// response, and gives the deadline that the last forward carried.
func swapForwardClients(t *testing.T, peerHeader http.Header) *time.Time {
	t.Helper()
	var deadline time.Time
	rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		deadline, _ = r.Context().Deadline()
		return &http.Response{StatusCode: http.StatusOK, Header: peerHeader.Clone(),
			Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
	})
	prev, prevSSE := forwardClient, sseForwardClient
	forwardClient, sseForwardClient = &http.Client{Transport: rt}, &http.Client{Transport: rt}
	t.Cleanup(func() { forwardClient, sseForwardClient = prev, prevSSE })
	return &deadline
}

// TestForwardOutlastsTheRouteOnThePeer: the peer permits 60 s for one route
// and 540 s for a batch. A forward that ends before that gives 502 for a call
// that succeeds on a local world.
func TestForwardOutlastsTheRouteOnThePeer(t *testing.T) {
	deadline := swapForwardClients(t, http.Header{})
	f := &RequestForwarder{appName: "relay", internalPort: "3010", maxCopyBytes: 1 << 20, maxUploadMB: 500}
	for path, atLeast := range map[string]time.Duration{
		"/get?clientId=w":        60 * time.Second,
		"/modules/install":       60 * time.Second,
		"/batch":                 540 * time.Second,
		"/download?clientId=w":   45 * time.Second,
		"/scene-image?clientId=": 30 * time.Second,
	} {
		start := time.Now()
		f.forwardRequest(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`)), "peer")
		// The deadline is made some microseconds after start, thus a forward
		// time equal to the route time would pass a compare with no margin.
		if got := deadline.Sub(start); got < atLeast+time.Second {
			t.Errorf("forward of %s ends after %v, want %v or more", path, got.Round(time.Millisecond), atLeast+time.Second)
		}
	}
}
