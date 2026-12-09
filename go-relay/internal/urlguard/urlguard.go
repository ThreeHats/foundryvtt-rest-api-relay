// Package urlguard is the SSRF guard for user-supplied URLs. Without it, any API
// key holder could aim the relay's outbound traffic (headless Chrome
// navigation, webhook deliveries) at cloud metadata, the Fly.io private
// network, or a localhost admin panel.
//
// The scheme must be http/https, and the host must not resolve to an address
// that reaches the relay's own infrastructure: loopback, link-local metadata,
// 0.0.0.0/8, CGNAT, IPv6 ULA, and the tunnel ranges that embed an arbitrary
// IPv4. Private LAN ranges (RFC 1918) stay permitted, because a self-hosted
// relay usually finds Foundry there, and a hosted relay cannot reach a user's
// LAN in any case. SetDenyPrivateRanges (SSRF_DENY_PRIVATE_RANGES) denies them
// too, for an operator with sensitive RFC 1918 services.
//
// Each Allowlist names the URL kind it guards and the variable that widens it,
// so a denial message points at the right override: FOUNDRY_URL_ALLOWLIST or
// WEBHOOK_URL_ALLOWLIST.
//
// An allowlist ADDS exceptions; it never restricts. A publicly routable host
// stays permitted whether or not it appears, and the entries only say which
// loopback or reserved destinations are also acceptable. Nothing here can
// confine the relay to a set of destination hosts.
//
// Link-local addresses and the cloud metadata address are the exception to the
// exceptions: no allowlist entry, "*" included, opens them (AlwaysBlocked).
package urlguard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// Bounds the DNS lookup, so a slow resolver cannot hang the handler.
const resolveTimeout = 10 * time.Second

// The resolver for every lookup in this package. A variable, so a test can
// give a name the answer it needs.
var lookupNetIP = net.DefaultResolver.LookupNetIP

// The AWS metadata service on IPv6. It is in fc00::/7, which an allowlist can
// open, thus it gets its own entry.
var cloudMetadataV6 = netip.MustParseAddr("fd00:ec2::254")

// The ranges that reach cloud-internal infrastructure, or that smuggle another
// address past the netip.Addr classifiers. Always denied, allowlist aside.
var alwaysDeniedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),       // "this network" (RFC 1122): 0.x addresses reach localhost on Linux
	netip.MustParsePrefix("100.64.0.0/10"),   // CGNAT (RFC 6598): Fly.io and Tailscale internals
	netip.MustParsePrefix("192.0.0.0/24"),    // IETF protocol assignments (RFC 6890)
	netip.MustParsePrefix("192.0.2.0/24"),    // TEST-NET-1
	netip.MustParsePrefix("198.18.0.0/15"),   // benchmarking (RFC 2544)
	netip.MustParsePrefix("198.51.100.0/24"), // TEST-NET-2
	netip.MustParsePrefix("203.0.113.0/24"),  // TEST-NET-3
	netip.MustParsePrefix("fc00::/7"),        // IPv6 ULA: the Fly.io 6PN network (fdaa::/16) lives here
	netip.MustParsePrefix("64:ff9b::/96"),    // NAT64: could smuggle a private IPv4
	netip.MustParsePrefix("64:ff9b:1::/48"),  // NAT64 for local use (RFC 8215)
	netip.MustParsePrefix("2002::/16"),       // 6to4: embeds an arbitrary IPv4
	netip.MustParsePrefix("2001::/32"),       // Teredo: embeds an arbitrary IPv4
}

// RFC 1918. Permitted by default: a self-hosted relay usually reaches Foundry
// on the same LAN, and a hosted relay cannot reach a user's LAN in any case.
var privateLANPrefixes = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
}

// The strict switch, off by default. It adds privateLANPrefixes to the deny
// list. Atomic, because config sets it at startup and each guard reads it.
var denyPrivateRanges atomic.Bool

// SetDenyPrivateRanges applies SSRF_DENY_PRIVATE_RANGES. Config calls it once,
// at startup.
func SetDenyPrivateRanges(on bool) { denyPrivateRanges.Store(on) }

// DenyPrivateRanges reports the strict switch.
func DenyPrivateRanges() bool { return denyPrivateRanges.Load() }

