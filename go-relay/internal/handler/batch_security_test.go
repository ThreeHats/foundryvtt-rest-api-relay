package handler

// Security tests for POST /batch: the cross-account gate on a body-supplied
// clientId, the per-operation endpoint allowlist/denylist, the per-operation
// parameter policy, the fail-closed user binding, and the audit record.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// batchBodyReq builds a POST /batch request with no clientId in the query, so
// the handler must take it from the body.
func batchBodyReq(t *testing.T, body map[string]any) *http.Request {
	t.Helper()
	return batchReq(t, "", body)
}

// TestBatchBodyClientIDCannotCrossAccounts is the regression test for the
// cross-tenant IDOR. Account A's key names account B's world in the batch
// BODY, which the auth middleware never reads (it looks at the query string
// only). The request must be refused and B's world must receive nothing.
func TestBatchBodyClientIDCannotCrossAccounts(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	victim := rig.connect(t, "fvtt_victim_world", "master-victim")
	rig.connect(t, "fvtt_attacker_world", "master-attacker")

	handler := batchHandler(mgr, pending, nil, nil, nil)

	r := withReqCtx(batchBodyReq(t, map[string]any{
		"clientId": victim.clientID,
		"operations": []map[string]any{
			{"type": "world-info"},
		},
	}), batchCtx("master-attacker", model.ScopeWorldInfo))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
	}
	if e := errorField(t, w.Body.Bytes()); !strings.Contains(e, "not authorized for this client ID") {
		t.Fatalf("error = %q", e)
	}
	assertNoMessage(t, victim)
}

// TestBatchBodyClientIDReachesTheOwnAccount is the positive half: the same
// body-supplied clientId works when the key belongs to the owning account.
func TestBatchBodyClientIDReachesTheOwnAccount(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_own_world", "master-own")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	r := withReqCtx(batchBodyReq(t, map[string]any{
		"clientId":   world.clientID,
		"operations": []map[string]any{{"type": "world-info"}},
	}), batchCtx("master-own", model.ScopeWorldInfo))
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
}

// TestBatchAppliesTheEndpointDenylist proves a key that is refused on
// /execute-js and /delete is refused for the same actions inside a batch. The
// HTTP endpoint check sees only "/batch", so this is the only gate.
func TestBatchAppliesTheEndpointDenylist(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_denylist", "master-deny")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	rc := batchCtx("master-deny", model.ScopeWorldInfo, model.ScopeEntityWrite, model.ScopeExecuteJS)
	rc.ScopedKey.EndpointDenylist = []string{"/delete", "/execute-js"}

	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "world-info"},
			{"type": "delete", "params": map[string]any{"uuid": "Actor.abc"}},
			{"type": "execute-js", "params": map[string]any{"script": "return 1"}},
		},
	}), rc)
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)

	if r0 := results[0].(map[string]any); r0["success"] != true {
		t.Fatalf("world-info should succeed: %v", r0)
	}
	for _, i := range []int{1, 2} {
		got := results[i].(map[string]any)
		if got["success"] == true {
			t.Fatalf("op %d must be refused by the denylist: %v", i, got)
		}
		if !strings.Contains(got["error"].(string), "not permitted to call") {
			t.Fatalf("op %d error = %v, want the endpoint-policy message", i, got["error"])
		}
	}
}

// TestBatchAppliesTheEndpointAllowlist proves an allowlist narrows a batch the
// same way it narrows the HTTP routes.
func TestBatchAppliesTheEndpointAllowlist(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_allowlist", "master-allow")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	rc := batchCtx("master-allow", model.ScopeWorldInfo, model.ScopeRollRead)
	rc.ScopedKey.EndpointAllowlist = []string{"/world-info"}

	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "world-info"},
			{"type": "rolls"},
		},
	}), rc)
	w := httptest.NewRecorder()
	handler(w, r)

	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	if r0 := results[0].(map[string]any); r0["success"] != true {
		t.Fatalf("world-info is on the allowlist and should succeed: %v", r0)
	}
	if r1 := results[1].(map[string]any); r1["success"] == true {
		t.Fatalf("rolls is off the allowlist and must be refused: %v", r1)
	}
}

