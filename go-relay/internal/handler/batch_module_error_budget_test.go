package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestBatchReportsTheModuleErrorBeforeTheBudget: an operation that failed in
// Foundry, with an answer larger than the room that remains, reports the error
// of the module. The budget error tells the caller that Foundry ran the
// operation, and that is false here.
func TestBatchReportsTheModuleErrorBeforeTheBudget(t *testing.T) {
	shrinkBatchResultBudget(t, 256)

	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_budget_err", "master-budget-err")
	longError := "actor not found: " + strings.Repeat("é", 4000)
	go func() {
		n := 0
		for m := range world.msgs {
			n++
			reqID, _ := m["requestId"].(string)
			answer := map[string]any{"type": "world-info-result", "requestId": reqID, "pad": strings.Repeat("x", 1000)}
			switch n {
			case 1:
				answer["error"] = "actor not found"
			case 2:
				answer["success"] = false
			case 3:
				answer["error"] = longError
			}
			raw, _ := json.Marshal(answer)
			pending.ResolveRaw(reqID, http.StatusOK, raw)
		}
	}()

	handler := batchHandler(mgr, pending, nil, nil, nil)
	ops := []map[string]any{{"type": "world-info"}, {"type": "world-info"}, {"type": "world-info"}, {"type": "world-info"}}
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{"operations": ops}),
		batchCtx("master-budget-err", model.ScopeWorldInfo)))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	errorOf := func(i int) string {
		msg, _ := results[i].(map[string]any)["error"].(string)
		return msg
	}
	if got := errorOf(0); got != "actor not found" {
		t.Errorf("op 0 error = %q, want the error of the module", got)
	}
	if got := errorOf(1); got != "operation reported failure" {
		t.Errorf("op 1 error = %q, want the failure of the module", got)
	}
	// The batch keeps the error text, thus a long one is cut.
	if got := errorOf(2); !strings.HasPrefix(got, "actor not found: é") || len(got) > 1100 || !utf8.ValidString(got) {
		t.Errorf("op 2 error has %d bytes (valid UTF-8: %v), want the start of the module error in at most 1100 bytes", len(got), utf8.ValidString(got))
	}
	// An answer with no failure that does not fit still gets the budget error.
	if got := errorOf(3); !strings.Contains(got, "batch result budget exceeded") {
		t.Errorf("op 3 error = %q, want the budget error", got)
	}
}
