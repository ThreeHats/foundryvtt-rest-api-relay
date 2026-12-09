package worker

// Regression tests for the pre-Navigate SSRF re-check: both headless launch
// paths (LaunchSession and launchHeadlessWithSeededToken) call
// validateBeforeNavigate immediately before chromedp.Navigate so stored
// legacy-credential URLs that predate the request-time urlguard are still
// blocked from reaching Chrome.

import (
	"context"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

func TestValidateBeforeNavigate_BlocksPrivateURLs(t *testing.T) {
	m := newTestManager() // empty allowlist: default SSRF policy applies

	denied := []string{
		"http://127.0.0.1:30000",         // loopback
		"http://169.254.169.254/latest/", // cloud metadata
		"http://[fdaa:0:1::2]:30000",     // Fly.io private network
		"file:///etc/passwd",             // non-http scheme
		"chrome://settings",              // browser-internal scheme
	}
	for _, u := range denied {
		if err := m.validateBeforeNavigate(context.Background(), u); err == nil {
			t.Errorf("validateBeforeNavigate(%q) = nil, want SSRF rejection", u)
		} else if !strings.Contains(err.Error(), "foundry URL rejected") {
			t.Errorf("validateBeforeNavigate(%q) error %q lacks the rejected prefix", u, err)
		}
	}
}

// A LAN Foundry is the normal self-hosted case, thus the guard must let it
// through with no allowlist.
func TestValidateBeforeNavigate_AllowsPrivateLAN(t *testing.T) {
	m := newTestManager()
	for _, u := range []string{"http://10.0.0.5:30000", "http://192.168.1.10:30000"} {
		if err := m.validateBeforeNavigate(context.Background(), u); err != nil {
			t.Errorf("validateBeforeNavigate(%q) = %v, want nil", u, err)
		}
	}
}

func TestValidateBeforeNavigate_AllowlistRestoresSelfHosting(t *testing.T) {
	m := newTestManager()
	m.urlAllowlist = urlguard.ParseAllowlist("127.0.0.1,localhost")

	if err := m.validateBeforeNavigate(context.Background(), "http://127.0.0.1:30000"); err != nil {
		t.Fatalf("allowlisted loopback URL rejected: %v", err)
	}
	// Scheme policy still applies even for allowlisted hosts.
	if err := m.validateBeforeNavigate(context.Background(), "file://127.0.0.1/etc/passwd"); err == nil {
		t.Fatal("file:// must be rejected even for allowlisted hosts")
	}
}
