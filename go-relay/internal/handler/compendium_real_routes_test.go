package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// TestCompendiumPathsReachTheirOwnActions sends the three compendium paths
// through the route tree of RegisterAPIRoutes and reads the action that the
// module gets. TestCompendiumRouteCoexistence proves the chi rule on a copy of
// the registrations. This test fails when routes.go changes a registration.
func TestCompendiumPathsReachTheirOwnActions(t *testing.T) {
	mgr := ws.NewClientManager(nil, "compendium-routes")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connectModule4(t, "fvtt_compendium", "acct-compendium")

	// The fake module answers each request and reports its action type.
	actions := make(chan map[string]any, 4)
	go func() {
		for m := range world.msgs {
			actions <- m
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}
	}()

	inject := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rc := &helpers.RequestContext{
				MasterAPIKey: "acct-compendium",
				ScopedKey:    &helpers.ScopedKeyInfo{KeyPrefix: "comppref", Scopes: model.AllScopes},
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc)))
		})
	}
	passthrough := func(next http.Handler) http.Handler { return next }
	router := chi.NewRouter()
	RegisterAPIRoutes(router, mgr, pending, nil, nil, helpers.NewSSEManager(), nil, nil, nil, nil, inject, passthrough)

	cases := []struct {
		path       string
		wantAction string
		wantParams map[string]string
	}{
		{"/compendium", "list-compendiums", nil},
		{"/compendium/index", "get-compendium-index", nil},
		{"/compendium/dnd5e.monsters/abc123", "get-compendium-document", map[string]string{"pack": "dnd5e.monsters", "id": "abc123"}},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path+"?clientId="+world.clientID, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status = %d, want 200 (body=%s)", c.path, rec.Code, rec.Body.String())
		}
		select {
		case m := <-actions:
			if m["type"] != c.wantAction {
				t.Errorf("GET %s reached the action %v, want %s", c.path, m["type"], c.wantAction)
			}
			for name, want := range c.wantParams {
				if m[name] != want {
					t.Errorf("GET %s: forwarded %s = %v, want %s", c.path, name, m[name], want)
				}
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("GET %s: the module got no request", c.path)
		}
	}
}
