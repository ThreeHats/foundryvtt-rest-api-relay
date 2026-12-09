package worker

import (
	"context"
	"testing"
	"time"
)

// shutdownWithin runs Shutdown and fails the test when it does not return in
// the given time.
func shutdownWithin(t *testing.T, m *HeadlessManager, d time.Duration) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		m.Shutdown()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("Shutdown did not return in %v: it waits for the Chrome start", d)
	}
}

// A SIGTERM can come while Chrome starts. The start holds the browser lock for
// its full time. Shutdown must end the start, not wait for it: the platform
// kills a process that does not stop in time, and the fleet-wide slots then
// stay counted.
func TestShutdownEndsAChromeStartInProgress(t *testing.T) {
	m := newTestManager()
	m.lifeCtx, m.lifeCancel = context.WithCancel(context.Background())
	started := make(chan struct{}, 2)
	m.startBrowser = func(string) error {
		started <- struct{}{}
		<-m.lifeCtx.Done()
		return m.lifeCtx.Err()
	}
	startDone := make(chan error, 1)
	go func() {
		_, err := m.ensureBrowser()
		startDone <- err
	}()
	<-started

	shutdownWithin(t, m, 3*time.Second)

	select {
	case err := <-startDone:
		if err == nil {
			t.Error("the Chrome start gave no error after Shutdown")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the Chrome start did not end after Shutdown")
	}
}

// A Chrome start that does not end at the cancel must not hold Shutdown past
// browserStopWait, and the slots must go back before that wait.
func TestShutdownDoesNotWaitForAStartThatIgnoresTheCancel(t *testing.T) {
	old := browserStopWait
	browserStopWait = 200 * time.Millisecond
	defer func() { browserStopWait = old }()

	m := newTestManager()
	m.lifeCtx, m.lifeCancel = context.WithCancel(context.Background())
	addGoneSession(m, "s1")
	started := make(chan struct{}, 2)
	stuck := make(chan struct{})
	defer close(stuck)
	m.startBrowser = func(string) error {
		started <- struct{}{}
		<-stuck
		return context.Canceled
	}
	go m.ensureBrowser()
	<-started

	shutdownWithin(t, m, 3*time.Second)

	m.globalSlotsMu.Lock()
	defer m.globalSlotsMu.Unlock()
	if len(m.globalSlots) != 0 {
		t.Errorf("Shutdown left the slot entries: %v", m.globalSlots)
	}
}

// After Shutdown no launch may start a new Chrome.
func TestNoChromeStartAfterShutdown(t *testing.T) {
	m := newTestManager()
	m.lifeCtx, m.lifeCancel = context.WithCancel(context.Background())
	m.startBrowser = func(string) error {
		t.Error("a Chrome start ran after Shutdown")
		return nil
	}
	m.Shutdown()
	if _, err := m.ensureBrowser(); err == nil {
		t.Fatal("ensureBrowser gave a browser after Shutdown")
	}
}
