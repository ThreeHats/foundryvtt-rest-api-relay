package middleware

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

// TestForwardedSSEEndsAtShutdown: a stream that this instance proxies to a
// peer ends when the SSE manager closes all streams at shutdown.
func TestForwardedSSEEndsAtShutdown(t *testing.T) {
	sseMgr := helpers.NewSSEManager()
	prevReg := RegisterForwardedSSE
	registered := make(chan struct{}, 1)
	RegisterForwardedSSE = func(clientID string, cancel context.CancelFunc) func() {
		unregister := sseMgr.RegisterSSECancel(clientID, 0, cancel)
		registered <- struct{}{}
		return unregister
	}
	t.Cleanup(func() { RegisterForwardedSSE = prevReg })

	// The peer sends a stream that never ends on its own.
	prevClient := sseForwardClient
	sseForwardClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		pr, pw := io.Pipe()
		go func() {
			<-r.Context().Done()
			pw.CloseWithError(r.Context().Err())
		}()
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/event-stream"}},
			Body: pr, Request: r}, nil
	})}
	t.Cleanup(func() { sseForwardClient = prevClient })

	f := &RequestForwarder{appName: "relay", internalPort: "3010"}
	req := httptest.NewRequest(http.MethodGet, "/rolls/subscribe?clientId=world-b", nil)
	req.Header.Set("Accept", "text/event-stream")
	done := make(chan struct{})
	go func() {
		f.forwardSSE(httptest.NewRecorder(), req, "peer")
		close(done)
	}()

	// Wait for the proxy to register, then close all streams.
	select {
	case <-registered:
	case <-time.After(2 * time.Second):
		t.Fatal("the proxied stream did not register")
	}
	if n := sseMgr.CloseAll(); n != 1 {
		t.Fatalf("CloseAll ended %d streams, want 1", n)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the proxied stream did not end after CloseAll")
	}
}
