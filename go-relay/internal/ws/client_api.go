package ws

import (
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

type WSEventSub struct {
	ClientID string
	Channel  string // see validChannels in handleWSSubscribe
	SendFunc func(data any) bool
	Remove   func() // Cleanup function to call on unsubscribe/disconnect
}

// An interface, so the ws layer need not import handler/helpers.
type SSEManagerInterface interface {
	AddWSEventFunc(clientID, channel, boundUserID string, sendFunc func(data any) bool) (remove func(), ok bool)
}

type ClientAPIConfig struct {
	PingInterval            time.Duration
	MaxMessageBytes         int64 // 0 means no limit
	ValidateAPIKey          func(token string) (*APIKeyValidation, error)
	ValidateConnectionToken func(token string) (masterAPIKey string, allowedIPs string, tokenName string, tokenID int64, boundClientID string, err error)
	// TrackUsage applies the usage limits of the HTTP API to one request action
	// and counts the action. apiKey is the scoped key of the connection. nil
	// lets the action through.
	TrackUsage func(apiKey string) *UsageRefusal
	// MonthlyLimitReached gives the message of the monthly limit that the key
	// or its account has reached, or "". It counts nothing.
	MonthlyLimitReached func(apiKey string) string
	// RevalidateInterval is the time between two checks of an open session.
	// 0 gives clientAPIRevalidateInterval.
	RevalidateInterval time.Duration
	// AutoStart(masterAPIKey, scopedClientID, scopedUserID) returns the new
	// clientID, or "".
	AutoStart func(masterAPIKey, scopedClientID, scopedUserID string) string
	// AfterForward runs for each action that the relay sent to the module, as
	// the AfterForward of an HTTP route does. userID is the relay account and
	// apiKeyID is the scoped key. It must not block and must not change payload.
	AfterForward func(action string, userID, apiKeyID int64, clientID string, payload map[string]any)
	// Audit runs one time for each request action of a consumer: when the
	// result goes out, or when the relay refuses the action. It is the audit
	// row that AuditLogMiddleware writes for an HTTP call. It must not block.
	Audit               func(call ClientAPICall)
	SSEManager          SSEManagerInterface
	InteractiveSessions *InteractiveSessionManager
}

// UsageRefusal tells a consumer why a usage limit refuses one request action.
type UsageRefusal struct {
	Error string
	// RetryAfterSeconds is set for the per-minute limit only.
	RetryAfterSeconds int
}

// ClientAPICall is one request action that a consumer sent on /ws/api.
type ClientAPICall struct {
	Action    string
	UserID    int64
	APIKeyID  int64
	KeyPrefix string
	ClientID  string
	// Status is the HTTP status that the same result has on an HTTP route.
	Status  int
	Latency time.Duration
}

type clientWSState struct {
	mu                sync.Mutex
	apiKey            string
	masterAPIKey      string
	userID            int64 // relay DB user ID, 0 when unknown
	scopedKeyID       int64 // the ApiKeys row that authenticated
	connTokenID       int64 // always 0: /ws/api refuses connection tokens
	clientID          string
	scopedUserID      string
	conn              *websocket.Conn
	writer            *consumerWriter   // the only write path to conn
	consumerID        string            // stable identity for interactive session cleanup
	policy            *clientKeyPolicy  // scope + endpoint policy of the authenticated token
	pendingRequestIDs map[string]string // internalID -> clientRequestID
	subscriptions     []*WSEventSub
	done              chan struct{}
	semaphore         chan struct{} // limits concurrent goroutines spawned per connection
}

// clientKeyPolicy carries the same authorization the HTTP auth middleware puts
// on a request, so /ws/api applies the gates of the HTTP routes and POST /batch.
//
// A scoped key holds an EXPLICIT scope list, and an empty list denies all. The
// zero value grants nothing, thus a principal the relay does not recognize is
// refused rather than let through. A connection token gets the zero value too:
// /ws/api refuses it at auth.
type clientKeyPolicy struct {
	principal         PrincipalKind
	scopes            []string
	endpointAllowlist []string
	endpointDenylist  []string
	scopedClientIDs   []string
	scopedUserID      string
	scopedUserIDs     map[string]string
}

// policyFromValidation fails closed: anything but a scoped key gets the
// deny-all policy.
func policyFromValidation(v *APIKeyValidation) *clientKeyPolicy {
	if v == nil || !v.Valid {
		return &clientKeyPolicy{}
	}
	switch v.Principal {
	case PrincipalScopedKey:
		return &clientKeyPolicy{
			principal:         PrincipalScopedKey,
			scopes:            v.Scopes,
			endpointAllowlist: v.EndpointAllowlist,
			endpointDenylist:  v.EndpointDenylist,
			scopedClientIDs:   v.ClientAllowlist(),
			scopedUserID:      v.ScopedUserID,
			scopedUserIDs:     v.ScopedUserIDs,
		}
	default:
		return &clientKeyPolicy{}
	}
}

// hasScope reads the explicit list. A nil policy holds nothing.
func (p *clientKeyPolicy) hasScope(scope string) bool {
	return p != nil && model.HasScope(p.scopes, scope)
}

// scopeList is the list to stamp on a forwarded message. It is never nil: an
// absent _scopes means "every scope" to the module.
func (p *clientKeyPolicy) scopeList() []string {
	if p == nil || p.scopes == nil {
		return []string{}
	}
	return p.scopes
}

// permits returns why this connection may not run the action, or "". Same three
// gates as the HTTP route: the action maps to a scope, the key holds it, and the
// key's endpoint allow/denylist permits the serving route.
func (p *clientKeyPolicy) permits(action string) string {
	requiredScope, known := model.ScopeForAction(action)
	if !known {
		return fmt.Sprintf("action %q has no scope mapping and cannot run over the client API", action)
	}
	if !p.hasScope(requiredScope) {
		return fmt.Sprintf("missing required scope %q for action %q", requiredScope, action)
	}
	path, hasPath := model.RoutePathForAction(action)
	if !hasPath {
		return fmt.Sprintf("action %q has no endpoint mapping and cannot run over the client API", action)
	}
	if !model.EndpointPermitted(path, p.endpointAllowlist, p.endpointDenylist) {
		return fmt.Sprintf("this API key is not permitted to call %s (action %q)", path, action)
	}
	return ""
}

// canAccessClient applies the client allowlist of the key, as ResolveClientID
// does on HTTP and in POST /batch. No allowlist means every client of the
// account.
func (p *clientKeyPolicy) canAccessClient(clientID string) bool {
	if p == nil || len(p.scopedClientIDs) == 0 {
		return true
	}
	return slices.Contains(p.scopedClientIDs, clientID)
}

// userIDForClient returns the Foundry userId to run as. An empty result means
// no user binding for this client: the key runs at GM level there. The rule is
// the same as helpers.ScopedKeyInfo.UserIDForClient: a per-client map wins
// over the single binding, and a client with no entry has no binding.
func (p *clientKeyPolicy) userIDForClient(clientID string) string {
	if p == nil {
		return ""
	}
	if len(p.scopedUserIDs) > 0 {
		return p.scopedUserIDs[clientID]
	}
	return p.scopedUserID
}

// errClientAPIConnectionToken refuses a connection token on /ws/api. The token
// is the credential of the module in one world. It holds no scope list and no
// client allowlist, thus on this transport it would reach every world of the
// account with every scope. Cross-world access goes through the remote-request
// tunnel of the module, which applies allowedTargetClients and remoteScopes.
var errClientAPIConnectionToken = errors.New("connection token on /ws/api")

// clientAPIConnectionTokenRefusal is the close reason for a connection token.
const clientAPIConnectionTokenRefusal = "Connection tokens are not accepted on /ws/api: use a scoped API key"

// clientAPIValidateToken accepts a scoped API key only. It checks for a
// connection token first, so that the refusal can tell the caller why.
func clientAPIValidateToken(cfg *ClientAPIConfig, token string) (matchKey string, scopedUserID string, validation *APIKeyValidation, err error) {
	if cfg.ValidateConnectionToken != nil {
		masterAPIKey, _, _, _, _, ctErr := cfg.ValidateConnectionToken(token)
		if ctErr == nil && masterAPIKey != "" {
			return "", "", nil, errClientAPIConnectionToken
		}
	}

	if cfg.ValidateAPIKey != nil {
		validation, err = cfg.ValidateAPIKey(token)
		if errors.Is(err, ErrAuthUnavailable) {
			return "", "", nil, err
		}
		if err != nil || validation == nil || !validation.Valid {
			return "", "", nil, fmt.Errorf("invalid API key")
		}
		matchKey = validation.MasterAPIKey
		if matchKey == "" {
			matchKey = token
		}
		return matchKey, validation.ScopedUserID, validation, nil
	}

	return "", "", nil, fmt.Errorf("no validators configured")
}

// clientAPIResolveAndValidate validates the token and resolves the clientID.
func clientAPIResolveAndValidate(manager *ClientManager, cfg *ClientAPIConfig, token, clientID string) (matchKey, resolvedClientID, scopedUserID string, validation *APIKeyValidation, httpErr string, httpStatus int) {
	truncatedToken := token
	if len(truncatedToken) > 8 {
		truncatedToken = truncatedToken[:8] + "..."
	}

	matchKey, scopedUserID, validation, err := clientAPIValidateToken(cfg, token)
	if errors.Is(err, errClientAPIConnectionToken) {
		log.Warn().Str("token", truncatedToken).Msg("WS /ws/api rejected: connection token")
		return "", "", "", nil, clientAPIConnectionTokenRefusal, http.StatusUnauthorized
	}
	if errors.Is(err, ErrAuthUnavailable) {
		log.Warn().Str("token", truncatedToken).Msg("WS /ws/api: the key check could not run")
		return "", "", "", nil, "Authentication temporarily unavailable. Try again.", http.StatusServiceUnavailable
	}
	if err != nil {
		log.Warn().Str("token", truncatedToken).Msg("WS /ws/api rejected: invalid API key")
		return "", "", "", nil, "Invalid API key", http.StatusUnauthorized
	}

	truncatedMatchKey := matchKey
	if len(truncatedMatchKey) > 8 {
		truncatedMatchKey = truncatedMatchKey[:8] + "..."
	}
	log.Debug().Str("token", truncatedToken).Str("matchKey", truncatedMatchKey).Msg("WS API key validated")

	// The client allowlist of the key, read the way the HTTP path reads it. It
	// is the only client restriction the dashboard writes, thus this transport
	// enforces nothing without it.
	allowlist := validation.ClientAllowlist()
	if clientID == "" && len(allowlist) == 1 {
		clientID = allowlist[0]
	}
	if clientID != "" && len(allowlist) > 0 && !slices.Contains(allowlist, clientID) {
		log.Warn().Str("clientId", clientID).Msg("WS /ws/api rejected: clientId outside the key's allowlist")
		return "", "", "", nil, "API key is not authorized for this client ID", http.StatusForbidden
	}

	if clientID == "" {
		clients := manager.GetConnectedClients(matchKey)
		if len(allowlist) > 0 {
			permitted := make([]string, 0, len(clients))
			for _, c := range clients {
				if slices.Contains(allowlist, c) {
					permitted = append(permitted, c)
				}
			}
			clients = permitted
		}
		log.Debug().Str("matchKey", truncatedMatchKey).Int("connectedClients", len(clients)).Msg("WS auto-resolving clientId")
		switch len(clients) {
		case 1:
			clientID = clients[0]
			log.Debug().Str("clientId", clientID).Msg("WS auto-resolved clientId")
		case 0:
			if cfg.AutoStart != nil && validation != nil {
				if autoID := cfg.AutoStart(matchKey, validation.ScopedClientID, validation.ScopedUserID); autoID != "" {
					clientID = autoID
					log.Info().Str("clientId", clientID).Msg("WS auto-started headless session")
					break
				}
			}
			log.Warn().Str("matchKey", truncatedMatchKey).Msg("WS /ws/api rejected: no connected clients")
			return "", "", "", nil, "No connected Foundry client found", http.StatusNotFound
		default:
			log.Warn().Int("count", len(clients)).Msg("WS /ws/api rejected: multiple clients")
			return "", "", "", nil, "Multiple clients connected. Please specify clientId.", http.StatusBadRequest
		}
	}

	// Again, on the resolved id: an auto-started session picks its own world, and
	// that world must be one the key may use.
	if len(allowlist) > 0 && !slices.Contains(allowlist, clientID) {
		log.Warn().Str("clientId", clientID).Msg("WS /ws/api rejected: resolved clientId outside the key's allowlist")
		return "", "", "", nil, "API key is not authorized for this client ID", http.StatusForbidden
	}

	foundryClient := manager.GetClient(clientID)
	if foundryClient == nil {
		log.Warn().Str("clientId", clientID).Msg("WS /ws/api rejected: client not found")
		return "", "", "", nil, "Invalid clientId", http.StatusNotFound
	}
	if foundryClient.APIKey() != matchKey {
		log.Warn().Str("clientId", clientID).Msg("WS /ws/api rejected: key mismatch")
		return "", "", "", nil, "API key does not match the specified clientId", http.StatusForbidden
	}

	return matchKey, clientID, scopedUserID, validation, "", 0
}

func startClientWSPumps(conn *websocket.Conn, manager *ClientManager, pending *PendingRequests, cfg *ClientAPIConfig, token, matchKey, clientID, scopedUserID string, userID int64, policy *clientKeyPolicy, validation *APIKeyValidation) {
	if policy == nil {
		policy = &clientKeyPolicy{}
	}
	var scopedKeyID, connTokenID int64
	if validation != nil {
		scopedKeyID = validation.ScopedKeyID
		connTokenID = validation.ConnectionTokenID
	}
	state := &clientWSState{
		apiKey:            token,
		masterAPIKey:      matchKey,
		userID:            userID,
		scopedKeyID:       scopedKeyID,
		connTokenID:       connTokenID,
		clientID:          clientID,
		scopedUserID:      scopedUserID,
		conn:              conn,
		writer:            newConsumerWriter(conn),
		consumerID:        randomStr(8),
		policy:            policy,
		pendingRequestIDs: make(map[string]string),
		done:              make(chan struct{}),
		semaphore:         make(chan struct{}, 100),
	}

	registerClientAPIConn(state)

	kp := token
	if len(kp) > 8 {
		kp = kp[:8]
	}
	log.Info().Str("clientId", clientID).Int64("userId", userID).Str("keyPrefix", kp).Msg("Client WS connected")

	state.writer.SendJSON(map[string]any{
		"type":           "connected",
		"clientId":       clientID,
		"supportedTypes": pendingRequestTypesList(),
		"eventChannels":  []string{"chat-events", "roll-events", "hooks", "combat-events", "actor-events", "scene-events"},
	})

	go func() {
		ticker := time.NewTicker(cfg.PingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := state.writer.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second)); err != nil {
					return
				}
			case <-state.done:
				return
			}
		}
	}()

	// The policy is a snapshot of the key at connect time. Without this loop a
	// deleted, disabled or expired key keeps its session alive until the peer
	// closes it.
	go revalidateClientAPILoop(manager, cfg, state)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error().Str("clientId", clientID).Interface("panic", r).Msg("Client WS read loop panicked")
			}
			close(state.done)
			state.writer.Close()
			unregisterClientAPIConn(state)
			cleanupClientWSState(state, pending, cfg, manager)
			dkp := state.apiKey
			if len(dkp) > 8 {
				dkp = dkp[:8]
			}
			log.Info().Str("clientId", clientID).Int64("userId", state.userID).Str("keyPrefix", dkp).Msg("Client WS disconnected")
		}()

		for {
			_, messageBytes, err := conn.ReadMessage()
			if err != nil {
				if errors.Is(err, websocket.ErrReadLimit) {
					logMessageTooBig(clientID, cfg.MaxMessageBytes)
				} else if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure, websocket.CloseNoStatusReceived) {
					log.Error().Err(err).Str("clientId", clientID).Msg("Client WS read error")
				}
				return
			}

			var msg map[string]any
			if err := json.Unmarshal(messageBytes, &msg); err != nil {
				state.writer.SendJSON(map[string]any{"type": "error", "error": "Invalid JSON"})
				continue
			}

			handleClientWSMessage(state, manager, pending, cfg, msg)
		}
	}()
}

