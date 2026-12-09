package worker

// Checks the fleet-wide headless caps against a real Redis. Set REDIS_TEST_URL
// to run it:
//
//	REDIS_TEST_URL=redis://127.0.0.1:6379/9 go test ./internal/worker/ -run GlobalCap -v
//
// Without the variable it skips, because the Lua script needs a server.
//
// Two limits exist. MAX_HEADLESS_SESSIONS counts the sessions of ONE account
// across every instance. MAX_HEADLESS_SESSIONS_FLEET counts every account
// together, and it is absent by default. Before, one number did both jobs, thus
// the first account to reach it refused every other tenant.

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
)

func redisTestManager(t *testing.T, maxSessions int) (*HeadlessManager, *redis.Client) {
	t.Helper()
	rawURL := os.Getenv("REDIS_TEST_URL")
	if rawURL == "" {
		t.Skip("set REDIS_TEST_URL to run the fleet-wide cap check")
	}
	rc, err := config.NewRedisClient(&config.Config{RedisURL: rawURL})
	if err != nil || rc == nil {
		// REDIS_TEST_URL asks for these tests, thus a Redis that is down is a
		// failure and not a skip.
		t.Fatalf("REDIS_TEST_URL is set, but Redis is not reachable: %v", err)
	}
	client := rc.Client()
	clearSessionKeys(t, client)
	t.Cleanup(func() {
		clearSessionKeys(t, client)
		rc.Close()
	})

	m := newCapTestManager(maxSessions)
	m.redis = rc
	return m, client
}

func clearSessionKeys(t *testing.T, client *redis.Client) {
	t.Helper()
	ctx := context.Background()
	keys, err := client.Keys(ctx, globalSessionsKeyPrefix+"*").Result()
	if err != nil {
		t.Fatalf("could not list %s*: %v", globalSessionsKeyPrefix, err)
	}
	keys = append(keys, fleetSessionsKey)
	if err := client.Del(ctx, keys...).Err(); err != nil {
		t.Fatalf("could not clear the session keys: %v", err)
	}
}

// Two instances share one Redis. The local map cannot see the other instance,
// thus the cap must come from Redis.
func TestGlobalCapHoldsAcrossInstancesForOneAccount(t *testing.T) {
	const cap = 3
	instanceA, client := redisTestManager(t, cap)
	instanceB := newCapTestManager(cap)
	instanceB.redis = instanceA.redis

	granted := 0
	for i := 0; i < 10; i++ {
		m := instanceA
		if i%2 == 1 {
			m = instanceB
		}
		if _, err := m.reserveSessionSlot("acct-a"); err == nil {
			granted++
		}
	}
	if granted != cap {
		t.Fatalf("%d reservations passed across two instances, want %d", granted, cap)
	}

	count, err := client.ZCard(context.Background(), accountSessionsKey("acct-a")).Result()
	if err != nil {
		t.Fatalf("ZCARD: %v", err)
	}
	if int(count) != cap {
		t.Fatalf("the account set holds %d members, want %d", count, cap)
	}
}

// M-G: the number is per account. One account at its fleet-wide limit must
// leave every other account alone. Before, both accounts shared one set.
func TestGlobalCapIsPerAccount(t *testing.T) {
	const cap = 2
	instanceA, client := redisTestManager(t, cap)
	instanceB := newCapTestManager(cap)
	instanceB.redis = instanceA.redis

	// acct-a fills its own fleet-wide allowance from instance A.
	for i := 0; i < cap; i++ {
		if _, err := instanceA.reserveSessionSlot("acct-a"); err != nil {
			t.Fatalf("reservation %d for acct-a: %v", i, err)
		}
	}
	if _, err := instanceB.reserveSessionSlot("acct-a"); err == nil {
		t.Fatal("acct-a passed its fleet-wide cap from a second instance")
	}

	// A second tenant, on the instance acct-a filled, must still start.
	for i := 0; i < cap; i++ {
		if _, err := instanceA.reserveSessionSlot("acct-b"); err != nil {
			t.Fatalf("acct-b was refused because acct-a is full: %v", err)
		}
	}
	count, _ := client.ZCard(context.Background(), accountSessionsKey("acct-b")).Result()
	if int(count) != cap {
		t.Fatalf("the acct-b set holds %d members, want %d", count, cap)
	}
}

// The deployment-wide ceiling is a separate number, and it counts every
// account together.
func TestFleetCapCountsEveryAccount(t *testing.T) {
	const fleet = 3
	m, client := redisTestManager(t, 10)
	m.fleetSessions = fleet

	granted := 0
	for i := 0; i < 10; i++ {
		// A different account each time, thus only the fleet ceiling can refuse.
		if _, err := m.reserveSessionSlot(uniqueAccount(i)); err == nil {
			granted++
		}
	}
	if granted != fleet {
		t.Fatalf("%d reservations passed the fleet ceiling, want %d", granted, fleet)
	}
	count, _ := client.ZCard(context.Background(), fleetSessionsKey).Result()
	if int(count) != fleet {
		t.Fatalf("the fleet set holds %d members, want %d", count, fleet)
	}
}

