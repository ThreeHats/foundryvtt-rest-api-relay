package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/rs/zerolog/log"
)

// AdminIPAllowlist guards the /admin routes with a list of IPs and CIDRs.
//
// An empty list lets everything through, in production too. The admin routes
// have their own gates (a JWT session cookie, CSRF on each mutating method,
// and a login slow-down), thus the allowlist is a second layer there. A
// self-hoster who sets APP_ENV=production must not lose the admin panel to an
// unset variable.
//
// A list that has entries, none of them valid, refuses every request. The
// operator asked for a limit, thus a typing error must not open the panel to
// all addresses. A list with some valid entries uses those.
//
// It reads r.RemoteAddr ONLY. On Fly.io FlyClientIP has already set that from
// Fly-Client-IP, and behind a trusted proxy TrustedProxyIP has set it from
// the header of the proxy. Reading a header here would let a client of a
// directly-exposed relay spoof its IP.
func AdminIPAllowlist(allowedCSV string) func(http.Handler) http.Handler {
	allowed := parseAllowlist(allowedCSV)
	empty := len(allowed.exact) == 0 && len(allowed.cidrs) == 0
	if empty && allowed.invalid > 0 {
		log.Error().Int("invalidEntries", allowed.invalid).
			Msg("admin: ADMIN_ALLOWED_IPS has no valid entry. The relay refuses every /admin request. Correct the value, or remove the variable to allow all addresses")
		return func(http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				helpers.WriteError(w, http.StatusForbidden, "Access denied")
			})
		}
	}
	return func(next http.Handler) http.Handler {
		if empty {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			if ip == nil {
				helpers.WriteError(w, http.StatusForbidden, "Access denied")
				return
			}
			if !allowed.contains(ip) {
				log.Warn().Str("ip", ip.String()).Str("path", r.URL.Path).Msg("admin: blocked by IP allowlist")
				helpers.WriteError(w, http.StatusForbidden, "Access denied")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type ipAllowlist struct {
	exact map[string]struct{}
	cidrs []*net.IPNet
	// invalid counts the entries that are not an IP and not a CIDR.
	invalid int
}

func (a *ipAllowlist) contains(ip net.IP) bool {
	if _, ok := a.exact[ip.String()]; ok {
		return true
	}
	for _, c := range a.cidrs {
		if c.Contains(ip) {
			return true
		}
	}
	return false
}

func parseAllowlist(csv string) *ipAllowlist {
	result := &ipAllowlist{exact: make(map[string]struct{})}
	if csv == "" {
		return result
	}
	for _, raw := range strings.Split(csv, ",") {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		if strings.Contains(entry, "/") {
			_, cidr, err := net.ParseCIDR(entry)
			if err != nil {
				log.Warn().Str("entry", entry).Err(err).Msg("admin: invalid CIDR in ADMIN_ALLOWED_IPS")
				result.invalid++
				continue
			}
			result.cidrs = append(result.cidrs, cidr)
			continue
		}
		ip := net.ParseIP(entry)
		if ip == nil {
			log.Warn().Str("entry", entry).Msg("admin: invalid IP in ADMIN_ALLOWED_IPS")
			result.invalid++
			continue
		}
		result.exact[ip.String()] = struct{}{}
		// One loopback entry accepts both forms: "localhost" resolves to ::1 for
		// some clients and 127.0.0.1 for most browsers.
		if ip.IsLoopback() {
			result.exact["127.0.0.1"] = struct{}{}
			result.exact["::1"] = struct{}{}
		}
	}
	return result
}

func clientIP(r *http.Request) net.IP {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		if ip := net.ParseIP(r.RemoteAddr); ip != nil {
			return ip
		}
		return nil
	}
	return net.ParseIP(host)
}
