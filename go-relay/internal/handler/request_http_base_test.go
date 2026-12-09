package handler

import (
	"net/http/httptest"
	"testing"
)

// TestRequestHTTPBaseUsesAnExplicitFrontendURL: an explicit FRONTEND_URL gives the origin of an
// approval link, as in 3.4.1. With no FRONTEND_URL, the host of the request
// gives it.
func TestRequestHTTPBaseUsesAnExplicitFrontendURL(t *testing.T) {
	r := httptest.NewRequest("POST", "http://relay.local:3010/auth/key-request", nil)

	t.Setenv("FRONTEND_URL", "")
	if got := requestHTTPBase(r); got != "http://relay.local:3010" {
		t.Errorf("no FRONTEND_URL: base = %q, want the host of the request", got)
	}

	t.Setenv("FRONTEND_URL", "https://relay.example.com/")
	if got := requestHTTPBase(r); got != "https://relay.example.com" {
		t.Errorf("FRONTEND_URL set: base = %q, want the value with no last slash", got)
	}
}
