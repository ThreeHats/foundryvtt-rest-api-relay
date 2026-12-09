package worker

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

// localAllowlist permits the loopback addresses httptest servers bind to,
// mirroring a self-hoster's FOUNDRY_URL_ALLOWLIST.
var localAllowlist = urlguard.ParseAllowlist("127.0.0.1,localhost")

func healthServer(t *testing.T, bootID string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/health" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"ok","bootId":%q}`, bootID)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestProbeRelayBootID_MatchAndMismatch(t *testing.T) {
	srv := healthServer(t, "boot-aaa")

	// http scheme
	got, err := probeRelayBootID(srv.URL, 2*time.Second, localAllowlist)
	if err != nil {
		t.Fatalf("probe failed: %v", err)
	}
	if got != "boot-aaa" {
		t.Fatalf("bootId = %q, want boot-aaa", got)
	}

	// ws scheme (what the module setting actually stores) must map to http
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	got, err = probeRelayBootID(wsURL, 2*time.Second, localAllowlist)
	if err != nil {
		t.Fatalf("probe via ws URL failed: %v", err)
	}
	if got != "boot-aaa" {
		t.Fatalf("bootId via ws URL = %q, want boot-aaa", got)
	}
}

func TestProbeRelayBootID_Errors(t *testing.T) {
	// Unreachable host → error (caller treats as inconclusive, not mismatch)
	if _, err := probeRelayBootID("ws://127.0.0.1:1", 500*time.Millisecond, localAllowlist); err == nil {
		t.Fatal("expected error for unreachable relay")
	}

	// No host in URL
	if _, err := probeRelayBootID("not-a-url", time.Second, localAllowlist); err == nil {
		t.Fatal("expected error for URL without host")
	}

	// Older relay without bootId → error (inconclusive)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	}))
	defer srv.Close()
	if _, err := probeRelayBootID(srv.URL, time.Second, localAllowlist); err == nil {
		t.Fatal("expected error when health response has no bootId")
	}
}

// TestPairedRelayMismatchDetection proves that the probe gives the launcher the
// data for its decision: the bootId of this relay from this relay, and a
// different bootId from a different relay. The comparison of the launcher
// itself does not run here.
func TestPairedRelayMismatchDetection(t *testing.T) {
	own := "boot-self"
	same := healthServer(t, own)
	other := healthServer(t, "boot-other")

	gotSame, err := probeRelayBootID(same.URL, 2*time.Second, localAllowlist)
	if err != nil {
		t.Fatalf("probe(same) failed: %v", err)
	}
	if gotSame != own {
		t.Fatalf("same-relay probe should match own bootId; got %q", gotSame)
	}

	gotOther, err := probeRelayBootID(other.URL, 2*time.Second, localAllowlist)
	if err != nil {
		t.Fatalf("probe(other) failed: %v", err)
	}
	if gotOther == own {
		t.Fatal("different relay must not report our bootId")
	}
}

// TestProbeRelayBootID_SSRFGuard verifies the health probe refuses URLs the
// SSRF policy denies (no allowlist -> loopback/private/metadata hosts are
// rejected before any HTTP request is made) and that the failure is an
// ordinary error, i.e. the caller's inconclusive path.
func TestProbeRelayBootID_SSRFGuard(t *testing.T) {
	srv := healthServer(t, "boot-guarded")

	// Without an allowlist the loopback httptest server must be rejected
	// even though it is reachable and would answer with a bootId.
	if _, err := probeRelayBootID(srv.URL, 2*time.Second, urlguard.Allowlist{}); err == nil {
		t.Fatal("expected SSRF rejection for loopback health URL without allowlist")
	}

	// Cloud metadata endpoint must never be probed.
	if _, err := probeRelayBootID("ws://169.254.169.254:3010", time.Second, urlguard.Allowlist{}); err == nil {
		t.Fatal("expected SSRF rejection for link-local metadata address")
	}

	// The allowlist restores self-hosted loopback probing.
	got, err := probeRelayBootID(srv.URL, 2*time.Second, localAllowlist)
	if err != nil {
		t.Fatalf("allowlisted probe failed: %v", err)
	}
	if got != "boot-guarded" {
		t.Fatalf("bootId = %q, want boot-guarded", got)
	}
}

// TestProbeRelayBootID_RefusesRedirectToPrivateAddress proves the probe
// cannot be bounced into denied address space. The paired URL comes from a
// world's own module settings, so any GM can aim it at a host that answers
// the SSRF check and then redirects to cloud metadata or an internal
// service; validation alone would not stop that hop.
func TestProbeRelayBootID_RefusesRedirectToPrivateAddress(t *testing.T) {
	internal := healthServer(t, "boot-internal")

	public := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, internal.URL+"/api/health", http.StatusFound)
	}))
	defer public.Close()

	// The allowlist admits the first hop by NAME; the redirect target is a
	// loopback IP literal, which stays denied.
	nameOnly := urlguard.ParseAllowlist("localhost")
	paired := strings.Replace(public.URL, "127.0.0.1", "localhost", 1)

	got, err := probeRelayBootID(paired, 2*time.Second, nameOnly)
	if err == nil {
		t.Fatalf("probe followed the redirect and returned bootId %q", got)
	}
	if !strings.Contains(err.Error(), "redirect blocked") {
		t.Fatalf("unexpected error: %v", err)
	}
}