// HandleClientAPIConnection serves /ws/api. Within 10 seconds of the upgrade the
// client must send {"type":"auth","token":"<key>"}, where the token is a scoped
// API key. The relay refuses a connection token with close code 4002.
func HandleClientAPIConnection(manager *ClientManager, pending *PendingRequests, cfg *ClientAPIConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Debug().Str("url", r.URL.String()).Msg("WS /ws/api connection attempt")

		query := r.URL.Query()
		clientID := query.Get("clientId")

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Error().Err(err).Msg("Client API WebSocket upgrade failed")
			return
		}
		conn.SetReadLimit(authMessageMaxBytes)

		// Never accept a token in a URL parameter: it lands in access logs.
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))

		_, messageBytes, err := conn.ReadMessage()
		if errors.Is(err, websocket.ErrReadLimit) {
			logMessageTooBig(clientID, authMessageMaxBytes)
			conn.Close()
			return
		}
		if err != nil {
			log.Warn().Err(err).Msg("WS /ws/api auth message read failed")
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4002, "Authentication timeout"),
				time.Now().Add(2*time.Second))
			conn.Close()
			return
		}

		var authMsg struct {
			Type     string `json:"type"`
			Token    string `json:"token"`
			ClientID string `json:"clientId"`
		}
		if err := json.Unmarshal(messageBytes, &authMsg); err != nil || authMsg.Type != "auth" || authMsg.Token == "" {
			log.Warn().Msg("WS /ws/api invalid auth message")
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4002, "Invalid auth message"),
				time.Now().Add(2*time.Second))
			conn.Close()
			return
		}

		token := authMsg.Token
		if authMsg.ClientID != "" {
			clientID = authMsg.ClientID
		}

		matchKey, resolvedClientID, scopedUserID, validation, wsErr, wsStatus := clientAPIResolveAndValidate(manager, cfg, token, clientID)
		if wsErr != "" {
			log.Warn().Str("error", wsErr).Msg("WS /ws/api auth rejected")
			// 1011: the check could not run, thus the client keeps its key and
			// tries again. 4002 tells it that the key is bad.
			closeCode := 4002
			if wsStatus == http.StatusServiceUnavailable {
				closeCode = websocket.CloseInternalServerErr
			}
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(closeCode, wsErr),
				time.Now().Add(2*time.Second))
			conn.Close()
			return
		}

		var userID int64
		if validation != nil {
			userID = validation.UserID
		}

		// Every message then passes the same gates as an HTTP call.
		policy := policyFromValidation(validation)
		// The binding for this client, not the single binding of the key: a
		// per-client map wins, as on the HTTP routes.
		scopedUserID = policy.userIDForClient(resolvedClientID)

		conn.SetReadDeadline(time.Time{})
		conn.SetReadLimit(cfg.MaxMessageBytes)
		startClientWSPumps(conn, manager, pending, cfg, token, matchKey, resolvedClientID, scopedUserID, userID, policy, validation)
	}
}

