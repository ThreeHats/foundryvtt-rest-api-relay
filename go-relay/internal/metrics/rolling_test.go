package metrics

import (
	"testing"
	"time"
)

// newTestRolling returns a Rolling whose clock is driven by the returned
// setter, so tests can simulate crossing minute and hour boundaries.
func newTestRolling(start time.Time) (*Rolling, func(time.Time)) {
	cur := start
	r := NewRolling()
	r.now = func() time.Time { return cur }
	r.lastMinute = start.Truncate(time.Minute)
	r.lastHour = start.Truncate(time.Hour)
	return r, func(t time.Time) { cur = t }
}

func TestOverviewWindowsDiffer(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	r, setNow := newTestRolling(start)

	// Two requests inside the first minute: every window sees both.
	r.Record(1, "/get", 200)
	setNow(start.Add(30 * time.Second))
	r.Record(1, "/get", 200)

	ov := r.Overview()
	if ov["requestsPerMinute"] != 2 || ov["requestsPerHour"] != 2 || ov["requestsPerDay"] != 2 {
		t.Fatalf("within first minute all windows should equal 2, got %v", ov)
	}

	// Cross a minute boundary: the per-minute gauge drops to just the new
	// minute while the hour window still holds all three.
	setNow(start.Add(90 * time.Second)) // 12:01:30
	r.Record(1, "/get", 200)

	ov = r.Overview()
	if ov["requestsPerMinute"] != 1 {
		t.Errorf("requestsPerMinute should count only the current minute, got %v", ov["requestsPerMinute"])
	}
	if ov["requestsPerHour"] != 3 {
		t.Errorf("requestsPerHour should count the last 60 minutes (3), got %v", ov["requestsPerHour"])
	}
	if ov["requestsPerMinute"].(int) >= ov["requestsPerHour"].(int) {
		t.Errorf("per-minute (%v) must be below per-hour (%v) after a minute boundary", ov["requestsPerMinute"], ov["requestsPerHour"])
	}

	// Cross an hour boundary: the hour window ages out the earlier minutes but
	// the day window retains everything within 24h.
	setNow(start.Add(time.Hour + 5*time.Minute)) // 13:05:00
	r.Record(1, "/get", 200)

	ov = r.Overview()
	if ov["requestsPerMinute"] != 1 {
		t.Errorf("requestsPerMinute after hour rollover should be 1, got %v", ov["requestsPerMinute"])
	}
	if ov["requestsPerHour"] != 1 {
		t.Errorf("requestsPerHour after hour rollover should drop to 1, got %v", ov["requestsPerHour"])
	}
	if ov["requestsPerDay"] != 4 {
		t.Errorf("requestsPerDay should retain all 4 requests within 24h, got %v", ov["requestsPerDay"])
	}
	if ov["requestsPerHour"].(int) >= ov["requestsPerDay"].(int) {
		t.Errorf("per-hour (%v) must be below per-day (%v) after an hour boundary", ov["requestsPerHour"], ov["requestsPerDay"])
	}
}

func TestOverviewSelfHealsWhenIdle(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	r, setNow := newTestRolling(start)

	r.Record(1, "/get", 200)
	if got := r.Overview()["requestsPerMinute"]; got != 1 {
		t.Fatalf("requestsPerMinute should be 1 right after a request, got %v", got)
	}

	// A full idle minute passes with no requests; the current-minute gauge
	// must return to zero rather than freeze on the last active minute.
	setNow(start.Add(2 * time.Minute))
	if got := r.Overview()["requestsPerMinute"]; got != 0 {
		t.Errorf("requestsPerMinute should self-heal to 0 after an idle minute, got %v", got)
	}
}
