package handler

import (
	"context"
	crypto_rand "crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
	"github.com/stripe/stripe-go/v78"
	stripeSubscription "github.com/stripe/stripe-go/v78/subscription"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

var (
	upperCase = regexp.MustCompile(`[A-Z]`)
	lowerCase = regexp.MustCompile(`[a-z]`)
	digitRe   = regexp.MustCompile(`[0-9]`)
)

func validatePassword(password string) (bool, string) {
	if len(password) < 8 {
		return false, "Password must be at least 8 characters long"
	}
	if !upperCase.MatchString(password) {
		return false, "Password must contain at least one uppercase letter"
	}
	if !lowerCase.MatchString(password) {
		return false, "Password must contain at least one lowercase letter"
	}
	if !digitRe.MatchString(password) {
		return false, "Password must contain at least one number"
	}
	return true, ""
}

// sourceIP returns the host part of RemoteAddr. RemoteAddr is "host:port", thus
// a key built from it whole is new for every connection, and no counter that
// uses it can ever reach its threshold.
func sourceIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// sourceKey gives the key under which a counter counts the source of a
// request: the address for IPv4, the /64 network for IPv6.
func sourceKey(r *http.Request) string {
	return middleware.IPLimitKey(sourceIP(r))
}

func parseBody(r *http.Request) (map[string]any, error) {
	var body map[string]any
	if r.Body != nil {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read request body: %w", err)
		}
		if len(data) > 0 {
			if err := json.Unmarshal(data, &body); err != nil {
				return nil, fmt.Errorf("invalid JSON: %w", err)
			}
		}
	}
	return body, nil
}

func bodyStr(body map[string]any, key string) string {
	v, _ := body[key].(string)
	return v
}

// parseEndpointPatterns validates each pattern and joins them for storage. An
// absent, null or empty field yields an invalid NullString: no restriction.
func parseEndpointPatterns(body map[string]any, field string) (sql.NullString, string) {
	raw, exists := body[field]
	if !exists || raw == nil {
		return sql.NullString{}, ""
	}
	arr, ok := raw.([]any)
	if !ok {
		return sql.NullString{}, fmt.Sprintf("%s must be an array of endpoint path patterns", field)
	}
	patterns := make([]string, 0, len(arr))
	for _, v := range arr {
		s, ok := v.(string)
		if !ok {
			return sql.NullString{}, fmt.Sprintf("%s entries must be strings", field)
		}
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if msg := model.ValidateEndpointPattern(s); msg != "" {
			return sql.NullString{}, fmt.Sprintf("%s: %s", field, msg)
		}
		patterns = append(patterns, s)
	}
	if len(patterns) == 0 {
		return sql.NullString{}, ""
	}
	return sql.NullString{String: strings.Join(patterns, ","), Valid: true}, ""
}

// lookupUserByAuth writes a 401 and returns nil without a valid Bearer token.
// A disabled account gets a 403.
func lookupUserByAuth(w http.ResponseWriter, r *http.Request, db *database.DB) *model.User {
	ctx := r.Context()

	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		rawToken := strings.TrimPrefix(auth, "Bearer ")
		hash := model.HashSessionToken(rawToken)
		session, err := db.SessionStore().FindByTokenHash(ctx, hash)
		if err != nil || session == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid or expired session")
			return nil
		}
		user, err := db.UserStore().FindByID(ctx, session.UserID)
		if err != nil || user == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "User not found")
			return nil
		}
		if user.Disabled {
			helpers.WriteError(w, http.StatusForbidden, "Account disabled")
			return nil
		}
		return user
	}

	helpers.WriteError(w, http.StatusUnauthorized, "Session required")
	return nil
}

// cleanUpDeletedKey ends what a deleted scoped key leaves behind: its cached
// auth entry, its WebSocket connections and event streams, and its webhooks.
// Call it after the key row is gone. It does not stop when the caller closes
// the connection: no key can delete these webhooks later.
func cleanUpDeletedKey(ctx context.Context, db *database.DB, userID, keyID int64, closeReason string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	// Without this the deleted key authenticates until its entry expires.
	middleware.InvalidateCachedAuthForUser(userID)
	ws.CloseClientAPIConnectionsForScopedKey(keyID, 4002, closeReason)
	if n, err := db.WebhookStore().DeleteByApiKey(cleanupCtx, keyID); err != nil {
		log.Warn().Err(err).Int64("keyId", keyID).Msg("Failed to delete the webhooks of a deleted API key")
	} else if n > 0 {
		log.Info().Int64("deleted", n).Int64("keyId", keyID).Msg("Deleted the webhooks of a deleted API key")
	}
}

