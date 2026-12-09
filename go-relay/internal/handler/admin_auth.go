package handler

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

// adminSlowDownKey scopes the admin login slow-down to the source address as
// well as the email. A caller can then slow down only itself, never the operator.
func adminSlowDownKey(email string, r *http.Request) string {
	return strings.ToLower(email) + "|" + sourceKey(r)
}

// accountFingerprint identifies an account in a log line and an alert without
// the email. Alerts must carry no PII.
func accountFingerprint(email string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(email)))
	return hex.EncodeToString(sum[:])[:12]
}

// recordAdminLoginFailure counts the failure for the account across every
// source address, then delays the response and raises an alert.
//
// It runs on a failed login only. A caller who knows the password is thus never
// delayed. That is the throttle a refusal cannot be: distributed guessing pays
// for every attempt, and the operator pays nothing.
func recordAdminLoginFailure(email string, r *http.Request) {
	failures, sources, delay := appmw.AdminAccountFailures.RecordFailure(email, sourceKey(r))
	if delay > 0 {
		time.Sleep(delay)
	}
	if failures < appmw.AdminAccountFailures.Threshold() {
		return
	}
	fingerprint := accountFingerprint(email)
	log.Warn().
		Str("account", fingerprint).
		Int("failures", failures).
		Int("sourceAddresses", sources).
		Msg("admin: repeated login failures for one account")
	// The cooldown keeps a long campaign to one alert every 30 minutes.
	if alerts.Track("admin_failed_auth:"+fingerprint, 1, appmw.AdminAccountFailures.Window(), 30*time.Minute) {
		alerts.Fire(alerts.Event{
			Type:     alerts.TypeFailedAuthSpike,
			Severity: "critical",
			Message:  "Repeated failed admin logins for one account",
			Details: map[string]any{
				"account":         fingerprint,
				"failures":        failures,
				"sourceAddresses": sources,
			},
		})
	}
}

// Not behind RequireAdmin, because login is the entry point. The parent router applies
// the IP allowlist and rate limit.
func AdminAuthRouter(db *database.DB, authCfg *appmw.AdminAuthConfig) chi.Router {
	r := chi.NewRouter()

	r.With(appmw.AdminLoginRateLimiter.Middleware).Post("/login", func(w http.ResponseWriter, r *http.Request) {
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

		// The slow-down never refuses a correct password: only the failure paths
		// read it, and a good password clears it. A caller thus cannot slow down
		// the operator, whatever address the two of them share.
		slowKey := adminSlowDownKey(email, r)
		wasSlowed := appmw.AdminSlowDown.IsSlowed(slowKey)
		writeLoginFailure := func() {
			appmw.AdminSlowDown.RecordFailure(slowKey)
			metrics.AdminLoginsTotal.WithLabelValues("failure").Inc()
			recordAdminLoginFailure(email, r)
			if wasSlowed || appmw.AdminSlowDown.IsSlowed(slowKey) {
				log.Warn().Str("ip", r.RemoteAddr).Msg("admin: login slowed down after repeated failures")
				helpers.WriteError(w, http.StatusTooManyRequests, "Too many failed attempts from this address. Try again later.")
				return
			}
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
		}

		ctx := r.Context()
		user, err := db.UserStore().FindByEmail(ctx, email)
		if err != nil || user == nil {
			writeLoginFailure()
			return
		}

		// Before the password check, so no error reveals role information. Every
		// failure path returns the same generic message.
		if user.Disabled {
			writeLoginFailure()
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			writeLoginFailure()
			return
		}

		appmw.AdminSlowDown.RecordSuccess(slowKey)
		appmw.AdminAccountFailures.RecordSuccess(email)

		if user.Role != "admin" {
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid credentials")
			return
		}

		csrf, err := appmw.IssueAdminJWT(w, r, user, authCfg)
		if err != nil {
			log.Error().Err(err).Msg("admin: failed to issue JWT")
			metrics.AdminLoginsTotal.WithLabelValues("failure").Inc()
			helpers.WriteError(w, http.StatusInternalServerError, "Login failed")
			return
		}

		metrics.AdminLoginsTotal.WithLabelValues("success").Inc()

		_ = db.AuditLogStore().Create(ctx, &model.AdminAuditLog{
			AdminUserID: user.ID,
			Action:      "admin.login",
			TargetType:  "session",
			TargetID:    sql.NullString{String: user.Email, Valid: true},
			IPAddress:   sql.NullString{String: r.RemoteAddr, Valid: true},
		})

		alerts.Fire(alerts.Event{
			Type:     alerts.TypeAdminLogin,
			Severity: "info",
			Message:  "Admin login successful",
			Details: map[string]any{
				"userId": user.ID,
				"ip":     r.RemoteAddr,
			},
		})

		w.Header().Set(appmw.AdminCSRFHeader, csrf)
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"email":     user.Email,
			"role":      user.Role,
			"csrfToken": csrf,
		})
	})

	r.Post("/logout", func(w http.ResponseWriter, r *http.Request) {
		// Not full RequireAdmin: logout must work on a partly valid cookie. It still
		// needs a valid JWT and CSRF token, or it becomes a CSRF vector.
		claims, err := appmw.ParseAdminCookie(r, authCfg)
		if err != nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Not authenticated")
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.Header.Get(appmw.AdminCSRFHeader)), []byte(claims.CSRFToken)) != 1 {
			helpers.WriteError(w, http.StatusForbidden, "CSRF token missing or invalid")
			return
		}

		if err := appmw.DenyAdminJWT(r, db, authCfg); err != nil {
			log.Warn().Err(err).Msg("admin: failed to deny JWT on logout")
		}
		appmw.ClearAdminCookie(w)

		if userID, perr := parseAdminSubject(claims.Subject); perr == nil {
			_ = db.AuditLogStore().Create(r.Context(), &model.AdminAuditLog{
				AdminUserID: userID,
				Action:      "admin.logout",
				TargetType:  "session",
				IPAddress:   sql.NullString{String: r.RemoteAddr, Valid: true},
			})
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Logged out"})
	})

	// Also re-sends the CSRF token: the browser holds it in memory only, so a
	// reload would otherwise break every mutation.
	r.With(appmw.RequireAdmin(db, authCfg)).Get("/me", func(w http.ResponseWriter, r *http.Request) {
		user := appmw.GetAdminUser(r)
		if user == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Not authenticated")
			return
		}
		if claims, err := appmw.ParseAdminCookie(r, authCfg); err == nil {
			w.Header().Set(appmw.AdminCSRFHeader, claims.CSRFToken)
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"id":    user.ID,
			"email": user.Email,
			"role":  user.Role,
		})
	})

	return r
}

