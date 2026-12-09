package server

// Fan-out tests for the HTTP SSE subscribers of the chat, roll and combat
// streams. Each subscriber opens its stream through the real route tree, thus
// the binding of the key goes through the handler to the connection, and the
// fan-out reads it there. The tests in the *_visibility_test.go files cover
// the /ws/api subscribers.

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

const (
	sseTestWorld   = "sse-fanout-world"
	sseTestAccount = "sse-fanout-account"
	// The request header that selects the Foundry user of the test key.
	sseTestUserHeader = "X-Test-Bound-User"
)

// sseFanoutRig is a relay with one connected world, the real API routes and
// the fan-out functions of Server.
type sseFanoutRig struct {
	s   *Server
	api *httptest.Server
}

func newSSEFanoutRig(t *testing.T) *sseFanoutRig {
	t.Helper()
	mgr := ws.NewClientManager(nil, "sse-fanout")
	sseMgr := helpers.NewSSEManager()

	// A WebSocket that stays open stands in for the Foundry module.
	upgrader := websocket.Upgrader{}
	world := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		if _, err := mgr.AddClientWithToken(conn, sseTestWorld, sseTestAccount, "", 0,
			"w1", "World", "13", "dnd5e", "DnD5e", "3.0.0", "", "", nil); err != nil {
			t.Errorf("add the world: %v", err)
		}
	}))
	t.Cleanup(world.Close)
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(world.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial the world socket: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	deadline := time.Now().Add(5 * time.Second)
	for mgr.GetClient(sseTestWorld) == nil {
		if time.Now().After(deadline) {
			t.Fatal("the world did not register")
		}
		time.Sleep(2 * time.Millisecond)
	}

	// The auth middleware of the test. It gives each request a scoped key of
	// the account of the world. The header binds the key to a Foundry user.
	auth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rc := &helpers.RequestContext{
				MasterAPIKey: sseTestAccount,
				ScopedKey: &helpers.ScopedKeyInfo{
					ID:              1,
					ScopedClientID:  sseTestWorld,
					ScopedClientIDs: []string{sseTestWorld},
					ScopedUserID:    r.Header.Get(sseTestUserHeader),
					Scopes:          model.AllScopes,
				},
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc)))
		})
	}
	passthrough := func(next http.Handler) http.Handler { return next }

	router := chi.NewRouter()
	handler.RegisterAPIRoutes(router, mgr, ws.NewPendingRequests(),
		nil, nil, sseMgr, nil, nil, nil, nil, auth, passthrough)
	api := httptest.NewServer(router)
	t.Cleanup(api.Close)

	return &sseFanoutRig{s: &Server{SSEManager: sseMgr, ClientManager: mgr}, api: api}
}

// sseEvent is one frame of a stream.
type sseEvent struct {
	name string
	data string
}

// sseStream reads the frames of one open stream.
type sseStream struct {
	events chan sseEvent
}

// subscribe opens a stream on path. It returns after the "connected" frame.
// The handler adds the connection to the manager before it writes that frame,
// thus a fan-out after this call reaches the subscriber.
func (rig *sseFanoutRig) subscribe(t *testing.T, path, boundUser string) *sseStream {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rig.api.URL+path+"?clientId="+sseTestWorld, nil)
	if err != nil {
		t.Fatal(err)
	}
	if boundUser != "" {
		req.Header.Set(sseTestUserHeader, boundUser)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, resp.StatusCode)
	}

	st := &sseStream{events: make(chan sseEvent, 32)}
	go func() {
		defer close(st.events)
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		var ev sseEvent
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.HasPrefix(line, "event: "):
				ev.name = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				ev.data = strings.TrimPrefix(line, "data: ")
			case line == "" && ev.name != "":
				st.events <- ev
				ev = sseEvent{}
			}
		}
	}()

	if first := st.next(t); first.name != "connected" {
		t.Fatalf("GET %s: first frame is %q, want connected", path, first.name)
	}
	return st
}

// next gives the next frame of the stream.
func (st *sseStream) next(t *testing.T) sseEvent {
	t.Helper()
	select {
	case ev, ok := <-st.events:
		if !ok {
			t.Fatal("the stream closed")
		}
		return ev
	case <-time.After(5 * time.Second):
		t.Fatal("no frame came in 5 s")
	}
	return sseEvent{}
}

// nextJSON gives the next frame and its decoded data.
func (st *sseStream) nextJSON(t *testing.T) (string, map[string]any) {
	t.Helper()
	ev := st.next(t)
	var m map[string]any
	if err := json.Unmarshal([]byte(ev.data), &m); err != nil {
		t.Fatalf("frame %q has no JSON data: %v: %q", ev.name, err, ev.data)
	}
	return ev.name, m
}

