package urlguard

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// The tests use IP literals, "localhost" and fakeResolver only, so they never
// need external DNS and run offline/in CI.

func validate(t *testing.T, rawURL, allowlist string) error {
	t.Helper()
	return Validate(context.Background(), rawURL, ParseAllowlist(allowlist))
}

// strictMode turns on SSRF_DENY_PRIVATE_RANGES for one test, and turns it off
// again afterwards. The switch is package state, thus the reset is necessary.
func strictMode(t *testing.T) {
	t.Helper()
	SetDenyPrivateRanges(true)
	t.Cleanup(func() { SetDenyPrivateRanges(false) })
}

func TestRejectsNonHTTPSchemes(t *testing.T) {
	for _, u := range []string{
		"file:///etc/passwd",
		"ftp://example.com",
		"javascript:alert(1)",
		"chrome://settings",
		"gopher://example.com",
		"//example.com", // scheme-relative
		"example.com",   // no scheme
	} {
		if err := validate(t, u, ""); err == nil {
			t.Errorf("expected %q to be rejected (bad scheme)", u)
		}
	}
}

func TestSchemeCheckAppliesEvenWithAllowAll(t *testing.T) {
	if err := validate(t, "file:///etc/passwd", "*"); err == nil {
		t.Error("file:// must be rejected even with FOUNDRY_URL_ALLOWLIST=*")
	}
}

// TestRejectsInfrastructureAddresses covers the ranges that reach the relay's
// own admin surface or a cloud-internal service. These stay denied whatever the
// strict switch says.
func TestRejectsInfrastructureAddresses(t *testing.T) {
	for _, u := range []string{
		"http://127.0.0.1:30000",
		"http://127.8.9.10",
		"http://169.254.169.254/latest/meta-data/", // cloud metadata
		"http://169.254.0.1",
		"http://100.64.0.1",      // CGNAT (Fly.io internal)
		"http://100.100.100.100", // CGNAT
		"http://0.0.0.0:30000",
		"http://0.1.2.3",                            // 0.0.0.0/8 reaches localhost on Linux
		"http://192.0.2.1",                          // TEST-NET-1
		"http://198.18.0.1",                         // benchmarking
		"http://[::1]:30000",                        // IPv6 loopback
		"http://[fd00::1]",                          // IPv6 ULA
		"http://[fdaa:0:1::2]",                      // Fly 6PN (within fc00::/7)
		"http://[fe80::1]",                          // IPv6 link-local
		"http://[::ffff:127.0.0.1]",                 // 4-mapped-6 loopback
		"http://[64:ff9b::7f00:1]",                  // NAT64-embedded loopback
		"http://[2002:c0a8:101::1]",                 // 6to4: embeds an arbitrary IPv4
		"http://[2001:0:53aa:64c:0:fffa:b93f:c8e9]", // Teredo: embeds an arbitrary IPv4
	} {
		if err := validate(t, u, ""); err == nil {
			t.Errorf("expected %q to be rejected (infrastructure address)", u)
		}
	}
}

// TestAllowsPrivateLANByDefault is the self-hosted case: the relay and Foundry
// share a LAN, thus RFC 1918 needs no configuration.
func TestAllowsPrivateLANByDefault(t *testing.T) {
	for _, u := range []string{
		"https://10.0.0.5",
		"http://10.255.255.255:30000",
		"http://172.16.0.1",
		"http://172.31.255.254:8080",
		"http://192.168.1.10:30000",
		"http://[::ffff:192.168.1.1]", // 4-mapped-6 private
	} {
		if err := validate(t, u, ""); err != nil {
			t.Errorf("expected %q to be allowed by default, got: %v", u, err)
		}
	}
}

// TestDenyPrivateRangesSwitch is the opt-in for a deployment with sensitive
// RFC 1918 services. It adds the LAN ranges, and nothing else.
func TestDenyPrivateRangesSwitch(t *testing.T) {
	strictMode(t)
	if !DenyPrivateRanges() {
		t.Fatal("the strict switch did not turn on")
	}
	for _, u := range []string{
		"https://10.0.0.5",
		"http://172.16.0.1",
		"http://192.168.1.10:30000",
		"http://[::ffff:192.168.1.1]",
	} {
		err := validate(t, u, "")
		if err == nil {
			t.Errorf("expected %q to be rejected under the strict switch", u)
			continue
		}
		if !strings.Contains(err.Error(), "private-network address") {
			t.Errorf("denial for %q should name the private range, got: %v", u, err)
		}
	}
	// A public address is unaffected.
	if err := validate(t, "https://8.8.8.8", ""); err != nil {
		t.Errorf("the strict switch must not touch public addresses, got: %v", err)
	}
	// The allowlist still opens an exception under the strict switch.
	if err := validate(t, "http://192.168.1.10:30000", "192.168.1.0/24"); err != nil {
		t.Errorf("an allowlisted LAN range should pass under the strict switch, got: %v", err)
	}
}