// ApplyAdminPasswordReset sets the password of the admin account from the
// ADMIN_PASSWORD_RESET start variable. It is the way back in for an operator
// who lost the password and has no SMTP for a reset email.
//
// One value applies one time. The variable can stay set across restarts, and a
// second apply would undo a password change from the dashboard. The relay thus
// keeps a hash of the applied value and does nothing while the value is the
// same.
func ApplyAdminPasswordReset(ctx context.Context, db *database.DB, email, newPassword string, sessionMaxHours int) error {
	if newPassword == "" {
		return nil
	}
	if email == "" {
		return errors.New("ADMIN_PASSWORD_RESET needs ADMIN_EMAIL. Set ADMIN_EMAIL to the email of the admin account")
	}
	if valid, msg := validatePassword(newPassword); !valid {
		return fmt.Errorf("ADMIN_PASSWORD_RESET is not a valid password. %s", msg)
	}
	user, err := db.UserStore().FindByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("find the account of ADMIN_EMAIL: %w", err)
	}
	if user == nil {
		return errors.New("ADMIN_PASSWORD_RESET found no account with the email in ADMIN_EMAIL")
	}
	// The variable is for the operator. It must not become a way to set the
	// password of a user account.
	if user.Role != "admin" {
		return errors.New("ADMIN_PASSWORD_RESET applies only to an admin account. The account of ADMIN_EMAIL is not an admin")
	}

	applied, err := db.AdminPasswordResetStore().AppliedHash(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("read the record of the applied value: %w", err)
	}
	if applied != "" && bcrypt.CompareHashAndPassword([]byte(applied), []byte(newPassword)) == nil {
		log.Warn().Msg("ADMIN_PASSWORD_RESET is set to a value that the relay applied before. The relay did not change the password. Remove the variable, or set a different value to change the password again")
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcryptCost)
	if err != nil {
		return fmt.Errorf("hash the new password: %w", err)
	}
	user.Password = string(hash)
	if err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
		if err := db.TxUserStore(tx).Update(ctx, user); err != nil {
			return err
		}
		return db.TxPasswordResetTokenStore(tx).InvalidateForUser(ctx, user.ID)
	}); err != nil {
		return fmt.Errorf("store the new password: %w", err)
	}

	// The same clean-up as a password reset: the old password is possibly in
	// the wrong hands, thus each session of the account ends. The record of
	// the applied value comes last. If a step before it fails, the next start
	// finds no record and does all the steps again.
	if _, err := db.SessionStore().DeleteAllByUser(ctx, user.ID); err != nil {
		return fmt.Errorf("the new password is set, but the relay did not delete the old sessions. Start the relay again to end them: %w", err)
	}
	appmw.InvalidateCachedAuthForUser(user.ID)
	if err := appmw.DenyAllAdminSessions(ctx, db, user.ID, sessionMaxHours); err != nil {
		return fmt.Errorf("the new password is set, but the relay did not revoke the old admin sessions. Start the relay again to end them: %w", err)
	}
	if err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
		return db.TxAdminPasswordResetStore(tx).SetAppliedHash(ctx, user.ID, string(hash))
	}); err != nil {
		return fmt.Errorf("the new password is set, but the relay did not record the value. The next start applies it again: %w", err)
	}

	log.Warn().Int64("userId", user.ID).Msg("ADMIN_PASSWORD_RESET set a new password for the admin account and ended its sessions. Remove the variable now: it holds the password in plain text")
	return nil
}
