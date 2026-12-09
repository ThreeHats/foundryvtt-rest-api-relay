package middleware

// A master key is not a credential, thus a request with no scoped key is
// unauthenticated and RequireScope must refuse it, never wave it through as
// master-key traffic.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// serveWithContext runs one request through mw, with the given request context.
func serveWithContext(t *testing.T, mw func(http.Handler) http.Handler, reqCtx *helpers.RequestContext) (status int, reached bool) {
	t.Helper()
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/dnd5e/concentration", nil)
	if reqCtx != nil {
		req = req.WithContext(context.WithValue(req.Context(), helpers.RequestContextKey, reqCtx))
	}
	rec := httptest.NewRecorder()
	mw(next).ServeHTTP(rec, req)
	return rec.Code, reached
}

func TestRequireScopeRefusesARequestWithNoScopedKey(t *testing.T) {
	cases := map[string]*helpers.RequestContext{
		"no request context": nil,
		"no scoped key":      {},
	}
	for name, reqCtx := range cases {
		status, reached := serveWithContext(t, RequireScope(model.ScopeWorldInfo), reqCtx)
		if reached {
			t.Errorf("%s: the handler ran", name)
		}
		if status != http.StatusUnauthorized {
			t.Errorf("%s: status = %d, want 401", name, status)
		}
	}
}

func TestRequireScopeChecksTheKeyScopes(t *testing.T) {
	held := &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{Scopes: []string{model.ScopeWorldInfo}}}
	if status, reached := serveWithContext(t, RequireScope(model.ScopeWorldInfo), held); !reached || status != http.StatusOK {
		t.Fatalf("a key holding the scope was refused: status %d", status)
	}
	if status, reached := serveWithContext(t, RequireScope(model.ScopeEntityWrite), held); reached || status != http.StatusForbidden {
		t.Fatalf("a key without the scope passed: status %d", status)
	}
}

// TestRequireScopeForPicksPerRequest covers the /dnd5e mount, where one chi
// mount point serves read routes and write routes.
func TestRequireScopeForPicksPerRequest(t *testing.T) {
	mw := RequireScopeFor(func(r *http.Request) string { return model.Dnd5eScopeForPath(r.URL.Path) })

	readOnly := &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{Scopes: []string{model.ScopeDnd5eRead}}}
	if status, reached := serveWithContext(t, mw, readOnly); !reached || status != http.StatusOK {
		t.Fatalf("dnd5e:read was refused on the read route: status %d", status)
	}

	writeOnly := &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{Scopes: []string{model.ScopeDnd5eWrite}}}
	if status, reached := serveWithContext(t, mw, writeOnly); reached || status != http.StatusForbidden {
		t.Fatalf("dnd5e:write passed the read route without dnd5e:read: status %d", status)
	}
}
