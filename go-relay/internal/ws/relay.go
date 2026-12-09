package ws

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

// fastExtractType reads the top-level "type" without a full parse. It tracks
// brace depth and skips strings, so a nested key cannot win:
// {"data":{"type":"fake"},"type":"real"} yields "real".
func fastExtractType(data []byte) string {
	depth := 0
	i := 0
	for i < len(data) {
		b := data[i]
		switch {
		case b == '{':
			depth++
			i++
		case b == '}':
			depth--
			i++
		case b == '"':
			i++ // skip opening quote
			keyStart := i
			for i < len(data) {
				if data[i] == '\\' {
					i += 2
					continue
				}
				if data[i] == '"' {
					break
				}
				i++
			}
			keyEnd := i
			i++ // skip closing quote

			if depth != 1 {
				continue
			}

			for i < len(data) && (data[i] == ' ' || data[i] == ':' || data[i] == '\t' || data[i] == '\n') {
				i++
			}

			if string(data[keyStart:keyEnd]) == "type" && i < len(data) && data[i] == '"' {
				i++ // skip opening quote of value
				valStart := i
				for i < len(data) {
					if data[i] == '\\' {
						i += 2
						continue
					}
					if data[i] == '"' {
						break
					}
					i++
				}
				return string(data[valStart:i])
			}
		default:
			i++
		}
	}
	return ""
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  32 * 1024,
	WriteBufferSize: 32 * 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins (CORS handled elsewhere)
	},
}

type RelayConfig struct {
	PingInterval            time.Duration
	CleanupInterval         time.Duration
	MaxMessageBytes         int64 // 0 means no limit
	ValidateConnectionToken func(token string) (masterAPIKey string, allowedIPs string, tokenName string, tokenID int64, boundClientID string, err error)
	OnClientConnected       func(clientID string)
	// BindConnectionTokenClientID records the clientId of the first world that
	// used a token that carries none. It reports false when the token belongs to
	// another world, and an error when the write failed. In both cases the
	// caller must refuse the connect.
	BindConnectionTokenClientID func(tokenID int64, clientID string) (bool, error)
}

// authMessageMaxBytes is the read limit until the peer has authenticated. The
// auth message is a small JSON object, thus a peer with no credentials cannot
// make the relay hold a large message.
const authMessageMaxBytes = 64 << 10

// logMessageTooBig records a message over the read limit. gorilla/websocket
// has already sent close code 1009 to the peer.
func logMessageTooBig(clientID string, limit int64) {
	log.Warn().Str("clientId", clientID).Int64("limitBytes", limit).Msg("WebSocket message over the size limit, connection closed")
}

// isIPAllowed matches remoteAddr against IPs and CIDRs. An empty list allows all.
func isIPAllowed(remoteAddr, allowedIPs string) bool {
	if allowedIPs == "" {
		return true
	}

	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	connectingIP := net.ParseIP(host)
	if connectingIP == nil {
		return false
	}

	for _, entry := range strings.Split(allowedIPs, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		_, cidr, err := net.ParseCIDR(entry)
		if err == nil {
			if cidr.Contains(connectingIP) {
				return true
			}
			continue
		}

		if ip := net.ParseIP(entry); ip != nil && ip.Equal(connectingIP) {
			return true
		}
	}

	return false
}

// maxClientIDLen bounds the id. A real one is "fvtt_" plus 16 hex characters.
const maxClientIDLen = 128

// validClientID keeps the id short and printable. Each new id makes a
// KnownClients row and a "new world" notification, thus a free-form id is a
// storage and notification amplifier.
func validClientID(id string) bool {
	if id == "" || len(id) > maxClientIDLen {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '_', c == '-', c == '.', c == ':':
		default:
			return false
		}
	}
	return true
}

// PrincipalKind names how a connection authenticated. The zero value is
// PrincipalUnknown, thus a validation that no validator filled in grants
// nothing. There is no "unscoped" principal any more.
type PrincipalKind int

const (
	// PrincipalUnknown denies every action.
	PrincipalUnknown PrincipalKind = iota
	// PrincipalScopedKey holds exactly the scopes in Scopes, an empty list included.
	PrincipalScopedKey
	// PrincipalConnectionToken is the module's own credential. It holds every
	// scope, as an explicit list, never as the absence of one.
	PrincipalConnectionToken
)

