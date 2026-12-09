package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// flakyLoadStore fails FindAllEnabled until ok is set.
type flakyLoadStore struct {
	*fakeWebhookStore
	ok    atomic.Bool
	loads atomic.Int32
}

func (s *flakyLoadStore) FindAllEnabled(ctx context.Context) ([]*model.Webhook, error) {
	s.loads.Add(1)
	if !s.ok.Load() {
		return nil, errors.New("database unreachable")
	}
	return s.fakeWebhookStore.FindAllEnabled(ctx)
}

// TestNeedsLoadRetriesAfterStartupFailure proves that a failed startup load
// does not drop events or switch channels off, and that a retry fills the cache.
func TestNeedsLoadRetriesAfterStartupFailure(t *testing.T) {
	origMin, origMax := needsLoadRetryMin, needsLoadRetryMax
	needsLoadRetryMin, needsLoadRetryMax = time.Millisecond, 4*time.Millisecond
	t.Cleanup(func() { needsLoadRetryMin, needsLoadRetryMax = origMin, origMax })

	var hits int32
	srv := countingWebhookTarget(t, &hits)
	wh := &model.Webhook{ID: 1, UserID: 42, URL: srv.URL, Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	store := &flakyLoadStore{fakeWebhookStore: newFakeWebhookStore(wh)}

	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
	loaded := make(chan struct{})
	d.OnNeedsLoaded = func() { close(loaded) }
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		d.Wait()
	}()
	d.Start(ctx)

	// The cache is not loaded yet, thus every channel counts as needed.
	if !d.NeedsChannel(42, "chat-events") {
		t.Fatal("NeedsChannel before the first load = false, want true")
	}

	// An event is not dropped. It goes to the database lookup and is delivered.
	d.PublishForUser(42, "c", model.WebhookEventRoll, nil)
	deadline := time.Now().Add(5 * time.Second)
	for atomic.LoadInt32(&hits) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("event published before the first load was not delivered")
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Let a few retries fail, then let the database answer.
	for store.loads.Load() < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("loads = %d, want at least 3 attempts", store.loads.Load())
		}
		time.Sleep(time.Millisecond)
	}
	store.ok.Store(true)

	select {
	case <-loaded:
	case <-time.After(5 * time.Second):
		t.Fatal("OnNeedsLoaded did not run after the database recovered")
	}
	if !d.NeedsChannel(42, "roll-events") {
		t.Error("NeedsChannel(roll-events) after load = false, want true")
	}
	if d.NeedsChannel(42, "chat-events") {
		t.Error("NeedsChannel(chat-events) after load = true, want false")
	}
}

// slowSnapshotStore gives an old snapshot from FindAllEnabled after the test
// lets it go. FindEnabledByUser reads the current rows.
type slowSnapshotStore struct {
	*fakeWebhookStore
	started chan struct{}
	release chan struct{}
	old     []*model.Webhook
}

func (s *slowSnapshotStore) FindAllEnabled(ctx context.Context) ([]*model.Webhook, error) {
	close(s.started)
	<-s.release
	return s.old, nil
}

// TestFullLoadKeepsAUserRefreshedDuringIt: a full load reads its snapshot, a
// webhook create then refreshes one user, and the full load ends. The new
// webhook must keep its channel.
func TestFullLoadKeepsAUserRefreshedDuringIt(t *testing.T) {
	wh := &model.Webhook{ID: 1, UserID: 7, URL: "https://example.com/hook", Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventChat})
	store := &slowSnapshotStore{
		fakeWebhookStore: newFakeWebhookStore(wh),
		started:          make(chan struct{}),
		release:          make(chan struct{}),
		old:              nil, // the snapshot is older than the webhook
	}
	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")

	done := make(chan bool)
	go func() { done <- d.loadAllNeeds(context.Background()) }()
	<-store.started
	d.RefreshUser(context.Background(), 7)
	close(store.release)
	if !<-done {
		t.Fatal("the full load failed")
	}
	if !d.NeedsChannel(7, "chat-events") {
		t.Error("the full load replaced a refresh that ran during it")
	}
}
