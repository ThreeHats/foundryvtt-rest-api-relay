package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

type MessageHandler func(client *Client, message map[string]any)

type RawMessageHandler func(client *Client, message map[string]any, rawBytes []byte)

type ClientManager struct {
	mu                 sync.RWMutex
	shuttingDown       atomic.Bool                    // set by CloseAllLocal
	clients            map[string]*Client             // clientID -> Client
	tokenGroups        map[string]map[string]bool     // apiKey -> set of clientIDs
	messageHandlers    map[string][]MessageHandler    // messageType -> handlers
	rawMessageHandlers map[string][]RawMessageHandler // messageType -> raw handlers
	redis              *config.RedisClient
	instanceID         string
	OnClientRemoved    func(clientID, apiKey string)
	// Ends that clientID's SSE connections, so each SSE client reconnects to the
	// instance the module reaches next.
	OnSSEClose        func(clientID string)
	OnClientConnected func(clientID, apiKey string, info ClientInfo)
	// Fires when another live client already holds the clientId. Equal IPs mean a
	// multi-tab reload; different IPs mean a takeover attempt worth alerting on.
	OnDuplicateConnectionRejected func(clientID, apiKey, newIP, existingIP string)
}

const clientExpiry = 2 * time.Hour

// disconnectChannel broadcasts forced disconnects to every instance running
// StartDisconnectSubscriber.
const disconnectChannel = "relay:disconnect"

// Set exactly one of ClientID, ConnectionTokenID, APIKey.
type disconnectCmd struct {
	Kind              string `json:"kind"` // "client" | "token" | "apikey" | "sse-close"
	ClientID          string `json:"clientId,omitempty"`
	ConnectionTokenID int64  `json:"tokenId,omitempty"`
	APIKey            string `json:"apiKey,omitempty"`
	Reason            string `json:"reason,omitempty"`
	CloseCode         int    `json:"closeCode,omitempty"` // WS close code, default 4002
	Origin            string `json:"origin,omitempty"`    // instance ID of the publisher
}

func NewClientManager(redis *config.RedisClient, instanceID string) *ClientManager {
	return &ClientManager{
		clients:            make(map[string]*Client),
		tokenGroups:        make(map[string]map[string]bool),
		messageHandlers:    make(map[string][]MessageHandler),
		rawMessageHandlers: make(map[string][]RawMessageHandler),
		redis:              redis,
		instanceID:         instanceID,
	}
}

// addrHost gives the host of "host:port". An address with no port is the host:
// the proxy middlewares write the request address in that form.
func addrHost(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}

func (m *ClientManager) AddClient(conn *websocket.Conn, id, token, tokenName, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl string) (*Client, error) {
	return m.AddClientWithToken(conn, id, token, tokenName, 0, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl, nil)
}

// AddClientWithToken takes the connection token id of the new connection, so
// the eviction rule below can compare it. Pass 0 when it is unknown. features
// is the set from ParseFeatures.
func (m *ClientManager) AddClientWithToken(conn *websocket.Conn, id, token, tokenName string, connectionTokenID int64, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl string, features map[string]bool) (*Client, error) {
	return m.AddClientFromAddr("", conn, id, token, tokenName, connectionTokenID, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl, features)
}

