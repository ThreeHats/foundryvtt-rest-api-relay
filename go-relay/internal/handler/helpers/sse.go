package helpers

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
)

const MaxSSEConnectionsPerClient = 10

// SSEConnection is the chat stream. Each other channel has a type of its own.
type SSEConnection struct {
	ClientID string
	Filters  SSEFilters
}

type SSEFilters struct {
	Speaker     string
	Type        *int
	WhisperOnly bool
	UserID      string
	// BoundUserID is the Foundry user the key is bound to, empty for an
	// unbound key. The fan-out drops a whisper this user cannot see.
	BoundUserID string
}

type RollSSEConnection struct {
	ClientID string
	Filters  RollSSEFilters
}

type RollSSEFilters struct {
	UserID string
	// BoundUserID is the Foundry user the key is bound to, empty for an
	// unbound key. The fan-out drops a roll this user cannot see.
	BoundUserID string
}

// CanUserSeeMessage is the Foundry rule for the content of a chat message or a
// roll (ChatMessage#isContentVisible on v12 and v13): the message is public,
// or the user is in the whisper list, or the user is the author and the
// message is not blind.
func CanUserSeeMessage(whisper []string, blind bool, authorID, userID string) bool {
	if len(whisper) == 0 {
		return true
	}
	if slices.Contains(whisper, userID) {
		return true
	}
	return !blind && authorID != "" && authorID == userID
}

type WSEventConnection struct {
	SendFunc    func(data any) bool
	ClientID    string
	Channel     string // see the switch in totalForChannel
	Filters     SSEFilters
	HookFilters []string // empty = all hooks
	ActorUUID   string   // actor channel only
	SceneID     string   // scene channel only

	staleWarned atomic.Bool
}

// WarnStaleModule gives true one time only. Use it to tell a subscriber that the
// module is too old, without a message on every event.
func (c *WSEventConnection) WarnStaleModule() bool {
	return c.staleWarned.CompareAndSwap(false, true)
}

// GenericSSEConnection is the hooks firehose.
type GenericSSEConnection struct {
	ClientID    string
	HookFilters []string // empty = all hooks
}

type CombatSSEConnection struct {
	ClientID    string
	EncounterID string // optional filter
	// BoundUserID is the Foundry user the key is bound to, empty for an unbound
	// key. The fan-out drops the combatants this user must not see.
	BoundUserID string

	staleWarned atomic.Bool
}

// WarnStaleModule gives true one time only. Use it to tell a subscriber that the
// module is too old, without a message on every event.
func (c *CombatSSEConnection) WarnStaleModule() bool {
	return c.staleWarned.CompareAndSwap(false, true)
}

type ActorSSEConnection struct {
	ClientID  string
	ActorUUID string // required filter
}

type SceneSSEConnection struct {
	ClientID string
	SceneID  string // optional, defaults to active scene events
}

type SSEManager struct {
	mu         sync.RWMutex
	chatSSE    map[string][]*SSEConnection        // clientID -> connections
	rollSSE    map[string][]*RollSSEConnection    // clientID -> connections
	wsEvents   map[string][]*WSEventConnection    // clientID -> connections
	genericSSE map[string][]*GenericSSEConnection // clientID -> connections
	combatSSE  map[string][]*CombatSSEConnection  // clientID -> connections
	actorSSE   map[string][]*ActorSSEConnection   // clientID -> connections
	sceneSSE   map[string][]*SceneSSEConnection   // clientID -> connections

	// cancelMu protects sseCancel. cancelSeq is a monotonic ID generator.
	cancelMu  sync.Mutex
	cancelSeq uint64
	sseCancel map[string]map[uint64]sseCancelEntry // clientID -> {id -> entry}
	// closed is true after CloseAll. A stream that opens later ends at once.
	closed bool

	// OnSubscriberCountChanged is called (outside the lock) whenever the total
	// subscriber count for a channel+client changes. It tells the Foundry
	// module to enable or disable event hooks on demand.
	OnSubscriberCountChanged func(clientID, channel string, count int)
}

func NewSSEManager() *SSEManager {
	return &SSEManager{
		chatSSE:    make(map[string][]*SSEConnection),
		rollSSE:    make(map[string][]*RollSSEConnection),
		wsEvents:   make(map[string][]*WSEventConnection),
		genericSSE: make(map[string][]*GenericSSEConnection),
		combatSSE:  make(map[string][]*CombatSSEConnection),
		actorSSE:   make(map[string][]*ActorSSEConnection),
		sceneSSE:   make(map[string][]*SceneSSEConnection),
		sseCancel:  make(map[string]map[uint64]sseCancelEntry),
	}
}

