package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/gorilla/websocket"
)

// ── test rig ────────────────────────────────────────────────────────────────
//
// Real gorilla WebSocket connections registered through ClientManager.AddClient
// stand in for connected Foundry worlds; the dialing side plays the module,
// receiving forwarded payloads on a channel and (optionally) resolving pending
// requests like the module's "<type>-result" replies would.

type wsRig struct {
	srv *httptest.Server
	mgr *ws.ClientManager
}

type testFoundry struct {
	clientID string
	msgs     chan map[string]any
}

func newWSRig(t *testing.T, mgr *ws.ClientManager) *wsRig {
	t.Helper()
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade failed: %v", err)
			return
		}
		id := r.URL.Query().Get("id")
		key := r.URL.Query().Get("key")
		features := ws.ParseFeatures(r.URL.Query().Get("features"))
		if _, err := mgr.AddClientWithToken(conn, id, key, "", 0, "w-"+id, "World "+id, "13", "dnd5e", "DnD5e", "3.0.0", "", "", features); err != nil {
			t.Errorf("AddClient(%s) failed: %v", id, err)
		}
	}))
	t.Cleanup(srv.Close)
	return &wsRig{srv: srv, mgr: mgr}
}

// connect registers a fake Foundry world under the given clientID/apiKey and
// returns a handle receiving every payload the relay forwards to it.
func (rig *wsRig) connect(t *testing.T, clientID, apiKey string) *testFoundry {
	t.Helper()
	return rig.connectWith(t, clientID, apiKey, "")
}

// connectModule4 connects a world whose module names the 4.0.0 features. The
// relay sends the actions that 4.0.0 added only to such a world.
func (rig *wsRig) connectModule4(t *testing.T, clientID, apiKey string) *testFoundry {
	t.Helper()
	return rig.connectWith(t, clientID, apiKey, ws.FeatureUploadChunk)
}

func (rig *wsRig) connectWith(t *testing.T, clientID, apiKey, features string) *testFoundry {
	t.Helper()
	url := "ws" + strings.TrimPrefix(rig.srv.URL, "http") + "/?id=" + clientID + "&key=" + apiKey
	if features != "" {
		url += "&features=" + features
	}
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })

	tf := &testFoundry{clientID: clientID, msgs: make(chan map[string]any, 16)}
	go func() {
		defer close(tf.msgs)
		for {
			var m map[string]any
			if err := conn.ReadJSON(&m); err != nil {
				return
			}
			tf.msgs <- m
		}
	}()

	// AddClient runs in the server handler goroutine; wait until registered.
	deadline := time.Now().Add(2 * time.Second)
	for rig.mgr.GetClient(clientID) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("client %s never registered", clientID)
		}
		time.Sleep(5 * time.Millisecond)
	}
	return tf
}

// respondOnce emulates the Foundry module: it resolves the next forwarded
// request with a JSON payload echoing which world answered.
func respondOnce(pending *ws.PendingRequests, tf *testFoundry) {
	go func() {
		m, ok := <-tf.msgs
		if !ok {
			return
		}
		reqID, _ := m["requestId"].(string)
		pending.Resolve(reqID, http.StatusOK, map[string]any{"answeredBy": tf.clientID})
	}()
}

// assertNoMessage asserts the fake world received no forwarded payload.
func assertNoMessage(t *testing.T, tf *testFoundry) {
	t.Helper()
	time.Sleep(50 * time.Millisecond)
	select {
	case m, ok := <-tf.msgs:
		if ok {
			t.Fatalf("world %s unexpectedly received: %v", tf.clientID, m)
		}
	default:
	}
}

func withReqCtx(r *http.Request, rc *helpers.RequestContext) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc))
}

// scopedTestCtx mimics the auth middleware: the plural list always mirrors the
// singular field (ApiKey.GetScopedClientIDs falls back to the singular).
func scopedTestCtx(masterKey string, scopedClients ...string) *helpers.RequestContext {
	rc := &helpers.RequestContext{MasterAPIKey: masterKey}
	if len(scopedClients) > 0 {
		rc.ScopedKey = &helpers.ScopedKeyInfo{
			KeyPrefix:       "testpref",
			ScopedClientIDs: scopedClients,
			Scopes:          []string{"*"},
		}
		if len(scopedClients) == 1 {
			rc.ScopedKey.ScopedClientID = scopedClients[0]
		}
	}
	return rc
}