// AddClientFromAddr takes the address of the browser as the HTTP request gave
// it. Behind a reverse proxy the address of the socket is the proxy, and the
// request address is the browser when TRUST_PROXY is on or the relay runs on
// Fly. An empty remoteAddr means the address of the socket.
func (m *ClientManager) AddClientFromAddr(remoteAddr string, conn *websocket.Conn, id, token, tokenName string, connectionTokenID int64, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl string, features map[string]bool) (*Client, error) {
	m.mu.Lock()

	// Same IP means a reconnect after a network drop, so evict the old one. A
	// different IP may be another machine holding the slot, so refuse.
	if existing, exists := m.clients[id]; exists {
		existingIP := existing.IPAddress()
		newIP := remoteAddr
		if newIP == "" && conn.RemoteAddr() != nil {
			newIP = conn.RemoteAddr().String()
		}
		existingHost := addrHost(existingIP)
		newHost := addrHost(newIP)
		// Two worlds behind one NAT share a host, thus the IP alone is not
		// proof of a reconnect. Two known and different tokens mean two
		// credentials, thus the newcomer must not take the slot.
		existingTokenID := existing.ConnectionTokenID()
		differentToken := connectionTokenID != 0 && existingTokenID != 0 && connectionTokenID != existingTokenID
		if existingHost != "" && newHost != "" && existingHost == newHost && !differentToken {
			// Evicting now lets the reconnect succeed without waiting for cleanup.
			log.Info().Str("clientId", id).Str("ip", newIP).Msg("Evicting stale connection, accepting reconnect from same IP")
			delete(m.clients, id)
			if group, ok := m.tokenGroups[token]; ok {
				delete(group, id)
				if len(group) == 0 {
					delete(m.tokenGroups, token)
				}
			}
			// The read loop of the old client finds a different pointer in the
			// map and returns before its own Dec.
			metrics.WSConnectionsActive.Dec()
			go func() {
				// WriteControl, not WriteMessage: the old client runs a write
				// pump, and concurrent gorilla data writes panic.
				existing.conn.WriteControl(websocket.CloseMessage,
					websocket.FormatCloseMessage(1000, "Replaced by reconnect"),
					time.Now().Add(2*time.Second))
				existing.conn.Close()
			}()
		} else {
			m.mu.Unlock()
			log.Warn().Str("clientId", id).Str("newIp", newIP).Str("existingIp", existingIP).Bool("differentToken", differentToken).Msg("Client already exists, rejecting connection")
			conn.WriteControl(websocket.CloseMessage,
				websocket.FormatCloseMessage(4004, "Client ID already connected"),
				time.Now().Add(2*time.Second))
			conn.Close()
			if m.OnDuplicateConnectionRejected != nil {
				go m.OnDuplicateConnectionRejected(id, token, newIP, existingIP)
			}
			return nil, fmt.Errorf("duplicate client ID: %s", id)
		}
	}

	client := NewClient(conn, id, token, tokenName, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl, features)
	// Set before the client is reachable: the eviction rule above reads it, and
	// a client that is registered without it can be evicted by another token.
	client.SetConnectionTokenID(connectionTokenID)
	if remoteAddr != "" {
		client.ipAddress = remoteAddr
	}
	m.clients[id] = client

	if m.tokenGroups[token] == nil {
		m.tokenGroups[token] = make(map[string]bool)
	}
	m.tokenGroups[token][id] = true

	m.mu.Unlock()

	// Best-effort, one pipeline round trip.
	if m.redis != nil && m.redis.IsConnected() {
		ctx := context.Background()
		// Old keys can be shorter than 8 characters.
		truncatedToken := token
		if len(truncatedToken) > 8 {
			truncatedToken = truncatedToken[:8] + "..."
		}
		pipe := m.redis.Pipeline()
		if pipe != nil {
			pipe.Set(ctx, fmt.Sprintf("apikey:%s:instance", token), m.instanceID, clientExpiry)
			pipe.Set(ctx, fmt.Sprintf("client:%s:instance", id), m.instanceID, clientExpiry)
			pipe.Set(ctx, fmt.Sprintf("client:%s:apikey", id), token, clientExpiry)
			if worldID != "" {
				pipe.Set(ctx, fmt.Sprintf("client:%s:worldId", id), worldID, clientExpiry)
			}
			if worldTitle != "" {
				pipe.Set(ctx, fmt.Sprintf("client:%s:worldTitle", id), worldTitle, clientExpiry)
			}
			if foundryVersion != "" {
				pipe.Set(ctx, fmt.Sprintf("client:%s:foundryVersion", id), foundryVersion, clientExpiry)
			}
			if systemID != "" {
				pipe.Set(ctx, fmt.Sprintf("client:%s:systemId", id), systemID, clientExpiry)
			}
			if systemTitle != "" {
				pipe.Set(ctx, fmt.Sprintf("client:%s:systemTitle", id), systemTitle, clientExpiry)
			}
			if systemVersion != "" {
				pipe.Set(ctx, fmt.Sprintf("client:%s:systemVersion", id), systemVersion, clientExpiry)
			}
			if customName != "" {
				pipe.Set(ctx, fmt.Sprintf("client:%s:customName", id), customName, clientExpiry)
			}
			if names := featureList(features); names != "" {
				pipe.Set(ctx, fmt.Sprintf("client:%s:features", id), names, clientExpiry)
			} else {
				pipe.Del(ctx, fmt.Sprintf("client:%s:features", id))
			}
			pipe.SAdd(ctx, fmt.Sprintf("apikey:%s:clients", token), id)
			pipe.Expire(ctx, fmt.Sprintf("apikey:%s:clients", token), clientExpiry)
			if _, err := pipe.Exec(ctx); err != nil {
				log.Warn().Err(err).Str("clientId", id).Msg("Redis pipeline exec failed")
			} else {
				log.Info().Str("clientId", id).Str("token", truncatedToken).Msg("Client registered in Redis")
			}
		}
	}

	log.Info().
		Str("clientId", id).
		Str("worldId", client.WorldID()).
		Str("foundryVersion", client.FoundryVersion()).
		Str("systemId", client.SystemID()).
		Str("tokenName", client.TokenName()).
		Msg("Client connected")

	if m.OnClientConnected != nil {
		m.OnClientConnected(id, token, client.Info(m.instanceID))
	}

	metrics.WSConnectionsActive.Inc()
	return client, nil
}

