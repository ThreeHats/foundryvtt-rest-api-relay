package worker

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/gorilla/websocket"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// Chrome keeps a page in the back/forward cache when the tab goes to a new
// document. The WebSocket of that page stays open, thus the relay lists a
// client that answers no request.
func TestBackForwardCacheIsOffInTheHeadlessBrowser(t *testing.T) {
	for _, f := range strings.Split(disabledChromeFeatures, ",") {
		if f == "BackForwardCache" {
			return
		}
	}
	t.Fatalf("--disable-features = %q, and BackForwardCache is not in it", disabledChromeFeatures)
}

func TestEndSessionAfterNavigationEndsALiveSession(t *testing.T) {
	m := newTestManager()
	m.clientManager = ws.NewClientManager(nil, "navigation-test")
	var closed atomic.Int32
	m.sessions["s1"] = &HeadlessSession{
		SessionID: "s1", ClientID: "fvtt_world", APIKey: "account",
		ContextCancel: func() { closed.Add(1) },
	}

	if !m.endSessionAfterNavigation("s1", "http://foundry:30000/no?x=1") {
		t.Fatal("the session stayed after its page left the game")
	}
	if m.isLiveSession("s1") {
		t.Error("the session is still in the list")
	}
	if closed.Load() != 1 {
		t.Errorf("the tab was closed %d times, want 1", closed.Load())
	}
	// A second event for the same session ends nothing.
	if m.endSessionAfterNavigation("s1", "http://foundry:30000/join") {
		t.Error("a session that was gone was ended again")
	}
}

// The launch navigates to /join and to /game before the session is live.
func TestEndSessionAfterNavigationKeepsAPendingLaunch(t *testing.T) {
	m := newTestManager()
	m.clientManager = ws.NewClientManager(nil, "navigation-test")
	var closed atomic.Int32
	m.pending["s1"] = &PendingHeadless{
		SessionID: "s1", APIKey: "account", StartTime: time.Now(),
		ContextCancel: func() { closed.Add(1) },
	}

	if m.endSessionAfterNavigation("s1", "http://foundry:30000/game") {
		t.Fatal("a navigation ended a launch that was not live")
	}
	if !m.isPending("s1") || closed.Load() != 0 {
		t.Error("the pending launch was changed")
	}
}

// gameServer serves a page that opens a WebSocket, as the Foundry module
// does, and a second page with no script. opened and closed get one value
// each time a WebSocket of the first page opens or closes.
func gameServer(t *testing.T) (srv *httptest.Server, opened, closed chan struct{}) {
	t.Helper()
	opened = make(chan struct{}, 4)
	closed = make(chan struct{}, 4)
	up := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	mux := http.NewServeMux()
	mux.HandleFunc("/game", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>game</title></head><body><script>
			window.relay = new WebSocket('ws://' + location.host + '/relay');
		</script></body></html>`)
	})
	mux.HandleFunc("/no", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>Critical Failure!</title></head><body></body></html>`)
	})
	mux.HandleFunc("/relay", func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		opened <- struct{}{}
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				closed <- struct{}{}
				return
			}
		}
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, opened, closed
}

func waitFor(t *testing.T, ch <-chan struct{}, d time.Duration, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(d):
		t.Fatal(what)
	}
}

// With the flags of the headless browser, Chrome must close the WebSocket of
// a page when the tab goes to a different document. The relay then removes
// the client. It runs only with HEADLESS_GUARD_E2E=1, as the other browser
// checks.
//
//	HEADLESS_GUARD_E2E=1 go test ./internal/worker/ -run TabNavigationE2E -v
func TestTabNavigationE2EClosesTheWebSocketOfTheOldPage(t *testing.T) {
	browserCtx, closeBrowser := e2eBrowser(t, chromedp.Flag("disable-features", disabledChromeFeatures))
	defer closeBrowser()
	srv, opened, closed := gameServer(t)

	tabCtx, closeTab := newE2ETab(t, browserCtx)
	defer closeTab()
	if err := chromedp.Run(tabCtx, chromedp.Navigate(srv.URL+"/game")); err != nil {
		t.Fatalf("load the game page: %v", err)
	}
	waitFor(t, opened, 10*time.Second, "the page opened no WebSocket")

	// As Foundry does: the page itself goes to /no.
	if err := chromedp.Run(tabCtx, chromedp.Evaluate(`setTimeout(() => { location.href = '/no'; }, 50); 1`, nil)); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	waitFor(t, closed, 10*time.Second, "the WebSocket of the old page stayed open after the tab left the page")
}

// The session must end when its tab leaves the game, also when Chrome keeps
// the WebSocket of the old page open. The browser of this test has the
// back/forward cache on, thus the WebSocket stays open.
func TestTabNavigationE2EEndsTheSession(t *testing.T) {
	browserCtx, closeBrowser := e2eBrowser(t)
	defer closeBrowser()
	srv, opened, _ := gameServer(t)

	tabCtx, closeTab := newE2ETab(t, browserCtx)
	defer closeTab()

	m := newTestManager()
	m.clientManager = ws.NewClientManager(nil, "navigation-e2e")
	m.pending["s1"] = &PendingHeadless{SessionID: "s1", APIKey: "account", ContextCancel: func() {}, StartTime: time.Now()}
	m.watchTabNavigation(tabCtx, "s1")

	// The launch: a navigation while the session is pending ends nothing.
	if err := chromedp.Run(tabCtx, chromedp.Navigate(srv.URL+"/game")); err != nil {
		t.Fatalf("load the game page: %v", err)
	}
	waitFor(t, opened, 10*time.Second, "the page opened no WebSocket")
	if !m.isPending("s1") {
		t.Fatal("the navigation of the launch ended the pending session")
	}

	ended := make(chan struct{}, 1)
	if !m.promotePending(&HeadlessSession{
		SessionID: "s1", ClientID: "fvtt_world", APIKey: "account",
		ContextCancel: func() { ended <- struct{}{} },
	}) {
		t.Fatal("promotePending failed")
	}

	if err := chromedp.Run(tabCtx, chromedp.Evaluate(`setTimeout(() => { location.href = '/no'; }, 50); 1`, nil)); err != nil {
		t.Fatalf("navigate: %v", err)
	}
	waitFor(t, ended, 10*time.Second, "the session stayed after its tab left the game")
	if m.isLiveSession("s1") {
		t.Error("the session is still in the list")
	}
}
