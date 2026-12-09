package handler

// The endpoint allowlist and denylist of a scoped key must mean the same thing
// on all three transports. HTTP has a concrete path (/tables/abc123); POST
// /batch and the client WebSocket API have the route template
// (/tables/{tableId}) only. These tests pin both vocabularies over HTTP and
// over the batch gate.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

const (
	deniedByEndpoint = "is not permitted to call"
	deniedByScope    = "lacks required scope"
)

// endpointPolicyRouter builds the real route tree and stamps one scoped key on
// every request. The key holds no scope, thus a request that passes the
// endpoint gate stops at the scope gate and no handler runs.
func endpointPolicyRouter(t *testing.T, allowlist, denylist []string) http.Handler {
	t.Helper()

	key := &helpers.ScopedKeyInfo{
		EndpointAllowlist: allowlist,
		EndpointDenylist:  denylist,
	}
	inject := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), helpers.RequestContextKey, &helpers.RequestContext{ScopedKey: key})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
	passthrough := func(next http.Handler) http.Handler { return next }

	r := chi.NewRouter()
	RegisterAPIRoutes(r,
		ws.NewClientManager(nil, "endpoint-policy"),
		ws.NewPendingRequests(),
		nil, nil, helpers.NewSSEManager(), nil, nil, nil, nil,
		inject, passthrough,
	)
	return r
}

func getBody(t *testing.T, h http.Handler, path string) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Body.String()
}

// TestHTTPEndpointPolicyReadsTheRouteTemplate is the regression: a rule copied
// from the documented route table denied a batch call and a WebSocket call, but
// let the same call through over HTTP, where only the concrete path was ever
// compared.
func TestHTTPEndpointPolicyReadsTheRouteTemplate(t *testing.T) {
	denied := endpointPolicyRouter(t, nil, []string{"/tables/{tableId}"})
	if body := getBody(t, denied, "/tables/abc123"); !strings.Contains(body, deniedByEndpoint) {
		t.Errorf("GET /tables/abc123 under denylist /tables/{tableId}: %s", body)
	}
	// Another route must stay reachable: the template denies one route, not a
	// prefix of the path.
	if body := getBody(t, denied, "/tables"); !strings.Contains(body, deniedByScope) {
		t.Errorf("GET /tables under denylist /tables/{tableId}: %s", body)
	}

	allowed := endpointPolicyRouter(t, []string{"/tables/{tableId}"}, nil)
	if body := getBody(t, allowed, "/tables/abc123"); !strings.Contains(body, deniedByScope) {
		t.Errorf("GET /tables/abc123 under allowlist /tables/{tableId}: %s", body)
	}
	if body := getBody(t, allowed, "/rolls"); !strings.Contains(body, deniedByEndpoint) {
		t.Errorf("GET /rolls under allowlist /tables/{tableId}: %s", body)
	}
}

// TestHTTPEndpointPolicyKeepsTheConcretePath: a rule that names one document
// must keep working. Only HTTP can apply it, because a batch or WebSocket call
// carries no concrete path.
func TestHTTPEndpointPolicyKeepsTheConcretePath(t *testing.T) {
	denied := endpointPolicyRouter(t, nil, []string{"/tables/abc123"})
	if body := getBody(t, denied, "/tables/abc123"); !strings.Contains(body, deniedByEndpoint) {
		t.Errorf("GET /tables/abc123 under denylist /tables/abc123: %s", body)
	}
	if body := getBody(t, denied, "/tables/other"); !strings.Contains(body, deniedByScope) {
		t.Errorf("GET /tables/other under denylist /tables/abc123: %s", body)
	}
}

// TestBatchEndpointPolicyMatchesTheRouteTemplate covers the second transport
// with the same rules.
func TestBatchEndpointPolicyMatchesTheRouteTemplate(t *testing.T) {
	denied := &helpers.ScopedKeyInfo{Scopes: model.AllScopes, EndpointDenylist: []string{"/tables/{tableId}"}}
	if err := validateTunnelAction("get-table", denied); err == nil || !strings.Contains(err.Error(), "not permitted to call") {
		t.Errorf("get-table under denylist /tables/{tableId}: %v", err)
	}
	if err := validateTunnelAction("tables", denied); err != nil {
		t.Errorf("tables under denylist /tables/{tableId}: %v", err)
	}

	allowed := &helpers.ScopedKeyInfo{Scopes: model.AllScopes, EndpointAllowlist: []string{"/tables/{tableId}"}}
	if err := validateTunnelAction("get-table", allowed); err != nil {
		t.Errorf("get-table under allowlist /tables/{tableId}: %v", err)
	}
	if err := validateTunnelAction("rolls", allowed); err == nil || !strings.Contains(err.Error(), "not permitted to call") {
		t.Errorf("rolls under allowlist /tables/{tableId}: %v", err)
	}
}

// TestRoutePatternIsAvailableToTheEndpointGate proves the assumption the gate
// rests on: chi has matched the route, and filled in the template, before the
// group middleware runs.
func TestRoutePatternIsAvailableToTheEndpointGate(t *testing.T) {
	r := chi.NewRouter()
	var seen []string
	r.Group(func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen = endpointNames(r)
				next.ServeHTTP(w, r)
			})
		})
		r.Get("/tables/{tableId}", func(w http.ResponseWriter, r *http.Request) {})
	})

	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/tables/abc123", nil))
	want := []string{"/tables/abc123", "/tables/{tableId}"}
	if len(seen) != len(want) || seen[0] != want[0] || seen[1] != want[1] {
		t.Fatalf("endpointNames = %v, want %v", seen, want)
	}
}

// TestEveryParameterizedRouteIsDeniedByItsTemplate walks the whole route table.
// Every parameterized template in model.ActionToRoutePath (the vocabulary the
// documentation gives an operator) must deny the live request that its route
// serves. A template chi spells differently shows up here.
func TestEveryParameterizedRouteIsDeniedByItsTemplate(t *testing.T) {
	methods := map[string]string{}
	probe := endpointPolicyRouter(t, nil, nil)
	if err := chi.Walk(probe.(chi.Routes), func(method string, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if _, seen := methods[route]; !seen {
			methods[route] = method
		}
		return nil
	}); err != nil {
		t.Fatalf("walking the router: %v", err)
	}

	templates := map[string]bool{}
	for _, path := range model.ActionToRoutePath {
		if strings.Contains(path, "{") {
			templates[path] = true
		}
	}
	if len(templates) == 0 {
		t.Fatal("no parameterized route templates found, so this test proves nothing")
	}

	denylist := make([]string, 0, len(templates))
	for tmpl := range templates {
		denylist = append(denylist, tmpl)
	}
	router := endpointPolicyRouter(t, nil, denylist)

	for tmpl := range templates {
		method, ok := methods[tmpl]
		if !ok {
			t.Errorf("no route serves the template %q", tmpl)
			continue
		}
		segments := strings.Split(tmpl, "/")
		for i, segment := range segments {
			if strings.HasPrefix(segment, "{") {
				segments[i] = "x" + strconv.Itoa(i)
			}
		}
		path := strings.Join(segments, "/")

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		if body := rec.Body.String(); !strings.Contains(body, deniedByEndpoint) {
			t.Errorf("%s %s (template %s) was not denied: %s", method, path, tmpl, body)
		}
	}
}