// SetClientConnectionTokenID records the authenticating token locally and in
// Redis, so a cross-instance handler can find it at revocation time.
func (m *ClientManager) SetClientConnectionTokenID(clientID string, tokenID int64) {
	m.mu.RLock()
	client := m.clients[clientID]
	m.mu.RUnlock()
	if client == nil {
		return
	}
	client.SetConnectionTokenID(tokenID)

	if tokenID != 0 && m.redis != nil && m.redis.IsConnected() {
		ctx := context.Background()
		m.redis.SafeSet(ctx,
			fmt.Sprintf("client:%s:connectionTokenId", clientID),
			fmt.Sprintf("%d", tokenID),
			clientExpiry,
		)
	}
}

// LookupClientConnectionTokenID reads local memory, then Redis. 0 when unknown.
func (m *ClientManager) LookupClientConnectionTokenID(ctx context.Context, clientID string) int64 {
	m.mu.RLock()
	client := m.clients[clientID]
	m.mu.RUnlock()
	if client != nil {
		if id := client.ConnectionTokenID(); id != 0 {
			return id
		}
	}
	if m.redis != nil && m.redis.IsConnected() {
		val, err := m.redis.SafeGet(ctx, fmt.Sprintf("client:%s:connectionTokenId", clientID))
		if err == nil && val != "" {
			if parsed, err := strconv.ParseInt(val, 10, 64); err == nil {
				return parsed
			}
		}
	}
	return 0
}

func (m *ClientManager) RemoveClient(id string) {
	m.mu.Lock()
	client, exists := m.clients[id]
	if !exists {
		m.mu.Unlock()
		return
	}

	token := client.APIKey()

	delete(m.clients, id)
	if group, ok := m.tokenGroups[token]; ok {
		delete(group, id)
		if len(group) == 0 {
			delete(m.tokenGroups, token)
		}
	}
	m.mu.Unlock()

	// Outside the lock, as OnSSEClose below. The callback ends sessions and
	// notifies their consumers, thus it must never run under m.mu: every API
	// request waits on that lock.
	if m.OnClientRemoved != nil {
		m.OnClientRemoved(id, token)
	}

	// Each SSE client then reconnects to the instance the module reaches next.
	if m.OnSSEClose != nil {
		m.OnSSEClose(id)
	}
	if m.redis != nil && m.redis.IsConnected() {
		ctx := context.Background()
		cmd := disconnectCmd{Kind: "sse-close", ClientID: id, Origin: m.instanceID}
		if payload, err := json.Marshal(cmd); err == nil {
			m.redis.SafePublish(ctx, disconnectChannel, string(payload))
		}
	}

	if m.redis != nil && m.redis.IsConnected() {
		ctx := context.Background()
		m.redis.SafeDel(ctx, fmt.Sprintf("client:%s:instance", id))
		m.redis.SafeDel(ctx, fmt.Sprintf("client:%s:apikey", id))
		m.redis.SafeDel(ctx, fmt.Sprintf("client:%s:connectionTokenId", id))
		m.redis.SafeDel(ctx, fmt.Sprintf("client:%s:features", id))
		m.redis.SafeSRem(ctx, fmt.Sprintf("apikey:%s:clients", token), id)

		remaining, _ := m.redis.SafeSCard(ctx, fmt.Sprintf("apikey:%s:clients", token))
		if remaining == 0 {
			m.redis.SafeDel(ctx, fmt.Sprintf("apikey:%s:instance", token))
			m.redis.SafeDel(ctx, fmt.Sprintf("apikey:%s:clients", token))
		}
	}

	log.Info().
		Str("clientId", id).
		Str("worldId", client.WorldID()).
		Str("foundryVersion", client.FoundryVersion()).
		Str("systemId", client.SystemID()).
		Msg("Client disconnected")
	metrics.WSConnectionsActive.Dec()
}