// audit reports one request action to cfg.Audit.
func (state *clientWSState) audit(cfg *ClientAPIConfig, action string, status int, start time.Time) {
	if cfg == nil || cfg.Audit == nil {
		return
	}
	prefix := state.apiKey
	if len(prefix) > 8 {
		prefix = prefix[:8]
	}
	cfg.Audit(ClientAPICall{
		Action:    action,
		UserID:    state.userID,
		APIKeyID:  state.scopedKeyID,
		KeyPrefix: prefix,
		ClientID:  state.clientID,
		Status:    status,
		Latency:   time.Since(start),
	})
}

func handleClientWSMessage(state *clientWSState, manager *ClientManager, pending *PendingRequests, cfg *ClientAPIConfig, msg map[string]any) {
	start := time.Now()
	msgType, _ := msg["type"].(string)
	requestID, _ := msg["requestId"].(string)

	if msgType == "" {
		state.writer.SendJSON(map[string]any{"type": "error", "error": "Missing \"type\" field", "requestId": requestID})
		return
	}

	if msgType == "ping" {
		state.writer.SendJSON(map[string]any{"type": "pong", "requestId": requestID})
		return
	}

	if msgType == "subscribe" {
		handleWSSubscribe(state, manager, msg, cfg)
		return
	}
	if msgType == "unsubscribe" {
		handleWSUnsubscribe(state, msg)
		return
	}

	if msgType == "interactive-session-start" {
		// A session start counts as one request. Its input messages do not: a
		// key at its limit cannot start a new session. An open session
		// continues until it ends or goes idle.
		if cfg != nil && cfg.TrackUsage != nil {
			if refusal := cfg.TrackUsage(state.apiKey); refusal != nil {
				out := map[string]any{"type": "interactive-session-error", "error": refusal.Error, "requestId": requestID}
				if refusal.RetryAfterSeconds > 0 {
					out["retryAfter"] = refusal.RetryAfterSeconds
				}
				state.writer.SendJSON(out)
				return
			}
		}
		handleInteractiveSessionStart(state, manager, cfg, msg)
		return
	}
	if msgType == "interactive-input" {
		handleInteractiveInput(state, manager, cfg, msg)
		return
	}
	if msgType == "interactive-session-end" {
		handleInteractiveSessionEnd(state, manager, cfg, msg)
		return
	}

	if !PendingRequestTypes[msgType] {
		state.writer.SendJSON(map[string]any{
			"type":      "error",
			"error":     fmt.Sprintf("Unknown message type: %q", msgType),
			"requestId": requestID,
		})
		return
	}

	// The usage limits come first, as the limit middlewares come before the
	// scope checks on HTTP. Only a request action counts: a ping, a subscription
	// and an interactive input returned above. A refused action gets no audit
	// row, thus a flood of refused actions cannot fill the audit log. HTTP
	// writes at most one row for each key in one minute. /ws/api has no such
	// row.
	if cfg != nil && cfg.TrackUsage != nil {
		if refusal := cfg.TrackUsage(state.apiKey); refusal != nil {
			out := map[string]any{
				"type":      fmt.Sprintf("%s-result", msgType),
				"error":     refusal.Error,
				"requestId": requestID,
			}
			if refusal.RetryAfterSeconds > 0 {
				out["retryAfter"] = refusal.RetryAfterSeconds
			}
			state.writer.SendJSON(out)
			return
		}
	}

	// This transport has no router or auth middleware, so it applies the scope and
	// endpoint gates itself. Without them a read-only key reaches every write.
	if denied := state.policy.permits(msgType); denied != "" {
		log.Warn().
			Str("clientId", state.clientID).
			Str("action", msgType).
			Int64("userId", state.userID).
			Msg("WS /ws/api refused an action outside the key policy")
		state.writer.SendJSON(map[string]any{
			"type":      fmt.Sprintf("%s-result", msgType),
			"error":     denied,
			"requestId": requestID,
		})
		state.audit(cfg, msgType, http.StatusForbidden, start)
		return
	}

	// The route gate covered the action; this covers the parameters that carry
	// authority of their own, such as a Macro body or addToCombat. Every
	// transport applies the same registry.
	if denied := model.ValidateActionParams(msgType, msg, state.policy.scopeList()); denied != "" {
		state.writer.SendJSON(map[string]any{
			"type":      fmt.Sprintf("%s-result", msgType),
			"error":     denied,
			"requestId": requestID,
		})
		state.audit(cfg, msgType, http.StatusBadRequest, start)
		return
	}

	if requestID == "" {
		state.writer.SendJSON(map[string]any{"type": "error", "error": "Missing \"requestId\" field for request messages"})
		state.audit(cfg, msgType, http.StatusBadRequest, start)
		return
	}

	foundryClient := state.foundryClient(manager)
	if foundryClient == nil {
		state.writer.SendJSON(map[string]any{
			"type":      fmt.Sprintf("%s-result", msgType),
			"requestId": requestID,
			"error":     "Foundry client is no longer connected",
		})
		state.audit(cfg, msgType, http.StatusNotFound, start)
		return
	}

	if foundryClient.NeedsNewerModule(msgType) {
		state.writer.SendJSON(map[string]any{
			"type":      fmt.Sprintf("%s-result", msgType),
			"requestId": requestID,
			"error":     ModuleTooOldMessage,
		})
		state.audit(cfg, msgType, http.StatusConflict, start)
		return
	}

	// At most 100 response goroutines per connection; refuse rather than queue.
	// The slot is taken before Send, thus a refused request never runs.
	select {
	case state.semaphore <- struct{}{}:
	default:
		state.writer.SendJSON(map[string]any{
			"type":      fmt.Sprintf("%s-result", msgType),
			"requestId": requestID,
			"error":     "Too many concurrent requests; try again shortly",
		})
		state.audit(cfg, msgType, http.StatusTooManyRequests, start)
		return
	}

	internalID := fmt.Sprintf("ws_%s_%d_%s", msgType, time.Now().UnixMilli(), randomStr(6))

	responseCh := make(chan *WSResponse, 1)
	pending.Store(internalID, &PendingRequest{
		ResponseCh: responseCh,
		Type:       msgType,
		ClientID:   state.clientID,
		Timestamp:  time.Now(),
	})

	state.mu.Lock()
	state.pendingRequestIDs[internalID] = requestID
	state.mu.Unlock()

	// Strip any caller-sent "_scopes": it would claim scopes the caller lacks.
	// The code below sets it from the authenticated principal.
	payload := make(map[string]any)
	for k, v := range msg {
		if k != "type" && k != "requestId" && k != "format" && k != "_scopes" {
			payload[k] = v
		}
	}

	model.NormalizeActionParams(msgType, payload)

	// Overwrites any caller-sent userId, as CreateAPIRoute does on HTTP.
	if state.scopedUserID != "" {
		payload["userId"] = state.scopedUserID
	}

	payload["type"] = msgType
	payload["requestId"] = internalID

	// Every principal stamps the field, an empty list included, otherwise no
	// scopes would read as no restriction.
	model.StampScopes(payload, state.policy.scopeList())
	if _, ok := payload["data"]; !ok {
		payload["data"] = map[string]any{}
	}

	if !foundryClient.Send(payload) {
		<-state.semaphore
		pending.Delete(internalID)
		state.mu.Lock()
		delete(state.pendingRequestIDs, internalID)
		state.mu.Unlock()
		state.writer.SendJSON(map[string]any{
			"type":      fmt.Sprintf("%s-result", msgType),
			"requestId": requestID,
			"error":     "Failed to send request to Foundry client",
		})
		state.audit(cfg, msgType, http.StatusInternalServerError, start)
		return
	}

	// A script on this transport must leave the trace of its HTTP route.
	if cfg != nil && cfg.AfterForward != nil {
		cfg.AfterForward(msgType, state.userID, state.scopedKeyID, state.clientID, payload)
	}

	go func() {
		defer func() {
			<-state.semaphore
			if r := recover(); r != nil {
				log.Error().Str("clientId", state.clientID).Interface("panic", r).Msg("Client WS response goroutine panicked")
			}
		}()
		resp, outcome := awaitClientAPIResult(responseCh, foundryClient.Done(), state.done, clientAPIRequestTimeout)
		if outcome != clientAPIAnswered {
			pending.Delete(internalID)
		}
		if outcome == clientAPIConsumerGone {
			// 499: the consumer left before the result.
			state.audit(cfg, msgType, 499, start)
			return
		}
		state.mu.Lock()
		clientReqID := state.pendingRequestIDs[internalID]
		delete(state.pendingRequestIDs, internalID)
		state.mu.Unlock()

		switch outcome {
		case clientAPIAnswered:
			status := http.StatusGatewayTimeout
			if resp != nil {
				status = resp.StatusCode
				if status == 0 {
					status = http.StatusOK
				}
			}
			state.audit(cfg, msgType, status, start)

			if resp != nil {
				var responseData map[string]any
				if resp.Data != nil {
					responseData = resp.Data
				} else if resp.RawData != nil {
					if err := json.Unmarshal(resp.RawData, &responseData); err != nil {
						responseData = map[string]any{"error": "failed to parse response"}
					}
				}
				// A response with no body still ends the request of the consumer.
				if responseData == nil {
					responseData = map[string]any{}
				}
				responseData["type"] = fmt.Sprintf("%s-result", msgType)
				responseData["requestId"] = clientReqID
				responseData["clientId"] = state.clientID
				state.writer.SendJSON(responseData)
			}
		case clientAPITimedOut:
			state.writer.SendJSON(map[string]any{
				"type":      fmt.Sprintf("%s-result", msgType),
				"requestId": clientReqID,
				"error":     "Request timed out",
			})
			state.audit(cfg, msgType, http.StatusRequestTimeout, start)
		case clientAPIModuleGone:
			state.writer.SendJSON(map[string]any{
				"type":      fmt.Sprintf("%s-result", msgType),
				"requestId": clientReqID,
				"error":     "Foundry client disconnected",
			})
			state.audit(cfg, msgType, http.StatusBadGateway, start)
		}
	}()
}

