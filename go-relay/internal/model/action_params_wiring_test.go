package model

// The per-action parameter registry only holds if EVERY dispatcher applies it.
// A rule proved in action_params_test.go is worth nothing on a transport that
// stopped calling ValidateActionParams, and nothing in the type system says a
// dispatcher must call it. These tests read the dispatcher sources and fail
// when one drops the call.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// dispatcherSources names each transport that dispatches action types, with the
// file that must apply the registry. Add a transport here when one appears.
var dispatcherSources = map[string]string{
	"HTTP routes (CreateAPIRoute)": "../handler/helpers/route.go",
	"POST /batch":                  "../handler/batch.go",
	"the client WebSocket API":     "../ws/client_api.go",
	"the cross-world tunnel":       "../ws/remote_request.go",
}

func TestEveryTransportCallsTheActionParamRegistry(t *testing.T) {
	if len(ActionsWithParamRules()) == 0 {
		t.Fatal("the registry holds no rules, so this test proves nothing")
	}

	for transport, rel := range dispatcherSources {
		src, err := os.ReadFile(filepath.Clean(rel))
		if err != nil {
			t.Fatalf("%s: cannot read %s: %v", transport, rel, err)
		}
		if !strings.Contains(string(src), "ValidateActionParams(") {
			t.Errorf("%s (%s) does not call ValidateActionParams. Every action with a parameter rule (%v) is then unchecked on that transport",
				transport, rel, ActionsWithParamRules())
		}
		if !strings.Contains(string(src), "NormalizeActionParams(") {
			t.Errorf("%s (%s) does not call NormalizeActionParams. The module then gets the public parameter names, which it does not read",
				transport, rel)
		}
	}
}

// TestActionsWithParamRulesAreKnownActions keeps the registry from drifting
// away from the action list: a rule for an action nobody dispatches is dead.
func TestActionsWithParamRulesAreKnownActions(t *testing.T) {
	for _, action := range ActionsWithParamRules() {
		if _, ok := ScopeForAction(action); !ok {
			t.Errorf("parameter rule for %q, which has no scope mapping", action)
		}
		if _, ok := RoutePathForAction(action); !ok {
			t.Errorf("parameter rule for %q, which has no route mapping", action)
		}
	}
}
