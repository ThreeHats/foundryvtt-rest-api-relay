package middleware

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func returnsOnCancel(t *testing.T, name string, loop func(context.Context)) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		loop(ctx)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("%s still runs after its context is done", name)
	}
}

func TestCleanupLoopsStopWhenTheContextIsDone(t *testing.T) {
	returnsOnCancel(t, "admin slow-down sweep", newAdminSlowDownTracker(1, time.Minute).cleanupLoop)
	returnsOnCancel(t, "admin account failure sweep", newAdminAccountFailureTracker(1, time.Minute).cleanupLoop)
	returnsOnCancel(t, "auth cache sweep", authCacheSweepLoop)
}

func TestAdminSlowDownSweepDropsOnlyExpiredEntries(t *testing.T) {
	tr := newAdminSlowDownTracker(1, time.Minute)
	tr.RecordFailure("old@example.com")
	tr.RecordFailure("new@example.com")
	tr.state["old@example.com"].slowedUntil = time.Now().Add(-time.Second)

	tr.sweep(time.Now())

	if _, ok := tr.state["old@example.com"]; ok {
		t.Fatal("an expired slow-down stays after the sweep")
	}
	if !tr.IsSlowed("new@example.com") {
		t.Fatal("the sweep removed a slow-down that is still in force")
	}
}

func TestAuthCacheSweepDropsExpiredEntries(t *testing.T) {
	const liveHash, oldHash = "sweep-live-hash", "sweep-old-hash"
	const liveKey, oldKey int64 = 9101, 9102
	t.Cleanup(func() {
		InvalidateCachedAuthLocal(liveHash)
		InvalidateCachedAuthLocal(oldHash)
		scopedUsageReset(liveKey)
		scopedUsageReset(oldKey)
		keyLastUsed.mu.Lock()
		delete(keyLastUsed.seen, liveKey)
		delete(keyLastUsed.seen, oldKey)
		keyLastUsed.mu.Unlock()
	})

	setCachedAuth(liveHash, verifiedUser(), &model.ApiKey{ID: liveKey}, authCacheGeneration())
	setCachedAuth(oldHash, verifiedUser(), &model.ApiKey{ID: oldKey}, authCacheGeneration())
	authCacheMu.Lock()
	authCacheMap[oldHash].expiresAt = time.Now().Add(-time.Second)
	authCacheMu.Unlock()

	scopedUsageAdd(liveKey)
	scopedUsageAdd(oldKey)
	scopedUsageMu.Lock()
	u := scopedUsageDelta[oldKey]
	u.lastAdd = time.Now().Add(-2 * authCacheTTL)
	scopedUsageDelta[oldKey] = u
	scopedUsageMu.Unlock()

	keyLastUsed.due(liveKey)
	keyLastUsed.due(oldKey)
	keyLastUsed.mu.Lock()
	keyLastUsed.seen[oldKey] = time.Now().Add(-2 * time.Minute)
	keyLastUsed.mu.Unlock()

	sweepAuthCache(time.Now())

	authCacheMu.RLock()
	_, liveCached := authCacheMap[liveHash]
	_, oldCached := authCacheMap[oldHash]
	authCacheMu.RUnlock()
	if !liveCached || oldCached {
		t.Fatalf("auth cache after sweep: live=%v old=%v, want live only", liveCached, oldCached)
	}

	if got := scopedUsageSince(liveKey); got != 1 {
		t.Fatalf("live usage count = %d after sweep, want 1", got)
	}
	scopedUsageMu.Lock()
	_, oldCounted := scopedUsageDelta[oldKey]
	scopedUsageMu.Unlock()
	if oldCounted {
		t.Fatal("a usage count older than the cache TTL stays after the sweep")
	}

	keyLastUsed.mu.Lock()
	_, liveSeen := keyLastUsed.seen[liveKey]
	_, oldSeen := keyLastUsed.seen[oldKey]
	keyLastUsed.mu.Unlock()
	if !liveSeen || oldSeen {
		t.Fatalf("lastUsedAt throttle after sweep: live=%v old=%v, want live only", liveSeen, oldSeen)
	}
}
