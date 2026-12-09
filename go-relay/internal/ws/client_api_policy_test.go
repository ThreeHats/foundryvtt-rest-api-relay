package ws

// Tests for the /ws/api authorization gate. The client WebSocket API has no
// chi router and no HTTP auth middleware, so it carries the key's policy on
// the connection and applies the same scope and endpoint checks the HTTP
// routes and POST /batch apply.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/gorilla/websocket"
)

func TestClientKeyPolicyPermits(t *testing.T) {
	tests := []struct {
		name    string
		policy  *clientKeyPolicy
		action  string
		wantErr string
	}{
		{
			name:   "a scoped key with every scope may run any known action",
			policy: &clientKeyPolicy{principal: PrincipalScopedKey, scopes: model.AllScopes},
			action: "execute-js",
		},
		{
			// The zero value is the deny-all policy: an unrecognized principal
			// must never inherit unrestricted authority.
			name:    "an unknown principal is refused",
			policy:  &clientKeyPolicy{},
			action:  "world-info",
			wantErr: "missing required scope",
		},
		{
			name:    "a nil policy is refused",
			policy:  nil,
			action:  "world-info",
			wantErr: "missing required scope",
		},
		{
			name:    "an unknown action is refused",
			policy:  &clientKeyPolicy{principal: PrincipalScopedKey, scopes: model.AllScopes},
			action:  "not-a-real-action",
			wantErr: "no scope mapping",
		},
		{
			// The heart of the fix: an EMPTY scope list on a scoped key must
			// deny, not read as unrestricted.
			name:    "a scoped key with no scopes is refused",
			policy:  &clientKeyPolicy{principal: PrincipalScopedKey},
			action:  "world-info",
			wantErr: "missing required scope",
		},
		{
			name:    "a scoped key without the action's scope is refused",
			policy:  &clientKeyPolicy{principal: PrincipalScopedKey, scopes: []string{model.ScopeEntityRead}},
			action:  "delete",
			wantErr: "missing required scope \"entity:write\"",
		},
		{
			name:   "a scoped key with the action's scope is permitted",
			policy: &clientKeyPolicy{principal: PrincipalScopedKey, scopes: []string{model.ScopeEntityWrite}},
			action: "delete",
		},
		{
			// environment-export dumps every world setting and is deliberately
			// outside the default scopes.
			name:    "a default-scoped key cannot run environment-export",
			policy:  &clientKeyPolicy{principal: PrincipalScopedKey, scopes: model.DefaultScopes},
			action:  "environment-export",
			wantErr: "missing required scope \"environment:export\"",
		},
		{
			// apply-patch relies on the module's macro:write guard, which the
			// module can only apply when the relay stamps _scopes.
			name:    "a read-only key cannot run apply-patch",
			policy:  &clientKeyPolicy{principal: PrincipalScopedKey, scopes: model.DefaultScopes},
			action:  "apply-patch",
			wantErr: "missing required scope \"entity:write\"",
		},
		{
			name:    "the endpoint denylist refuses the action's route",
			policy:  &clientKeyPolicy{principal: PrincipalScopedKey, scopes: []string{model.ScopeExecuteJS}, endpointDenylist: []string{"/execute-js"}},
			action:  "execute-js",
			wantErr: "not permitted to call /execute-js",
		},
		{
			name:    "the endpoint allowlist refuses a route it omits",
			policy:  &clientKeyPolicy{principal: PrincipalScopedKey, scopes: []string{model.ScopeWorldInfo, model.ScopeRollRead}, endpointAllowlist: []string{"/world-info"}},
			action:  "rolls",
			wantErr: "not permitted to call /rolls",
		},
		{
			name:   "the endpoint allowlist permits a route it names",
			policy: &clientKeyPolicy{principal: PrincipalScopedKey, scopes: []string{model.ScopeWorldInfo}, endpointAllowlist: []string{"/world-info"}},
			action: "world-info",
		},
		{
			// A parameterized route has a template here and a concrete path over
			// HTTP. Both transports must read the same rule.
			name:    "the endpoint denylist refuses a parameterized route",
			policy:  &clientKeyPolicy{principal: PrincipalScopedKey, scopes: []string{model.ScopeEntityRead}, endpointDenylist: []string{"/tables/{tableId}"}},
			action:  "get-table",
			wantErr: "not permitted to call /tables/{tableId}",
		},
		{
			name:   "the endpoint allowlist permits a parameterized route",
			policy: &clientKeyPolicy{principal: PrincipalScopedKey, scopes: []string{model.ScopeEntityRead}, endpointAllowlist: []string{"/tables/{tableId}"}},
			action: "get-table",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.policy.permits(tc.action)
			if tc.wantErr == "" {
				if got != "" {
					t.Fatalf("got %q, want the action to be permitted", got)
				}
				return
			}
			if !strings.Contains(got, tc.wantErr) {
				t.Fatalf("got %q, want it to contain %q", got, tc.wantErr)
			}
		})
	}
}

