package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestBatchAcceptsTheOperationLimit: 25 operations is the limit, thus a batch
// of 25 must run. batch_test.go has the refusal of 26.
func TestBatchAcceptsTheOperationLimit(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_limit", "master-limit")
	respondSequentially(pending, world)

	ops := make([]map[string]any, 25)
	for i := range ops {
		ops[i] = map[string]any{"type": "world-info"}
	}
	w := httptest.NewRecorder()
	batchHandler(mgr, pending, nil, nil, nil)(w, withReqCtx(
		batchReq(t, world.clientID, map[string]any{"operations": ops}),
		batchCtx("master-limit", model.ScopeWorldInfo)))

	if w.Code != http.StatusOK {
		t.Fatalf("a batch of 25 operations: status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	results, _ := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	if len(results) != 25 {
		t.Fatalf("results = %d, want 25", len(results))
	}
	for i, r := range results {
		if entry, _ := r.(map[string]any); entry["success"] != true {
			t.Fatalf("operation %d of 25 failed: %v", i+1, r)
		}
	}
}

// TestBatchInlineParamWinsOverTheParamsObject reads the message that the
// module gets. The same name is in the params object and inline, and the
// inline value must be the one that the relay forwards.
func TestBatchInlineParamWinsOverTheParamsObject(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_merge", "master-merge")

	forwarded := make(chan map[string]any, 1)
	go func() {
		m, ok := <-world.msgs
		if !ok {
			return
		}
		forwarded <- m
		reqID, _ := m["requestId"].(string)
		pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
	}()

	w := httptest.NewRecorder()
	batchHandler(mgr, pending, nil, nil, nil)(w, withReqCtx(
		batchReq(t, world.clientID, map[string]any{
			"operations": []map[string]any{{
				"type":   "world-info",
				"params": map[string]any{"detail": "low", "onlyInParams": "kept"},
				"detail": "high",
			}},
		}),
		batchCtx("master-merge", model.ScopeWorldInfo)))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	m := <-forwarded
	if m["detail"] != "high" {
		t.Fatalf("forwarded detail = %v, want the inline value \"high\"", m["detail"])
	}
	if m["onlyInParams"] != "kept" {
		t.Fatalf("a value of the params object was lost: %v", m)
	}
}

// TestBatchAllowlistRefusalNamesTheEndpointPolicy: the refusal of an operation
// that is off the allowlist must come from the endpoint policy. A refusal for a
// different cause, for example a missing scope, must not pass as this one.
func TestBatchAllowlistRefusalNamesTheEndpointPolicy(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_allowlist_reason", "master-allow-reason")
	respondSequentially(pending, world)

	rc := batchCtx("master-allow-reason", model.ScopeWorldInfo, model.ScopeRollRead)
	rc.ScopedKey.EndpointAllowlist = []string{"/world-info"}

	w := httptest.NewRecorder()
	batchHandler(mgr, pending, nil, nil, nil)(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{"type": "world-info"}, {"type": "rolls"}},
	}), rc))

	results, _ := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	if len(results) != 2 {
		t.Fatalf("results = %v, want 2", results)
	}
	refused, _ := results[1].(map[string]any)
	if refused["success"] == true {
		t.Fatalf("rolls is off the allowlist and must be refused: %v", refused)
	}
	if msg, _ := refused["error"].(string); !strings.Contains(msg, deniedByEndpoint) {
		t.Fatalf("the refusal = %q, want the endpoint policy text %q", msg, deniedByEndpoint)
	}
}
