package ws

// Lifecycle and concurrency tests for the two WebSocket surfaces.
//
// Two failures live here. A /ws/api socket had four goroutine families writing
// to it with no serialization, which gorilla answers with a panic. And the
// client removal path ran its callback under the global ClientManager write
// lock, so one stalled consumer stopped every API request.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/gorilla/websocket"
)

// TestClientAPIConcurrentWritesDoNotPanic drives the two write paths that used
// to race: the response goroutines and the read loop's own replies. Before the
// write pump, gorilla panicked here and took the process down.
func TestClientAPIConcurrentWritesDoNotPanic(t *testing.T) {
	const requests = 40

	rig := newClientAPIRig(t, "ws-race-world", scopedValidation(model.ScopeWorldInfo))

	// Fire every request first, so the module holds them all at once.
	for i := range requests {
		if err := rig.consumer.WriteJSON(map[string]any{
			"type": "world-info", "requestId": fmt.Sprintf("r%d", i),
		}); err != nil {
			t.Fatalf("request %d send failed: %v", i, err)
		}
	}

	internalIDs := make([]string, 0, requests)
	for len(internalIDs) < requests {
		select {
		case m := <-rig.forwards:
			id, _ := m["requestId"].(string)
			if id == "" {
				t.Fatalf("forwarded message has no requestId: %v", m)
			}
			internalIDs = append(internalIDs, id)
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d of %d requests reached the module", len(internalIDs), requests)
		}
	}

	// Resolve them all at the same instant, and race a ping against the batch.
	var wg sync.WaitGroup
	start := make(chan struct{})
	for _, id := range internalIDs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			<-start
			rig.pending.ResolveRaw(id, 200, []byte(`{"requestId":"`+id+`","title":"World"}`))
		}(id)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for range 10 {
			rig.consumer.WriteJSON(map[string]any{"type": "ping", "requestId": "p"})
		}
	}()
	close(start)
	wg.Wait()

	// Every answer must arrive intact. A poisoned connection shows up here.
	seen := map[string]bool{}
	deadline := time.Now().Add(10 * time.Second)
	for len(seen) < requests && time.Now().Before(deadline) {
		rig.consumer.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, raw, err := rig.consumer.ReadMessage()
		if err != nil {
			t.Fatalf("read failed after %d answers: %v", len(seen), err)
		}
		if !strings.Contains(string(raw), `"world-info-result"`) {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("answer is not JSON: %v (%s)", err, raw)
		}
		if id, ok := m["requestId"].(string); ok {
			seen[id] = true
		}
	}
	if len(seen) != requests {
		t.Fatalf("got %d distinct answers, want %d", len(seen), requests)
	}
}

// TestRemoveClientDoesNotHoldTheLockDuringTheCallback is the deadlock
// regression. OnClientRemoved reaches an interactive-session notification, so a
// stalled consumer must never stop GetClient.
func TestRemoveClientDoesNotHoldTheLockDuringTheCallback(t *testing.T) {
	for _, tc := range []struct {
		name   string
		remove func(m *ClientManager, id string, c *Client)
	}{
		{"RemoveClient", func(m *ClientManager, id string, _ *Client) { m.RemoveClient(id) }},
		{"RemoveClientIfMatch", func(m *ClientManager, id string, c *Client) { m.RemoveClientIfMatch(id, c) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := NewClientManager(nil, "lock-test")
			stalled := tunnelClient("fvtt_stalled", 0)
			other := tunnelClient("fvtt_other", 0)
			m.mu.Lock()
			m.clients["fvtt_stalled"] = stalled
			m.clients["fvtt_other"] = other
			m.mu.Unlock()

			inCallback := make(chan struct{})
			release := make(chan struct{})
			m.OnClientRemoved = func(string, string) {
				close(inCallback)
				<-release
			}

			done := make(chan struct{})
			go func() {
				defer close(done)
				tc.remove(m, "fvtt_stalled", stalled)
			}()

			<-inCallback

			// The lock must be free while the callback is stuck.
			read := make(chan *Client, 1)
			go func() { read <- m.GetClient("fvtt_other") }()
			select {
			case c := <-read:
				if c != other {
					t.Fatalf("GetClient returned %v", c)
				}
			case <-time.After(2 * time.Second):
				close(release)
				t.Fatal("GetClient blocked behind OnClientRemoved: the callback still runs under m.mu")
			}

			close(release)
			<-done
		})
	}
}

// TestConsumerWriterNeverBlocks proves the queue is the reason the callback
// above is safe: a peer that stops reading cannot hold the sender.
func TestConsumerWriterNeverBlocks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		// Never read. The sender must not care.
		<-r.Context().Done()
		conn.Close()
	}))
	defer srv.Close()

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	writer := newConsumerWriter(conn)
	defer writer.Close()

	big := strings.Repeat("x", 64*1024)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range consumerSendQueue * 4 {
			writer.SendJSON(map[string]any{"type": "frame", "data": big})
		}
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("SendJSON blocked on a peer that stopped reading")
	}

	// A closed writer refuses, it does not panic.
	writer.Close()
	if writer.SendJSON(map[string]any{"type": "late"}) {
		t.Fatal("a closed writer accepted a message")
	}
	var nilWriter *consumerWriter
	if nilWriter.SendJSON(map[string]any{}) {
		t.Fatal("a nil writer accepted a message")
	}
}