// clientAPIRequestTimeout is the time that the relay waits for the module to
// answer one request action.
const clientAPIRequestTimeout = 30 * time.Second

// clientAPIOutcome tells how the wait for one forwarded request ended.
type clientAPIOutcome int

const (
	clientAPIAnswered clientAPIOutcome = iota
	clientAPITimedOut
	clientAPIModuleGone
	clientAPIConsumerGone
)

// awaitClientAPIResult waits for the end of one forwarded request.
//
// A module can answer and then disconnect before this goroutine runs. Both
// channels are then ready, and select takes one of them at random. The answer
// must win: the module did the action, thus an error would tell the consumer
// that a write did not occur.
func awaitClientAPIResult(responseCh <-chan *WSResponse, moduleDone, consumerDone <-chan struct{}, timeout time.Duration) (*WSResponse, clientAPIOutcome) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case resp := <-responseCh:
		return resp, clientAPIAnswered
	case <-timer.C:
		return nil, clientAPITimedOut
	case <-moduleDone:
		// No answer can come now. The wait for the timer would hold the request
		// slot of the consumer for no result.
		select {
		case resp := <-responseCh:
			return resp, clientAPIAnswered
		default:
		}
		return nil, clientAPIModuleGone
	case <-consumerDone:
		return nil, clientAPIConsumerGone
	}
}

