package handler

import (
	"fmt"
	"testing"
	"time"
)

// TestHandshakeCapLetsTheLastSlotThrough: an account with one handshake less
// than its limit must still get a handshake.
func TestHandshakeCapLetsTheLastSlotThrough(t *testing.T) {
	resetHandshakes(t)
	future := time.Now().Add(handshakeTTL)

	for i := 0; i < maxPendingHandshakesPerKey-1; i++ {
		addHandshake(fmt.Sprintf("a-%d", i), "acct-a", future)
	}
	if handshakeCapReached("acct-a") {
		t.Fatalf("acct-a was refused with %d of %d handshakes", maxPendingHandshakesPerKey-1, maxPendingHandshakesPerKey)
	}
	addHandshake("a-last", "acct-a", future)
	if !handshakeCapReached("acct-a") {
		t.Fatalf("acct-a passed its limit of %d handshakes", maxPendingHandshakesPerKey)
	}
}
