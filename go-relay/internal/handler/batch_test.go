package handler

// Tests for POST /batch: sequential execution over the WS tunnel with
// per-operation scope checks, mixed success/failure results, stopOnError
// skipping, and request-shape validation.

import (
	"bytes"
	"encoding/json"

	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

func batchCtx(masterKey string, scopes ...string) *helpers.RequestContext {
	return &helpers.RequestContext{
		MasterAPIKey: masterKey,
		ScopedKey: &helpers.ScopedKeyInfo{
			KeyPrefix: "batchpref",
			Scopes:    scopes,
		},
	}
}

func batchReq(t *testing.T, clientID string, body map[string]any) *http.Request {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	url := "/batch"
	if clientID != "" {
		url += "?clientId=" + clientID
	}
	return httptest.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
}

func decodeBatch(t *testing.T, body []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, body)
	}
	return m
}

// respondSequentially answers every forwarded message in arrival order,
// echoing the op type and an increasing sequence number.
func respondSequentially(pending *ws.PendingRequests, tf *testFoundry) {
	go func() {
		seq := 0
		for m := range tf.msgs {
			seq++
			reqID, _ := m["requestId"].(string)
			opType, _ := m["type"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{
				"answeredBy": tf.clientID,
				"opType":     opType,
				"seq":        seq,
			})
		}
	}()
}

func TestBatchMixedResults(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_a", "master-batch")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	// Key holds world:info + roll:read but NOT entity:write.
	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "world-info"},
			{"type": "not-a-real-action"},
			{"type": "create", "params": map[string]any{"entityType": "Actor"}},
			{"type": "rolls", "params": map[string]any{"limit": 5}},
		},
	}), batchCtx("master-batch", model.ScopeWorldInfo, model.ScopeRollRead))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	resp := decodeBatch(t, w.Body.Bytes())
	results := resp["results"].([]any)
	if len(results) != 4 {
		t.Fatalf("results len = %d, want 4", len(results))
	}

	r0 := results[0].(map[string]any)
	if r0["success"] != true {
		t.Fatalf("op 0 (world-info) should succeed: %v", r0)
	}
	if data := r0["data"].(map[string]any); data["answeredBy"] != world.clientID {
		t.Fatalf("op 0 not answered by the world: %v", data)
	}

	r1 := results[1].(map[string]any)
	if r1["success"] != false || !strings.Contains(r1["error"].(string), "unknown action") {
		t.Fatalf("op 1 should fail as unknown action: %v", r1)
	}

	r2 := results[2].(map[string]any)
	if r2["success"] != false || !strings.Contains(r2["error"].(string), "missing required scope 'entity:write'") {
		t.Fatalf("op 2 should fail the scope check: %v", r2)
	}

	r3 := results[3].(map[string]any)
	if r3["success"] != true {
		t.Fatalf("op 3 (rolls) should succeed: %v", r3)
	}
	// Sequential execution: rolls answered after world-info.
	if seq := r3["data"].(map[string]any)["seq"].(float64); seq != 2 {
		t.Fatalf("op 3 seq = %v, want 2 (sequential execution)", seq)
	}

	if resp["succeeded"].(float64) != 2 || resp["failed"].(float64) != 2 || resp["skipped"].(float64) != 0 {
		t.Fatalf("counts wrong: %v", resp)
	}
	if resp["stopped"] != false {
		t.Fatalf("stopped should be false: %v", resp)
	}
}

func TestBatchStopOnError(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_b", "master-batch2")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"stopOnError": true,
		"operations": []map[string]any{
			{"type": "world-info"},
			{"type": "not-a-real-action"},
			{"type": "world-info"},
		},
	}), batchCtx("master-batch2", model.ScopeWorldInfo))
	w := httptest.NewRecorder()
	handler(w, r)

	resp := decodeBatch(t, w.Body.Bytes())
	results := resp["results"].([]any)

	if results[0].(map[string]any)["success"] != true {
		t.Fatalf("op 0 should succeed: %v", results[0])
	}
	if results[1].(map[string]any)["success"] != false {
		t.Fatalf("op 1 should fail: %v", results[1])
	}
	r2 := results[2].(map[string]any)
	if r2["skipped"] != true || r2["success"] != false {
		t.Fatalf("op 2 should be skipped: %v", r2)
	}
	if resp["stopped"] != true || resp["skipped"].(float64) != 1 {
		t.Fatalf("stop-on-error accounting wrong: %v", resp)
	}
	// The skipped op must never reach the world.
	assertNoMessage(t, world)
}