func chatEventWithID(id string, whisper []any, authorID string, blind bool) map[string]any {
	event := moduleChatEvent(whisper, authorID)
	msg := chatEventPayload(event)
	msg["id"] = id
	msg["blind"] = blind
	return event
}

// A frame in a stream stays in the order of the fan-out calls. Thus each test
// sends the events that the bound key must not get, and then one public event.
// The first frame that the bound stream gives must be the public event.

func TestChatSSEFanoutFiltersABoundKey(t *testing.T) {
	rig := newSSEFanoutRig(t)
	unbound := rig.subscribe(t, "/chat/subscribe", "")
	bound := rig.subscribe(t, "/chat/subscribe", "player1")

	rig.s.fanoutChatEvent(sseTestWorld, chatEventWithID("whisper-to-player2", []any{"player2"}, "gm1", false))
	rig.s.fanoutChatEvent(sseTestWorld, chatEventWithID("own-blind", []any{"gm1"}, "player1", true))
	rig.s.fanoutChatEvent(sseTestWorld, chatEventWithID("whisper-to-player1", []any{"player1"}, "gm1", false))
	rig.s.fanoutChatEvent(sseTestWorld, chatEventWithID("public", nil, "gm1", false))

	chatID := func(st *sseStream) string {
		name, data := st.nextJSON(t)
		if name != "chat-create" {
			t.Fatalf("frame name = %q, want chat-create", name)
		}
		id, _ := chatEventPayload(data)["id"].(string)
		return id
	}
	for _, want := range []string{"whisper-to-player2", "own-blind", "whisper-to-player1", "public"} {
		if got := chatID(unbound); got != want {
			t.Fatalf("the unbound stream gave %q, want %q", got, want)
		}
	}
	for _, want := range []string{"whisper-to-player1", "public"} {
		if got := chatID(bound); got != want {
			t.Fatalf("the stream of a key bound to player1 gave %q, want %q", got, want)
		}
	}
}

func TestRollSSEFanoutFiltersABoundKey(t *testing.T) {
	rig := newSSEFanoutRig(t)
	unbound := rig.subscribe(t, "/rolls/subscribe", "")
	bound := rig.subscribe(t, "/rolls/subscribe", "player1")

	rollWithID := func(id, author string, whisper []any, blind bool) map[string]any {
		event := moduleRollEvent(author, whisper, blind)
		event["data"].(map[string]any)["id"] = id
		return event
	}
	rig.s.fanoutRollData(sseTestWorld, rollWithID("whisper-to-player2", "gm1", []any{"player2"}, false))
	rig.s.fanoutRollData(sseTestWorld, rollWithID("own-blind", "player1", []any{"gm1"}, true))
	rig.s.fanoutRollData(sseTestWorld, rollWithID("public", "player2", []any{}, false))

	rollID := func(st *sseStream) string {
		name, data := st.nextJSON(t)
		if name != "roll" {
			t.Fatalf("frame name = %q, want roll", name)
		}
		roll, _ := data["data"].(map[string]any)
		id, _ := roll["id"].(string)
		return id
	}
	for _, want := range []string{"whisper-to-player2", "own-blind", "public"} {
		if got := rollID(unbound); got != want {
			t.Fatalf("the unbound stream gave %q, want %q", got, want)
		}
	}
	if got := rollID(bound); got != "public" {
		t.Fatalf("the stream of a key bound to player1 gave %q, want the public roll only", got)
	}
}