// sseCancelEntry is one open stream: its cancel function and the scoped key
// that opened it (0 when no scoped key opened it).
type sseCancelEntry struct {
	cancel context.CancelFunc
	keyID  int64
}

// RegisterSSECancel returns the unregister function. The caller must call it when
// the connection closes, or the entry stays for the life of the process. keyID
// is the scoped key of the request, or 0.
func (m *SSEManager) RegisterSSECancel(clientID string, keyID int64, cancel context.CancelFunc) func() {
	id := atomic.AddUint64(&m.cancelSeq, 1)
	m.cancelMu.Lock()
	if m.closed {
		m.cancelMu.Unlock()
		cancel()
		return func() {}
	}
	if m.sseCancel[clientID] == nil {
		m.sseCancel[clientID] = make(map[uint64]sseCancelEntry)
	}
	m.sseCancel[clientID][id] = sseCancelEntry{cancel: cancel, keyID: keyID}
	m.cancelMu.Unlock()
	return func() {
		m.cancelMu.Lock()
		if m.sseCancel[clientID] != nil {
			delete(m.sseCancel[clientID], id)
			if len(m.sseCancel[clientID]) == 0 {
				delete(m.sseCancel, clientID)
			}
		}
		m.cancelMu.Unlock()
	}
}

// CloseForClientID ends the streams of one client, so each subscriber reconnects
// to the instance the module reaches next.
func (m *SSEManager) CloseForClientID(clientID string) {
	m.cancelMu.Lock()
	entries := m.sseCancel[clientID]
	delete(m.sseCancel, clientID)
	m.cancelMu.Unlock()
	for _, e := range entries {
		e.cancel()
	}
}

// CloseAll ends every open stream, and each stream that opens later. Call it
// at shutdown: the HTTP server waits for a stream until its own timeout. It
// gives the number of streams it ended.
func (m *SSEManager) CloseAll() int {
	m.cancelMu.Lock()
	m.closed = true
	all := m.sseCancel
	m.sseCancel = make(map[string]map[uint64]sseCancelEntry)
	m.cancelMu.Unlock()
	n := 0
	for _, entries := range all {
		for _, e := range entries {
			e.cancel()
			n++
		}
	}
	return n
}

// CloseForScopedKey ends every stream that one scoped key opened. Call it when
// the key is deleted, disabled or changed: without it the stream keeps the
// authority that the key had when the stream opened. It gives the number of
// streams it ended.
func (m *SSEManager) CloseForScopedKey(keyID int64) int {
	if keyID == 0 {
		return 0
	}
	var fns []context.CancelFunc
	m.cancelMu.Lock()
	for clientID, entries := range m.sseCancel {
		for id, e := range entries {
			if e.keyID == keyID {
				fns = append(fns, e.cancel)
				delete(entries, id)
			}
		}
		if len(entries) == 0 {
			delete(m.sseCancel, clientID)
		}
	}
	m.cancelMu.Unlock()
	for _, fn := range fns {
		fn()
	}
	return len(fns)
}

// totalForChannel counts the SSE and the WebSocket subscribers. Call it with
// m.mu held.
func (m *SSEManager) totalForChannel(clientID, channel string) int {
	var n int
	switch channel {
	case "chat-events":
		n = len(m.chatSSE[clientID])
	case "roll-events":
		n = len(m.rollSSE[clientID])
	case "hooks":
		n = len(m.genericSSE[clientID])
	case "combat-events":
		n = len(m.combatSSE[clientID])
	case "actor-events":
		n = len(m.actorSSE[clientID])
	case "scene-events":
		n = len(m.sceneSSE[clientID])
	}
	for _, ws := range m.wsEvents[clientID] {
		if ws.Channel == channel {
			n++
		}
	}
	return n
}

func (m *SSEManager) TotalForChannel(clientID, channel string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.totalForChannel(clientID, channel)
}

// emitCountChanged must run outside m.mu: the callback writes to the module.
func (m *SSEManager) emitCountChanged(clientID, channel string, count int) {
	if m.OnSubscriberCountChanged != nil {
		m.OnSubscriberCountChanged(clientID, channel, count)
	}
}