func errorField(t *testing.T, body []byte) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, body)
	}
	s, _ := m["error"].(string)
	return s
}

// runScopedMatrix drives the shared scoped-key access matrix against a
// bespoke handler. buildReq must construct a request for the given clientId
// query value ("" = omitted).
func runScopedMatrix(t *testing.T, pending *ws.PendingRequests,
	handler http.HandlerFunc, buildReq func(clientID string) *http.Request,
	worldA, worldB *testFoundry) {
	t.Helper()

	t.Run("out-of-scope explicit clientId is 403 and never reaches the world", func(t *testing.T) {
		r := withReqCtx(buildReq(worldB.clientID), scopedTestCtx("master1", worldA.clientID))
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
		}
		if e := errorField(t, w.Body.Bytes()); !strings.Contains(e, "not authorized for this client") {
			t.Fatalf("error = %q", e)
		}
		assertNoMessage(t, worldB)
	})

	t.Run("in-scope explicit clientId round-trips", func(t *testing.T) {
		respondOnce(pending, worldA)
		r := withReqCtx(buildReq(worldA.clientID), scopedTestCtx("master1", worldA.clientID))
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), worldA.clientID) {
			t.Fatalf("response not answered by %s: %s", worldA.clientID, w.Body.String())
		}
	})

	t.Run("auto-resolve filters to the scoped world", func(t *testing.T) {
		// Key scoped to world A only; both A and B connected under master1.
		respondOnce(pending, worldA)
		r := withReqCtx(buildReq(""), scopedTestCtx("master1", worldA.clientID))
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), worldA.clientID) {
			t.Fatalf("auto-resolve targeted the wrong world: %s", w.Body.String())
		}
		assertNoMessage(t, worldB)
	})

	t.Run("unscoped key with multiple clients gets the uniform 400 guard", func(t *testing.T) {
		r := withReqCtx(buildReq(""), scopedTestCtx("master1"))
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
		}
		if e := errorField(t, w.Body.Bytes()); !strings.Contains(e, "Multiple clients connected") {
			t.Fatalf("error = %q, want multiple-clients guard", e)
		}
	})

	t.Run("multi-world key with no clientId and multiple in-scope clients gets 400", func(t *testing.T) {
		r := withReqCtx(buildReq(""), scopedTestCtx("master1", worldA.clientID, worldB.clientID))
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
		}
	})
}

// ── bespoke endpoint matrices ───────────────────────────────────────────────

func TestSheetHandlerScopedAccess(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	worldA := rig.connect(t, "sheet-world-a", "master1")
	worldB := rig.connect(t, "sheet-world-b", "master1")

	handler := sheetHandler(mgr, pending)
	buildReq := func(clientID string) *http.Request {
		url := "/sheet?uuid=Actor.abc"
		if clientID != "" {
			url += "&clientId=" + clientID
		}
		return httptest.NewRequest(http.MethodGet, url, nil)
	}
	runScopedMatrix(t, pending, handler, buildReq, worldA, worldB)
}

func TestSceneImageHandlerScopedAccess(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	worldA := rig.connect(t, "scene-world-a", "master1")
	worldB := rig.connect(t, "scene-world-b", "master1")

	handler := sceneImageHandler(mgr, pending)
	buildReq := func(clientID string) *http.Request {
		url := "/scene/image"
		if clientID != "" {
			url += "?clientId=" + clientID
		}
		return httptest.NewRequest(http.MethodGet, url, nil)
	}
	runScopedMatrix(t, pending, handler, buildReq, worldA, worldB)
}