// TestBatchSpawnTokenAddToCombatNeedsEncounterManage proves the per-action
// parameter policy runs inside a batch. Without it a canvas:write-only key
// creates combat and rolls initiative through a batch operation.
func TestBatchSpawnTokenAddToCombatNeedsEncounterManage(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connectModule4(t, "fvtt_spawn", "master-spawn")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	// canvas:write only.
	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "spawn-token", "params": map[string]any{"actorUuid": "Actor.abc", "addToCombat": true, "rollInitiative": true}},
		},
	}), batchCtx("master-spawn", model.ScopeCanvasWrite))
	w := httptest.NewRecorder()
	handler(w, r)

	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	got := results[0].(map[string]any)
	if got["success"] == true {
		t.Fatalf("addToCombat must be refused without encounter:manage: %v", got)
	}
	if !strings.Contains(got["error"].(string), "encounter:manage") {
		t.Fatalf("error = %v, want the encounter:manage message", got["error"])
	}

	// Same operation with encounter:manage added.
	r = withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "spawn-token", "params": map[string]any{"actorUuid": "Actor.abc", "addToCombat": true}},
		},
	}), batchCtx("master-spawn", model.ScopeCanvasWrite, model.ScopeEncounterManage))
	w = httptest.NewRecorder()
	handler(w, r)

	results = decodeBatch(t, w.Body.Bytes())["results"].([]any)
	if got := results[0].(map[string]any); got["success"] != true {
		t.Fatalf("addToCombat with encounter:manage should succeed: %v", got)
	}
}

// TestBatchExecuteJsScriptPolicy proves the script check reaches batch
// operations as well as POST /execute-js.
func TestBatchExecuteJsScriptPolicy(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_js", "master-js")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "execute-js", "params": map[string]any{"script": "return document.cookie"}},
			{"type": "create", "params": map[string]any{"entityType": "Macro", "data": map[string]any{"command": "eval('x')"}}},
		},
	}), batchCtx("master-js", model.ScopeExecuteJS, model.ScopeEntityWrite, model.ScopeMacroWrite))
	w := httptest.NewRecorder()
	handler(w, r)

	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	for i := range 2 {
		got := results[i].(map[string]any)
		if got["success"] == true {
			t.Fatalf("op %d must be refused by the script check: %v", i, got)
		}
		if !strings.Contains(got["error"].(string), "forbidden patterns") {
			t.Fatalf("op %d error = %v", i, got["error"])
		}
	}
}

// TestBatchCreateMacroNeedsMacroWrite proves the entity:write route's extra
// Macro scope check is applied to batch operations too.
func TestBatchCreateMacroNeedsMacroWrite(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_macro", "master-macro")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "create", "params": map[string]any{"entityType": "Macro", "data": map[string]any{"command": "ui.notifications.info('hi')"}}},
		},
	}), batchCtx("master-macro", model.ScopeEntityWrite))
	w := httptest.NewRecorder()
	handler(w, r)

	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	got := results[0].(map[string]any)
	if got["success"] == true {
		t.Fatalf("creating a Macro must be refused without macro:write: %v", got)
	}
	if !strings.Contains(got["error"].(string), "macro:write") {
		t.Fatalf("error = %v", got["error"])
	}
}

