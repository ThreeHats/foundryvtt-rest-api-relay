package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestSSEStreamInAutoStartEndsAtShutdown: a stream request that waits for a
// headless launch must end when the SSE manager closes every stream. If it
// does not, the request holds the shutdown drain for its full timeout.
func TestSSEStreamInAutoStartEndsAtShutdown(t *testing.T) {
	release := make(chan struct{})
	entered := make(chan struct{})
	prev := helpers.AutoStartFunc
	helpers.AutoStartFunc = func(*helpers.RequestContext, string) string {
		close(entered)
		<-release
		return ""
	}
	t.Cleanup(func() {
		close(release)
		helpers.AutoStartFunc = prev
	})

	mgr := ws.NewClientManager(nil, "test-instance")
	sseMgr := helpers.NewSSEManager()

	rc := scopedTestCtx("master1", "offline-world")
	r := withReqCtx(httptest.NewRequest(http.MethodGet, "/chat/subscribe?clientId=offline-world", nil), rc)
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		sseSubscribeHandler(w, r, mgr, sseMgr, "chat", nil)
	}()

	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("the handler did not start the auto-start")
	}
	if n := sseMgr.CloseAll(); n != 1 {
		t.Errorf("CloseAll ended %d streams, want 1: the waiting request is not in the cancel registry", n)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the request still waits in the auto-start after CloseAll")
	}
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("status %d, want 503", w.Code)
	}
}