func TestRejectsLocalhostHostname(t *testing.T) {
	err := validate(t, "http://localhost:30000", "")
	if err == nil {
		t.Fatal("expected localhost to be rejected (resolves to loopback)")
	}
	if !strings.Contains(err.Error(), "FOUNDRY_URL_ALLOWLIST") {
		t.Errorf("denial should mention the self-hoster override, got: %v", err)
	}
}

func TestAllowsPublicIPLiterals(t *testing.T) {
	for _, u := range []string{
		"http://93.184.216.34:30000", // example.com's address, as a literal
		"https://8.8.8.8",
		"http://[2606:4700::6810:84e5]", // public IPv6
	} {
		if err := validate(t, u, ""); err != nil {
			t.Errorf("expected %q to be allowed, got: %v", u, err)
		}
	}
}

func TestRejectsMalformedURLs(t *testing.T) {
	for _, u := range []string{"", "http://", "://nope", "http://[not-an-ip"} {
		if err := validate(t, u, ""); err == nil {
			t.Errorf("expected %q to be rejected (malformed)", u)
		}
	}
}

func TestAllowlistHostname(t *testing.T) {
	// Exact hostname entries bypass resolution entirely (docker service names
	// like "foundry" wouldn't resolve from outside the compose network anyway).
	if err := validate(t, "http://foundry:30000", "foundry"); err != nil {
		t.Errorf("allowlisted hostname should pass without resolution, got: %v", err)
	}
	if err := validate(t, "http://FOUNDRY:30000", "foundry"); err != nil {
		t.Errorf("hostname allowlist should be case-insensitive, got: %v", err)
	}
	if err := validate(t, "http://localhost:30000", "localhost"); err != nil {
		t.Errorf("allowlisted localhost should pass, got: %v", err)
	}
	if err := validate(t, "http://localhost:30000", "otherhost"); err == nil {
		t.Error("non-matching hostname allowlist must not permit localhost")
	}
}

func TestAllowlistIPAndCIDR(t *testing.T) {
	// Loopback is the range a self-hoster most often has to open, and the one
	// the default policy never gives away.
	if err := validate(t, "http://127.0.0.1:30000", "127.0.0.1"); err != nil {
		t.Errorf("allowlisted IP literal should pass, got: %v", err)
	}
	if err := validate(t, "http://127.0.0.1:30000", "127.0.0.0/8"); err != nil {
		t.Errorf("IP within allowlisted CIDR should pass, got: %v", err)
	}
	if err := validate(t, "http://169.254.169.254", "127.0.0.0/8"); err == nil {
		t.Error("IP outside allowlisted CIDR must be rejected")
	}
	if err := validate(t, "http://[fd00::1]:30000", "fd00::/8"); err != nil {
		t.Errorf("IPv6 CIDR allowlist should work, got: %v", err)
	}
	if err := validate(t, "http://127.0.0.1:30000", "10.0.0.0/8,localhost,127.0.0.0/8"); err != nil {
		t.Errorf("multi-entry allowlist should work, got: %v", err)
	}
}

func TestAllowlistStar(t *testing.T) {
	for _, u := range []string{
		"http://127.0.0.1:30000",
		"http://192.168.1.10",
		"http://100.101.102.103", // Tailscale
		"http://[fd12::1]",
		"http://localhost:30000",
	} {
		if err := validate(t, u, "*"); err != nil {
			t.Errorf("FOUNDRY_URL_ALLOWLIST=* should permit %q, got: %v", u, err)
		}
	}
}

