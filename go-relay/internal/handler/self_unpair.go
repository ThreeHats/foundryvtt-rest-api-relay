package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

// SelfUnpairHandler revokes the connection token in the request body and drops
// any WebSocket using it.
//
// The world's KnownClients row survives on purpose, keeping its cross-world
// config, credentials and auto-start settings for a later re-pair; removing the
// world is a dashboard action. Always 200: the module clears its local settings
// either way.
func SelfUnpairHandler(db *database.DB, manager *ws.ClientManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Token string `json:"token"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Token == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Missing token")
			return
		}

		hash := sha256.Sum256([]byte(body.Token))
		tokenHash := hex.EncodeToString(hash[:])

		ctx := r.Context()

		ct, err := db.ConnectionTokenStore().FindByTokenHash(ctx, tokenHash)
		if err != nil {
			log.Warn().Err(err).Msg("SelfUnpair: token lookup error")
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Token not found; nothing to clean up"})
			return
		}
		if ct == nil {
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Token not found; nothing to clean up"})
			return
		}

		clientID := ct.ClientID
		userID := ct.UserID

		// The owner id comes from the matched row, keeping this an owner-only delete.
		if err := db.ConnectionTokenStore().Delete(ctx, ct.ID, userID); err != nil {
			log.Warn().Err(err).Int64("tokenId", ct.ID).Msg("SelfUnpair: failed to delete token")
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": false, "message": "Failed to delete token"})
			return
		}

		// After the delete: a module that connects again at once must find no
		// token.
		if manager != nil {
			n := manager.BroadcastDisconnectByConnectionToken(ctx, ct.ID, "Unpaired by owner")
			if n > 0 {
				log.Info().Str("clientId", clientID).Int("connections", n).Msg("SelfUnpair: force-disconnected live connection(s)")
			}
		}

		log.Info().Str("clientId", clientID).Int64("userId", userID).Msg("SelfUnpair: connection token deleted")

		helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Unpaired successfully"})
	}
}