// TestConsumerWriterClosesOnOverflow checks that a peer that stops reading
// loses the connection with a close reason, not single messages.
func TestConsumerWriterClosesOnOverflow(t *testing.T) {
	release := make(chan struct{})
	closeErr := make(chan error, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		<-release
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				closeErr <- err
				return
			}
		}
	}))
	defer srv.Close()
	defer close(release)

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	writer := newConsumerWriter(conn)
	defer writer.Close()

	big := strings.Repeat("x", 64*1024)
	overflowed := false
	for range consumerSendQueue * 4 {
		if !writer.SendJSON(map[string]any{"type": "frame", "data": big}) {
			overflowed = true
			break
		}
	}
	if !overflowed {
		t.Fatal("the queue never filled")
	}

	select {
	case <-writer.done:
	default:
		t.Fatal("a full queue did not close the writer")
	}
	if writer.SendJSON(map[string]any{"type": "late"}) {
		t.Fatal("the writer accepted a message after the overflow")
	}

	release <- struct{}{}
	select {
	case err := <-closeErr:
		var ce *websocket.CloseError
		if !errors.As(err, &ce) {
			// The close frame can be lost behind the unread frames, but the
			// socket must still close.
			return
		}
		if ce.Code != websocket.CloseTryAgainLater || ce.Text != consumerOverflowReason {
			t.Fatalf("close = %d %q, want %d %q", ce.Code, ce.Text, websocket.CloseTryAgainLater, consumerOverflowReason)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the peer never saw the connection close")
	}
}

// TestConsumerWriterSerializesWrites is the direct C1 case: many goroutines,
// one socket. Gorilla panics on an unserialized concurrent write.
func TestConsumerWriterSerializesWrites(t *testing.T) {
	// The total fits the queue: a full queue closes the connection.
	const senders = 16
	const each = consumerSendQueue / senders

	received := make(chan int, senders*each)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
			received <- 1
		}
	}))
	defer srv.Close()

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	writer := newConsumerWriter(conn)
	defer writer.Close()

	var wg sync.WaitGroup
	var accepted int64
	for s := range senders {
		wg.Add(1)
		go func(s int) {
			defer wg.Done()
			for i := range each {
				if writer.SendJSON(map[string]any{"sender": s, "seq": i}) {
					atomic.AddInt64(&accepted, 1)
				}
			}
		}(s)
	}
	wg.Wait()

	// Every frame must arrive whole: a raced write corrupts the stream and the
	// peer stops reading.
	want := int(atomic.LoadInt64(&accepted))
	if want != senders*each {
		t.Fatalf("accepted %d of %d frames", want, senders*each)
	}
	count := 0
	deadline := time.After(5 * time.Second)
	for count < want {
		select {
		case <-received:
			count++
		case <-deadline:
			t.Fatalf("received %d of %d accepted frames", count, want)
		}
	}
}

// TestValidClientID covers the relay's id gate. Every new id costs a
// KnownClients row and a "new world" notification.
func TestValidClientID(t *testing.T) {
	good := []string{"fvtt_099ad17ea199e7e3", "foundry-x", "a.b:c", strings.Repeat("a", maxClientIDLen)}
	bad := []string{"", strings.Repeat("a", maxClientIDLen+1), "has space", "semi;colon", "quote\"", "new\nline", "unicode✓", "sql'inject"}

	for _, id := range good {
		if !validClientID(id) {
			t.Errorf("validClientID(%q) = false, want true", id)
		}
	}
	for _, id := range bad {
		if validClientID(id) {
			t.Errorf("validClientID(%q) = true, want false", id)
		}
	}
}

// TestRelayRejectsMalformedClientID proves the gate runs before the upgrade.
func TestRelayRejectsMalformedClientID(t *testing.T) {
	m := NewClientManager(nil, "id-test")
	srv := httptest.NewServer(HandleRelayConnection(m, &RelayConfig{
		PingInterval: time.Minute,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "acct", "", "token", 1, "", nil
		},
	}))
	defer srv.Close()

	for _, id := range []string{strings.Repeat("z", 500), "bad id", ""} {
		_, resp, err := websocket.DefaultDialer.Dial(
			"ws"+strings.TrimPrefix(srv.URL, "http")+"/relay?id="+url.QueryEscape(id), nil)
		if err == nil {
			t.Fatalf("id %q was accepted", id)
		}
		if resp == nil || resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("id %q: status = %v, want 400", id, resp)
		}
	}
}

