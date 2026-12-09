package middleware

import (
	"context"
	"math"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/rs/zerolog/log"
	"golang.org/x/time/rate"
)

func getEnvInt(key string, fallback int) int {
	return config.EnvInt(key, fallback)
}

type keyState struct {
	lim      *rate.Limiter
	lastSeen time.Time
}

// RateLimiter keeps one token bucket per IP or API key. O(1) per request.
type RateLimiter struct {
	mu      sync.Mutex
	keys    map[string]*keyState
	r       rate.Limit // tokens each second
	burst   int        // max burst (= window max)
	message string
}

// max requests per window, as a bucket of rate max/window and burst max, so the
// steady-state throughput matches a sliding window.
func NewRateLimiter(ctx context.Context, window time.Duration, max int, message string) *RateLimiter {
	var r rate.Limit
	if max <= 0 {
		r = rate.Inf // no limit. Middleware and APIKeyMiddleware skip the check anyway
	} else {
		r = rate.Every(window / time.Duration(max))
	}
	rl := &RateLimiter{
		keys:    make(map[string]*keyState),
		r:       r,
		burst:   max,
		message: message,
	}
	go func() {
		ticker := time.NewTicker(window)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				rl.cleanup(window)
			case <-ctx.Done():
				return
			}
		}
	}()
	return rl
}

func (rl *RateLimiter) allow(key string) bool {
	allowed, _, _ := rl.allowInfo(key)
	return allowed
}

// allowInfo also returns the X-RateLimit-* numbers: tokens left after this
// request, and the unix time the full allowance returns.
func (rl *RateLimiter) allowInfo(key string) (allowed bool, remaining int, reset int64) {
	rl.mu.Lock()
	ks, ok := rl.keys[key]
	if !ok {
		ks = &keyState{lim: rate.NewLimiter(rl.r, rl.burst)}
		rl.keys[key] = ks
	}
	ks.lastSeen = time.Now()
	allowed = ks.lim.Allow()
	tokens := ks.lim.Tokens()
	rl.mu.Unlock()

	remaining = int(tokens)
	if remaining < 0 {
		remaining = 0
	}

	now := time.Now()
	reset = now.Unix()
	if rl.r > 0 && rl.r != rate.Inf {
		deficit := float64(rl.burst) - tokens
		if deficit > 0 {
			reset = now.Add(time.Duration(deficit / float64(rl.r) * float64(time.Second))).Unix()
		}
	}
	return allowed, remaining, reset
}

func (rl *RateLimiter) retryAfterSeconds() int {
	if rl.r <= 0 || rl.r == rate.Inf {
		return 0
	}
	secs := int(math.Ceil(1 / float64(rl.r)))
	if secs < 1 {
		secs = 1
	}
	return secs
}

func (rl *RateLimiter) setRateLimitHeaders(w http.ResponseWriter, remaining int, reset int64) {
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(rl.burst))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
	w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset, 10))
}

func (rl *RateLimiter) cleanup(window time.Duration) {
	cutoff := time.Now().Add(-window)
	rl.mu.Lock()
	for key, ks := range rl.keys {
		if ks.lastSeen.Before(cutoff) {
			delete(rl.keys, key)
		}
	}
	rl.mu.Unlock()
}

// Middleware limits per remote IP. A max of 0 or less disables it.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	if rl.burst <= 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Host only: RemoteAddr is "host:port", so keying on it whole would hand
		// every new TCP connection a fresh bucket.
		ip := r.RemoteAddr
		if host, _, err := net.SplitHostPort(ip); err == nil {
			ip = host
		}
		if !rl.allow(IPLimitKey(ip)) {
			log.Warn().Str("ip", ip).Str("path", r.URL.Path).Msg("Rate limit exceeded")
			helpers.WriteJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": rl.message,
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// IPLimitKey gives the bucket key for one caller address. One IPv6 customer
// holds a /64 network, thus a key of the full address would give that customer
// a new bucket for each of its addresses. Each count by source address uses
// it: the limiters, the admin login slow-down and the alert counters.
func IPLimitKey(host string) string {
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String()
	}
	prefix, err := addr.WithZone("").Prefix(64)
	if err != nil {
		return host
	}
	return prefix.String()
}

