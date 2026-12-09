package urlguard

import (
	"context"
	"net"
	"net/netip"
	"testing"
)

// TestIPv6TransitionFormsOfBlockedAddresses: an IPv6 address that carries an
// IPv4 address (NAT64, 6to4, IPv4-compatible) gets the rule of that IPv4
// address. The metadata address stays refused also with the allowlist "*".
func TestIPv6TransitionFormsOfBlockedAddresses(t *testing.T) {
	star := ParseAllowlist("*")
	none := ParseAllowlist("")
	ctx := context.Background()

	for _, u := range []string{
		"http://[64:ff9b::a9fe:a9fe]/",   // NAT64 of 169.254.169.254
		"http://[64:ff9b:1::a9fe:a9fe]/", // NAT64 for local use (RFC 8215)
		"http://[2002:a9fe:a9fe::1]/",    // 6to4 of 169.254.169.254
		"http://[::a9fe:a9fe]/",          // IPv4-compatible 169.254.169.254
	} {
		if err := Validate(ctx, u, star); err == nil {
			t.Errorf("%s passed with the allowlist *", u)
		}
		if err := Validate(ctx, u, none); err == nil {
			t.Errorf("%s passed with no allowlist", u)
		}
	}

	// IPv4-compatible loopback is loopback: refused with no allowlist.
	if err := Validate(ctx, "http://[::7f00:1]/", none); err == nil {
		t.Error("http://[::7f00:1]/ passed with no allowlist")
	}
	if err := Validate(ctx, "http://[64:ff9b:1::7f00:1]/", none); err == nil {
		t.Error("the local-use NAT64 form of loopback passed with no allowlist")
	}

	// A public IPv4 address in a transition form stays allowed.
	if err := Validate(ctx, "http://[2002:0808:0808::1]/", star); err != nil {
		t.Errorf("6to4 of a public address was refused with *: %v", err)
	}
}

// TestZonedTransitionForms: a zone ID must not hide the IPv4 address that a
// transition form carries. Each URL is refused with no allowlist and with "*",
// by Validate, by the dial-time check and by the dialer.
func TestZonedTransitionForms(t *testing.T) {
	ctx := context.Background()
	for _, host := range []string{
		"64:ff9b::7f00:1%a",      // NAT64 of 127.0.0.1
		"2002:7f00:1::%a",        // 6to4 of 127.0.0.1
		"64:ff9b::a9fe:a9fe%a",   // NAT64 of 169.254.169.254
		"64:ff9b:1::a9fe:a9fe%a", // NAT64 for local use of 169.254.169.254
		"2002:a9fe:a9fe::1%a",    // 6to4 of 169.254.169.254
		"::7f00:1%eth0",          // IPv4-compatible 127.0.0.1
	} {
		u := "http://[" + zoneEscape(host) + "]/"
		for _, raw := range []string{"", "*"} {
			al := ParseAllowlist(raw)
			if err := Validate(ctx, u, al); err == nil {
				t.Errorf("allowlist %q: Validate passed %s", raw, u)
			}
			if err := CheckIP(netip.MustParseAddr(host), al); err == nil {
				t.Errorf("allowlist %q: CheckIP passed %s", raw, host)
			}
			conn, err := SafeDialContext(al)(ctx, "tcp", net.JoinHostPort(host, "9"))
			if err == nil {
				conn.Close()
				t.Errorf("allowlist %q: the dialer connected to %s", raw, host)
			}
		}
		if reason := denyReason(netip.MustParseAddr(host)); reason == "" {
			t.Errorf("denyReason(%s) gave no reason", host)
		}
	}
}

// zoneEscape writes the "%" of a zone ID as a URL needs it.
func zoneEscape(host string) string {
	out := ""
	for _, c := range host {
		if c == '%' {
			out += "%25"
		} else {
			out += string(c)
		}
	}
	return out
}