// Allowlist is a parsed allowlist variable plus the URL kind it guards, so a
// message can name the right override. Entries are exceptions to the deny rules,
// not a permitted set: a URL matching nothing still passes if it is public.
type Allowlist struct {
	allowAll bool
	hosts    map[string]struct{}
	prefixes []netip.Prefix
	kind     string
	envVar   string
}

func (al Allowlist) kindName() string {
	if al.kind == "" {
		return "Foundry URL"
	}
	return al.kind
}

func (al Allowlist) envVarName() string {
	if al.envVar == "" {
		return "FOUNDRY_URL_ALLOWLIST"
	}
	return al.envVar
}

func ParseAllowlist(raw string) Allowlist {
	return ParseAllowlistFor(raw, "Foundry URL", "FOUNDRY_URL_ALLOWLIST")
}

// ParseAllowlistFor takes hostnames (exact, case-insensitive), IPs and CIDRs. A
// lone "*" permits everything except a bad scheme and an always-blocked
// address. A malformed entry is ignored rather than fatal: an operator typo
// must not take the relay down, and ignoring it is always the more restrictive
// outcome.
func ParseAllowlistFor(raw, kind, envVar string) Allowlist {
	al := Allowlist{hosts: map[string]struct{}{}, kind: kind, envVar: envVar}
	for _, entry := range strings.Split(raw, ",") {
		entry = strings.ToLower(strings.TrimSpace(entry))
		if entry == "" {
			continue
		}
		if entry == "*" {
			al.allowAll = true
			continue
		}
		if p, err := netip.ParsePrefix(entry); err == nil {
			al.prefixes = append(al.prefixes, p.Masked())
			continue
		}
		if ip, err := netip.ParseAddr(entry); err == nil {
			ip = ip.Unmap()
			al.prefixes = append(al.prefixes, netip.PrefixFrom(ip, ip.BitLen()))
			continue
		}
		al.hosts[entry] = struct{}{}
	}
	return al
}

// PermitsHost reports whether the operator named this host, or "*". Validate
// admits such a host without the address policy. It only resolves the name to
// refuse an always-blocked address. Thus a caller that must know WHY a URL
// passed, by name or by address, asks here. It takes no lookup of its own.
func (al Allowlist) PermitsHost(hostname string) bool {
	if al.allowAll {
		return true
	}
	_, ok := al.hosts[strings.ToLower(hostname)]
	return ok
}

func (al Allowlist) permitsIP(ip netip.Addr) bool {
	if al.allowAll {
		return true
	}
	ip = ip.Unmap().WithZone("")
	for _, p := range al.prefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// AlwaysBlocked reports whether the IP is link-local (169.254.0.0/16,
// fe80::/10, link-local multicast) or the cloud metadata address
// fd00:ec2::254. No allowlist entry opens these: a Foundry or a webhook never
// lives there, and the cloud metadata service does.
func AlwaysBlocked(ip netip.Addr) bool {
	return alwaysBlockedReason(ip) != ""
}

// embeddedIPv4 gives the IPv4 address that an IPv6 transition form carries:
// NAT64 (64:ff9b::/96 and 64:ff9b:1::/48), 6to4 (2002::/16) and
// IPv4-compatible (::/96). A host
// with a NAT64 gateway or a 6to4 route sends such an address to the IPv4
// address it carries, thus the checks must judge that address too.
func embeddedIPv4(ip netip.Addr) (netip.Addr, bool) {
	if !ip.Is6() || ip.Is4In6() {
		return netip.Addr{}, false
	}
	b := ip.As16()
	switch {
	case nat64Prefix.Contains(ip), nat64LocalPrefix.Contains(ip):
		return netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]}), true
	case sixToFourPrefix.Contains(ip):
		return netip.AddrFrom4([4]byte{b[2], b[3], b[4], b[5]}), true
	case ipv4CompatPrefix.Contains(ip) && !ip.IsUnspecified() && !ip.IsLoopback():
		return netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]}), true
	}
	return netip.Addr{}, false
}

var (
	nat64Prefix      = netip.MustParsePrefix("64:ff9b::/96")
	nat64LocalPrefix = netip.MustParsePrefix("64:ff9b:1::/48")
	sixToFourPrefix  = netip.MustParsePrefix("2002::/16")
	ipv4CompatPrefix = netip.MustParsePrefix("::/96")
)

