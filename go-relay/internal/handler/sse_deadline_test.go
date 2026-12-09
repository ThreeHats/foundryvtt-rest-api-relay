package handler

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// TestSSEStreamOutlivesTheServerWriteTimeout opens a stream on a server with a
// short WriteTimeout, behind the two middlewares that wrap the response
// writer. The stream must stay open after that timeout: keepalives and events
// must still arrive.
func TestSSEStreamOutlivesTheServerWriteTimeout(t *testing.T) {
	prev := sseKeepaliveInterval
	sseKeepaliveInterval = 50 * time.Millisecond
	t.Cleanup(func() { sseKeepaliveInterval = prev })

	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	rig.connect(t, "deadline-world", "master1")
	sseMgr := helpers.NewSSEManager()

	r := chi.NewRouter()
	r.Use(appmw.MetricsMiddleware)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			next.ServeHTTP(w, withReqCtx(req, scopedTestCtx("master1", "deadline-world")))
		})
	})
	r.Use(appmw.AuditLogMiddleware(func(*model.ApiAuditLog) {}))
	r.Get("/chat/subscribe", sseChatSubscribe(mgr, sseMgr, nil))

	const writeTimeout = 300 * time.Millisecond
	srv := httptest.NewUnstartedServer(r)
	srv.Config.WriteTimeout = writeTimeout
	srv.Start()
	t.Cleanup(srv.Close)

	resp, err := http.Get(srv.URL + "/chat/subscribe?clientId=deadline-world")
	if err != nil {
		t.Fatalf("the stream did not open: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d, want 200", resp.StatusCode)
	}

	lines := make(chan string, 256)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
	}()

	start := time.Now()
	lateKeepalive := false
	deadline := time.After(4 * writeTimeout)
loop:
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatalf("the stream ended %v after it opened; the server WriteTimeout is %v", time.Since(start), writeTimeout)
			}
			if strings.HasPrefix(line, ": keepalive") && time.Since(start) > 2*writeTimeout {
				lateKeepalive = true
				break loop
			}
		case <-deadline:
			break loop
		}
	}
	if !lateKeepalive {
		t.Fatal("no keepalive arrived after the server WriteTimeout")
	}

	// An event frame must also pass after the timeout.
	for _, conn := range sseMgr.GetChatSSE("deadline-world") {
		EnqueueSSE(conn, "event: chat-create\ndata: {}\n\n")
	}
	got := time.After(2 * time.Second)
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatal("the stream ended before the event arrived")
			}
			if line == "event: chat-create" {
				return
			}
		case <-got:
			t.Fatal("the event did not arrive after the server WriteTimeout")
		}
	}
}
