package alerts

// Tests for the alert tracker map. Its keys come from the network (a source
// IP, a client id, a key prefix), thus the map must evict old entries or it
// grows for the life of the process.

import (
	"fmt"
	"testing"
	"time"
)

func trackerLen() int {
	n := 0
	trackerMap.Range(func(any, any) bool {
		n++
		return true
	})
	return n
}

func resetTracker() {
	trackerMap.Range(func(k, _ any) bool {
		trackerMap.Delete(k)
		return true
	})
	trackerCount.Store(0)
	trackerLastSweep.Store(0)
}

// TestTrackSweepDropsIdleEntries proves an entry that no window can still use
// goes away.
func TestTrackSweepDropsIdleEntries(t *testing.T) {
	resetTracker()
	t.Cleanup(resetTracker)

	for i := range 50 {
		Track(fmt.Sprintf("idle:%d", i), 100, time.Minute, time.Minute)
	}
	if trackerLen() != 50 {
		t.Fatalf("entries = %d, want 50", trackerLen())
	}

	sweepTrackers(time.Now().Add(2*trackerIdleTTL), trackerIdleTTL)
	if n := trackerLen(); n != 0 {
		t.Fatalf("entries = %d after the sweep, want 0", n)
	}
	if got := trackerCount.Load(); got != 0 {
		t.Fatalf("count = %d after the sweep, want 0", got)
	}
}

// TestTrackSweepKeepsALiveEntry proves the sweep never drops a window that is
// still counting: that would reset an alert threshold on every sweep.
func TestTrackSweepKeepsALiveEntry(t *testing.T) {
	resetTracker()
	t.Cleanup(resetTracker)

	Track("live", 3, time.Hour, time.Hour)
	Track("live", 3, time.Hour, time.Hour)
	sweepTrackers(time.Now(), trackerIdleTTL)

	if n := trackerLen(); n != 1 {
		t.Fatalf("entries = %d, want the live one kept", n)
	}
	if !Track("live", 3, time.Hour, time.Hour) {
		t.Fatal("the third hit did not reach the threshold; the count was lost")
	}
}

// TestTrackCountsNewEntriesOnce guards the cap: a repeated key must not inflate
// the count and start a sweep on every call.
func TestTrackCountsNewEntriesOnce(t *testing.T) {
	resetTracker()
	t.Cleanup(resetTracker)

	for range 10 {
		Track("same", 100, time.Minute, time.Minute)
	}
	if got := trackerCount.Load(); got != 1 {
		t.Fatalf("count = %d, want 1", got)
	}
}

// The cap sweep has no grace period. It must still keep an entry that is in
// its cooldown: without the entry the same alert fires again in the next
// window, thus a flood of keys would make more alerts, not fewer.
func TestCapSweepKeepsAnEntryInItsCooldown(t *testing.T) {
	resetTracker()
	t.Cleanup(resetTracker)

	if !Track("fired", 1, time.Millisecond, 30*time.Minute) {
		t.Fatal("the first hit did not fire")
	}
	Track("one-shot", 100, time.Millisecond, 30*time.Minute)

	// 5 minutes later the windows of both entries are over.
	later := time.Now().Add(5 * time.Minute)
	sweepTrackers(later, 0)

	if _, ok := trackerMap.Load("fired"); !ok {
		t.Error("the cap sweep dropped an entry in its cooldown")
	}
	if _, ok := trackerMap.Load("one-shot"); ok {
		t.Error("the cap sweep kept an idle entry that never fired")
	}
	if Track("fired", 1, time.Millisecond, 30*time.Minute) {
		t.Error("the alert fired again in its cooldown")
	}

	sweepTrackers(time.Now().Add(31*time.Minute), 0)
	if _, ok := trackerMap.Load("fired"); ok {
		t.Error("the entry stayed after its cooldown ended")
	}
}