// TestClientKeyPolicyEveryActionUnderAllScopes proves the gate does not block
// a key that holds every scope, on any action the relay can tunnel.
func TestClientKeyPolicyEveryActionUnderAllScopes(t *testing.T) {
	p := &clientKeyPolicy{principal: PrincipalScopedKey, scopes: model.AllScopes}
	for action := range PendingRequestTypes {
		if denied := p.permits(action); denied != "" {
			t.Errorf("action %q refused for a key with every scope: %s", action, denied)
		}
	}
}

func TestClientKeyPolicyUserIDForClient(t *testing.T) {
	unbound := &clientKeyPolicy{principal: PrincipalScopedKey, scopes: model.AllScopes}
	if id := unbound.userIDForClient("world-a"); id != "" {
		t.Fatalf("no user binding: got %q, want an empty ID", id)
	}
	if id := (*clientKeyPolicy)(nil).userIDForClient("world-a"); id != "" {
		t.Fatalf("nil policy: got %q, want an empty ID", id)
	}

	global := &clientKeyPolicy{principal: PrincipalScopedKey, scopedUserID: "u1"}
	if id := global.userIDForClient("world-a"); id != "u1" {
		t.Fatalf("global binding: got %q, want u1", id)
	}

	perClient := &clientKeyPolicy{principal: PrincipalScopedKey, scopedUserID: "global", scopedUserIDs: map[string]string{"world-a": "u1"}}
	if id := perClient.userIDForClient("world-a"); id != "u1" {
		t.Fatalf("per-client hit: got %q, want u1", id)
	}
	// As in 3.x: a client with no entry has no binding. It does not get the
	// single binding of the key.
	if id := perClient.userIDForClient("world-b"); id != "" {
		t.Fatalf("per-client miss: got %q, want an empty ID", id)
	}
}

func TestPolicyFromValidation(t *testing.T) {
	// Fail closed: a nil validation, an invalid one, a connection token, and
	// one whose principal the relay does not recognize all grant nothing.
	for name, v := range map[string]*APIKeyValidation{
		"nil validation":     nil,
		"invalid validation": {Valid: false, Principal: PrincipalScopedKey},
		"connection token":   {Valid: true, MasterAPIKey: "acct", Principal: PrincipalConnectionToken},
		"unknown principal":  {Valid: true, MasterAPIKey: "acct"},
	} {
		p := policyFromValidation(v)
		if len(p.scopes) != 0 {
			t.Errorf("%s: got scopes %v, want none", name, p.scopes)
		}
		if denied := p.permits("world-info"); denied == "" {
			t.Errorf("%s: world-info was permitted", name)
		}
	}

	p := policyFromValidation(&APIKeyValidation{
		Valid: true, Principal: PrincipalScopedKey,
		Scopes:           []string{model.ScopeWorldInfo},
		EndpointDenylist: []string{"/world-info"},
	})
	if p.principal != PrincipalScopedKey || len(p.scopes) != 1 || len(p.endpointDenylist) != 1 {
		t.Fatalf("scoped policy not carried across: %+v", p)
	}
	// A scoped key with an empty list denies everything.
	empty := policyFromValidation(&APIKeyValidation{Valid: true, Principal: PrincipalScopedKey})
	if denied := empty.permits("world-info"); denied == "" {
		t.Fatal("a scoped key with no scopes must deny")
	}
}

