package worker

// End-to-end check of the in-browser SSRF guard against a real Chrome. It runs
// only with HEADLESS_GUARD_E2E=1 and a Chrome binary on the host, because it
// starts a browser.
//
//	HEADLESS_GUARD_E2E=1 go test ./internal/worker/ -run NavGuardE2E -v

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

func e2eBrowser(t *testing.T, extra ...chromedp.ExecAllocatorOption) (context.Context, context.CancelFunc) {
	t.Helper()
	if os.Getenv("HEADLESS_GUARD_E2E") != "1" {
		t.Skip("set HEADLESS_GUARD_E2E=1 to run the browser check")
	}
	chromePath := findChromeBinary()
	if chromePath == "" {
		t.Skip("no Chrome binary on this host")
	}

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(chromePath),
		chromedp.Flag("headless", "new"),
		chromedp.NoSandbox,
	)
	opts = append(opts, extra...)
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	if err := chromedp.Run(browserCtx, chromedp.Navigate("about:blank")); err != nil {
		browserCancel()
		allocCancel()
		t.Skipf("Chrome did not start: %v", err)
	}
	return browserCtx, func() {
		browserCancel()
		allocCancel()
	}
}

// newE2ETab mirrors newIsolatedTab without needing a HeadlessManager.
func newE2ETab(t *testing.T, browserCtx context.Context) (context.Context, context.CancelFunc) {
	t.Helper()
	c := chromedp.FromContext(browserCtx)
	browserExec := cdp.WithExecutor(browserCtx, c.Browser)
	bcID, err := target.CreateBrowserContext().WithDisposeOnDetach(true).Do(browserExec)
	if err != nil {
		t.Fatalf("create browser context: %v", err)
	}
	tid, err := (&minCreateTarget{URL: "about:blank", BCI: bcID}).Do(browserExec)
	if err != nil {
		t.Fatalf("create target: %v", err)
	}
	tabCtx, tabCancel := chromedp.NewContext(browserCtx, chromedp.WithTargetID(tid))
	return tabCtx, func() {
		tabCancel()
		target.DisposeBrowserContext(bcID).Do(browserExec)
	}
}