func TestAllowlistIgnoresJunkEntries(t *testing.T) {
	// Whitespace, empty entries, and invalid CIDRs must not break parsing or
	// accidentally widen the policy.
	al := ParseAllowlist(" , 300.1.2.3/99 ,, foundry , 10.0.0.0/8 ")
	if err := Validate(context.Background(), "http://foundry:30000", al); err != nil {
		t.Errorf("valid entries should survive junk neighbors, got: %v", err)
	}
	if err := Validate(context.Background(), "http://10.1.2.3:30000", al); err != nil {
		t.Errorf("valid CIDR should survive junk neighbors, got: %v", err)
	}
	if err := Validate(context.Background(), "http://127.0.0.1:30000", al); err == nil {
		t.Error("junk entries must not act as wildcards")
	}
}

func TestAllowlistForNamesItsEnvVar(t *testing.T) {
	al := ParseAllowlistFor("", "webhook URL", "WEBHOOK_URL_ALLOWLIST")
	err := Validate(context.Background(), "http://127.0.0.1:9000", al)
	if err == nil {
		t.Fatal("expected the loopback address to be rejected")
	}
	if !strings.Contains(err.Error(), "WEBHOOK_URL_ALLOWLIST") || !strings.Contains(err.Error(), "webhook URL") {
		t.Errorf("denial should name the webhook allowlist variable, got: %v", err)
	}

	// The Foundry parser keeps its historical naming.
	err = validate(t, "http://127.0.0.1:9000", "")
	if err == nil || !strings.Contains(err.Error(), "FOUNDRY_URL_ALLOWLIST") {
		t.Errorf("denial should name FOUNDRY_URL_ALLOWLIST, got: %v", err)
	}
}

// ── NewSafeHTTPClient ───────────────────────────────────────────────────────
//
// Validate on its own resolves the host, throws the answer away and returns.
// Everything after that (the redirect chain and the transport's own DNS
// lookup) is outside its reach. These cases cover the two gaps the shared
// client closes.

// TestSafeHTTPClientRefusesRedirectToPrivateAddress proves a destination that
// passes validation cannot bounce the request into denied address space.
func TestSafeHTTPClientRefusesRedirectToPrivateAddress(t *testing.T) {
	var internalHits int32
	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&internalHits, 1)
	}))
	defer internal.Close()

	public := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// internal.URL is a loopback IP literal, standing in for
		// 169.254.169.254 or an internal service.
		http.Redirect(w, r, internal.URL, http.StatusFound)
	}))
	defer public.Close()

	// The allowlist admits the first hop by NAME only; the redirect target is
	// an IP literal, which stays denied.
	allowlist := ParseAllowlist("localhost")
	entry := strings.Replace(public.URL, "127.0.0.1", "localhost", 1)
	if err := Validate(context.Background(), entry, allowlist); err != nil {
		t.Fatalf("entry URL should pass validation: %v", err)
	}

	resp, err := NewSafeHTTPClient(allowlist, 5*time.Second).Get(entry)
	if err == nil {
		resp.Body.Close()
		t.Fatal("redirect into a denied address succeeded; the client must fail closed")
	}
	if !strings.Contains(err.Error(), "redirect blocked") {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&internalHits); got != 0 {
		t.Fatalf("the denied target received %d request(s); it must never be connected to", got)
	}
}

// TestSafeHTTPClientRefusesReboundHostname proves the DNS-rebinding case: a
// hostname that answers with a private address at connect time is refused by
// the dialer, whatever an earlier Validate saw. The transport never resolves
// the name itself, so there is no window to flip a record into.
func TestSafeHTTPClientRefusesReboundHostname(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
	}))
	defer srv.Close()

	// "localhost" resolves to a loopback address, the answer a rebinding
	// name returns after its public record has served the validation.
	rebound := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
	resp, err := NewSafeHTTPClient(ParseAllowlist(""), 5*time.Second).Get(rebound)
	if err == nil {
		resp.Body.Close()
		t.Fatal("a host resolving to loopback was connected to")
	}
	if !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("unexpected dial error: %v", err)
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("the denied address received %d request(s)", got)
	}
}

// TestSafeHTTPClientStopsLongRedirectChains proves the hop cap: an endpoint
// that redirects forever cannot hold the relay's connection.
func TestSafeHTTPClientStopsLongRedirectChains(t *testing.T) {
	var hops int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hops, 1)
		http.Redirect(w, r, r.URL.String(), http.StatusFound)
	}))
	defer srv.Close()

	target := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
	resp, err := NewSafeHTTPClient(ParseAllowlist("localhost"), 5*time.Second).Get(target)
	if err == nil {
		resp.Body.Close()
		t.Fatal("an endless redirect chain was followed to completion")
	}
	if !strings.Contains(err.Error(), "stopped after") {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&hops); got > safeClientMaxRedirects+1 {
		t.Fatalf("followed %d hops, want at most %d", got, safeClientMaxRedirects+1)
	}
}

