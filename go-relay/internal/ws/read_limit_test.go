package ws

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// testReadLimit is larger than the auth limit, thus a test can prove that the
// limit goes up after the auth.
const testReadLimit = 2 * authMessageMaxBytes

// pingOfSize gives a ping message of exactly n bytes.
func pingOfSize(n int) []byte {
	head, tail := `{"type":"ping","pad":"`, `"}`
	return []byte(head + strings.Repeat("x", n-len(head)-len(tail)) + tail)
}

// authOfSize gives an auth message of exactly n bytes.
func authOfSize(n int) []byte {
	head, tail := `{"type":"auth","token":"a-token","pad":"`, `"}`
	return []byte(head + strings.Repeat("x", n-len(head)-len(tail)) + tail)
}

// assertPong sends a ping of n bytes and expects a pong back.
func assertPong(t *testing.T, conn *websocket.Conn, n int) {
	t.Helper()
	if err := conn.WriteMessage(websocket.TextMessage, pingOfSize(n)); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var reply map[string]any
	if err := conn.ReadJSON(&reply); err != nil {
		t.Fatalf("a message of %d bytes under the limit was refused: %v", n, err)
	}
	if reply["type"] != "pong" {
		t.Fatalf("reply = %v, want pong", reply)
	}
}

// assertTooBig sends a ping of n bytes and expects close code 1009.
func assertTooBig(t *testing.T, conn *websocket.Conn, n int) {
	t.Helper()
	if err := conn.WriteMessage(websocket.TextMessage, pingOfSize(n)); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Fatalf("a message of %d bytes over the limit did not close with 1009: %v", n, err)
	}
}

func TestRelayReadLimit(t *testing.T) {
	m := NewClientManager(nil, "read-limit-test")
	srv := httptest.NewServer(HandleRelayConnection(m, &RelayConfig{
		PingInterval:    time.Minute,
		MaxMessageBytes: testReadLimit,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "acct", "", "token", 7, "fvtt_limit", nil
		},
		BindConnectionTokenClientID: (&bindRecorder{}).record,
	}))
	t.Cleanup(srv.Close)

	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/relay?id=fvtt_limit", nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.WriteJSON(map[string]any{"type": "auth", "token": "a-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	var reply map[string]any
	if err := conn.ReadJSON(&reply); err != nil || reply["type"] != "auth-success" {
		t.Fatalf("auth reply = %v, %v", reply, err)
	}

	assertPong(t, conn, testReadLimit)
	assertTooBig(t, conn, testReadLimit+1)

	deadline := time.Now().Add(2 * time.Second)
	for m.GetClient("fvtt_limit") != nil {
		if time.Now().After(deadline) {
			t.Fatal("the client stayed registered after the over-limit message")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestRelayReadLimitOnTheAuthMessage(t *testing.T) {
	srv := httptest.NewServer(HandleRelayConnection(NewClientManager(nil, "read-limit-test"), &RelayConfig{
		PingInterval:    time.Minute,
		MaxMessageBytes: testReadLimit,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "acct", "", "token", 7, "fvtt_limit", nil
		},
		BindConnectionTokenClientID: (&bindRecorder{}).record,
	}))
	t.Cleanup(srv.Close)
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/relay?id=fvtt_limit"

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.WriteMessage(websocket.TextMessage, authOfSize(authMessageMaxBytes+1)); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Fatalf("an auth message over the auth limit did not close with 1009: %v", err)
	}

	conn2, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn2.Close() })
	if err := conn2.WriteMessage(websocket.TextMessage, authOfSize(authMessageMaxBytes)); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	conn2.SetReadDeadline(time.Now().Add(3 * time.Second))
	var reply map[string]any
	if err := conn2.ReadJSON(&reply); err != nil || reply["type"] != "auth-success" {
		t.Fatalf("an auth message of exactly the auth limit was refused: %v, %v", reply, err)
	}
}

func TestClientAPIReadLimitOnTheAuthMessage(t *testing.T) {
	srv := httptest.NewServer(HandleClientAPIConnection(NewClientManager(nil, "read-limit-test"), NewPendingRequests(), &ClientAPIConfig{
		PingInterval:    time.Minute,
		MaxMessageBytes: testReadLimit,
		ValidateAPIKey:  func(string) (*APIKeyValidation, error) { return scopedValidation("entity:read"), nil },
	}))
	t.Cleanup(srv.Close)
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/ws/api?clientId=fvtt_nobody"

	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.WriteMessage(websocket.TextMessage, authOfSize(authMessageMaxBytes+1)); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, _, err := conn.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Fatalf("an auth message over the auth limit did not close with 1009: %v", err)
	}

	// No module is connected, thus the auth itself fails, but only after the
	// relay has read the message.
	conn2, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn2.Close() })
	if err := conn2.WriteMessage(websocket.TextMessage, authOfSize(authMessageMaxBytes)); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	conn2.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _, err = conn2.ReadMessage()
	if websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Fatal("an auth message of exactly the auth limit closed with 1009")
	}
	if !websocket.IsCloseError(err, 4002) {
		t.Fatalf("auth reply = %v, want close 4002 from the auth check", err)
	}
}

func TestClientAPIReadLimit(t *testing.T) {
	rig := newClientAPIRigWithConfig(t, "fvtt_limitapi", scopedValidation("entity:read"),
		&ClientAPIConfig{MaxMessageBytes: testReadLimit})

	assertPong(t, rig.consumer, testReadLimit)
	assertTooBig(t, rig.consumer, testReadLimit+1)
}
