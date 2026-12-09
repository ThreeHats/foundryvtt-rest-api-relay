package middleware

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

const (
	// The __Host- prefix needs Secure=true and Path=/, so HTTPS only.
	AdminCookieNameSecure = "__Host-admin_token"
	// No prefix: a browser silently refuses __Host- without Secure.
	AdminCookieNameInsecure = "admin_token"
	AdminCSRFHeader         = "X-CSRF-Token"
	adminCookiePath         = "/" // __Host- requires Path=/
	DefaultAccessTTL        = 15 * time.Minute
	defaultRefreshWindow    = 7*time.Minute + 30*time.Second
)

func adminCookieName(secure bool) string {
	if secure {
		return AdminCookieNameSecure
	}
	return AdminCookieNameInsecure
}

// secureForRequest adds the Secure flag whenever the request itself arrived over
// TLS, so an HTTPS deployment is safe before the operator finds
// ADMIN_SECURE_COOKIES. A plain-HTTP request keeps the flag off, thus a LAN
// install still works. A spoofed X-Forwarded-Proto can only make the caller's own
// cookie stricter.
func secureForRequest(r *http.Request, cfg *AdminAuthConfig) bool {
	if cfg.SecureCookies || r.TLS != nil {
		return true
	}
	return strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

// adminCookie reads whichever of the two cookie names the browser holds. The
// name follows the Secure flag, which is set for each request.
func adminCookie(r *http.Request) (*http.Cookie, error) {
	if c, err := r.Cookie(AdminCookieNameSecure); err == nil && c.Value != "" {
		return c, nil
	}
	c, err := r.Cookie(AdminCookieNameInsecure)
	if err != nil || c.Value == "" {
		return nil, errors.New("no admin cookie")
	}
	return c, nil
}

type AdminClaims struct {
	Email        string `json:"email"`
	Role         string `json:"role"`
	SessionStart int64  `json:"session_start"` // unix seconds when session began
	SessionID    string `json:"sid"`           // stable across sliding refresh, thus revocable
	CSRFToken    string `json:"csrf"`
	jwt.RegisteredClaims
}

type adminCtxKey string

const AdminContextKey adminCtxKey = "adminUser"

func GetAdminUser(r *http.Request) *model.User {
	if v := r.Context().Value(AdminContextKey); v != nil {
		if u, ok := v.(*model.User); ok {
			return u
		}
	}
	return nil
}

type AdminAuthConfig struct {
	JWTSecret     []byte
	SessionMaxHrs int
	TokenTTL      time.Duration // JWT lifetime for each issuance. It is shorter in production for sliding-refresh security
	SecureCookies bool          // true adds the Secure cookie flag and the __Host- prefix, which need HTTPS. Set it with ADMIN_SECURE_COOKIES
}

func generateJTI() string {
	return uuid.New().String()
}

func generateCSRFToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// IssueAdminJWT returns the CSRF token; the caller must put it in the body.
func IssueAdminJWT(w http.ResponseWriter, r *http.Request, user *model.User, cfg *AdminAuthConfig) (string, error) {
	csrf, err := generateCSRFToken()
	if err != nil {
		return "", err
	}
	now := time.Now()
	ttl := cfg.TokenTTL
	if ttl <= 0 {
		ttl = DefaultAccessTTL
	}
	claims := AdminClaims{
		Email:        user.Email,
		Role:         user.Role,
		SessionStart: now.Unix(),
		SessionID:    generateJTI(),
		CSRFToken:    csrf,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userIDString(user.ID),
			ID:        generateJTI(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(cfg.JWTSecret)
	if err != nil {
		return "", err
	}
	secure := secureForRequest(r, cfg)
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName(secure),
		Value:    signed,
		Path:     adminCookiePath,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(ttl.Seconds()),
	})
	return csrf, nil
}

// ClearAdminCookie clears both names: the browser can hold either one.
func ClearAdminCookie(w http.ResponseWriter) {
	for _, c := range []struct {
		name   string
		secure bool
	}{
		{AdminCookieNameSecure, true}, // __Host- is invalid without Secure
		{AdminCookieNameInsecure, false},
	} {
		http.SetCookie(w, &http.Cookie{
			Name:     c.name,
			Value:    "",
			Path:     adminCookiePath,
			HttpOnly: true,
			Secure:   c.secure,
			SameSite: http.SameSiteStrictMode,
			MaxAge:   -1,
		})
	}
}

func RequireAdmin(db *database.DB, cfg *AdminAuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			cookie, err := adminCookie(r)
			if err != nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Admin authentication required")
				return
			}

			claims := &AdminClaims{}
			parsed, err := jwt.ParseWithClaims(cookie.Value, claims, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return cfg.JWTSecret, nil
			})
			if err != nil || !parsed.Valid {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid or expired admin session")
				return
			}

			// The jti rotates on each sliding refresh, thus a revoke denies the
			// session id. Old cookies carry no session id: the jti still counts.
			denied, err := isAdminTokenDenied(ctx, db, claims)
			if err != nil {
				log.Error().Err(err).Msg("admin auth: denylist check failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Authentication error")
				return
			}
			if denied {
				ClearAdminCookie(w)
				helpers.WriteError(w, http.StatusUnauthorized, "The relay revoked this session")
				return
			}

			sessionStart := time.Unix(claims.SessionStart, 0)
			maxSessionAge := time.Duration(cfg.SessionMaxHrs) * time.Hour
			if time.Since(sessionStart) > maxSessionAge {
				ClearAdminCookie(w)
				helpers.WriteError(w, http.StatusUnauthorized, "Session expired, please log in again")
				return
			}

			userID, err := parseUserID(claims.Subject)
			if err != nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid session")
				return
			}
			user, err := db.UserStore().FindByID(ctx, userID)
			if err != nil || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid session")
				return
			}
			if user.Role != "admin" {
				helpers.WriteError(w, http.StatusForbidden, "Admin access required")
				return
			}
			if user.Disabled {
				helpers.WriteError(w, http.StatusForbidden, "Account disabled")
				return
			}

			if isMutating(r.Method) {
				headerToken := r.Header.Get(AdminCSRFHeader)
				if headerToken == "" || subtle.ConstantTimeCompare([]byte(headerToken), []byte(claims.CSRFToken)) != 1 {
					helpers.WriteError(w, http.StatusForbidden, "CSRF token missing or invalid")
					return
				}
			}

			expiry := claims.ExpiresAt.Time
			if time.Until(expiry) < defaultRefreshWindow && time.Since(sessionStart) < maxSessionAge {
				if err := refreshAdminJWT(w, r, claims, cfg); err != nil {
					log.Warn().Err(err).Msg("admin auth: sliding refresh failed")
				}
			}

			backfillAccessLog(r, user.ID, "")
			rCtx := context.WithValue(r.Context(), AdminContextKey, user)
			next.ServeHTTP(w, r.WithContext(rCtx))
		})
	}
}

