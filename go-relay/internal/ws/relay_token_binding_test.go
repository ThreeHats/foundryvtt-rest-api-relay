package ws

// Tests for the clientId binding of a connection token on /relay. The
// cross-world tunnel reads its whole authorization from the claimed clientId,
// thus a token must keep the id it holds.

import (
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type bindRecorder struct {
	mu    sync.Mutex
	calls [][2]any
	// lost makes the bind report that another world owns the token, as the store
	// does when a parallel connect wrote the clientId first.
	lost bool
	// fail makes the bind report a failed write, as the store does on a
	// database error.
	fail bool
}

func (b *bindRecorder) record(tokenID int64, clientID string) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.calls = append(b.calls, [2]any{tokenID, clientID})
	if b.fail {
		return false, errors.New("database is locked")
	}
	return !b.lost, nil
}

func (b *bindRecorder) count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.calls)
}

// waitForBind waits for the bind, which now runs after the client registers and
// thus after the auth-success reply the caller read.
func (b *bindRecorder) waitForBind(t *testing.T, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for b.count() < want {
		if time.Now().After(deadline) {
			t.Fatalf("bind calls = %d, want %d", b.count(), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// dialRelay opens /relay, sends the auth message, and reports the first reply.
func dialRelay(t *testing.T, srvURL, clientID string) (map[string]any, bool) {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srvURL, "http")+"/relay?id="+clientID, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	if err := conn.WriteJSON(map[string]any{"type": "auth", "token": "a-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var reply map[string]any
	if err := conn.ReadJSON(&reply); err != nil {
		return nil, false // a close frame, thus the relay refused
	}
	return reply, reply["type"] == "auth-success"
}

func relayServer(t *testing.T, boundClientID, allowedIPs string, rec *bindRecorder) *httptest.Server {
	t.Helper()
	m := NewClientManager(nil, "bind-test")
	srv := httptest.NewServer(HandleRelayConnection(m, &RelayConfig{
		PingInterval: time.Minute,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "acct", allowedIPs, "token", 7, boundClientID, nil
		},
		BindConnectionTokenClientID: rec.record,
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestRelayRefusesATokenBoundToAnotherClient is the heart of the fix: without it
// any connection token of an account can register as any clientId, and the
// cross-world tunnel then grants that world's permissions.
func TestRelayRefusesATokenBoundToAnotherClient(t *testing.T) {
	rec := &bindRecorder{}
	srv := relayServer(t, "fvtt_owner", "", rec)

	if _, ok := dialRelay(t, srv.URL, "fvtt_attacker"); ok {
		t.Fatal("a token bound to fvtt_owner registered as fvtt_attacker")
	}
	if n := rec.count(); n != 0 {
		t.Fatalf("the refused connect rebound the token %d times", n)
	}
}

// TestRelayAcceptsATokenOnItsOwnClient proves the check costs the owner nothing,
// and that a bound token is never written again.
func TestRelayAcceptsATokenOnItsOwnClient(t *testing.T) {
	rec := &bindRecorder{}
	srv := relayServer(t, "fvtt_owner", "", rec)

	if _, ok := dialRelay(t, srv.URL, "fvtt_owner"); !ok {
		t.Fatal("the owning world was refused")
	}
	if n := rec.count(); n != 0 {
		t.Fatalf("an already bound token was written %d times", n)
	}
}

// TestRelayBindsAnUnboundToken covers the headless token, which is minted with
// no clientId: the first world that uses it takes the binding.
func TestRelayBindsAnUnboundToken(t *testing.T) {
	rec := &bindRecorder{}
	srv := relayServer(t, "", "", rec)

	if _, ok := dialRelay(t, srv.URL, "fvtt_first"); !ok {
		t.Fatal("an unbound token was refused")
	}
	rec.waitForBind(t, 1)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.calls) != 1 || rec.calls[0][0] != int64(7) || rec.calls[0][1] != "fvtt_first" {
		t.Fatalf("bind calls = %v, want one for token 7 on fvtt_first", rec.calls)
	}
}

// TestRelayDoesNotBindWhenTheIPIsRefused proves the binding runs after every
// gate. A stolen token used from a refused address must not claim an id the
// owner can then never use.
func TestRelayDoesNotBindWhenTheIPIsRefused(t *testing.T) {
	rec := &bindRecorder{}
	srv := relayServer(t, "", "203.0.113.7", rec)

	if _, ok := dialRelay(t, srv.URL, "fvtt_stolen"); ok {
		t.Fatal("the IP allowlist let the connection through")
	}
	if n := rec.count(); n != 0 {
		t.Fatalf("a refused address bound the token %d times", n)
	}
}

// TestRelayDoesNotBindWhenTheClientIDIsTaken proves the binding runs after the
// LAST gate. A connect that AddClientWithToken refuses as a duplicate must not
// bind the token to the id it claimed: that binding is permanent, so it would
// lock the token out of its own world for good.
func TestRelayDoesNotBindWhenTheClientIDIsTaken(t *testing.T) {
	rec := &bindRecorder{}
	m := NewClientManager(nil, "bind-dup-test")

	// A different token id on each connect: the manager treats two known and
	// different tokens as two credentials and refuses the newcomer.
	var nextTokenID atomic.Int64
	srv := httptest.NewServer(HandleRelayConnection(m, &RelayConfig{
		PingInterval: time.Minute,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "acct", "", "token", nextTokenID.Add(1), "", nil
		},
		BindConnectionTokenClientID: rec.record,
	}))
	t.Cleanup(srv.Close)

	if _, ok := dialRelay(t, srv.URL, "fvtt_taken"); !ok {
		t.Fatal("the first world was refused")
	}
	rec.waitForBind(t, 1)

	// The second token claims the same id and is refused as a duplicate.
	// The relay sends auth-success before the duplicate check, and the close
	// frame after it. A bind comes before the close frame or not at all, thus
	// the bind count below is final when the close frame is here.
	dup, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/relay?id=fvtt_taken", nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer dup.Close()
	if err := dup.WriteJSON(map[string]any{"type": "auth", "token": "a-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}
	dup.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		var frame map[string]any
		err := dup.ReadJSON(&frame)
		if err == nil {
			continue
		}
		if !websocket.IsCloseError(err, 4004) {
			t.Fatalf("the duplicate connect ended with %v, want close code %d", err, 4004)
		}
		break
	}

	rec.mu.Lock()
	defer rec.mu.Unlock()
	if len(rec.calls) != 1 {
		t.Fatalf("bind calls = %v, want only the first world's", rec.calls)
	}
	if rec.calls[0][0] != int64(1) {
		t.Fatalf("the refused duplicate bound token %v", rec.calls[0][0])
	}
}

// TestRelayRefusesAConnectThatLostTheBindRace covers two worlds that present one
// unbound token at the same moment. The loser is already past every gate when
// its write finds the row taken, thus without this it stays connected with a
// token it does not own and the tunnel reads the winner's permissions.
func TestRelayRefusesAConnectThatLostTheBindRace(t *testing.T) {
	assertBindRefusal(t, &bindRecorder{lost: true}, 4002)
}

// TestRelayRefusesAFailedBindAsAnInternalError covers a database error on the
// bind write. The connect must not stay online with no claim on its token. But
// the close code must not be 4002: the module clears its token on an auth
// failure, thus one short database error would unpair the world.
func TestRelayRefusesAFailedBindAsAnInternalError(t *testing.T) {
	assertBindRefusal(t, &bindRecorder{fail: true}, 4000)
}

func assertBindRefusal(t *testing.T, rec *bindRecorder, wantCode int) {
	t.Helper()
	m := NewClientManager(nil, "bind-race-test")
	refused := make(chan *Client, 1)
	srv := httptest.NewServer(HandleRelayConnection(m, &RelayConfig{
		PingInterval: time.Minute,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "acct", "", "token", 7, "", nil
		},
		// The client is in the manager during the bind, thus the test can keep
		// it and see what the refusal does to it.
		BindConnectionTokenClientID: func(tokenID int64, clientID string) (bool, error) {
			refused <- m.GetClient(clientID)
			return rec.record(tokenID, clientID)
		},
	}))
	t.Cleanup(srv.Close)

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/relay?id=fvtt_loser", nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.WriteJSON(map[string]any{"type": "auth", "token": "a-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}

	// auth-success goes out before the last gate, as it does for the duplicate
	// check. The close frame follows it.
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var reply map[string]any
	if err := conn.ReadJSON(&reply); err != nil {
		t.Fatalf("first read: %v", err)
	}
	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, wantCode) {
		t.Fatalf("the refused connect was not closed with %d: %v", wantCode, err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for m.GetClient("fvtt_loser") != nil {
		if time.Now().After(deadline) {
			t.Fatal("the loser stayed registered with a token it does not own")
		}
		time.Sleep(5 * time.Millisecond)
	}

	// The write pump of the refused client ends only when Done closes.
	client := <-refused
	if client == nil {
		t.Fatal("the client was not in the manager during the bind")
	}
	select {
	case <-client.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("the refused client was not disconnected: its write pump goroutine stays")
	}
}

// TestRelayKeepsAConnectThatWonTheBindRace proves the refusal reads the result
// of the write, not the fact that a write happened.
func TestRelayKeepsAConnectThatWonTheBindRace(t *testing.T) {
	rec := &bindRecorder{}
	srv := relayServer(t, "", "", rec)

	if _, ok := dialRelay(t, srv.URL, "fvtt_winner"); !ok {
		t.Fatal("the winning world was refused")
	}
	rec.waitForBind(t, 1)
}
