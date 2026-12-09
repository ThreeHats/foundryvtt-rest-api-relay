package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// proxyAddr is the address of the one trusted proxy in these tests.
const proxyAddr = "10.0.0.2:41000"

// addrBehindProxy gives the RemoteAddr that a handler behind TrustedProxyIP
// reads for a request with the given headers. Each header value is one header
// line.
func addrBehindProxy(t *testing.T, headers map[string][]string) string {
	t.Helper()
	var got string
	handler := TrustedProxyIP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.RemoteAddr
	}))
	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req.RemoteAddr = proxyAddr
	for name, values := range headers {
		for _, v := range values {
			req.Header.Add(name, v)
		}
	}
	handler.ServeHTTP(httptest.NewRecorder(), req)
	return got
}

// TestTrustedProxyIPTakesTheLastForwardedHop: the proxy appends the address
// that it saw. Each entry before that one comes from the client, thus a client
// can put any address there.
func TestTrustedProxyIPTakesTheLastForwardedHop(t *testing.T) {
	cases := []struct {
		name    string
		headers map[string][]string
		want    string
	}{
		{"one entry", map[string][]string{"X-Forwarded-For": {"203.0.113.7"}}, "203.0.113.7"},
		{"a spoofed entry first", map[string][]string{"X-Forwarded-For": {"127.0.0.1, 203.0.113.7"}}, "203.0.113.7"},
		{"a spoofed header line first", map[string][]string{"X-Forwarded-For": {"127.0.0.1", "203.0.113.7"}}, "203.0.113.7"},
		{"IPv6", map[string][]string{"X-Forwarded-For": {"127.0.0.1, 2001:db8::1"}}, "2001:db8::1"},
		{"an entry with a port", map[string][]string{"X-Forwarded-For": {"203.0.113.7:5123"}}, "203.0.113.7"},
		{"an IPv6 entry with a port", map[string][]string{"X-Forwarded-For": {"[2001:db8::1]:5123"}}, "2001:db8::1"},
		{"True-Client-IP has no effect", map[string][]string{"True-Client-IP": {"127.0.0.1"}}, proxyAddr},
		{"True-Client-IP beside the list", map[string][]string{"True-Client-IP": {"127.0.0.1"}, "X-Forwarded-For": {"203.0.113.7"}}, "203.0.113.7"},
		{"X-Real-IP beside the list", map[string][]string{"X-Real-IP": {"127.0.0.1"}, "X-Forwarded-For": {"203.0.113.7"}}, "203.0.113.7"},
		{"X-Real-IP alone", map[string][]string{"X-Real-IP": {"203.0.113.7"}}, proxyAddr},
		{"X-Real-IP beside a list with no address", map[string][]string{"X-Real-IP": {"127.0.0.1"}, "X-Forwarded-For": {"unknown"}}, proxyAddr},
		{"X-Real-IP beside an empty list", map[string][]string{"X-Real-IP": {"127.0.0.1"}, "X-Forwarded-For": {""}}, proxyAddr},
		{"the last entry is not an address", map[string][]string{"X-Forwarded-For": {"203.0.113.7, unknown"}}, proxyAddr},
		{"X-Real-IP is not an address", map[string][]string{"X-Real-IP": {"office"}}, proxyAddr},
		{"no header", nil, proxyAddr},
	}
	for _, tc := range cases {
		if got := addrBehindProxy(t, tc.headers); got != tc.want {
			t.Errorf("%s: RemoteAddr is %q, wanted %q", tc.name, got, tc.want)
		}
	}
}

// TestSpoofedForwardHeaderDoesNotPassTheAdminList goes through the two
// middlewares in the order of the server. The client sends a loopback address
// in each header that it controls.
func TestSpoofedForwardHeaderDoesNotPassTheAdminList(t *testing.T) {
	chain := TrustedProxyIP(AdminIPAllowlist("127.0.0.1")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req.RemoteAddr = proxyAddr
	req.Header.Set("True-Client-IP", "127.0.0.1")
	req.Header.Set("X-Real-IP", "127.0.0.1")
	req.Header.Set("X-Forwarded-For", "127.0.0.1, 198.51.100.9")
	rec := httptest.NewRecorder()
	chain.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("a spoofed loopback address gave %d, wanted %d", rec.Code, http.StatusForbidden)
	}
}
