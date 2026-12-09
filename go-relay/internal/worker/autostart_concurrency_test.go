package worker

// Regression tests for the headless auto-start concurrency fixes: a caller that
// JOINS an in-flight launch must receive the real error of that launch, not a
// placeholder, and a failed owner-path launch must carry its original reason
// through the cooldown error of every later attempt.

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// newTestManager builds a manager with every map that NewHeadlessManager makes,
// but no config, browser or Redis.
func newTestManager() *HeadlessManager {
	return &HeadlessManager{
		sessions:         make(map[string]*HeadlessSession),
		pending:          make(map[string]*PendingHeadless),
		reservations:     make(map[string]*sessionReservation),
		launchQueues:     make(map[launchKey]*launchQueue),
		failureCooldowns: make(map[launchKey]autoStartCooldown),
		globalSlots:      make(map[string]string),
	}
}

func TestJoinedWaitersGetRealLaunchError(t *testing.T) {
	m := newTestManager()
	const clientID = "fvtt_joiners"

	// Simulate an in-flight launch owned by another caller.
	owned, _ := m.tryRegisterLaunch(1, clientID)
	if !owned {
		t.Fatal("expected to own the launch slot")
	}

	// Several callers join the in-flight launch concurrently.
	const waiters = 4
	errs := make(chan error, waiters)
	var started sync.WaitGroup
	started.Add(waiters)
	for range waiters {
		go func() {
			started.Done()
			_, err := m.AutoStartForKnownClient(context.Background(), 1, clientID)
			errs <- err
		}()
	}
	started.Wait()
	time.Sleep(100 * time.Millisecond) // let all goroutines reach the join select

	realErr := errors.New("login rejected by Foundry: incorrect password")
	m.FailLaunch(1, clientID, realErr)

	for i := 0; i < waiters; i++ {
		select {
		case err := <-errs:
			if err == nil {
				t.Fatal("joined waiter got nil error after failed launch")
			}
			if !strings.Contains(err.Error(), "incorrect password") {
				t.Fatalf("joined waiter got %q, want the real launch error", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("joined waiter never resolved after FailLaunch")
		}
	}
}

func TestJoinedWaiterGetsSuccessClientID(t *testing.T) {
	m := newTestManager()
	const clientID = "fvtt_joinok"

	owned, _ := m.tryRegisterLaunch(1, clientID)
	if !owned {
		t.Fatal("expected to own the launch slot")
	}

	result := make(chan string, 1)
	errCh := make(chan error, 1)
	go func() {
		id, err := m.AutoStartForKnownClient(context.Background(), 1, clientID)
		result <- id
		errCh <- err
	}()

	time.Sleep(100 * time.Millisecond)
	m.CompleteLaunch(1, clientID, clientID)

	select {
	case id := <-result:
		if err := <-errCh; err != nil {
			t.Fatalf("joined waiter got error on successful launch: %v", err)
		}
		if id != clientID {
			t.Fatalf("joined waiter got clientId %q, want %q", id, clientID)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("joined waiter never resolved after CompleteLaunch")
	}
}

func TestOwnerFailureSetsCooldownWithRealReason(t *testing.T) {
	m := newTestManager()
	const clientID = "fvtt_cooldown"

	// Owner path: with no DB wired, doAutoStartForKnownClient fails with a
	// real, descriptive error before touching any browser.
	_, err := m.AutoStartForKnownClient(context.Background(), 1, clientID)
	if err == nil || !strings.Contains(err.Error(), "no DB wired") {
		t.Fatalf("owner path error = %v, want the real 'no DB wired' failure", err)
	}

	// The failure must not leak a launchQueues entry (which would wedge the
	// client forever, the panic-recovery regression).
	if m.IsLaunching(1, clientID) {
		t.Fatal("launch slot leaked after owner-path failure")
	}

	// A follow-up attempt during the cooldown must surface the ORIGINAL
	// failure reason, not just a generic "on cooldown".
	_, err2 := m.AutoStartForKnownClient(context.Background(), 1, clientID)
	if err2 == nil {
		t.Fatal("expected cooldown error on immediate retry")
	}
	if !strings.Contains(err2.Error(), "no DB wired") || !strings.Contains(err2.Error(), "cooldown") {
		t.Fatalf("cooldown error = %q, want original reason + cooldown notice", err2)
	}
}

// TestSecondAccountDoesNotJoinLaunch: a client ID is not a secret, thus a
// caller of a different account that names it must not get the client of a
// launch that is in flight.
func TestSecondAccountDoesNotJoinLaunch(t *testing.T) {
	m := newTestManager()
	const clientID = "fvtt_shared_id"

	// Account 1 has a launch in flight.
	owned, _ := m.tryRegisterLaunch(1, clientID)
	if !owned {
		t.Fatal("expected to own the launch slot")
	}

	type result struct {
		id  string
		err error
	}
	done := make(chan result, 1)
	go func() {
		id, err := m.AutoStartForKnownClient(context.Background(), 2, clientID)
		done <- result{id, err}
	}()

	time.Sleep(100 * time.Millisecond)
	m.CompleteLaunch(1, clientID, clientID)

	select {
	case r := <-done:
		if r.id != "" || r.err == nil {
			t.Fatalf("account 2 got (%q, %v) from the launch of account 1, want an error and no client", r.id, r.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the call of account 2 did not return")
	}
}

// TestCooldownIsPerAccount: a failed start of one account must not block the
// start of the same client ID for a different account.
func TestCooldownIsPerAccount(t *testing.T) {
	m := newTestManager()
	const clientID = "fvtt_cooldown_shared"

	if _, err := m.AutoStartForKnownClient(context.Background(), 2, clientID); err == nil {
		t.Fatal("expected the start of account 2 to fail with no DB")
	}

	_, err := m.AutoStartForKnownClient(context.Background(), 1, clientID)
	if err == nil {
		t.Fatal("expected the start of account 1 to fail with no DB")
	}
	if strings.Contains(err.Error(), "cooldown") {
		t.Fatalf("account 1 got the cooldown of account 2: %v", err)
	}

	// The cooldown of the same account stays.
	_, err = m.AutoStartForKnownClient(context.Background(), 2, clientID)
	if err == nil || !strings.Contains(err.Error(), "cooldown") {
		t.Fatalf("account 2 got %v, want its own cooldown error", err)
	}
}