// RemoveClientIfMatch guards the evict-and-replace race: without the pointer
// check, the old connection's deferred cleanup would remove its replacement.
func (m *ClientManager) RemoveClientIfMatch(id string, expected *Client) {
	m.mu.Lock()
	client, exists := m.clients[id]
	if !exists || client != expected {
		m.mu.Unlock()
		return
	}
	token := client.APIKey()
	delete(m.clients, id)
	if group, ok := m.tokenGroups[token]; ok {
		delete(group, id)
		if len(group) == 0 {
			delete(m.tokenGroups, token)
		}
	}
	m.mu.Unlock()

	// Outside the lock, for the reason given in RemoveClient.
	if m.OnClientRemoved != nil {
		m.OnClientRemoved(id, token)
	}

	if m.OnSSEClose != nil {
		m.OnSSEClose(id)
	}
	if m.redis != nil && m.redis.IsConnected() {
		ctx := context.Background()
		cmd := disconnectCmd{Kind: "sse-close", ClientID: id, Origin: m.instanceID}
		if payload, err := json.Marshal(cmd); err == nil {
			m.redis.SafePublish(ctx, disconnectChannel, string(payload))
		}
	}
	if m.redis != nil && m.redis.IsConnected() {
		ctx := context.Background()
		m.redis.SafeDel(ctx, fmt.Sprintf("client:%s:instance", id))
		m.redis.SafeDel(ctx, fmt.Sprintf("client:%s:apikey", id))
		m.redis.SafeDel(ctx, fmt.Sprintf("client:%s:connectionTokenId", id))
		m.redis.SafeDel(ctx, fmt.Sprintf("client:%s:features", id))
		m.redis.SafeSRem(ctx, fmt.Sprintf("apikey:%s:clients", token), id)
		remaining, _ := m.redis.SafeSCard(ctx, fmt.Sprintf("apikey:%s:clients", token))
		if remaining == 0 {
			m.redis.SafeDel(ctx, fmt.Sprintf("apikey:%s:instance", token))
			m.redis.SafeDel(ctx, fmt.Sprintf("apikey:%s:clients", token))
		}
	}
	log.Info().
		Str("clientId", id).
		Str("worldId", client.WorldID()).
		Str("foundryVersion", client.FoundryVersion()).
		Str("systemId", client.SystemID()).
		Msg("Client disconnected")
	metrics.WSConnectionsActive.Dec()
}

// SnapshotLocalClients returns a copy the caller can walk outside any lock.
// Each *Client stays valid until its own Disconnect.
func (m *ClientManager) SnapshotLocalClients() []*Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Client, 0, len(m.clients))
	for _, c := range m.clients {
		out = append(out, c)
	}
	return out
}

func (m *ClientManager) ForceDisconnectLocal(c *Client, closeCode int, reason string) {
	if c == nil {
		return
	}
	m.closeClients([]*Client{c}, closeCode, reason, "reconciliation")
}

// DisconnectByConnectionToken ends every session of a revoked token at once;
// otherwise those connections survive until their next reconnect.
func (m *ClientManager) DisconnectByConnectionToken(tokenID int64) int {
	return m.disconnectLocalByToken(tokenID, 4002, "Connection token revoked")
}

func (m *ClientManager) disconnectLocalByToken(tokenID int64, closeCode int, reason string) int {
	if tokenID == 0 {
		return 0
	}
	m.mu.RLock()
	var toDisconnect []*Client
	for _, c := range m.clients {
		if c.ConnectionTokenID() == tokenID {
			toDisconnect = append(toDisconnect, c)
		}
	}
	m.mu.RUnlock()

	// A /ws/api session that authenticated with this token holds every scope,
	// thus it must go with the module connection.
	consumers := CloseClientAPIConnectionsForConnectionToken(tokenID, closeCode, reason)
	return m.closeClients(toDisconnect, closeCode, reason, "connection token revocation") + consumers
}

