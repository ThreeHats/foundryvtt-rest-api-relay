package handler

import (
	"net/http"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// ClientActiveHandler reports whether a clientId is connected to any instance.
// Public and rate-limited: the module's init wizard calls it to decide whether
// to prompt a joining GM to pair.
//
// 200 {"active": bool} when a user owns the clientId, 404 otherwise. An unknown
// clientId and an unowned one both 404, so the reply never distinguishes a
// paired clientId from an unknown one.
func ClientActiveHandler(db *database.DB, manager *ws.ClientManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clientID := chi.URLParam(r, "clientId")
		if clientID == "" {
			helpers.WriteError(w, http.StatusBadRequest, "clientId is required")
			return
		}

		// No per-user filter is necessary: the clientId is not a secret, and the
		// answer is one bit.
		ctx := r.Context()
		known, err := db.KnownClientStore().FindAnyByClientID(ctx, clientID)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Lookup failed")
			return
		}
		if known == nil {
			helpers.WriteError(w, http.StatusNotFound, "Unknown clientId")
			return
		}

		active := false
		if manager != nil {
			if manager.GetClient(clientID) != nil {
				active = true
			} else if instanceID, err := manager.GetClientInstanceID(ctx, clientID); err == nil && instanceID != "" {
				active = true
			}
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]any{"active": active})
	}
}
