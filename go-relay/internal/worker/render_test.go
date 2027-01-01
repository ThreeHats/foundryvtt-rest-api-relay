package worker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/chromedp/chromedp"
)

// The opt-in test uses a loopback page and a real Chromium. No Foundry
// installation, credentials or outside network are required.
//
// HEADLESS_TEST_CHROME=/path/to/chromium go test ./internal/worker -run TestHeadlessRenderProfile -count=1
func TestHeadlessRenderProfile(t *testing.T) {
	executable := os.Getenv("HEADLESS_TEST_CHROME")
	if executable == "" {
		t.Skip("set HEADLESS_TEST_CHROME to a local Chromium executable")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, renderFixture)
	}))
	defer server.Close()
	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.ExecPath(executable))
	alloc, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()
	for _, mode := range []string{"continuous", "ondemand"} {
		t.Run(mode, func(t *testing.T) {
			tab, cancel := chromedp.NewContext(alloc)
			defer cancel()
			ctx, stop := context.WithTimeout(tab, 30*time.Second)
			defer stop()
			mgr := NewHeadlessManager(nil, nil, &config.Config{HeadlessRenderMode: mode})
			defer mgr.Shutdown()
			if err := mgr.installPageScripts(ctx); err != nil {
				t.Fatal(err)
			}
			for _, path := range []string{"/join", "/prefix/game", "/game?test=1"} {
				var status string
				if err := chromedp.Run(ctx, chromedp.Navigate(server.URL+path),
					chromedp.WaitReady("body", chromedp.ByQuery),
					chromedp.Evaluate("testScene()", &status)); err != nil {
					t.Fatal(err)
				}
				want := "0,60,0,60,0,1"
				if mode == "ondemand" && path != "/join" {
					want = "1,10,1,10,0,1"
				}
				if status != want {
					t.Errorf("%s: got %s, want %s", path, status, want)
				}
			}
		})
	}
}

const renderFixture = `<!doctype html><html><head><script>
const scene = () => {
  const app = {
    draws: 0, render() { this.draws++; },
    ticker: {maxFPS: 60, removed: 0, remove(fn,owner) {
      if (fn === app.render && owner === app) this.removed++;
    }}
  };
  return {ready:true,app};
};
window.canvas=scene();
let ready;
window.Hooks={on(name,callback){ if(name==="canvasReady") ready=callback; }};
window.PIXI={Ticker:{}};
window.testScene=()=>{
  const first=canvas.app, next=scene(), shared=scene();
  PIXI.Ticker.shared=shared.app.ticker;
  ready?.(next);
  ready?.(shared);
  first.render();
  return [first.ticker.removed,first.ticker.maxFPS,next.app.ticker.removed,
    next.app.ticker.maxFPS,shared.app.ticker.removed,first.draws].join(",");
};
</script></head><body></body></html>`
