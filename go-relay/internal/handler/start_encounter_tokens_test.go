package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

const encounterTokenUUID = "Scene.s1.Token.t1"

// captureAndResolve hands each forwarded payload to the returned channel and
// answers it as the module would.
func captureAndResolve(pending *ws.PendingRequests, tf *testFoundry) <-chan map[string]any {
	captured := make(chan map[string]any, 4)
	go func() {
		for m := range tf.msgs {
			captured <- m
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}
	}()
	return captured
}

func assertStartEncounterPayload(t *testing.T, captured <-chan map[string]any, wantUserID string) {
	t.Helper()
	var m map[string]any
	select {
	case m = <-captured:
	case <-time.After(3 * time.Second):
		t.Fatal("no payload forwarded to the world")
	}
	if m["type"] != "start-encounter" {
		t.Fatalf("forwarded type = %v", m["type"])
	}
	if _, ok := m["tokens"]; ok {
		t.Fatalf("payload still holds tokens: %v", m)
	}
	uuids, _ := m["tokenUuids"].([]any)
	if len(uuids) != 1 || uuids[0] != encounterTokenUUID {
		t.Fatalf("tokenUuids = %v, want [%s]", m["tokenUuids"], encounterTokenUUID)
	}
	if m["userId"] != wantUserID {
		t.Fatalf("userId = %v, want the bound %q", m["userId"], wantUserID)
	}
}

func TestStartEncounterForwardsTokensAsTokenUuids(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "encounter-tokens-world", "master1")
	captured := captureAndResolve(pending, world)

	rc := scopedTestCtx("master1", world.clientID)
	rc.ScopedKey.ScopedUserID = "player-user"

	handler := helpers.CreateAPIRoute(mgr, pending, startEncounter())
	body := `{"tokens":["` + encounterTokenUUID + `"],"startWithSelected":false}`
	r := httptest.NewRequest(http.MethodPost, "/start-encounter?clientId="+world.clientID, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler(w, withReqCtx(r, rc))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	assertStartEncounterPayload(t, captured, "player-user")
}

func TestBatchForwardsStartEncounterTokensAsTokenUuids(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "encounter-batch-world", "master-enc")
	captured := captureAndResolve(pending, world)

	rc := batchCtx("master-enc", model.ScopeEncounterManage)
	rc.ScopedKey.ScopedUserID = "player-user"

	handler := batchHandler(mgr, pending, nil, nil, nil)
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{
			"type":              "start-encounter",
			"tokens":            []string{encounterTokenUUID},
			"startWithSelected": false,
		}},
	}), rc))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	assertStartEncounterPayload(t, captured, "player-user")
}
