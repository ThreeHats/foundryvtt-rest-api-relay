package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// autoRespond answers every forwarded payload and reports what the relay sent.
// It stands for the Foundry module.
func autoRespond(pending *ws.PendingRequests, world *testFoundry) chan map[string]any {
	captured := make(chan map[string]any, 4)
	go func() {
		for m := range world.msgs {
			captured <- m
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}
	}()
	return captured
}

// forwarded runs the handler and gives the payload that reached the world.
func forwarded(t *testing.T, handler http.HandlerFunc, r *http.Request, captured chan map[string]any) map[string]any {
	t.Helper()
	w := httptest.NewRecorder()
	handler(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	select {
	case m := <-captured:
		return m
	case <-time.After(2 * time.Second):
		t.Fatal("no payload forwarded to the world")
		return nil
	}
}

// TestSheetHandlerUserBinding: GET /sheet renders a sheet at the permission
// level of the userId it forwards, and the module runs a payload with no
// userId as GM. A key bound to a Foundry user must therefore stamp that user,
// whatever the caller sends.
func TestSheetHandlerUserBinding(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "sheet-bind-world", "master1")
	captured := autoRespond(pending, world)
	handler := sheetHandler(mgr, pending)

	newReq := func(rc *helpers.RequestContext, query string) *http.Request {
		return withReqCtx(httptest.NewRequest(http.MethodGet,
			"/sheet?uuid=Actor.abc&clientId=sheet-bind-world"+query, nil), rc)
	}

	t.Run("a bound key overrides the caller userId", func(t *testing.T) {
		rc := scopedTestCtx("master1", "sheet-bind-world")
		rc.ScopedKey.ScopedUserID = "player-user"
		m := forwarded(t, handler, newReq(rc, "&userId=gm-user"), captured)
		if m["userId"] != "player-user" {
			t.Fatalf("forwarded userId = %v, want player-user", m["userId"])
		}
	})

	t.Run("a bound key applies when the caller omits userId", func(t *testing.T) {
		rc := scopedTestCtx("master1", "sheet-bind-world")
		rc.ScopedKey.ScopedUserID = "player-user"
		m := forwarded(t, handler, newReq(rc, ""), captured)
		if m["userId"] != "player-user" {
			t.Fatalf("forwarded userId = %v, want player-user: an absent userId reads the sheet as GM", m["userId"])
		}
	})

	t.Run("a per-client binding uses the entry of this client", func(t *testing.T) {
		rc := scopedTestCtx("master1", "sheet-bind-world")
		rc.ScopedKey.ScopedUserIDs = map[string]string{"sheet-bind-world": "player-two"}
		m := forwarded(t, handler, newReq(rc, "&userId=gm-user"), captured)
		if m["userId"] != "player-two" {
			t.Fatalf("forwarded userId = %v, want player-two", m["userId"])
		}
	})

	t.Run("an unbound key keeps the caller value", func(t *testing.T) {
		rc := scopedTestCtx("master1", "sheet-bind-world")
		m := forwarded(t, handler, newReq(rc, "&userId=gm-user"), captured)
		if m["userId"] != "gm-user" {
			t.Fatalf("forwarded userId = %v, want gm-user", m["userId"])
		}
	})

	// As in 3.x: the key has no binding on this world.
	t.Run("a per-client map with no entry for this client sends no userId", func(t *testing.T) {
		rc := scopedTestCtx("master1", "sheet-bind-world")
		rc.ScopedKey.ScopedUserIDs = map[string]string{"another-world": "player-two"}
		m := forwarded(t, handler, newReq(rc, ""), captured)
		if uid, _ := m["userId"].(string); uid != "" {
			t.Fatalf("forwarded userId = %q, want none", uid)
		}
	})
}

// TestUploadHandlerUserBinding: POST /upload writes into the Foundry file
// system. A bound key must write as its user, and not as GM.
func TestUploadHandlerUserBinding(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "upload-bind-world", "master1")
	captured := autoRespond(pending, world)
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 500})

	newReq := func(rc *helpers.RequestContext, body string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/upload?clientId=upload-bind-world",
			strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		return withReqCtx(r, rc)
	}
	const plainBody = `{"path":"uploads","filename":"t.txt","fileData":"aGk="}`

	t.Run("a bound key stamps its user", func(t *testing.T) {
		rc := scopedTestCtx("master1", "upload-bind-world")
		rc.ScopedKey.ScopedUserID = "player-user"
		m := forwarded(t, handler, newReq(rc, plainBody), captured)
		if m["userId"] != "player-user" {
			t.Fatalf("forwarded userId = %v, want player-user: an absent userId uploads as GM", m["userId"])
		}
	})

	t.Run("a bound key overrides the caller userId", func(t *testing.T) {
		rc := scopedTestCtx("master1", "upload-bind-world")
		rc.ScopedKey.ScopedUserID = "player-user"
		body := `{"path":"uploads","filename":"t.txt","fileData":"aGk=","userId":"gm-user"}`
		m := forwarded(t, handler, newReq(rc, body), captured)
		if m["userId"] != "player-user" {
			t.Fatalf("forwarded userId = %v, want player-user", m["userId"])
		}
	})

	t.Run("an unbound key keeps the caller value", func(t *testing.T) {
		rc := scopedTestCtx("master1", "upload-bind-world")
		body := `{"path":"uploads","filename":"t.txt","fileData":"aGk=","userId":"gm-user"}`
		m := forwarded(t, handler, newReq(rc, body), captured)
		if m["userId"] != "gm-user" {
			t.Fatalf("forwarded userId = %v, want gm-user", m["userId"])
		}
	})

	// As in 3.x: the key has no binding on this world.
	t.Run("a per-client map with no entry for this client sends no userId", func(t *testing.T) {
		rc := scopedTestCtx("master1", "upload-bind-world")
		rc.ScopedKey.ScopedUserIDs = map[string]string{"another-world": "player-two"}
		m := forwarded(t, handler, newReq(rc, plainBody), captured)
		if uid, _ := m["userId"].(string); uid != "" {
			t.Fatalf("forwarded userId = %q, want none", uid)
		}
	})
}