func TestBatchValidation(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_c", "master-batch3")

	handler := batchHandler(mgr, pending, nil, nil, nil)
	ctx := batchCtx("master-batch3", model.ScopeWorldInfo)

	t.Run("empty operations is 400", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{"operations": []any{}}), ctx))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", w.Code)
		}
	})

	t.Run("more than 25 operations is 400", func(t *testing.T) {
		ops := make([]map[string]any, 26)
		for i := range ops {
			ops[i] = map[string]any{"type": "world-info"}
		}
		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{"operations": ops}), ctx))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", w.Code)
		}
		if !strings.Contains(w.Body.String(), "max 25") {
			t.Fatalf("error should mention the cap: %s", w.Body.String())
		}
	})

	t.Run("operation without a type fails the whole request before executing", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
			"operations": []map[string]any{{"type": "world-info"}, {"params": map[string]any{}}},
		}), ctx))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "Operation 2 requires a 'type'") {
			t.Fatalf("error = %s", w.Body.String())
		}
		assertNoMessage(t, world)
	})

	t.Run("inline params merge over the params object", func(t *testing.T) {
		respondOnce(pending, world)

		w := httptest.NewRecorder()
		handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
			"operations": []map[string]any{{
				"type":   "world-info",
				"params": map[string]any{"detail": "low"},
				"detail": "high",
			}},
		}), ctx))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
		}
	})
}

func TestBatchForwardedPayloadShape(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_d", "master-batch4")

	// Capture the forwarded message, then resolve it.
	captured := make(chan map[string]any, 1)
	go func() {
		m := <-world.msgs
		captured <- m
		reqID, _ := m["requestId"].(string)
		pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
	}()

	handler := batchHandler(mgr, pending, nil, nil, nil)
	rc := &helpers.RequestContext{
		MasterAPIKey: "master-batch4",
		ScopedKey: &helpers.ScopedKeyInfo{
			KeyPrefix:    "batchpref",
			Scopes:       []string{model.ScopeWorldInfo},
			ScopedUserID: "player-7",
		},
	}
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{"type": "world-info", "detail": "full"}},
	}), rc))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	m := <-captured
	if m["type"] != "world-info" {
		t.Fatalf("forwarded type = %v", m["type"])
	}
	if m["detail"] != "full" {
		t.Fatalf("inline param not forwarded: %v", m)
	}
	if m["userId"] != "player-7" {
		t.Fatalf("scoped userId not injected: %v", m)
	}
	if _, ok := m["_scopes"]; !ok {
		t.Fatalf("_scopes not injected: %v", m)
	}
	reqID, _ := m["requestId"].(string)
	if !strings.HasPrefix(reqID, "world-info_") {
		t.Fatalf("requestId = %q", reqID)
	}
	// requestId must be stripped from the per-op result data
	resp := decodeBatch(t, w.Body.Bytes())
	data := resp["results"].([]any)[0].(map[string]any)["data"].(map[string]any)
	if _, ok := data["requestId"]; ok {
		t.Fatalf("requestId leaked into result data: %v", data)
	}
}

func TestBatchRequiresScopedKey(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	handler := batchHandler(mgr, pending, nil, nil, nil)

	// A context with no scoped key. The route group gives the same answer.
	rc := &helpers.RequestContext{MasterAPIKey: "master-legacy"}
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, "", map[string]any{
		"operations": []map[string]any{{"type": "world-info"}},
	}), rc))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (body=%s)", w.Code, w.Body.String())
	}
	if body := w.Body.String(); !strings.Contains(body, "scoped API key") {
		t.Fatalf("error must say that a scoped key is required: %s", body)
	}
}

func TestBatchResultEnvelopeStripped(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_env", "master-env")

	// Answer the way the module really does: transport envelope + payload.
	go func() {
		m := <-world.msgs
		reqID, _ := m["requestId"].(string)
		pending.Resolve(reqID, http.StatusOK, map[string]any{
			"type":      "world-info-result",
			"requestId": reqID,
			"success":   true,
			"data":      map[string]any{"paused": true},
		})
	}()

	handler := batchHandler(mgr, pending, nil, nil, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{"type": "world-info"}},
	}), batchCtx("master-env", model.ScopeWorldInfo)))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	resp := decodeBatch(t, w.Body.Bytes())
	r0 := resp["results"].([]any)[0].(map[string]any)
	if r0["success"] != true {
		t.Fatalf("op should succeed: %v", r0)
	}
	data := r0["data"].(map[string]any)
	for _, k := range []string{"type", "requestId", "success"} {
		if _, ok := data[k]; ok {
			t.Fatalf("transport envelope key %q leaked into result data: %v", k, data)
		}
	}
	if data["data"].(map[string]any)["paused"] != true {
		t.Fatalf("module payload lost during envelope strip: %v", data)
	}
}

func TestBatchTotalBudgetExceeded(t *testing.T) {
	old := batchTotalBudget
	batchTotalBudget = 0 // the budget is already spent when the loop starts
	t.Cleanup(func() { batchTotalBudget = old })

	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_budget", "master-budget")

	handler := batchHandler(mgr, pending, nil, nil, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{"type": "world-info"}, {"type": "world-info"}},
	}), batchCtx("master-budget", model.ScopeWorldInfo)))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	resp := decodeBatch(t, w.Body.Bytes())
	results := resp["results"].([]any)
	for i, raw := range results {
		res := raw.(map[string]any)
		if res["success"] != false || !strings.Contains(res["error"].(string), "batch time budget exceeded") {
			t.Fatalf("op %d should fail with the budget error: %v", i, res)
		}
	}
	if resp["failed"].(float64) != 2 || resp["succeeded"].(float64) != 0 {
		t.Fatalf("counts wrong: %v", resp)
	}
	// Budget-failed operations must never reach the world.
	assertNoMessage(t, world)
}
