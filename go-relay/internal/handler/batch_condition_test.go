package handler

// Handler-level tests for batch conditional execution: skip/run decisions,
// request validation, and the condition object never reaching the module.
// The grammar itself (path lookup, operators, validation) is tested in
// internal/condition.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// respondWithData answers every forwarded message with a fixed data payload.
func respondWithData(pending *ws.PendingRequests, tf *testFoundry, data map[string]any) {
	go func() {
		for m := range tf.msgs {
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, data)
		}
	}()
}

func TestBatchConditionSkipsAndRuns(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_cond_a", "master-cond")
	respondWithData(pending, world, map[string]any{
		"data": map[string]any{"hp": map[string]any{"value": float64(0)}},
	})

	handler := batchHandler(mgr, pending, nil, nil, nil)

	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "world-info"},
			// hp is 0 → lte 0 is true → runs
			{"type": "world-info", "condition": map[string]any{"path": "data.hp.value", "op": "lte", "value": 0}},
			// hp is 0 → gt 10 is false → skipped
			{"type": "world-info", "condition": map[string]any{"path": "data.hp.value", "op": "gt", "value": 10}},
			// previous op was condition-skipped → nil prev data → eq is false → skipped
			{"type": "world-info", "condition": map[string]any{"path": "data.hp.value", "op": "eq", "value": 0}},
		},
	}), batchCtx("master-cond", model.ScopeWorldInfo))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	resp := decodeBatch(t, w.Body.Bytes())
	results := resp["results"].([]any)

	r1 := results[1].(map[string]any)
	if r1["success"] != true || r1["conditionMet"] != true {
		t.Fatalf("op 1 should run with conditionMet=true: %v", r1)
	}
	r2 := results[2].(map[string]any)
	if r2["skipped"] != true || r2["conditionMet"] != false {
		t.Fatalf("op 2 should be condition-skipped: %v", r2)
	}
	if !strings.Contains(r2["error"].(string), "condition not met") {
		t.Fatalf("op 2 error should say condition not met: %v", r2)
	}
	r3 := results[3].(map[string]any)
	if r3["skipped"] != true || r3["conditionMet"] != false {
		t.Fatalf("op 3 (after a skipped op) should be condition-skipped: %v", r3)
	}

	if resp["succeeded"].(float64) != 2 || resp["failed"].(float64) != 0 || resp["skipped"].(float64) != 2 {
		t.Fatalf("counts wrong: %v", resp)
	}
	// Condition skips are not failures and never trip stopOnError accounting.
	if resp["stopped"] != false {
		t.Fatalf("condition skip must not set stopped: %v", resp)
	}
}

func TestBatchConditionValidationErrors(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_cond_b", "master-cond2")

	handler := batchHandler(mgr, pending, nil, nil, nil)
	ctx := batchCtx("master-cond2", model.ScopeWorldInfo)

	t.Run("condition on first op is 400", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
			"operations": []map[string]any{
				{"type": "world-info", "condition": map[string]any{"path": "a", "op": "exists"}},
			},
		}), ctx))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "no previous operation") {
			t.Fatalf("error = %s", w.Body.String())
		}
		assertNoMessage(t, world)
	})

	t.Run("bad condition op is 400 before anything executes", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
			"operations": []map[string]any{
				{"type": "world-info"},
				{"type": "world-info", "condition": map[string]any{"path": "a", "op": "matches", "value": 1}},
			},
		}), ctx))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "unknown op") {
			t.Fatalf("error = %s", w.Body.String())
		}
		assertNoMessage(t, world)
	})

	t.Run("condition must be an object", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
			"operations": []map[string]any{
				{"type": "world-info"},
				{"type": "world-info", "condition": "hp <= 0"},
			},
		}), ctx))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
		}
		assertNoMessage(t, world)
	})
}

func TestBatchConditionNotForwardedToModule(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_cond_c", "master-cond3")

	captured := make(chan map[string]any, 2)
	go func() {
		for m := range world.msgs {
			captured <- m
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}
	}()

	handler := batchHandler(mgr, pending, nil, nil, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "world-info"},
			{"type": "world-info", "condition": map[string]any{"path": "ok", "op": "eq", "value": true}},
		},
	}), batchCtx("master-cond3", model.ScopeWorldInfo)))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	<-captured
	m := <-captured
	if _, ok := m["condition"]; ok {
		t.Fatalf("condition leaked into the forwarded payload: %v", m)
	}
}