// APIKeyMiddleware limits per API key. A max of 0 or less disables it.
func (rl *RateLimiter) APIKeyMiddleware(next http.Handler) http.Handler {
	if rl.burst <= 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			next.ServeHTTP(w, r)
			return
		}

		allowed, remaining, reset := rl.allowInfo(apiKey)
		rl.setRateLimitHeaders(w, remaining, reset)

		if !allowed {
			log.Warn().Str("path", r.URL.Path).Msg("API key rate limit exceeded")
			// The prefix, never the key: the tracker holds its map keys for the
			// life of the process.
			if alerts.Track("ratelimit:"+keyPrefix(apiKey), 10, 5*time.Minute, 30*time.Minute) {
				alerts.Fire(alerts.Event{
					Type:     alerts.TypeRateLimitBurst,
					Severity: "warning",
					Message:  "API key hit rate limit 10+ times in 5 minutes",
					Details:  map[string]any{"path": r.URL.Path},
				})
			}
			w.Header().Set("Retry-After", strconv.Itoa(rl.retryAfterSeconds()))
			helpers.WriteJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": rl.message,
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Each starts at a default; InitRateLimiters resets them once .env is loaded.
var (
	AuthRateLimiter              *RateLimiter
	PasswordResetRateLimiter     *RateLimiter
	AccountManagementRateLimiter *RateLimiter
	APIKeyRateLimiter            *RateLimiter
	PairingRateLimiter           *RateLimiter
	KeyRequestRateLimiter        *RateLimiter
	// 60/min per IP is far above real need (the module calls this once per page
	// load) but still blocks a scripted clientId enumeration.
	ProbeRateLimiter *RateLimiter
)

func init() {
	ctx := context.Background()
	AuthRateLimiter = NewRateLimiter(ctx, 15*time.Minute, 5,
		"Too many authentication attempts from this IP, please try again after 15 minutes")
	PasswordResetRateLimiter = NewRateLimiter(ctx, 1*time.Hour, 3,
		"Too many password reset attempts from this IP, please try again later")
	AccountManagementRateLimiter = NewRateLimiter(ctx, 1*time.Hour, 10,
		"Too many account management requests from this IP, please try again later")
	APIKeyRateLimiter = NewRateLimiter(ctx, 1*time.Minute, 300,
		"Too many API requests, please slow down")
	PairingRateLimiter = NewRateLimiter(ctx, 15*time.Minute, 10,
		"Too many pairing attempts from this IP, please try again later")
	KeyRequestRateLimiter = NewRateLimiter(ctx, 15*time.Minute, 20,
		"Too many key request attempts from this IP, please try again later")
	ProbeRateLimiter = NewRateLimiter(ctx, 1*time.Minute, 60,
		"Too many active-connection probes from this IP, please slow down")
}

// InitRateLimiters must run after godotenv.Load().
func InitRateLimiters(ctx context.Context) {
	AuthRateLimiter = NewRateLimiter(ctx, 15*time.Minute, getEnvInt("AUTH_RATE_LIMIT", 5),
		"Too many authentication attempts from this IP, please try again after 15 minutes")
	PasswordResetRateLimiter = NewRateLimiter(ctx, 1*time.Hour, getEnvInt("PASSWORD_RESET_RATE_LIMIT", 3),
		"Too many password reset attempts from this IP, please try again later")
	AccountManagementRateLimiter = NewRateLimiter(ctx, 1*time.Hour, getEnvInt("ACCOUNT_MGMT_RATE_LIMIT", 10),
		"Too many account management requests from this IP, please try again later")
	APIKeyRateLimiter = NewRateLimiter(ctx, 1*time.Minute, getEnvIntWithFallback("PER_MINUTE_REQUEST_LIMIT", "API_KEY_RATE_LIMIT", 300),
		"Too many API requests, please slow down")
	PairingRateLimiter = NewRateLimiter(ctx, 15*time.Minute, getEnvInt("PAIRING_RATE_LIMIT", 10),
		"Too many pairing attempts from this IP, please try again later")
	KeyRequestRateLimiter = NewRateLimiter(ctx, 15*time.Minute, getEnvInt("KEY_REQUEST_RATE_LIMIT", 20),
		"Too many key request attempts from this IP, please try again later")
	ProbeRateLimiter = NewRateLimiter(ctx, 1*time.Minute, getEnvInt("PROBE_RATE_LIMIT", 60),
		"Too many active-connection probes from this IP, please slow down")
}

func getEnvIntWithFallback(key, fallbackKey string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	if val := os.Getenv(fallbackKey); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
