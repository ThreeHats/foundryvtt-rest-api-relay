package worker

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

// fakeBrowserStart stands in for the Chrome start. It counts each start and
// gives the manager a live browser context, as startBrowserWithMode does. The
// function that it returns cancels that context, as chromedp does when Chrome
// exits.
func fakeBrowserStart(m *HeadlessManager, starts *atomic.Int32) (chromeExits func()) {
	var mu sync.Mutex
	var cancelCurrent context.CancelFunc
	m.startBrowser = func(string) error {
		starts.Add(1)
		ctx, cancel := context.WithCancel(context.Background())
		mu.Lock()
		cancelCurrent = cancel
		mu.Unlock()
		m.browserCtx = ctx
		m.browserCancel = cancel
		m.allocCancel = func() {}
		m.browserReady = true
		return nil
	}
	return func() {
		mu.Lock()
		defer mu.Unlock()
		cancelCurrent()
	}
}

// chromedp cancels the browser context when Chrome exits. The next launch must
// get a new browser, not the cancelled context.
func TestEnsureBrowserStartsAgainAfterTheBrowserStops(t *testing.T) {
	m := newTestManager()
	var starts atomic.Int32
	chromeExits := fakeBrowserStart(m, &starts)

	first, err := m.ensureBrowser()
	if err != nil {
		t.Fatalf("first start: %v", err)
	}
	if again, _ := m.ensureBrowser(); again != first || starts.Load() != 1 {
		t.Fatalf("a live browser was started again: starts = %d", starts.Load())
	}

	chromeExits()

	second, err := m.ensureBrowser()
	if err != nil {
		t.Fatalf("start after the browser stopped: %v", err)
	}
	if second.Err() != nil {
		t.Fatal("ensureBrowser gave the cancelled context of the browser that stopped")
	}
	if starts.Load() != 2 {
		t.Errorf("starts = %d, want 2", starts.Load())
	}
}

// The warm-up at boot and the first launches can arrive together. Only one of
// them may start Chrome: two browsers cannot share one profile directory.
func TestEnsureBrowserStartsOneBrowserUnderConcurrency(t *testing.T) {
	m := newTestManager()
	var starts atomic.Int32
	fakeBrowserStart(m, &starts)

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := m.ensureBrowser(); err != nil {
				t.Errorf("ensureBrowser: %v", err)
			}
		}()
	}
	wg.Wait()
	if starts.Load() != 1 {
		t.Errorf("starts = %d, want 1", starts.Load())
	}
}
