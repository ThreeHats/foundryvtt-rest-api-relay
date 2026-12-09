package middleware

import (
	"testing"
	"time"
)

// TestSlowDownForgetsOldFailures: failures below the threshold count for one
// window only. Old failures do not add to a new run, and the sweep drops them.
func TestSlowDownForgetsOldFailures(t *testing.T) {
	tr := newAdminSlowDownTracker(3, time.Minute)
	const email = "op@example.com|203.0.113.7"

	tr.RecordFailure(email)
	tr.RecordFailure(email)
	// Move the last failure out of the window.
	tr.mu.Lock()
	tr.state[email].lastFailure = time.Now().Add(-2 * time.Minute)
	tr.mu.Unlock()

	tr.RecordFailure(email)
	if tr.IsSlowed(email) {
		t.Fatal("two old failures and one new one slowed the account down")
	}

	tr.mu.Lock()
	tr.state[email].lastFailure = time.Now().Add(-2 * time.Minute)
	tr.mu.Unlock()
	tr.sweep(time.Now())
	tr.mu.Lock()
	_, kept := tr.state[email]
	tr.mu.Unlock()
	if kept {
		t.Error("the sweep kept a count whose last failure is out of the window")
	}

	// Three failures in one window still slow it down.
	for range 3 {
		tr.RecordFailure(email)
	}
	if !tr.IsSlowed(email) {
		t.Error("three failures in one window did not slow the account down")
	}
}
