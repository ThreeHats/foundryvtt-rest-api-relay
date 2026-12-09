package service

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// mutableKeyStore is a model.ApiKeyStore whose single key can change between
// deliveries, and whose lookup can be made to fail. It stands in for an owner
// editing a delegated key, and for a database that is briefly unreachable.
type mutableKeyStore struct {
	model.ApiKeyStore
	mu    sync.Mutex
	key   *model.ApiKey
	err   error
	calls int
}

func (s *mutableKeyStore) FindByID(_ context.Context, id int64) (*model.ApiKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	if s.key == nil || s.key.ID != id {
		return nil, nil
	}
	cp := *s.key
	return &cp, nil
}

func (s *mutableKeyStore) set(key *model.ApiKey, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.key, s.err = key, err
}

func (s *mutableKeyStore) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

// expireKeyAuthority drops one cached authority entry, standing in for the
// TTL running out after an owner edits the key.
func expireKeyAuthority(d *WebhookDispatcher, id int64) {
	d.keyMu.Lock()
	delete(d.keyAuth, id)
	d.keyMu.Unlock()
}

// countingWebhookTarget is an endpoint that counts the deliveries it gets.
func countingWebhookTarget(t *testing.T, hits *int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(hits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// keyBoundWebhook builds a webhook created by key 7 and bound to the given
// clients, as the create endpoint would record it.
func keyBoundWebhook(url string, clientIDs ...string) *model.Webhook {
	wh := &model.Webhook{
		ID: 1, UserID: 1, URL: url, Secret: "s", Enabled: true,
		ApiKeyID: sql.NullInt64{Int64: 7, Valid: true},
	}
	wh.SetEvents([]string{model.WebhookEventRoll})
	wh.SetScopedClientIDs(clientIDs)
	return wh
}

// TestDeliveryStopsWhenCreatingKeyIsNarrowed proves revocation-by-narrowing
// works: the binding copied at registration is not the authority. The key's
// CURRENT client list is. Narrowing the key to another world stops the
// deliveries the key set up.
func TestDeliveryStopsWhenCreatingKeyIsNarrowed(t *testing.T) {
	var hits int32
	srv := countingWebhookTarget(t, &hits)

	store := newFakeWebhookStore(keyBoundWebhook(srv.URL, "foundry-x"))
	keys := &mutableKeyStore{key: &model.ApiKey{
		ID: 7, Enabled: true, Scopes: model.ScopeEventsSubscribe,
		ScopedClientIDs: sql.NullString{String: "foundry-x", Valid: true},
	}}
	d := NewWebhookDispatcher(store, nil, keys, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	d.deliver(1, "foundry-x", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("in-scope delivery arrived %d time(s), want 1", got)
	}

	// The owner narrows the key to a different world. The cache must not
	// keep the old binding alive.
	keys.set(&model.ApiKey{
		ID: 7, Enabled: true, Scopes: model.ScopeEventsSubscribe,
		ScopedClientIDs: sql.NullString{String: "foundry-y", Valid: true},
	}, nil)
	expireKeyAuthority(d, 7)

	d.deliver(1, "foundry-x", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("narrowed key still delivered (%d hits)", got)
	}

	// The key keeps its own world.
	d.deliver(1, "foundry-y", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("delivery for the key's remaining world = %d hits, want 2", got)
	}
}

// TestDeliveryStopsWhenSubscribeScopeIsRemoved proves the gating scope is
// re-read at delivery time too.
func TestDeliveryStopsWhenSubscribeScopeIsRemoved(t *testing.T) {
	var hits int32
	srv := countingWebhookTarget(t, &hits)

	store := newFakeWebhookStore(keyBoundWebhook(srv.URL))
	keys := &mutableKeyStore{key: &model.ApiKey{ID: 7, Enabled: true, Scopes: model.ScopeEventsSubscribe}}
	d := NewWebhookDispatcher(store, nil, keys, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	d.deliver(1, "foundry-x", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("delivery with events:subscribe = %d hits, want 1", got)
	}

	keys.set(&model.ApiKey{ID: 7, Enabled: true, Scopes: "world:read"}, nil)
	expireKeyAuthority(d, 7)

	d.deliver(1, "foundry-x", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("key without events:subscribe still delivered (%d hits)", got)
	}
}

// TestKeyLookupErrorDoesNotPoisonCache proves a transient database failure
// only skips the delivery in flight. Caching that error as "not live" would
// silence the key for the whole TTL, long after the database recovered.
func TestKeyLookupErrorDoesNotPoisonCache(t *testing.T) {
	var hits int32
	srv := countingWebhookTarget(t, &hits)

	store := newFakeWebhookStore(keyBoundWebhook(srv.URL))
	keys := &mutableKeyStore{err: errors.New("database is unreachable")}
	d := NewWebhookDispatcher(store, nil, keys, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	// Database down: the delivery is skipped, and nothing is cached.
	d.deliver(1, "foundry-x", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("delivery went out while the key state was unknown (%d hits)", got)
	}
	d.keyMu.Lock()
	cached := len(d.keyAuth)
	d.keyMu.Unlock()
	if cached != 0 {
		t.Fatalf("a failed lookup cached %d entr(ies); errors must not be cached", cached)
	}

	// Database back: the very next event delivers, with no wait for a TTL.
	keys.set(&model.ApiKey{ID: 7, Enabled: true, Scopes: model.ScopeEventsSubscribe}, nil)
	d.deliver(1, "foundry-x", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("delivery after recovery = %d hits, want 1", got)
	}
}

// TestKeyAuthorityCachesRealAnswers proves the cache still does its job: a
// real answer is reused instead of hitting the database per attempt.
func TestKeyAuthorityCachesRealAnswers(t *testing.T) {
	var hits int32
	srv := countingWebhookTarget(t, &hits)

	store := newFakeWebhookStore(keyBoundWebhook(srv.URL))
	keys := &mutableKeyStore{key: &model.ApiKey{ID: 7, Enabled: true, Scopes: model.ScopeEventsSubscribe}}
	d := NewWebhookDispatcher(store, nil, keys, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	for i := 0; i < 3; i++ {
		d.deliver(1, "foundry-x", "roll", []byte(`{}`))
	}
	if got := atomic.LoadInt32(&hits); got != 3 {
		t.Fatalf("deliveries = %d, want 3", got)
	}
	if got := keys.callCount(); got != 1 {
		t.Errorf("key lookups = %d, want 1 (the answer is cached)", got)
	}
}

// TestDeliveryStopsWhenCreatingKeyIsBoundToUser covers a key that got a user
// binding after it created the webhook. A webhook delivers GM-level events,
// thus the binding ends the deliveries.
func TestDeliveryStopsWhenCreatingKeyIsBoundToUser(t *testing.T) {
	var hits int32
	srv := countingWebhookTarget(t, &hits)

	store := newFakeWebhookStore(keyBoundWebhook(srv.URL))
	keys := &mutableKeyStore{key: &model.ApiKey{ID: 7, Enabled: true, Scopes: model.ScopeEventsSubscribe}}
	d := NewWebhookDispatcher(store, nil, keys, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	d.deliver(1, "foundry-x", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("delivery before the binding = %d hits, want 1", got)
	}

	bindings := []model.ApiKey{
		{ID: 7, Enabled: true, Scopes: model.ScopeEventsSubscribe,
			ScopedUserID: sql.NullString{String: "Xb3kP9qL2mN8vR1t", Valid: true}},
		{ID: 7, Enabled: true, Scopes: model.ScopeEventsSubscribe,
			ScopedUserIDs: sql.NullString{String: `{"foundry-x":"Xb3kP9qL2mN8vR1t"}`, Valid: true}},
	}
	for i := range bindings {
		keys.set(&bindings[i], nil)
		expireKeyAuthority(d, 7)
		d.deliver(1, "foundry-x", "roll", []byte(`{}`))
		if got := atomic.LoadInt32(&hits); got != 1 {
			t.Fatalf("user-bound key %d still delivered (%d hits)", i, got)
		}
	}
}
