package worker

import (
	"errors"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// newTenantTestManager builds a manager with two accounts and no browser. The
// sessions carry the fields that the listing and the ownership check read.
func newTenantTestManager(cancelled map[string]bool) *HeadlessManager {
	mark := func(id string) func() {
		return func() { cancelled[id] = true }
	}
	now := time.Now()
	m := newTestManager()
	m.clientManager = ws.NewClientManager(nil, "test-instance")
	m.sessions = map[string]*HeadlessSession{
		"sess-a": {
			SessionID: "sess-a", ClientID: "client-a", APIKey: "acct-a",
			FoundryURL: "https://a.example.com", Username: "gm-a", WorldName: "world-a",
			ContextCancel: mark("sess-a"), StartedAt: now, LastActivity: now,
		},
		"sess-b": {
			SessionID: "sess-b", ClientID: "client-b", APIKey: "acct-b",
			FoundryURL: "https://b.example.com", Username: "gm-b", WorldName: "world-b",
			ContextCancel: mark("sess-b"), StartedAt: now, LastActivity: now,
		},
	}
	m.pending = map[string]*PendingHeadless{
		"pend-b": {
			SessionID: "pend-b", ExpectedClientID: "client-b2", APIKey: "acct-b",
			ContextCancel: mark("pend-b"), StartTime: now,
		},
	}
	return m
}

// TestListSessionsIsPerAccount: a session shows the Foundry URL and the login
// name of its account, so the listing must hold one account only.
func TestListSessionsIsPerAccount(t *testing.T) {
	m := newTenantTestManager(map[string]bool{})

	own := m.ListSessions("acct-a")
	if len(own) != 1 || own[0].SessionID != "sess-a" {
		t.Fatalf("ListSessions(acct-a) = %+v, want sess-a only", own)
	}

	if got := m.ListSessions(""); len(got) != 0 {
		t.Errorf("ListSessions(\"\") = %+v, want nothing: an unknown caller gets no session", got)
	}

	if all := m.ListAllSessions(); len(all) != 2 {
		t.Errorf("ListAllSessions() gave %d sessions, want 2", len(all))
	}
}

// TestEndSessionForKeyIsOwnerOnly: without the check, any account with the
// session:manage scope could stop the headless world of another account.
func TestEndSessionForKeyIsOwnerOnly(t *testing.T) {
	cancelled := map[string]bool{}
	m := newTenantTestManager(cancelled)

	if err := m.EndSessionForKey("sess-b", "acct-a"); !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("the session of another account gave %v, want ErrSessionNotFound", err)
	}
	if cancelled["sess-b"] {
		t.Error("the session of another account was stopped")
	}
	if len(m.ListSessions("acct-b")) != 1 {
		t.Error("the session of another account went away")
	}

	if err := m.EndSessionForKey("pend-b", "acct-a"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("the pending session of another account gave %v, want ErrSessionNotFound", err)
	}

	if err := m.EndSessionForKey("sess-a", ""); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("an empty API key gave %v, want ErrSessionNotFound", err)
	}

	if err := m.EndSessionForKey("no-such-session", "acct-a"); !errors.Is(err, ErrSessionNotFound) {
		t.Errorf("an unknown session gave %v, want ErrSessionNotFound", err)
	}

	if err := m.EndSessionForKey("sess-a", "acct-a"); err != nil {
		t.Fatalf("the owner could not end the session: %v", err)
	}
	if !cancelled["sess-a"] {
		t.Error("the browser context of the session stayed open")
	}
	if len(m.ListSessions("acct-a")) != 0 {
		t.Error("the session survived the call of its owner")
	}
}
