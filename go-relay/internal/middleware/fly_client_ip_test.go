package middleware

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
)

const flyAdminAllowlist = "fdaa::/16"

func flyRequest(remoteAddr string, headers map[string]string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	req.RemoteAddr = remoteAddr
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return req
}

func spoofHeaders(ip string) map[string]string {
	return map[string]string{
		"X-Forwarded-For": ip,
		"X-Real-IP":       ip,
		"True-Client-IP":  ip,
	}
}

func TestFlyClientIPReadsOnlyFlyClientIP(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		want       string
	}{
		{
			name:       "Fly-Client-IP replaces RemoteAddr",
			remoteAddr: "172.19.16.209:41234",
			headers:    map[string]string{"Fly-Client-IP": "203.0.113.7"},
			want:       "203.0.113.7",
		},
		{
			name:       "forwarded headers lose to Fly-Client-IP",
			remoteAddr: "172.19.16.209:41234",
			headers: func() map[string]string {
				h := spoofHeaders("10.0.0.1")
				h["Fly-Client-IP"] = "203.0.113.7"
				return h
			}(),
			want: "203.0.113.7",
		},
		{
			name:       "forwarded headers alone change nothing",
			remoteAddr: "198.51.100.4:5000",
			headers:    spoofHeaders("fdaa::1"),
			want:       "198.51.100.4:5000",
		},
		{
			name:       "no header keeps RemoteAddr",
			remoteAddr: "[fdaa:0:1::2]:41234",
			want:       "[fdaa:0:1::2]:41234",
		},
		{
			name:       "an invalid Fly-Client-IP keeps RemoteAddr",
			remoteAddr: "[fdaa:0:1::2]:41234",
			headers:    map[string]string{"Fly-Client-IP": "not-an-ip"},
			want:       "[fdaa:0:1::2]:41234",
		},
		{
			name:       "a private-network peer cannot set Fly-Client-IP",
			remoteAddr: "[fdaa:0:1::2]:41234",
			headers:    map[string]string{"Fly-Client-IP": "203.0.113.7"},
			want:       "[fdaa:0:1::2]:41234",
		},
		{
			name:       "an IPv6 Fly-Client-IP has no port",
			remoteAddr: "172.19.16.209:41234",
			headers:    map[string]string{"Fly-Client-IP": "2001:db8::5"},
			want:       "2001:db8::5",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			h := FlyClientIP(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.RemoteAddr
			}))
			h.ServeHTTP(httptest.NewRecorder(), flyRequest(tc.remoteAddr, tc.headers))
			if got != tc.want {
				t.Fatalf("RemoteAddr = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFlyAdminAllowlist(t *testing.T) {
	tests := []struct {
		name       string
		remoteAddr string
		headers    map[string]string
		want       int
	}{
		{
			name:       "public Fly-Client-IP is refused",
			remoteAddr: "172.19.16.209:41234",
			headers:    map[string]string{"Fly-Client-IP": "203.0.113.7"},
			want:       http.StatusForbidden,
		},
		{
			name:       "private network with no header passes",
			remoteAddr: "[fdaa:0:1:a7b:1::3]:52000",
			want:       http.StatusOK,
		},
		{
			name:       "spoofed private address next to a public Fly-Client-IP is refused",
			remoteAddr: "172.19.16.209:41234",
			headers: func() map[string]string {
				h := spoofHeaders("fdaa::1")
				h["Fly-Client-IP"] = "203.0.113.7"
				return h
			}(),
			want: http.StatusForbidden,
		},
		{
			name:       "a private-network peer cannot pass as a public address",
			remoteAddr: "[fdaa:0:1::2]:41234",
			headers:    map[string]string{"Fly-Client-IP": "fdaa:0:1:a7b:1::3"},
			want:       http.StatusOK, // it keeps its own fdaa address, which the allowlist admits
		},
		{
			name:       "spoofed private address from a public RemoteAddr is refused",
			remoteAddr: "198.51.100.4:5000",
			headers:    spoofHeaders("fdaa::1"),
			want:       http.StatusForbidden,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := FlyClientIP(AdminIPAllowlist(flyAdminAllowlist)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, flyRequest(tc.remoteAddr, tc.headers))
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestForwardableSkipsAdmin(t *testing.T) {
	for path, want := range map[string]bool{
		"/admin":           false,
		"/admin/":          false,
		"/admin/api/users": false,
		"/health":          false,
		"/static/app.js":   false,
		"/":                false,
		"/get":             true,
		"/administrator":   true,
		"/api/clients/abc": true,
		"/batch":           true,
	} {
		if got := forwardable(path); got != want {
			t.Errorf("forwardable(%q) = %v, want %v", path, got, want)
		}
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// stubForwardClient sends each forwarded request to fn instead of a peer.
func stubForwardClient(t *testing.T, fn func(*http.Request)) {
	t.Helper()
	old := forwardClient
	forwardClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		fn(r)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader("{}")),
			Request:    r,
		}, nil
	})}
	t.Cleanup(func() { forwardClient = old })
}

func TestForwardedRequestKeepsFlyClientIP(t *testing.T) {
	var got http.Header
	stubForwardClient(t, func(r *http.Request) { got = r.Header.Clone() })

	SetForwardSecret("fleet-secret")
	t.Cleanup(func() { SetForwardSecret("") })

	f := &RequestForwarder{appName: "relay", internalPort: "3010", maxCopyBytes: 1 << 20}
	req := httptest.NewRequest(http.MethodGet, "/get?clientId=world-b", nil)
	req.RemoteAddr = "203.0.113.7" // FlyClientIP set it on this instance
	req.Header.Set("Fly-Client-IP", "203.0.113.7")
	req.Header.Set(forwardedIPHeader, "a-forged-signature")
	req.Header.Set("x-api-key", "key")
	f.forwardRequest(httptest.NewRecorder(), req, "peer")

	if got == nil {
		t.Fatal("the request was not forwarded")
	}
	if ip := got.Get("Fly-Client-IP"); ip != "203.0.113.7" {
		t.Fatalf("forwarded Fly-Client-IP = %q, want 203.0.113.7", ip)
	}

	// The peer receives the request over 6PN and trusts the signed address.
	peerReq := httptest.NewRequest(http.MethodGet, "/get", nil)
	peerReq.RemoteAddr = "[fdaa:0:1::9]:5000"
	peerReq.Header = got
	var seen string
	FlyClientIP(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = r.RemoteAddr })).
		ServeHTTP(httptest.NewRecorder(), peerReq)
	if seen != "203.0.113.7" {
		t.Fatalf("the peer saw %q, want the signed client address 203.0.113.7", seen)
	}

	// A changed address breaks the signature.
	peerReq = httptest.NewRequest(http.MethodGet, "/get", nil)
	peerReq.RemoteAddr = "[fdaa:0:1::9]:5000"
	peerReq.Header = got.Clone()
	peerReq.Header.Set("Fly-Client-IP", "198.51.100.9")
	FlyClientIP(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { seen = r.RemoteAddr })).
		ServeHTTP(httptest.NewRecorder(), peerReq)
	if seen != "[fdaa:0:1::9]:5000" {
		t.Fatalf("a changed address passed as %q", seen)
	}
}

