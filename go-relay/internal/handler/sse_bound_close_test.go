package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestSSEBoundKeyIsRefusedBeforeTheAutoStart: a key that is bound to a Foundry
// user cannot open the hooks, actor and scene streams. The refusal must come
// before the auto-start, or the key starts a headless session that it cannot
// use.
func TestSSEBoundKeyIsRefusedBeforeTheAutoStart(t *testing.T) {
	var starts atomic.Int32
	prev := helpers.AutoStartFunc
	helpers.AutoStartFunc = func(*helpers.RequestContext, string) string {
		starts.Add(1)
		return ""
	}
	t.Cleanup(func() { helpers.AutoStartFunc = prev })

	mgr := ws.NewClientManager(nil, "test-instance")
	sseMgr := helpers.NewSSEManager()

	open := func(eventType string) *httptest.ResponseRecorder {
		rc := scopedTestCtx("master1", "offline-world")
		rc.ScopedKey.ScopedUserID = "player1"
		r := withReqCtx(httptest.NewRequest(http.MethodGet, "/x/subscribe?clientId=offline-world", nil), rc)
		w := httptest.NewRecorder()
		sseSubscribeHandler(w, r, mgr, sseMgr, eventType, nil)
		return w
	}

	for _, eventType := range []string{"hooks", "actor", "scene"} {
		w := open(eventType)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s stream: status %d, want 403", eventType, w.Code)
		}
		if got := errorField(t, w.Body.Bytes()); got != ws.BoundStreamRefusal {
			t.Errorf("%s stream: error %q, want the refusal for a bound key", eventType, got)
		}
	}
	if n := starts.Load(); n != 0 {
		t.Fatalf("a bound key started %d headless launches for streams that it cannot open", n)
	}

	// A stream that a bound key can open still gets the auto-start.
	if w := open("combat"); w.Code != http.StatusNotFound {
		t.Errorf("combat stream: status %d, want 404 for a world that did not start", w.Code)
	}
	if n := starts.Load(); n != 1 {
		t.Fatalf("the combat stream of a bound key started %d launches, want 1", n)
	}
}

// blockingSSEWriter is a response writer that stops in the write of one frame
// until the test lets it continue.
type blockingSSEWriter struct {
	mu      sync.Mutex
	header  http.Header
	body    strings.Builder
	blockOn string
	inWrite chan struct{}
	release chan struct{}
}

func (b *blockingSSEWriter) Header() http.Header { return b.header }
func (b *blockingSSEWriter) WriteHeader(int)     {}
func (b *blockingSSEWriter) Flush()              {}
func (b *blockingSSEWriter) Write(p []byte) (int, error) {
	if strings.Contains(string(p), b.blockOn) {
		close(b.inWrite)
		<-b.release
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.body.Write(p)
}

func (b *blockingSSEWriter) written() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.body.String()
}

// TestSSEStreamSendsNoFrameAfterItsClose: the relay closes the streams of a
// client ID when its world disconnects. A frame that is in the queue at that
// time must not go out. It can come from a world of a different account that
// took the client ID.
//
// The stream loop selects at random when a frame and the close are both
// ready, thus the test does many rounds.
func TestSSEStreamSendsNoFrameAfterItsClose(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	rig.connect(t, "close-world", "master1")

	for round := range 40 {
		sseMgr := helpers.NewSSEManager()
		w := &blockingSSEWriter{
			header:  http.Header{},
			blockOn: "first-frame",
			inWrite: make(chan struct{}),
			release: make(chan struct{}),
		}
		r := withReqCtx(httptest.NewRequest(http.MethodGet, "/chat/subscribe?clientId=close-world", nil),
			scopedTestCtx("master1", "close-world"))
		done := make(chan struct{})
		go func() {
			defer close(done)
			sseSubscribeHandler(w, r, mgr, sseMgr, "chat", nil)
		}()

		deadline := time.Now().Add(2 * time.Second)
		for len(sseMgr.GetChatSSE("close-world")) == 0 {
			if time.Now().After(deadline) {
				t.Fatal("the stream did not open")
			}
			time.Sleep(time.Millisecond)
		}
		conn := sseMgr.GetChatSSE("close-world")[0]

		EnqueueSSE(conn, "event: chat-create\ndata: first-frame\n\n")
		select {
		case <-w.inWrite:
		case <-time.After(2 * time.Second):
			t.Fatal("the first frame did not reach the writer")
		}
		// The handler is in a write. The close and the next frame are both ready
		// when it comes back to its select.
		sseMgr.CloseForClientID("close-world")
		EnqueueSSE(conn, "event: chat-create\ndata: frame-after-close\n\n")
		close(w.release)

		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("the stream did not end after its close")
		}
		if strings.Contains(w.written(), "frame-after-close") {
			t.Fatalf("round %d: a frame went out after the close of the stream", round)
		}
	}
}
