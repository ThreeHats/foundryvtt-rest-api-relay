package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestForwardedResponseHasEachRelayHeaderOnce: the CORS and security
// middleware of this instance set their headers before the forwarder runs, and
// the peer sets the same headers on its answer. A browser refuses a response
// that has Access-Control-Allow-Origin two times.
func TestForwardedResponseHasEachRelayHeaderOnce(t *testing.T) {
	peer := http.Header{
		"Access-Control-Allow-Origin": {"*"},
		"X-Content-Type-Options":      {"nosniff"},
		"Vary":                        {"Origin"},
		"Content-Type":                {"application/json"},
		"Set-Cookie":                  {"a=1", "b=2"},
	}
	swapForwardClients(t, peer)
	f := &RequestForwarder{appName: "relay", internalPort: "3010", maxCopyBytes: 1 << 20, maxUploadMB: 500}

	for name, forward := range map[string]func(http.ResponseWriter, *http.Request, string){
		"request": f.forwardRequest,
		"SSE":     f.forwardSSE,
	} {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			// What the middleware of this instance set before the forward.
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Add("Vary", "Origin")
			forward(w, httptest.NewRequest(http.MethodGet, "/get?clientId=w", nil), "peer")

			for _, key := range []string{"Access-Control-Allow-Origin", "X-Content-Type-Options", "Vary"} {
				if got := w.Header().Values(key); len(got) != 1 {
					t.Errorf("%s = %v, want one value", key, got)
				}
			}
			if got := w.Header().Values("Set-Cookie"); len(got) != 2 {
				t.Errorf("Set-Cookie = %v, want both values of the peer", got)
			}
		})
	}
}