// ── end-to-end over a real /ws/api connection ───────────────────────────────

// clientAPIRig starts a Foundry-side relay client and a /ws/api endpoint
// authenticated by the given validation.
type clientAPIRig struct {
	mgr      *ClientManager
	pending  *PendingRequests
	clientID string
	forwards chan map[string]any
	consumer *websocket.Conn
}

func newClientAPIRig(t *testing.T, clientID string, validation *APIKeyValidation) *clientAPIRig {
	t.Helper()
	return newClientAPIRigWithSessions(t, clientID, validation, nil)
}

func newClientAPIRigWithSessions(t *testing.T, clientID string, validation *APIKeyValidation, sessions *InteractiveSessionManager) *clientAPIRig {
	t.Helper()
	return newClientAPIRigWithConfig(t, clientID, validation, &ClientAPIConfig{InteractiveSessions: sessions})
}

// newClientAPIRigWithConfig fills PingInterval and ValidateAPIKey of cfg.
func newClientAPIRigWithConfig(t *testing.T, clientID string, validation *APIKeyValidation, cfg *ClientAPIConfig) *clientAPIRig {
	t.Helper()

	mgr := NewClientManager(nil, "client-api-test")
	pending := NewPendingRequests()
	rig := &clientAPIRig{mgr: mgr, pending: pending, clientID: clientID, forwards: make(chan map[string]any, 8)}

	// The Foundry module side.
	up := websocket.Upgrader{}
	foundrySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("relay upgrade failed: %v", err)
			return
		}
		if _, err := mgr.AddClient(conn, clientID, validation.MasterAPIKey, "", "w", "W", "13", "dnd5e", "DnD5e", "3.0.0", "", ""); err != nil {
			t.Errorf("AddClient failed: %v", err)
		}
	}))
	t.Cleanup(foundrySrv.Close)

	foundryConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(foundrySrv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("foundry dial failed: %v", err)
	}
	t.Cleanup(func() { foundryConn.Close() })
	go func() {
		for {
			var m map[string]any
			if err := foundryConn.ReadJSON(&m); err != nil {
				return
			}
			rig.forwards <- m
		}
	}()

	deadline := time.Now().Add(2 * time.Second)
	for mgr.GetClient(clientID) == nil {
		if time.Now().After(deadline) {
			t.Fatal("relay client never registered")
		}
		time.Sleep(5 * time.Millisecond)
	}

	// The consumer-facing /ws/api side.
	cfg.PingInterval = time.Minute
	cfg.ValidateAPIKey = func(string) (*APIKeyValidation, error) { return validation, nil }
	apiSrv := httptest.NewServer(HandleClientAPIConnection(mgr, pending, cfg))
	t.Cleanup(apiSrv.Close)

	consumer, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(apiSrv.URL, "http")+"/ws/api?clientId="+clientID, nil)
	if err != nil {
		t.Fatalf("consumer dial failed: %v", err)
	}
	t.Cleanup(func() { consumer.Close() })
	rig.consumer = consumer

	if err := consumer.WriteJSON(map[string]any{"type": "auth", "token": "a-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}
	welcome := rig.read(t)
	if welcome["type"] != "connected" {
		t.Fatalf("welcome = %v", welcome)
	}
	return rig
}

func (rig *clientAPIRig) read(t *testing.T) map[string]any {
	t.Helper()
	rig.consumer.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, raw, err := rig.consumer.ReadMessage()
	if err != nil {
		t.Fatalf("consumer read failed: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("consumer message is not JSON: %v (%s)", err, raw)
	}
	return m
}

// assertNoForward proves nothing reached the Foundry module.
func (rig *clientAPIRig) assertNoForward(t *testing.T) {
	t.Helper()
	select {
	case m := <-rig.forwards:
		t.Fatalf("the module unexpectedly received: %v", m)
	case <-time.After(150 * time.Millisecond):
	}
}

func scopedValidation(scopes ...string) *APIKeyValidation {
	return &APIKeyValidation{
		Valid: true, UserID: 7, MasterAPIKey: "acct-ws",
		Principal: PrincipalScopedKey, Scopes: scopes,
	}
}

// TestClientAPIRefusesActionOutsideScopes is the /ws/api half of the scope
// fix: a read-only key must not reach a write action over this transport.
func TestClientAPIRefusesActionOutsideScopes(t *testing.T) {
	rig := newClientAPIRig(t, "ws-scope-world", scopedValidation(model.ScopeEntityRead))

	if err := rig.consumer.WriteJSON(map[string]any{"type": "delete", "requestId": "r1", "uuid": "Actor.abc"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if got["type"] != "delete-result" {
		t.Fatalf("reply type = %v", got["type"])
	}
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, "missing required scope") {
		t.Fatalf("error = %v, want a scope refusal", got["error"])
	}
	rig.assertNoForward(t)
}

// TestClientAPIRefusesEnvironmentExportForDefaultScopes pins the deliberate
// exclusion on this transport.
func TestClientAPIRefusesEnvironmentExportForDefaultScopes(t *testing.T) {
	rig := newClientAPIRig(t, "ws-env-world", scopedValidation(model.DefaultScopes...))

	if err := rig.consumer.WriteJSON(map[string]any{"type": "environment-export", "requestId": "r1"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, "environment:export") {
		t.Fatalf("error = %v, want the environment:export refusal", got["error"])
	}
	rig.assertNoForward(t)
}

// TestClientAPIStampsRelayScopes proves the forwarded payload carries the
// relay's own scope list and drops any the caller supplied. The module reads
// an absent _scopes as a master key, so a caller-controlled value is a
// privilege escalation.
func TestClientAPIStampsRelayScopes(t *testing.T) {
	rig := newClientAPIRig(t, "ws-stamp-world", scopedValidation(model.ScopeWorldInfo))

	if err := rig.consumer.WriteJSON(map[string]any{
		"type": "world-info", "requestId": "r1",
		"_scopes": []string{"execute-js", "entity:write"},
	}); err != nil {
		t.Fatalf("send failed: %v", err)
	}

	select {
	case forwarded := <-rig.forwards:
		raw, ok := forwarded["_scopes"].([]any)
		if !ok {
			t.Fatalf("_scopes missing or not a list: %v", forwarded["_scopes"])
		}
		if len(raw) != 1 || raw[0] != model.ScopeWorldInfo {
			t.Fatalf("_scopes = %v, want only %q", raw, model.ScopeWorldInfo)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the module never received the forwarded message")
	}
}

// TestClientAPIRefusesAnEndpointOnTheDenylist proves the endpoint policy
// reaches this transport too.
func TestClientAPIRefusesAnEndpointOnTheDenylist(t *testing.T) {
	v := scopedValidation(model.ScopeExecuteJS)
	v.EndpointDenylist = []string{"/execute-js"}
	rig := newClientAPIRig(t, "ws-deny-world", v)

	if err := rig.consumer.WriteJSON(map[string]any{"type": "execute-js", "requestId": "r1", "script": "return 1"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, "not permitted to call /execute-js") {
		t.Fatalf("error = %v, want the endpoint refusal", got["error"])
	}
	rig.assertNoForward(t)
}

// TestClientAPIRefusesAConnectionToken proves /ws/api closes with 4002 for a
// connection token. The token holds no scope list and no client allowlist,
// thus it must not reach other worlds of the account over this transport.
func TestClientAPIRefusesAConnectionToken(t *testing.T) {
	mgr := NewClientManager(nil, "client-api-token-test")
	connectFoundryClient(t, mgr, "world-a", "acct-ws")
	connectFoundryClient(t, mgr, "world-b", "acct-ws")

	apiKeyCalled := false
	cfg := &ClientAPIConfig{
		PingInterval: time.Minute,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "acct-ws", "", "token", 7, "world-a", nil
		},
		ValidateAPIKey: func(string) (*APIKeyValidation, error) {
			apiKeyCalled = true
			return &APIKeyValidation{Valid: true, MasterAPIKey: "acct-ws", Principal: PrincipalScopedKey, Scopes: model.AllScopes}, nil
		},
	}

	for _, world := range []string{"world-a", "world-b", ""} {
		_, resolved, _, _, errMsg, _ := clientAPIResolveAndValidate(mgr, cfg, "a-connection-token", world)
		if errMsg != clientAPIConnectionTokenRefusal || resolved != "" {
			t.Fatalf("clientId %q: got (%q, %q), want the connection-token refusal", world, resolved, errMsg)
		}
	}
	if apiKeyCalled {
		t.Fatal("a connection token fell through to the API key validator")
	}

	srv := httptest.NewServer(HandleClientAPIConnection(mgr, NewPendingRequests(), cfg))
	t.Cleanup(srv.Close)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http")+"/ws/api?clientId=world-b", nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.WriteJSON(map[string]any{"type": "auth", "token": "a-connection-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, _, err = conn.ReadMessage()
	var closeErr *websocket.CloseError
	if !errors.As(err, &closeErr) || closeErr.Code != 4002 || !strings.Contains(closeErr.Text, "use a scoped API key") {
		t.Fatalf("auth reply = %v, want close 4002 that asks for a scoped API key", err)
	}
}

// TestClientAPIRefusesAnUnknownPrincipal proves a validation the relay cannot
// place grants nothing, rather than inheriting unrestricted authority.
func TestClientAPIRefusesAnUnknownPrincipal(t *testing.T) {
	rig := newClientAPIRig(t, "ws-unknown-world", &APIKeyValidation{
		Valid: true, UserID: 7, MasterAPIKey: "acct-ws",
	})

	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r1"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, "missing required scope") {
		t.Fatalf("error = %v, want a scope refusal", got["error"])
	}
	rig.assertNoForward(t)
}

// TestClientAPIRefusesSubscribeWithoutTheScope proves event channels over
// /ws/api need the same scope as the HTTP SSE routes.
func TestClientAPIRefusesSubscribeWithoutTheScope(t *testing.T) {
	rig := newClientAPIRig(t, "ws-sub-world", scopedValidation(model.ScopeEntityRead))

	if err := rig.consumer.WriteJSON(map[string]any{"type": "subscribe", "channel": "chat-events", "requestId": "r1"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, model.ScopeEventsSubscribe) {
		t.Fatalf("error = %v, want the events:subscribe refusal", got["error"])
	}
}

// TestClientAPIRefusesInteractiveSessionWithoutSheetInteract proves an
// interactive sheet session needs sheet:interact. It forwards clicks and
// keystrokes into a sheet the module renders with GM rights, thus the
// read-only sheet:read of GET /sheet is not enough.
func TestClientAPIRefusesInteractiveSessionWithoutSheetInteract(t *testing.T) {
	rig := newClientAPIRig(t, "ws-interactive-world", scopedValidation(model.ScopeSheetRead))

	if err := rig.consumer.WriteJSON(map[string]any{"type": "interactive-session-start", "uuid": "Actor.abc"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if got["type"] != "interactive-session-error" {
		t.Fatalf("reply type = %v", got["type"])
	}
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, model.ScopeSheetInteract) {
		t.Fatalf("error = %v, want the sheet:interact refusal", got["error"])
	}
	rig.assertNoForward(t)
}

// TestClientAPIRefusesInteractiveInputWithoutSheetInteract proves the input
// path checks the scope too, thus a key that loses the scope mid-session stops
// driving the sheet. Session ownership alone is not authorization.
func TestClientAPIRefusesInteractiveInputWithoutSheetInteract(t *testing.T) {
	rig := newClientAPIRig(t, "ws-input-world", scopedValidation(model.ScopeSheetRead))

	if err := rig.consumer.WriteJSON(map[string]any{
		"type": "interactive-input", "sessionId": "is_whatever", "action": "click", "x": 1, "y": 2,
	}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, model.ScopeSheetInteract) {
		t.Fatalf("error = %v, want the sheet:interact refusal", got["error"])
	}
	rig.assertNoForward(t)
}

// TestClientAPIRefusesEndingAnotherConnectionsSession covers the cross-tenant
// hole: the session map is global, thus a connection that does not own the
// session must not end it.
func TestClientAPIRefusesEndingAnotherConnectionsSession(t *testing.T) {
	sessions := NewInteractiveSessionManager(3)
	rig := newClientAPIRigWithSessions(t, "ws-end-world", scopedValidation(model.ScopeSheetInteract), sessions)

	// A session owned by somebody else: another consumer connection.
	victimID, err := sessions.CreateSession("ws-end-world", "other-acct", "other-consumer", nil, InteractiveSessionMetadata{})
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	if err := rig.consumer.WriteJSON(map[string]any{"type": "interactive-session-end", "sessionId": victimID}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if got["type"] != "interactive-session-error" {
		t.Fatalf("reply = %v, want an error", got)
	}
	if sessions.GetSession(victimID) == nil {
		t.Fatal("another connection ended a session it does not own")
	}
	rig.assertNoForward(t)
}

// TestClientAPIAppliesActionParamRules proves the parameter registry reaches
// this transport: a Macro created over /ws/api needs macro:write, exactly as
// it does over HTTP and inside POST /batch.
func TestClientAPIAppliesActionParamRules(t *testing.T) {
	rig := newClientAPIRig(t, "ws-params-world", scopedValidation(model.ScopeEntityWrite))

	if err := rig.consumer.WriteJSON(map[string]any{
		"type": "create", "requestId": "r1", "entityType": "Macro",
		"data": map[string]any{"name": "x", "command": "console.log(1)"},
	}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, model.ScopeMacroWrite) {
		t.Fatalf("error = %v, want the macro:write refusal", got["error"])
	}
	rig.assertNoForward(t)
}

// TestClientAPIEnforcesTheFogUsersCap proves the fog users cap reaches this
// transport. The module repaints a scene-size fog image for each entry, so an
// unbounded array is a denial of service on the connected world.
func TestClientAPIEnforcesTheFogUsersCap(t *testing.T) {
	rig := newClientAPIRig(t, "ws-fog-world", scopedValidation(model.ScopeCanvasWrite))

	users := make([]string, 0, model.MaxFogUsers+1)
	for i := 0; i <= model.MaxFogUsers; i++ {
		users = append(users, fmt.Sprintf("user-%d", i))
	}
	if err := rig.consumer.WriteJSON(map[string]any{
		"type": "reset-fog", "requestId": "r1", "users": users,
	}); err != nil {
		t.Fatalf("send failed: %v", err)
	}

	got := rig.read(t)
	if got["type"] != "reset-fog-result" {
		t.Fatalf("reply type = %v", got["type"])
	}
	want := fmt.Sprintf("%d entries or less", model.MaxFogUsers)
	if errStr, _ := got["error"].(string); !strings.Contains(errStr, want) {
		t.Fatalf("error = %v, want it to contain %q", got["error"], want)
	}
	rig.assertNoForward(t)
}

// ── the client allowlist of a scoped key ────────────────────────────────────

// connectFoundryClient registers one Foundry-side client on the manager.
func connectFoundryClient(t *testing.T, mgr *ClientManager, clientID, apiKey string) {
	t.Helper()
	up := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("relay upgrade failed: %v", err)
			return
		}
		if _, err := mgr.AddClient(conn, clientID, apiKey, "", "w", "W", "13", "dnd5e", "DnD5e", "3.0.0", "", ""); err != nil {
			t.Errorf("AddClient failed: %v", err)
		}
	}))
	t.Cleanup(srv.Close)

	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("foundry dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	deadline := time.Now().Add(2 * time.Second)
	for mgr.GetClient(clientID) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("client %s never registered", clientID)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestClientAPIEnforcesTheClientAllowlist is the /ws/api half of the client
// restriction. The dashboard writes the PLURAL list and this transport must
// read it: a transport that reads only the singular field lets a key delegated
// for one world reach every world of the account over the WebSocket.
func TestClientAPIEnforcesTheClientAllowlist(t *testing.T) {
	mgr := NewClientManager(nil, "client-allowlist-test")
	connectFoundryClient(t, mgr, "world-a", "acct-ws")
	connectFoundryClient(t, mgr, "world-b", "acct-ws")

	v := scopedValidation(model.DefaultScopes...)
	v.ScopedClientIDs = []string{"world-a"}
	cfg := &ClientAPIConfig{ValidateAPIKey: func(string) (*APIKeyValidation, error) { return v, nil }}

	resolve := func(requested string) (string, string, int) {
		_, resolved, _, _, errMsg, status := clientAPIResolveAndValidate(mgr, cfg, "a-token", requested)
		return resolved, errMsg, status
	}

	if got, errMsg, _ := resolve("world-a"); errMsg != "" || got != "world-a" {
		t.Fatalf("the delegated world was refused: %q %q", got, errMsg)
	}

	// The account matches, the world does not. Only this check refuses it.
	if _, errMsg, status := resolve("world-b"); status != http.StatusForbidden {
		t.Fatalf("world-b gave %d %q, want 403", status, errMsg)
	}

	// With no clientId the one allowed world is selected.
	if got, errMsg, _ := resolve(""); got != "world-a" || errMsg != "" {
		t.Fatalf("auto-resolve gave %q %q, want world-a", got, errMsg)
	}

	// Auto-resolve sees only the allowed worlds, thus a key restricted to an
	// offline world never falls through to a connected one.
	v.ScopedClientIDs = []string{"world-c"}
	if got, _, status := resolve(""); got != "" || status != http.StatusNotFound {
		t.Fatalf("auto-resolve gave %q (%d), want a 404 for the offline world", got, status)
	}

	// Two allowed worlds and no clientId: the caller must name one.
	v.ScopedClientIDs = []string{"world-a", "world-b"}
	if got, _, status := resolve(""); got != "" || status != http.StatusBadRequest {
		t.Fatalf("auto-resolve gave %q (%d), want 400", got, status)
	}

	// No restriction keeps the old behaviour.
	v.ScopedClientIDs = nil
	if got, errMsg, _ := resolve("world-b"); got != "world-b" || errMsg != "" {
		t.Fatalf("an unrestricted key was refused world-b: %q", errMsg)
	}
}

// TestRevalidateClosesOnANarrowedClientAllowlist proves a live socket does not
// keep authority the key no longer holds.
func TestRevalidateClosesOnANarrowedClientAllowlist(t *testing.T) {
	v := scopedValidation(model.DefaultScopes...)
	v.ScopedClientIDs = []string{"world-a"}
	cfg := &ClientAPIConfig{ValidateAPIKey: func(string) (*APIKeyValidation, error) { return v, nil }}

	state := &clientWSState{
		apiKey:       "a-token",
		masterAPIKey: "acct-ws",
		clientID:     "world-a",
		policy:       policyFromValidation(v),
	}
	if reason := revalidateClientAPIState(nil, cfg, state); reason != "" {
		t.Fatalf("the unchanged key closed the session: %s", reason)
	}

	v.ScopedClientIDs = []string{"world-b"}
	if reason := revalidateClientAPIState(nil, cfg, state); reason == "" {
		t.Fatal("a narrowed client allowlist left the session open")
	}
}

func TestClientKeyPolicyCanAccessClient(t *testing.T) {
	unrestricted := &clientKeyPolicy{principal: PrincipalScopedKey}
	if !unrestricted.canAccessClient("anything") {
		t.Fatal("a key with no allowlist must reach every client of the account")
	}
	restricted := &clientKeyPolicy{principal: PrincipalScopedKey, scopedClientIDs: []string{"a", "b"}}
	if !restricted.canAccessClient("a") || !restricted.canAccessClient("b") {
		t.Fatal("an allowed client was refused")
	}
	if restricted.canAccessClient("c") {
		t.Fatal("a client outside the allowlist was permitted")
	}
	// The singular field is the older shape and must still bind.
	singular := policyFromValidation(&APIKeyValidation{
		Valid: true, Principal: PrincipalScopedKey, ScopedClientID: "only",
	})
	if !singular.canAccessClient("only") || singular.canAccessClient("other") {
		t.Fatal("the singular field no longer restricts the key")
	}
}
