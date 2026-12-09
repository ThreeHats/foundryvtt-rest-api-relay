package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// keyInfoRouter builds the real route tree with rc on every request. The
// usage middleware counts the requests that pass through it.
func keyInfoRouter(t *testing.T, rc *helpers.RequestContext, usage *int) http.Handler {
	t.Helper()
	inject := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), helpers.RequestContextKey, rc)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
	count := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*usage++
			next.ServeHTTP(w, r)
		})
	}
	r := chi.NewRouter()
	RegisterAPIRoutes(r,
		ws.NewClientManager(nil, "key-info"),
		ws.NewPendingRequests(),
		nil, nil, helpers.NewSSEManager(), nil, nil, nil, nil,
		inject, count,
	)
	return r
}

func getKeyInfo(t *testing.T, rc *helpers.RequestContext) (int, map[string]json.RawMessage, int) {
	t.Helper()
	usage := 0
	rec := httptest.NewRecorder()
	keyInfoRouter(t, rc, &usage).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/key", nil))
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad JSON %q: %v", rec.Body.String(), err)
	}
	return rec.Code, body, usage
}

func field[T any](t *testing.T, body map[string]json.RawMessage, name string) T {
	t.Helper()
	raw, ok := body[name]
	if !ok {
		t.Fatalf("field %q missing in %v", name, body)
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("field %q = %s: %v", name, raw, err)
	}
	return v
}

func TestKeyInfoUnboundKeyWithNoScopes(t *testing.T) {
	code, body, _ := getKeyInfo(t, &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{
		KeyPrefix:         "a1b2c3d4",
		RequestsThisMonth: 12,
	}})
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if got := field[string](t, body, "kind"); got != "scoped" {
		t.Errorf("kind = %q", got)
	}
	if got := field[string](t, body, "keyPrefix"); got != "a1b2c3d4" {
		t.Errorf("keyPrefix = %q", got)
	}
	for _, name := range []string{"scopes", "endpointAllowlist", "endpointDenylist"} {
		if got := string(body[name]); got != "[]" {
			t.Errorf("%s = %s, want []", name, got)
		}
	}
	for _, name := range []string{"clientIds", "userBinding", "monthlyLimit"} {
		if got := string(body[name]); got != "null" {
			t.Errorf("%s = %s, want null", name, got)
		}
	}
	if got := field[int](t, body, "requestsThisMonth"); got != 12 {
		t.Errorf("requestsThisMonth = %d", got)
	}
	if len(body) != 9 {
		t.Errorf("response has %d fields, want 9: %v", len(body), body)
	}
}

func TestKeyInfoListsScopesClientsAndLimit(t *testing.T) {
	_, body, _ := getKeyInfo(t, &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{
		Scopes:            []string{"entity:read", "roll:write"},
		ScopedClientIDs:   []string{"fvtt_a", "fvtt_b"},
		ScopedClientID:    "fvtt_a",
		MonthlyLimit:      5000,
		MonthlyLimitSet:   true,
		EndpointAllowlist: []string{"/get"},
		EndpointDenylist:  []string{"/delete"},
	}})
	if got := string(body["scopes"]); got != `["entity:read","roll:write"]` {
		t.Errorf("scopes = %s", got)
	}
	if got := string(body["clientIds"]); got != `["fvtt_a","fvtt_b"]` {
		t.Errorf("clientIds = %s", got)
	}
	if got := field[int64](t, body, "monthlyLimit"); got != 5000 {
		t.Errorf("monthlyLimit = %d", got)
	}
	if got := string(body["endpointAllowlist"]); got != `["/get"]` {
		t.Errorf("endpointAllowlist = %s", got)
	}
	if got := string(body["endpointDenylist"]); got != `["/delete"]` {
		t.Errorf("endpointDenylist = %s", got)
	}
}

func TestKeyInfoSingularClientID(t *testing.T) {
	_, body, _ := getKeyInfo(t, &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{
		ScopedClientID: "fvtt_only",
	}})
	if got := string(body["clientIds"]); got != `["fvtt_only"]` {
		t.Errorf("clientIds = %s", got)
	}
}

func TestKeyInfoMonthlyLimitZeroIsALimit(t *testing.T) {
	_, body, _ := getKeyInfo(t, &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{
		MonthlyLimitSet: true,
	}})
	if got := string(body["monthlyLimit"]); got != "0" {
		t.Errorf("monthlyLimit = %s, want 0", got)
	}
}

func TestKeyInfoUserBindingForEveryClient(t *testing.T) {
	_, body, _ := getKeyInfo(t, &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{
		ScopedUserID: "Xb3kP9qL2mN8vR1t",
	}})
	if got := string(body["userBinding"]); got != `{"userId":"Xb3kP9qL2mN8vR1t","perClient":null}` {
		t.Errorf("userBinding = %s", got)
	}
}

func TestKeyInfoUserBindingPerClient(t *testing.T) {
	_, body, _ := getKeyInfo(t, &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{
		ScopedUserIDs: map[string]string{"fvtt_a": "userA", "fvtt_b": "userB"},
	}})
	if got := string(body["userBinding"]); got != `{"userId":null,"perClient":{"fvtt_a":"userA","fvtt_b":"userB"}}` {
		t.Errorf("userBinding = %s", got)
	}
}

func TestKeyInfoRefusesSessionAuth(t *testing.T) {
	code, body, _ := getKeyInfo(t, &helpers.RequestContext{MasterAPIKey: "hash", IsSessionAuth: true})
	if code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", code)
	}
	if got := field[string](t, body, "error"); got != "A scoped API key is required for API calls. Create one from your dashboard." {
		t.Errorf("error = %q", got)
	}
}

func TestKeyInfoIgnoresEndpointRulesAndUsage(t *testing.T) {
	code, _, usage := getKeyInfo(t, &helpers.RequestContext{ScopedKey: &helpers.ScopedKeyInfo{
		EndpointAllowlist: []string{"/get"},
		EndpointDenylist:  []string{"/key"},
	}})
	if code != http.StatusOK {
		t.Fatalf("status = %d, want 200", code)
	}
	if usage != 0 {
		t.Errorf("usage middleware ran %d times, want 0", usage)
	}
}
