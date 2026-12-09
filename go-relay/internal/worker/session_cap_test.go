package worker

// Regression tests for the headless session cap. Before the reservation, the
// count check released m.mu and only then started Chrome, thus concurrent
// launches all read the same pre-launch count and all passed.

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func newCapTestManager(maxSessions int) *HeadlessManager {
	m := newTestManager()
	m.maxSessions = maxSessions
	return m
}

func TestEffectiveMaxSessions(t *testing.T) {
	cases := []struct {
		name       string
		override   sql.NullInt64
		configured int
		want       int
	}{
		{"no override keeps the configured cap", sql.NullInt64{}, 5, 5},
		{"no override keeps an unlimited config", sql.NullInt64{}, 0, 0},
		{"override lowers the cap", sql.NullInt64{Int64: 1, Valid: true}, 5, 1},
		{"override raises the cap", sql.NullInt64{Int64: 20, Valid: true}, 5, 20},
		{"override of 0 removes the cap", sql.NullInt64{Int64: 0, Valid: true}, 5, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := effectiveMaxSessions(tc.override, tc.configured); got != tc.want {
				t.Errorf("effectiveMaxSessions(%v, %d) = %d, want %d", tc.override, tc.configured, got, tc.want)
			}
		})
	}
}

// The admin panel writes Users.maxHeadlessSessions. The reservation must read
// it, not only the MAX_HEADLESS_SESSIONS value.
func TestReserveSessionSlotAppliesPerUserCap(t *testing.T) {
	t.Setenv("SQLITE_PATH", filepath.Join(t.TempDir(), "cap.db"))
	db, err := database.New(&config.Config{DBType: "sqlite"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	ctx := context.Background()
	newUser := func(email, key string, override sql.NullInt64) string {
		u := &model.User{Email: email, Password: "x", APIKey: key, EmailVerified: true}
		if err := db.UserStore().Create(ctx, u); err != nil {
			t.Fatalf("create user: %v", err)
		}
		u.MaxHeadlessSessions = override
		if err := db.UserStore().Update(ctx, u); err != nil {
			t.Fatalf("update user: %v", err)
		}
		return u.APIKeyHash.String
	}
	lowered := newUser("low@example.com", "key-low", sql.NullInt64{Int64: 1, Valid: true})
	raised := newUser("high@example.com", "key-high", sql.NullInt64{Int64: 3, Valid: true})
	unlimited := newUser("none@example.com", "key-none", sql.NullInt64{Int64: 0, Valid: true})
	plain := newUser("plain@example.com", "key-plain", sql.NullInt64{})

	m := newCapTestManager(2)
	m.SetDeps(&HeadlessDeps{DB: db})

	cases := []struct {
		name    string
		account string
		allowed int
	}{
		{"override below the config", lowered, 1},
		{"override above the config", raised, 3},
		{"no override", plain, 2},
		{"unknown account", "not-a-user", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for i := 0; i < tc.allowed; i++ {
				if _, err := m.reserveSessionSlot(tc.account); err != nil {
					t.Fatalf("reservation %d refused: %v", i+1, err)
				}
			}
			if _, err := m.reserveSessionSlot(tc.account); err == nil {
				t.Fatalf("reservation %d passed a cap of %d", tc.allowed+1, tc.allowed)
			}
		})
	}

	t.Run("override of 0", func(t *testing.T) {
		for i := 0; i < 10; i++ {
			if _, err := m.reserveSessionSlot(unlimited); err != nil {
				t.Fatalf("reservation %d refused with no cap: %v", i+1, err)
			}
		}
	})
}

// MAX_HEADLESS_SESSIONS_FLEET is the deployment-wide ceiling, and it is
// absent by default: MAX_HEADLESS_SESSIONS is a per-account number, thus using
// it as a deployment total let one account starve every other tenant.
func TestFleetSessionsIsAbsentByDefault(t *testing.T) {
	// t.Setenv puts the value of the developer back after the test.
	t.Setenv("MAX_HEADLESS_SESSIONS_FLEET", "")
	os.Unsetenv("MAX_HEADLESS_SESSIONS_FLEET")
	if got := effectiveFleetSessions(); got != 0 {
		t.Errorf("effectiveFleetSessions() with no environment value = %d, want 0", got)
	}
}

func TestFleetSessionsKeepsConfiguredValue(t *testing.T) {
	t.Setenv("MAX_HEADLESS_SESSIONS_FLEET", "40")
	if got := effectiveFleetSessions(); got != 40 {
		t.Errorf("effectiveFleetSessions() = %d, want 40", got)
	}
}

// A typo must not become a limit of its own.
func TestFleetSessionsIgnoresAMalformedValue(t *testing.T) {
	t.Setenv("MAX_HEADLESS_SESSIONS_FLEET", "many")
	if got := effectiveFleetSessions(); got != 0 {
		t.Errorf("effectiveFleetSessions() with a malformed value = %d, want 0", got)
	}
}

// The exploit: fire many launches at once and count how many pass the cap.
// Run with -race.
func TestReserveSessionSlotIsAtomicUnderConcurrency(t *testing.T) {
	const cap = 3
	const callers = 50
	m := newCapTestManager(cap)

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
		t.Fatalf("%d of %d concurrent launches passed the cap, want %d", granted, callers, cap)
	}
	if len(m.reservations) != cap {
		t.Fatalf("reservations holds %d entries, want %d", len(m.reservations), cap)
	}
}

