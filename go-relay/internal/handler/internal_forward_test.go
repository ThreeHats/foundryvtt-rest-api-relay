package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

func forwardAction(t *testing.T, h http.HandlerFunc, token, body string) map[string]any {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/internal/forward-action", strings.NewReader(body))
	r.Header.Set(InternalForwardAuthHeader, token)
	w := httptest.NewRecorder()
	h(w, r)
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, w.Body.String())
	}
	return out
}

// TestInternalForwardChecksTargetAccount: the peer that holds the target is
// the only instance that can see which account its socket belongs to. It must
// refuse a forward for a source of a different account, and a forward that
// names no account.
func TestInternalForwardChecksTargetAccount(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "forward-world-of-b", "acct-b")
	const token = "peer-secret"
	h := InternalForwardActionHandler(mgr, pending, token)

	for name, sourceAccount := range map[string]string{
		"a different account": `,"sourceAccount":"acct-a"`,
		"no account":          ``,
	} {
		t.Run(name, func(t *testing.T) {
			out := forwardAction(t, h, token,
				`{"targetClientId":"forward-world-of-b","action":"execute-js","payload":{"script":"return 1"}`+sourceAccount+`}`)
			if out["success"] != false {
				t.Fatalf("success = %v, want false (%v)", out["success"], out)
			}
			select {
			case m := <-world.msgs:
				t.Fatalf("the forward reached the world of a different account: %v", m)
			case <-time.After(200 * time.Millisecond):
			}
		})
	}

	t.Run("the same account", func(t *testing.T) {
		go func() {
			m := <-world.msgs
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}()
		out := forwardAction(t, h, token,
			`{"targetClientId":"forward-world-of-b","action":"get","payload":{"uuid":"Actor.a"},"sourceAccount":"acct-b"}`)
		if out["success"] != true {
			t.Fatalf("success = %v, want true (%v)", out["success"], out)
		}
	})
}

// TestInternalForwardRefusesACallerWithoutTheToken: the route is on the public
// router, thus the header check is the only gate. A caller without the token
// of this deployment must get 403 before the handler reads the body.
func TestInternalForwardRefusesACallerWithoutTheToken(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	token := InternalForwardToken("the-admin-jwt-secret")
	h := InternalForwardActionHandler(mgr, pending, token)

	call := func(setHeader bool, header string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/internal/forward-action",
			strings.NewReader(`{"targetClientId":"no-such-world","action":"get"}`))
		if setHeader {
			r.Header.Set(InternalForwardAuthHeader, header)
		}
		w := httptest.NewRecorder()
		h(w, r)
		return w
	}

	for name, w := range map[string]*httptest.ResponseRecorder{
		"no header":                     call(false, ""),
		"an empty header":               call(true, ""),
		"a wrong token":                 call(true, InternalForwardToken("a-different-secret")),
		"the secret, not its token":     call(true, "the-admin-jwt-secret"),
		"the token with one more digit": call(true, token+"0"),
	} {
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: status = %d, want 403 (body=%s)", name, w.Code, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "target") {
			t.Errorf("%s: the handler read the body: %s", name, w.Body.String())
		}
	}

	// The right token passes the gate and reaches the target lookup.
	w := call(true, token)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "target not connected") {
		t.Fatalf("the right token: status = %d, body = %s, want 200 and the target lookup answer", w.Code, w.Body.String())
	}
}

// TestInternalForwardRefusesTheTokenOfAnEmptySecret: anyone can compute the
// token of an empty secret, thus a relay with no secret must refuse it.
func TestInternalForwardRefusesTheTokenOfAnEmptySecret(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	for name, token := range map[string]string{
		"no token":                  "",
		"the token of empty secret": InternalForwardToken(""),
	} {
		h := InternalForwardActionHandler(mgr, ws.NewPendingRequests(), token)
		r := httptest.NewRequest(http.MethodPost, "/internal/forward-action",
			strings.NewReader(`{"targetClientId":"no-such-world","action":"get"}`))
		r.Header.Set(InternalForwardAuthHeader, token)
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: status = %d, want 403 (body=%s)", name, w.Code, w.Body.String())
		}
	}
}

// TestInternalForwardStopsWhenTheCallerLeaves: the sending instance gives up
// before this handler does. The handler must then free the pending entry.
func TestInternalForwardStopsWhenTheCallerLeaves(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "forward-world-slow", "acct-b")
	const token = "peer-secret"
	h := InternalForwardActionHandler(mgr, pending, token)

	ctx, cancel := context.WithCancel(context.Background())
	r := httptest.NewRequest(http.MethodPost, "/internal/forward-action", strings.NewReader(
		`{"targetClientId":"forward-world-slow","action":"get","payload":{"uuid":"Actor.a"},"sourceAccount":"acct-b"}`)).WithContext(ctx)
	r.Header.Set(InternalForwardAuthHeader, token)
	done := make(chan struct{})
	go func() {
		h(httptest.NewRecorder(), r)
		close(done)
	}()

	m := <-world.msgs
	reqID, _ := m["requestId"].(string)
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the handler still waits after the caller left")
	}
	if _, ok := pending.Load(reqID); ok {
		t.Fatal("the pending entry is still there after the caller left")
	}
}
