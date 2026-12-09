package cron

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
)

// countingStore is the SQLite database of the test. It counts the resets that
// the database did, and it can fail a read or a reset as a database fault does.
type countingStore struct {
	db        *database.DB
	resets    int
	failRead  bool
	failReset bool
}

func (c *countingStore) MonthlyResetPeriod(ctx context.Context) (string, bool, error) {
	if c.failRead {
		return "", false, errors.New("database fault")
	}
	return c.db.MonthlyResetPeriod(ctx)
}

func (c *countingStore) InitMonthlyResetPeriod(ctx context.Context, period string) error {
	return c.db.InitMonthlyResetPeriod(ctx, period)
}

func (c *countingStore) ResetMonthlyCounters(ctx context.Context, from, to string) (bool, error) {
	if c.failReset {
		return false, errors.New("database fault")
	}
	done, err := c.db.ResetMonthlyCounters(ctx, from, to)
	if done {
		c.resets++
	}
	return done, err
}

func (c *countingStore) period(t *testing.T) string {
	t.Helper()
	period, _, err := c.db.MonthlyResetPeriod(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return period
}

// monthlyTestScheduler gives a scheduler on a new SQLite database. record is
// the month of the record, or "" for a relay with no record.
func monthlyTestScheduler(t *testing.T, record string) (*Scheduler, *countingStore) {
	t.Helper()
	t.Setenv("SQLITE_PATH", "")
	db, err := database.New(&config.Config{DBType: "sqlite", DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	if record != "" {
		if err := db.InitMonthlyResetPeriod(context.Background(), record); err != nil {
			t.Fatal(err)
		}
	}
	store := &countingStore{db: db}
	return &Scheduler{monthly: store}, store
}

func utc(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}

// TestMissedMonthlyResetIsMadeUp: the relay was down at midnight UTC of the
// 1st. The check at the next start must do the reset, one time.
func TestMissedMonthlyResetIsMadeUp(t *testing.T) {
	s, store := monthlyTestScheduler(t, "2026-11")

	boot := utc(2026, 12, 3, 9, 30)
	s.runMonthlyReset(boot, false)
	if store.resets != 1 {
		t.Fatalf("%d resets after a start in a new month, want 1", store.resets)
	}
	if got := store.period(t); got != "2026-12" {
		t.Fatalf("record = %q, want 2026-12", got)
	}

	// The record is new, thus the hourly check and a second start do nothing.
	s.runMonthlyReset(boot.Add(time.Hour), false)
	s.runMonthlyReset(boot.Add(20*24*time.Hour), false)
	if store.resets != 1 {
		t.Fatalf("%d resets in one month, want 1", store.resets)
	}
}

// TestMonthlyResetCheckInTheSameMonthDoesNothing: a restart in the middle of a
// month must not clear the counters.
func TestMonthlyResetCheckInTheSameMonthDoesNothing(t *testing.T) {
	s, store := monthlyTestScheduler(t, "2026-12")
	s.runMonthlyReset(utc(2026, 12, 31, 23, 59), false)
	s.runMonthlyReset(utc(2026, 12, 31, 23, 59), true)
	if store.resets != 0 {
		t.Fatalf("%d resets, want 0", store.resets)
	}
}

// TestMonthlyResetCheckWithNoRecord: a relay that starts with no record, such
// as a relay that had an earlier version, cannot know that a reset was missed.
// It must not reset, and it must write the record, thus a miss in the next
// month is seen.
func TestMonthlyResetCheckWithNoRecord(t *testing.T) {
	s, store := monthlyTestScheduler(t, "")
	s.runMonthlyReset(utc(2026, 11, 20, 12, 0), false)
	if store.resets != 0 {
		t.Fatalf("%d resets with no record, want 0", store.resets)
	}
	if got := store.period(t); got != "2026-11" {
		t.Fatalf("record = %q after the first check, want 2026-11", got)
	}
	s.runMonthlyReset(utc(2026, 12, 2, 12, 0), false)
	if store.resets != 1 {
		t.Fatalf("%d resets in the next month, want 1", store.resets)
	}
}

// TestFailedMonthlyResetIsTriedAgain: a reset that fails changes no record,
// thus the next check does it again.
func TestFailedMonthlyResetIsTriedAgain(t *testing.T) {
	s, store := monthlyTestScheduler(t, "2026-11")

	midnight := utc(2026, 12, 1, 0, 0)
	store.failReset = true
	s.runMonthlyReset(midnight, true)
	if store.resets != 0 {
		t.Fatalf("%d resets, want 0", store.resets)
	}
	store.failReset = false
	s.runMonthlyReset(midnight.Add(time.Hour), false)
	if store.resets != 1 {
		t.Fatalf("%d resets after the fault ended, want 1", store.resets)
	}
}

// TestFailedFirstMonthlyResetIsTriedAgain: the relay has no record, and the
// run at the start of the month fails. The next hourly check has no record to
// compare. It must still do the reset, and not only write the record.
func TestFailedFirstMonthlyResetIsTriedAgain(t *testing.T) {
	for _, fault := range []string{"read", "reset"} {
		s, store := monthlyTestScheduler(t, "")
		midnight := utc(2026, 12, 1, 0, 0)
		store.failRead, store.failReset = fault == "read", fault == "reset"
		s.runMonthlyReset(midnight, true)
		if store.resets != 0 {
			t.Fatalf("%s fault: %d resets, want 0", fault, store.resets)
		}
		store.failRead, store.failReset = false, false
		s.runMonthlyReset(midnight.Add(time.Hour), false)
		if store.resets != 1 {
			t.Fatalf("%s fault: %d resets after the fault ended, want 1", fault, store.resets)
		}
		if got := store.period(t); got != "2026-12" {
			t.Fatalf("%s fault: record = %q, want 2026-12", fault, got)
		}
		// One reset only.
		s.runMonthlyReset(midnight.Add(2*time.Hour), false)
		if store.resets != 1 {
			t.Fatalf("%s fault: %d resets, want 1", fault, store.resets)
		}
	}
}

// TestClockThatMovesBackCausesNoReset: the record is from December and the
// clock shows 30 November. That is not a new month. The correct clock must
// then cause no reset, because December had its reset.
func TestClockThatMovesBackCausesNoReset(t *testing.T) {
	s, store := monthlyTestScheduler(t, "2026-12")
	s.runMonthlyReset(utc(2026, 11, 30, 23, 50), false)
	s.runMonthlyReset(utc(2026, 11, 30, 23, 50), true)
	if store.resets != 0 {
		t.Fatalf("%d resets with a clock before the record, want 0", store.resets)
	}
	if got := store.period(t); got != "2026-12" {
		t.Fatalf("record = %q, want 2026-12: a clock that moved back changed it", got)
	}
	s.runMonthlyReset(utc(2026, 12, 1, 0, 10), false)
	if store.resets != 0 {
		t.Fatalf("%d resets after the clock was correct again, want 0", store.resets)
	}
	// The year changes: January is after December.
	s.runMonthlyReset(utc(2027, 1, 1, 0, 0), true)
	if store.resets != 1 {
		t.Fatalf("%d resets at the start of January, want 1", store.resets)
	}
}

// TestScheduledMonthlyResetWithNoRecord: the run at the start of a month resets
// also when the relay has no record.
func TestScheduledMonthlyResetWithNoRecord(t *testing.T) {
	s, store := monthlyTestScheduler(t, "")
	s.runMonthlyReset(utc(2026, 12, 1, 0, 0), true)
	if store.resets != 1 {
		t.Fatalf("%d resets with no record, want 1", store.resets)
	}
	if got := store.period(t); got != "2026-12" {
		t.Fatalf("record = %q, want 2026-12", got)
	}
}

// TestTwoInstancesResetOneTime: two schedulers on one database run at the
// start of the month. The record lets one of them reset.
func TestTwoInstancesResetOneTime(t *testing.T) {
	a, store := monthlyTestScheduler(t, "2026-11")
	b := &Scheduler{monthly: store}
	midnight := utc(2026, 12, 1, 0, 0)
	a.runMonthlyReset(midnight, true)
	b.runMonthlyReset(midnight, true)
	if store.resets != 1 {
		t.Fatalf("%d resets for two instances, want 1", store.resets)
	}
}
