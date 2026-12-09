package handler

import (
	"net/http"
	"strconv"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

// adminApiKeyView carries a prefix, never the full key value.
type adminApiKeyView struct {
	ID                int64    `json:"id"`
	UserID            int64    `json:"userId"`
	Name              string   `json:"name"`
	KeyPrefix         string   `json:"keyPrefix"`
	Enabled           bool     `json:"enabled"`
	IsExpired         bool     `json:"isExpired"`
	Scopes            []string `json:"scopes"`
	ScopedClientIDs   []string `json:"scopedClientIds"`
	ScopedUserID      string   `json:"scopedUserId"`
	MonthlyLimit      int64    `json:"monthlyLimit"`
	RequestsThisMonth int      `json:"requestsThisMonth"`
	ExpiresAt         string   `json:"expiresAt,omitempty"`
	CreatedAt         string   `json:"createdAt"`
}

func newAdminApiKeyView(k *model.ApiKey) adminApiKeyView {
	prefix := k.KeyPrefix
	if prefix == "" {
		prefix = model.APIKeyPrefix(k.Key)
	}
	if prefix != "" {
		prefix += "..."
	}
	v := adminApiKeyView{
		ID:                k.ID,
		UserID:            k.UserID,
		Name:              k.Name,
		KeyPrefix:         prefix,
		Enabled:           k.Enabled,
		IsExpired:         k.IsExpired(),
		Scopes:            k.GetScopes(),
		RequestsThisMonth: k.RequestsThisMonth,
	}
	if ids := k.GetScopedClientIDs(); ids != nil {
		v.ScopedClientIDs = ids
	} else {
		v.ScopedClientIDs = []string{}
	}
	if k.ScopedUserID.Valid {
		v.ScopedUserID = k.ScopedUserID.String
	}
	v.MonthlyLimit = k.MonthlyLimitOrZero()
	if k.ExpiresAt != nil && k.ExpiresAt.Valid {
		v.ExpiresAt = k.ExpiresAt.Time.Format("2006-01-02T15:04:05Z07:00")
	}
	if k.CreatedAt.Valid {
		v.CreatedAt = k.CreatedAt.Time.Format("2006-01-02T15:04:05Z07:00")
	}
	return v
}

func AdminKeysRouter(db *database.DB) chi.Router {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		offset, limit := parsePagination(r)
		keys, total, err := db.ApiKeyStore().FindAllPaginated(r.Context(), offset, limit)
		if err != nil {
			log.Error().Err(err).Msg("admin keys: list failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to list keys")
			return
		}
		views := make([]adminApiKeyView, 0, len(keys))
		for _, k := range keys {
			views = append(views, newAdminApiKeyView(k))
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"keys":   views,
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
		key, err := db.ApiKeyStore().FindByID(r.Context(), id)
		if err != nil || key == nil {
			helpers.WriteError(w, http.StatusNotFound, "Key not found")
			return
		}
		helpers.WriteJSON(w, http.StatusOK, newAdminApiKeyView(key))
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
		key, err := db.ApiKeyStore().FindByID(r.Context(), id)
		if err != nil || key == nil {
			helpers.WriteError(w, http.StatusNotFound, "Key not found")
			return
		}
		changed := false
		if v, ok := body["enabled"].(bool); ok {
			key.Enabled = v
			changed = true
		}
		if v, ok := body["scopes"].([]any); ok {
			scopes := make([]string, 0, len(v))
			for _, s := range v {
				if str, ok := s.(string); ok {
					scopes = append(scopes, str)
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
			key.Scopes = model.ScopesString(scopes)
			changed = true
		}
		if !changed {
			helpers.WriteError(w, http.StatusBadRequest, "No supported fields to update")
			return
		}
		if key.Enabled && key.HasUserBoundWebhookScope() {
			helpers.WriteError(w, http.StatusBadRequest, model.WebhooksManageUserBoundError)
			return
		}
		if err := db.ApiKeyStore().Update(r.Context(), key); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to update key")
			return
		}
		// So the edit applies now, not after the cache TTL.
		middleware.InvalidateCachedAuthForUser(key.UserID)
		ws.CloseClientAPIConnectionsForScopedKey(id, 4002, "API key permissions changed")
		auditAdmin(r, db, "key.update", "apiKey", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, newAdminApiKeyView(key))
	})

	r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseInt64Param(w, r, "id")
		if !ok {
			return
		}
		// Read before the delete: the cache is keyed by user, and the row is the
		// only record of the owner. Without the row the eviction cannot run,
		// thus a read fault stops the delete.
		key, err := db.ApiKeyStore().FindByID(r.Context(), id)
		if err != nil {
			log.Error().Err(err).Int64("keyId", id).Msg("Failed to read the key before its revoke")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to revoke key")
			return
		}
		if key == nil {
			helpers.WriteError(w, http.StatusNotFound, "Key not found")
			return
		}
		if err := db.ApiKeyStore().Delete(r.Context(), id); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to revoke key")
			return
		}
		cleanUpDeletedKey(r.Context(), db, key.UserID, id, "API key revoked")
		auditAdmin(r, db, "key.revoke", "apiKey", strconv.FormatInt(id, 10), "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Key revoked"})
	})

	return r
}