// A guarded tab must still load a normal page: the Fetch pattern pauses
// document requests only, and every one of them gets continued.
func TestNavGuardE2EAllowsANormalPage(t *testing.T) {
	browserCtx, closeBrowser := e2eBrowser(t)
	defer closeBrowser()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><head><title>guarded ok</title></head>
			<body><img src="/asset.png"><script src="/asset.js"></script></body></html>`)
	}))
	defer srv.Close()

	tabCtx, closeTab := newE2ETab(t, browserCtx)
	defer closeTab()

	m := &HeadlessManager{urlAllowlist: urlguard.ParseAllowlist("127.0.0.1")}
	g, err := m.installNavGuard(tabCtx, closeTab)
	if err != nil {
		t.Fatalf("installNavGuard: %v", err)
	}

	navCtx, navCancel := context.WithTimeout(tabCtx, 30*time.Second)
	defer navCancel()

	var title string
	if err := chromedp.Run(navCtx, chromedp.Navigate(srv.URL), chromedp.Title(&title)); err != nil {
		t.Fatalf("a guarded tab could not load a normal page: %v", err)
	}
	if title != "guarded ok" {
		t.Fatalf("title = %q, want %q", title, "guarded ok")
	}
	if v := g.Violation(); v != "" {
		t.Fatalf("violation on a normal page: %s", v)
	}
}

// The bug: the entry URL passed the check, then Chrome followed a 302 into
// link-local space on its own.
func TestNavGuardE2EBlocksARedirectHop(t *testing.T) {
	browserCtx, closeBrowser := e2eBrowser(t)
	defer closeBrowser()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
	}))
	defer srv.Close()

	tabCtx, closeTab := newE2ETab(t, browserCtx)
	defer closeTab()

	// 127.0.0.1 is allowlisted, so the entry URL passes. The hop target is
	// link-local, which no allowlist entry covers.
	m := &HeadlessManager{urlAllowlist: urlguard.ParseAllowlist("127.0.0.1")}
	g, err := m.installNavGuard(tabCtx, closeTab)
	if err != nil {
		t.Fatalf("installNavGuard: %v", err)
	}

	navCtx, navCancel := context.WithTimeout(tabCtx, 30*time.Second)
	defer navCancel()
	// The navigation fails, which is the point.
	_ = chromedp.Run(navCtx, chromedp.Navigate(srv.URL))

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) && g.Violation() == "" {
		time.Sleep(100 * time.Millisecond)
	}
	v := g.Violation()
	if v == "" {
		t.Fatal("the redirect hop into link-local space was not blocked")
	}
	if !strings.Contains(v, "169.254.169.254") {
		t.Fatalf("violation = %q, want the hop target in it", v)
	}
}

// e2eProductionTab starts Chrome with buildBaseOpts (the flag set a real
// headless session runs) and opens one isolated tab on it. The window rule
// under test is a launch flag, thus a hand-written flag set would not test it.
// host-resolver-rules points every name at the test server.
func e2eProductionTab(t *testing.T) (context.Context, context.CancelFunc, *HeadlessManager) {
	t.Helper()
	if os.Getenv("HEADLESS_GUARD_E2E") != "1" {
		t.Skip("set HEADLESS_GUARD_E2E=1 to run the browser check")
	}
	chromePath := findChromeBinary()
	if chromePath == "" {
		t.Skip("no Chrome binary on this host")
	}

	// Not t.TempDir: Chrome writes to the profile after the test ends, and a
	// failed remove would fail the test for no reason.
	profileDir, err := os.MkdirTemp("", "navguard-profile")
	if err != nil {
		t.Fatalf("profile dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(profileDir) })

	m := &HeadlessManager{
		urlAllowlist: urlguard.ParseAllowlist("127.0.0.1"),
		windowWidth:  1280,
		windowHeight: 720,
		jsHeapMB:     512,
		userDataDir:  profileDir,
	}
	opts := append(m.buildBaseOpts(),
		chromedp.ExecPath(chromePath),
		chromedp.Headless,
		chromedp.Flag("host-resolver-rules", "MAP * 127.0.0.1"),
	)
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	if err := chromedp.Run(browserCtx, chromedp.Navigate("about:blank")); err != nil {
		browserCancel()
		allocCancel()
		t.Skipf("Chrome did not start with the production flags: %v", err)
	}
	// The backstop closes any window that reaches the browser in any case.
	m.watchForOpenedWindows(browserCtx)

	tabCtx, closeTab := newE2ETab(t, browserCtx)
	return tabCtx, func() {
		closeTab()
		browserCancel()
		allocCancel()
	}, m
}

// openerTargets counts the pages the renderer opened. A tab the relay creates
// has no opener, thus anything counted here escaped the rule.
func openerTargets(t *testing.T, tabCtx context.Context) int {
	t.Helper()
	c := chromedp.FromContext(tabCtx)
	infos, err := target.GetTargets().Do(cdp.WithExecutor(tabCtx, c.Browser))
	if err != nil {
		t.Fatalf("Target.getTargets: %v", err)
	}
	n := 0
	for _, info := range infos {
		if info.Type == "page" && info.OpenerID != "" {
			n++
		}
	}
	return n
}

// H-1: Fetch.enable is per CDP session. A window.open popup is a target of its
// own, thus its document request reached neither the paused list nor the
// response list, and one line of page JavaScript walked past the whole guard.
// The proof is the request the test server never receives.
func TestNavGuardE2EBlocksAWindowThePageOpens(t *testing.T) {
	var hitsMu sync.Mutex
	hits := map[string]int{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitsMu.Lock()
		hits[r.URL.Path]++
		hitsMu.Unlock()
		switch r.URL.Path {
		case "/popup":
			fmt.Fprint(w, `<html><body>popup</body></html>`)
		case "/asset.png":
			w.Header().Set("Content-Type", "image/png")
		case "/frame", "/next":
			fmt.Fprint(w, `<html><head><title>next</title></head><body>frame</body></html>`)
		default:
			fmt.Fprintf(w, `<html><head><title>guarded ok</title></head><body>
				<iframe src="%[1]s/frame"></iframe><img src="%[1]s/asset.png">
				<script>
					window.__popup = window.open('%[1]s/popup', '_blank');
					window.__metadata = window.open('http://169.254.169.254/latest/meta-data/', '_blank');
					window.__ran = true;
				</script></body></html>`, "http://"+r.Host)
		}
	}))
	defer srv.Close()

	tabCtx, closeTab, m := e2eProductionTab(t)
	defer closeTab()

	g, err := m.installNavGuard(tabCtx, closeTab)
	if err != nil {
		t.Fatalf("installNavGuard: %v", err)
	}

	navCtx, navCancel := context.WithTimeout(tabCtx, 30*time.Second)
	defer navCancel()

	var title string
	var ran, popupBlocked, metadataBlocked bool
	if err := chromedp.Run(navCtx,
		chromedp.Navigate(srv.URL),
		chromedp.Title(&title),
		chromedp.Evaluate(`window.__ran === true`, &ran),
		chromedp.Evaluate(`window.__popup === null`, &popupBlocked),
		chromedp.Evaluate(`window.__metadata === null`, &metadataBlocked),
	); err != nil {
		t.Fatalf("the guarded page did not load: %v", err)
	}
	// A window that did open would fetch its document straight after.
	time.Sleep(2 * time.Second)

	if title != "guarded ok" {
		t.Fatalf("title = %q, want %q: the window rule broke a normal page", title, "guarded ok")
	}
	if !ran {
		t.Fatal("the page script stopped at window.open")
	}
	if !popupBlocked {
		t.Error("window.open returned a window")
	}
	if !metadataBlocked {
		t.Error("window.open on the metadata address returned a window")
	}

	// Foundry moves between /join and /game in the same tab. The window rule
	// must leave that alone.
	var nextTitle string
	if err := chromedp.Run(navCtx, chromedp.Navigate(srv.URL+"/next"), chromedp.Title(&nextTitle)); err != nil {
		t.Fatalf("a normal same-tab navigation stopped working: %v", err)
	}
	if nextTitle != "next" {
		t.Errorf("title after a same-tab navigation = %q, want %q", nextTitle, "next")
	}

	hitsMu.Lock()
	defer hitsMu.Unlock()
	if hits["/popup"] != 0 {
		t.Errorf("the server answered %d request(s) for the popup document: a window escaped the guard", hits["/popup"])
	}
	// The same run must show the page itself still loads everything else.
	for _, p := range []string{"/", "/frame", "/asset.png"} {
		if hits[p] == 0 {
			t.Errorf("the guarded page did not fetch %s", p)
		}
	}
	if n := openerTargets(t, tabCtx); n != 0 {
		t.Errorf("%d page target(s) with an opener exist, want 0", n)
	}
	if v := g.Violation(); v != "" {
		t.Fatalf("violation on a page that loads normally: %s", v)
	}
}
