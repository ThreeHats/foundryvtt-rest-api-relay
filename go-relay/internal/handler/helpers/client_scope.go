package helpers

import (
	"net/http"

	"github.com/rs/zerolog/log"
)

// Narrow, so a test can supply a fake without a WebSocket rig.
type ClientLister interface {
	GetConnectedClients(apiKey string) []string
	ClientAPIKey(id string) string
}

// ResolveClientID is the single clientId resolution and scoped-key enforcement
// path, shared by CreateAPIRoute and the bespoke handlers:
//
//   - A clientId owned by a DIFFERENT account gives 403 (the cross-account gate,
//     see callerOwnsClient), as does an explicit out-of-scope clientId.
//   - A key bound to exactly one client selects it.
//   - With no clientId, auto-resolve over the account's connected clients,
//     filtered to the key's allowed set: one wins, zero tries a headless
//     auto-start then 404s, several give 400 listing the candidates.
//   - With no clientId and no account in the auth context, it gives 400.
//
// The error response is already written when ok is false; return at once.
func ResolveClientID(w http.ResponseWriter, r *http.Request, manager ClientLister, requestedClientID string) (clientID string, ok bool) {
	reqCtx := GetRequestContext(r)
	clientID = requestedClientID

	if reqCtx != nil && reqCtx.ScopedKey != nil {
		sk := reqCtx.ScopedKey
		if len(sk.ScopedClientIDs) > 0 {
			if clientID != "" {
				if !sk.CanAccessClient(clientID) {
					WriteError(w, http.StatusForbidden, "API key is not authorized for this client")
					return "", false
				}
			} else if len(sk.ScopedClientIDs) == 1 {
				clientID = sk.ScopedClientIDs[0]
			}
		} else if sk.ScopedClientID != "" {
			// A guard: the auth middleware copies the singular field into the plural
			// one, so only a hand-built context reaches here.
			clientID = sk.ScopedClientID
		}
	}

	if clientID != "" {
		if !callerOwnsClient(reqCtx, manager, clientID) {
			ev := log.Warn().
				Str("clientId", clientID).
				Str("method", r.Method).
				Str("path", r.URL.Path)
			if reqCtx != nil && reqCtx.ScopedKey != nil {
				ev = ev.Str("keyPrefix", reqCtx.ScopedKey.KeyPrefix)
			}
			if u, uok := reqCtx.GetUser(); uok {
				ev = ev.Int64("userId", u.ID)
			}
			ev.Msg("Cross-account clientId refused: the client belongs to a different account")
			WriteError(w, http.StatusForbidden, "This API key is not authorized for this client ID")
			return "", false
		}
		return clientID, true
	}

	masterKey := ""
	if reqCtx != nil {
		masterKey = reqCtx.MasterAPIKey
	}
	if masterKey == "" {
		WriteError(w, http.StatusBadRequest, "'clientId' is required")
		return "", false
	}

	clients := manager.GetConnectedClients(masterKey)

	if reqCtx.ScopedKey != nil && reqCtx.ScopedKey.HasClientRestrictions() {
		filtered := make([]string, 0, len(clients))
		for _, c := range clients {
			if reqCtx.ScopedKey.CanAccessClient(c) {
				filtered = append(filtered, c)
			}
		}
		clients = filtered
	}

	switch len(clients) {
	case 1:
		return clients[0], true
	case 0:
		// No clientId is known here, so an unrestricted key gets nothing.
		if AutoStartFunc != nil {
			if autoID := AutoStartFunc(reqCtx, ""); autoID != "" {
				return autoID, true
			}
		}
		// Nothing connected and no target named, so there is nothing to start. The
		// caller must pass ?clientId=<world> (the relay does NOT read an
		// x-client-id header) or bind the key to one client.
		ev := log.Warn().
			Str("method", r.Method).
			Str("path", r.URL.Path).
			Bool("hasAutoStart", AutoStartFunc != nil)
		if reqCtx.ScopedKey != nil {
			ev = ev.Str("keyPrefix", reqCtx.ScopedKey.KeyPrefix).
				Int("keyClientCount", len(reqCtx.ScopedKey.ScopedClientIDs)).
				Bool("keyClientBound", reqCtx.ScopedKey.ScopedClientID != "")
		}
		if u, uok := reqCtx.GetUser(); uok {
			ev = ev.Int64("userId", u.ID)
		}
		ev.Msg("No client is connected, and no target clientId can auto-start. Pass ?clientId=<world>, or bind the API key to one client")
		WriteError(w, http.StatusNotFound, "No connected Foundry clients found")
		return "", false
	default:
		WriteJSON(w, http.StatusBadRequest, map[string]any{
			"error":            "Multiple clients connected. Please specify clientId.",
			"connectedClients": clients,
		})
		return "", false
	}
}

// callerOwnsClient is the cross-account (IDOR) gate for every caller-supplied
// clientId, which is not a secret: the module keeps it in a world-scope setting
// every player can read.
//
// It matches only clients connected to THIS instance, so an offline or remote
// client passes through to a later gate: an offline one 404s and auto-starts via
// AutoStartForKnownClient, which sees only the caller's worlds, and a remote one
// is forwarded to the instance that repeats this check locally.
func callerOwnsClient(reqCtx *RequestContext, manager ClientLister, clientID string) bool {
	if manager == nil {
		return true
	}
	owner := manager.ClientAPIKey(clientID)
	if owner == "" {
		return true
	}
	if reqCtx == nil {
		// No principal to compare against: fail closed.
		return false
	}
	return owner == reqCtx.MasterAPIKey
}
