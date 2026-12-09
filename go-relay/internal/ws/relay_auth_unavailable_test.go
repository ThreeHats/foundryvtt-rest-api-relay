package ws

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// closeCodeFor opens /relay with a validator that returns err, and reports the close code.
func closeCodeFor(t *testing.T, validateErr error) int {
	t.Helper()
	m := NewClientManager(nil, "auth-unavailable-test")
	srv := httptest.NewServer(HandleRelayConnection(m, &RelayConfig{
		PingInterval: time.Minute,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "", "", "", 0, "", validateErr
		},
		BindConnectionTokenClientID: (&bindRecorder{}).record,
	}))
	t.Cleanup(srv.Close)

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/relay?id=fvtt_x", nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.WriteJSON(map[string]any{"type": "auth", "token": "a-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _, err = conn.ReadMessage()
	var ce *websocket.CloseError
	if !errors.As(err, &ce) {
		t.Fatalf("read = %v, want a close frame", err)
	}
	return ce.Code
}

// A database error must not close with 1008: the module deletes its token on 1008.
func TestRelayClosesWith1011WhenTheTokenCheckCannotRun(t *testing.T) {
	if code := closeCodeFor(t, fmt.Errorf("lookup: %w", ErrAuthUnavailable)); code != websocket.CloseInternalServerErr {
		t.Fatalf("close code = %d, want 1011", code)
	}
}

func TestRelayClosesWith1008ForABadToken(t *testing.T) {
	if code := closeCodeFor(t, errors.New("invalid connection token")); code != websocket.ClosePolicyViolation {
		t.Fatalf("close code = %d, want 1008", code)
	}
}
