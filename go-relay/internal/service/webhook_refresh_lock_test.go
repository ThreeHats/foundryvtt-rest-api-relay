package service

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// slowReadStore holds the FindEnabledByUser call of one account until the test
// lets it go or the context of the call ends.
type slowReadStore struct {
	*fakeWebhookStore
	slowUser int64
	started  chan struct{}
	release  chan struct{}
}

func (s *slowReadStore) FindEnabledByUser(ctx context.Context, userID int64) ([]*model.Webhook, error) {
	if userID == s.slowUser {
		close(s.started)
		select {
		case <-s.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return s.fakeWebhookStore.FindEnabledByUser(ctx, userID)
}

func newSlowReadStore(slowUser int64, whs ...*model.Webhook) *slowReadStore {
	return &slowReadStore{
		fakeWebhookStore: newFakeWebhookStore(whs...),
		slowUser:         slowUser,
		started:          make(chan struct{}),
		release:          make(chan struct{}),
	}
}

// TestASlowRefreshDoesNotHoldOtherAccounts: the refresh of one account waits
// for a slow database read. The refresh of a different account must not wait
// for it.
func TestASlowRefreshDoesNotHoldOtherAccounts(t *testing.T) {
	other := &model.Webhook{ID: 1, UserID: 8, URL: "https://example.com/a", Secret: "s", Enabled: true}
	other.SetEvents([]string{model.WebhookEventChat})
	store := newSlowReadStore(7, other)
	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")

	slowDone := make(chan struct{})
	go func() { d.RefreshUser(context.Background(), 7); close(slowDone) }()
	<-store.started

	otherDone := make(chan struct{})
	go func() { d.RefreshUser(context.Background(), 8); close(otherDone) }()
	select {
	case <-otherDone:
	case <-time.After(2 * time.Second):
		t.Error("the refresh of account 8 waited for the slow read of account 7")
	}
	close(store.release)
	<-slowDone
	<-otherDone
	if !d.NeedsChannel(8, "chat-events") {
		t.Error("the refresh of account 8 did not write its needs")
	}
	if n := d.refreshLocks.size(); n != 0 {
		t.Errorf("%d account locks stay after the refreshes, want 0", n)
	}
}

// TestRefreshReadHasItsOwnTimeLimit: a caller gives a context with no deadline,
// and the database read does not return. The refresh must end, or it holds the
// lock of the account with no limit.
func TestRefreshReadHasItsOwnTimeLimit(t *testing.T) {
	orig := needsRefreshReadTimeout
	needsRefreshReadTimeout = 50 * time.Millisecond
	t.Cleanup(func() { needsRefreshReadTimeout = orig })

	store := newSlowReadStore(7)
	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
	done := make(chan struct{})
	go func() { d.RefreshUser(context.Background(), 7); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		close(store.release)
		t.Fatal("the refresh did not end: the read has no time limit")
	}
}
