package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/rs/zerolog/log"
)

// The actions that run code in a world. Each transport that can send one must
// give it to a ScriptRunRecorder.
const (
	actionExecuteJs    = "execute-js"
	actionMacroExecute = "macro-execute"
)

// ScriptRun is one execute-js or macro-execute call that the relay sent to a
// world.
type ScriptRun struct {
	Action   string
	UserID   int64 // the account. 0 means not known, and the recorder then does nothing
	ApiKeyID int64 // the scoped key, or 0
	ClientID string
	// Params holds the parameters of the action: `script` for execute-js and
	// `uuid` for macro-execute. The recorder only reads it.
	Params map[string]any
}

// ScriptRunRecorder tells the account owner and the operator that a key ran
// code in a world. It is the one place for these effects, so that the HTTP
// routes, POST /batch and /ws/api cannot differ: a transport that sends a
// script and does not record it lets a stolen key run code with no trace.
//
// The fields are the three effects. NewScriptRunRecorder sets the real ones.
type ScriptRunRecorder struct {
	// Notify sends the owner notification.
	Notify func(NotificationContext)
	// LogEvent writes the event log row.
	LogEvent func(*model.ModuleEventLog)
	// Burst counts one execute-js call toward the burst alert of the account.
	Burst func(userID int64, clientID string)
}

// NewScriptRunRecorder gives a recorder that uses the notification dispatcher,
// the event log table and the alert tracker. A nil disp or db turns that
// effect off.
func NewScriptRunRecorder(disp *Dispatcher, db *database.DB) *ScriptRunRecorder {
	r := &ScriptRunRecorder{
		Notify:   func(NotificationContext) {},
		LogEvent: func(*model.ModuleEventLog) {},
		Burst:    executeJsBurst,
	}
	if disp != nil {
		r.Notify = disp.Dispatch
	}
	if db != nil {
		r.LogEvent = func(row *model.ModuleEventLog) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			// No caller waits for this insert, thus the log line is the only
			// sign of a row that is not there.
			if err := db.ModuleEventLogStore().Create(ctx, row); err != nil {
				log.Warn().Err(err).Int64("userId", row.UserID).Str("clientId", row.ClientID).
					Str("eventType", row.EventType).Msg("Failed to write the event log row of a script run")
			}
		}
	}
	return r
}

// executeJsBurst raises the operator alert when one account runs 50 scripts in
// 5 minutes.
func executeJsBurst(userID int64, clientID string) {
	if alerts.Track(fmt.Sprintf("execjs:%d", userID), 50, 5*time.Minute, 30*time.Minute) {
		alerts.Fire(alerts.Event{
			Type:     alerts.TypeExecuteJsBurst,
			Severity: "warning",
			Message:  "execute-js called 50+ times in 5 minutes",
			Details:  map[string]any{"userId": userID, "clientId": clientID},
		})
	}
}

// scriptSnippetBytes is the length of the script text that the notification
// and the event log row keep.
const scriptSnippetBytes = 100

// storableText removes what Postgres refuses in a text value: a NUL byte and
// invalid UTF-8. The caller of the API sets the script and the macro UUID. If
// the insert failed for such a value, the caller could keep a script run out
// of the event log.
func storableText(s string) string {
	return strings.ToValidUTF8(strings.ReplaceAll(s, "\x00", ""), "")
}

// records reports whether Record does work for run.
func (r *ScriptRunRecorder) records(run ScriptRun) bool {
	if r == nil || run.UserID == 0 {
		return false
	}
	return run.Action == actionExecuteJs || run.Action == actionMacroExecute
}

// Record applies the effects of one script run. Each other action is ignored.
// Call it after the relay sent the action to the module. It makes blocking
// HTTP, SMTP and database calls, thus the caller must not wait for it: use
// RecordAsync, or call it from a goroutine.
func (r *ScriptRunRecorder) Record(run ScriptRun) {
	if !r.records(run) {
		return
	}
	switch run.Action {
	case actionExecuteJs:
		script, _ := run.Params["script"].(string)
		snippet := storableText(script)
		if len(snippet) > scriptSnippetBytes {
			// A cut in the middle of a character gives invalid UTF-8, thus the
			// part of a character goes also.
			snippet = strings.ToValidUTF8(snippet[:scriptSnippetBytes], "") + "…"
		}
		r.Burst(run.UserID, run.ClientID)
		r.Notify(NotificationContext{
			Event:       EventExecuteJs,
			UserID:      run.UserID,
			ApiKeyID:    run.ApiKeyID,
			ClientID:    run.ClientID,
			Description: "```js\n" + snippet + "\n```",
		})
		r.LogEvent(&model.ModuleEventLog{
			UserID:      run.UserID,
			ClientID:    run.ClientID,
			EventType:   actionExecuteJs,
			Description: snippet,
		})
	case actionMacroExecute:
		uuid, _ := run.Params["uuid"].(string)
		uuid = storableText(uuid)
		r.Notify(NotificationContext{
			Event:       EventMacroExecute,
			UserID:      run.UserID,
			ApiKeyID:    run.ApiKeyID,
			ClientID:    run.ClientID,
			Description: fmt.Sprintf("**Macro UUID:** `%s`", uuid),
		})
		r.LogEvent(&model.ModuleEventLog{
			UserID:      run.UserID,
			ClientID:    run.ClientID,
			EventType:   actionMacroExecute,
			Description: uuid,
		})
	}
}

// RecordAsync is Record on its own goroutine. It starts no goroutine for an
// action that Record ignores, thus a caller can give it every action.
func (r *ScriptRunRecorder) RecordAsync(run ScriptRun) {
	if !r.records(run) {
		return
	}
	go r.Record(run)
}

// ClientAPIHook gives the AfterForward hook of ws.ClientAPIConfig. Package ws
// cannot import this package, thus /ws/api gets the recorder as a function.
func (r *ScriptRunRecorder) ClientAPIHook() func(action string, userID, apiKeyID int64, clientID string, payload map[string]any) {
	return func(action string, userID, apiKeyID int64, clientID string, payload map[string]any) {
		r.RecordAsync(ScriptRun{
			Action:   action,
			UserID:   userID,
			ApiKeyID: apiKeyID,
			ClientID: clientID,
			Params:   payload,
		})
	}
}
