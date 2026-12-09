package helpers

import (
	"testing"
	"time"
)

// TestMarkActivityRunsOncePerSecondPerWorld: a burst of events gives one timer
// reset per world, and a later event gives the next one.
func TestMarkActivityRunsOncePerSecondPerWorld(t *testing.T) {
	calls := map[string]int{}
	prev := MarkClientActivity
	MarkClientActivity = func(clientID string) { calls[clientID]++ }
	t.Cleanup(func() {
		MarkClientActivity = prev
		lastMarkActivity.Delete("w-a")
		lastMarkActivity.Delete("w-b")
	})

	for range 50 {
		MarkActivity("w-a")
	}
	MarkActivity("w-b")
	if calls["w-a"] != 1 || calls["w-b"] != 1 {
		t.Fatalf("calls = %v, want one per world", calls)
	}

	// Move the last call of w-a back by more than the interval.
	lastMarkActivity.Store("w-a", time.Now().Add(-2*markActivityEvery).UnixNano())
	MarkActivity("w-a")
	if calls["w-a"] != 2 {
		t.Fatalf("calls for w-a after the interval = %d, want 2", calls["w-a"])
	}
}