func alwaysBlockedReason(ip netip.Addr) string {
	ip = ip.Unmap().WithZone("")
	if v4, ok := embeddedIPv4(ip); ok {
		if reason := alwaysBlockedReason(v4); reason != "" {
			return reason + " in an IPv6 transition address"
		}
	}
	switch {
	case ip.IsLinkLocalUnicast():
		return "link-local address (cloud metadata range)"
	case ip.IsLinkLocalMulticast():
		return "link-local multicast address"
	case ip == cloudMetadataV6:
		return "cloud metadata address"
	}
	return ""
}

// zoneError refuses an address that has an IPv6 zone ID. A zone selects a
// network interface of the relay host. A Foundry or a webhook URL has no use
// for one, and no allowlist entry opens it.
func zoneError(ip netip.Addr) error {
	if ip.Zone() == "" {
		return nil
	}
	return fmt.Errorf("address %s has an IPv6 zone ID, which this relay never allows", ip)
}

func alwaysBlockedError(ip netip.Addr, reason string) error {
	return fmt.Errorf("address %s is a %s, which this relay never allows", ip.Unmap(), reason)
}

func checkResolvedAlwaysBlocked(hostname string, ips []netip.Addr) error {
	for _, ip := range ips {
		if reason := alwaysBlockedReason(ip); reason != "" {
			return fmt.Errorf("host %q resolves to %s (%s), which this relay never allows",
				hostname, ip.Unmap(), reason)
		}
	}
	return nil
}

// denyReason returns why the IP is blocked, or "" when it is publicly routable.
// An allowlist entry overrides it. Callers check alwaysBlockedReason first.
func denyReason(ip netip.Addr) string {
	// netip.Prefix.Contains is false for each address that has a zone.
	ip = ip.Unmap().WithZone("")
	if v4, ok := embeddedIPv4(ip); ok {
		if reason := denyReason(v4); reason != "" {
			return reason + " in an IPv6 transition address"
		}
	}
	switch {
	case ip.IsLoopback():
		return "loopback address"
	case ip.IsUnspecified():
		return "unspecified address"
	case ip.IsMulticast():
		return "multicast address"
	}
	for _, p := range alwaysDeniedPrefixes {
		if p.Contains(ip) {
			return "reserved address range " + p.String()
		}
	}
	if denyPrivateRanges.Load() {
		for _, p := range privateLANPrefixes {
			if p.Contains(ip) {
				return "private-network address"
			}
		}
	}
	return ""
}

// ScrubURLError hides the URL a *url.Error carries. The path of a Discord
// webhook URL is itself the secret, thus it must not reach a response body or
// the log.
func ScrubURLError(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return fmt.Errorf("%s request failed: %w", ue.Op, ue.Err)
	}
	return err
}

// Validate checks a URL against the SSRF policy; nil means safe to connect to.
//
// It resolves the host NOW. A rebinding attacker who controls the records can
// still change them before Chrome resolves again, and chromedp navigation cannot
// pin an address: see NewSafeHTTPClient for the paths that can.
func Validate(ctx context.Context, rawURL string, allowlist Allowlist) error {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("URL scheme %q is not allowed (only http and https)", u.Scheme)
	}

	hostname := u.Hostname()
	if hostname == "" {
		return fmt.Errorf("URL has no host")
	}

	if ip, err := netip.ParseAddr(hostname); err == nil {
		if reason := alwaysBlockedReason(ip); reason != "" {
			return alwaysBlockedError(ip, reason)
		}
		if err := zoneError(ip); err != nil {
			return err
		}
		if allowlist.permitsIP(ip) {
			return nil
		}
		if reason := denyReason(ip); reason != "" {
			return fmt.Errorf("host %s is a %s, which this relay does not allow as a %s "+
				"(add it to %s to permit it)", hostname, reason, allowlist.kindName(), allowlist.envVarName())
		}
		return nil
	}

	resolveCtx, cancel := context.WithTimeout(ctx, resolveTimeout)
	defer cancel()

	// A name the operator allowlisted may resolve anywhere but to an
	// always-blocked address. A failed lookup passes here: the dial check and
	// the headless response check still see the address.
	if allowlist.PermitsHost(hostname) {
		ips, err := lookupNetIP(resolveCtx, "ip", hostname)
		if err != nil {
			return nil
		}
		return checkResolvedAlwaysBlocked(hostname, ips)
	}

	// Every resolved address must be public: a hostile name can mix a public A
	// record with a private one.
	ips, err := lookupNetIP(resolveCtx, "ip", hostname)
	if err != nil {
		return fmt.Errorf("could not resolve host %q: %w", hostname, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("host %q did not resolve to any address", hostname)
	}
	if err := checkResolvedAlwaysBlocked(hostname, ips); err != nil {
		return err
	}
	for _, ip := range ips {
		if allowlist.permitsIP(ip) {
			continue
		}
		if reason := denyReason(ip); reason != "" {
			return fmt.Errorf("host %q resolves to %s (%s), which this relay does not allow as a %s "+
				"(add it to %s to permit it)", hostname, ip.Unmap(), reason, allowlist.kindName(), allowlist.envVarName())
		}
	}
	return nil
}

