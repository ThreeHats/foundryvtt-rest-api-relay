package ws

// A /ws/api session keeps its client ID for its whole life. A client ID is not
// unique to one account, thus the socket that holds the ID can change to a
// world of a different account while the session is open.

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

// connectCapturingFoundryClient registers a Foundry-side client and gives every
// message that the relay sends to it.
func connectCapturingFoundryClient(t *testing.T, mgr *ClientManager, clientID, apiKey string) <-chan map[string]any {
	t.Helper()
	up := websocket.Upgrader{}
	registered := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("relay upgrade failed: %v", err)
			return
		}
		if _, err := mgr.AddClient(conn, clientID, apiKey, "", "w", "W", "13", "dnd5e", "DnD5e", "3.0.0", "", ""); err != nil {
			t.Errorf("AddClient failed: %v", err)
		}
		close(registered)
	}))
	t.Cleanup(srv.Close)

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("foundry dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	select {
	case <-registered:
	case <-time.After(2 * time.Second):
		t.Fatalf("client %s never registered", clientID)
	}

	msgs := make(chan map[string]any, 8)
	go func() {
		for {
			var m map[string]any
			if err := conn.ReadJSON(&m); err != nil {
				return
			}
			msgs <- m
		}
	}()
	return msgs
}

// sendFuncSSEManager keeps the send function of each subscription, thus a test
// can emit an event as the fan-out does.
type sendFuncSSEManager struct {
	mu    sync.Mutex
	funcs []func(data any) bool
}

func (m *sendFuncSSEManager) AddWSEventFunc(_, _, _ string, sendFunc func(data any) bool) (func(), bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.funcs = append(m.funcs, sendFunc)
	return func() {}, true
}

func (m *sendFuncSSEManager) emit(data any) {
	m.mu.Lock()
	funcs := append([]func(data any) bool(nil), m.funcs...)
	m.mu.Unlock()
	for _, fn := range funcs {
		fn(data)
	}
}

func assertNothingReached(t *testing.T, msgs <-chan map[string]any) {
	t.Helper()
	select {
	case m := <-msgs:
		t.Fatalf("the world of a different account received: %v", m)
	case <-time.After(150 * time.Millisecond):
	}
}

// TestRevalidateClosesWhenAnotherAccountHoldsTheClientID: the timed check must
// close a session whose client ID is connected for a different account. It
// must keep the session while the world is offline, and while the world of the
// account is connected.
func TestRevalidateClosesWhenAnotherAccountHoldsTheClientID(t *testing.T) {
	const worldID = "ws-revalidate-owner-world"
	v := scopedValidation(model.DefaultScopes...)
	cfg := &ClientAPIConfig{ValidateAPIKey: func(string) (*APIKeyValidation, error) { return v, nil }}
	mgr := NewClientManager(nil, "revalidate-owner-test")
	state := &clientWSState{
		apiKey:       "a-token",
		masterAPIKey: "acct-ws",
		clientID:     worldID,
		policy:       policyFromValidation(v),
	}

	if reason := revalidateClientAPIState(mgr, cfg, state); reason != "" {
		t.Fatalf("an offline world closed the session: %s", reason)
	}

	connectFoundryClient(t, mgr, worldID, "acct-ws")
	if reason := revalidateClientAPIState(mgr, cfg, state); reason != "" {
		t.Fatalf("the world of the account closed the session: %s", reason)
	}

	mgr.RemoveClient(worldID)
	connectFoundryClient(t, mgr, worldID, "acct-other")
	if reason := revalidateClientAPIState(mgr, cfg, state); reason == "" {
		t.Fatal("the session stayed open while a different account holds its client ID")
	}
}

func TestClientAPIDoesNotFollowItsClientIDToAnotherAccount(t *testing.T) {
	const worldID = "ws-owner-world"
	sse := &sendFuncSSEManager{}
	rig := newClientAPIRigWithConfig(t, worldID,
		scopedValidation(model.ScopeWorldInfo, model.ScopeEventsSubscribe, model.ScopeSheetInteract),
		&ClientAPIConfig{SSEManager: sse, InteractiveSessions: NewInteractiveSessionManager(3)})

	// The normal flow: the request goes to the world of the account.
	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r1"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	select {
	case m := <-rig.forwards:
		if m["type"] != "world-info" {
			t.Fatalf("forwarded = %v", m)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the request did not reach the world of the account")
	}

	if err := rig.consumer.WriteJSON(map[string]any{"type": "subscribe", "channel": "chat-events", "requestId": "s1"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	if got := rig.read(t); got["type"] != "subscribed" {
		t.Fatalf("reply = %v, want subscribed", got)
	}

	// The world of the account leaves, and a world of a different account
	// connects with the same client ID.
	rig.mgr.RemoveClient(worldID)
	other := connectCapturingFoundryClient(t, rig.mgr, worldID, "acct-other")

	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r2"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if got["type"] != "world-info-result" || got["requestId"] != "r2" {
		t.Fatalf("reply = %v, want an error result for r2", got)
	}
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, "no longer connected") {
		t.Fatalf("error = %v, want the not-connected refusal", got["error"])
	}
	assertNothingReached(t, other)

	if err := rig.consumer.WriteJSON(map[string]any{"type": "interactive-session-start", "uuid": "Actor.abc"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	if got := rig.read(t); got["type"] != "interactive-session-error" {
		t.Fatalf("reply = %v, want interactive-session-error", got)
	}
	assertNothingReached(t, other)

	if err := rig.consumer.WriteJSON(map[string]any{"type": "subscribe", "channel": "roll-events", "requestId": "s2"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	if got := rig.read(t); got["type"] != "error" {
		t.Fatalf("reply = %v, want an error for a subscription to the world of a different account", got)
	}

	// The world of the account connects again: the session works again.
	rig.mgr.RemoveClient(worldID)
	own := connectCapturingFoundryClient(t, rig.mgr, worldID, "acct-ws")
	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r3"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	select {
	case m := <-own:
		if m["type"] != "world-info" {
			t.Fatalf("forwarded = %v", m)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the request did not reach the world of the account after it connected again")
	}

	// An event of the world of the different account must not go to the
	// subscription that the session made before. This read ends in a timeout,
	// thus it is the last step on the consumer socket.
	rig.mgr.RemoveClient(worldID)
	connectCapturingFoundryClient(t, rig.mgr, worldID, "acct-other")
	sse.emit(map[string]any{"type": "chat-event", "data": "secret of the other account"})
	rig.consumer.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	if _, raw, err := rig.consumer.ReadMessage(); err == nil {
		t.Fatalf("the session received an event of a different account: %s", raw)
	}
}