// ── Always-blocked addresses ───────────────────────────────────────────────

// fakeResolver answers the names in records, and fails every other name.
func fakeResolver(t *testing.T, records map[string][]string) {
	t.Helper()
	orig := lookupNetIP
	lookupNetIP = func(_ context.Context, _, host string) ([]netip.Addr, error) {
		addrs, ok := records[host]
		if !ok {
			return nil, errors.New("no such host")
		}
		ips := make([]netip.Addr, 0, len(addrs))
		for _, a := range addrs {
			ips = append(ips, netip.MustParseAddr(a))
		}
		return ips, nil
	}
	t.Cleanup(func() { lookupNetIP = orig })
}

var alwaysBlockedLiterals = []string{
	"169.254.169.254",
	"169.254.170.2",
	"fe80::1",
	"fd00:ec2::254",
	"::ffff:169.254.169.254",
}

func urlFor(ip string) string {
	if strings.Contains(ip, ":") {
		return "http://[" + ip + "]/latest/meta-data/"
	}
	return "http://" + ip + "/latest/meta-data/"
}

// No allowlist opens link-local space or the cloud metadata address: not "*",
// and not an entry that names the range.
func TestAlwaysBlockedAddressesIgnoreTheAllowlist(t *testing.T) {
	for _, allowlist := range []string{"", "*", "169.254.0.0/16,fe80::/10,fd00::/8"} {
		al := ParseAllowlist(allowlist)
		for _, ip := range alwaysBlockedLiterals {
			if !AlwaysBlocked(netip.MustParseAddr(ip)) {
				t.Errorf("AlwaysBlocked(%s) = false", ip)
			}
			err := Validate(context.Background(), urlFor(ip), al)
			if err == nil {
				t.Errorf("allowlist %q: Validate permitted %s", allowlist, ip)
			} else if !strings.Contains(err.Error(), "never allows") {
				t.Errorf("allowlist %q: denial for %s should say it is never allowed, got: %v", allowlist, ip, err)
			}
			if err := CheckIP(netip.MustParseAddr(ip), al); err == nil {
				t.Errorf("allowlist %q: CheckIP permitted %s", allowlist, ip)
			}
		}
	}
}

func TestAlwaysBlockedLeavesSelfHostAddresses(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "192.168.1.10", "100.101.102.103", "fd12::1", "8.8.8.8"} {
		if AlwaysBlocked(netip.MustParseAddr(ip)) {
			t.Errorf("AlwaysBlocked(%s) = true", ip)
		}
		if err := CheckIP(netip.MustParseAddr(ip), ParseAllowlist("*")); err != nil {
			t.Errorf("CheckIP(%s) with * should pass, got: %v", ip, err)
		}
	}
}

// With "*" or a named host, Validate now resolves the name, and refuses it
// when any address is always blocked.
func TestValidateResolvesAnAllowlistedName(t *testing.T) {
	fakeResolver(t, map[string][]string{
		"metadata.test": {"169.254.169.254"},
		"mixed.test":    {"93.184.216.34", "fd00:ec2::254"},
		"foundry.test":  {"127.0.0.1"},
	})
	for _, allowlist := range []string{"*", "metadata.test,mixed.test"} {
		for _, host := range []string{"metadata.test", "mixed.test"} {
			if err := validate(t, "http://"+host+"/", allowlist); err == nil {
				t.Errorf("allowlist %q: %s resolves to an always-blocked address and passed", allowlist, host)
			}
		}
	}
	if err := validate(t, "http://foundry.test:30000/", "foundry.test"); err != nil {
		t.Errorf("an allowlisted name on loopback should pass, got: %v", err)
	}
	// A failed lookup keeps the old result. The dial check still applies.
	if err := validate(t, "http://foundry:30000/", "foundry"); err != nil {
		t.Errorf("an allowlisted name that does not resolve should pass, got: %v", err)
	}
	// Without an allowlist the name goes through the normal policy.
	if err := validate(t, "http://metadata.test/", ""); err == nil {
		t.Error("metadata.test passed with no allowlist")
	}
}

