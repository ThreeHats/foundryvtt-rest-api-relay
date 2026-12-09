package handler

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

var validSubscriptionStatuses = map[string]bool{
	"free": true, "active": true, "trialing": true, "past_due": true,
	"canceled": true, "unpaid": true, "paused": true, "incomplete": true, "incomplete_expired": true,
}

// parseTriBool returns nil (no filter) for anything but "true"/"false".
func parseTriBool(v string) *bool {
	switch v {
	case "true":
		t := true
		return &t
	case "false":
		f := false
		return &f
	}
	return nil
}

// adminUserView deliberately omits password, apiKey, Stripe customer ID and
// verification token hash.
type adminUserView struct {
	ID                     int64  `json:"id"`
	Email                  string `json:"email"`
	Role                   string `json:"role"`
	Disabled               bool   `json:"disabled"`
	EmailVerified          bool   `json:"emailVerified"`
	SubscriptionStatus     string `json:"subscriptionStatus"`
	RequestsToday          int    `json:"requestsToday"`
	RequestsThisMonth      int    `json:"requestsThisMonth"`
	MaxHeadlessSessions    *int64 `json:"maxHeadlessSessions"`
	APIKeyRotationRequired bool   `json:"apiKeyRotationRequired"`
	CreatedAt              string `json:"createdAt"`
	UpdatedAt              string `json:"updatedAt"`
}

func newAdminUserView(u *model.User) adminUserView {
	v := adminUserView{
		ID:                     u.ID,
		Email:                  u.Email,
		Role:                   u.Role,
		Disabled:               u.Disabled,
		EmailVerified:          u.EmailVerified,
		RequestsToday:          u.RequestsToday,
		RequestsThisMonth:      u.RequestsThisMonth,
		APIKeyRotationRequired: u.APIKeyRotationRequired,
	}
	if u.SubscriptionStatus.Valid {
		v.SubscriptionStatus = u.SubscriptionStatus.String
	} else {
		v.SubscriptionStatus = "free"
	}
	if u.MaxHeadlessSessions.Valid {
		n := u.MaxHeadlessSessions.Int64
		v.MaxHeadlessSessions = &n
	}
	if u.CreatedAt.Valid {
		v.CreatedAt = u.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00")
	}
	if u.UpdatedAt.Valid {
		v.UpdatedAt = u.UpdatedAt.Time.Format("2006-01-02T15:04:05Z07:00")
	}
	return v
}