func (m *ClientManager) disconnectLocalByClientID(clientID string, closeCode int, reason string) int {
	if clientID == "" {
		return 0
	}
	m.mu.RLock()
	c := m.clients[clientID]
	m.mu.RUnlock()
	if c == nil {
		return 0
	}
	return m.closeClients([]*Client{c}, closeCode, reason, "client-id disconnect broadcast")
}

func (m *ClientManager) disconnectLocalByAPIKey(apiKey string, closeCode int, reason string) int {
	if apiKey == "" {
		return 0
	}
	m.mu.RLock()
	var toDisconnect []*Client
	if group, ok := m.tokenGroups[apiKey]; ok {
		for id := range group {
			if c, ok := m.clients[id]; ok {
				toDisconnect = append(toDisconnect, c)
			}
		}
	}
	m.mu.RUnlock()
	// Consumer connections on /ws/api authenticate with the same account, thus
	// they must go too: otherwise a disabled account keeps its API sessions.
	consumers := CloseClientAPIConnectionsForKey(apiKey, closeCode, reason)
	return m.closeClients(toDisconnect, closeCode, reason, "api-key disconnect broadcast") + consumers
}

func (m *ClientManager) closeClients(clients []*Client, closeCode int, reason, logReason string) int {
	if closeCode == 0 {
		closeCode = 4002
	}
	count := 0
	for _, c := range clients {
		log.Info().
			Str("clientId", c.ID()).
			Int("closeCode", closeCode).
			Str("reason", logReason).
			Msg("Force-disconnecting client")
		// WriteControl, not WriteMessage: the client's write pump owns the data
		// frames, and a concurrent gorilla data write panics.
		_ = c.Conn().WriteControl(websocket.CloseMessage,
			websocket.FormatCloseMessage(closeCode, reason),
			time.Now().Add(2*time.Second))
		c.Disconnect()
		count++
	}
	return count
}

// CloseServerShutdown is the close code for a relay that stops. The module
// keeps its token and reconnects.
const CloseServerShutdown = 4005

// CloseAllLocal closes every module and /ws/api connection on this instance
// with closeCode. It writes the close frames in parallel, thus one slow peer
// does not delay the others. Call it at shutdown: the HTTP server does not
// close hijacked connections. It gives the number it closed.
func (m *ClientManager) CloseAllLocal(closeCode int, reason string) int {
	m.shuttingDown.Store(true)
	clients := m.SnapshotLocalClients()
	var wg sync.WaitGroup
	for _, c := range clients {
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.closeClients([]*Client{c}, closeCode, reason, "server shutdown")
		}()
	}
	consumers := CloseAllClientAPIConnections(closeCode, reason)
	wg.Wait()
	return len(clients) + consumers
}

// ShuttingDown reports whether CloseAllLocal ran. A client that goes away then
// connects again to another instance, thus OnClientRemoved must not report a
// disconnect.
func (m *ClientManager) ShuttingDown() bool {
	return m.shuttingDown.Load()
}

// BroadcastDisconnectByConnectionToken acts locally and publishes to the other
// instances. Without Redis it is local-only. Returns the local count.
func (m *ClientManager) BroadcastDisconnectByConnectionToken(ctx context.Context, tokenID int64, reason string) int {
	local := m.disconnectLocalByToken(tokenID, 4002, reason)
	if m.redis != nil && m.redis.IsConnected() {
		payload, err := json.Marshal(disconnectCmd{
			Kind:              "token",
			ConnectionTokenID: tokenID,
			Reason:            reason,
			CloseCode:         4002,
			Origin:            m.instanceID,
		})
		if err == nil {
			if pubErr := m.redis.SafePublish(ctx, disconnectChannel, payload); pubErr != nil {
				log.Warn().Err(pubErr).Msg("Failed to publish disconnect command")
			}
		}
	}
	return local
}

func (m *ClientManager) BroadcastDisconnectByClientID(ctx context.Context, clientID, reason string) int {
	local := m.disconnectLocalByClientID(clientID, 4002, reason)
	if m.redis != nil && m.redis.IsConnected() {
		payload, err := json.Marshal(disconnectCmd{
			Kind:      "client",
			ClientID:  clientID,
			Reason:    reason,
			CloseCode: 4002,
			Origin:    m.instanceID,
		})
		if err == nil {
			if pubErr := m.redis.SafePublish(ctx, disconnectChannel, payload); pubErr != nil {
				log.Warn().Err(pubErr).Msg("Failed to publish disconnect command")
			}
		}
	}
	return local
}

