package ws

// Coverage tests over the whole action surface.
//
// The assertions walk PendingRequestTypes itself, so a new action is covered
// the moment it is registered. A hand-curated list would leave an action added
// outside it covered by nothing, and POST /batch and the cross-world tunnel
// would refuse it with a misleading "unknown action type".

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestEveryPendingRequestTypeHasAScope proves every tunneled action can be
// authorized. An action with no scope is denied by default, so the cross-world
// tunnel, POST /batch, and the client WebSocket API all refuse it.
func TestEveryPendingRequestTypeHasAScope(t *testing.T) {
	for action := range PendingRequestTypes {
		scope, ok := model.ScopeForAction(action)
		if !ok {
			t.Errorf("action %q has no entry in ActionToScopeRequired — every transport that checks scopes denies it", action)
			continue
		}
		if !model.IsValidScope(scope) {
			t.Errorf("action %q maps to %q, which is not a known scope", action, scope)
		}
	}
}

// TestEveryPendingRequestTypeHasARoutePath proves every tunneled action can be
// checked against a key's endpoint allowlist/denylist. A transport that cannot
// find the route path cannot apply that policy, so it refuses the action.
func TestEveryPendingRequestTypeHasARoutePath(t *testing.T) {
	for action := range PendingRequestTypes {
		if _, ok := model.RoutePathForAction(action); !ok {
			t.Errorf("action %q has no entry in ActionToRoutePath — a batch or WebSocket call cannot apply the key's endpoint policy, so it is refused", action)
		}
	}
}

// TestScopeMappedActionsAreDispatchable is the other direction: a scope entry
// for an action that no transport dispatches is dead configuration that hides
// a typo. Actions that exist only for the cross-world tunnel are listed here.
func TestScopeMappedActionsAreDispatchable(t *testing.T) {
	// tunnelOnlyActions are mapped for the cross-world tunnel but have no
	// pending request type of their own on this relay.
	tunnelOnlyActions := map[string]bool{
		"get":          true, // legacy alias of the "entity" action
		"server-url":   true,
		"create-macro": true,
		"update-macro": true,
		"delete-macro": true,
	}
	for action := range model.ActionToScopeRequired {
		if PendingRequestTypes[action] || tunnelOnlyActions[action] {
			continue
		}
		t.Errorf("action %q has a scope mapping but is not a pending request type; add it to PendingRequestTypes or to tunnelOnlyActions", action)
	}
}

// TestRoutePathsCoverOnlyKnownActions keeps ActionToRoutePath from growing
// entries for actions nothing dispatches.
func TestRoutePathsCoverOnlyKnownActions(t *testing.T) {
	for action := range model.ActionToRoutePath {
		if _, ok := model.ScopeForAction(action); !ok {
			t.Errorf("action %q has a route mapping but no scope mapping", action)
		}
	}
}

// TestEnvironmentExportIsNotADefaultScope pins the deliberate exclusion:
// environment-export returns every world setting, including module
// configuration, so a key with the default scopes must not reach it on any
// transport.
func TestEnvironmentExportIsNotADefaultScope(t *testing.T) {
	scope, ok := model.ScopeForAction("environment-export")
	if !ok {
		t.Fatal("environment-export has no scope mapping")
	}
	if scope != model.ScopeEnvironmentExport {
		t.Fatalf("environment-export maps to %q, want %q", scope, model.ScopeEnvironmentExport)
	}
	if model.HasScope(model.DefaultScopes, model.ScopeEnvironmentExport) {
		t.Fatal("environment:export must stay out of DefaultScopes")
	}
}
