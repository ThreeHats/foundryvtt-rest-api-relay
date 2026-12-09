package worker

// Regression tests for the in-browser SSRF guard. validateBeforeNavigate sees
// the entry URL only: Chrome follows redirects and resolves DNS on its own.
// The guard checks every document URL, and it checks the address a guarded
// host answered from, which is what a DNS rebind changes.

import (
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

// The guard cancels the tab from a goroutine, thus the test waits on a
// channel instead of reading a flag.
func newGuard(allowlist string) (*tabNavGuard, chan struct{}) {
	cancelled := make(chan struct{}, 1)
	g := newTabNavGuard(urlguard.ParseAllowlist(allowlist), func() {
		select {
		case cancelled <- struct{}{}:
		default:
		}
	})
	return g, cancelled
}

func waitCancelled(cancelled chan struct{}) bool {
	select {
	case <-cancelled:
		return true
	case <-time.After(2 * time.Second):
		return false
	}
}

func wasCancelled(cancelled chan struct{}) bool {
	select {
	case <-cancelled:
		return true
	case <-time.After(200 * time.Millisecond):
		return false
	}
}

// The rebind: the name passed the URL check, then Chrome resolved it to the
// metadata service. Only the address check can see that.
func TestNavGuardCatchesRebindOnAGuardedHost(t *testing.T) {
	g, cancelled := newGuard("")

	// A literal public address takes no DNS lookup.
	g.markDocumentHost("93.184.216.34")
	g.checkResponseAddress("http://93.184.216.34/latest/meta-data/", "169.254.169.254")

	if !waitCancelled(cancelled) {
		t.Fatal("the tab was not cancelled after a guarded host answered from link-local space")
	}
	if v := g.Violation(); !strings.Contains(v, "169.254.169.254") {
		t.Fatalf("violation = %q, want the blocked address in it", v)
	}
}

// The same host answering from its own public address is normal.
func TestNavGuardAllowsAPublicAddress(t *testing.T) {
	g, cancelled := newGuard("")

	g.markDocumentHost("93.184.216.34")
	g.checkResponseAddress("http://93.184.216.34/game", "93.184.216.34")

	if wasCancelled(cancelled) {
		t.Fatal("the tab was cancelled for a public address")
	}
	if v := g.Violation(); v != "" {
		t.Fatalf("violation = %q, want none", v)
	}
}

// A host the page reached but never loaded as a document (the relay itself, a
// font CDN) is out of scope. A rebind that reads a response must first own the
// document origin, and policing every host would tear down normal setups.
func TestNavGuardIgnoresHostsThatAreNotDocumentOrigins(t *testing.T) {
	g, cancelled := newGuard("")

	g.checkResponseAddress("http://relay.internal:3010/api/clients/x/active", "127.0.0.1")

	if wasCancelled(cancelled) {
		t.Fatal("the tab was cancelled for a host that was never a document origin")
	}
}

// The self-hosted case: the operator allowlisted the loopback address, thus the
// address check must accept it.
func TestNavGuardAcceptsAnAllowlistedAddress(t *testing.T) {
	g, cancelled := newGuard("127.0.0.1")

	g.markDocumentHost("127.0.0.1")
	g.checkResponseAddress("http://127.0.0.1:30000/game", "127.0.0.1")

	if wasCancelled(cancelled) {
		t.Fatal("the tab was cancelled for an allowlisted loopback address")
	}
}

// FOUNDRY_URL_ALLOWLIST takes host names too. Such a host resolves to an
// address the policy denies, thus the guard must leave its addresses alone
// instead of tearing the session down.
func TestNavGuardSkipsAHostTheAllowlistBlessed(t *testing.T) {
	g, cancelled := newGuard("localhost")

	g.markDocumentHost("localhost")
	g.mu.Lock()
	enforce := g.guardedHosts["localhost"]
	g.mu.Unlock()
	if enforce {
		t.Fatal("localhost is checked by address, which would break the documented self-hosted setup")
	}
	g.checkResponseAddress("http://localhost:30000/game", "127.0.0.1")

	if wasCancelled(cancelled) {
		t.Fatal("the tab was cancelled for a host the allowlist blessed")
	}
}

func TestHostOfURL(t *testing.T) {
	cases := map[string]string{
		"https://foundry.example.com:30000/game": "foundry.example.com",
		"http://192.168.1.5:30000/":              "192.168.1.5",
		"http://[fdaa::2]:30000/":                "fdaa::2",
		"not a url":                              "",
	}
	for in, want := range cases {
		if got := hostOfURL(in); got != want {
			t.Errorf("hostOfURL(%q) = %q, want %q", in, got, want)
		}
	}
}

// Only the first denial is kept: it is the one that explains the failure.
func TestNavGuardKeepsTheFirstViolation(t *testing.T) {
	g, _ := newGuard("")
	g.record("first")
	g.record("second")
	if v := g.Violation(); v != "first" {
		t.Fatalf("Violation() = %q, want \"first\"", v)
	}
}

// A nil guard reports nothing: the launch paths read Violation before the
// guard is armed.
func TestNilNavGuardViolation(t *testing.T) {
	var g *tabNavGuard
	if v := g.Violation(); v != "" {
		t.Fatalf("Violation() on a nil guard = %q, want \"\"", v)
	}
}

// H-2: the exemption came from a second DNS lookup, and any lookup failure
// exempted the host. A name that resolves to nothing must stay guarded.
func TestNavGuardGuardsAHostThatDoesNotResolve(t *testing.T) {
	g, cancelled := newGuard("")

	g.markDocumentHost("no-such-host.invalid")
	g.checkResponseAddress("http://no-such-host.invalid/x", "169.254.169.254")

	if !waitCancelled(cancelled) {
		t.Fatal("a host the resolver cannot answer for was exempted from the address check")
	}
}

// H-2: the exemption follows the allowlist, and nothing else. A name the
// operator never wrote down stays guarded, whatever any nameserver says about
// it.
func TestNavGuardGuardsAHostTheAllowlistDoesNotName(t *testing.T) {
	g, cancelled := newGuard("localhost,127.0.0.1")

	g.markDocumentHost("evil.test")
	g.mu.Lock()
	enforce := g.guardedHosts["evil.test"]
	g.mu.Unlock()
	if !enforce {
		t.Fatal("a host outside the allowlist was exempted from the address check")
	}

	// The allowlist names 127.0.0.1, thus the rebind target must be an
	// address it does not name.
	g.checkResponseAddress("http://evil.test/game", "169.254.169.254")
	if !waitCancelled(cancelled) {
		t.Fatal("the rebind into link-local space was not caught")
	}
}

// "*" turns the policy off, thus the address check goes with it.
func TestNavGuardHonoursAWildcardAllowlist(t *testing.T) {
	g, cancelled := newGuard("*")

	g.markDocumentHost("anything.test")
	g.checkResponseAddress("http://anything.test/x", "127.0.0.1")
	g.checkResponseAddress("http://anything.test/x", "192.168.1.10")

	if wasCancelled(cancelled) {
		t.Fatal("the tab was cancelled although the allowlist is *")
	}
}

// Link-local space and the cloud metadata address stay blocked with "*", for
// an exempt host and for a host that never loaded a document.
func TestNavGuardBlocksLinkLocalWithAWildcardAllowlist(t *testing.T) {
	for _, tc := range []struct {
		name, host, remote string
		markDocument       bool
	}{
		{"exempt document host", "anything.test", "169.254.169.254", true},
		{"exempt document host, IPv6", "anything.test", "[fd00:ec2::254]", true},
		{"subresource host", "cdn.test", "169.254.170.2", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, cancelled := newGuard("*")
			if tc.markDocument {
				g.markDocumentHost(tc.host)
			}
			g.checkResponseAddress("http://"+tc.host+"/x", tc.remote)
			if !waitCancelled(cancelled) {
				t.Fatal("the tab was not cancelled after a response from an always-blocked address")
			}
			if v := g.Violation(); !strings.Contains(v, strings.Trim(tc.remote, "[]")) {
				t.Fatalf("violation = %q, want the blocked address in it", v)
			}
		})
	}
}