// BroadcastDisconnectByAPIKey covers key rotation, account deletion, account disable.
func (m *ClientManager) BroadcastDisconnectByAPIKey(ctx context.Context, apiKey, reason string) int {
	local := m.disconnectLocalByAPIKey(apiKey, 4002, reason)
	if m.redis != nil && m.redis.IsConnected() {
		payload, err := json.Marshal(disconnectCmd{
			Kind:      "apikey",
			APIKey:    apiKey,
			Reason:    reason,
			CloseCode: 4002,
			Origin:    m.instanceID,
		})
		if err == nil {
			if pubErr := m.redis.SafePublish(ctx, disconnectChannel, payload); pubErr != nil {
				log.Warn().Err(pubErr).Msg("Failed to publish disconnect command")
			}
		}
	}
	return local
}

// StartDisconnectSubscriber applies incoming disconnect commands locally. The
// Origin check drops our own, already applied at publish time.
func (m *ClientManager) StartDisconnectSubscriber(ctx context.Context) {
	if m.redis == nil || !m.redis.IsConnected() {
		log.Info().Msg("Redis is not connected. The disconnect broadcaster runs in single-instance mode")
		return
	}

	go func() {
		for {
			if ctx.Err() != nil {
				return
			}
			pubsub := m.redis.Subscribe(ctx, disconnectChannel)
			if pubsub == nil {
				time.Sleep(5 * time.Second)
				continue
			}
			log.Info().Str("channel", disconnectChannel).Msg("Subscribed to disconnect broadcast channel")
			ch := pubsub.Channel()
		recvLoop:
			for {
				select {
				case <-ctx.Done():
					_ = pubsub.Close()
					return
				case msg, ok := <-ch:
					if !ok {
						_ = pubsub.Close()
						break recvLoop
					}
					m.handleDisconnectCommand(msg.Payload)
				}
			}
			log.Warn().Msg("Disconnect subscriber channel closed, reconnecting in 5s")
			time.Sleep(5 * time.Second)
		}
	}()
}

func (m *ClientManager) handleDisconnectCommand(payload string) {
	var cmd disconnectCmd
	if err := json.Unmarshal([]byte(payload), &cmd); err != nil {
		log.Warn().Err(err).Str("payload", payload).Msg("Failed to parse disconnect command")
		return
	}
	if cmd.Origin == m.instanceID {
		return
	}
	reason := cmd.Reason
	if reason == "" {
		reason = "Revoked by dashboard"
	}
	closeCode := cmd.CloseCode
	if closeCode == 0 {
		closeCode = 4002
	}
	switch cmd.Kind {
	case "token":
		n := m.disconnectLocalByToken(cmd.ConnectionTokenID, closeCode, reason)
		if n > 0 {
			log.Info().Int64("tokenId", cmd.ConnectionTokenID).Int("count", n).Msg("Acted on token disconnect broadcast")
		}
	case "client":
		n := m.disconnectLocalByClientID(cmd.ClientID, closeCode, reason)
		if n > 0 {
			log.Info().Str("clientId", cmd.ClientID).Msg("Acted on client disconnect broadcast")
		}
	case "apikey":
		n := m.disconnectLocalByAPIKey(cmd.APIKey, closeCode, reason)
		if n > 0 {
			log.Info().Int("count", n).Msg("Acted on api-key disconnect broadcast")
		}
	case "sse-close":
		if cmd.ClientID != "" && m.OnSSEClose != nil {
			m.OnSSEClose(cmd.ClientID)
		}
	default:
		log.Warn().Str("kind", cmd.Kind).Msg("Unknown disconnect command kind")
	}
}

func (m *ClientManager) GetClient(id string) *Client {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.clients[id]
}

// ClientAPIKey returns the owning account's key hash, which proves a supplied
// clientId belongs to the caller. "" is not proof of absence: the client may be
// offline or on another instance.
func (m *ClientManager) ClientAPIKey(id string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if c, ok := m.clients[id]; ok {
		return c.APIKey()
	}
	return ""
}

func (m *ClientManager) GetClientInstanceID(ctx context.Context, id string) (string, error) {
	if m.redis == nil || !m.redis.IsConnected() {
		return "", nil
	}
	return m.redis.SafeGet(ctx, fmt.Sprintf("client:%s:instance", id))
}