func AdminUsersRouter(db *database.DB, cfg *config.Config, mgr *ws.ClientManager) chi.Router {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		offset, limit := parsePagination(r)
		q := r.URL.Query()
		role := q.Get("role")
		if role != "" && role != "user" && role != "admin" {
			role = ""
		}
		query := model.UserQuery{
			Search:           strings.TrimSpace(q.Get("search")),
			Role:             role,
			Disabled:         parseTriBool(q.Get("disabled")),
			EmailVerified:    parseTriBool(q.Get("verified")),
			RotationRequired: parseTriBool(q.Get("rotation")),
			Subscription:     q.Get("subscription"),
			SortBy:           q.Get("sort"),
			SortDesc:         q.Get("dir") == "desc",
			Offset:           offset,
			Limit:            limit,
		}
		users, total, err := db.UserStore().FindFilteredPaginated(r.Context(), query)
		if err != nil {
			log.Error().Err(err).Msg("admin users: list failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to list users")
			return
		}
		views := make([]adminUserView, 0, len(users))
		for _, u := range users {
			views = append(views, newAdminUserView(u))
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"users":  views,
			"total":  total,
			"offset": offset,
			"limit":  limit,
		})
	})

	r.Get("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		user, err := db.UserStore().FindByID(r.Context(), id)
		if err != nil || user == nil {
			helpers.WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		helpers.WriteJSON(w, http.StatusOK, newAdminUserView(user))
	})

	r.Patch("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		user, err := db.UserStore().FindByID(r.Context(), id)
		if err != nil || user == nil {
			helpers.WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		// rowChanged tells that a column of the full-row write changed.
		rowChanged := false
		newStatus := ""
		if v, ok := body["role"].(string); ok && v != "" {
			if v != "user" && v != "admin" {
				helpers.WriteError(w, http.StatusBadRequest, "role must be 'user' or 'admin'")
				return
			}
			user.Role = v
			rowChanged = true
		}
		if raw, present := body["maxHeadlessSessions"]; present {
			if raw == nil {
				user.MaxHeadlessSessions = sql.NullInt64{}
			} else {
				v, ok := raw.(float64)
				if !ok || v < 0 || v != math.Trunc(v) || v > math.MaxInt32 {
					helpers.WriteError(w, http.StatusBadRequest, "maxHeadlessSessions must be null or an integer of 0 or more")
					return
				}
				user.MaxHeadlessSessions = sql.NullInt64{Int64: int64(v), Valid: true}
			}
			rowChanged = true
		}
		if v, ok := body["emailVerified"].(bool); ok {
			user.EmailVerified = v
			rowChanged = true
		}
		if v, ok := body["subscriptionStatus"].(string); ok && v != "" {
			if !validSubscriptionStatuses[v] {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid subscription status")
				return
			}
			newStatus = v
		}
		if !rowChanged && newStatus == "" {
			helpers.WriteError(w, http.StatusBadRequest, "No supported fields to update")
			return
		}
		if rowChanged {
			if err := db.UserStore().Update(r.Context(), user); err != nil {
				log.Error().Err(err).Msg("admin users: update failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update user")
				return
			}
		}
		// Update does not write the subscription columns. The status has its
		// own write, thus this request cannot put back an old subscription ID
		// or period end that a Stripe event changed after the read.
		if newStatus != "" {
			if err := db.UserStore().SetSubscriptionStatus(r.Context(), id, newStatus); err != nil {
				log.Error().Err(err).Msg("admin users: subscription status update failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update user")
				return
			}
			user.SubscriptionStatus = sql.NullString{String: newStatus, Valid: true}
		}
		// The cached account carries role, emailVerified and the subscription
		// status. A stale entry keeps the old values for the life of the cache.
		appmw.InvalidateCachedAuthForUser(id)
		auditAdmin(r, db, "user.update", "user", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, newAdminUserView(user))
	})

	r.Post("/{id}/disable", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		if me := appmw.GetAdminUser(r); me != nil && me.ID == id {
			helpers.WriteError(w, http.StatusBadRequest, "Cannot disable your own account")
			return
		}
		if err := db.UserStore().SetDisabled(r.Context(), id, true); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to disable user")
			return
		}
		appmw.InvalidateCachedAuthForUser(id)
		// The dashboard session rows stay, thus an enable restores them. Every
		// auth path refuses a disabled account with a 403.

		// An admin cookie needs no DB row, thus a disable must deny the sessions.
		if err := appmw.DenyAllAdminSessions(r.Context(), db, id, cfg.AdminSessionMaxHours); err != nil {
			log.Warn().Err(err).Int64("userId", id).Msg("Failed to revoke the admin sessions of a disabled account")
		}
		// The cache gate covers the next HTTP call only. A live relay or /ws/api
		// connection survives it, so close them here.
		if mgr != nil {
			if u, err := db.UserStore().FindByID(r.Context(), id); err == nil && u != nil && u.APIKeyHash.Valid {
				if n := mgr.BroadcastDisconnectByAPIKey(r.Context(), u.APIKeyHash.String, "Account disabled"); n > 0 {
					log.Info().Int("count", n).Int64("userId", id).Msg("Disconnected clients because an admin disabled the account")
				}
			}
		}
		auditAdmin(r, db, "user.disable", "user", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "User disabled"})
	})

	r.Post("/{id}/enable", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		if err := db.UserStore().SetDisabled(r.Context(), id, false); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to enable user")
			return
		}
		// A cached entry keeps the account disabled until the entry expires.
		appmw.InvalidateCachedAuthForUser(id)
		auditAdmin(r, db, "user.enable", "user", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "User enabled"})
	})

	r.Post("/{id}/force-rotation", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		user, err := db.UserStore().FindByID(r.Context(), id)
		if err != nil || user == nil {
			helpers.WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		user.APIKeyRotationRequired = true
		if err := db.UserStore().Update(r.Context(), user); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to flag rotation")
			return
		}
		appmw.InvalidateCachedAuthForUser(id)
		auditAdmin(r, db, "user.flag_rotation", "user", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Rotation required flag set"})
	})

	r.Post("/{id}/revoke-keys", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		res, err := revokeAllCredentials(r.Context(), db, cfg, mgr, id)
		if errors.Is(err, errRevokeUserNotFound) {
			helpers.WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		if err != nil {
			log.Error().Err(err).Int64("userId", id).Msg("Credential revoke failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to revoke keys")
			return
		}
		auditAdmin(r, db, "user.revoke_keys", "user", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"message": "All keys revoked",
			"deleted": res,
		})
	})

	r.Post("/{id}/send-password-reset", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		ctx := r.Context()
		user, err := db.UserStore().FindByID(ctx, id)
		if err != nil || user == nil {
			helpers.WriteError(w, http.StatusNotFound, "User not found")
			return
		}
		db.PasswordResetTokenStore().InvalidateForUser(ctx, user.ID)

		rawToken, err := model.GenerateAPIKey()
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate reset token")
			return
		}
		sum := sha256.Sum256([]byte(rawToken))
		token := &model.PasswordResetToken{
			UserID:    user.ID,
			TokenHash: hex.EncodeToString(sum[:]),
			ExpiresAt: time.Now().Add(1 * time.Hour),
		}
		if err := db.PasswordResetTokenStore().Create(ctx, token); err != nil {
			log.Error().Err(err).Msg("admin users: failed to store reset token")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to create reset token")
			return
		}
		// The base of the link is FRONTEND_URL when the operator set it, else
		// the host of this request. The default of cfg.FrontendURL is the
		// public site, which is wrong for a self-hosted relay.
		//
		// The host of the request is safe here, and only here, because of the
		// guards on this route:
		//   - RequireAdmin: the caller has an admin session. The session cookie
		//     is HttpOnly and SameSite=Strict, thus a page of a different site
		//     cannot send it. The cookie has the Secure flag on HTTPS or with
		//     ADMIN_SECURE_COOKIES.
		//   - CSRF: a POST needs the X-CSRF-Token header of that session.
		//   - ADMIN_ALLOWED_IPS, when the operator set it, limits the source
		//     addresses of /admin.
		// A browser sets Host from the address that the admin opened, and a
		// page cannot change it. Thus a bad host needs a caller who already
		// has the admin session, and that caller can set a password directly.
		// The forgot-password route has none of these guards and keeps
		// cfg.FrontendURL.
		//
		// A wrong link is possible, but it is not a leak: an admin who opened
		// the panel through localhost or the internal port sends a link that
		// the user cannot open. The answer gives linkBase to show that.
		linkBase := requestHTTPBase(r)
		service.SendPasswordResetEmail(cfg, linkBase, user.Email, rawToken)
		auditAdmin(r, db, "user.send_password_reset", "user", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{
			"message":  "Password reset email sent",
			"linkBase": linkBase,
		})
	})

	r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		if me := appmw.GetAdminUser(r); me != nil && me.ID == id {
			helpers.WriteError(w, http.StatusBadRequest, "Cannot delete your own account")
			return
		}
		ctx := r.Context()
		// The same clean-up as 'Revoke all keys': scoped keys and their
		// connections and streams, connection tokens, key-bound webhooks,
		// sessions, admin sessions, and the live worlds of the account.
		if _, err := revokeAllCredentials(ctx, db, cfg, mgr, id); err != nil {
			if errors.Is(err, errRevokeUserNotFound) {
				helpers.WriteError(w, http.StatusNotFound, "User not found")
				return
			}
			log.Error().Err(err).Int64("userId", id).Msg("admin users: failed to revoke the credentials of the user")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete user")
			return
		}
		// The same delete as DELETE /auth/account: the Users row and every row
		// of the account, in one transaction.
		if err := deleteAccountData(ctx, db, id); err != nil {
			appmw.InvalidateCachedAuthForUser(id)
			log.Error().Err(err).Int64("userId", id).Msg("admin users: failed to delete the user")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete user")
			return
		}
		appmw.InvalidateCachedAuthForUser(id)
		auditAdmin(r, db, "user.delete", "user", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "User deleted"})
	})

	return r
}

// auditAdmin is best-effort: a failure logs but does not block the response.
func auditAdmin(r *http.Request, db *database.DB, action, targetType, targetID, details string) {
	admin := appmw.GetAdminUser(r)
	if admin == nil {
		return
	}
	entry := &model.AdminAuditLog{
		AdminUserID: admin.ID,
		Action:      action,
		TargetType:  targetType,
		IPAddress:   sql.NullString{String: r.RemoteAddr, Valid: true},
	}
	if targetID != "" {
		entry.TargetID = sql.NullString{String: targetID, Valid: true}
	}
	if details != "" {
		entry.Details = sql.NullString{String: details, Valid: true}
	}
	if err := db.AuditLogStore().Create(r.Context(), entry); err != nil {
		log.Warn().Err(err).Str("action", action).Msg("admin: audit log write failed")
	}
}

func parsePagination(r *http.Request) (offset, limit int) {
	limit = 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 500 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	return offset, limit
}

func parseInt64Param(w http.ResponseWriter, r *http.Request, name string) (int64, bool) {
	raw := chi.URLParam(r, name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		helpers.WriteError(w, http.StatusBadRequest, "Invalid "+name)
		return 0, false
	}
	return id, true
}
