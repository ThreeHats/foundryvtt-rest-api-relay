package service

import (
	"sync/atomic"
	"testing"
	"time"
)

// A reconnect storm gives two events for one key at the same time. Only one of
// them may pass the debounce.
//
// The test holds the first call between its check and its record, and starts
// the second call in that time. When the two steps are not one step, the
// second call also finds no entry and passes, in each run.
func TestDebounceLetsOneOfTwoConcurrentCallsPass(t *testing.T) {
	d := NewDispatcher(NotificationStores{}, nil, "")
	now := time.Now()
	const key = "7:connect:fvtt_1"

	second := make(chan bool, 1)
	var held atomic.Bool
	d.afterDebounceCheck = func() {
		if held.Swap(true) {
			return
		}
		go func() { second <- d.passDebounce(key, time.Minute, now) }()
		// With the lock the second call cannot end before this one. The
		// wait gives a second call that is not blocked the time to end.
		select {
		case passed := <-second:
			second <- passed
		case <-time.After(200 * time.Millisecond):
		}
	}

	first := d.passDebounce(key, time.Minute, now)
	if !first {
		t.Fatal("the first call did not pass")
	}
	select {
	case passed := <-second:
		if passed {
			t.Error("2 calls passed the debounce, want 1")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the second call did not end")
	}
	if !d.passDebounce(key, time.Minute, now.Add(2*time.Minute)) {
		t.Error("a call after the window did not pass")
	}
}

func TestSweepDebounceUsesTheWindowOfEachAccount(t *testing.T) {
	d := NewDispatcher(NotificationStores{}, nil, "")
	now := time.Now()
	d.debounce.Store("short", debounceEntry{last: now.Add(-25 * time.Hour), window: time.Minute})
	d.debounce.Store("recent", debounceEntry{last: now.Add(-time.Hour), window: time.Minute})
	d.debounce.Store("long", debounceEntry{last: now.Add(-25 * time.Hour), window: 12 * time.Hour})
	d.debounce.Store("long-expired", debounceEntry{last: now.Add(-49 * time.Hour), window: 12 * time.Hour})

	d.sweepDebounce(now)

	for key, want := range map[string]bool{"short": false, "recent": true, "long": true, "long-expired": false} {
		if _, ok := d.debounce.Load(key); ok != want {
			t.Errorf("entry %q kept = %v, want %v", key, ok, want)
		}
	}
}