func (m *ClientManager) IsClientOnlineAnywhere(ctx context.Context, id string) bool {
	if m.GetClient(id) != nil {
		return true
	}
	if m.redis == nil || !m.redis.IsConnected() {
		return false
	}
	v, _ := m.redis.SafeGet(ctx, fmt.Sprintf("client:%s:instance", id))
	return v != ""
}

// ClientHasFeatureAnywhere reports whether the client has the feature, on
// this instance or, through Redis, on another one.
func (m *ClientManager) ClientHasFeatureAnywhere(ctx context.Context, id, name string) bool {
	if c := m.GetClient(id); c != nil {
		return c.HasFeature(name)
	}
	if m.redis == nil || !m.redis.IsConnected() {
		return false
	}
	v, _ := m.redis.SafeGet(ctx, fmt.Sprintf("client:%s:features", id))
	return slices.Contains(strings.Split(v, ","), name)
}

// GetClientRemoteInstance returns "" for a local or absent client.
func (m *ClientManager) GetClientRemoteInstance(ctx context.Context, id string) string {
	if m.GetClient(id) != nil {
		return "" // local, no forwarding needed
	}
	if m.redis == nil || !m.redis.IsConnected() {
		return ""
	}
	instanceID, _ := m.redis.SafeGet(ctx, fmt.Sprintf("client:%s:instance", id))
	if instanceID == m.instanceID {
		return "" // stale Redis entry pointing at this instance
	}
	return instanceID
}

func (m *ClientManager) GetConnectedClients(apiKey string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	group := m.tokenGroups[apiKey]
	if group == nil {
		return nil
	}

	var ids []string
	for id := range group {
		if client, ok := m.clients[id]; ok && client.IsAlive() {
			ids = append(ids, id)
		}
	}
	return ids
}

func (m *ClientManager) GetConnectedClientInfos(apiKey string) []ClientInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	group := m.tokenGroups[apiKey]
	if group == nil {
		return nil
	}

	var infos []ClientInfo
	for id := range group {
		if client, ok := m.clients[id]; ok && client.IsAlive() {
			infos = append(infos, client.Info(m.instanceID))
		}
	}
	return infos
}

// GetAllClientInfos spans every API key, for the admin endpoints.
func (m *ClientManager) GetAllClientInfos() []ClientInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	infos := make([]ClientInfo, 0, len(m.clients))
	for _, client := range m.clients {
		if client.IsAlive() {
			infos = append(infos, client.Info(m.instanceID))
		}
	}
	return infos
}

func (m *ClientManager) CountConnectedClients() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, c := range m.clients {
		if c.IsAlive() {
			count++
		}
	}
	return count
}

// UpdateClientLastSeen also refreshes the Redis TTLs, keeping the cross-instance
// routing keys alive. The pong handler calls it every ping interval.
func (m *ClientManager) UpdateClientLastSeen(id string) {
	m.mu.RLock()
	client, exists := m.clients[id]
	m.mu.RUnlock()

	if !exists {
		return
	}

	client.UpdateLastSeen()

	if m.redis != nil && m.redis.IsConnected() {
		ctx := context.Background()
		token := client.APIKey()
		pipe := m.redis.Pipeline()
		if pipe != nil {
			pipe.Expire(ctx, fmt.Sprintf("client:%s:instance", id), clientExpiry)
			pipe.Expire(ctx, fmt.Sprintf("client:%s:apikey", id), clientExpiry)
			pipe.Expire(ctx, fmt.Sprintf("client:%s:features", id), clientExpiry)
			pipe.Expire(ctx, fmt.Sprintf("client:%s:connectionTokenId", id), clientExpiry)
			pipe.Expire(ctx, fmt.Sprintf("apikey:%s:clients", token), clientExpiry)
			pipe.Expire(ctx, fmt.Sprintf("apikey:%s:instance", token), clientExpiry)
			if _, err := pipe.Exec(ctx); err != nil {
				log.Warn().Err(err).Str("clientId", id).Msg("Redis TTL refresh pipeline failed")
			}
		}
	}
}

func (m *ClientManager) OnMessageType(msgType string, handler MessageHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messageHandlers[msgType] = append(m.messageHandlers[msgType], handler)
}

func (m *ClientManager) OnRawMessageType(msgType string, handler RawMessageHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rawMessageHandlers[msgType] = append(m.rawMessageHandlers[msgType], handler)
}

