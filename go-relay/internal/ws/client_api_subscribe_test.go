package ws

// Tests for the event-subscription gate on /ws/api. The HTTP stream applies the
// Foundry user binding in handler.sseSubscribeHandler; this transport must
// apply the same rule, or a player-bound key reads GM whispers over the socket.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/gorilla/websocket"
)

type recordedSubscribe struct {
	clientID    string
	channel     string
	boundUserID string
}

type recordingSSEManager struct {
	mu    sync.Mutex
	calls []recordedSubscribe
}

func (m *recordingSSEManager) AddWSEventFunc(clientID, channel, boundUserID string, _ func(data any) bool) (func(), bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls = append(m.calls, recordedSubscribe{clientID, channel, boundUserID})
	return func() {}, true
}

func (m *recordingSSEManager) snapshot() []recordedSubscribe {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]recordedSubscribe(nil), m.calls...)
}

// subscribeRig gives a clientWSState whose writes reach a readable socket.
type subscribeRig struct {
	state  *clientWSState
	reader *websocket.Conn
	sse    *recordingSSEManager
	cfg    *ClientAPIConfig
}

func newSubscribeRig(t *testing.T, clientID string, policy *clientKeyPolicy) *subscribeRig {
	t.Helper()

	serverConns := make(chan *websocket.Conn, 1)
	up := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade failed: %v", err)
			return
		}
		serverConns <- conn
	}))
	t.Cleanup(srv.Close)

	reader, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { reader.Close() })

	var serverConn *websocket.Conn
	select {
	case serverConn = <-serverConns:
	case <-time.After(3 * time.Second):
		t.Fatal("the server side never upgraded")
	}

	state := &clientWSState{
		clientID:          clientID,
		policy:            policy,
		conn:              serverConn,
		writer:            newConsumerWriter(serverConn),
		pendingRequestIDs: make(map[string]string),
		done:              make(chan struct{}),
		semaphore:         make(chan struct{}, 1),
	}
	t.Cleanup(func() { state.writer.Close() })

	sse := &recordingSSEManager{}
	return &subscribeRig{state: state, reader: reader, sse: sse, cfg: &ClientAPIConfig{SSEManager: sse}}
}

func (rig *subscribeRig) subscribe(t *testing.T, channel string) map[string]any {
	t.Helper()
	handleWSSubscribe(rig.state, nil, map[string]any{
		"type": "subscribe", "channel": channel, "requestId": "r1",
	}, rig.cfg)

	rig.reader.SetReadDeadline(time.Now().Add(3 * time.Second))
	var got map[string]any
	if err := rig.reader.ReadJSON(&got); err != nil {
		t.Fatalf("no reply to the %s subscription: %v", channel, err)
	}
	return got
}

func boundPolicy(userID string) *clientKeyPolicy {
	return &clientKeyPolicy{
		principal:    PrincipalScopedKey,
		scopes:       model.DefaultScopes,
		scopedUserID: userID,
	}
}

// TestWSSubscribeRefusesFirehosesForABoundKey mirrors the 403 the HTTP stream
// returns. Hooks, actor and scene carry unfiltered document payloads, thus the
// relay refuses them. Combat is not on the list: its event carries a hidden flag
// and an owner list per combatant, so the fan-out drops the ambush a player must
// not see.
func TestWSSubscribeRefusesFirehosesForABoundKey(t *testing.T) {
	for _, channel := range []string{"hooks", "actor-events", "scene-events"} {
		t.Run(channel, func(t *testing.T) {
			rig := newSubscribeRig(t, "world-a", boundPolicy("player-1"))
			got := rig.subscribe(t, channel)

			if got["type"] != "error" {
				t.Fatalf("reply = %v, want an error", got)
			}
			if errStr, _ := got["error"].(string); !strings.Contains(errStr, "bound to a Foundry user") {
				t.Fatalf("error = %v, want the binding refusal", got["error"])
			}
			if calls := rig.sse.snapshot(); len(calls) != 0 {
				t.Fatalf("the subscription was registered anyway: %v", calls)
			}
		})
	}
}

// TestWSSubscribePassesTheBindingToTheFanout proves the filter reaches the
// connection. Without it the fan-out sends every whisper, and every hidden
// combatant, to a player-bound key. Chat, roll and combat are filterable, thus a
// bound key keeps the three.
func TestWSSubscribePassesTheBindingToTheFanout(t *testing.T) {
	for _, channel := range []string{"chat-events", "roll-events", "combat-events"} {
		t.Run(channel, func(t *testing.T) {
			rig := newSubscribeRig(t, "world-a", boundPolicy("player-1"))
			got := rig.subscribe(t, channel)

			if got["type"] != "subscribed" {
				t.Fatalf("reply = %v, want a subscription", got)
			}
			calls := rig.sse.snapshot()
			if len(calls) != 1 {
				t.Fatalf("registrations = %d, want 1", len(calls))
			}
			if calls[0].boundUserID != "player-1" {
				t.Fatalf("boundUserID = %q, want %q", calls[0].boundUserID, "player-1")
			}
		})
	}
}

// TestWSSubscribeAllowsAnUnboundKey proves the gate costs an unbound key
// nothing: it still reads every channel, with no filter.
func TestWSSubscribeAllowsAnUnboundKey(t *testing.T) {
	rig := newSubscribeRig(t, "world-a", &clientKeyPolicy{
		principal: PrincipalScopedKey, scopes: model.DefaultScopes,
	})
	got := rig.subscribe(t, "hooks")

	if got["type"] != "subscribed" {
		t.Fatalf("reply = %v, want a subscription", got)
	}
	calls := rig.sse.snapshot()
	if len(calls) != 1 || calls[0].boundUserID != "" {
		t.Fatalf("registrations = %v, want one with no binding", calls)
	}
}

// TestWSSubscribeTreatsAClientWithNoEntryAsUnbound pins the per-client map
// rule of 3.x: a key with a binding map and no entry for this client has no
// binding there, thus it reads every channel with no filter.
func TestWSSubscribeTreatsAClientWithNoEntryAsUnbound(t *testing.T) {
	rig := newSubscribeRig(t, "world-b", &clientKeyPolicy{
		principal:     PrincipalScopedKey,
		scopes:        model.DefaultScopes,
		scopedUserIDs: map[string]string{"world-a": "player-1"},
	})
	got := rig.subscribe(t, "hooks")

	if got["type"] != "subscribed" {
		t.Fatalf("reply = %v, want a subscription", got)
	}
	calls := rig.sse.snapshot()
	if len(calls) != 1 || calls[0].boundUserID != "" {
		t.Fatalf("registrations = %v, want one with no binding", calls)
	}
}
