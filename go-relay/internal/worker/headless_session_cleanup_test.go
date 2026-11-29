package worker

import (
	"testing"
	"time"
)

func TestOnClientDisconnectedDoesNotHoldSessionLockWhileCanceling(t *testing.T) {
	cancelStarted := make(chan struct{})
	finishCancel := make(chan struct{})
	finish := func() {
		select {
		case <-finishCancel:
		default:
			close(finishCancel)
		}
	}
	defer finish()

	session := &HeadlessSession{
		SessionID: "session-1",
		ClientID:  "client-1",
		ContextCancel: func() {
			close(cancelStarted)
			<-finishCancel
		},
	}
	manager := &HeadlessManager{
		sessions: map[string]*HeadlessSession{"session-1": session},
	}

	disconnected := make(chan struct{})
	go func() {
		manager.OnClientDisconnected("client-1")
		close(disconnected)
	}()

	select {
	case <-cancelStarted:
	case <-time.After(time.Second):
		t.Fatal("disconnect cleanup did not begin")
	}

	listed := make(chan []SessionInfo, 1)
	go func() { listed <- manager.ListSessions() }()
	select {
	case sessions := <-listed:
		if len(sessions) != 0 {
			t.Fatalf("expected disconnected session to be removed, got %d sessions", len(sessions))
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("session listing blocked while browser cleanup was running")
	}

	finish()
	select {
	case <-disconnected:
	case <-time.After(time.Second):
		t.Fatal("disconnect cleanup did not finish")
	}
}