func TestSafeDialContextChecksAnAllowlistedName(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
	}))
	defer srv.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))

	fakeResolver(t, map[string][]string{
		"metadata.test": {"169.254.169.254"},
		"foundry.test":  {"127.0.0.1"},
	})
	for _, allowlist := range []string{"*", "metadata.test,foundry.test"} {
		dial := SafeDialContext(ParseAllowlist(allowlist))
		conn, err := dial(context.Background(), "tcp", net.JoinHostPort("metadata.test", port))
		if err == nil {
			conn.Close()
			t.Errorf("allowlist %q: dial to a name on link-local space succeeded", allowlist)
		} else if !strings.Contains(err.Error(), "link-local") {
			t.Errorf("allowlist %q: unexpected dial error: %v", allowlist, err)
		}

		// The dial goes to the address that passed the check.
		client := &http.Client{Transport: &http.Transport{DialContext: dial}, Timeout: 5 * time.Second}
		resp, err := client.Get("http://" + net.JoinHostPort("foundry.test", port) + "/")
		if err != nil {
			t.Errorf("allowlist %q: an allowlisted name on loopback should connect, got: %v", allowlist, err)
			continue
		}
		resp.Body.Close()
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Errorf("server got %d request(s), want 2", got)
	}
}

// TestRefusesZonedLiterals: a zone ID makes netip.Prefix.Contains false for
// every prefix, thus a zoned literal must not reach the range checks as it
// is. A webhook or a Foundry URL has no use for a zone, thus each one is
// refused, also with "*" and with an entry that names the address.
func TestRefusesZonedLiterals(t *testing.T) {
	for _, host := range []string{
		"::1%a",             // loopback
		"fd00::1%a",         // ULA
		"fdaa:0:1::3%eth0",  // Fly.io 6PN
		"fe80::1%eth0",      // link-local
		"2606:4700::1111%a", // public
		"::ffff:10.0.0.1%a", // IPv4-mapped LAN
		"fd00:ec2::254%a",   // cloud metadata
	} {
		u := "http://[" + zoneEscape(host) + "]:3010/path"
		ip := netip.MustParseAddr(host)
		for _, allowlist := range []string{"", "*", "fc00::/7,::1,fdaa:0:1::3"} {
			al := ParseAllowlist(allowlist)
			if err := Validate(context.Background(), u, al); err == nil {
				t.Errorf("allowlist %q: Validate passed %s", allowlist, u)
			}
			if err := CheckIP(ip, al); err == nil {
				t.Errorf("allowlist %q: CheckIP passed %s", allowlist, host)
			}
			conn, err := SafeDialContext(al)(context.Background(), "tcp", net.JoinHostPort(host, "9"))
			if err == nil {
				conn.Close()
				t.Errorf("allowlist %q: the dialer connected to %s", allowlist, host)
			}
		}
	}
}

// TestRangeChecksIgnoreTheZone: the range checks give a zoned address the
// rule of the address without the zone.
func TestRangeChecksIgnoreTheZone(t *testing.T) {
	for _, host := range []string{"::1%a", "fd00::1%a", "fdaa:0:1::3%eth0", "100.64.0.1"} {
		if reason := denyReason(netip.MustParseAddr(host)); reason == "" {
			t.Errorf("denyReason(%s) gave no reason", host)
		}
	}
	al := ParseAllowlist("fd00::/8")
	if !al.permitsIP(netip.MustParseAddr("fd00::1%a")) {
		t.Error("an allowlist entry did not match the same address with a zone")
	}
}

// TestRefusesZonedResolverAnswer: a name that resolves to a zoned address in a
// denied range is refused by Validate and by the dialer.
func TestRefusesZonedResolverAnswer(t *testing.T) {
	fakeResolver(t, map[string][]string{"zoned.test": {"fdaa:0:1::3%eth0"}})
	if err := validate(t, "http://zoned.test/", ""); err == nil {
		t.Error("a name on a zoned 6PN address passed Validate")
	}
	conn, err := SafeDialContext(ParseAllowlist(""))(context.Background(), "tcp", "zoned.test:9")
	if err == nil {
		conn.Close()
		t.Error("the dialer connected to a name on a zoned 6PN address")
	}
}