// CheckIP is the dial-time check, where only the resolved IP is in hand.
func CheckIP(ip netip.Addr, allowlist Allowlist) error {
	if reason := alwaysBlockedReason(ip); reason != "" {
		return alwaysBlockedError(ip, reason)
	}
	if err := zoneError(ip); err != nil {
		return err
	}
	if allowlist.permitsIP(ip) {
		return nil
	}
	if reason := denyReason(ip); reason != "" {
		return fmt.Errorf("address %s is a %s, which this relay does not allow", ip.Unmap(), reason)
	}
	return nil
}

// SafeDialContext resolves the host exactly once, checks every address, and
// dials only one that passed. The transport never re-resolves, so a record
// changed between check and connect cannot redirect the connection. An
// allowlisted hostname gets the always-blocked check only.
func SafeDialContext(allowlist Allowlist) func(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: resolveTimeout}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if ip, parseErr := netip.ParseAddr(host); parseErr == nil {
			if err := CheckIP(ip, allowlist); err != nil {
				return nil, err
			}
			return dialer.DialContext(ctx, network, addr)
		}
		named := allowlist.PermitsHost(host)

		resolveCtx, cancel := context.WithTimeout(ctx, resolveTimeout)
		defer cancel()
		ips, err := lookupNetIP(resolveCtx, "ip", host)
		if err != nil {
			return nil, fmt.Errorf("could not resolve host %q: %w", host, err)
		}
		if len(ips) == 0 {
			return nil, fmt.Errorf("host %q did not resolve to any address", host)
		}
		for _, ip := range ips {
			if named {
				if reason := alwaysBlockedReason(ip); reason != "" {
					return nil, fmt.Errorf("host %q resolves to a blocked address: %w", host, alwaysBlockedError(ip, reason))
				}
				continue
			}
			if err := CheckIP(ip, allowlist); err != nil {
				return nil, fmt.Errorf("host %q resolves to a blocked address: %w", host, err)
			}
		}
		var lastErr error
		for _, ip := range ips {
			conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
			if dialErr == nil {
				return conn, nil
			}
			lastErr = dialErr
		}
		return nil, lastErr
	}
}

// Shorter than Go's default of 10, so a hostile endpoint cannot spend relay time
// and connections on a long bounce.
const safeClientMaxRedirects = 5

// NewSafeHTTPClient is for destinations a user supplies or influences. Validate
// alone cannot protect these: it resolves, drops the answer and returns, leaving
// the transport free to re-resolve (DNS rebinding) or follow a redirect into
// denied address space. This client closes both gaps: SafeDialContext pins the
// resolved address, and every redirect hop is checked before it is followed, up
// to safeClientMaxRedirects.
//
// timeout bounds the whole request, redirects included. Callers should still
// Validate the first URL, so a bad destination gets a clear message up front.
func NewSafeHTTPClient(allowlist Allowlist, timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext: SafeDialContext(allowlist),
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= safeClientMaxRedirects {
				return fmt.Errorf("stopped after %d redirects", safeClientMaxRedirects)
			}
			if err := Validate(req.Context(), req.URL.String(), allowlist); err != nil {
				return fmt.Errorf("redirect blocked: %w", err)
			}
			return nil
		},
	}
}
