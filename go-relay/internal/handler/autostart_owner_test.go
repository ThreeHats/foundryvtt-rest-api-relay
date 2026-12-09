package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// autoStartConnects sets an auto-start hook that connects clientID for
// ownerKey and gives the ID back, whatever account calls it. A real launch
// queue must not do that for a different account. The routes must stay safe
// when it does, because the world of a different account can also connect by
// itself between the owner check and the send.
func autoStartConnects(t *testing.T, rig *wsRig, clientID, ownerKey string) <-chan *testFoundry {
	t.Helper()
	saved := helpers.AutoStartFunc
	t.Cleanup(func() { helpers.AutoStartFunc = saved })
	started := make(chan *testFoundry, 1)
	helpers.AutoStartFunc = func(_ *helpers.RequestContext, target string) string {
		if target != clientID {
			return ""
		}
		started <- rig.connect(t, clientID, ownerKey)
		return clientID
	}
	return started
}

func unrestrictedCtx(masterKey string) *helpers.RequestContext {
	return &helpers.RequestContext{
		MasterAPIKey: masterKey,
		ScopedKey:    &helpers.ScopedKeyInfo{KeyPrefix: "testpref", Scopes: []string{"*"}},
	}
}

// TestRouteRefusesAutoStartedClientOfAnotherAccount: the client ID check of
// ResolveClientID passes an offline client. When the auto-start then gives a
// client of a different account, the request must not go to that world.
func TestRouteRefusesAutoStartedClientOfAnotherAccount(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	const worldID = "autostart-world-of-a"
	started := autoStartConnects(t, rig, worldID, "acct-a")

	handler := helpers.CreateAPIRoute(mgr, pending, helpers.APIRouteConfig{
		Type:           "world-info",
		OptionalParams: []helpers.ParamDef{clientIDParam()},
		Timeout:        500 * time.Millisecond,
	})
	r := httptest.NewRequest(http.MethodGet, "/world-info?clientId="+worldID, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(r, unrestrictedCtx("acct-b")))

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
	}
	world := <-started
	select {
	case m := <-world.msgs:
		t.Fatalf("the request of account B reached the world of account A: %v", m)
	case <-time.After(200 * time.Millisecond):
	}
}

// TestRouteUsesAutoStartedClientOfOwnAccount: the normal flow. The owner of the
// offline world sends a request, the world starts, and the request reaches it.
func TestRouteUsesAutoStartedClientOfOwnAccount(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	const worldID = "autostart-own-world"
	started := autoStartConnects(t, rig, worldID, "acct-a")

	handler := helpers.CreateAPIRoute(mgr, pending, helpers.APIRouteConfig{
		Type:           "world-info",
		OptionalParams: []helpers.ParamDef{clientIDParam()},
	})
	go func() {
		world := <-started
		for m := range world.msgs {
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}
	}()

	r := httptest.NewRequest(http.MethodGet, "/world-info?clientId="+worldID, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(r, unrestrictedCtx("acct-a")))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
}

// TestSSERefusesAutoStartedClientOfAnotherAccount: the event stream of a world
// must not open for a different account after an auto-start.
func TestSSERefusesAutoStartedClientOfAnotherAccount(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	sseMgr := helpers.NewSSEManager()
	const worldID = "autostart-sse-world-of-a"
	autoStartConnects(t, rig, worldID, "acct-a")

	r := httptest.NewRequest(http.MethodGet, "/rolls/subscribe?clientId="+worldID, nil)
	w := httptest.NewRecorder()
	sseSubscribeHandler(w, withReqCtx(r, unrestrictedCtx("acct-b")), mgr, sseMgr, "roll", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
	}
}