// TestForwarderKeepsAdminLocal needs a real Redis, because the forwarder reads
// the instance of a client from it:
//
//	REDIS_TEST_URL=redis://127.0.0.1:6379/15 go test ./internal/middleware/ -run ForwarderKeepsAdminLocal
func TestForwarderKeepsAdminLocal(t *testing.T) {
	url := os.Getenv("REDIS_TEST_URL")
	if url == "" {
		t.Skip("set REDIS_TEST_URL to run the forwarder routing check")
	}
	rc, err := config.NewRedisClient(&config.Config{RedisURL: url})
	if err != nil {
		t.Fatalf("redis: %v", err)
	}
	t.Cleanup(func() { rc.Close() })

	ctx := context.Background()
	key := "client:fly-ip-test-world:instance"
	if err := rc.SafeSet(ctx, key, "peer", 0); err != nil {
		t.Fatalf("set: %v", err)
	}
	t.Cleanup(func() { rc.SafeDel(ctx, key) })

	forwarded := 0
	stubForwardClient(t, func(*http.Request) { forwarded++ })

	f := NewRequestForwarder(rc, &config.Config{AppName: "relay", FlyAllocID: "self", FlyInternalPort: "3010", MaxUploadSizeMB: 1})
	local := 0
	h := f.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { local++ }))

	for _, path := range []string{"/admin/api/users?clientId=fly-ip-test-world", "/admin?clientId=fly-ip-test-world"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("x-api-key", "any")
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	if forwarded != 0 || local != 2 {
		t.Fatalf("admin: forwarded %d, local %d; want 0 and 2", forwarded, local)
	}

	req := httptest.NewRequest(http.MethodGet, "/get?clientId=fly-ip-test-world", nil)
	req.Header.Set("x-api-key", "any")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if forwarded != 1 {
		t.Fatalf("/get: forwarded %d, want 1", forwarded)
	}
}

