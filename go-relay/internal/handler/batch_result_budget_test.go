package handler

// Tests for the result budget of POST /batch: the sum of the module answers
// that one batch keeps has a limit.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// respondRawSized answers each forwarded message on the raw path that a real
// module answer takes. The answer carries the transport envelope and a `blob`
// string. sizes gives the blob length for each message in arrival order.
func respondRawSized(pending *ws.PendingRequests, tf *testFoundry, sizes ...int) {
	go func() {
		i := 0
		for m := range tf.msgs {
			size := 0
			if i < len(sizes) {
				size = sizes[i]
			}
			i++
			reqID, _ := m["requestId"].(string)
			opType, _ := m["type"].(string)
			raw, _ := json.Marshal(map[string]any{
				"type":      opType + "-result",
				"requestId": reqID,
				"success":   true,
				"blob":      strings.Repeat("x", size),
				"n":         i,
			})
			pending.ResolveRaw(reqID, http.StatusOK, raw)
		}
	}()
}

// shrinkBatchResultBudget sets the result budget for one test.
func shrinkBatchResultBudget(t *testing.T, n int64) {
	t.Helper()
	old := batchResultBudget
	batchResultBudget = n
	t.Cleanup(func() { batchResultBudget = old })
}

// TestBatchResultBudget proves that one batch cannot keep more result bytes
// than its budget. The operation whose answer does not fit fails, and a later
// small answer still fits.
func TestBatchResultBudget(t *testing.T) {
	const budget = 4096
	shrinkBatchResultBudget(t, budget)

	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_budget", "master-budget")
	// Answers 1 and 2 fit together. Answers 3 and 4 do not fit in the rest.
	// Answer 5 is small and fits.
	respondRawSized(pending, world, 1500, 1500, 1500, 3000, 10)

	handler := batchHandler(mgr, pending, nil, nil, nil)
	ops := make([]map[string]any, 5)
	for i := range ops {
		ops[i] = map[string]any{"type": "world-info"}
	}
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{"operations": ops}),
		batchCtx("master-budget", model.ScopeWorldInfo)))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	resp := decodeBatch(t, w.Body.Bytes())
	results := resp["results"].([]any)

	for _, i := range []int{0, 1, 4} {
		got := results[i].(map[string]any)
		if got["success"] != true {
			t.Fatalf("op %d fits the budget and must succeed: %v", i, got["error"])
		}
		data := got["data"].(map[string]any)
		if data["n"].(float64) != float64(i+1) {
			t.Fatalf("op %d data.n = %v, want %d", i, data["n"], i+1)
		}
		for _, envelope := range []string{"requestId", "type", "success"} {
			if _, present := data[envelope]; present {
				t.Fatalf("op %d data keeps the envelope key %q", i, envelope)
			}
		}
	}
	for _, i := range []int{2, 3} {
		got := results[i].(map[string]any)
		if got["success"] != false {
			t.Fatalf("op %d passes the budget and must fail", i)
		}
		if e, _ := got["error"].(string); !strings.Contains(e, "batch result budget exceeded") {
			t.Fatalf("op %d error = %q", i, e)
		}
		if _, present := got["data"]; present {
			t.Fatalf("op %d must carry no data", i)
		}
	}
	if resp["succeeded"].(float64) != 3 || resp["failed"].(float64) != 2 {
		t.Fatalf("counts wrong: succeeded=%v failed=%v", resp["succeeded"], resp["failed"])
	}

	// The bound on the memory kept: the response holds every kept result, thus
	// its size shows what the batch kept. Without the budget it holds 7,510
	// blob bytes.
	if got := w.Body.Len(); got > budget+1024 {
		t.Fatalf("response is %d bytes, want at most the %d-byte budget plus the result frames", got, budget)
	}
}

// TestBatchResultBudgetHonorsStopOnError proves that an answer over the budget
// is a failure as each other failure is: stopOnError skips the rest.
func TestBatchResultBudgetHonorsStopOnError(t *testing.T) {
	shrinkBatchResultBudget(t, 1024)

	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_budget_stop", "master-budget-stop")
	respondRawSized(pending, world, 2000, 10)

	handler := batchHandler(mgr, pending, nil, nil, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"stopOnError": true,
		"operations":  []map[string]any{{"type": "world-info"}, {"type": "world-info"}},
	}), batchCtx("master-budget-stop", model.ScopeWorldInfo)))

	resp := decodeBatch(t, w.Body.Bytes())
	results := resp["results"].([]any)
	if e, _ := results[0].(map[string]any)["error"].(string); !strings.Contains(e, "batch result budget exceeded") {
		t.Fatalf("op 0 error = %q", e)
	}
	if results[1].(map[string]any)["skipped"] != true || resp["stopped"] != true {
		t.Fatalf("op 1 must be skipped after the failure: %v", resp)
	}
	assertNoMessage(t, world)
}

// TestBatchConditionReadsAKeptResult proves that a condition still reads the
// data of the previous operation, which the relay keeps unparsed, and that an
// answer over the budget gives the condition no data.
func TestBatchConditionReadsAKeptResult(t *testing.T) {
	shrinkBatchResultBudget(t, 1024)

	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_budget_cond", "master-budget-cond")
	respondRawSized(pending, world, 10, 10, 2000)

	handler := batchHandler(mgr, pending, nil, nil, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "world-info"},
			{"type": "world-info", "condition": map[string]any{"path": "n", "op": "eq", "value": 1}},
			{"type": "world-info", "condition": map[string]any{"path": "blob", "op": "contains", "value": "xx"}},
			{"type": "world-info", "condition": map[string]any{"path": "n", "op": "exists"}},
		},
	}), batchCtx("master-budget-cond", model.ScopeWorldInfo)))

	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	for _, i := range []int{1, 2} {
		if got := results[i].(map[string]any); got["conditionMet"] != true {
			t.Fatalf("op %d condition must be met: %v", i, got)
		}
	}
	if e, _ := results[2].(map[string]any)["error"].(string); !strings.Contains(e, "batch result budget exceeded") {
		t.Fatalf("op 2 error = %q", e)
	}
	last := results[3].(map[string]any)
	if last["conditionMet"] != false || last["skipped"] != true {
		t.Fatalf("op 3 follows a failed operation, thus its condition must be false: %v", last)
	}
}

// TestBatchOperationShape pins the request checks that read each operation one
// time: the nested params, the inline params that win, and the refusals.
func TestBatchOperationShape(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_shape", "master-shape")
	handler := batchHandler(mgr, pending, nil, nil, nil)
	ctx := batchCtx("master-shape", model.ScopeWorldInfo)

	t.Run("params that is not an object is 400 and names params", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
			"operations": []map[string]any{{"type": "world-info", "params": "x"}},
		}), ctx))
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "'params' must be an object") {
			t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
		}
		assertNoMessage(t, world)
	})

	t.Run("inline keys win over params, and both reach the module", func(t *testing.T) {
		got := make(chan map[string]any, 1)
		go func() {
			m := <-world.msgs
			got <- m
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{})
		}()
		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
			"operations": []map[string]any{{
				"type":   "world-info",
				"params": map[string]any{"detail": "low", "nested": "kept"},
				"detail": "high",
			}},
		}), ctx))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
		}
		m := <-got
		if m["detail"] != "high" || m["nested"] != "kept" {
			t.Fatalf("forwarded payload = %v", m)
		}
		if _, present := m["params"]; present {
			t.Fatalf("the params object itself must not reach the module: %v", m)
		}
	})
}