// The cap is per account: one account at its limit must not block another.
func TestReserveSessionSlotIsPerAccount(t *testing.T) {
	m := newCapTestManager(1)

	if _, err := m.reserveSessionSlot("acct-a"); err != nil {
		t.Fatalf("first reservation for acct-a: %v", err)
	}
	if _, err := m.reserveSessionSlot("acct-a"); err == nil {
		t.Fatal("second reservation for acct-a passed the cap of 1")
	}
	if _, err := m.reserveSessionSlot("acct-b"); err != nil {
		t.Fatalf("acct-b was refused because acct-a is full: %v", err)
	}
}

// Live sessions, pending launches and reservations all count.
func TestReserveSessionSlotCountsPendingAndLive(t *testing.T) {
	m := newCapTestManager(2)
	now := time.Now()
	m.sessions["live"] = &HeadlessSession{
		SessionID: "live", ClientID: "", APIKey: "acct-a",
		ContextCancel: func() {}, StartedAt: now, LastActivity: now,
	}
	m.pending["pend"] = &PendingHeadless{
		SessionID: "pend", APIKey: "acct-a", ContextCancel: func() {}, StartTime: now,
	}

	if _, err := m.reserveSessionSlot("acct-a"); err == nil {
		t.Fatal("a reservation passed while one live and one pending session already exist")
	}
}

// A failed launch must give its slot back.
func TestReleaseSessionSlotFreesTheCap(t *testing.T) {
	m := newCapTestManager(1)

	id, err := m.reserveSessionSlot("acct-a")
	if err != nil {
		t.Fatalf("first reservation: %v", err)
	}
	m.releaseSessionSlot(id, false)

	if len(m.reservations) != 0 {
		t.Fatalf("reservations holds %d entries after release, want 0", len(m.reservations))
	}
	if _, err := m.reserveSessionSlot("acct-a"); err != nil {
		t.Fatalf("the slot was not released: %v", err)
	}
}

// A reservation whose caller vanished must not hold the slot for ever.
func TestReserveSessionSlotDropsStaleReservations(t *testing.T) {
	m := newCapTestManager(1)
	m.reservations["stale"] = &sessionReservation{
		APIKey:    "acct-a",
		StartedAt: time.Now().Add(-2 * pendingSessionTimeout),
	}

	if _, err := m.reserveSessionSlot("acct-a"); err != nil {
		t.Fatalf("a stale reservation blocked a new launch: %v", err)
	}
	if _, stillThere := m.reservations["stale"]; stillThere {
		t.Error("the stale reservation was not dropped")
	}
}
