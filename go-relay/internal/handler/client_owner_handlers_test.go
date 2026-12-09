package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// lateConnectCtx runs connect one time when a handler reads the request
// context after setAudit wrote the audit action. In the sheet and the scene
// image handler that read comes after ResolveClientID and before the lookup
// of the connected client.
type lateConnectCtx struct {
	context.Context
	connect func()
	done    bool
}

func (c *lateConnectCtx) Value(key any) any {
	v := c.Context.Value(key)
	if key == helpers.RequestContextKey && !c.done {
		if rc, ok := v.(*helpers.RequestContext); ok && rc.AuditAction != "" {
			c.done = true
			c.connect()
		}
	}
	return v
}

// TestSheetAndSceneImageRefuseAWorldOfADifferentAccount: the key can use the
// client ID, and no world has that ID when ResolveClientID runs. Then a world
// of a different account connects with that ID. The handler must answer 403
// and must send that world no request.
func TestSheetAndSceneImageRefuseAWorldOfADifferentAccount(t *testing.T) {
	cases := []struct {
		name, clientID, path string
		handler              func(*ws.ClientManager, *ws.PendingRequests) http.HandlerFunc
	}{
		{"sheet", "late-sheet-world", "/sheet?uuid=Actor.abc&clientId=late-sheet-world", sheetHandler},
		{"scene image", "late-scene-world", "/scene/image?sceneId=s1&clientId=late-scene-world", sceneImageHandler},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mgr := ws.NewClientManager(nil, "test-instance")
			pending := ws.NewPendingRequests()
			rig := newWSRig(t, mgr)

			// The foreign world answers each request. Thus a handler with no
			// owner check ends at once with the answer of that world.
			var captured chan map[string]any
			r := withReqCtx(httptest.NewRequest(http.MethodGet, c.path, nil), scopedTestCtx("master1", c.clientID))
			r = r.WithContext(&lateConnectCtx{Context: r.Context(), connect: func() {
				captured = autoRespond(pending, rig.connect(t, c.clientID, "master2"))
			}})

			w := httptest.NewRecorder()
			c.handler(mgr, pending)(w, r)

			if captured == nil {
				t.Fatalf("the foreign world did not connect in the handler: status %d (body=%s)", w.Code, w.Body.String())
			}
			if w.Code != http.StatusForbidden {
				t.Errorf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
			}
			select {
			case m := <-captured:
				t.Errorf("the world of a different account got a request: %v", m)
			default:
			}
		})
	}
}