// TestEvictionNeedsTheSameConnectionToken covers the slot-takeover primitive:
// two worlds behind one NAT must not evict each other.
func TestEvictionNeedsTheSameConnectionToken(t *testing.T) {
	m := NewClientManager(nil, "evict-test")

	// The result of each AddClientWithToken call, in the order of the dials.
	added := make(chan error, 3)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		tokenID := int64(1)
		if r.URL.Query().Get("token") == "2" {
			tokenID = 2
		}
		_, err = m.AddClientWithToken(conn, "fvtt_slot", "acct", "", tokenID,
			"w", "W", "13", "dnd5e", "DnD5e", "3.0.0", "", "", nil)
		added <- err
	}))
	defer srv.Close()

	base := "ws" + strings.TrimPrefix(srv.URL, "http")
	first, _, err := websocket.DefaultDialer.Dial(base+"?token=1", nil)
	if err != nil {
		t.Fatalf("first dial failed: %v", err)
	}
	defer first.Close()
	if err := <-added; err != nil {
		t.Fatalf("the first world was refused: %v", err)
	}
	waitForClient(t, m, "fvtt_slot")
	holder := m.GetClient("fvtt_slot")

	// A different token from the same host must not take the slot.
	second, _, err := websocket.DefaultDialer.Dial(base+"?token=2", nil)
	if err != nil {
		t.Fatalf("second dial failed: %v", err)
	}
	defer second.Close()
	select {
	case err := <-added:
		if err == nil {
			t.Fatal("the relay accepted a second world on the slot with a different connection token")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the relay did not answer the second world")
	}
	if got := m.GetClient("fvtt_slot"); got != holder {
		t.Fatal("a different connection token evicted the slot holder")
	}

	// The same token still reconnects.
	third, _, err := websocket.DefaultDialer.Dial(base+"?token=1", nil)
	if err != nil {
		t.Fatalf("third dial failed: %v", err)
	}
	defer third.Close()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if got := m.GetClient("fvtt_slot"); got != nil && got != holder {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the same connection token could not reclaim its slot")
}

func waitForClient(t *testing.T, m *ClientManager, id string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if m.GetClient(id) != nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("client %q never registered", id)
}

// TestRevalidateClientAPIState is the revoked-key regression. /ws/api snapshots
// the policy at connect time, thus without this check a deleted, disabled or
// narrowed key keeps its live session.
func TestRevalidateClientAPIState(t *testing.T) {
	live := &APIKeyValidation{
		Valid: true, UserID: 7, MasterAPIKey: "acct-ws",
		Principal: PrincipalScopedKey,
		Scopes:    []string{model.ScopeEntityRead, model.ScopeEntityWrite},
	}
	cfg := &ClientAPIConfig{
		ValidateAPIKey: func(string) (*APIKeyValidation, error) { return live, nil },
	}
	state := &clientWSState{
		apiKey:       "scoped-key",
		masterAPIKey: "acct-ws",
		clientID:     "fvtt_reval",
		policy:       policyFromValidation(live),
	}

	if reason := revalidateClientAPIState(nil, cfg, state); reason != "" {
		t.Fatalf("an unchanged key was closed: %q", reason)
	}

	// Order matters: each case restores the live value for the next one.
	for _, tc := range []struct {
		name   string
		mutate func()
		want   string
	}{
		{"deleted or disabled", func() { live.Valid = false }, "no longer valid"},
		{"account key rotated", func() { live.MasterAPIKey = "acct-rotated" }, "Account credential changed"},
		{"scopes narrowed", func() { live.Scopes = []string{model.ScopeEntityRead} }, "permissions changed"},
		{"endpoint denylist added", func() { live.EndpointDenylist = []string{"/delete"} }, "permissions changed"},
		{"user binding added", func() {
			live.ScopedUserIDs = map[string]string{"fvtt_reval": "u1"}
		}, "Foundry user binding changed"},
		// A map with no entry for this client leaves the session at GM level,
		// as before, but the policy is different, thus the session closes.
		{"user binding for another world added", func() {
			live.ScopedUserIDs = map[string]string{"fvtt_other": "u1"}
		}, "permissions changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := *live
			tc.mutate()
			defer func() { *live = snapshot }()
			reason := revalidateClientAPIState(nil, cfg, state)
			if !strings.Contains(reason, tc.want) {
				t.Fatalf("reason %q does not contain %q", reason, tc.want)
			}
		})
	}

	// A connection token that is gone closes the session too.
	tokenState := &clientWSState{
		apiKey: "conn-token", masterAPIKey: "acct-ws", clientID: "fvtt_reval",
		policy: policyFromValidation(&APIKeyValidation{
			Valid: true, MasterAPIKey: "acct-ws", Principal: PrincipalConnectionToken,
		}),
	}
	revoked := &ClientAPIConfig{
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "", "", "", 0, "", fmt.Errorf("invalid connection token")
		},
	}
	if reason := revalidateClientAPIState(nil, revoked, tokenState); reason == "" {
		t.Fatal("a revoked connection token kept its session")
	}
}
