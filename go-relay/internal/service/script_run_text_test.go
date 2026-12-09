package service

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// recordOne gives the event log row and the notification of one run.
func recordOne(t *testing.T, run ScriptRun) (model.ModuleEventLog, NotificationContext) {
	t.Helper()
	trace := &wsScriptTrace{}
	trace.recorder().Record(run)
	if len(trace.rows) != 1 || len(trace.notifications) != 1 {
		t.Fatalf("the recorder wrote %d rows and %d notifications, want 1 and 1", len(trace.rows), len(trace.notifications))
	}
	return trace.rows[0], trace.notifications[0]
}

// TestScriptRunTextIsValidForPostgres: Postgres refuses a text value that has
// a NUL byte or a part of a character. The caller sets the script and the macro
// UUID, thus such a value must not make the event log insert fail.
func TestScriptRunTextIsValidForPostgres(t *testing.T) {
	cases := []struct {
		name   string
		action string
		params map[string]any
		want   string
	}{
		// "é" has two bytes, and the cut at 100 bytes is between them.
		{"cut in a character", "execute-js", map[string]any{"script": strings.Repeat("a", 99) + "é" + "return 1"}, strings.Repeat("a", 99) + "…"},
		{"cut after a character", "execute-js", map[string]any{"script": strings.Repeat("a", 98) + "é" + "return 1"}, strings.Repeat("a", 98) + "é…"},
		{"NUL in a script", "execute-js", map[string]any{"script": "return\x00 1"}, "return 1"},
		{"NUL in a macro UUID", "macro-execute", map[string]any{"uuid": "Macro.\x00abc"}, "Macro.abc"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			row, note := recordOne(t, ScriptRun{Action: c.action, UserID: 42, ClientID: "w", Params: c.params})
			if row.Description != c.want {
				t.Errorf("event log text = %q, want %q", row.Description, c.want)
			}
			for name, text := range map[string]string{"event log": row.Description, "notification": note.Description} {
				if !utf8.ValidString(text) {
					t.Errorf("the %s text is not valid UTF-8: %q", name, text)
				}
				if strings.ContainsRune(text, 0) {
					t.Errorf("the %s text has a NUL byte: %q", name, text)
				}
			}
		})
	}
}

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// TestScriptRunLogsAFailedEventLogInsert: the insert runs on its own goroutine
// with no caller to tell, thus a failure must leave a log line.
func TestScriptRunLogsAFailedEventLogInsert(t *testing.T) {
	db := newValidationTestDB(t)
	rec := NewScriptRunRecorder(nil, db)
	rec.Burst = func(int64, string) {}
	// Each write to a closed database fails.
	db.Close()

	// A goroutine of an earlier test can still write a log line.
	out := &lockedBuffer{}
	orig := log.Logger
	log.Logger = zerolog.New(out)
	t.Cleanup(func() { log.Logger = orig })

	rec.Record(ScriptRun{Action: "execute-js", UserID: 42, ClientID: "w", Params: map[string]any{"script": "return 1"}})

	if got := out.String(); !strings.Contains(got, `"level":"warn"`) || !strings.Contains(got, "execute-js") {
		t.Errorf("no warning for the failed insert, the log has: %q", got)
	}
}
