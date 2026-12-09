package service

// Tests for the script run recorder: its real burst alert, and the /ws/api
// transport, which gets the recorder as a hook. The HTTP routes and POST
// /batch are in internal/handler/script_run_test.go, with the same expected
// values.

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/gorilla/websocket"
)

type wsBurstInput struct {
	UserID   int64
	ClientID string
}

type wsScriptTrace struct {
	mu            sync.Mutex
	notifications []NotificationContext
	rows          []model.ModuleEventLog
	bursts        []wsBurstInput
}

func (tr *wsScriptTrace) recorder() *ScriptRunRecorder {
	return &ScriptRunRecorder{
		Notify: func(nc NotificationContext) {
			tr.mu.Lock()
			defer tr.mu.Unlock()
			tr.notifications = append(tr.notifications, nc)
		},
		LogEvent: func(row *model.ModuleEventLog) {
			tr.mu.Lock()
			defer tr.mu.Unlock()
			tr.rows = append(tr.rows, *row)
		},
		Burst: func(userID int64, clientID string) {
			tr.mu.Lock()
			defer tr.mu.Unlock()
			tr.bursts = append(tr.bursts, wsBurstInput{userID, clientID})
		},
	}
}

// waitRows blocks until the recorder wrote n rows, which is its last step for
// each run.
func (tr *wsScriptTrace) waitRows(t *testing.T, n int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		tr.mu.Lock()
		got := len(tr.rows)
		tr.mu.Unlock()
		if got >= n {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the recorder wrote %d rows, want %d", got, n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// dialClientAPI connects a fake Foundry module and a /ws/api consumer of
// account 42 with scoped key 9. It gives the consumer socket and the messages
// that the module got.
func dialClientAPI(t *testing.T, clientID string, hook func(string, int64, int64, string, map[string]any), scopes ...string) (*websocket.Conn, <-chan map[string]any) {
	t.Helper()
	mgr := ws.NewClientManager(nil, "script-run-test")
	pending := ws.NewPendingRequests()
	validation := &ws.APIKeyValidation{
		Valid: true, UserID: 42, ScopedKeyID: 9, MasterAPIKey: "acct-script",
		Principal: ws.PrincipalScopedKey, Scopes: scopes,
	}

	up := websocket.Upgrader{}
	foundrySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("module upgrade failed: %v", err)
			return
		}
		if _, err := mgr.AddClient(conn, clientID, validation.MasterAPIKey, "", "w", "W", "13", "dnd5e", "DnD5e", "3.0.0", "", ""); err != nil {
			t.Errorf("AddClient failed: %v", err)
		}
	}))
	t.Cleanup(foundrySrv.Close)
	foundryConn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(foundrySrv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("module dial failed: %v", err)
	}
	t.Cleanup(func() { foundryConn.Close() })
	forwards := make(chan map[string]any, 8)
	go func() {
		for {
			var m map[string]any
			if err := foundryConn.ReadJSON(&m); err != nil {
				return
			}
			forwards <- m
		}
	}()
	deadline := time.Now().Add(2 * time.Second)
	for mgr.GetClient(clientID) == nil {
		if time.Now().After(deadline) {
			t.Fatal("the module never registered")
		}
		time.Sleep(5 * time.Millisecond)
	}

	apiSrv := httptest.NewServer(ws.HandleClientAPIConnection(mgr, pending, &ws.ClientAPIConfig{
		PingInterval:   time.Minute,
		ValidateAPIKey: func(string) (*ws.APIKeyValidation, error) { return validation, nil },
		AfterForward:   hook,
	}))
	t.Cleanup(apiSrv.Close)
	consumer, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(apiSrv.URL, "http")+"/ws/api?clientId="+clientID, nil)
	if err != nil {
		t.Fatalf("consumer dial failed: %v", err)
	}
	t.Cleanup(func() { consumer.Close() })
	if err := consumer.WriteJSON(map[string]any{"type": "auth", "token": "a-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}
	var welcome map[string]any
	consumer.SetReadDeadline(time.Now().Add(3 * time.Second))
	if err := consumer.ReadJSON(&welcome); err != nil || welcome["type"] != "connected" {
		t.Fatalf("welcome = %v (%v)", welcome, err)
	}
	return consumer, forwards
}

func awaitForward(t *testing.T, forwards <-chan map[string]any, wantType string) {
	t.Helper()
	select {
	case m := <-forwards:
		if m["type"] != wantType {
			t.Fatalf("the module got %v, want type %q", m, wantType)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("the module never got the %s message", wantType)
	}
}

// TestClientAPIScriptsLeaveTheTraceOfTheHTTPRoutes sends execute-js and
// macro-execute over /ws/api and expects the notification, the event log row
// and the burst input that the HTTP routes give for the same call.
func TestClientAPIScriptsLeaveTheTraceOfTheHTTPRoutes(t *testing.T) {
	const clientID = "fvtt_ws_script"
	const script = "return game.actors.contents.map(a => a.name).filter(n => n.length > 3).sort().join(', ') + ' and the end';"
	const macroUUID = "Macro.abcdef0123456789"

	trace := &wsScriptTrace{}
	consumer, forwards := dialClientAPI(t, clientID, trace.recorder().ClientAPIHook(),
		model.ScopeExecuteJS, model.ScopeMacroExecute, model.ScopeWorldInfo)

	if err := consumer.WriteJSON(map[string]any{"type": "execute-js", "requestId": "r1", "script": script}); err != nil {
		t.Fatal(err)
	}
	awaitForward(t, forwards, "execute-js")
	trace.waitRows(t, 1)
	if err := consumer.WriteJSON(map[string]any{"type": "macro-execute", "requestId": "r2", "uuid": macroUUID}); err != nil {
		t.Fatal(err)
	}
	awaitForward(t, forwards, "macro-execute")
	trace.waitRows(t, 2)

	snippet := script[:100] + "…"
	wantNotes := []NotificationContext{
		{Event: EventExecuteJs, UserID: 42, ApiKeyID: 9, ClientID: clientID, Description: "```js\n" + snippet + "\n```"},
		{Event: EventMacroExecute, UserID: 42, ApiKeyID: 9, ClientID: clientID, Description: "**Macro UUID:** `" + macroUUID + "`"},
	}
	wantRows := []model.ModuleEventLog{
		{UserID: 42, ClientID: clientID, EventType: "execute-js", Description: snippet},
		{UserID: 42, ClientID: clientID, EventType: "macro-execute", Description: macroUUID},
	}
	wantBursts := []wsBurstInput{{42, clientID}}

	trace.mu.Lock()
	defer trace.mu.Unlock()
	if !reflect.DeepEqual(trace.notifications, wantNotes) {
		t.Errorf("notifications = %+v, want %+v", trace.notifications, wantNotes)
	}
	if !reflect.DeepEqual(trace.rows, wantRows) {
		t.Errorf("rows = %+v, want %+v", trace.rows, wantRows)
	}
	if !reflect.DeepEqual(trace.bursts, wantBursts) {
		t.Errorf("burst input = %+v, want %+v", trace.bursts, wantBursts)
	}
}

// TestClientAPIWithNoScriptLeavesNoScriptTrace proves that an action that is
// not a script, and a script that the relay refused, leave no trace.
func TestClientAPIWithNoScriptLeavesNoScriptTrace(t *testing.T) {
	trace := &wsScriptTrace{}
	consumer, forwards := dialClientAPI(t, "fvtt_ws_no_script", trace.recorder().ClientAPIHook(), model.ScopeWorldInfo)

	if err := consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r1"}); err != nil {
		t.Fatal(err)
	}
	awaitForward(t, forwards, "world-info")
	// Refused: the key lacks the execute-js scope.
	if err := consumer.WriteJSON(map[string]any{"type": "execute-js", "requestId": "r2", "script": "return 1"}); err != nil {
		t.Fatal(err)
	}
	var refusal map[string]any
	consumer.SetReadDeadline(time.Now().Add(3 * time.Second))
	if err := consumer.ReadJSON(&refusal); err != nil || refusal["error"] == nil {
		t.Fatalf("want a refusal for execute-js, got %v (%v)", refusal, err)
	}

	time.Sleep(100 * time.Millisecond)
	trace.mu.Lock()
	defer trace.mu.Unlock()
	if len(trace.notifications)+len(trace.rows)+len(trace.bursts) != 0 {
		t.Fatalf("no script ran, but the recorder got %+v %+v %+v", trace.notifications, trace.rows, trace.bursts)
	}
}

// TestScriptRunRecorderRaisesTheBurstAlert drives the real burst counter: the
// alert comes at the 50th execute-js of one account, and macro runs do not
// count.
func TestScriptRunRecorderRaisesTheBurstAlert(t *testing.T) {
	const userID = int64(987654321)
	rec := NewScriptRunRecorder(nil, nil)

	burstAlerts := func() int {
		n := 0
		for _, ev := range alerts.RecentEvents() {
			if ev.Type == alerts.TypeExecuteJsBurst && ev.Details["userId"] == userID {
				n++
			}
		}
		return n
	}

	for range 60 {
		rec.Record(ScriptRun{Action: "macro-execute", UserID: userID, ClientID: "w", Params: map[string]any{"uuid": "Macro.x"}})
	}
	for range 49 {
		rec.Record(ScriptRun{Action: "execute-js", UserID: userID, ClientID: "w", Params: map[string]any{"script": "1"}})
	}
	if got := burstAlerts(); got != 0 {
		t.Fatalf("%d alerts after 49 scripts, want 0", got)
	}
	rec.Record(ScriptRun{Action: "execute-js", UserID: userID, ClientID: "w", Params: map[string]any{"script": "1"}})
	if got := burstAlerts(); got != 1 {
		t.Fatalf("%d alerts after 50 scripts, want 1", got)
	}

	// No account, or an action that is not a script: no work, and no panic on
	// a nil recorder.
	rec.Record(ScriptRun{Action: "execute-js", ClientID: "w"})
	rec.Record(ScriptRun{Action: "world-info", UserID: userID})
	var none *ScriptRunRecorder
	none.Record(ScriptRun{Action: "execute-js", UserID: userID})
	none.RecordAsync(ScriptRun{Action: "execute-js", UserID: userID})
	if got := burstAlerts(); got != 1 {
		t.Fatalf("%d alerts, want 1", got)
	}
}