func TestCombatSSEFanoutFiltersABoundKey(t *testing.T) {
	rig := newSSEFanoutRig(t)
	unbound := rig.subscribe(t, "/encounters/subscribe", "")
	bound := rig.subscribe(t, "/encounters/subscribe", "player1")

	hiddenAdd := map[string]any{
		"eventType":         "combatant-add",
		combatVisibilityKey: true,
		"encounterId":       "combat-1",
		"combatant":         combatant("c2", "Ambusher", true, "gm1"),
	}
	end := map[string]any{
		"eventType":         "end",
		combatVisibilityKey: true,
		"encounterId":       "combat-1",
	}
	rig.s.fanoutCombatEvent(sseTestWorld, moduleCombatEvent(turnEvent()))
	rig.s.fanoutCombatEvent(sseTestWorld, moduleCombatEvent(hiddenAdd))
	rig.s.fanoutCombatEvent(sseTestWorld, moduleCombatEvent(turnEventOn(float64(2))))
	rig.s.fanoutCombatEvent(sseTestWorld, moduleCombatEvent(end))

	// The unbound key keeps the payload of the module.
	name, payload := unbound.nextJSON(t)
	if name != "combat-turn" {
		t.Fatalf("frame name = %q, want combat-turn", name)
	}
	if list, _ := payload["combatants"].([]any); len(list) != 3 {
		t.Fatalf("the unbound stream lost combatants: %v", payload)
	}
	if payload["turn"] != float64(1) {
		t.Fatalf("the unbound stream gave turn %v, want the index of the module", payload["turn"])
	}
	if name, _ := unbound.nextJSON(t); name != "combat-combatant-add" {
		t.Fatalf("the unbound stream gave %q, want combat-combatant-add", name)
	}
	if name, payload := unbound.nextJSON(t); name != "combat-turn" || payload["turn"] != float64(2) {
		t.Fatalf("the unbound stream gave %q with turn %v, want combat-turn with 2", name, payload["turn"])
	}
	if name, _ := unbound.nextJSON(t); name != "combat-end" {
		t.Fatalf("the unbound stream gave %q, want combat-end", name)
	}

	// The bound key gets the turn with no hidden combatant of another owner,
	// and it does not get the add of the hidden combatant.
	name, payload = bound.nextJSON(t)
	if name != "combat-turn" {
		t.Fatalf("frame name = %q, want combat-turn", name)
	}
	if ids := combatantIDs(t, payload); strings.Join(ids, ",") != "c1,c3" {
		t.Fatalf("the stream of a key bound to player1 gave the combatants %v, want c1,c3", ids)
	}
	if turn, present := payload["turn"]; !present || turn != nil {
		t.Fatalf("the bound stream gave turn %v for a hidden active combatant, want null", turn)
	}
	// The turn moves to c3, which player1 owns. It is index 2 of the module and
	// index 1 of the list that the bound key gets.
	name, payload = bound.nextJSON(t)
	if name != "combat-turn" {
		t.Fatalf("frame name = %q, want the second combat-turn", name)
	}
	if payload["turn"] != float64(1) {
		t.Fatalf("the bound stream gave turn %v, want 1", payload["turn"])
	}
	if name, _ := bound.nextJSON(t); name != "combat-end" {
		t.Fatalf("the stream of a key bound to player1 gave %q after the turn, want combat-end", name)
	}
}

// TestCombatSSEFanoutWarnsABoundKeyOnceForAnOldModule: a module with no
// visibility data gives a bound stream one error frame and no combat frame.
func TestCombatSSEFanoutWarnsABoundKeyOnceForAnOldModule(t *testing.T) {
	rig := newSSEFanoutRig(t)
	bound := rig.subscribe(t, "/encounters/subscribe", "player1")

	old := moduleCombatEvent(map[string]any{
		"eventType":   "combatant-add",
		"encounterId": "combat-1",
		"combatant":   map[string]any{"id": "c2", "name": "Ambusher"},
	})
	rig.s.fanoutCombatEvent(sseTestWorld, old)
	rig.s.fanoutCombatEvent(sseTestWorld, old)
	rig.s.fanoutCombatEvent(sseTestWorld, moduleCombatEvent(map[string]any{
		"eventType":         "end",
		combatVisibilityKey: true,
		"encounterId":       "combat-1",
	}))

	first := bound.next(t)
	if first.name != "error" || !strings.Contains(first.data, "too old") {
		t.Fatalf("first frame = %q %q, want the one notice", first.name, first.data)
	}
	if second := bound.next(t); second.name != "combat-end" {
		t.Fatalf("second frame = %q, want combat-end: the notice or the event of the old module came again", second.name)
	}
}

// TestChatFanoutSendsTheEventNameOfTheModule: the module sends the event type
// one level into its envelope. Each transport must name an update and a delete
// as such.
func TestChatFanoutSendsTheEventNameOfTheModule(t *testing.T) {
	rig := newSSEFanoutRig(t)
	stream := rig.subscribe(t, "/chat/subscribe", "")
	consumer := &capture{}
	if _, ok := rig.s.SSEManager.AddWSEventFunc(sseTestWorld, "chat-events", "", consumer.send); !ok {
		t.Fatal("could not add the /ws/api subscriber")
	}

	for _, eventType := range []string{"create", "update", "delete"} {
		event := moduleChatEvent(nil, "gm1")
		event["data"].(map[string]any)["eventType"] = eventType
		rig.s.fanoutChatEvent(sseTestWorld, event)
	}

	got := consumer.all()
	if len(got) != 3 {
		t.Fatalf("the /ws/api subscriber got %d messages, want 3", len(got))
	}
	for i, want := range []string{"chat-create", "chat-update", "chat-delete"} {
		if name := stream.next(t).name; name != want {
			t.Fatalf("SSE frame %d has the name %q, want %q", i, name, want)
		}
		if name, _ := got[i]["event"].(string); name != want {
			t.Fatalf("/ws/api message %d has the event %q, want %q", i, name, want)
		}
	}
}
