package handler

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestBatchRefusesBinaryActionsBeforeTheSend: a batch cannot return a file or
// an image, thus the module must not get the operation and do the work.
func TestBatchRefusesBinaryActionsBeforeTheSend(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_binary", "master-binary")

	routes := map[string]string{
		"download-file":    "GET /download",
		"sheet-screenshot": "GET /sheet",
		"scene-screenshot": "GET /scene/image",
	}
	ops := []map[string]any{}
	order := []string{}
	for action := range routes {
		ops = append(ops, map[string]any{"type": action, "path": "a.webm", "format": "base64"})
		order = append(order, action)
	}

	w := httptest.NewRecorder()
	batchHandler(mgr, pending, nil, nil, nil)(w, withReqCtx(
		batchReq(t, world.clientID, map[string]any{"operations": ops}),
		batchCtx("master-binary", model.AllScopes...)))

	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	for i, action := range order {
		res := results[i].(map[string]any)
		msg, _ := res["error"].(string)
		if res["success"] != false || !strings.Contains(msg, routes[action]) {
			t.Errorf("%s: want a refusal that names %s, got %v", action, routes[action], res)
		}
	}
	assertNoMessage(t, world)
}
