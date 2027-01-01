package worker

import (
	"context"
	"sync"
	"testing"

	"github.com/redis/go-redis/v9"
)

// A tab cancellation can wait on Chrome. Redis slots must already be free
// and the manager mutex must not be held across the wait.
func TestShutdownReleasesBeforeClosingTabs(t *testing.T) {
	f, rc := startFakeRedis(t, false)
	m := slotTestManager(rc)
	addGoneSession(m, "live")
	m.globalSlots["waiting"] = "acct-a"
	closed := 0
	check := func() {
		closed++
		if !m.mu.TryLock() {
			t.Error("closing a tab while holding the session lock")
		} else {
			m.mu.Unlock()
		}
		m.globalSlotsMu.Lock()
		defer m.globalSlotsMu.Unlock()
		if len(m.globalSlots) != 0 {
			t.Error("Chrome can delay release of the account slots")
		}
	}
	m.sessions["live"].ContextCancel = check
	m.pending["waiting"] = &PendingHeadless{ContextCancel: check}
	m.Shutdown()
	m.Shutdown()
	if closed != 2 {
		t.Fatalf("closed %d tabs, want 2", closed)
	}
	f.waitFor(t, "ZREM", "live")
	f.waitFor(t, "ZREM", "waiting")
}

// Reproduce the interleaving between taking a snapshot of live IDs and
// sending the first ZADD. Set REDIS_TEST_URL to a disposable, isolated
// Redis database. The test suite deletes keys in that database.
type releaseOnRefresh struct {
	once    sync.Once
	release func()
}

func (h *releaseOnRefresh) DialHook(next redis.DialHook) redis.DialHook { return next }
func (h *releaseOnRefresh) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}
func (h *releaseOnRefresh) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		if cmd.Name() == "zadd" {
			h.once.Do(h.release)
		}
		return next(ctx, cmd)
	}
}

func TestGlobalCapLateRefreshCannotReviveReleasedID(t *testing.T) {
	m, client := redisTestManager(t, 2)
	m.fleetSessions = 2
	id, err := m.reserveSessionSlot("account")
	if err != nil {
		t.Fatal(err)
	}
	other, err := m.reserveSessionSlot("account")
	if err != nil {
		t.Fatal(err)
	}
	client.AddHook(&releaseOnRefresh{release: func() { m.releaseSessionSlot(id, false) }})
	m.touchGlobalSlot(id, other)
	for _, key := range []string{accountSessionsKey("account"), fleetSessionsKey} {
		ids, err := client.ZRange(context.Background(), key, 0, -1).Result()
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) != 1 || ids[0] != other {
			t.Errorf("late refresh restored a released member or dropped the other session, got %d members", len(ids))
		}
	}
	m.releaseSessionSlot(other, false)
}
