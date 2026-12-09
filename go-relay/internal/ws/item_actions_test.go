package ws

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// itemActions are the system-aware actor item/resource endpoints. Each must be
// a registered pending request type (so its "-result" handler resolves) AND
// mapped to a scope (the WS tunnel denies unmapped actions by default).
var itemActions = map[string]string{
	"add-item":     model.ScopeEntityWrite,
	"add-resource": model.ScopeEntityWrite,
}

func TestItemActionsArePendingRequestTypes(t *testing.T) {
	for action := range itemActions {
		if !PendingRequestTypes[action] {
			t.Errorf("action %q is not registered in PendingRequestTypes — its -result handler will never resolve", action)
		}
	}
}

func TestItemActionsHaveScopeMappings(t *testing.T) {
	for action, wantScope := range itemActions {
		scope, ok := model.ScopeForAction(action)
		if !ok {
			t.Errorf("action %q has no entry in ActionToScopeRequired — the WS tunnel will deny it", action)
			continue
		}
		if scope != wantScope {
			t.Errorf("action %q maps to scope %q, want %q", action, scope, wantScope)
		}
	}
}