// AddChatSSE returns false at MaxSSEConnectionsPerClient.
func (m *SSEManager) AddChatSSE(conn *SSEConnection) bool {
	m.mu.Lock()
	if len(m.chatSSE[conn.ClientID]) >= MaxSSEConnectionsPerClient {
		m.mu.Unlock()
		return false
	}
	m.chatSSE[conn.ClientID] = append(m.chatSSE[conn.ClientID], conn)
	count := m.totalForChannel(conn.ClientID, "chat-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "chat-events", count)
	return true
}

func (m *SSEManager) RemoveChatSSE(conn *SSEConnection) {
	m.mu.Lock()
	conns := m.chatSSE[conn.ClientID]
	for i, c := range conns {
		if c == conn {
			m.chatSSE[conn.ClientID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(m.chatSSE[conn.ClientID]) == 0 {
		delete(m.chatSSE, conn.ClientID)
	}
	count := m.totalForChannel(conn.ClientID, "chat-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "chat-events", count)
}

func (m *SSEManager) GetChatSSE(clientID string) []*SSEConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// A copy: Remove shifts the stored slice in place.
	return append([]*SSEConnection(nil), m.chatSSE[clientID]...)
}

// AddRollSSE returns false at MaxSSEConnectionsPerClient.
func (m *SSEManager) AddRollSSE(conn *RollSSEConnection) bool {
	m.mu.Lock()
	if len(m.rollSSE[conn.ClientID]) >= MaxSSEConnectionsPerClient {
		m.mu.Unlock()
		return false
	}
	m.rollSSE[conn.ClientID] = append(m.rollSSE[conn.ClientID], conn)
	count := m.totalForChannel(conn.ClientID, "roll-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "roll-events", count)
	return true
}

func (m *SSEManager) RemoveRollSSE(conn *RollSSEConnection) {
	m.mu.Lock()
	conns := m.rollSSE[conn.ClientID]
	for i, c := range conns {
		if c == conn {
			m.rollSSE[conn.ClientID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(m.rollSSE[conn.ClientID]) == 0 {
		delete(m.rollSSE, conn.ClientID)
	}
	count := m.totalForChannel(conn.ClientID, "roll-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "roll-events", count)
}

func (m *SSEManager) GetRollSSE(clientID string) []*RollSSEConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// A copy: Remove shifts the stored slice in place.
	return append([]*RollSSEConnection(nil), m.rollSSE[clientID]...)
}

// AddWSEvent returns false at MaxSSEConnectionsPerClient.
func (m *SSEManager) AddWSEvent(conn *WSEventConnection) bool {
	m.mu.Lock()
	if len(m.wsEvents[conn.ClientID]) >= MaxSSEConnectionsPerClient {
		m.mu.Unlock()
		return false
	}
	m.wsEvents[conn.ClientID] = append(m.wsEvents[conn.ClientID], conn)
	count := m.totalForChannel(conn.ClientID, conn.Channel)
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, conn.Channel, count)
	return true
}

func (m *SSEManager) RemoveWSEvent(conn *WSEventConnection) {
	m.mu.Lock()
	conns := m.wsEvents[conn.ClientID]
	for i, c := range conns {
		if c == conn {
			m.wsEvents[conn.ClientID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(m.wsEvents[conn.ClientID]) == 0 {
		delete(m.wsEvents, conn.ClientID)
	}
	count := m.totalForChannel(conn.ClientID, conn.Channel)
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, conn.Channel, count)
}

func (m *SSEManager) GetWSEvents(clientID string) []*WSEventConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// A copy: Remove shifts the stored slice in place.
	return append([]*WSEventConnection(nil), m.wsEvents[clientID]...)
}

// AddWSEventFunc satisfies ws.SSEManagerInterface, which the client API
// WebSocket uses. boundUserID reaches the fan-out through the filters, thus a
// bound key gets the same events as the HTTP stream.
func (m *SSEManager) AddWSEventFunc(clientID, channel, boundUserID string, sendFunc func(data any) bool) (remove func(), ok bool) {
	conn := &WSEventConnection{
		SendFunc: sendFunc,
		ClientID: clientID,
		Channel:  channel,
	}
	if boundUserID != "" {
		// Chat and roll: the visibility rule. Combat: the hidden-combatant rule.
		conn.Filters.BoundUserID = boundUserID
	}
	if !m.AddWSEvent(conn) {
		return nil, false
	}
	return func() { m.RemoveWSEvent(conn) }, true
}

func (m *SSEManager) AddGenericSSE(conn *GenericSSEConnection) bool {
	m.mu.Lock()
	if len(m.genericSSE[conn.ClientID]) >= MaxSSEConnectionsPerClient {
		m.mu.Unlock()
		return false
	}
	m.genericSSE[conn.ClientID] = append(m.genericSSE[conn.ClientID], conn)
	count := m.totalForChannel(conn.ClientID, "hooks")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "hooks", count)
	return true
}

func (m *SSEManager) RemoveGenericSSE(conn *GenericSSEConnection) {
	m.mu.Lock()
	conns := m.genericSSE[conn.ClientID]
	for i, c := range conns {
		if c == conn {
			m.genericSSE[conn.ClientID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(m.genericSSE[conn.ClientID]) == 0 {
		delete(m.genericSSE, conn.ClientID)
	}
	count := m.totalForChannel(conn.ClientID, "hooks")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "hooks", count)
}

func (m *SSEManager) GetGenericSSE(clientID string) []*GenericSSEConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// A copy: Remove shifts the stored slice in place.
	return append([]*GenericSSEConnection(nil), m.genericSSE[clientID]...)
}

func (m *SSEManager) AddCombatSSE(conn *CombatSSEConnection) bool {
	m.mu.Lock()
	if len(m.combatSSE[conn.ClientID]) >= MaxSSEConnectionsPerClient {
		m.mu.Unlock()
		return false
	}
	m.combatSSE[conn.ClientID] = append(m.combatSSE[conn.ClientID], conn)
	count := m.totalForChannel(conn.ClientID, "combat-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "combat-events", count)
	return true
}

func (m *SSEManager) RemoveCombatSSE(conn *CombatSSEConnection) {
	m.mu.Lock()
	conns := m.combatSSE[conn.ClientID]
	for i, c := range conns {
		if c == conn {
			m.combatSSE[conn.ClientID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(m.combatSSE[conn.ClientID]) == 0 {
		delete(m.combatSSE, conn.ClientID)
	}
	count := m.totalForChannel(conn.ClientID, "combat-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "combat-events", count)
}

func (m *SSEManager) GetCombatSSE(clientID string) []*CombatSSEConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// A copy: Remove shifts the stored slice in place.
	return append([]*CombatSSEConnection(nil), m.combatSSE[clientID]...)
}

func (m *SSEManager) AddActorSSE(conn *ActorSSEConnection) bool {
	m.mu.Lock()
	if len(m.actorSSE[conn.ClientID]) >= MaxSSEConnectionsPerClient {
		m.mu.Unlock()
		return false
	}
	m.actorSSE[conn.ClientID] = append(m.actorSSE[conn.ClientID], conn)
	count := m.totalForChannel(conn.ClientID, "actor-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "actor-events", count)
	return true
}

func (m *SSEManager) RemoveActorSSE(conn *ActorSSEConnection) {
	m.mu.Lock()
	conns := m.actorSSE[conn.ClientID]
	for i, c := range conns {
		if c == conn {
			m.actorSSE[conn.ClientID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(m.actorSSE[conn.ClientID]) == 0 {
		delete(m.actorSSE, conn.ClientID)
	}
	count := m.totalForChannel(conn.ClientID, "actor-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "actor-events", count)
}

func (m *SSEManager) GetActorSSE(clientID string) []*ActorSSEConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// A copy: Remove shifts the stored slice in place.
	return append([]*ActorSSEConnection(nil), m.actorSSE[clientID]...)
}

func (m *SSEManager) AddSceneSSE(conn *SceneSSEConnection) bool {
	m.mu.Lock()
	if len(m.sceneSSE[conn.ClientID]) >= MaxSSEConnectionsPerClient {
		m.mu.Unlock()
		return false
	}
	m.sceneSSE[conn.ClientID] = append(m.sceneSSE[conn.ClientID], conn)
	count := m.totalForChannel(conn.ClientID, "scene-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "scene-events", count)
	return true
}

func (m *SSEManager) RemoveSceneSSE(conn *SceneSSEConnection) {
	m.mu.Lock()
	conns := m.sceneSSE[conn.ClientID]
	for i, c := range conns {
		if c == conn {
			m.sceneSSE[conn.ClientID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(m.sceneSSE[conn.ClientID]) == 0 {
		delete(m.sceneSSE, conn.ClientID)
	}
	count := m.totalForChannel(conn.ClientID, "scene-events")
	m.mu.Unlock()
	m.emitCountChanged(conn.ClientID, "scene-events", count)
}

func (m *SSEManager) GetSceneSSE(clientID string) []*SceneSSEConnection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	// A copy: Remove shifts the stored slice in place.
	return append([]*SceneSSEConnection(nil), m.sceneSSE[clientID]...)
}