type APIKeyValidation struct {
	Valid        bool
	UserID       int64 // relay DB user ID. It is 0 when unknown, as with connection token auth
	MasterAPIKey string
	// The client allowlist of the key. Read it through ClientAllowlist.
	ScopedClientIDs []string
	ScopedClientID  string
	ScopedUserID    string

	// The row that authenticated the connection. Exactly one is non-zero. A
	// revoke targets the live /ws/api sessions through it.
	ScopedKeyID       int64
	ConnectionTokenID int64

	// Read Principal, never len(Scopes): an empty Scopes on a scoped key means
	// "deny all", not "unrestricted".
	Principal         PrincipalKind
	Scopes            []string
	EndpointAllowlist []string
	EndpointDenylist  []string

	// clientId -> userId. Once non-empty, a client with no entry has no identity
	// for this key and the transport MUST refuse the request.
	ScopedUserIDs map[string]string
}

// ClientAllowlist returns the client ids the key may use, or nil for no
// restriction. The dashboard writes only the plural list. The singular field is
// the older shape and stays as a fallback, as ApiKey.GetScopedClientIDs does.
func (v *APIKeyValidation) ClientAllowlist() []string {
	if v == nil {
		return nil
	}
	if len(v.ScopedClientIDs) > 0 {
		return v.ScopedClientIDs
	}
	if v.ScopedClientID != "" {
		return []string{v.ScopedClientID}
	}
	return nil
}

// ErrAuthUnavailable means the token check could not run, for example on a
// database error. The token can still be valid, thus the relay closes with 1011
// and the module keeps its token and reconnects.
var ErrAuthUnavailable = errors.New("authentication temporarily unavailable")

// relayValidateToken accepts ONLY a connection token: a scoped API key belongs
// to the consumer-facing /ws/api endpoint, not /relay. tokenID is 0 when not
// found, and an empty allowedIPs means no restriction.
func relayValidateToken(cfg *RelayConfig, token, id string) (masterAPIKey, allowedIPs, tokenName string, tokenID int64, needsBind bool, validation *APIKeyValidation, err error) {
	if cfg.ValidateConnectionToken == nil {
		return "", "", "", 0, false, nil, fmt.Errorf("connection token validation not configured")
	}

	masterAPIKey, allowedIPs, tokenName, tokenID, boundClientID, ctErr := cfg.ValidateConnectionToken(token)
	if errors.Is(ctErr, ErrAuthUnavailable) {
		return "", "", "", 0, false, nil, ctErr
	}
	if ctErr != nil || masterAPIKey == "" {
		return "", "", "", 0, false, nil, fmt.Errorf("invalid connection token")
	}

	// The cross-world tunnel derives its authorization from the clientId, thus a
	// token must keep the one it holds. An unbound token takes the id of the
	// first world that uses it, and the caller writes that binding only after
	// every other connect check passes.
	if boundClientID != "" && boundClientID != id {
		log.Warn().Str("clientId", id).Str("boundClientId", boundClientID).Int64("tokenId", tokenID).
			Msg("Rejecting connection token: it is bound to another client")
		return "", "", "", 0, false, nil, fmt.Errorf("connection token is bound to another client")
	}

	log.Debug().Str("clientId", id).Int64("tokenId", tokenID).Msg("Relay auth via connection token")
	return masterAPIKey, allowedIPs, tokenName, tokenID, boundClientID == "", &APIKeyValidation{
		Valid:        true,
		MasterAPIKey: masterAPIKey,
		Principal:    PrincipalConnectionToken,
	}, nil
}

