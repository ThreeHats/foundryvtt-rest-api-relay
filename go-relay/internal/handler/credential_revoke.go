package handler

import (
	"context"
	"errors"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

var errRevokeUserNotFound = errors.New("user not found")

// credentialRevokeResult counts what revokeAllCredentials deleted.
type credentialRevokeResult struct {
	ScopedKeys          int64 `json:"scopedKeys"`
	ConnectionTokens    int64 `json:"connectionTokens"`
	Webhooks            int64 `json:"webhooks"`
	Sessions            int64 `json:"sessions"`
	ClientsDisconnected int   `json:"clientsDisconnected"`
}

// revokeAllCredentials deletes every credential of the account: scoped keys,
// connection tokens, key-bound webhooks, login sessions and admin sessions. It
// also sets a new account hash and disconnects the clients registered under the
// old one. The new hash is not returned: no route accepts a master key. Stored
// Foundry credentials stay.
func revokeAllCredentials(ctx context.Context, db *database.DB, cfg *config.Config, manager *ws.ClientManager, userID int64) (*credentialRevokeResult, error) {
	user, err := db.UserStore().FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errRevokeUserNotFound
	}

	newKey, err := model.GenerateAPIKey()
	if err != nil {
		return nil, err
	}

	// ClientManager registers the module clients under the old hash, and it is
	// the only handle on them once the row is updated.
	oldIdentifier := user.APIKeyHash.String

	user.APIKey = newKey // transient field. Update() hashes it into APIKeyHash
	user.APIKeyRotationRequired = false
	if err := db.UserStore().Update(ctx, user); err != nil {
		return nil, err
	}

	// A scan by user id clears each cached key of the account.
	middleware.InvalidateCachedAuthForUser(user.ID)

	res := &credentialRevokeResult{}
	res.Sessions, _ = db.SessionStore().DeleteAllByUser(ctx, user.ID)
	// An admin cookie needs no DB row, thus the admin sessions must be denied.
	if err := middleware.DenyAllAdminSessions(ctx, db, user.ID, cfg.AdminSessionMaxHours); err != nil {
		log.Warn().Err(err).Int64("userId", user.ID).Msg("Failed to revoke the admin sessions during credential revoke")
	}

	// Read the key ids before the delete: the consumer connections and the SSE
	// streams of each key close by key id.
	keys, _ := db.ApiKeyStore().FindAllByUser(ctx, user.ID)
	res.ScopedKeys, _ = db.ApiKeyStore().DeleteAllByUser(ctx, user.ID)
	if res.ScopedKeys > 0 {
		log.Info().Int64("deleted", res.ScopedKeys).Int64("userId", user.ID).Msg("Deleted scoped keys due to credential revoke")
	}
	for _, k := range keys {
		ws.CloseClientAPIConnectionsForScopedKey(k.ID, 4002, "Account credentials revoked")
	}

	// Those keys' webhooks lose their authority, so remove them.
	whDeleted, whErr := db.WebhookStore().DeleteKeyBoundByUser(ctx, user.ID)
	if whErr != nil {
		log.Warn().Err(whErr).Int64("userId", user.ID).Msg("Failed to delete key-bound webhooks during credential revoke")
	} else {
		res.Webhooks = whDeleted
		if whDeleted > 0 {
			log.Info().Int64("deleted", whDeleted).Int64("userId", user.ID).Msg("Deleted key-bound webhooks due to credential revoke")
		}
	}

	tokensDeleted, tokErr := db.ConnectionTokenStore().DeleteAllByUser(ctx, user.ID)
	if tokErr != nil {
		log.Warn().Err(tokErr).Int64("userId", user.ID).Msg("Failed to delete connection tokens during credential revoke")
	} else {
		res.ConnectionTokens = tokensDeleted
		if tokensDeleted > 0 {
			log.Info().Int64("deleted", tokensDeleted).Int64("userId", user.ID).Msg("Deleted connection tokens due to credential revoke")
		}
	}

	// Again: a request between the first clear and the key deletes could have
	// re-cached one.
	middleware.InvalidateCachedAuthForUser(user.ID)

	// Broadcast, so sessions on every instance stop, not just this one's.
	if manager != nil && oldIdentifier != "" {
		res.ClientsDisconnected = manager.BroadcastDisconnectByAPIKey(ctx, oldIdentifier, "Account credentials revoked")
		if res.ClientsDisconnected > 0 {
			log.Info().Int("count", res.ClientsDisconnected).Int64("userId", user.ID).Msg("Disconnected clients due to credential revoke")
		}
	}
	// A module that connected after the account row changed and before its
	// token was deleted is registered under the new hash.
	if manager != nil {
		if n := manager.BroadcastDisconnectByAPIKey(ctx, model.HashAPIKey(newKey), "Account credentials revoked"); n > 0 {
			res.ClientsDisconnected += n
			log.Info().Int("count", n).Int64("userId", user.ID).Msg("Disconnected clients that connected during the credential revoke")
		}
	}

	return res, nil
}