// BoundStreamRefusal is the message both transports send when a user-bound key
// asks for a stream the relay cannot filter.
//
// Hooks, actor and scene are document firehoses: they carry full document
// payloads, and the relay has no per-user rule to apply to them. The combat
// stream is not on this list. Each combatant of its event carries a hidden flag
// and an owner list, thus the relay filters it as it filters a chat whisper.
const BoundStreamRefusal = "This API key is bound to a Foundry user. The hooks, actor and scene streams " +
	"carry unfiltered document data, thus only an unbound key can read them. The encounter stream stays open: " +
	"it drops the hidden combatants the bound user does not own."

func handleWSSubscribe(state *clientWSState, manager *ClientManager, msg map[string]any, cfg *ClientAPIConfig) {
	requestID, _ := msg["requestId"].(string)
	channel, _ := msg["channel"].(string)

	validChannels := map[string]bool{
		"chat-events": true, "roll-events": true,
		"hooks": true, "combat-events": true, "actor-events": true, "scene-events": true,
	}
	if !validChannels[channel] {
		state.writer.SendJSON(map[string]any{
			"type":      "error",
			"error":     fmt.Sprintf("Invalid channel: %q. Supported: chat-events, roll-events, hooks, combat-events, actor-events, scene-events", channel),
			"requestId": requestID,
		})
		return
	}

	if !state.policy.hasScope(model.ScopeEventsSubscribe) {
		state.writer.SendJSON(map[string]any{
			"type":      "error",
			"error":     fmt.Sprintf("missing required scope %q for event subscriptions", model.ScopeEventsSubscribe),
			"requestId": requestID,
		})
		return
	}

	// An SSE stream does not open at a monthly limit, thus a subscription does
	// not start at one.
	if cfg.MonthlyLimitReached != nil {
		if reached := cfg.MonthlyLimitReached(state.apiKey); reached != "" {
			state.writer.SendJSON(map[string]any{"type": "error", "error": reached, "requestId": requestID})
			return
		}
	}

	// The same rule as the HTTP stream in handler.sseSubscribeHandler. A key
	// bound to a Foundry user reads as that user, thus the relay refuses the
	// streams it cannot filter. Combat is not one of them: the fan-out drops the
	// combatants the bound user must not see.
	boundUserID := state.policy.userIDForClient(state.clientID)
	if boundUserID != "" {
		switch channel {
		case "hooks", "actor-events", "scene-events":
			state.writer.SendJSON(map[string]any{
				"type":      "error",
				"error":     BoundStreamRefusal,
				"requestId": requestID,
			})
			return
		}
	}

	if cfg.SSEManager == nil {
		state.writer.SendJSON(map[string]any{"type": "subscribed", "channel": channel, "requestId": requestID})
		return
	}

	if state.heldByOtherAccount(manager) {
		state.writer.SendJSON(map[string]any{
			"type":      "error",
			"error":     "Foundry client is no longer connected",
			"requestId": requestID,
		})
		return
	}

	// The fan-out finds a subscription by client ID only, thus each event
	// gets the owner check.
	sendFunc := func(data any) bool {
		if state.heldByOtherAccount(manager) {
			return false
		}
		return state.writer.SendJSON(data)
	}

	remove, ok := cfg.SSEManager.AddWSEventFunc(state.clientID, channel, boundUserID, sendFunc)
	if !ok {
		state.writer.SendJSON(map[string]any{
			"type":      "error",
			"error":     "Maximum event subscriptions reached for this client",
			"requestId": requestID,
		})
		return
	}

	state.mu.Lock()
	state.subscriptions = append(state.subscriptions, &WSEventSub{
		ClientID: state.clientID,
		Channel:  channel,
		SendFunc: sendFunc,
		Remove:   remove,
	})
	state.mu.Unlock()

	state.writer.SendJSON(map[string]any{"type": "subscribed", "channel": channel, "requestId": requestID})
	log.Debug().Str("clientId", state.clientID).Str("channel", channel).Msg("Client WS subscribed")
}

