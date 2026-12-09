package ws

import (
	"strings"
	"sync"
	"testing"
	"time"
)

// TestNewRequestIDUniqueUnderConcurrency reproduces the original bug's
// trigger: many same-type requests inside the same millisecond. The legacy
// "type_unixMilli" format collided; the new format must not.
func TestNewRequestIDUniqueUnderConcurrency(t *testing.T) {
	const goroutines = 32
	const perGoroutine = 512

	results := make([][]string, goroutines)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for g := range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ids := make([]string, 0, perGoroutine)
			for range perGoroutine {
				ids = append(ids, NewRequestID("entity"))
			}
			results[g] = ids
		}()
	}
	close(start)
	wg.Wait()

	seen := make(map[string]struct{}, goroutines*perGoroutine)
	for _, ids := range results {
		for _, id := range ids {
			if _, dup := seen[id]; dup {
				t.Fatalf("duplicate request ID generated: %s", id)
			}
			seen[id] = struct{}{}
			if !strings.HasPrefix(id, "entity_") {
				t.Fatalf("request ID %q does not keep the type_ prefix", id)
			}
		}
	}
}

// TestNewRequestIDSameMillisecond squeezes as many IDs as possible into a
// single millisecond window and asserts uniqueness.
func TestNewRequestIDSameMillisecond(t *testing.T) {
	deadline := time.Now().Add(2 * time.Millisecond)
	seen := make(map[string]struct{}, 4096)
	for time.Now().Before(deadline) {
		id := NewRequestID("roll")
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate same-millisecond request ID: %s", id)
		}
		seen[id] = struct{}{}
	}
	if len(seen) < 2 {
		t.Skip("could not generate multiple IDs inside the window")
	}
}

// TestPendingRequestsStoreRejectsDuplicate asserts the anti-cross-wiring
// backstop: a duplicate id must not overwrite the in-flight entry.
func TestPendingRequestsStoreRejectsDuplicate(t *testing.T) {
	p := NewPendingRequests()
	first := &PendingRequest{Type: "entity", ClientID: "world-a", ResponseCh: make(chan *WSResponse, 1), Timestamp: time.Now()}
	second := &PendingRequest{Type: "entity", ClientID: "world-b", ResponseCh: make(chan *WSResponse, 1), Timestamp: time.Now()}

	if !p.Store("dup-id", first) {
		t.Fatal("first Store must succeed")
	}
	if p.Store("dup-id", second) {
		t.Fatal("duplicate Store must be rejected")
	}

	got, ok := p.Load("dup-id")
	if !ok || got != first {
		t.Fatal("original pending request must remain tracked after a rejected duplicate")
	}
	if p.Count() != 1 {
		t.Fatalf("Count = %d, want 1", p.Count())
	}

	// Resolving the id must deliver to the original caller, not the rejected one.
	p.Resolve("dup-id", 200, map[string]any{"winner": "first"})
	select {
	case resp := <-first.ResponseCh:
		if resp.Data["winner"] != "first" {
			t.Fatalf("unexpected payload: %v", resp.Data)
		}
	default:
		t.Fatal("original request did not receive the response")
	}
	select {
	case <-second.ResponseCh:
		t.Fatal("rejected duplicate must not receive a response")
	default:
	}
}
