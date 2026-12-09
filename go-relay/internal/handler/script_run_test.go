package handler

// Tests that a script leaves the same trace on each HTTP transport: the owner
// notification, the event log row and the burst alert input of POST
// /execute-js and POST /macro/{uuid}/execute, and of the same actions in POST
// /batch. The /ws/api half is in internal/service/script_run_test.go.

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// burstInput is one call to the burst alert counter.
type burstInput struct {
	UserID   int64
	ClientID string
}

// scriptTrace collects what a ScriptRunRecorder does.
type scriptTrace struct {
	mu            sync.Mutex
	notifications []service.NotificationContext
	rows          []model.ModuleEventLog
	bursts        []burstInput
}

func (tr *scriptTrace) recorder() *service.ScriptRunRecorder {
	return &service.ScriptRunRecorder{
		Notify: func(nc service.NotificationContext) {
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
			tr.bursts = append(tr.bursts, burstInput{userID, clientID})
		},
	}
}

// wait blocks until the recorder wrote wantRows rows, which is its last step
// for each run.
func (tr *scriptTrace) wait(t *testing.T, wantRows int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		tr.mu.Lock()
		n := len(tr.rows)
		tr.mu.Unlock()
		if n >= wantRows {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the recorder wrote %d rows, want %d", n, wantRows)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// byEvent gives the notification and the row of one event type. The batch
// records each operation on its own goroutine, thus the order is not fixed.
func (tr *scriptTrace) byEvent(t *testing.T, event string) (service.NotificationContext, model.ModuleEventLog) {
	t.Helper()
	tr.mu.Lock()
	defer tr.mu.Unlock()
	var nc *service.NotificationContext
	var row *model.ModuleEventLog
	for i := range tr.notifications {
		if string(tr.notifications[i].Event) == event {
			if nc != nil {
				t.Fatalf("more than one %s notification", event)
			}
			nc = &tr.notifications[i]
		}
	}
	for i := range tr.rows {
		if tr.rows[i].EventType == event {
			if row != nil {
				t.Fatalf("more than one %s row", event)
			}
			row = &tr.rows[i]
		}
	}
	if nc == nil || row == nil {
		t.Fatalf("no %s notification or row: %+v %+v", event, tr.notifications, tr.rows)
	}
	return *nc, *row
}

// scriptCtx is a request of account 42 with scoped key 9.
func scriptCtx(masterKey string) *helpers.RequestContext {
	rc := batchCtx(masterKey, model.ScopeExecuteJS, model.ScopeMacroExecute, model.ScopeWorldInfo)
	rc.ScopedKey.ID = 9
	rc.User = &model.User{ID: 42}
	return rc
}

const (
	// Longer than 100 bytes, thus the trace must hold the cut form.
	traceScript    = "return game.actors.contents.map(a => a.name).filter(n => n.length > 3).sort().join(', ') + ' and the end';"
	traceMacroUUID = "Macro.abcdef0123456789"
)

func TestBatchScriptsLeaveTheTraceOfTheHTTPRoutes(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_script_trace", "master-trace")
	respondSequentially(pending, world)

	// The HTTP routes, through the router that gives the macro its path value.
	httpTrace := &scriptTrace{}
	router := chi.NewRouter()
	router.Post("/execute-js", helpers.CreateAPIRoute(mgr, pending, executeJsPost(httpTrace.recorder())))
	router.Post("/macro/{uuid}/execute", helpers.CreateAPIRoute(mgr, pending, macroExecute(httpTrace.recorder())))

	r := httptest.NewRequest(http.MethodPost, "/execute-js?clientId="+world.clientID,
		strings.NewReader(`{"script":"`+traceScript+`"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, withReqCtx(r, scriptCtx("master-trace")))
	if w.Code != http.StatusOK {
		t.Fatalf("execute-js status = %d (body=%s)", w.Code, w.Body.String())
	}
	r = httptest.NewRequest(http.MethodPost, "/macro/"+traceMacroUUID+"/execute?clientId="+world.clientID, strings.NewReader(`{}`))
	r.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, withReqCtx(r, scriptCtx("master-trace")))
	if w.Code != http.StatusOK {
		t.Fatalf("macro-execute status = %d (body=%s)", w.Code, w.Body.String())
	}
	httpTrace.wait(t, 2)

	// The same two actions in one batch.
	batchTrace := &scriptTrace{}
	handler := batchHandler(mgr, pending, nil, batchTrace.recorder(), nil)
	w = httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "execute-js", "params": map[string]any{"script": traceScript}},
			{"type": "world-info"},
			{"type": "macro-execute", "uuid": traceMacroUUID},
		},
	}), scriptCtx("master-trace")))
	if w.Code != http.StatusOK {
		t.Fatalf("batch status = %d (body=%s)", w.Code, w.Body.String())
	}
	if got := decodeBatch(t, w.Body.Bytes())["succeeded"]; got != float64(3) {
		t.Fatalf("batch succeeded = %v, want 3 (body=%s)", got, w.Body.String())
	}
	batchTrace.wait(t, 2)

	// What the HTTP routes must record. This pins their behavior.
	snippet := traceScript[:100] + "…"
	wantJsNote := service.NotificationContext{
		Event: service.EventExecuteJs, UserID: 42, ApiKeyID: 9, ClientID: world.clientID,
		Description: "```js\n" + snippet + "\n```",
	}
	wantJsRow := model.ModuleEventLog{UserID: 42, ClientID: world.clientID, EventType: "execute-js", Description: snippet}
	wantMacroNote := service.NotificationContext{
		Event: service.EventMacroExecute, UserID: 42, ApiKeyID: 9, ClientID: world.clientID,
		Description: "**Macro UUID:** `" + traceMacroUUID + "`",
	}
	wantMacroRow := model.ModuleEventLog{UserID: 42, ClientID: world.clientID, EventType: "macro-execute", Description: traceMacroUUID}
	wantBursts := []burstInput{{42, world.clientID}}

	for name, tr := range map[string]*scriptTrace{"HTTP": httpTrace, "batch": batchTrace} {
		note, row := tr.byEvent(t, "execute-js")
		if !reflect.DeepEqual(note, wantJsNote) {
			t.Errorf("%s execute-js notification = %+v, want %+v", name, note, wantJsNote)
		}
		if !reflect.DeepEqual(row, wantJsRow) {
			t.Errorf("%s execute-js row = %+v, want %+v", name, row, wantJsRow)
		}
		note, row = tr.byEvent(t, "macro-execute")
		if !reflect.DeepEqual(note, wantMacroNote) {
			t.Errorf("%s macro-execute notification = %+v, want %+v", name, note, wantMacroNote)
		}
		if !reflect.DeepEqual(row, wantMacroRow) {
			t.Errorf("%s macro-execute row = %+v, want %+v", name, row, wantMacroRow)
		}
		tr.mu.Lock()
		if !reflect.DeepEqual(tr.bursts, wantBursts) {
			t.Errorf("%s burst input = %+v, want %+v (one count for execute-js, none for the macro)", name, tr.bursts, wantBursts)
		}
		if len(tr.notifications) != 2 || len(tr.rows) != 2 {
			t.Errorf("%s recorded %d notifications and %d rows, want 2 and 2", name, len(tr.notifications), len(tr.rows))
		}
		tr.mu.Unlock()
	}
}

// TestBatchWithNoScriptLeavesNoScriptTrace proves that only the script actions
// reach the recorder, and that a script the relay refused leaves no trace: the
// module never got it.
func TestBatchWithNoScriptLeavesNoScriptTrace(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_no_script", "master-no-script")
	respondSequentially(pending, world)

	trace := &scriptTrace{}
	handler := batchHandler(mgr, pending, nil, trace.recorder(), nil)
	rc := scriptCtx("master-no-script")
	rc.ScopedKey.Scopes = []string{model.ScopeWorldInfo}
	w := httptest.NewRecorder()
	handler(w, withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{
			{"type": "world-info"},
			{"type": "world-info"},
			// Refused: the key lacks the execute-js scope.
			{"type": "execute-js", "script": "return 1"},
		},
	}), rc))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	resp := decodeBatch(t, w.Body.Bytes())
	if resp["succeeded"] != float64(2) || resp["failed"] != float64(1) {
		t.Fatalf("counts wrong: %v", resp)
	}

	time.Sleep(100 * time.Millisecond)
	trace.mu.Lock()
	defer trace.mu.Unlock()
	if len(trace.notifications)+len(trace.rows)+len(trace.bursts) != 0 {
		t.Fatalf("no script ran, but the recorder got %+v %+v %+v", trace.notifications, trace.rows, trace.bursts)
	}
}