func handleWSUnsubscribe(state *clientWSState, msg map[string]any) {
	requestID, _ := msg["requestId"].(string)
	channel, _ := msg["channel"].(string)

	state.mu.Lock()
	var remaining []*WSEventSub
	removed := 0
	for _, sub := range state.subscriptions {
		if channel == "" || sub.Channel == channel {
			if sub.Remove != nil {
				sub.Remove()
			}
			removed++
		} else {
			remaining = append(remaining, sub)
		}
	}
	state.subscriptions = remaining
	state.mu.Unlock()

	if channel == "" {
		channel = "all"
	}
	state.writer.SendJSON(map[string]any{"type": "unsubscribed", "channel": channel, "removed": removed, "requestId": requestID})
	log.Debug().Str("clientId", state.clientID).Str("channel", channel).Int("removed", removed).Msg("Client WS unsubscribed")
}

func handleInteractiveSessionStart(state *clientWSState, manager *ClientManager, cfg *ClientAPIConfig, msg map[string]any) {
	// An interactive session forwards clicks and keystrokes into a sheet the
	// module renders with GM rights, thus it needs the write-capable
	// sheet:interact scope. sheet:read stays the static screenshot only.
	// Checked first, so a key without it learns nothing about the configuration.
	if !state.policy.hasScope(model.ScopeSheetInteract) {
		state.writer.SendJSON(map[string]any{
			"type":  "interactive-session-error",
			"error": fmt.Sprintf("missing required scope %q for interactive sessions", model.ScopeSheetInteract),
		})
		return
	}

	if cfg.InteractiveSessions == nil {
		state.writer.SendJSON(map[string]any{"type": "interactive-session-error", "error": "Interactive sessions not available"})
		return
	}

	foundryClient := state.foundryClient(manager)
	if foundryClient == nil {
		state.writer.SendJSON(map[string]any{"type": "interactive-session-error", "error": "Foundry client is no longer connected"})
		return
	}

	uuid, _ := msg["uuid"].(string)
	quality := 0.9
	if q, ok := msg["quality"].(float64); ok {
		quality = q
	}
	scale := 1.0
	if s, ok := msg["scale"].(float64); ok {
		scale = s
	}

	sessionID, err := cfg.InteractiveSessions.CreateSession(state.clientID, state.apiKey, state.consumerID, state.writer, InteractiveSessionMetadata{
		UUID: uuid, Quality: quality, Scale: scale,
	})
	if err != nil {
		state.writer.SendJSON(map[string]any{"type": "interactive-session-error", "error": err.Error()})
		return
	}

	userId := state.scopedUserID
	if userId == "" {
		if u, ok := msg["userId"].(string); ok {
			userId = u
		}
	}

	payload := map[string]any{
		"type": "interactive-session-start", "sessionId": sessionID,
		"uuid": uuid, "quality": quality, "scale": scale,
		// As every other forwarded action. The list is never nil: to the
		// module an absent _scopes means "every scope".
		"_scopes": state.policy.scopeList(),
	}
	if selected, ok := msg["selected"].(bool); ok {
		payload["selected"] = selected
	}
	if actor, ok := msg["actor"].(bool); ok {
		payload["actor"] = actor
	}
	if userId != "" {
		payload["userId"] = userId
	}

	if !foundryClient.Send(payload) {
		cfg.InteractiveSessions.EndSession(sessionID)
		state.writer.SendJSON(map[string]any{"type": "interactive-session-error", "error": "Failed to send session start to Foundry"})
	}
}

func handleInteractiveInput(state *clientWSState, manager *ClientManager, cfg *ClientAPIConfig, msg map[string]any) {
	// Checked on every input, not at session start only: a key that loses the
	// scope mid-session must stop driving the sheet. Checked first, so the
	// answer does not depend on the configuration.
	if !state.policy.hasScope(model.ScopeSheetInteract) {
		state.writer.SendJSON(map[string]any{
			"type":  "interactive-session-error",
			"error": fmt.Sprintf("missing required scope %q for interactive sessions", model.ScopeSheetInteract),
		})
		return
	}

	if cfg.InteractiveSessions == nil {
		return
	}

	sessionID, _ := msg["sessionId"].(string)
	session := cfg.InteractiveSessions.GetSession(sessionID)
	if session == nil || session.ConsumerConn != state.writer {
		state.writer.SendJSON(map[string]any{"type": "interactive-session-error", "sessionId": sessionID, "error": "Invalid session"})
		return
	}

	cfg.InteractiveSessions.UpdateActivity(sessionID)

	foundryClient := state.foundryClient(manager)
	if foundryClient == nil {
		state.writer.SendJSON(map[string]any{"type": "interactive-session-error", "sessionId": sessionID, "error": "Foundry client disconnected"})
		cfg.InteractiveSessions.EndSession(sessionID)
		return
	}

	foundryClient.Send(map[string]any{
		"type": "interactive-input", "sessionId": sessionID,
		"action": msg["action"], "x": msg["x"], "y": msg["y"], "button": msg["button"],
		"deltaX": msg["deltaX"], "deltaY": msg["deltaY"],
		"key": msg["key"], "code": msg["code"], "modifiers": msg["modifiers"],
	})
}

func handleInteractiveSessionEnd(state *clientWSState, manager *ClientManager, cfg *ClientAPIConfig, msg map[string]any) {
	if cfg.InteractiveSessions == nil {
		return
	}

	sessionID, _ := msg["sessionId"].(string)
	// The session map is global across accounts, thus the caller must own the
	// session. Without this check any connection could end another tenant's.
	session := cfg.InteractiveSessions.GetSession(sessionID)
	if session == nil || session.ConsumerConn != state.writer {
		state.writer.SendJSON(map[string]any{
			"type": "interactive-session-error", "sessionId": sessionID, "error": "Invalid session",
		})
		return
	}
	cfg.InteractiveSessions.EndSession(sessionID)

	foundryClient := state.foundryClient(manager)
	if foundryClient != nil {
		foundryClient.Send(map[string]any{"type": "interactive-session-end", "sessionId": sessionID})
	}
}

func cleanupClientWSState(state *clientWSState, pending *PendingRequests, cfg *ClientAPIConfig, manager *ClientManager) {
	state.mu.Lock()
	for internalID := range state.pendingRequestIDs {
		pending.Delete(internalID)
	}
	state.pendingRequestIDs = nil
	for _, sub := range state.subscriptions {
		if sub.Remove != nil {
			sub.Remove()
		}
	}
	state.subscriptions = nil
	state.mu.Unlock()

	if cfg != nil && cfg.InteractiveSessions != nil {
		sessionIDs := cfg.InteractiveSessions.TerminateSessionsForConsumer(state.consumerID)
		if len(sessionIDs) > 0 {
			foundryClient := state.foundryClient(manager)
			if foundryClient != nil {
				for _, sid := range sessionIDs {
					foundryClient.Send(map[string]any{"type": "interactive-session-end", "sessionId": sid})
				}
			}
		}
	}
}

