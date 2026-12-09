package worker

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// A Foundry password or user name can hold any character. The page must get
// the same text.
func TestJSStringKeepsEveryCharacter(t *testing.T) {
	for _, in := range []string{"plain", `quote " and \ slash`, "bell\a", "nul\x00", "line\u2028break", "emoji \U0001F600", "</script>"} {
		lit := jsString(in)
		if strings.Contains(lit, `\a`) || strings.Contains(lit, `\U`) || strings.Contains(lit, `\x`) {
			t.Errorf("jsString(%q) = %s, which has an escape that JavaScript reads as other text", in, lit)
		}
		var back string
		if err := json.Unmarshal([]byte(lit), &back); err != nil || back != in {
			t.Errorf("jsString(%q) = %s, which reads back as %q (%v)", in, lit, back, err)
		}
	}
}

// With Redis down the release paths must still drop the local slot entry.
func TestSessionEndDropsTheSlotEntryWithoutRedis(t *testing.T) {
	for name, end := range map[string]func(m *HeadlessManager){
		"client disconnect": func(m *HeadlessManager) { m.OnClientDisconnected("fvtt_s1") },
		"end session":       func(m *HeadlessManager) { m.EndSession("s1") },
	} {
		t.Run(name, func(t *testing.T) {
			m := slotTestManager(nil)
			addGoneSession(m, "s1")
			end(m)
			if len(m.globalSlots) != 0 {
				t.Errorf("the slot entry stayed: %v", m.globalSlots)
			}
		})
	}
}

func pendingLaunch(m *HeadlessManager, sessionID string, cancelled *bool) {
	m.pending[sessionID] = &PendingHeadless{
		SessionID:     sessionID,
		APIKey:        "acct-a",
		ContextCancel: func() { *cancelled = true },
		StartTime:     time.Now(),
	}
}

func liveSession(sessionID, clientID string) *HeadlessSession {
	return &HeadlessSession{
		SessionID: sessionID, ClientID: clientID, APIKey: "acct-a",
		ContextCancel: func() {}, StartedAt: time.Now(), LastActivity: time.Now(),
	}
}

// A caller ends a pending launch, then the GM opens the world in a normal
// browser. The poll of that launch finds the new client. It must not make a
// session from it: the session would name a browser that Chrome does not drive.
func TestEndedPendingLaunchMakesNoSession(t *testing.T) {
	m := slotTestManager(nil)
	var cancelled bool
	pendingLaunch(m, "s1", &cancelled)

	if err := m.EndSession("s1"); err != nil {
		t.Fatalf("EndSession: %v", err)
	}
	if !cancelled {
		t.Fatal("EndSession did not close the tab of the pending launch")
	}
	if m.isPending("s1") {
		t.Fatal("the launch is still pending after EndSession")
	}

	if m.promotePending(liveSession("s1", "fvtt_gm_browser")) {
		t.Error("the poll made a session from a launch that was ended")
	}
	if len(m.sessions) != 0 {
		t.Errorf("sessions = %d, want 0", len(m.sessions))
	}
	if got := m.ListAllSessions(); len(got) != 0 {
		t.Errorf("the session list shows %d sessions, want 0", len(got))
	}
}

func TestPendingLaunchBecomesASession(t *testing.T) {
	m := slotTestManager(nil)
	var cancelled bool
	pendingLaunch(m, "s1", &cancelled)

	if !m.promotePending(liveSession("s1", "fvtt_world")) {
		t.Fatal("a pending launch did not become a session")
	}
	if m.isPending("s1") || m.sessions["s1"] == nil {
		t.Error("the launch did not move from pending to sessions")
	}
}

// A launch can outlive its reservation: a later reservation prunes it and
// gives back its fleet-wide slot. The session that the launch then makes must
// be counted again, or the account can pass its limit on a second instance.
func TestRegisterInRedisCountsASessionWithNoFleetSlot(t *testing.T) {
	f, rc := startFakeRedis(t, false)
	m := slotTestManager(rc)
	m.maxSessions = 2

	m.sessions["s1"] = liveSession("s1", "fvtt_world")
	m.registerInRedis("s1", "fvtt_world", "acct-a")

	f.waitFor(t, "ZADD", "s1")
	if m.globalSlots["s1"] != "acct-a" {
		t.Error("the session has no fleet-wide slot entry, thus no later refresh or release reaches Redis")
	}
}

// With no limit of either kind the relay keeps no fleet-wide count.
func TestRegisterInRedisKeepsNoCountWithoutALimit(t *testing.T) {
	_, rc := startFakeRedis(t, false)
	m := slotTestManager(rc)

	m.registerInRedis("s1", "fvtt_world", "acct-a")

	if _, held := m.globalSlots["s1"]; held {
		t.Error("a fleet-wide slot entry exists while no limit applies")
	}
}

// A session can end between promotePending and registerInRedis: its module
// connects and drops at once. The end gives back the fleet-wide slot. The
// register step must not count the session again, or the account has one
// member in its fleet set with no session.
func TestRegisterInRedisDoesNotCountASessionThatEnded(t *testing.T) {
	f, rc := startFakeRedis(t, false)
	m := slotTestManager(rc)
	m.maxSessions = 2
	var cancelled bool
	pendingLaunch(m, "s1", &cancelled)
	m.globalSlots = map[string]string{"s1": "acct-a"}

	if !m.promotePending(liveSession("s1", "fvtt_world")) {
		t.Fatal("a pending launch did not become a session")
	}
	m.OnClientDisconnected("fvtt_world")
	f.waitFor(t, "ZREM", "s1")

	m.registerInRedis("s1", "fvtt_world", "acct-a")

	if _, held := m.globalSlots["s1"]; held {
		t.Error("the session that ended has a fleet-wide slot entry again")
	}
	// A command after the register step proves that no earlier command of
	// that step counted the session.
	rc.SafeDel(context.Background(), "marker")
	for {
		select {
		case args := <-f.cmds:
			if strings.EqualFold(args[0], "ZADD") {
				t.Fatalf("the relay counted the session again in Redis: %v", args)
			}
			if strings.EqualFold(args[0], "DEL") && args[len(args)-1] == "marker" {
				return
			}
		case <-time.After(5 * time.Second):
			t.Fatal("the marker command did not reach Redis")
		}
	}
}