func AuthRouter(db *database.DB, cfg *config.Config, manager *ws.ClientManager) chi.Router {
	r := chi.NewRouter()

	r.With(middleware.AuthRateLimiter.Middleware).Post("/register", func(w http.ResponseWriter, r *http.Request) {
		// DISABLE_REGISTRATION is the permanent setting. The switch on the Ops
		// tab of the admin panel does the same until the relay starts again.
		if cfg.DisableRegistration || FeatureFlags.Get("disable_registration") {
			helpers.WriteError(w, http.StatusForbidden, "Registration is disabled on this server")
			return
		}

		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		email := bodyStr(body, "email")
		password := bodyStr(body, "password")

		if email == "" || password == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Email and password are required")
			return
		}

		if msg := helpers.ValidateEmailForRegistration(email); msg != "" {
			helpers.WriteError(w, http.StatusBadRequest, msg)
			return
		}

		if valid, errMsg := validatePassword(password); !valid {
			helpers.WriteError(w, http.StatusBadRequest, errMsg)
			return
		}

		ctx := r.Context()
		existing, _ := db.UserStore().FindByEmail(ctx, email)
		if existing != nil {
			helpers.WriteError(w, http.StatusConflict, "User already exists")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Registration failed")
			return
		}

		apiKey, err := model.GenerateAPIKey()
		if err != nil {
			log.Error().Err(err).Msg("Failed to generate API key")
			helpers.WriteError(w, http.StatusInternalServerError, "Internal server error")
			return
		}

		user := &model.User{
			Email:              email,
			Password:           string(hash),
			APIKey:             apiKey,
			EmailVerified:      true, // default: verified (overridden below if SMTP configured)
			SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		}

		var rawVerifyToken string
		if cfg.SMTPHost != "" {
			user.EmailVerified = false

			tokenBytes := make([]byte, 32)
			if _, err := crypto_rand.Read(tokenBytes); err != nil {
				log.Error().Err(err).Msg("Failed to generate verification token")
				helpers.WriteError(w, http.StatusInternalServerError, "Registration failed")
				return
			}
			rawVerifyToken = hex.EncodeToString(tokenBytes)
			hashSum := sha256.Sum256([]byte(rawVerifyToken))
			tokenHash := hex.EncodeToString(hashSum[:])

			user.VerificationTokenHash = sql.NullString{String: tokenHash, Valid: true}
			expiresAt := model.NewSQLiteTime(time.Now().Add(24 * time.Hour))
			user.VerificationTokenExpiresAt = &expiresAt
		}

		if err := db.UserStore().Create(ctx, user); err != nil {
			log.Error().Err(err).Msg("Registration error")
			helpers.WriteError(w, http.StatusInternalServerError, "Registration failed")
			return
		}
		alerts.Fire(alerts.Event{
			Type:     alerts.TypeNewUserRegistration,
			Severity: "info",
			Message:  "New user registered",
			Details:  map[string]any{"userId": user.ID},
		})
		if ip := sourceIP(r); alerts.Track("reg_ip:"+sourceKey(r), 3, 1*time.Hour, 4*time.Hour) {
			alerts.Fire(alerts.Event{
				Type:     alerts.TypeRegistrationSpike,
				Severity: "warning",
				Message:  "3+ new accounts registered from the same IP within 1 hour",
				Details:  map[string]any{"ip": ip},
			})
		}

		if cfg.SMTPHost != "" && rawVerifyToken != "" {
			service.SendVerificationEmail(cfg, email, rawVerifyToken)
		}

		// This response carries no master key: the plaintext never leaves the
		// relay. The account calls the API with a scoped key it creates later.
		rawSessionToken, sessionHash, err := model.GenerateSessionToken()
		if err != nil {
			log.Error().Err(err).Msg("Failed to generate session token on register")
			helpers.WriteError(w, http.StatusInternalServerError, "Registration failed")
			return
		}
		session := &model.Session{
			UserID:    user.ID,
			TokenHash: sessionHash,
			ExpiresAt: model.NewSQLiteTime(time.Now().Add(30 * 24 * time.Hour)),
		}
		if ua := r.Header.Get("User-Agent"); ua != "" {
			session.UserAgent = sql.NullString{String: ua, Valid: true}
		}
		if r.RemoteAddr != "" {
			session.IPAddress = sql.NullString{String: r.RemoteAddr, Valid: true}
		}
		_ = db.SessionStore().Create(ctx, session)

		resp := map[string]any{
			"id":                 user.ID,
			"email":              user.Email,
			"emailVerified":      user.EmailVerified,
			"createdAt":          user.CreatedAt,
			"subscriptionStatus": "free",
			"sessionToken":       rawSessionToken,
			"sessionExpiresAt":   session.ExpiresAt,
		}
		// The verification token is NOT returned: the whole point of verification is
		// that only the mailbox holder can present it.
		helpers.WriteJSON(w, http.StatusCreated, resp)
	})

	r.Get("/verify", func(w http.ResponseWriter, r *http.Request) {
		writeVerifyPage := func(status int, title, heading, body string, isError bool) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(status)
			color := "#4CAF50"
			if isError {
				color = "#e74c3c"
			}
			fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>%s</title>
<style>body{font-family:Arial,sans-serif;display:flex;align-items:center;justify-content:center;min-height:100vh;margin:0;background:#1a1a2e}
.card{background:#fff;border-radius:8px;padding:40px;max-width:420px;width:90%%;text-align:center;box-shadow:0 4px 20px rgba(0,0,0,.3)}
h2{color:%s;margin-top:0}p{color:#555;line-height:1.5}
a{display:inline-block;margin-top:16px;padding:10px 24px;background:%s;color:#fff;text-decoration:none;border-radius:4px}</style>
</head>
<body><div class="card"><h2>%s</h2><p>%s</p><a href="/">Go to App</a></div></body>
</html>`, title, color, color, heading, body)
		}

		rawToken := r.URL.Query().Get("token")
		if rawToken == "" {
			writeVerifyPage(http.StatusBadRequest, "Verification Failed", "Verification Failed", "No verification token was provided.", true)
			return
		}

		hashSum := sha256.Sum256([]byte(rawToken))
		tokenHash := hex.EncodeToString(hashSum[:])

		ctx := r.Context()

		users := db.UserStore()
		sqlStore, ok := users.(*model.SQLUserStore)
		if !ok {
			writeVerifyPage(http.StatusInternalServerError, "Verification Failed", "Something Went Wrong", "Please try again later.", true)
			return
		}

		user := &model.User{}
		col := func(name string) string { return model.Col(sqlStore.DBType, name) }
		tableName := `"Users"`
		if sqlStore.DBType == "sqlite" {
			tableName = "Users"
		}
		query := fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", tableName, col("verification_token_hash"))
		err := sqlStore.DB.GetContext(ctx, user, query, tokenHash)
		if err != nil {
			writeVerifyPage(http.StatusBadRequest, "Verification Failed", "Invalid or Expired Link", "This verification link is invalid or has already been used.", true)
			return
		}

		if user.VerificationTokenExpiresAt != nil && user.VerificationTokenExpiresAt.Valid &&
			time.Now().After(user.VerificationTokenExpiresAt.Time) {
			writeVerifyPage(http.StatusBadRequest, "Verification Failed", "Link Expired", "This verification link has expired. Please request a new one.", true)
			return
		}

		if user.EmailVerified {
			writeVerifyPage(http.StatusOK, "Already Verified", "Already Verified", "Your email address has already been verified.", false)
			return
		}

		user.EmailVerified = true
		user.VerificationTokenHash = sql.NullString{}
		user.VerificationTokenExpiresAt = nil
		if err := db.UserStore().Update(ctx, user); err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to verify email")
			writeVerifyPage(http.StatusInternalServerError, "Verification Failed", "Something Went Wrong", "Please try again later.", true)
			return
		}

		log.Info().Int64("userId", user.ID).Msg("Email verified successfully")
		writeVerifyPage(http.StatusOK, "Email Verified", "Email Verified!", "Your email address has been verified. You can now use your account.", false)
	})

	r.With(middleware.AuthRateLimiter.Middleware).Post("/resend-verification", func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if len(header) <= len(prefix) || header[:len(prefix)] != prefix {
			helpers.WriteError(w, http.StatusUnauthorized, "Bearer token required")
			return
		}
		rawToken := header[len(prefix):]
		hash := model.HashSessionToken(rawToken)

		ctx := r.Context()
		session, err := db.SessionStore().FindByTokenHash(ctx, hash)
		if err != nil || session == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid session")
			return
		}
		user, err := db.UserStore().FindByID(ctx, session.UserID)
		if err != nil || user == nil {
			helpers.WriteError(w, http.StatusNotFound, "User not found")
			return
		}

		if user.EmailVerified {
			helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Email is already verified"})
			return
		}

		if cfg.SMTPHost == "" {
			helpers.WriteError(w, http.StatusServiceUnavailable, "Email service is not configured")
			return
		}

		tokenBytes := make([]byte, 32)
		if _, err := crypto_rand.Read(tokenBytes); err != nil {
			log.Error().Err(err).Msg("Failed to generate verification token")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to resend verification")
			return
		}
		newVerifyToken := hex.EncodeToString(tokenBytes)
		hashSum := sha256.Sum256([]byte(newVerifyToken))
		tokenHash := hex.EncodeToString(hashSum[:])

		user.VerificationTokenHash = sql.NullString{String: tokenHash, Valid: true}
		expiresAt := model.NewSQLiteTime(time.Now().Add(24 * time.Hour))
		user.VerificationTokenExpiresAt = &expiresAt

		if err := db.UserStore().Update(ctx, user); err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to update verification token")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to resend verification")
			return
		}

		service.SendVerificationEmail(cfg, user.Email, newVerifyToken)

		log.Info().Int64("userId", user.ID).Msg("Verification email resent")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Verification email sent"})
	})

	r.With(middleware.AuthRateLimiter.Middleware).Post("/login", func(w http.ResponseWriter, r *http.Request) {
		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		email := bodyStr(body, "email")
		password := bodyStr(body, "password")

		if email == "" || password == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Email and password are required")
			return
		}

		ctx := r.Context()
		user, err := db.UserStore().FindByEmail(ctx, email)
		if err != nil || user == nil {
			ip := sourceIP(r)
			if alerts.Track("failed_auth:"+sourceKey(r), 5, 10*time.Minute, 30*time.Minute) {
				alerts.Fire(alerts.Event{
					Type:     alerts.TypeFailedAuthSpike,
					Severity: "critical",
					Message:  "5+ failed login attempts from the same IP in 10 minutes",
					Details:  map[string]any{"ip": ip},
				})
			}
			log.Warn().Str("ip", ip).Msg("Login failed: invalid credentials")
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			ip := sourceIP(r)
			if alerts.Track("failed_auth:"+sourceKey(r), 5, 10*time.Minute, 30*time.Minute) {
				alerts.Fire(alerts.Event{
					Type:     alerts.TypeFailedAuthSpike,
					Severity: "critical",
					Message:  "5+ failed login attempts from the same IP in 10 minutes",
					Details:  map[string]any{"ip": ip},
				})
			}
			log.Warn().Str("ip", ip).Msg("Login failed: invalid credentials")
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		rawSessionToken, sessionHash, err := model.GenerateSessionToken()
		if err != nil {
			log.Error().Err(err).Msg("Failed to generate session token")
			helpers.WriteError(w, http.StatusInternalServerError, "Login failed")
			return
		}
		session := &model.Session{
			UserID:    user.ID,
			TokenHash: sessionHash,
			ExpiresAt: model.NewSQLiteTime(time.Now().Add(30 * 24 * time.Hour)),
		}
		if ua := r.Header.Get("User-Agent"); ua != "" {
			session.UserAgent = sql.NullString{String: ua, Valid: true}
		}
		if r.RemoteAddr != "" {
			session.IPAddress = sql.NullString{String: r.RemoteAddr, Valid: true}
		}
		if err := db.SessionStore().Create(ctx, session); err != nil {
			log.Error().Err(err).Msg("Failed to persist session")
			helpers.WriteError(w, http.StatusInternalServerError, "Login failed")
			return
		}

		log.Info().Int64("userId", user.ID).Str("ip", r.RemoteAddr).Msg("Login successful")

		// The response holds no account key: the dashboard uses the session token.
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"id":                     user.ID,
			"email":                  user.Email,
			"emailVerified":          user.EmailVerified,
			"apiKeyRotationRequired": user.APIKeyRotationRequired,
			"role":                   user.Role,
			"requestsThisMonth":      user.RequestsThisMonth,
			"createdAt":              user.CreatedAt,
			"sessionToken":           rawSessionToken,
			"sessionExpiresAt":       session.ExpiresAt,
		})
	})

	r.Post("/logout", func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if len(header) <= len(prefix) || header[:len(prefix)] != prefix {
			helpers.WriteError(w, http.StatusUnauthorized, "Bearer token required")
			return
		}
		rawToken := header[len(prefix):]
		hash := model.HashSessionToken(rawToken)
		session, err := db.SessionStore().FindByTokenHash(r.Context(), hash)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Logout failed")
			return
		}
		if session == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid token")
			return
		}
		if err := db.SessionStore().Delete(r.Context(), session.ID); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Logout failed")
			return
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
	})

	r.With(middleware.AuthRateLimiter.Middleware).Post("/regenerate-key", func(w http.ResponseWriter, r *http.Request) {
		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		email := bodyStr(body, "email")
		password := bodyStr(body, "password")

		if email == "" || password == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Email and password are required")
			return
		}

		ctx := r.Context()
		user, err := db.UserStore().FindByEmail(ctx, email)
		if err != nil || user == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		res, err := revokeAllCredentials(ctx, db, cfg, manager, user.ID)
		if err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Credential revoke failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to regenerate API key")
			return
		}

		// The new master key is NEVER returned: no route accepts a master key, thus
		// its plaintext would be a credential for nothing. The destruction IS the
		// result of this call, so the response counts what it deleted.
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"success": true,
			"message": "The relay deleted every credential of this account: scoped API keys, connection tokens, key-bound webhooks and login sessions. Create a new scoped API key, then pair the Foundry module again.",
			"deleted": res,
		})
	})

	r.Get("/user-data", func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if len(header) <= len(prefix) || header[:len(prefix)] != prefix {
			helpers.WriteError(w, http.StatusUnauthorized, "Bearer token required")
			return
		}
		rawToken := header[len(prefix):]
		hash := model.HashSessionToken(rawToken)
		session, err := db.SessionStore().FindByTokenHash(r.Context(), hash)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Internal server error")
			return
		}
		if session == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid or expired session")
			return
		}

		user, err := db.UserStore().FindByID(r.Context(), session.UserID)
		if err != nil || user == nil {
			helpers.WriteError(w, http.StatusNotFound, "User not found")
			return
		}

		if user.Disabled {
			helpers.WriteError(w, http.StatusForbidden, "Account disabled")
			return
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"id":                     user.ID,
			"email":                  user.Email,
			"emailVerified":          user.EmailVerified,
			"apiKeyRotationRequired": user.APIKeyRotationRequired,
			"role":                   user.Role,
			"requestsThisMonth":      user.RequestsThisMonth,
			"subscriptionStatus":     user.GetSubscriptionStatus(),
			"lastUsedAt":             user.LastUsedAt,
			"limits": map[string]any{
				"monthlyLimit":     cfg.MonthlyRequestLimit,
				"unlimitedMonthly": user.GetSubscriptionStatus() == "active",
			},
		})
	})

	r.With(middleware.PasswordResetRateLimiter.Middleware).Post("/forgot-password", func(w http.ResponseWriter, r *http.Request) {
		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		email := bodyStr(body, "email")
		genericMsg := "If an account with that email exists, a password reset link has been sent."

		if email == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Email is required")
			return
		}

		ctx := r.Context()
		user, _ := db.UserStore().FindByEmail(ctx, email)
		if user == nil {
			helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": genericMsg})
			return
		}

		db.PasswordResetTokenStore().InvalidateForUser(ctx, user.ID)

		rawToken, err := model.GenerateAPIKey()
		if err != nil {
			log.Error().Err(err).Msg("Failed to generate reset token")
			helpers.WriteError(w, http.StatusInternalServerError, "Internal server error")
			return
		}
		hashBytes := sha256.Sum256([]byte(rawToken))
		tokenHash := hex.EncodeToString(hashBytes[:])

		token := &model.PasswordResetToken{
			UserID:    user.ID,
			TokenHash: tokenHash,
			ExpiresAt: time.Now().Add(1 * time.Hour),
		}
		db.PasswordResetTokenStore().Create(ctx, token)

		if ip := sourceIP(r); alerts.Track("pwd_reset:"+sourceKey(r), 5, 10*time.Minute, 1*time.Hour) {
			alerts.Fire(alerts.Event{
				Type:     alerts.TypePasswordResetFlood,
				Severity: "warning",
				Message:  "5+ password reset requests from the same IP in 10 minutes",
				Details:  map[string]any{"ip": ip},
			})
		}

		// The base of the link is the configured value, never the Host header.
		// This route has no authentication: a caller who sets Host would send
		// the reset token of another person to a host of the caller.
		service.SendPasswordResetEmail(cfg, cfg.FrontendURL, email, rawToken)

		resp := map[string]string{"message": genericMsg}
		// The token in the answer lets any caller take any account. An allow
		// list of two values keeps it off for each other APP_ENV, a typing
		// error included.
		if config.EnvBool("RETURN_RESET_TOKEN", false) {
			if cfg.Env == "development" || cfg.Env == "test" {
				resp["token"] = rawToken
				log.Warn().Msg("RETURN_RESET_TOKEN is enabled. This feature is for development and tests only")
			} else {
				log.Warn().Str("appEnv", cfg.Env).Msg("RETURN_RESET_TOKEN is ignored. It works only when APP_ENV is development or test")
			}
		}
		helpers.WriteJSON(w, http.StatusOK, resp)
	})

	r.With(middleware.PasswordResetRateLimiter.Middleware).Post("/reset-password", func(w http.ResponseWriter, r *http.Request) {
		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		rawToken := bodyStr(body, "token")
		password := bodyStr(body, "password")

		if rawToken == "" || password == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Token and password are required")
			return
		}

		if valid, errMsg := validatePassword(password); !valid {
			helpers.WriteError(w, http.StatusBadRequest, errMsg)
			return
		}

		hashBytes := sha256.Sum256([]byte(rawToken))
		tokenHash := hex.EncodeToString(hashBytes[:])

		ctx := r.Context()
		resetToken, _ := db.PasswordResetTokenStore().FindByTokenHash(ctx, tokenHash)
		if resetToken == nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid or expired reset token")
			return
		}

		user, _ := db.UserStore().FindByID(ctx, resetToken.UserID)
		if user == nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid or expired reset token")
			return
		}

		newHash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
		if err != nil {
			log.Error().Err(err).Msg("Failed to hash new password")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to reset password")
			return
		}
		user.Password = string(newHash)
		if err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
			userStore := db.TxUserStore(tx)
			tokenStore := db.TxPasswordResetTokenStore(tx)
			if err := userStore.Update(ctx, user); err != nil {
				return err
			}
			if err := tokenStore.MarkUsed(ctx, resetToken.ID); err != nil {
				return err
			}
			return tokenStore.InvalidateForUser(ctx, user.ID)
		}); err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to reset password")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to reset password")
			return
		}

		// A reset is the answer to a suspected compromise, thus every session dies.
		if n, err := db.SessionStore().DeleteAllByUser(ctx, user.ID); err != nil {
			log.Warn().Err(err).Int64("userId", user.ID).Msg("Failed to delete sessions after password reset")
		} else if n > 0 {
			log.Info().Int64("deleted", n).Int64("userId", user.ID).Msg("Deleted sessions after password reset")
		}
		middleware.InvalidateCachedAuthForUser(user.ID)
		// An admin cookie outlives the password, thus the admin sessions die too.
		if err := middleware.DenyAllAdminSessions(ctx, db, user.ID, cfg.AdminSessionMaxHours); err != nil {
			log.Warn().Err(err).Int64("userId", user.ID).Msg("Failed to revoke the admin sessions after a password reset")
		}

		log.Info().Int64("userId", user.ID).Msg("Password reset successfully")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Password has been reset successfully"})
	})

	r.Get("/validate-reset-token/{token}", func(w http.ResponseWriter, r *http.Request) {
		rawToken := chi.URLParam(r, "token")
		if rawToken == "" {
			helpers.WriteJSON(w, http.StatusOK, map[string]bool{"valid": false})
			return
		}

		hashBytes := sha256.Sum256([]byte(rawToken))
		tokenHash := hex.EncodeToString(hashBytes[:])

		ctx := r.Context()
		resetToken, _ := db.PasswordResetTokenStore().FindByTokenHash(ctx, tokenHash)
		if resetToken == nil {
			helpers.WriteJSON(w, http.StatusOK, map[string]bool{"valid": false})
			return
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]bool{"valid": true})
	})

	r.With(middleware.AccountManagementRateLimiter.Middleware).Post("/change-password", func(w http.ResponseWriter, r *http.Request) {
		user := lookupUserByAuth(w, r, db)
		if user == nil {
			return
		}

		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		currentPassword := bodyStr(body, "currentPassword")
		newPassword := bodyStr(body, "newPassword")

		if currentPassword == "" || newPassword == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Current password and new password are required")
			return
		}

		ctx := r.Context()

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword)); err != nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Current password is incorrect")
			return
		}

		if valid, errMsg := validatePassword(newPassword); !valid {
			helpers.WriteError(w, http.StatusBadRequest, errMsg)
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcryptCost)
		if err != nil {
			log.Error().Err(err).Msg("Failed to hash new password")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to change password")
			return
		}
		user.Password = string(hash)
		// The new password must reach the database first. A failed write after the
		// sessions go signs the user out and keeps the old password.
		if err := db.UserStore().Update(ctx, user); err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to store the new password")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to change password")
			return
		}

		// Every other session dies. The caller keeps its own, thus the browser stays
		// signed in.
		keepHash := ""
		if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
			keepHash = model.HashSessionToken(strings.TrimPrefix(auth, "Bearer "))
		}
		if n, err := db.SessionStore().DeleteAllByUserExcept(ctx, user.ID, keepHash); err != nil {
			log.Warn().Err(err).Int64("userId", user.ID).Msg("Failed to delete sessions after password change")
		} else if n > 0 {
			log.Info().Int64("deleted", n).Int64("userId", user.ID).Msg("Deleted the other sessions after password change")
		}
		middleware.InvalidateCachedAuthForUser(user.ID)
		// An admin cookie outlives the password, thus the admin sessions die too.
		if err := middleware.DenyAllAdminSessions(ctx, db, user.ID, cfg.AdminSessionMaxHours); err != nil {
			log.Warn().Err(err).Int64("userId", user.ID).Msg("Failed to revoke the admin sessions after a password change")
		}

		alerts.Fire(alerts.Event{
			Type:     alerts.TypeAccountPasswordChange,
			Severity: "info",
			Message:  "User changed their account password",
			Details:  map[string]any{"userId": user.ID},
		})

		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Password changed successfully"})
	})

	r.With(middleware.AccountManagementRateLimiter.Middleware).Get("/export-data", func(w http.ResponseWriter, r *http.Request) {
		user := lookupUserByAuth(w, r, db)
		if user == nil {
			return
		}

		ctx := r.Context()

		keys, _ := db.ApiKeyStore().FindAllByUser(ctx, user.ID)
		var scopedKeysExport []map[string]any
		for _, k := range keys {
			scopedKeysExport = append(scopedKeysExport, map[string]any{
				"id":             k.ID,
				"name":           k.Name,
				"scopedClientId": k.ScopedClientID.String,
				"scopedUserId":   k.ScopedUserID.String,
				"monthlyLimit":   k.MonthlyLimitOrZero(),
				"expiresAt":      k.ExpiresAt,
				"enabled":        k.Enabled,
				"createdAt":      k.CreatedAt,
			})
		}
		if scopedKeysExport == nil {
			scopedKeysExport = []map[string]any{}
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"exportDate": time.Now().UTC().Format(time.RFC3339),
			"user": map[string]any{
				"id": user.ID, "email": user.Email,
				"createdAt": user.CreatedAt, "updatedAt": user.UpdatedAt,
			},
			"subscription": map[string]any{
				"status":           user.GetSubscriptionStatus(),
				"stripeCustomerId": user.StripeCustomerID.String,
				"subscriptionId":   user.SubscriptionID.String,
			},
			"usage": map[string]any{
				"requestsThisMonth": user.RequestsThisMonth,
				"requestsToday":     user.RequestsToday,
			},
			"apiAccess":  map[string]any{"hasMasterKey": user.APIKeyHash.Valid},
			"scopedKeys": scopedKeysExport,
		})
	})

	r.With(middleware.AccountManagementRateLimiter.Middleware).Delete("/account", func(w http.ResponseWriter, r *http.Request) {
		user := lookupUserByAuth(w, r, db)
		if user == nil {
			return
		}

		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		confirmEmail := bodyStr(body, "confirmEmail")
		password := bodyStr(body, "password")

		ctx := r.Context()

		if confirmEmail == "" || confirmEmail != user.Email {
			helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error":   "Email confirmation required",
				"message": "Please provide your email address in the confirmEmail field to confirm account deletion",
			})
			return
		}

		if password == "" {
			helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
				"error":   "Password required",
				"message": "Please provide your password to confirm account deletion",
			})
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid password")
			return
		}

		if user.SubscriptionStatus.Valid && user.SubscriptionStatus.String == "active" &&
			user.SubscriptionID.Valid && user.SubscriptionID.String != "" {
			stripe.Key = cfg.StripeSecretKey
			_, err := stripeSubscription.Cancel(user.SubscriptionID.String, nil)
			if err != nil {
				log.Warn().Err(err).Int64("userId", user.ID).Msg("Failed to cancel Stripe subscription during account deletion")
			} else {
				log.Info().Int64("userId", user.ID).Msg("Cancelled Stripe subscription during account deletion")
			}
		}

		// Keep the apiKeyHash before the delete: it is the only handle on the live
		// WebSockets registered under it. The key ids close the connections and
		// streams of each scoped key.
		masterIdentifier := user.APIKeyHash.String
		keys, _ := db.ApiKeyStore().FindAllByUser(ctx, user.ID)

		// One transaction deletes the Users row and every row of the account.
		if err := deleteAccountData(ctx, db, user.ID); err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to delete account")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete account")
			return
		}

		// Outside the transaction: the user is already gone from Users, so a Redis
		// outage here must not block the deletion.
		middleware.InvalidateCachedAuthForUser(user.ID)
		for _, k := range keys {
			ws.CloseClientAPIConnectionsForScopedKey(k.ID, 4002, "Account deleted")
		}

		if manager != nil && masterIdentifier != "" {
			n := manager.BroadcastDisconnectByAPIKey(ctx, masterIdentifier, "Account deleted")
			if n > 0 {
				log.Info().Int("count", n).Int64("userId", user.ID).Msg("Disconnected clients due to account deletion")
			}
		}

		log.Info().Int64("userId", user.ID).Msg("Account deleted")
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"success": true,
			"message": "Account successfully deleted",
		})
	})

	RegisterConnectionTokenRoutes(r, db, cfg, manager)

	RegisterCredentialRoutes(r, db, cfg, manager)

	r.Mount("/activity", ActivityRouter(db))

	RegisterKeyRequestRoutes(r, db, cfg)

	RegisterPairRequestRoutes(r, db, cfg, manager)

	r.Route("/api-keys", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			body, err := parseBody(r)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
			name := bodyStr(body, "name")
			if name == "" {
				helpers.WriteError(w, http.StatusBadRequest, "Name is required")
				return
			}

			keyStr, err := model.GenerateAPIKey()
			if err != nil {
				log.Error().Err(err).Msg("Failed to generate API key")
				helpers.WriteError(w, http.StatusInternalServerError, "Internal server error")
				return
			}

			var scopes []string
			if scopesRaw, exists := body["scopes"]; exists {
				if arr, ok := scopesRaw.([]any); ok {
					for _, s := range arr {
						if str, ok := s.(string); ok {
							scopes = append(scopes, str)
						}
					}
				}
			}
			if len(scopes) == 0 {
				helpers.WriteError(w, http.StatusBadRequest, "At least one scope is required")
				return
			}
			scopes, invalid := model.ValidateAndNormalizeScopes(scopes)
			if invalid != "" {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid scope: "+invalid)
				return
			}
			scopesStr := model.ScopesString(scopes)

			scopedClientIDs := sql.NullString{}
			if idsRaw, exists := body["scopedClientIds"]; exists {
				if arr, ok := idsRaw.([]any); ok {
					ids := make([]string, 0, len(arr))
					for _, s := range arr {
						if str, ok := s.(string); ok && str != "" {
							ids = append(ids, str)
						}
					}
					if len(ids) > 0 {
						scopedClientIDs = sql.NullString{String: strings.Join(ids, ","), Valid: true}
					}
				}
			}

			scopedUserIDs := sql.NullString{}
			if raw, exists := body["scopedUserIds"]; exists && raw != nil {
				if m, ok := raw.(map[string]any); ok && len(m) > 0 {
					clean := make(map[string]string, len(m))
					for k, v := range m {
						if s, ok := v.(string); ok && s != "" {
							clean[k] = s
						}
					}
					if len(clean) > 0 {
						if b, err := json.Marshal(clean); err == nil {
							scopedUserIDs = sql.NullString{String: string(b), Valid: true}
						}
					}
				}
			}

			endpointAllowlist, errMsg := parseEndpointPatterns(body, "endpointAllowlist")
			if errMsg != "" {
				helpers.WriteError(w, http.StatusBadRequest, errMsg)
				return
			}
			endpointDenylist, errMsg := parseEndpointPatterns(body, "endpointDenylist")
			if errMsg != "" {
				helpers.WriteError(w, http.StatusBadRequest, errMsg)
				return
			}

			key := &model.ApiKey{
				UserID:            user.ID,
				Key:               keyStr,
				Name:              name,
				ScopedClientID:    sql.NullString{String: bodyStr(body, "scopedClientId"), Valid: bodyStr(body, "scopedClientId") != ""},
				ScopedClientIDs:   scopedClientIDs,
				ScopedUserID:      sql.NullString{String: bodyStr(body, "scopedUserId"), Valid: bodyStr(body, "scopedUserId") != ""},
				ScopedUserIDs:     scopedUserIDs,
				EndpointAllowlist: endpointAllowlist,
				EndpointDenylist:  endpointDenylist,
				Scopes:            scopesStr,
				Enabled:           true,
			}

			monthlyLimit, err := parseMonthlyLimit(body["monthlyLimit"])
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
			key.MonthlyLimit = monthlyLimit
			exp, err := parseNewExpiresAt(bodyStr(body, "expiresAt"))
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
			key.ExpiresAt = exp
			if key.HasUserBoundWebhookScope() {
				helpers.WriteError(w, http.StatusBadRequest, model.WebhooksManageUserBoundError)
				return
			}

			if err := db.ApiKeyStore().Create(r.Context(), key); err != nil {
				log.Error().Err(err).Msg("Error creating scoped API key")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to create API key")
				return
			}

			helpers.WriteJSON(w, http.StatusCreated, map[string]any{
				"id":                key.ID,
				"key":               key.Key,
				"name":              key.Name,
				"scopes":            key.GetScopes(),
				"scopedClientId":    key.ScopedClientID.String,
				"scopedClientIds":   key.GetScopedClientIDs(),
				"scopedUserId":      key.ScopedUserID.String,
				"scopedUserIds":     key.GetScopedUserIDs(),
				"endpointAllowlist": key.GetEndpointAllowlist(),
				"endpointDenylist":  key.GetEndpointDenylist(),
				"monthlyLimit":      key.MonthlyLimitOrZero(),
				"expiresAt":         key.ExpiresAt,
				"enabled":           true,
				"createdAt":         key.CreatedAt,
			})
		})

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			keys, err := db.ApiKeyStore().FindAllByUser(r.Context(), user.ID)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to list API keys")
				return
			}

			var result []map[string]any
			for _, k := range keys {
				masked := k.KeyPrefix
				if masked == "" {
					masked = model.APIKeyPrefix(k.Key)
				}
				masked += "..."
				result = append(result, map[string]any{
					"id":                k.ID,
					"key":               masked,
					"name":              k.Name,
					"scopes":            k.GetScopes(),
					"scopedClientId":    k.ScopedClientID.String,
					"scopedClientIds":   k.GetScopedClientIDs(),
					"scopedUserId":      k.ScopedUserID.String,
					"scopedUserIds":     k.GetScopedUserIDs(),
					"endpointAllowlist": k.GetEndpointAllowlist(),
					"endpointDenylist":  k.GetEndpointDenylist(),
					"monthlyLimit":      k.MonthlyLimitOrZero(),
					"requestsThisMonth": k.RequestsThisMonth,
					"expiresAt":         k.ExpiresAt,
					"isExpired":         k.IsExpired(),
					"enabled":           k.Enabled,
					"lastUsedAt":        k.LastUsedAt,
					"createdAt":         k.CreatedAt,
					"updatedAt":         k.UpdatedAt,
				})
			}
			if result == nil {
				result = []map[string]any{}
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{"keys": result})
		})

		r.Patch("/{id}", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			keyID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid key ID")
				return
			}

			ctx := r.Context()
			key, _ := db.ApiKeyStore().FindByID(ctx, keyID)
			if key == nil || key.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "API key not found")
				return
			}

			body, err := parseBody(r)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}

			before := *key
			if name := bodyStr(body, "name"); name != "" {
				key.Name = name
			}
			if scopesRaw, exists := body["scopes"]; exists {
				var patchScopes []string
				if arr, ok := scopesRaw.([]any); ok {
					for _, s := range arr {
						if str, ok := s.(string); ok {
							patchScopes = append(patchScopes, str)
						}
					}
				}
				if len(patchScopes) == 0 {
					helpers.WriteError(w, http.StatusBadRequest, "At least one scope is required")
					return
				}
				patchScopes, invalid := model.ValidateAndNormalizeScopes(patchScopes)
				if invalid != "" {
					helpers.WriteError(w, http.StatusBadRequest, "Invalid scope: "+invalid)
					return
				}
				key.Scopes = model.ScopesString(patchScopes)
			}
			if idsRaw, exists := body["scopedClientIds"]; exists {
				if idsRaw == nil {
					key.ScopedClientIDs = sql.NullString{}
				} else if arr, ok := idsRaw.([]any); ok {
					ids := make([]string, 0, len(arr))
					for _, s := range arr {
						if str, ok := s.(string); ok && str != "" {
							ids = append(ids, str)
						}
					}
					if len(ids) > 0 {
						key.ScopedClientIDs = sql.NullString{String: strings.Join(ids, ","), Valid: true}
					} else {
						key.ScopedClientIDs = sql.NullString{}
					}
				}
			}
			if v, exists := body["scopedClientId"]; exists {
				if v == nil {
					key.ScopedClientID = sql.NullString{}
				} else if s, ok := v.(string); ok {
					key.ScopedClientID = sql.NullString{String: s, Valid: s != ""}
				}
			}
			if v, exists := body["scopedUserId"]; exists {
				if v == nil {
					key.ScopedUserID = sql.NullString{}
				} else if s, ok := v.(string); ok {
					key.ScopedUserID = sql.NullString{String: s, Valid: s != ""}
				}
			}
			if v, exists := body["scopedUserIds"]; exists {
				if v == nil {
					key.ScopedUserIDs = sql.NullString{}
				} else if m, ok := v.(map[string]any); ok {
					clean := make(map[string]string, len(m))
					for k, val := range m {
						if s, ok := val.(string); ok && s != "" {
							clean[k] = s
						}
					}
					if len(clean) > 0 {
						if b, err := json.Marshal(clean); err == nil {
							key.ScopedUserIDs = sql.NullString{String: string(b), Valid: true}
						}
					} else {
						key.ScopedUserIDs = sql.NullString{}
					}
				}
			}
			if _, exists := body["endpointAllowlist"]; exists {
				parsed, errMsg := parseEndpointPatterns(body, "endpointAllowlist")
				if errMsg != "" {
					helpers.WriteError(w, http.StatusBadRequest, errMsg)
					return
				}
				key.EndpointAllowlist = parsed
			}
			if _, exists := body["endpointDenylist"]; exists {
				parsed, errMsg := parseEndpointPatterns(body, "endpointDenylist")
				if errMsg != "" {
					helpers.WriteError(w, http.StatusBadRequest, errMsg)
					return
				}
				key.EndpointDenylist = parsed
			}
			if v, exists := body["monthlyLimit"]; exists {
				monthlyLimit, err := parseMonthlyLimit(v)
				if err != nil {
					helpers.WriteError(w, http.StatusBadRequest, err.Error())
					return
				}
				key.MonthlyLimit = monthlyLimit
			}
			if v, exists := body["expiresAt"]; exists {
				if v == nil {
					key.ExpiresAt = nil
				} else if s, ok := v.(string); ok {
					exp, err := parseExpiresAt(s)
					if err != nil {
						helpers.WriteError(w, http.StatusBadRequest, err.Error())
						return
					}
					// A past time would stop a live key, which is the work of
					// "enabled". A key that is expired already keeps a past
					// time: the dashboard sends the stored time back with each
					// edit.
					if exp != nil && !exp.Time.After(time.Now()) && !key.IsExpired() {
						helpers.WriteError(w, http.StatusBadRequest, "expiresAt must be a time in the future. To stop the key now, set enabled to false")
						return
					}
					key.ExpiresAt = exp
				}
			}
			if v, exists := body["enabled"]; exists {
				if b, ok := v.(bool); ok {
					key.Enabled = b
				}
			}
			if key.Enabled && key.HasUserBoundWebhookScope() {
				helpers.WriteError(w, http.StatusBadRequest, model.WebhooksManageUserBoundError)
				return
			}
			if err := db.ApiKeyStore().Update(ctx, key); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update API key")
				return
			}
			// So policy changes apply now, not after the cache TTL.
			middleware.InvalidateCachedAuthForUser(user.ID)
			// A /ws/api session snapshots the policy at connect time. Close it, so
			// the client reconnects and reads the new one. A change of the name
			// only is not a change of the policy, and the connections stay.
			before.Name = key.Name
			if !reflect.DeepEqual(before, *key) {
				ws.CloseClientAPIConnectionsForScopedKey(keyID, 4002, "API key permissions changed")
			}

			log.Info().Int64("keyId", keyID).Int64("userId", user.ID).Msg("Updated scoped API key")
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"id": key.ID, "name": key.Name,
				"scopes": key.GetScopes(), "scopedClientIds": key.GetScopedClientIDs(),
				"scopedClientId": key.ScopedClientID.String, "scopedUserId": key.ScopedUserID.String,
				"scopedUserIds":     key.GetScopedUserIDs(),
				"endpointAllowlist": key.GetEndpointAllowlist(),
				"endpointDenylist":  key.GetEndpointDenylist(),
				"monthlyLimit":      key.MonthlyLimitOrZero(), "expiresAt": key.ExpiresAt,
				"enabled": key.Enabled, "updatedAt": key.UpdatedAt,
			})
		})

		r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			keyID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid key ID")
				return
			}

			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			ctx := r.Context()
			key, _ := db.ApiKeyStore().FindByID(ctx, keyID)
			if key == nil || key.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "API key not found")
				return
			}

			if err := db.ApiKeyStore().Delete(ctx, keyID); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete API key")
				return
			}

			cleanUpDeletedKey(ctx, db, user.ID, keyID, "API key deleted")

			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "message": "API key deleted"})
		})

		r.Post("/{id}/regenerate", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			keyID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid key ID")
				return
			}

			ctx := r.Context()
			key, _ := db.ApiKeyStore().FindByID(ctx, keyID)
			if key == nil || key.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "API key not found")
				return
			}

			newKey, err := db.ApiKeyStore().RegenerateKey(ctx, keyID)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to regenerate API key")
				return
			}

			// Otherwise the old key authenticates until its entry expires.
			middleware.InvalidateCachedAuthForUser(user.ID)
			ws.CloseClientAPIConnectionsForScopedKey(keyID, 4002, "API key rotated")

			log.Info().Int64("keyId", keyID).Int64("userId", user.ID).Msg("Regenerated scoped API key")
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"key": newKey})
		})
	})

	return r
}