// HandleIncomingMessageFast defers the full JSON parse until a non-raw handler
// needs it.
func (m *ClientManager) HandleIncomingMessageFast(clientID string, msgType string, rawBytes []byte) {
	m.mu.RLock()
	client, exists := m.clients[clientID]
	if !exists {
		m.mu.RUnlock()
		return
	}
	m.mu.RUnlock()

	client.UpdateLastSeen()

	if msgType == "ping" {
		client.Send(map[string]string{"type": "pong"})
		return
	}

	m.mu.RLock()
	rawHandlers := m.rawMessageHandlers[msgType]
	handlers := m.messageHandlers[msgType]
	m.mu.RUnlock()

	if len(rawHandlers) > 0 {
		var partialMsg struct {
			RequestID string  `json:"requestId"`
			Error     *string `json:"error"`
		}
		json.Unmarshal(rawBytes, &partialMsg) // partial parse, only 2 fields needed

		data := map[string]any{
			"requestId": partialMsg.RequestID,
		}
		if partialMsg.Error != nil {
			data["error"] = *partialMsg.Error
		}

		for _, handler := range rawHandlers {
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Error().Str("clientId", clientID).Str("messageType", msgType).Interface("panic", r).Msg("Panic in raw handler")
					}
				}()
				handler(client, data, rawBytes)
			}()
		}
		return
	}

	if len(handlers) > 0 {
		var message map[string]any
		if err := json.Unmarshal(rawBytes, &message); err != nil {
			return
		}
		for _, handler := range handlers {
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Error().Str("clientId", clientID).Str("messageType", msgType).Interface("panic", r).Msg("Panic in handler")
					}
				}()
				handler(client, message)
			}()
		}
		return
	}

	var message map[string]any
	if err := json.Unmarshal(rawBytes, &message); err != nil {
		return
	}
	m.BroadcastToGroup(clientID, message)
}

func (m *ClientManager) HandleIncomingMessage(clientID string, message map[string]any, rawBytes []byte) {
	m.mu.RLock()
	client, exists := m.clients[clientID]
	if !exists {
		m.mu.RUnlock()
		return
	}
	m.mu.RUnlock()

	client.UpdateLastSeen()

	msgType, _ := message["type"].(string)

	if msgType == "ping" {
		client.Send(map[string]string{"type": "pong"})
		return
	}

	m.mu.RLock()
	handlers := m.messageHandlers[msgType]
	rawHandlers := m.rawMessageHandlers[msgType]
	m.mu.RUnlock()

	if len(rawHandlers) > 0 {
		for _, handler := range rawHandlers {
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Error().Str("clientId", clientID).Str("messageType", msgType).Interface("panic", r).Msg("Panic in raw handler")
					}
				}()
				handler(client, message, rawBytes)
			}()
		}
		return
	}

	if len(handlers) > 0 {
		for _, handler := range handlers {
			func() {
				defer func() {
					if r := recover(); r != nil {
						log.Error().Str("clientId", clientID).Str("messageType", msgType).Interface("panic", r).Msg("Panic in handler")
					}
				}()
				handler(client, message)
			}()
		}
		return
	}

	m.BroadcastToGroup(clientID, message)
}

func (m *ClientManager) BroadcastToGroup(senderID string, message any) {
	m.mu.RLock()
	sender, exists := m.clients[senderID]
	if !exists {
		m.mu.RUnlock()
		return
	}

	token := sender.APIKey()
	group := m.tokenGroups[token]
	if group == nil {
		m.mu.RUnlock()
		return
	}

	var targets []*Client
	for id := range group {
		if id != senderID {
			if client, ok := m.clients[id]; ok && client.IsAlive() {
				targets = append(targets, client)
			}
		}
	}
	m.mu.RUnlock()

	for _, client := range targets {
		client.Send(message)
	}
}

func (m *ClientManager) CleanupInactiveClients() {
	m.mu.RLock()
	var toRemove []string
	for id, client := range m.clients {
		if !client.IsAlive() {
			toRemove = append(toRemove, id)
		}
	}
	m.mu.RUnlock()

	for _, id := range toRemove {
		log.Info().Str("clientId", id).Msg("Removing inactive client")
		m.RemoveClient(id)
	}
}

func (m *ClientManager) StartCleanupLoop(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.CleanupInactiveClients()
			case <-ctx.Done():
				return
			}
		}
	}()
}
