package service

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

func TestWebhookCacheSweepDropsExpiredEntries(t *testing.T) {
	d := NewWebhookDispatcher(nil, nil, nil, urlguard.ParseAllowlist(""), "")
	now := time.Now()
	d.hashUsers["live"] = hashCacheEntry{userID: 1, expiresAt: now.Add(time.Minute)}
	d.hashUsers["old"] = hashCacheEntry{userID: 2, expiresAt: now.Add(-time.Second)}
	d.keyAuth[1] = keyAuthorityEntry{live: true, expiresAt: now.Add(time.Minute)}
	d.keyAuth[2] = keyAuthorityEntry{live: true, expiresAt: now.Add(-time.Second)}

	d.sweepCaches(now)

	if _, ok := d.hashUsers["live"]; !ok {
		t.Error("the sweep removed a live hash entry")
	}
	if _, ok := d.hashUsers["old"]; ok {
		t.Error("an expired hash entry stays after the sweep")
	}
	if _, ok := d.keyAuth[1]; !ok {
		t.Error("the sweep removed a live key entry")
	}
	if _, ok := d.keyAuth[2]; ok {
		t.Error("an expired key entry stays after the sweep")
	}
}

func TestWebhookSweepLoopStopsWhenTheContextIsDone(t *testing.T) {
	d := NewWebhookDispatcher(nil, nil, nil, urlguard.ParseAllowlist(""), "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d.ctx = ctx
	d.wg.Add(1)
	done := make(chan struct{})
	go func() {
		d.sweepLoop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the webhook cache sweep still runs after its context is done")
	}
	d.wg.Wait()
}
