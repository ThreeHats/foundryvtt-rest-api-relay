package ws

import (
	"context"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/rs/zerolog/log"
)

type KnownClientsConfig struct {
	Manager *ClientManager
	DB      *database.DB
}

// RegisterKnownClientsHandler installs the WS message handler for the
// `get-known-clients` action. It returns all the Foundry worlds (KnownClients)
// of the account that owns the authenticated connection token. Each world
// carries its live online status and its headless auto-start capability.
//
// @ws-type    get-known-clients
// @ws-result  known-clients-result
// @ws-summary List all worlds known to this relay account (online and offline)
// @ws-description Requires connection-token authentication. Returns all
// @ws-description KnownClients for the account, including offline worlds that
// @ws-description can be auto-started via remote-request.
// @ws-note    A connection token that is paired with a different client ID receives an error response.
// @ws-send requestId {string} required  Correlation ID echoed back in the result
// @ws-recv clients   {array}  required  Array of KnownClient objects (may be empty)
// @ws-recv error     {string} optional  Error message if the request failed
func RegisterKnownClientsHandler(cfg KnownClientsConfig) {
	if cfg.Manager == nil || cfg.DB == nil {
		log.Warn().Msg("RegisterKnownClientsHandler got an incomplete config. Skipping")
		return
	}

	cfg.Manager.OnMessageType("get-known-clients", func(client *Client, data map[string]any) {
		requestID, _ := data["requestId"].(string)

		sendError := func(msg string) {
			client.Send(map[string]any{
				"type":      "known-clients-result",
				"requestId": requestID,
				"error":     msg,
				"clients":   []any{},
			})
		}

		tokenID := client.ConnectionTokenID()
		if tokenID == 0 {
			sendError("get-known-clients requires connection-token authentication")
			return
		}

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		token, err := cfg.DB.ConnectionTokenStore().FindByID(ctx, tokenID)
		if err != nil || token == nil {
			sendError("connection token not found or revoked")
			return
		}

		// The reply carries the cross-world grants of the claimed clientId,
		// thus a token paired to one world must not read another's. An empty
		// ClientID is a headless or a pre-pairing token and stays permitted.
		if token.ClientID != "" && token.ClientID != client.ID() {
			sendError("connection token is not paired with this client ID")
			return
		}

		knownClients, err := cfg.DB.KnownClientStore().FindAllByUser(ctx, token.UserID)
		if err != nil {
			sendError("failed to retrieve known clients")
			return
		}

		clientList := make([]map[string]any, 0, len(knownClients))
		for _, kc := range knownClients {
			isOnline := cfg.Manager.IsClientOnlineAnywhere(ctx, kc.ClientID)

			worldTitle := ""
			if kc.WorldTitle.Valid {
				worldTitle = kc.WorldTitle.String
			}
			customName := ""
			if kc.CustomName.Valid {
				customName = kc.CustomName.String
			}
			systemTitle := ""
			if kc.SystemTitle.Valid {
				systemTitle = kc.SystemTitle.String
			}
			systemID := ""
			if kc.SystemID.Valid {
				systemID = kc.SystemID.String
			}

			publicUrl := ""
			if kc.PublicUrl.Valid {
				publicUrl = kc.PublicUrl.String
			}

			clientList = append(clientList, map[string]any{
				"clientId":     kc.ClientID,
				"worldTitle":   worldTitle,
				"customName":   customName,
				"systemTitle":  systemTitle,
				"systemId":     systemID,
				"isOnline":     isOnline,
				"canAutoStart": bool(kc.AutoStartOnRemoteRequest),
				"publicUrl":    publicUrl,
			})
		}

		// Cross-world permissions are world-level, so read them from KnownClient by
		// client.ID(). Not token.ClientID: a headless token starts without one.
		currentClientID := client.ID()
		var tokenScopes []string
		var tokenAllowedTargets []string
		for _, kc := range knownClients {
			if kc.ClientID == currentClientID {
				tokenScopes = kc.GetRemoteScopes()
				tokenAllowedTargets = kc.GetAllowedTargets()
				break
			}
		}
		if tokenScopes == nil {
			tokenScopes = []string{}
		}
		if tokenAllowedTargets == nil {
			tokenAllowedTargets = []string{}
		}

		client.Send(map[string]any{
			"type":                "known-clients-result",
			"requestId":           requestID,
			"clients":             clientList,
			"tokenScopes":         tokenScopes,
			"tokenAllowedTargets": tokenAllowedTargets,
		})

		log.Debug().
			Str("clientId", client.ID()).
			Int("count", len(clientList)).
			Msg("Sent known-clients-result")
	})

	log.Info().Msg("Registered get-known-clients handler")
}