// TestBatchRunsUnboundOnAWorldWithNoUserEntry proves the 3.x rule for a key
// with a per-client user map and no entry for the resolved client: the batch
// goes to the world with no userId, and not with the single binding of the key.
func TestBatchRunsUnboundOnAWorldWithNoUserEntry(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_nobinding", "master-bind")

	captured := make(chan map[string]any, 1)
	go func() {
		m := <-world.msgs
		captured <- m
		reqID, _ := m["requestId"].(string)
		pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
	}()

	handler := batchHandler(mgr, pending, nil, nil, nil)

	rc := batchCtx("master-bind", model.ScopeWorldInfo)
	rc.ScopedKey.ScopedUserID = "global-user"
	rc.ScopedKey.ScopedUserIDs = map[string]string{"some-other-world": "player-1"}

	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{"type": "world-info"}},
	}), rc)
	w := httptest.NewRecorder()
	handler(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	m := <-captured
	if uid, present := m["userId"]; present {
		t.Fatalf("the batch went out with userId %v, want no userId", uid)
	}
}

// TestBatchRecordsAuditFields proves the batch leaves an audit record naming
// the world it touched. Without it a batch shows up with a null action and a
// null clientId.
func TestBatchRecordsAuditFields(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_audit", "master-audit")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	rc := batchCtx("master-audit", model.ScopeWorldInfo)
	// The key lacks entity:write, thus the create does not go to Foundry.
	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "world-info"},
			{"type": "create", "entityType": "Actor"},
			{"type": "free text that is not an action"},
			{"type": "world-info"},
		},
	}), rc)
	handler(httptest.NewRecorder(), r)

	if rc.AuditClientID != world.clientID {
		t.Fatalf("AuditClientID = %q, want %q", rc.AuditClientID, world.clientID)
	}
	// The row names the operations that went to Foundry, and no other.
	if want := "batch:world-info,world-info"; rc.AuditAction != want {
		t.Fatalf("AuditAction = %q, want %q", rc.AuditAction, want)
	}

	// A batch that sends nothing keeps the plain action.
	rc = batchCtx("master-audit", model.ScopeWorldInfo)
	handler(httptest.NewRecorder(), withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{"type": "create", "entityType": "Actor"}},
	}), rc))
	if rc.AuditAction != "batch" {
		t.Fatalf("AuditAction = %q, want %q", rc.AuditAction, "batch")
	}
}

// TestBatchReachesEveryTunneledAction proves that each action the relay can
// tunnel passes the scope and endpoint gates of /batch for a key that holds
// every scope. The actions that answer with a file or an image are the
// exception: a batch refuses them. The test covers the gates only, not the
// parameters or the result of an action.
func TestBatchReachesEveryTunneledAction(t *testing.T) {
	sk := &helpers.ScopedKeyInfo{KeyPrefix: "allscope", Scopes: model.AllScopes}
	for action := range ws.PendingRequestTypes {
		if _, binary := batchBinaryActions[action]; binary {
			continue
		}
		if err := validateTunnelAction(action, sk); err != nil {
			t.Errorf("action %q is not reachable from /batch: %v", action, err)
		}
	}
}

// TestBatchEnforcesTheClientAllowlist is the /batch half of the client
// restriction. The account matches, so only the allowlist can refuse the second
// world. A check that holds on one transport and not another is a bypass, thus
// this pins /batch beside the HTTP routes and /ws/api.
func TestBatchEnforcesTheClientAllowlist(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	allowed := rig.connect(t, "fvtt_allowed_world", "master-own")
	other := rig.connect(t, "fvtt_other_world", "master-own")
	respondSequentially(pending, allowed)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	ctx := batchCtx("master-own", model.ScopeWorldInfo)
	ctx.ScopedKey.ScopedClientIDs = []string{allowed.clientID}

	// The delegated world runs.
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchBodyReq(t, map[string]any{
		"clientId":   allowed.clientID,
		"operations": []map[string]any{{"type": "world-info"}},
	}), ctx))
	if w.Code != http.StatusOK {
		t.Fatalf("the delegated world gave %d (body=%s)", w.Code, w.Body.String())
	}

	// Another world of the SAME account does not.
	w = httptest.NewRecorder()
	handler(w, withReqCtx(batchBodyReq(t, map[string]any{
		"clientId":   other.clientID,
		"operations": []map[string]any{{"type": "world-info"}},
	}), ctx))
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
	}
	assertNoMessage(t, other)
}
