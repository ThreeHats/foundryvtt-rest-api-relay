package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// flyProxyPrefix holds the address that the Fly.io proxy uses when it connects
// to a machine: the host side of the private IPv4 link of the machine. A peer
// on the private network (6PN, fdaa::/16) or on WireGuard connects from its own
// fdaa address, never from this range.
var flyProxyPrefix = netip.MustParsePrefix("172.16.0.0/12")

// forwardedIPHeader carries the signature of Fly-Client-IP on a request that a
// peer instance forwards over 6PN. Its value is "<unix seconds>.<hex HMAC>".
const forwardedIPHeader = "X-Relay-Client-IP-Sig"

// forwardSigMaxAge is how long a forward signature stays valid. A forward
// reaches the peer at once, thus a captured signature is soon of no use.
const forwardSigMaxAge = 60 * time.Second

// forwardIPKey signs the client address of a forwarded request. Each instance
// of a fleet derives it from the shared ADMIN_JWT_SECRET.
var forwardIPKey atomic.Pointer[[]byte]

// SetForwardSecret sets the key that signs the client address of forwarded
// requests. Call it once, at startup.
func SetForwardSecret(secret string) {
	if secret == "" {
		forwardIPKey.Store(nil)
		return
	}
	sum := sha256.Sum256([]byte("relay-forwarded-client-ip:" + secret))
	key := sum[:]
	forwardIPKey.Store(&key)
}

func forwardMAC(ip, ts string) string {
	key := forwardIPKey.Load()
	if key == nil {
		return ""
	}
	mac := hmac.New(sha256.New, *key)
	mac.Write([]byte(ip + "|" + ts))
	return hex.EncodeToString(mac.Sum(nil))
}

// signForwardedIP signs the address with the time of now.
func signForwardedIP(ip string, now time.Time) string {
	ts := strconv.FormatInt(now.Unix(), 10)
	mac := forwardMAC(ip, ts)
	if mac == "" {
		return ""
	}
	return ts + "." + mac
}

// SetForwardedClientIP writes the client address of r into a request that this
// instance forwards to a peer, with its signature. It replaces the values that
// the client sent.
func SetForwardedClientIP(proxyReq *http.Request, r *http.Request) {
	proxyReq.Header.Del(forwardedIPHeader)
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	sig := ""
	if ip != nil {
		sig = signForwardedIP(ip.String(), time.Now())
	}
	if sig == "" {
		proxyReq.Header.Del("Fly-Client-IP")
		return
	}
	proxyReq.Header.Set("Fly-Client-IP", ip.String())
	proxyReq.Header.Set(forwardedIPHeader, sig)
}

// FlyClientIP sets r.RemoteAddr from the Fly-Client-IP header, which the Fly.io
// proxy writes on each public request. It reads no other header: the proxy
// keeps the X-Forwarded-For, X-Real-IP and True-Client-IP values that a client
// sends, thus a client can put any address in them.
//
// It trusts the header in two cases only: the connection comes from the Fly
// proxy, or a peer instance forwarded the request and signed the address. A
// peer on the private network can send any header, thus its request keeps its
// own address.
func FlyClientIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := net.ParseIP(strings.TrimSpace(r.Header.Get("Fly-Client-IP")))
		if ip != nil && (fromFlyProxy(r.RemoteAddr) || forwardedIPSigned(ip.String(), r.Header.Get(forwardedIPHeader), time.Now())) {
			r.RemoteAddr = ip.String()
		}
		next.ServeHTTP(w, r)
	})
}

func fromFlyProxy(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	return flyProxyPrefix.Contains(addr.Unmap())
}

func forwardedIPSigned(ip, sig string, now time.Time) bool {
	ts, mac, ok := strings.Cut(sig, ".")
	if !ok {
		return false
	}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return false
	}
	if age := now.Sub(time.Unix(sec, 0)); age > forwardSigMaxAge || age < -forwardSigMaxAge {
		return false
	}
	want := forwardMAC(ip, ts)
	return want != "" && hmac.Equal([]byte(mac), []byte(want))
}
