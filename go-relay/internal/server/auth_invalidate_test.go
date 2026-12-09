package server

// Checks the auth-cache eviction broadcast against a real Redis. Every instance
// that can read the channel sees its payload, thus the payload must not hold a
// key. Set REDIS_TEST_URL to a scratch database to run it:
//
//	REDIS_TEST_URL=redis://127.0.0.1:6379/15 go test ./internal/server/ -run AuthInvalidate

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func TestAuthInvalidatePayloadHoldsNoPlaintextKey(t *testing.T) {
	url := os.Getenv("REDIS_TEST_URL")
	if url == "" {
		t.Skip("set REDIS_TEST_URL to run the auth invalidation broadcast check")
	}
	rc, err := config.NewRedisClient(&config.Config{RedisURL: url})
	if err != nil {
		t.Fatalf("redis: %v", err)
	}
	t.Cleanup(func() { rc.Close() })

	s := &Server{cfg: config.Load(), redis: rc}
	appmw.SetAuthInvalidationPublisher(s.publishAuthInvalidation)
	t.Cleanup(func() { appmw.SetAuthInvalidationPublisher(nil) })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pubsub := rc.Subscribe(ctx, authInvalidateChannel)
	t.Cleanup(func() { pubsub.Close() })
	if _, err := pubsub.Receive(ctx); err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	const rawKey = "plaintext-scoped-key-on-the-wire"
	keyHash := model.HashAPIKey(rawKey)
	appmw.InvalidateCachedAuth(keyHash)

	msg, err := pubsub.ReceiveMessage(ctx)
	if err != nil {
		t.Fatalf("receive: %v", err)
	}
	if strings.Contains(msg.Payload, rawKey) {
		t.Fatalf("the broadcast holds the plaintext key: %s", msg.Payload)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(msg.Payload), &got); err != nil {
		t.Fatalf("payload: %v", err)
	}
	if _, ok := got["apiKey"]; ok {
		t.Errorf("the broadcast still has an apiKey field: %s", msg.Payload)
	}
	if got["keyHash"] != keyHash {
		t.Errorf("keyHash = %v, want %s", got["keyHash"], keyHash)
	}
}
