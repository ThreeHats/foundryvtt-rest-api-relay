package handler

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/gorilla/websocket"
)

// TestSceneImageMarksAnOffscreenRender: a module answer with offscreen: true
// gives the header X-Image-Offscreen. A normal render has no such header.
func TestSceneImageMarksAnOffscreenRender(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	ws.RegisterMessageHandlers(mgr, pending, nil, nil)
	rig := newWSRig(t, mgr)

	url := "ws" + strings.TrimPrefix(rig.srv.URL, "http") + "/?id=scene-world&key=master1"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	waitRegistered(t, mgr, "scene-world")

	png := "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes)
	handler := sceneImageHandler(mgr, pending)

	render := func(offscreen bool) *httptest.ResponseRecorder {
		t.Helper()
		// The fake module answers the next request as the module does: a flat
		// result with the image, its size and, for an offscreen render, the flag.
		go func() {
			var req map[string]any
			if err := conn.ReadJSON(&req); err != nil {
				return
			}
			result := map[string]any{
				"type": "scene-screenshot-result", "requestId": req["requestId"],
				"imageData": png, "mimeType": "image/png", "width": 64, "height": 32,
			}
			if offscreen {
				result["offscreen"] = true
				result["note"] = "Offscreen render"
			}
			// The rig runs no read loop, thus hand the answer to the dispatcher
			// that the read loop of the module socket calls.
			raw, _ := json.Marshal(result)
			mgr.HandleIncomingMessage("scene-world", result, raw)
		}()
		r := withReqCtx(httptest.NewRequest(http.MethodGet, "/scene/image?clientId=scene-world&sceneId=s1", nil),
			scopedTestCtx("master1", "scene-world"))
		w := httptest.NewRecorder()
		done := make(chan struct{})
		go func() { handler(w, r); close(done) }()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatal("the scene image request did not finish")
		}
		return w
	}

	w := render(true)
	if w.Code != http.StatusOK {
		t.Fatalf("offscreen render: status %d, body %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Image-Offscreen"); got != "true" {
		t.Errorf("offscreen render: X-Image-Offscreen = %q, want true", got)
	}
	if got := w.Header().Get("X-Image-Width"); got != "64" {
		t.Errorf("offscreen render: X-Image-Width = %q, want 64", got)
	}

	w = render(false)
	if w.Code != http.StatusOK {
		t.Fatalf("normal render: status %d, body %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Image-Offscreen"); got != "" {
		t.Errorf("normal render: X-Image-Offscreen = %q, want no header", got)
	}
}