func HandleRelayConnection(manager *ClientManager, cfg *RelayConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Metadata only: the token arrives in the first WS message.
		query := r.URL.Query()
		id := query.Get("id")
		worldID := query.Get("worldId")
		worldTitle := query.Get("worldTitle")
		foundryVersion := query.Get("foundryVersion")
		systemID := query.Get("systemId")
		systemTitle := query.Get("systemTitle")
		systemVersion := query.Get("systemVersion")
		customName := query.Get("customName")
		features := ParseFeatures(query.Get("features"))
		// The Origin header carries the server's public URL. Only a bare http(s)
		// origin with a host and no path or query passes.
		publicUrl := ""
		if raw := r.Header.Get("Origin"); raw != "" {
			if u, err := url.Parse(raw); err == nil &&
				(u.Scheme == "http" || u.Scheme == "https") &&
				u.Host != "" && u.Path == "" && u.RawQuery == "" && u.Fragment == "" &&
				len(raw) <= 512 {
				publicUrl = raw
			}
		}

		if id == "" {
			log.Warn().Str("ip", r.RemoteAddr).Msg("Rejecting WebSocket connection: missing id")
			http.Error(w, "Missing client ID", http.StatusBadRequest)
			return
		}

		if !validClientID(id) {
			log.Warn().Str("ip", r.RemoteAddr).Int("idLen", len(id)).Msg("Rejecting WebSocket connection: malformed id")
			http.Error(w, "Malformed client ID", http.StatusBadRequest)
			return
		}

		if query.Get("token") != "" {
			http.Error(w, "Token URL parameter is not supported. Send auth as the first WebSocket message.", http.StatusBadRequest)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Warn().Err(err).Str("ip", r.RemoteAddr).Msg("WebSocket upgrade failed")
			return
		}
		conn.SetReadLimit(authMessageMaxBytes)

		conn.SetReadDeadline(time.Now().Add(10 * time.Second))

		_, messageBytes, err := conn.ReadMessage()
		if errors.Is(err, websocket.ErrReadLimit) {
			logMessageTooBig(id, authMessageMaxBytes)
			conn.Close()
			return
		}
		if err != nil {
			log.Warn().Str("clientId", id).Err(err).Msg("Auth message read failed")
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4002, "Authentication timeout"),
				time.Now().Add(2*time.Second))
			conn.Close()
			return
		}

		var authMsg struct {
			Type  string `json:"type"`
			Token string `json:"token"`
		}
		if err := json.Unmarshal(messageBytes, &authMsg); err != nil || authMsg.Type != "auth" || authMsg.Token == "" {
			log.Warn().Str("clientId", id).Msg("Invalid auth message")
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4002, "Invalid auth message"),
				time.Now().Add(2*time.Second))
			conn.Close()
			return
		}

		registrationToken, allowedIPs, tokenName, tokenID, needsBind, _, err := relayValidateToken(cfg, authMsg.Token, id)
		if errors.Is(err, ErrAuthUnavailable) {
			log.Error().Str("clientId", id).Err(err).Msg("Closing WebSocket: the token check could not run")
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(websocket.CloseInternalServerErr, "Authentication unavailable, try again later"),
				time.Now().Add(2*time.Second))
			conn.Close()
			return
		}
		if err != nil {
			log.Warn().Str("clientId", id).Err(err).Msg("Rejecting WebSocket: auth failed")
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(1008, "Authentication failed"),
				time.Now().Add(2*time.Second))
			conn.Close()
			return
		}

		if allowedIPs != "" && !isIPAllowed(r.RemoteAddr, allowedIPs) {
			log.Warn().Str("clientId", id).Str("remoteAddr", r.RemoteAddr).Msg("Rejecting WebSocket: IP not in allowlist")
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4002, "IP address not allowed"),
				time.Now().Add(2*time.Second))
			conn.Close()
			return
		}

		conn.SetReadDeadline(time.Time{})
		conn.SetReadLimit(cfg.MaxMessageBytes)

		sendWSJSON(conn, map[string]any{"type": "auth-success"})

		startRelayClient(manager, cfg, r.RemoteAddr, conn, id, registrationToken, authMsg.Token, tokenName, tokenID, needsBind, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl, features)
	}
}

