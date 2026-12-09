package service

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// staleFirstReadStore gives the first FindEnabledByUser call an old snapshot,
// and holds that call until the test lets it go. Each later call reads the
// current rows.
type staleFirstReadStore struct {
	*fakeWebhookStore
	calls   int32
	started chan struct{}
	release chan struct{}
	old     []*model.Webhook
}

func (s *staleFirstReadStore) FindEnabledByUser(ctx context.Context, userID int64) ([]*model.Webhook, error) {
	if atomic.AddInt32(&s.calls, 1) == 1 {
		close(s.started)
		<-s.release
		return s.old, nil
	}
	return s.fakeWebhookStore.FindEnabledByUser(ctx, userID)
}

// TestTwoRefreshesKeepTheNewerRead: refresh A reads the rows, a second webhook
// is created, and refresh B reads both rows. A must not write its older read
// after B.
func TestTwoRefreshesKeepTheNewerRead(t *testing.T) {
	roll := &model.Webhook{ID: 1, UserID: 7, URL: "https://example.com/a", Secret: "s", Enabled: true}
	roll.SetEvents([]string{model.WebhookEventRoll})
	chat := &model.Webhook{ID: 2, UserID: 7, URL: "https://example.com/b", Secret: "s", Enabled: true}
	chat.SetEvents([]string{model.WebhookEventChat})
	store := &staleFirstReadStore{
		fakeWebhookStore: newFakeWebhookStore(roll, chat),
		started:          make(chan struct{}),
		release:          make(chan struct{}),
		old:              []*model.Webhook{roll},
	}
	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
	if !d.loadAllNeeds(context.Background()) {
		t.Fatal("the full load failed")
	}

	aDone := make(chan struct{})
	go func() { d.RefreshUser(context.Background(), 7); close(aDone) }()
	<-store.started
	bDone := make(chan struct{})
	go func() { d.RefreshUser(context.Background(), 7); close(bDone) }()
	// B must wait for A. Give B the time to complete if nothing holds it.
	select {
	case <-bDone:
	case <-time.After(100 * time.Millisecond):
	}
	close(store.release)
	<-aDone
	<-bDone

	if !d.NeedsChannel(7, "chat-events") {
		t.Error("the older read replaced the newer one: the chat channel is not needed")
	}
}
