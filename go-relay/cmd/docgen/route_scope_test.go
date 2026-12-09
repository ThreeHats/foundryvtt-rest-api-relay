package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// scopeDenial is the text of the 403 that the scope middleware writes. The
// scope name follows it.
var scopeDenial = regexp.MustCompile(`API key lacks required scope: ([a-z0-9:_-]+)`)

// enforcedScope sends one request with a key that holds no scope through the
// real route tree. It returns the scope that the 403 names, or "" when the
// request got past the scope gate.
func enforcedScope(router http.Handler, method, path string) (scope string) {
	// A route with no scope gate reaches its handler, and the handler has no
	// database here. A panic thus means that no scope gate refused the request.
	defer func() {
		if recover() != nil {
			scope = ""
		}
	}()
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader("{}")))
	if rec.Code != http.StatusForbidden {
		return ""
	}
	if m := scopeDenial.FindStringSubmatch(rec.Body.String()); m != nil {
		return m[1]
	}
	return ""
}

// TestRequiredScopeMatchesTheRouter compares the scope that docgen writes for
// each route with the scope that the router enforces for that route. docgen
// reads routes.go as text and keys the scope by handler name, thus a handler
// under two groups, or a route that the patterns do not read, gives a wrong
// x-required-scope with no error.
func TestRequiredScopeMatchesTheRouter(t *testing.T) {
	noScopes := &helpers.ScopedKeyInfo{}
	inject := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), helpers.RequestContextKey, &helpers.RequestContext{ScopedKey: noScopes})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
	passthrough := func(next http.Handler) http.Handler { return next }

	router := chi.NewRouter()
	handler.RegisterAPIRoutes(router,
		ws.NewClientManager(nil, "docgen-scope-test"),
		ws.NewPendingRequests(),
		nil, nil, helpers.NewSSEManager(), nil, nil, nil, nil,
		inject, passthrough,
	)

	registered := map[string]bool{}
	if err := chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		registered[method+" "+strings.TrimSuffix(route, "/")] = true
		return nil
	}); err != nil {
		t.Fatalf("walking the router: %v", err)
	}

	routes, _ := collectRoutes(filepath.Join("..", ".."))
	param := regexp.MustCompile(`\{[^}]+\}`)
	withScope, compared := 0, 0
	for _, r := range routes {
		// /dnd5e is one chi mount, thus the walk shows it as a wildcard and not
		// as each route. The request below still goes through the mount.
		if !registered[r.Method+" "+r.Path] && !strings.HasPrefix(r.Path, "/dnd5e/") {
			if r.RequiredScope != "" {
				t.Errorf("%s %s: docgen writes scope %q, but RegisterAPIRoutes has no such route", r.Method, r.Path, r.RequiredScope)
			}
			continue
		}
		compared++
		got := enforcedScope(router, r.Method, param.ReplaceAllString(r.Path, "x"))
		if got != r.RequiredScope {
			t.Errorf("%s %s: docgen writes scope %q, the router enforces %q", r.Method, r.Path, r.RequiredScope, got)
		}
		if got != "" {
			withScope++
		}
	}

	// The comparison is empty if the route parser or the denial text changes.
	if compared < 100 || withScope < 100 {
		t.Fatalf("compared %d routes, %d with a scope: the test reads too few routes to prove the match", compared, withScope)
	}
}