// TestSceneImageUserBinding: a key bound to a Foundry user must render through
// that user's vision only: the caller cannot supply a different userId (e.g.
// the GM) or a token selection to leak fog/hidden-token state, while unbound
// keys keep the passthrough behavior.
func TestSceneImageUserBinding(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "scene-bind-world", "master1")

	handler := sceneImageHandler(mgr, pending)
	captured := make(chan map[string]any, 4)
	go func() {
		for m := range world.msgs {
			captured <- m
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}
	}()

	render := func(rc *helpers.RequestContext) map[string]any {
		t.Helper()
		r := withReqCtx(httptest.NewRequest(http.MethodGet,
			"/scene/image?userId=gm-user&tokens=hidden-token-1&actorUuid=Actor.hidden-actor", nil), rc)
		w := httptest.NewRecorder()
		handler(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
		}
		select {
		case m := <-captured:
			return m
		case <-time.After(2 * time.Second):
			t.Fatal("no payload forwarded to the world")
			return nil
		}
	}

	t.Run("user-bound key overrides caller userId and drops tokens", func(t *testing.T) {
		rc := scopedTestCtx("master1", "scene-bind-world")
		rc.ScopedKey.ScopedUserID = "player-user"
		m := render(rc)
		if m["userId"] != "player-user" {
			t.Fatalf("forwarded userId = %v, want the bound player-user", m["userId"])
		}
		if _, ok := m["tokens"]; ok {
			t.Fatalf("caller-supplied tokens leaked through for a user-bound key: %v", m["tokens"])
		}
		if _, ok := m["actorUuid"]; ok {
			t.Fatalf("caller-supplied actorUuid leaked through for a user-bound key: %v", m["actorUuid"])
		}
	})

	t.Run("per-client user binding is honored", func(t *testing.T) {
		rc := scopedTestCtx("master1", "scene-bind-world")
		rc.ScopedKey.ScopedUserIDs = map[string]string{"scene-bind-world": "player-two"}
		m := render(rc)
		if m["userId"] != "player-two" {
			t.Fatalf("forwarded userId = %v, want player-two", m["userId"])
		}
		if _, ok := m["tokens"]; ok {
			t.Fatalf("tokens leaked through for a per-client-bound key: %v", m["tokens"])
		}
		if _, ok := m["actorUuid"]; ok {
			t.Fatalf("actorUuid leaked through for a per-client-bound key: %v", m["actorUuid"])
		}
	})

	t.Run("unbound key keeps passthrough behavior", func(t *testing.T) {
		m := render(scopedTestCtx("master1", "scene-bind-world"))
		if m["userId"] != "gm-user" || m["tokens"] != "hidden-token-1" || m["actorUuid"] != "Actor.hidden-actor" {
			t.Fatalf("unbound key params changed: userId=%v tokens=%v actorUuid=%v", m["userId"], m["tokens"], m["actorUuid"])
		}
	})
}

func TestUploadHandlerScopedAccess(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	worldA := rig.connect(t, "upload-world-a", "master1")
	worldB := rig.connect(t, "upload-world-b", "master1")

	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 500})
	buildReq := func(clientID string) *http.Request {
		url := "/upload"
		if clientID != "" {
			url += "?clientId=" + clientID
		}
		body := `{"path":"uploads","filename":"t.txt","fileData":"aGk="}`
		r := httptest.NewRequest(http.MethodPost, url, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		return r
	}
	runScopedMatrix(t, pending, handler, buildReq, worldA, worldB)
}

// The generic CreateAPIRoute path must keep enforcing the same matrix after
// the refactor onto the shared resolver.
func TestGenericRouteScopedAccess(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	worldA := rig.connect(t, "generic-world-a", "master1")
	worldB := rig.connect(t, "generic-world-b", "master1")

	handler := helpers.CreateAPIRoute(mgr, pending, helpers.APIRouteConfig{
		Type:           "world-info",
		OptionalParams: []helpers.ParamDef{clientIDParam()},
	})
	buildReq := func(clientID string) *http.Request {
		url := "/world-info"
		if clientID != "" {
			url += "?clientId=" + clientID
		}
		return httptest.NewRequest(http.MethodGet, url, nil)
	}
	runScopedMatrix(t, pending, handler, buildReq, worldA, worldB)
}

// ── /clients enumeration ────────────────────────────────────────────────────

