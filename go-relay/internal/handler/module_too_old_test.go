package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// A world with a module before 4.0.0 gets no action that 4.0.0 added: the
// caller gets 409 at once. An action that 3.4.1 had still goes to that world.
func TestOldModuleGetsAClearErrorForA4Action(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	defer rig.srv.Close()
	world := rig.connect(t, "fvtt_old_module", "acct-old-module")
	pending := ws.NewPendingRequests()

	inject := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rc := &helpers.RequestContext{
				MasterAPIKey: "acct-old-module",
				ScopedKey:    &helpers.ScopedKeyInfo{KeyPrefix: "oldmodpf", Scopes: model.AllScopes},
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc)))
		})
	}
	passthrough := func(next http.Handler) http.Handler { return next }
	router := chi.NewRouter()
	RegisterAPIRoutes(router, mgr, pending, nil, nil, helpers.NewSSEManager(), nil, nil, nil, nil, inject, passthrough)

	start := time.Now()
	req := httptest.NewRequest(http.MethodGet, "/tables?clientId=fvtt_old_module", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("GET /tables: status = %d, want 409 (body=%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "module 4.0.0") {
		t.Fatalf("GET /tables: body = %s, want the module version text", rec.Body.String())
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("the refusal took %s", time.Since(start))
	}
	select {
	case m := <-world.msgs:
		t.Fatalf("the old module got a 4.0 action: %v", m)
	default:
	}

	done := make(chan int, 1)
	go func() {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/structure?clientId=fvtt_old_module", nil))
		done <- rec.Code
	}()
	select {
	case m := <-world.msgs:
		if m["type"] != "structure" {
			t.Fatalf("type = %v, want structure", m["type"])
		}
	case code := <-done:
		t.Fatalf("GET /structure ended with %d before the world got it", code)
	case <-time.After(2 * time.Second):
		t.Fatal("the world got no structure request")
	}
}
