package handler

// Regression tests for the pending-handshake map. CleanupExpiredHandshakes was
// dead code, thus a handshake nobody redeemed held its 2048-bit RSA private key
// for the life of the process, and the map grew without a limit.

import (
	"crypto/rsa"
	"fmt"
	"testing"
	"time"
)

func resetHandshakes(t *testing.T) {
	t.Helper()
	handshakeMu.Lock()
	handshakes = make(map[string]*PendingHandshake)
	handshakeMu.Unlock()
	t.Cleanup(func() {
		handshakeMu.Lock()
		handshakes = make(map[string]*PendingHandshake)
		handshakeMu.Unlock()
	})
}

func addHandshake(token, apiKey string, expiresAt time.Time) {
	handshakeMu.Lock()
	handshakes[token] = &PendingHandshake{
		PrivateKey: &rsa.PrivateKey{},
		APIKey:     apiKey,
		ExpiresAt:  expiresAt,
	}
	handshakeMu.Unlock()
}

func TestCleanupExpiredHandshakesReleasesTheKeys(t *testing.T) {
	resetHandshakes(t)
	now := time.Now()
	addHandshake("stale-1", "acct-a", now.Add(-time.Minute))
	addHandshake("stale-2", "acct-b", now.Add(-time.Hour))
	addHandshake("live", "acct-a", now.Add(handshakeTTL))

	if removed := CleanupExpiredHandshakes(); removed != 2 {
		t.Fatalf("CleanupExpiredHandshakes removed %d entries, want 2", removed)
	}

	handshakeMu.RLock()
	defer handshakeMu.RUnlock()
	if len(handshakes) != 1 {
		t.Fatalf("handshakes holds %d entries, want 1", len(handshakes))
	}
	if _, ok := handshakes["live"]; !ok {
		t.Error("the unexpired handshake was removed")
	}
}

// The loop must stop when done closes. The cleanup that the loop runs has its
// own test above.
func TestStartHandshakeCleanupStopsOnDone(t *testing.T) {
	resetHandshakes(t)
	done := make(chan struct{})
	finished := make(chan struct{})

	go func() {
		StartHandshakeCleanup(done)
		close(finished)
	}()

	close(done)
	select {
	case <-finished:
	case <-time.After(5 * time.Second):
		t.Fatal("StartHandshakeCleanup did not return after done closed")
	}
}

func TestHandshakeCapIsPerAccountAndGlobal(t *testing.T) {
	resetHandshakes(t)
	future := time.Now().Add(handshakeTTL)

	for i := 0; i < maxPendingHandshakesPerKey; i++ {
		addHandshake(fmt.Sprintf("a-%d", i), "acct-a", future)
	}
	if !handshakeCapReached("acct-a") {
		t.Error("acct-a passed its per-account cap")
	}
	if handshakeCapReached("acct-b") {
		t.Error("acct-b was refused because acct-a is full")
	}

	// Expired entries must not hold a slot.
	resetHandshakes(t)
	past := time.Now().Add(-time.Minute)
	for i := 0; i < maxPendingHandshakesPerKey; i++ {
		addHandshake(fmt.Sprintf("expired-%d", i), "acct-a", past)
	}
	if handshakeCapReached("acct-a") {
		t.Error("expired handshakes still hold slots")
	}

	// The global cap covers every account together.
	resetHandshakes(t)
	for i := 0; i < maxPendingHandshakes; i++ {
		addHandshake(fmt.Sprintf("g-%d", i), fmt.Sprintf("acct-%d", i), future)
	}
	if !handshakeCapReached("acct-new") {
		t.Error("a fresh account passed the global cap")
	}
}
