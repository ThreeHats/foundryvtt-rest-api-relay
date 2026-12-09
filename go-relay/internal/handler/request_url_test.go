package handler

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"
)

func TestRequestHTTPBase(t *testing.T) {
	tests := []struct {
		name   string
		host   string
		useTLS bool
		xfp    string
		want   string
	}{
		{"self-hosted plain http", "10.6.3.99:3010", false, "", "http://10.6.3.99:3010"},
		{"direct TLS", "relay.example.com", true, "", "https://relay.example.com"},
		{"proxied https", "foundryrestapi.com", false, "https", "https://foundryrestapi.com"},
		{"proxied http passthrough", "10.6.3.99:3010", false, "http", "http://10.6.3.99:3010"},
		{"empty host fallback", "", false, "", "http://localhost:3010"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/auth/pair-request", nil)
			req.Host = tt.host
			if tt.useTLS {
				req.TLS = &tls.ConnectionState{}
			}
			if tt.xfp != "" {
				req.Header.Set("X-Forwarded-Proto", tt.xfp)
			}
			if got := requestHTTPBase(req); got != tt.want {
				t.Errorf("requestHTTPBase() = %q, want %q", got, tt.want)
			}
		})
	}
}
