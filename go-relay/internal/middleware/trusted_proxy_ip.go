package middleware

import (
	"net"
	"net/http"
	"strings"
)

// TrustedProxyIP sets r.RemoteAddr from the header of the one reverse proxy in
// front of a self-hosted relay (TRUST_PROXY=true).
//
// It takes the last entry of X-Forwarded-For only. A proxy appends the address
// that it saw to the list, thus the last entry is the only one that the client
// did not write. It does not read True-Client-IP: no common self-hosted proxy
// sets it, thus it would always be the word of the client.
//
// It does not read X-Real-IP. A proxy that sets only X-Real-IP passes the
// X-Forwarded-For of the client through, thus the relay cannot tell the two
// cases apart, and a fallback would let the client choose its address.
//
// The request keeps the address of the connection when the header is absent
// or the value is not an IP address.
//
// The header is safe only when each request comes through the proxy and the
// proxy appends to it. A client that reaches the relay port directly can send
// it.
func TrustedProxyIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ip := trustedProxyClientIP(r.Header); ip != nil {
			r.RemoteAddr = ip.String()
		}
		next.ServeHTTP(w, r)
	})
}

func trustedProxyClientIP(h http.Header) net.IP {
	if lines := h.Values("X-Forwarded-For"); len(lines) > 0 {
		// A proxy can append to the last line or add a line of its own. The
		// last entry of the last line is the one of the proxy in both cases.
		last := lines[len(lines)-1]
		if i := strings.LastIndexByte(last, ','); i >= 0 {
			last = last[i+1:]
		}
		return parseForwardedAddr(last)
	}
	return nil
}

// parseForwardedAddr reads one address. Some proxies add the client port.
func parseForwardedAddr(value string) net.IP {
	value = strings.TrimSpace(value)
	if ip := net.ParseIP(value); ip != nil {
		return ip
	}
	host, _, err := net.SplitHostPort(value)
	if err != nil {
		return nil
	}
	return net.ParseIP(host)
}
