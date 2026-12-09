package helpers

// Tests for the transport-independent per-action parameter policy. Every
// dispatcher (HTTP routes, POST /batch, the client WebSocket API) calls
// ValidateActionParams, so a rule proved here holds on all of them.

import (
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func TestValidateActionParams(t *testing.T) {
	tests := []struct {
		name    string
		action  string
		params  map[string]any
		scopes  []string
		wantErr string
	}{
		{
			name:   "an action with no rule is permitted",
			action: "world-info",
			scopes: nil,
		},
		{
			name:   "creating a non-Macro needs no extra scope",
			action: "create",
			params: map[string]any{"entityType": "Actor"},
			scopes: []string{model.ScopeEntityWrite},
		},
		{
			name:    "creating a Macro without macro:write is refused",
			action:  "create",
			params:  map[string]any{"entityType": "Macro"},
			scopes:  []string{model.ScopeEntityWrite},
			wantErr: "macro:write",
		},
		{
			name:   "creating a Macro with macro:write is permitted",
			action: "create",
			params: map[string]any{"entityType": "Macro", "data": map[string]any{"command": "console.log(1)"}},
			scopes: []string{model.ScopeEntityWrite, model.ScopeMacroWrite},
		},
		{
			name:    "a Macro command with a forbidden pattern is refused",
			action:  "create",
			params:  map[string]any{"entityType": "Macro", "data": map[string]any{"command": "eval('x')"}},
			scopes:  []string{model.ScopeEntityWrite, model.ScopeMacroWrite},
			wantErr: "forbidden patterns",
		},
		{
			name:    "an execute-js script with a forbidden pattern is refused",
			action:  "execute-js",
			params:  map[string]any{"script": "return document.cookie"},
			scopes:  []string{model.ScopeExecuteJS},
			wantErr: "forbidden patterns",
		},
		{
			name:   "a clean execute-js script is permitted",
			action: "execute-js",
			params: map[string]any{"script": "return game.world.id"},
			scopes: []string{model.ScopeExecuteJS},
		},
		{
			name:   "spawn-token without addToCombat needs only canvas:write",
			action: "spawn-token",
			params: map[string]any{"actorUuid": "Actor.abc"},
			scopes: []string{model.ScopeCanvasWrite},
		},
		{
			name:    "spawn-token with addToCombat needs encounter:manage",
			action:  "spawn-token",
			params:  map[string]any{"actorUuid": "Actor.abc", "addToCombat": true},
			scopes:  []string{model.ScopeCanvasWrite},
			wantErr: "encounter:manage",
		},
		{
			name:   "spawn-token with addToCombat and encounter:manage is permitted",
			action: "spawn-token",
			params: map[string]any{"actorUuid": "Actor.abc", "addToCombat": true},
			scopes: []string{model.ScopeCanvasWrite, model.ScopeEncounterManage},
		},
		{
			// A query-string caller sends "true" as text, so the rule must
			// read the string form too.
			name:    "addToCombat as the string \"true\" still needs the scope",
			action:  "spawn-token",
			params:  map[string]any{"actorUuid": "Actor.abc", "addToCombat": "true"},
			scopes:  []string{model.ScopeCanvasWrite},
			wantErr: "encounter:manage",
		},
		{
			name:    "nil scopes hold no scope and are refused",
			action:  "spawn-token",
			params:  map[string]any{"addToCombat": true},
			scopes:  nil,
			wantErr: "encounter:manage",
		},
		{
			name:   "a use-* action without placeTemplate needs only dnd5e:write",
			action: "use-spell",
			params: map[string]any{"actorUuid": "Actor.abc", "abilityName": "Fireball"},
			scopes: []string{model.ScopeDnd5eWrite},
		},
		{
			name:    "placeTemplate without canvas:write is refused",
			action:  "use-spell",
			params:  map[string]any{"actorUuid": "Actor.abc", "placeTemplate": map[string]any{"x": 100.0, "y": 200.0}},
			scopes:  []string{model.ScopeDnd5eWrite},
			wantErr: "canvas:write",
		},
		{
			name:   "placeTemplate with both scopes is permitted",
			action: "use-spell",
			params: map[string]any{"actorUuid": "Actor.abc", "placeTemplate": map[string]any{"x": 100.0, "y": 200.0}},
			scopes: []string{model.ScopeDnd5eWrite, model.ScopeCanvasWrite},
		},
		{
			// The rule guards the four use-* actions alike. It reads presence
			// only, thus a malformed value cannot slip past the scope check.
			name:    "every use-* action applies the rule, whatever the value",
			action:  "use-item",
			params:  map[string]any{"placeTemplate": "here"},
			scopes:  []string{model.ScopeDnd5eWrite},
			wantErr: "canvas:write",
		},
		{
			name:    "use-ability with placeTemplate and no scopes is refused",
			action:  "use-ability",
			params:  map[string]any{"placeTemplate": map[string]any{"x": 1.0, "y": 2.0}},
			scopes:  nil,
			wantErr: "canvas:write",
		},
		{
			name:   "use-feature with a nil placeTemplate is permitted",
			action: "use-feature",
			params: map[string]any{"placeTemplate": nil},
			scopes: []string{model.ScopeDnd5eWrite},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := model.ValidateActionParams(tc.action, tc.params, tc.scopes)
			if tc.wantErr == "" {
				if got != "" {
					t.Fatalf("got error %q, want none", got)
				}
				return
			}
			if !strings.Contains(got, tc.wantErr) {
				t.Fatalf("got error %q, want it to contain %q", got, tc.wantErr)
			}
		})
	}
}

// TestValidateActionParamsHandlesNilParams calls each rule with no parameters.
// A rule that reads a nil map without a check panics, and the panic fails the
// test. A rule can refuse a call with no parameters only for a scope: no
// parameter is there to be wrong.
func TestValidateActionParamsHandlesNilParams(t *testing.T) {
	for _, action := range model.ActionsWithParamRules() {
		got := model.ValidateActionParams(action, nil, nil)
		if got != "" && !strings.Contains(got, "scope") {
			t.Errorf("action %q with no parameters: %q, want no refusal or a scope refusal", action, got)
		}
	}
}

// TestActionsWithParamRulesAreKnownActions keeps the registry from drifting
// away from the action list: a rule for an action nobody dispatches is dead.
func TestActionsWithParamRulesAreKnownActions(t *testing.T) {
	for _, action := range model.ActionsWithParamRules() {
		if _, ok := model.ScopeForAction(action); !ok {
			t.Errorf("parameter rule for %q, which has no scope mapping", action)
		}
		if _, ok := model.RoutePathForAction(action); !ok {
			t.Errorf("parameter rule for %q, which has no route mapping", action)
		}
	}
}