// Without MAX_HEADLESS_SESSIONS_FLEET there is no deployment-wide limit: every
// account gets its own allowance.
func TestNoFleetCapByDefault(t *testing.T) {
	const cap = 2
	m, client := redisTestManager(t, cap)

	for i := 0; i < 10; i++ {
		if _, err := m.reserveSessionSlot(uniqueAccount(i)); err != nil {
			t.Fatalf("account %d was refused with no fleet ceiling set: %v", i, err)
		}
	}
	if exists, _ := client.Exists(context.Background(), fleetSessionsKey).Result(); exists != 0 {
		t.Fatal("the fleet set was written with no fleet ceiling configured")
	}
}

// Concurrent reservations for one account across instances must not exceed the
// cap. Run with -race.
func TestGlobalCapIsAtomicUnderConcurrency(t *testing.T) {
	const cap = 4
	const callers = 40
	m, _ := redisTestManager(t, cap)

	var wg sync.WaitGroup
	var mu sync.Mutex
	granted := 0
	start := make(chan struct{})
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, err := m.reserveSessionSlot("acct-a"); err == nil {
				mu.Lock()
				granted++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()

	if granted != cap {
		t.Fatalf("%d of %d concurrent reservations passed the global cap, want %d", granted, callers, cap)
	}
}

// An instance that stops without releasing its members must not hold fleet
// slots for ever.
func TestGlobalCapDropsAbandonedMembers(t *testing.T) {
	const cap = 2
	m, client := redisTestManager(t, cap)
	ctx := context.Background()

	stale := float64(time.Now().Add(-2 * globalSessionMaxAge).Unix())
	if err := client.ZAdd(ctx, accountSessionsKey("acct-a"),
		redis.Z{Score: stale, Member: "dead-1"},
		redis.Z{Score: stale, Member: "dead-2"},
	).Err(); err != nil {
		t.Fatalf("ZADD: %v", err)
	}

	if _, err := m.reserveSessionSlot("acct-a"); err != nil {
		t.Fatalf("abandoned members blocked a new session: %v", err)
	}
	if err := client.ZScore(ctx, accountSessionsKey("acct-a"), "dead-1").Err(); err != redis.Nil {
		t.Errorf("the abandoned member is still counted (err=%v)", err)
	}
}

// A releasing launch must give both slots back.
func TestGlobalSlotIsReleased(t *testing.T) {
	const cap = 1
	m, client := redisTestManager(t, cap)
	m.fleetSessions = 1
	ctx := context.Background()

	id, err := m.reserveSessionSlot("acct-a")
	if err != nil {
		t.Fatalf("first reservation: %v", err)
	}
	m.releaseSessionSlot(id, false)

	count, _ := client.ZCard(ctx, accountSessionsKey("acct-a")).Result()
	if count != 0 {
		t.Fatalf("the account set holds %d members after a release, want 0", count)
	}
	if count, _ := client.ZCard(ctx, fleetSessionsKey).Result(); count != 0 {
		t.Fatalf("the fleet set holds %d members after a release, want 0", count)
	}
	if _, err := m.reserveSessionSlot("acct-b"); err != nil {
		t.Fatalf("the fleet slot was not released: %v", err)
	}
}

// A refused fleet ceiling must not leave the account slot behind: the account
// would then lose an allowance it never used.
func TestFleetRefusalReturnsTheAccountSlot(t *testing.T) {
	m, client := redisTestManager(t, 5)
	m.fleetSessions = 1
	ctx := context.Background()

	if _, err := m.reserveSessionSlot("acct-a"); err != nil {
		t.Fatalf("first reservation: %v", err)
	}
	if _, err := m.reserveSessionSlot("acct-b"); err == nil {
		t.Fatal("a second account passed a fleet ceiling of 1")
	}
	count, _ := client.ZCard(ctx, accountSessionsKey("acct-b")).Result()
	if count != 0 {
		t.Fatalf("the refused account holds %d fleet-wide members, want 0", count)
	}
}

// Every account gets a key of its own, and the account identifier never
// appears in it.
func TestAccountSessionsKeyIsPerAccountAndOpaque(t *testing.T) {
	a := accountSessionsKey("hash-of-key-a")
	b := accountSessionsKey("hash-of-key-b")
	if a == b {
		t.Fatal("two accounts share one key")
	}
	if a != accountSessionsKey("hash-of-key-a") {
		t.Fatal("the key is not stable for one account")
	}
	if strings.Contains(a, "hash-of-key-a") {
		t.Fatalf("the key %q carries the account identifier", a)
	}
}

func uniqueAccount(i int) string {
	return "acct-" + string(rune('a'+i%26)) + string(rune('0'+i/26))
}
