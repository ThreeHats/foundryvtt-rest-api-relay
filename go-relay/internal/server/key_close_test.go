package server

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// useSSEManager points the SSE close hook at a new manager for one test.
func useSSEManager(t *testing.T) *helpers.SSEManager {
	t.Helper()
	m := helpers.NewSSEManager()
	prev := ws.CloseSSEForScopedKey
	ws.CloseSSEForScopedKey = m.CloseForScopedKey
	t.Cleanup(func() { ws.CloseSSEForScopedKey = prev })
	return m
}

// openStream registers one SSE stream of a key and gives its context.
func openStream(t *testing.T, m *helpers.SSEManager, keyID int64) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	m.RegisterSSECancel("fvtt_a", keyID, cancel)
	return ctx
}

func keyClosePayload(t *testing.T, keyID int64, origin string) string {
	t.Helper()
	b, err := json.Marshal(keyCloseMsg{KeyID: keyID, CloseCode: 4002, Reason: "API key deleted", Origin: origin})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestKeyCloseMessageEndsTheStreamsOfThatKey is the peer side: a broadcast from
// another instance ends the streams of the key on this instance.
func TestKeyCloseMessageEndsTheStreamsOfThatKey(t *testing.T) {
	m := useSSEManager(t)
	s := &Server{cfg: &config.Config{NodeID: "node-b"}}
	stream := openStream(t, m, 7)
	other := openStream(t, m, 8)

	s.handleKeyCloseMessage(keyClosePayload(t, 7, "node-a"))

	if stream.Err() == nil {
		t.Error("the stream of key 7 is still open after the broadcast")
	}
	if other.Err() != nil {
		t.Error("the broadcast for key 7 closed the stream of key 8")
	}
}

// TestKeyCloseMessageIgnoresItsOwnOrigin: the publisher already closed its
// streams, thus its own message must do nothing.
func TestKeyCloseMessageIgnoresItsOwnOrigin(t *testing.T) {
	m := useSSEManager(t)
	s := &Server{cfg: &config.Config{NodeID: "node-b"}}
	stream := openStream(t, m, 7)

	s.handleKeyCloseMessage(keyClosePayload(t, 7, "node-b"))
	s.handleKeyCloseMessage(keyClosePayload(t, 0, "node-a"))
	s.handleKeyCloseMessage("not json")

	if stream.Err() != nil {
		t.Error("a message from this instance, a key id 0 or a bad payload closed a stream")
	}
}

// TestKeyCloseIsPublished: a close on one instance publishes the key id.
func TestKeyCloseIsPublished(t *testing.T) {
	useSSEManager(t)
	var gotKey int64
	var gotCode int
	prev := ws.PublishScopedKeyClose
	ws.PublishScopedKeyClose = func(keyID int64, closeCode int, reason string) {
		gotKey, gotCode = keyID, closeCode
	}
	t.Cleanup(func() { ws.PublishScopedKeyClose = prev })

	ws.CloseClientAPIConnectionsForScopedKey(7, 4002, "API key deleted")
	if gotKey != 7 || gotCode != 4002 {
		t.Errorf("published key %d code %d, want key 7 code 4002", gotKey, gotCode)
	}

	gotKey = 0
	ws.CloseClientAPIConnectionsForScopedKeyLocal(9, 4002, "peer close")
	if gotKey != 0 {
		t.Error("the local close published a broadcast")
	}
}

// TestKeyCloseBroadcastReachesAPeer runs the broadcast through a real Redis
// from instance A to instance B. Set REDIS_TEST_URL to a scratch database:
//
//	REDIS_TEST_URL=redis://127.0.0.1:6379/15 go test ./internal/server/ -run KeyClose
func TestKeyCloseBroadcastReachesAPeer(t *testing.T) {
	url := os.Getenv("REDIS_TEST_URL")
	if url == "" {
		t.Skip("set REDIS_TEST_URL to run the key close broadcast check")
	}
	rc, err := config.NewRedisClient(&config.Config{RedisURL: url})
	if err != nil {
		t.Fatalf("redis: %v", err)
	}
	t.Cleanup(func() { rc.Close() })

	m := useSSEManager(t)
	a := &Server{cfg: &config.Config{NodeID: "node-a"}, redis: rc}
	b := &Server{cfg: &config.Config{NodeID: "node-b"}, redis: rc}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b.startKeyCloseSubscriber(ctx)

	// B holds the stream. A publishes only, as the instance that handled the
	// delete: A has no stream of the key.
	stream := openStream(t, m, 4360)

	// The subscription starts in the background, thus publish until B acts.
	deadline := time.After(10 * time.Second)
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	for stream.Err() == nil {
		a.publishKeyClose(4360, 4002, "API key deleted")
		select {
		case <-deadline:
			t.Fatal("instance B did not close the stream of the key after the broadcast")
		case <-tick.C:
		}
	}
}
