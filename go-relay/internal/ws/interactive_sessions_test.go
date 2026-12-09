package ws

import (
	"encoding/json"
	"testing"
	"time"
)

// TestInteractiveSessionTimeoutReason: a session that the module never
// answered ends with the reason pending-timeout, and an idle session ends with
// inactivity-timeout.
func TestInteractiveSessionTimeoutReason(t *testing.T) {
	m := NewInteractiveSessionManager(3)
	consumer := &consumerWriter{sendCh: make(chan []byte, 4), done: make(chan struct{})}
	old := time.Now().Add(-time.Hour)
	m.sessions["is_pending"] = &InteractiveSession{SessionID: "is_pending", ConsumerConn: consumer, State: "pending", CreatedAt: old, LastActivity: old}
	m.sessions["is_idle"] = &InteractiveSession{SessionID: "is_idle", ConsumerConn: consumer, State: "active", CreatedAt: old, LastActivity: old}

	m.cleanup()

	reasons := map[string]string{}
	for range 2 {
		select {
		case raw := <-consumer.sendCh:
			var msg map[string]any
			if err := json.Unmarshal(raw, &msg); err != nil {
				t.Fatal(err)
			}
			id, _ := msg["sessionId"].(string)
			reasons[id], _ = msg["reason"].(string)
		default:
			t.Fatalf("the consumer got %d end messages, want 2", len(reasons))
		}
	}
	if reasons["is_pending"] != "pending-timeout" {
		t.Errorf("reason of the pending session = %q, want pending-timeout", reasons["is_pending"])
	}
	if reasons["is_idle"] != "inactivity-timeout" {
		t.Errorf("reason of the idle session = %q, want inactivity-timeout", reasons["is_idle"])
	}
	if len(m.sessions) != 0 {
		t.Errorf("%d sessions stay after the cleanup", len(m.sessions))
	}
}