// sendWSJSON writes to a connection that has no write pump yet: the /relay
// handshake, on one goroutine. It bounds the write, then clears the deadline
// so the pump that starts next is not bound by it.
func sendWSJSON(conn *websocket.Conn, data any) {
	msg, err := json.Marshal(data)
	if err != nil {
		return
	}
	_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_ = conn.WriteMessage(websocket.TextMessage, msg)
	_ = conn.SetWriteDeadline(time.Time{})
}

func pendingRequestTypesList() []string {
	types := make([]string, 0, len(PendingRequestTypes))
	for t := range PendingRequestTypes {
		types = append(types, t)
	}
	return types
}

// randomStr returns n hex characters from crypto/rand. Request and session
// identifiers must not be guessable, thus the global math/rand source is not
// usable here.
func randomStr(n int) string {
	b := make([]byte, (n+1)/2)
	if _, err := crand.Read(b); err != nil {
		// crypto/rand does not fail on a supported platform. A weak fallback
		// would make the identifiers guessable, thus the relay stops instead.
		panic("crypto/rand is unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)[:n]
}

// clientAPIRegistry holds the live /ws/api consumer connections, grouped by
// account identifier (the master key hash). The ClientManager tracks the
// Foundry side only, thus without this registry a rotation, an account delete,
// or an admin disable would leave the consumer connections running.
var clientAPIRegistry = struct {
	mu sync.Mutex
	// By account, and by the credential row that authenticated. A revoke of one
	// key must reach its own sessions only.
	conns   map[string]map[*clientWSState]struct{}
	byKey   map[int64]map[*clientWSState]struct{}
	byToken map[int64]map[*clientWSState]struct{}
}{
	conns:   make(map[string]map[*clientWSState]struct{}),
	byKey:   make(map[int64]map[*clientWSState]struct{}),
	byToken: make(map[int64]map[*clientWSState]struct{}),
}

func addToIDGroup(m map[int64]map[*clientWSState]struct{}, id int64, state *clientWSState) {
	if id == 0 {
		return
	}
	group, ok := m[id]
	if !ok {
		group = make(map[*clientWSState]struct{})
		m[id] = group
	}
	group[state] = struct{}{}
}

func removeFromIDGroup(m map[int64]map[*clientWSState]struct{}, id int64, state *clientWSState) {
	if id == 0 {
		return
	}
	group, ok := m[id]
	if !ok {
		return
	}
	delete(group, state)
	if len(group) == 0 {
		delete(m, id)
	}
}

func registerClientAPIConn(state *clientWSState) {
	if state == nil || state.masterAPIKey == "" {
		return
	}
	clientAPIRegistry.mu.Lock()
	defer clientAPIRegistry.mu.Unlock()
	group, ok := clientAPIRegistry.conns[state.masterAPIKey]
	if !ok {
		group = make(map[*clientWSState]struct{})
		clientAPIRegistry.conns[state.masterAPIKey] = group
	}
	group[state] = struct{}{}
	addToIDGroup(clientAPIRegistry.byKey, state.scopedKeyID, state)
	addToIDGroup(clientAPIRegistry.byToken, state.connTokenID, state)
}

func unregisterClientAPIConn(state *clientWSState) {
	if state == nil || state.masterAPIKey == "" {
		return
	}
	clientAPIRegistry.mu.Lock()
	defer clientAPIRegistry.mu.Unlock()
	group, ok := clientAPIRegistry.conns[state.masterAPIKey]
	if ok {
		delete(group, state)
		if len(group) == 0 {
			delete(clientAPIRegistry.conns, state.masterAPIKey)
		}
	}
	removeFromIDGroup(clientAPIRegistry.byKey, state.scopedKeyID, state)
	removeFromIDGroup(clientAPIRegistry.byToken, state.connTokenID, state)
}

// closeClientAPIStates closes each connection and reports how many it closed.
func closeClientAPIStates(states []*clientWSState, closeCode int, reason string) int {
	for _, state := range states {
		state.writer.WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(closeCode, reason),
			time.Now().Add(time.Second))
		state.writer.Close()
	}
	return len(states)
}

// CloseSSEForScopedKey ends the SSE streams that one scoped key opened. The
// server sets it at start. It is nil in tests that build no server.
var CloseSSEForScopedKey func(keyID int64) int

// PublishScopedKeyClose sends a key close to the other instances. The server
// sets it at start. It is nil without Redis and in tests that build no server.
var PublishScopedKeyClose func(keyID int64, closeCode int, reason string)

// CloseClientAPIConnectionsForScopedKey closes every consumer connection that
// authenticated with one scoped key, and its SSE streams, on each instance.
// Call it on delete, disable and scope change: without it the connection keeps
// the authority the key had at connect time. It gives the number of
// connections it closed on this instance.
func CloseClientAPIConnectionsForScopedKey(keyID int64, closeCode int, reason string) int {
	n := CloseClientAPIConnectionsForScopedKeyLocal(keyID, closeCode, reason)
	if keyID != 0 && PublishScopedKeyClose != nil {
		PublishScopedKeyClose(keyID, closeCode, reason)
	}
	return n
}

// CloseClientAPIConnectionsForScopedKeyLocal is the close on this instance
// only. The subscriber of the broadcast calls it, thus one close cannot loop
// between instances.
func CloseClientAPIConnectionsForScopedKeyLocal(keyID int64, closeCode int, reason string) int {
	if keyID == 0 {
		return 0
	}
	clientAPIRegistry.mu.Lock()
	var states []*clientWSState
	for state := range clientAPIRegistry.byKey[keyID] {
		states = append(states, state)
	}
	clientAPIRegistry.mu.Unlock()

	n := closeClientAPIStates(states, closeCode, reason)
	if n > 0 {
		log.Info().Int("count", n).Int64("apiKeyId", keyID).Str("reason", reason).
			Msg("Closed client API connections for a scoped key")
	}
	if CloseSSEForScopedKey != nil {
		if m := CloseSSEForScopedKey(keyID); m > 0 {
			log.Info().Int("count", m).Int64("apiKeyId", keyID).Str("reason", reason).
				Msg("Closed SSE streams for a scoped key")
		}
	}
	return n
}

// CloseClientAPIConnectionsForConnectionToken does the same for a connection
// token. /ws/api refuses connection tokens at auth, thus it finds none.
func CloseClientAPIConnectionsForConnectionToken(tokenID int64, closeCode int, reason string) int {
	if tokenID == 0 {
		return 0
	}
	clientAPIRegistry.mu.Lock()
	var states []*clientWSState
	for state := range clientAPIRegistry.byToken[tokenID] {
		states = append(states, state)
	}
	clientAPIRegistry.mu.Unlock()

	n := closeClientAPIStates(states, closeCode, reason)
	if n > 0 {
		log.Info().Int("count", n).Int64("tokenId", tokenID).Str("reason", reason).
			Msg("Closed client API connections for a connection token")
	}
	return n
}

// CloseClientAPIConnectionsForKey closes every consumer connection of one
// account and returns how many it closed. Call it wherever an account loses
// its authority: key rotation, account delete, admin disable.
func CloseClientAPIConnectionsForKey(apiKey string, closeCode int, reason string) int {
	if apiKey == "" {
		return 0
	}
	clientAPIRegistry.mu.Lock()
	var states []*clientWSState
	for state := range clientAPIRegistry.conns[apiKey] {
		states = append(states, state)
	}
	clientAPIRegistry.mu.Unlock()

	n := closeClientAPIStates(states, closeCode, reason)
	if n > 0 {
		log.Info().Int("count", n).Str("reason", reason).Msg("Closed client API connections for an account")
	}
	return n
}

// CloseAllClientAPIConnections closes every consumer connection on this
// instance with closeCode. It writes the close frames in parallel, thus one
// slow peer does not delay the others. It gives the number it closed.
func CloseAllClientAPIConnections(closeCode int, reason string) int {
	clientAPIRegistry.mu.Lock()
	var states []*clientWSState
	for _, group := range clientAPIRegistry.conns {
		for state := range group {
			states = append(states, state)
		}
	}
	clientAPIRegistry.mu.Unlock()

	var wg sync.WaitGroup
	for _, state := range states {
		wg.Add(1)
		go func() {
			defer wg.Done()
			closeClientAPIStates([]*clientWSState{state}, closeCode, reason)
		}()
	}
	wg.Wait()
	if len(states) > 0 {
		log.Info().Int("count", len(states)).Str("reason", reason).Msg("Closed client API connections")
	}
	return len(states)
}

// clientAPIRevalidateInterval sets how long a revoked credential can keep a
// live /ws/api session. The HTTP path re-reads the key on every request; this
// transport authenticates once, thus it re-reads on a timer.
const clientAPIRevalidateInterval = 30 * time.Second

// revalidateClientAPIState re-runs the validator that authenticated the
// connection. It gives the close reason, or "" while the credential holds.
//
// Any change closes the socket. The client then reconnects and gets the new
// policy, thus a narrowed key never keeps its wider authority.
func revalidateClientAPIState(manager *ClientManager, cfg *ClientAPIConfig, state *clientWSState) string {
	// Before the validator, because this check needs no database.
	if state.heldByOtherAccount(manager) {
		return "The client ID is connected for a different account"
	}
	matchKey, _, validation, err := clientAPIValidateToken(cfg, state.apiKey)
	if errors.Is(err, ErrAuthUnavailable) {
		// The check could not run. A database fault must not close every
		// session: the next tick checks again.
		return ""
	}
	if err != nil || validation == nil || !validation.Valid {
		return "Credential is no longer valid"
	}
	if matchKey != state.masterAPIKey {
		return "Account credential changed"
	}

	policy := policyFromValidation(validation)
	if !policy.canAccessClient(state.clientID) {
		return "API key is no longer authorized for this client ID"
	}
	if policy.userIDForClient(state.clientID) != state.scopedUserID {
		return "Foundry user binding changed"
	}
	if !samePolicy(state.policy, policy) {
		return "API key permissions changed"
	}
	return ""
}

// heldByOtherAccount tells if the client ID of the session is connected now
// for a different account. The owner check at connect is not sufficient: a
// client ID is not unique to one account, thus the socket that holds it can
// change while the session is open. An offline client gives false.
func (s *clientWSState) heldByOtherAccount(manager *ClientManager) bool {
	if manager == nil {
		return false
	}
	owner := manager.ClientAPIKey(s.clientID)
	return owner != "" && owner != s.masterAPIKey
}

// foundryClient gives the Foundry client of the session. It gives nil when
// the client is offline and when a different account holds the client ID.
// Every send to the module must get its client from here.
func (s *clientWSState) foundryClient(manager *ClientManager) *Client {
	c := manager.GetClient(s.clientID)
	if c == nil || c.APIKey() != s.masterAPIKey {
		return nil
	}
	return c
}

func revalidateClientAPILoop(manager *ClientManager, cfg *ClientAPIConfig, state *clientWSState) {
	if cfg == nil || (cfg.ValidateAPIKey == nil && cfg.ValidateConnectionToken == nil) {
		return
	}
	interval := clientAPIRevalidateInterval
	if cfg.RevalidateInterval > 0 {
		interval = cfg.RevalidateInterval
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			reason := revalidateClientAPIState(manager, cfg, state)
			if reason == "" {
				state.endSubscriptionsAtMonthlyLimit(cfg)
				continue
			}
			log.Info().
				Str("clientId", state.clientID).
				Int64("userId", state.userID).
				Str("reason", reason).
				Msg("Closing /ws/api session: the credential no longer holds")
			state.writer.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4002, reason),
				time.Now().Add(time.Second))
			state.writer.Close()
			return
		case <-state.done:
			return
		}
	}
}