// refreshAdminJWT keeps the original session_start and CSRF token, so a session
// does not rotate its CSRF mid-flight.
func refreshAdminJWT(w http.ResponseWriter, r *http.Request, oldClaims *AdminClaims, cfg *AdminAuthConfig) error {
	ttl := cfg.TokenTTL
	if ttl <= 0 {
		ttl = DefaultAccessTTL
	}
	now := time.Now()
	newClaims := AdminClaims{
		Email:        oldClaims.Email,
		Role:         oldClaims.Role,
		SessionStart: oldClaims.SessionStart,
		SessionID:    oldClaims.SessionID,
		CSRFToken:    oldClaims.CSRFToken,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   oldClaims.Subject,
			ID:        generateJTI(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, newClaims)
	signed, err := token.SignedString(cfg.JWTSecret)
	if err != nil {
		return err
	}
	secure := secureForRequest(r, cfg)
	http.SetCookie(w, &http.Cookie{
		Name:     adminCookieName(secure),
		Value:    signed,
		Path:     adminCookiePath,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(ttl.Seconds()),
	})
	return nil
}

// isAdminTokenDenied checks the blanket denial of the account first, then the
// session id, then the jti for a cookie that predates the session id.
func isAdminTokenDenied(ctx context.Context, db *database.DB, claims *AdminClaims) (bool, error) {
	if claims.Subject != "" {
		entry, err := db.JWTDenylistStore().FindEntry(ctx, model.AdminBlanketDenyKey(claims.Subject))
		if err != nil {
			return false, err
		}
		// The row denies every session that began at or before it. A later login
		// makes a session that starts after the mark, thus it passes.
		if entry != nil && entry.CreatedAt.Valid &&
			claims.SessionStart <= entry.CreatedAt.Time.Unix() {
			return true, nil
		}
	}
	if claims.SessionID != "" {
		denied, err := db.JWTDenylistStore().IsDenied(ctx, claims.SessionID)
		if err != nil || denied {
			return denied, err
		}
	}
	if claims.ID == "" {
		return false, nil
	}
	return db.JWTDenylistStore().IsDenied(ctx, claims.ID)
}

// adminBlanketDenyTTL keeps a blanket denial past the longest admin session
// (ADMIN_SESSION_MAX_HOURS), so the cleanup job cannot drop it while a session
// it denies is alive. It is never shorter than 72 hours.
func adminBlanketDenyTTL(sessionMaxHours int) time.Duration {
	ttl := time.Duration(sessionMaxHours)*time.Hour + time.Hour
	if ttl < 72*time.Hour {
		return 72 * time.Hour
	}
	return ttl
}

// DenyAllAdminSessions revokes every admin session of one account that exists
// now. A later login is unaffected. Call it wherever the account loses its
// authority: a password change, a password reset, an operator revoke.
func DenyAllAdminSessions(ctx context.Context, db *database.DB, userID int64, sessionMaxHours int) error {
	return db.JWTDenylistStore().DenyAll(ctx,
		model.AdminBlanketDenyKey(userIDString(userID)),
		time.Now().Add(adminBlanketDenyTTL(sessionMaxHours)))
}

// DenyAdminJWT revokes the whole session, not one token of it. The sliding
// refresh mints a new jti each time, thus a jti-only denial leaves a stolen
// cookie free to refresh itself.
func DenyAdminJWT(r *http.Request, db *database.DB, cfg *AdminAuthConfig) error {
	cookie, err := adminCookie(r)
	if err != nil {
		return nil
	}
	claims := &AdminClaims{}
	_, err = jwt.ParseWithClaims(cookie.Value, claims, func(t *jwt.Token) (any, error) {
		return cfg.JWTSecret, nil
	})
	if err != nil {
		return nil // cannot parse it, thus it is already invalid
	}
	if claims.ExpiresAt == nil {
		return nil
	}

	id := claims.SessionID
	if id == "" {
		id = claims.ID // a cookie from before the session id
	}
	if id == "" {
		return nil
	}
	// The denial must outlive every refresh the session could still perform.
	expiry := claims.ExpiresAt.Time
	if claims.SessionStart > 0 && cfg.SessionMaxHrs > 0 {
		if end := time.Unix(claims.SessionStart, 0).Add(time.Duration(cfg.SessionMaxHrs) * time.Hour); end.After(expiry) {
			expiry = end
		}
	}
	return db.JWTDenylistStore().Add(r.Context(), id, expiry)
}

// ParseAdminCookie validates the cookie WITHOUT enforcing the admin role or
// loading the context.
func ParseAdminCookie(r *http.Request, cfg *AdminAuthConfig) (*AdminClaims, error) {
	cookie, err := adminCookie(r)
	if err != nil {
		return nil, err
	}
	claims := &AdminClaims{}
	parsed, err := jwt.ParseWithClaims(cookie.Value, claims, func(t *jwt.Token) (any, error) {
		return cfg.JWTSecret, nil
	})
	if err != nil || !parsed.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

func isMutating(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

func userIDString(id int64) string {
	return strconv.FormatInt(id, 10)
}

func parseUserID(s string) (int64, error) {
	return strconv.ParseInt(s, 10, 64)
}
