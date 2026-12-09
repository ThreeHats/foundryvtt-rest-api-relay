package worker

import (
	"fmt"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestActiveSessionOutlivesTheInactivityTimeout: a session that serves API
// calls stays up past the timeout, and an idle one ends.
func TestActiveSessionOutlivesTheInactivityTimeout(t *testing.T) {
	m := newTestManager()
	m.clientManager = ws.NewClientManager(nil, "inactivity-test")
	m.inactiveTimeout = 10 * time.Minute

	pending := ws.NewPendingRequests()
	pending.SetOnStore(m.MarkActivity)

	started := time.Now().Add(-30 * time.Minute)
	cancelled := map[string]bool{}
	for _, id := range []string{"active", "idle"} {
		m.sessions[id] = &HeadlessSession{
			SessionID: id, ClientID: "fvtt_" + id, APIKey: "acct",
			StartedAt: started, LastActivity: started,
			ContextCancel: func() { cancelled[id] = true },
		}
	}

	// Each round moves the last activity back past the timeout. A new call
	// then arrives before the cleanup runs.
	for i := range 3 {
		m.mu.Lock()
		m.sessions["active"].LastActivity = time.Now().Add(-11 * time.Minute)
		m.mu.Unlock()

		if !pending.Store(fmt.Sprintf("req-%d", i), &ws.PendingRequest{Type: "world-info", ClientID: "fvtt_active", Timestamp: time.Now()}) {
			t.Fatal("store refused the request")
		}
		m.cleanupInactive()

		m.mu.RLock()
		_, alive := m.sessions["active"]
		m.mu.RUnlock()
		if !alive {
			t.Fatalf("call %d: the session with API traffic ended at the inactivity timeout", i+1)
		}
	}

	if cancelled["active"] {
		t.Fatal("the active session had its tab closed")
	}
	m.mu.RLock()
	_, idleAlive := m.sessions["idle"]
	m.mu.RUnlock()
	if idleAlive || !cancelled["idle"] {
		t.Fatal("the idle session did not end at the inactivity timeout")
	}
}

// TestMarkActivityTouchesOnlyItsClient: a call to one world does not keep a
// session of another world alive.
func TestMarkActivityTouchesOnlyItsClient(t *testing.T) {
	m := newTestManager()
	old := time.Now().Add(-time.Hour)
	m.sessions["a"] = &HeadlessSession{SessionID: "a", ClientID: "fvtt_a", LastActivity: old}
	m.sessions["b"] = &HeadlessSession{SessionID: "b", ClientID: "fvtt_b", LastActivity: old}

	m.MarkActivity("fvtt_a")

	if !m.sessions["a"].LastActivity.After(old) {
		t.Fatal("MarkActivity did not update the session of its client")
	}
	if !m.sessions["b"].LastActivity.Equal(old) {
		t.Fatal("MarkActivity updated the session of another client")
	}
}

// TestHeldSessionOutlivesTheInactivityTimeout: an open upload or stream is one
// API call that can last longer than the timeout. The session stays up while it
// is open, and the timer starts again when it ends.
func TestHeldSessionOutlivesTheInactivityTimeout(t *testing.T) {
	m := newTestManager()
	m.clientManager = ws.NewClientManager(nil, "hold-test")
	m.inactiveTimeout = 10 * time.Minute
	old := time.Now().Add(-30 * time.Minute)
	ended := map[string]bool{}
	for _, id := range []string{"held", "idle"} {
		m.sessions[id] = &HeadlessSession{
			SessionID: id, ClientID: "fvtt_" + id, APIKey: "acct",
			StartedAt: old, LastActivity: old,
			ContextCancel: func() { ended[id] = true },
		}
	}

	releaseA := m.HoldActivity("fvtt_held")
	releaseB := m.HoldActivity("fvtt_held")
	m.cleanupInactive()
	if ended["held"] {
		t.Fatal("a session with an open upload or stream ended at the inactivity timeout")
	}
	if !ended["idle"] {
		t.Fatal("the hold of one world kept the idle session of another world alive")
	}

	// One of two holds ends: the other one still holds the session.
	releaseA()
	releaseA()
	m.mu.Lock()
	m.sessions["held"].LastActivity = old
	m.mu.Unlock()
	m.cleanupInactive()
	if ended["held"] {
		t.Fatal("the session ended while one hold was still open, or a second release counted twice")
	}

	// The last hold ends: the timer starts again from the release.
	releaseB()
	m.mu.RLock()
	since := time.Since(m.sessions["held"].LastActivity)
	m.mu.RUnlock()
	if since > time.Minute {
		t.Fatalf("the release did not reset the timer: last activity %v ago", since)
	}
	m.cleanupInactive()
	if ended["held"] {
		t.Fatal("the session ended at once after the release")
	}

	m.mu.Lock()
	m.sessions["held"].LastActivity = old
	m.mu.Unlock()
	m.cleanupInactive()
	if !ended["held"] {
		t.Fatal("the session did not end at the timeout after its holds ended")
	}
}
