package handler

// The fog users array is a cost multiplier: the module repaints a scene-size
// fog image for each entry. The cap therefore lives in the action-param
// registry, which every transport applies. These tests cover the rule itself
// and the POST /batch path; the /ws/api path is covered in internal/ws.

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

var fogActions = []string{"reset-fog", "fog-reveal", "fog-hide"}

// fogUserList gives n unique entries.
func fogUserList(n int) []any {
	list := make([]any, 0, n)
	for i := range n {
		list = append(list, fmt.Sprintf("user-%d", i))
	}
	return list
}

func TestValidateFogUsers(t *testing.T) {
	t.Run("an absent array passes", func(t *testing.T) {
		if msg := model.ValidateActionParams("reset-fog", map[string]any{}, nil); msg != "" {
			t.Fatalf("an absent users array was refused: %s", msg)
		}
	})

	t.Run("duplicates go away and the order stays", func(t *testing.T) {
		params := map[string]any{"users": []any{"u1", " u2 ", "u1", "u2", "u3"}}
		if msg := model.ValidateActionParams("reset-fog", params, nil); msg != "" {
			t.Fatalf("a valid array was refused: %s", msg)
		}
		got, _ := params["users"].([]any)
		want := []any{"u1", "u2", "u3"}
		if len(got) != len(want) {
			t.Fatalf("users = %v, want %v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("users = %v, want %v", got, want)
			}
		}
	})

	t.Run("the cap counts the unique entries", func(t *testing.T) {
		params := map[string]any{"users": append(fogUserList(model.MaxFogUsers), "user-0")}
		if msg := model.ValidateActionParams("reset-fog", params, nil); msg != "" {
			t.Fatalf("%d unique entries were refused: %s", model.MaxFogUsers, msg)
		}

		params = map[string]any{"users": fogUserList(model.MaxFogUsers + 1)}
		msg := model.ValidateActionParams("reset-fog", params, nil)
		if msg == "" {
			t.Fatalf("%d unique entries passed the cap of %d", model.MaxFogUsers+1, model.MaxFogUsers)
		}
		if !strings.Contains(msg, fmt.Sprintf("%d entries or less", model.MaxFogUsers)) {
			t.Errorf("refusal message = %q", msg)
		}
	})

	t.Run("a non-string entry is refused", func(t *testing.T) {
		for _, bad := range []any{[]any{1.0}, []any{""}, []any{"  "}, []any{map[string]any{}}} {
			params := map[string]any{"users": bad}
			if msg := model.ValidateActionParams("reset-fog", params, nil); msg == "" {
				t.Errorf("users = %v passed", bad)
			}
		}
	})

	t.Run("a non-array value is refused", func(t *testing.T) {
		params := map[string]any{"users": "u1"}
		if msg := model.ValidateActionParams("reset-fog", params, nil); msg == "" {
			t.Error("a string users value passed")
		}
	})

	t.Run("every fog action carries the rule", func(t *testing.T) {
		for _, action := range fogActions {
			params := map[string]any{"users": fogUserList(model.MaxFogUsers + 1)}
			if msg := model.ValidateActionParams(action, params, nil); msg == "" {
				t.Errorf("%s accepted %d entries", action, model.MaxFogUsers+1)
			}
		}
	})
}

// TestBatchEnforcesTheFogUsersCap proves the cap reaches POST /batch, which
// dispatches fog actions without the HTTP route's own parameter checks.
func TestBatchEnforcesTheFogUsersCap(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connectModule4(t, "fvtt_fog", "master-fog")
	respondSequentially(pending, world)

	handler := batchHandler(mgr, pending, nil, nil, nil)

	ops := make([]map[string]any, 0, len(fogActions))
	for _, action := range fogActions {
		ops = append(ops, map[string]any{
			"type":   action,
			"params": map[string]any{"users": fogUserList(model.MaxFogUsers + 1)},
		})
	}
	r := withReqCtx(batchReq(t, world.clientID, map[string]any{"operations": ops}),
		batchCtx("master-fog", model.ScopeCanvasWrite))
	w := httptest.NewRecorder()
	handler(w, r)

	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	for i, action := range fogActions {
		got := results[i].(map[string]any)
		if got["success"] == true {
			t.Fatalf("%s passed the cap of %d in a batch: %v", action, model.MaxFogUsers, got)
		}
		if msg, _ := got["error"].(string); !strings.Contains(msg, fmt.Sprintf("%d entries or less", model.MaxFogUsers)) {
			t.Errorf("%s error = %q, want the cap message", action, msg)
		}
	}

	// The positive half: a list at the cap goes through.
	r = withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "reset-fog", "params": map[string]any{"users": fogUserList(model.MaxFogUsers)}},
		},
	}), batchCtx("master-fog", model.ScopeCanvasWrite))
	w = httptest.NewRecorder()
	handler(w, r)

	results = decodeBatch(t, w.Body.Bytes())["results"].([]any)
	if got := results[0].(map[string]any); got["success"] != true {
		t.Fatalf("%d entries were refused in a batch: %v", model.MaxFogUsers, got)
	}
}