func clientsListedBy(t *testing.T, mgr *ws.ClientManager, rc *helpers.RequestContext) []string {
	t.Helper()
	handler := clientsHandler(mgr, &config.Config{}, nil) // db only read when a User is attached
	r := withReqCtx(httptest.NewRequest(http.MethodGet, "/clients", nil), rc)
	w := httptest.NewRecorder()
	handler(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	var body struct {
		Total   int `json:"total"`
		Clients []struct {
			ClientID string `json:"clientId"`
		} `json:"clients"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	if body.Total != len(body.Clients) {
		t.Fatalf("total = %d but %d clients listed", body.Total, len(body.Clients))
	}
	ids := make([]string, 0, len(body.Clients))
	for _, c := range body.Clients {
		ids = append(ids, c.ClientID)
	}
	slices.Sort(ids)
	return ids
}

func TestClientsHandlerScopedEnumeration(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	rig.connect(t, "enum-world-a", "master1")
	rig.connect(t, "enum-world-b", "master1")

	// Unscoped master key sees all account worlds.
	got := clientsListedBy(t, mgr, scopedTestCtx("master1"))
	if !slices.Equal(got, []string{"enum-world-a", "enum-world-b"}) {
		t.Fatalf("master key listing = %v", got)
	}

	// Multi-world scoped key must not enumerate out-of-scope account worlds.
	got = clientsListedBy(t, mgr, scopedTestCtx("master1", "enum-world-a", "enum-world-x"))
	if !slices.Equal(got, []string{"enum-world-a"}) {
		t.Fatalf("multi-world scoped listing = %v, want only enum-world-a", got)
	}

	// Singular scoped key keeps its historical filter.
	got = clientsListedBy(t, mgr, scopedTestCtx("master1", "enum-world-b"))
	if !slices.Equal(got, []string{"enum-world-b"}) {
		t.Fatalf("singular scoped listing = %v, want only enum-world-b", got)
	}
}

// ── SSE subscribe ───────────────────────────────────────────────────────────

func TestSSESubscribeScopedAccess(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	rig.connect(t, "sse-world-a", "master1")
	rig.connect(t, "sse-world-b", "master1")
	sseMgr := helpers.NewSSEManager()

	subscribe := func(rc *helpers.RequestContext, clientID string, timeout time.Duration) *httptest.ResponseRecorder {
		url := "/subscribe/rolls"
		if clientID != "" {
			url += "?clientId=" + clientID
		}
		r := withReqCtx(httptest.NewRequest(http.MethodGet, url, nil), rc)
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		r = r.WithContext(ctx)
		w := httptest.NewRecorder()
		sseSubscribeHandler(w, r, mgr, sseMgr, "roll", nil)
		return w
	}

	t.Run("out-of-scope explicit clientId is 403", func(t *testing.T) {
		w := subscribe(scopedTestCtx("master1", "sse-world-a"), "sse-world-b", time.Second)
		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
		}
		if e := errorField(t, w.Body.Bytes()); !strings.Contains(e, "not authorized for this client") {
			t.Fatalf("error = %q", e)
		}
	})

	t.Run("cross-account subscribe is still denied by ownership check", func(t *testing.T) {
		w := subscribe(scopedTestCtx("other-master"), "sse-world-a", time.Second)
		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
		}
		if e := errorField(t, w.Body.Bytes()); !strings.Contains(e, "not authorized for this client ID") {
			t.Fatalf("error = %q", e)
		}
	})

	t.Run("in-scope subscribe streams the connected event", func(t *testing.T) {
		w := subscribe(scopedTestCtx("master1", "sse-world-a"), "sse-world-a", 150*time.Millisecond)
		body := w.Body.String()
		if !strings.Contains(body, "event: connected") || !strings.Contains(body, "sse-world-a") {
			t.Fatalf("expected connected event for sse-world-a, got: %q", body)
		}
	})

	t.Run("scoped key with no clientId auto-resolves to its world", func(t *testing.T) {
		w := subscribe(scopedTestCtx("master1", "sse-world-a"), "", 150*time.Millisecond)
		body := w.Body.String()
		if !strings.Contains(body, "event: connected") || !strings.Contains(body, "sse-world-a") {
			t.Fatalf("expected auto-resolved subscription to sse-world-a, got: %q", body)
		}
	})

	t.Run("unscoped key with no clientId and multiple worlds gets 400", func(t *testing.T) {
		w := subscribe(scopedTestCtx("master1"), "", time.Second)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400 (body=%s)", w.Code, w.Body.String())
		}
		if e := errorField(t, w.Body.Bytes()); !strings.Contains(e, "Multiple clients connected") {
			t.Fatalf("error = %q", e)
		}
	})
}

// TestSSESubscribeRefusesFirehosesForABoundKey is the HTTP half of the rule
// that internal/ws.TestWSSubscribeRefusesFirehosesForABoundKey pins for the
// WebSocket. The two transports must refuse the same set. If they do not, a
// caller reads on one what the other denies.
//
// Hooks, actor and scene stay on the list: they carry full document payloads
// with no per-user rule the relay can apply. Combat is off it. Its event now
// carries a hidden flag and an owner list per combatant, thus the fan-out drops
// what the bound user must not see. Chat and roll are filtered the same way.
func TestSSESubscribeRefusesFirehosesForABoundKey(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	rig.connect(t, "bind-world", "master1")
	sseMgr := helpers.NewSSEManager()

	boundCtx := func() *helpers.RequestContext {
		rc := scopedTestCtx("master1", "bind-world")
		rc.ScopedKey.ScopedUserID = "player-1"
		return rc
	}

	subscribe := func(rc *helpers.RequestContext, eventType string, timeout time.Duration) *httptest.ResponseRecorder {
		r := withReqCtx(httptest.NewRequest(http.MethodGet, "/subscribe?clientId=bind-world", nil), rc)
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		w := httptest.NewRecorder()
		sseSubscribeHandler(w, r.WithContext(ctx), mgr, sseMgr, eventType, nil)
		return w
	}

	for _, eventType := range []string{"hooks", "actor", "scene"} {
		t.Run(eventType+" is 403 for a bound key", func(t *testing.T) {
			w := subscribe(boundCtx(), eventType, time.Second)
			if w.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
			}
			if e := errorField(t, w.Body.Bytes()); !strings.Contains(e, "bound to a Foundry user") {
				t.Fatalf("error = %q", e)
			}
		})
	}

	// The gate must cost an unbound key nothing.
	for _, eventType := range []string{"hooks", "combat", "actor", "scene"} {
		t.Run(eventType+" still streams for an unbound key", func(t *testing.T) {
			w := subscribe(scopedTestCtx("master1", "bind-world"), eventType, 150*time.Millisecond)
			if !strings.Contains(w.Body.String(), "event: connected") {
				t.Fatalf("no connected event: %q", w.Body.String())
			}
		})
	}

	// Chat, roll and combat are filterable, thus a bound key keeps them.
	for _, eventType := range []string{"chat", "roll", "combat"} {
		t.Run(eventType+" stays open to a bound key", func(t *testing.T) {
			w := subscribe(boundCtx(), eventType, 150*time.Millisecond)
			if !strings.Contains(w.Body.String(), "event: connected") {
				t.Fatalf("no connected event: %q", w.Body.String())
			}
		})
	}
}

// TestCombatSSEPassesTheBindingToTheFanout proves the binding reaches the
// connection. Without it the fan-out sends every hidden combatant to a
// player-bound key. It is the HTTP half of
// internal/ws.TestWSSubscribePassesTheBindingToTheFanout.
func TestCombatSSEPassesTheBindingToTheFanout(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	rig.connect(t, "bind-world", "master1")
	sseMgr := helpers.NewSSEManager()

	open := func(userID string) string {
		rc := scopedTestCtx("master1", "bind-world")
		rc.ScopedKey.ScopedUserID = userID
		r := withReqCtx(httptest.NewRequest(http.MethodGet, "/subscribe?clientId=bind-world", nil), rc)
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()

		done := make(chan struct{})
		go func() {
			defer close(done)
			sseSubscribeHandler(httptest.NewRecorder(), r.WithContext(ctx), mgr, sseMgr, "combat", nil)
		}()

		var got string
		for i := 0; i < 200; i++ {
			if conns := sseMgr.GetCombatSSE("bind-world"); len(conns) == 1 {
				got = conns[0].BoundUserID
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		cancel()
		<-done
		return got
	}

	if got := open("player-1"); got != "player-1" {
		t.Fatalf("BoundUserID = %q, want %q", got, "player-1")
	}
	if got := open(""); got != "" {
		t.Fatalf("BoundUserID = %q, want an unbound connection", got)
	}
}
