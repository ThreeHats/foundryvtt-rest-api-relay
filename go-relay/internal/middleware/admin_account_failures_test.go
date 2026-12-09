package middleware

// Tests for the account-wide admin login throttle. The per-address slow-down can
// be triggered by anyone, thus it is keyed on the source address and gives no
// view of one account guessed from many addresses. This tracker restores that
// view WITHOUT a refusal an unauthenticated caller could aim at the operator.

import (
	"testing"
	"time"
)

func TestAdminAccountFailuresDelaysOnlyAboveTheThreshold(t *testing.T) {
	tr := newAdminAccountFailureTracker(3, time.Minute)

	for i := 1; i <= 3; i++ {
		failures, _, delay := tr.RecordFailure("op@example.com", "198.51.100.1")
		if failures != i {
			t.Fatalf("failure %d counted as %d", i, failures)
		}
		if delay != 0 {
			t.Fatalf("failure %d was delayed by %s, below the threshold", i, delay)
		}
	}

	_, _, delay := tr.RecordFailure("op@example.com", "198.51.100.2")
	if delay != adminAccountDelayStep {
		t.Fatalf("the first failure above the threshold gave %s, want %s", delay, adminAccountDelayStep)
	}

	// The delay is capped, thus it can never become an outage.
	for range 100 {
		_, _, delay = tr.RecordFailure("op@example.com", "198.51.100.3")
	}
	if delay != adminAccountMaxDelay {
		t.Fatalf("the delay grew to %s, want the %s cap", delay, adminAccountMaxDelay)
	}
}

// The distributed campaign is the case the per-address key cannot see.
func TestAdminAccountFailuresCountsDistinctSources(t *testing.T) {
	tr := newAdminAccountFailureTracker(2, time.Minute)
	tr.RecordFailure("op@example.com", "198.51.100.1")
	tr.RecordFailure("OP@example.com", "198.51.100.2")
	failures, sources, _ := tr.RecordFailure("op@example.com", "198.51.100.1")
	if failures != 3 {
		t.Fatalf("failures = %d, want 3 across the addresses", failures)
	}
	if sources != 2 {
		t.Fatalf("sources = %d, want 2", sources)
	}
}

// A correct password clears the count, so the operator never carries a delay.
func TestAdminAccountFailuresResetOnSuccess(t *testing.T) {
	tr := newAdminAccountFailureTracker(1, time.Minute)
	tr.RecordFailure("op@example.com", "198.51.100.1")
	tr.RecordFailure("op@example.com", "198.51.100.1")
	tr.RecordSuccess("op@example.com")
	failures, _, delay := tr.RecordFailure("op@example.com", "198.51.100.1")
	if failures != 1 || delay != 0 {
		t.Fatalf("after a success: failures=%d delay=%s, want a fresh count", failures, delay)
	}
}

// The count decays, thus mistyped passwords spread over weeks never add up.
func TestAdminAccountFailuresWindowExpires(t *testing.T) {
	tr := newAdminAccountFailureTracker(1, time.Millisecond)
	tr.RecordFailure("op@example.com", "198.51.100.1")
	time.Sleep(5 * time.Millisecond)
	failures, _, _ := tr.RecordFailure("op@example.com", "198.51.100.1")
	if failures != 1 {
		t.Fatalf("failures = %d, want the window to have restarted", failures)
	}
}

// A threshold of 0 turns the tracker off.
func TestAdminAccountFailuresCanBeDisabled(t *testing.T) {
	tr := newAdminAccountFailureTracker(0, time.Minute)
	failures, _, delay := tr.RecordFailure("op@example.com", "198.51.100.1")
	if failures != 0 || delay != 0 {
		t.Fatalf("a disabled tracker counted %d with delay %s", failures, delay)
	}
}
