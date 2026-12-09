package helpers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCloseForScopedKeyEndsOnlyThatKeysStreams(t *testing.T) {
	m := NewSSEManager()
	ctxA, cancelA := context.WithCancel(context.Background())
	ctxB, cancelB := context.WithCancel(context.Background())
	ctxC, cancelC := context.WithCancel(context.Background())
	defer cancelA()
	defer cancelB()
	defer cancelC()
	m.RegisterSSECancel("c1", 7, cancelA)
	m.RegisterSSECancel("c2", 7, cancelB)
	m.RegisterSSECancel("c1", 8, cancelC)

	if n := m.CloseForScopedKey(7); n != 2 {
		t.Fatalf("closed %d streams, want 2", n)
	}
	if ctxA.Err() == nil || ctxB.Err() == nil {
		t.Fatal("a stream of key 7 is still open")
	}
	if ctxC.Err() != nil {
		t.Fatal("the stream of key 8 was closed")
	}
	if n := m.CloseForScopedKey(0); n != 0 {
		t.Fatalf("key 0 closed %d streams, want 0", n)
	}
}

func TestCloseAllEndsEveryStream(t *testing.T) {
	m := NewSSEManager()
	var ctxs []context.Context
	for _, reg := range []struct {
		clientID string
		keyID    int64
	}{{"c1", 0}, {"c1", 7}, {"c2", 8}} {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		m.RegisterSSECancel(reg.clientID, reg.keyID, cancel)
		ctxs = append(ctxs, ctx)
	}

	if n := m.CloseAll(); n != 3 {
		t.Fatalf("closed %d streams, want 3", n)
	}
	for i, ctx := range ctxs {
		if ctx.Err() == nil {
			t.Fatalf("stream %d is still open", i)
		}
	}

	// A stream that opens during the drain must end at once.
	late, cancelLate := context.WithCancel(context.Background())
	defer cancelLate()
	m.RegisterSSECancel("c3", 0, cancelLate)()
	if late.Err() == nil {
		t.Fatal("a stream that opened after CloseAll is still open")
	}
}

// TestShutdownDoesNotWaitForSSE is the shutdown path of main: CloseAll on
// RegisterOnShutdown ends an open stream, thus Shutdown returns before its
// timeout.
func TestShutdownDoesNotWaitForSSE(t *testing.T) {
	m := NewSSEManager()
	started := make(chan struct{})
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		defer m.RegisterSSECancel("c1", 0, cancel)()
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		close(started)
		<-ctx.Done()
	}))
	srv.Config.RegisterOnShutdown(func() { m.CloseAll() })
	srv.Start()
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatalf("stream request failed: %v", err)
	}
	defer resp.Body.Close()
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Config.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown waited for the open stream: %v", err)
	}
}
