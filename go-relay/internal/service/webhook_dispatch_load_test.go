package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

// hashUserStore is a model.UserStore that resolves account hashes from a map
// and counts the lookups.
type hashUserStore struct {
	model.UserStore
	mu    sync.Mutex
	users map[string]int64
	err   error
	calls int
}

func (s *hashUserStore) FindByAPIKeyHash(_ context.Context, hash string) (*model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	id, ok := s.users[hash]
	if !ok {
		return nil, nil
	}
	return &model.User{ID: id}, nil
}

func (s *hashUserStore) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

// countingWebhookStore counts the per-event webhook loads.
type countingWebhookStore struct {
	*fakeWebhookStore
	mu    sync.Mutex
	loads int
}

func (s *countingWebhookStore) FindEnabledByUser(ctx context.Context, userID int64) ([]*model.Webhook, error) {
	s.mu.Lock()
	s.loads++
	s.mu.Unlock()
	return s.fakeWebhookStore.FindEnabledByUser(ctx, userID)
}

func (s *countingWebhookStore) loadCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loads
}

// TestHashEventSkipsWebhookLoadWithoutSubscription proves an event published by
// account hash loads the webhooks only when the account subscribes to it.
func TestHashEventSkipsWebhookLoadWithoutSubscription(t *testing.T) {
	var hits int32
	srv := countingWebhookTarget(t, &hits)
	wh := &model.Webhook{ID: 1, UserID: 42, URL: srv.URL, Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventConnect})
	store := &countingWebhookStore{fakeWebhookStore: newFakeWebhookStore(wh)}
	users := &hashUserStore{users: map[string]int64{"hash-42": 42, "hash-43": 43}}

	d := NewWebhookDispatcher(store, users, nil, allowLoopback(), "")
	d.ctx = context.Background()
	d.loadAllNeeds(context.Background())

	d.processEvent(webhookEvent{apiKeyHash: "hash-42", clientID: "c", event: model.WebhookEventRoll})
	d.processEvent(webhookEvent{apiKeyHash: "hash-43", clientID: "c", event: model.WebhookEventConnect})
	if got := store.loadCount(); got != 0 {
		t.Fatalf("unsubscribed events loaded webhooks %d time(s), want 0", got)
	}

	d.processEvent(webhookEvent{apiKeyHash: "hash-42", clientID: "c", event: model.WebhookEventDisconnect})
	if got := store.loadCount(); got != 0 {
		t.Fatalf("event outside the subscription loaded webhooks %d time(s), want 0", got)
	}

	d.processEvent(webhookEvent{apiKeyHash: "hash-42", clientID: "c", event: model.WebhookEventConnect})
	d.wg.Wait()
	if got := store.loadCount(); got != 1 {
		t.Fatalf("subscribed event loaded webhooks %d time(s), want 1", got)
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("subscribed event delivered %d time(s), want 1", got)
	}
}

// TestResolveUserIDCachesMiss proves an unknown hash is looked up once per
// miss TTL, while a failed lookup is not cached.
func TestResolveUserIDCachesMiss(t *testing.T) {
	users := &hashUserStore{users: map[string]int64{}}
	d := NewWebhookDispatcher(newFakeWebhookStore(), users, nil, urlguard.ParseAllowlist(""), "")
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if got := d.resolveUserID(ctx, "unknown"); got != 0 {
			t.Fatalf("resolveUserID(unknown) = %d, want 0", got)
		}
	}
	if got := users.callCount(); got != 1 {
		t.Fatalf("unknown hash looked up %d time(s), want 1", got)
	}

	// After the miss expires, a hash that is now on record resolves.
	users.mu.Lock()
	users.users["unknown"] = 9
	users.mu.Unlock()
	d.hashMu.Lock()
	delete(d.hashUsers, "unknown")
	d.hashMu.Unlock()
	if got := d.resolveUserID(ctx, "unknown"); got != 9 {
		t.Fatalf("resolveUserID after expiry = %d, want 9", got)
	}

	users.mu.Lock()
	users.err = errors.New("database unreachable")
	users.mu.Unlock()
	before := users.callCount()
	d.resolveUserID(ctx, "faulty")
	d.resolveUserID(ctx, "faulty")
	if got := users.callCount() - before; got != 2 {
		t.Fatalf("failed lookups = %d, want 2 (an error must not be cached)", got)
	}
}