// TestForwarderNeedsClientID needs a real Redis:
//
//	REDIS_TEST_URL=redis://127.0.0.1:6379/15 go test ./internal/middleware/ -run ForwarderNeedsClientID
func TestForwarderNeedsClientID(t *testing.T) {
	url := os.Getenv("REDIS_TEST_URL")
	if url == "" {
		t.Skip("set REDIS_TEST_URL to run the forwarder routing check")
	}
	rc, err := config.NewRedisClient(&config.Config{RedisURL: url})
	if err != nil {
		t.Fatalf("redis: %v", err)
	}
	t.Cleanup(func() { rc.Close() })

	ctx := context.Background()
	key := "apikey:forwarder-test-key:instance"
	if err := rc.SafeSet(ctx, key, "peer", 0); err != nil {
		t.Fatalf("set: %v", err)
	}
	t.Cleanup(func() { rc.SafeDel(ctx, key) })

	forwarded := 0
	stubForwardClient(t, func(*http.Request) { forwarded++ })

	f := NewRequestForwarder(rc, &config.Config{AppName: "relay", FlyAllocID: "self", FlyInternalPort: "3010", MaxUploadSizeMB: 1})
	local := 0
	h := f.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { local++ }))

	req := httptest.NewRequest(http.MethodGet, "/get", nil)
	req.Header.Set("x-api-key", "forwarder-test-key")
	h.ServeHTTP(httptest.NewRecorder(), req)
	if forwarded != 0 || local != 1 {
		t.Fatalf("no clientId: forwarded %d, local %d; want 0 and 1", forwarded, local)
	}
}

// TestForwardSignatureExpires: a forward signature is valid for one minute.
func TestForwardSignatureExpires(t *testing.T) {
	SetForwardSecret("fleet-secret")
	t.Cleanup(func() { SetForwardSecret("") })
	now := time.Now()
	sig := signForwardedIP("203.0.113.7", now)

	if !forwardedIPSigned("203.0.113.7", sig, now.Add(30*time.Second)) {
		t.Error("a 30-second-old signature was refused")
	}
	if forwardedIPSigned("203.0.113.7", sig, now.Add(2*time.Minute)) {
		t.Error("a 2-minute-old signature passed")
	}
	if forwardedIPSigned("198.51.100.9", sig, now) {
		t.Error("the signature passed for another address")
	}
	if forwardedIPSigned("203.0.113.7", "not-a-signature", now) {
		t.Error("a malformed signature passed")
	}
}
