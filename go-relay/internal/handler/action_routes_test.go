package handler

// Coverage tests for model.ActionToRoutePath. POST /batch and the client
// WebSocket API look a route path up there to apply a key's endpoint
// allowlist/denylist, so an action with no entry, or an entry that names a
// path no route serves, silently weakens that policy.

import (
	"net/http"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// registeredRoutePaths returns every path RegisterAPIRoutes registers, read
// from the router itself rather than from a second hand-written list.
func registeredRoutePaths(t *testing.T) map[string]bool {
	t.Helper()

	passthrough := func(next http.Handler) http.Handler { return next }
	r := chi.NewRouter()
	RegisterAPIRoutes(r,
		ws.NewClientManager(nil, "route-coverage"),
		ws.NewPendingRequests(),
		nil, nil, helpers.NewSSEManager(), nil, nil, nil, nil,
		passthrough, passthrough,
	)

	paths := map[string]bool{}
	err := chi.Walk(r, func(_ string, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		paths[route] = true
		return nil
	})
	if err != nil {
		t.Fatalf("walking the router: %v", err)
	}
	if len(paths) == 0 {
		t.Fatal("the router registered no routes")
	}
	return paths
}

// TestEveryTunneledActionHasARoutePath fails when an action gains a pending
// request type but no route mapping.
func TestEveryTunneledActionHasARoutePath(t *testing.T) {
	for action := range ws.PendingRequestTypes {
		if _, ok := model.RoutePathForAction(action); !ok {
			t.Errorf("action %q has no entry in ActionToRoutePath — a batch or WebSocket call cannot be checked against the key's endpoint policy, so it is refused", action)
		}
	}
}

// TestActionRoutePathsAreRegisteredRoutes fails when a mapping names a path no
// route serves, which is how the map drifts away from the router.
func TestActionRoutePathsAreRegisteredRoutes(t *testing.T) {
	paths := registeredRoutePaths(t)
	for action, path := range model.ActionToRoutePath {
		if !paths[path] {
			t.Errorf("action %q maps to %q, which no registered route serves", action, path)
		}
	}
}

// TestEveryTunneledActionHasAScope fails when an action gains a pending
// request type but no scope, which makes it unreachable from POST /batch and
// from the client WebSocket API with a misleading "unknown action type".
func TestEveryTunneledActionHasAScope(t *testing.T) {
	for action := range ws.PendingRequestTypes {
		scope, ok := model.ScopeForAction(action)
		if !ok {
			t.Errorf("action %q has no entry in ActionToScopeRequired", action)
			continue
		}
		if !model.IsValidScope(scope) {
			t.Errorf("action %q maps to %q, which is not a known scope", action, scope)
		}
	}
}