// endSubscriptionsAtMonthlyLimit removes the event subscriptions of a session
// whose key or account is at a monthly limit, as an SSE stream ends at these
// limits. The connection stays open: the consumer reads the reason, and its
// request actions get the same refusal.
func (s *clientWSState) endSubscriptionsAtMonthlyLimit(cfg *ClientAPIConfig) {
	if cfg == nil || cfg.MonthlyLimitReached == nil {
		return
	}
	s.mu.Lock()
	n := len(s.subscriptions)
	s.mu.Unlock()
	if n == 0 {
		return
	}
	reached := cfg.MonthlyLimitReached(s.apiKey)
	if reached == "" {
		return
	}
	s.mu.Lock()
	subs := s.subscriptions
	s.subscriptions = nil
	s.mu.Unlock()
	for _, sub := range subs {
		if sub.Remove != nil {
			sub.Remove()
		}
		s.writer.SendJSON(map[string]any{"type": "unsubscribed", "channel": sub.Channel, "removed": 1, "error": reached})
	}
	log.Info().Str("clientId", s.clientID).Int64("userId", s.userID).Int("count", len(subs)).
		Msg("Ended the /ws/api subscriptions of a session at its monthly limit")
}

// samePolicy reports whether two policies grant the same authority.
func samePolicy(a, b *clientKeyPolicy) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.principal != b.principal || a.scopedUserID != b.scopedUserID {
		return false
	}
	if !sameStringSet(a.scopes, b.scopes) ||
		!sameStringSet(a.endpointAllowlist, b.endpointAllowlist) ||
		!sameStringSet(a.endpointDenylist, b.endpointDenylist) ||
		!sameStringSet(a.scopedClientIDs, b.scopedClientIDs) {
		return false
	}
	if len(a.scopedUserIDs) != len(b.scopedUserIDs) {
		return false
	}
	for k, v := range a.scopedUserIDs {
		if b.scopedUserIDs[k] != v {
			return false
		}
	}
	return true
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[string]int, len(a))
	for _, s := range a {
		seen[s]++
	}
	for _, s := range b {
		seen[s]--
		if seen[s] < 0 {
			return false
		}
	}
	return true
}