// startRelayClient registers the client, binds an unbound connection token, and
// starts the ping/read pumps. A connect that loses the bind race owns no token,
// thus the relay closes it with 4002. A failed bind write closes it with 4000,
// thus the module keeps its token and reconnects. The Client keeps tokenID
// so a token DELETE can target this connection, tokenName for the
// connection log, and publicUrl to redirect players after a cross-server
// transfer.
func startRelayClient(manager *ClientManager, cfg *RelayConfig, remoteAddr string, conn *websocket.Conn, id, registrationToken, rawToken, tokenName string, tokenID int64, needsBind bool, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl string, features map[string]bool) {
	client, err := manager.AddClientFromAddr(remoteAddr, conn, id, registrationToken, tokenName, tokenID, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl, features)
	if err != nil {
		return
	}

	// After EVERY gate, this one included: a connect that the IP allowlist or the
	// duplicate check refuses must not bind the token to the id it claims. A bind
	// on a refused connect locks the world out for good.
	if needsBind && cfg.BindConnectionTokenClientID != nil {
		owned, err := cfg.BindConnectionTokenClientID(tokenID, id)
		if err != nil {
			// Nothing shows that this connect owns the token. Refuse it with an
			// error that is not an auth failure: the module then keeps its token
			// and tries again, and the row stays unbound for that next try.
			log.Error().Err(err).Str("clientId", id).Int64("tokenId", tokenID).
				Msg("Rejecting WebSocket: failed to bind the connection token to its client")
			manager.RemoveClientIfMatch(id, client)
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4000, "Failed to bind the connection token. Try again"),
				time.Now().Add(2*time.Second))
			// Disconnect also ends the write pump that AddClientWithToken started.
			client.Disconnect()
			return
		}
		if !owned {
			// The token was unbound at validation time, but another world bound it
			// before this write, or an operator deleted it. This connect owns no
			// token. Refuse it, as the relay refuses a bound token on the wrong
			// world.
			log.Warn().Str("clientId", id).Int64("tokenId", tokenID).
				Msg("Rejecting WebSocket: this client does not own the connection token")
			manager.RemoveClientIfMatch(id, client)
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4002, "Connection token is bound to another client"),
				time.Now().Add(2*time.Second))
			// Disconnect also ends the write pump that AddClientWithToken started.
			client.Disconnect()
			return
		}
	}

	if tokenID != 0 {
		// Via the manager, so the token ID also reaches Redis for the broadcast
		// disconnect path.
		manager.SetClientConnectionTokenID(client.ID(), tokenID)
	}

	if cfg.OnClientConnected != nil {
		cfg.OnClientConnected(client.ID())
	}

	// Each pong extends the read deadline, so a stall shows within 2 intervals.
	conn.SetPongHandler(func(appData string) error {
		manager.UpdateClientLastSeen(id)
		conn.SetReadDeadline(time.Now().Add(2 * cfg.PingInterval))
		return nil
	})

	go func() {
		ticker := time.NewTicker(cfg.PingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if !client.IsAlive() {
					return
				}
				if err := conn.WriteControl(websocket.PingMessage, []byte("keepalive"), time.Now().Add(5*time.Second)); err != nil {
					log.Debug().Err(err).Str("clientId", id).Msg("Ping failed")
					return
				}
			case <-client.done:
				return
			}
		}
	}()

	go func() {
		defer func() {
			manager.RemoveClientIfMatch(id, client)
			// Closes done, thus a handler that waits on this client stops.
			client.Disconnect()
			conn.Close()
		}()

		conn.SetReadDeadline(time.Now().Add(2 * cfg.PingInterval))

		for {
			_, messageBytes, err := conn.ReadMessage()
			if err != nil {
				if errors.Is(err, websocket.ErrReadLimit) {
					logMessageTooBig(id, cfg.MaxMessageBytes)
				} else if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure, websocket.CloseNoStatusReceived) {
					log.Error().Err(err).Str("clientId", id).Msg("WebSocket read error")
				}
				return
			}

			msgType := fastExtractType(messageBytes)
			if msgType == "" {
				var message map[string]any
				if err := json.Unmarshal(messageBytes, &message); err != nil {
					log.Error().Err(err).Str("clientId", id).Msg("Invalid JSON message")
					continue
				}
				manager.HandleIncomingMessage(id, message, messageBytes)
			} else {
				manager.HandleIncomingMessageFast(id, msgType, messageBytes)
			}
		}
	}()
}
