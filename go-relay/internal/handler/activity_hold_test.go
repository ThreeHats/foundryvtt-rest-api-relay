package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// holdRecorder replaces the headless hold for one test. It counts the holds
// that are open for each client.
type holdRecorder struct {
	mu    sync.Mutex
	open  map[string]int
	taken map[string]int
}

func recordHolds(t *testing.T) *holdRecorder {
	t.Helper()
	h := &holdRecorder{open: map[string]int{}, taken: map[string]int{}}
	prev := helpers.HoldClientActivity
	helpers.HoldClientActivity = func(clientID string) func() {
		h.mu.Lock()
		h.open[clientID]++
		h.taken[clientID]++
		h.mu.Unlock()
		return func() {
			h.mu.Lock()
			h.open[clientID]--
			h.mu.Unlock()
		}
	}
	t.Cleanup(func() { helpers.HoldClientActivity = prev })
	return h
}

func (h *holdRecorder) counts(clientID string) (open, taken int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.open[clientID], h.taken[clientID]
}

// TestUploadAndStreamHoldTheHeadlessSession: an upload and an open stream hold
// the headless session of their world until they end.
func TestUploadAndStreamHoldTheHeadlessSession(t *testing.T) {
	holds := recordHolds(t)
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	msgs := rig.connectRaw(t, "hold-world", "master1")

	t.Run("upload", func(t *testing.T) {
		handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})
		heldDuringSend := make(chan int, 1)
		go func() {
			raw := <-msgs
			open, _ := holds.counts("hold-world")
			heldDuringSend <- open
			var m map[string]any
			_ = json.Unmarshal(raw, &m)
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}()
		r := httptest.NewRequest(http.MethodPost, "/upload?clientId=hold-world&path=uploads&filename=t.png", strings.NewReader(string(pngBytes)))
		r.Header.Set("Content-Type", "image/png")
		w := httptest.NewRecorder()
		handler(w, withReqCtx(r, scopedTestCtx("master1", "hold-world")))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
		}
		if got := <-heldDuringSend; got != 1 {
			t.Errorf("open holds while the upload went to the world = %d, want 1", got)
		}
		if open, taken := holds.counts("hold-world"); open != 0 || taken != 1 {
			t.Errorf("after the upload: open %d, taken %d, want 0 and 1", open, taken)
		}
	})

	t.Run("stream", func(t *testing.T) {
		// An open stream takes no hold. Each event it sends resets the timer, and
		// a keepalive does not.
		var mu sync.Mutex
		marks := 0
		prevMark := helpers.MarkClientActivity
		helpers.MarkClientActivity = func(clientID string) {
			if clientID == "hold-world" {
				mu.Lock()
				marks++
				mu.Unlock()
			}
		}
		t.Cleanup(func() { helpers.MarkClientActivity = prevMark })

		sseMgr := helpers.NewSSEManager()
		r := withReqCtx(httptest.NewRequest(http.MethodGet, "/rolls/subscribe?clientId=hold-world", nil), scopedTestCtx("master1", "hold-world"))
		ctx, cancel := context.WithCancel(r.Context())
		done := make(chan struct{})
		go func() {
			sseSubscribeHandler(httptest.NewRecorder(), r.WithContext(ctx), mgr, sseMgr, "roll", nil)
			close(done)
		}()

		// Wait until the stream is registered, then send it one event.
		deadline := time.Now().Add(2 * time.Second)
		for len(sseMgr.GetRollSSE("hold-world")) == 0 {
			if time.Now().After(deadline) {
				cancel()
				t.Fatal("the stream did not open")
			}
			time.Sleep(5 * time.Millisecond)
		}
		if open, _ := holds.counts("hold-world"); open != 0 {
			t.Errorf("the open stream took %d holds, want 0", open)
		}
		EnqueueSSE(sseMgr.GetRollSSE("hold-world")[0], "event: roll\ndata: {}\n\n")
		deadline = time.Now().Add(2 * time.Second)
		for {
			mu.Lock()
			n := marks
			mu.Unlock()
			if n >= 1 {
				break
			}
			if time.Now().After(deadline) {
				cancel()
				t.Fatal("an event on the stream did not reset the headless timer")
			}
			time.Sleep(5 * time.Millisecond)
		}
		cancel()
		<-done
	})
}
