package main

import (
	"testing"
	"time"
)

// TestWaitBounded: the shutdown must not wait without limit for the webhook
// dispatcher, and it must not continue before a wait that ends in time.
func TestWaitBounded(t *testing.T) {
	ended := false
	if !waitBounded(func() { ended = true }, time.Second) {
		t.Fatal("a wait that returns at once was reported as late")
	}
	if !ended {
		t.Fatal("waitBounded returned before the wait ended")
	}

	release := make(chan struct{})
	defer close(release)
	start := time.Now()
	if waitBounded(func() { <-release }, 30*time.Millisecond) {
		t.Fatal("a wait that does not return was reported as done")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("waitBounded took %v for a bound of 30 ms", elapsed)
	}
}
