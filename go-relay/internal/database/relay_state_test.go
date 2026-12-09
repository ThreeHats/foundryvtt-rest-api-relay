package database

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// monthlyResetFixture is a migrated database with one account and one scoped
// key, each with a monthly request count of 7.
type monthlyResetFixture struct {
	db     *DB
	userID int64
	keyID  int64
}

func newMonthlyResetFixture(t *testing.T, db *DB) *monthlyResetFixture {
	t.Helper()
	ctx := context.Background()
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	apiKey, err := model.GenerateAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	user := &model.User{
		Email:              "monthly@reset.local",
		Password:           "hashed-password",
		APIKey:             apiKey,
		SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		EmailVerified:      true,
	}
	if err := db.UserStore().Create(ctx, user); err != nil {
		t.Fatalf("UserStore.Create: %v", err)
	}
	key := &model.ApiKey{UserID: user.ID, Key: "monthly-reset-" + apiKey[:16], Name: "k", Scopes: "*", Enabled: true}
	if err := db.ApiKeyStore().Create(ctx, key); err != nil {
		t.Fatalf("ApiKeyStore.Create: %v", err)
	}
	f := &monthlyResetFixture{db: db, userID: user.ID, keyID: key.ID}
	f.use(t, 7)
	return f
}

// use adds n requests to the monthly count of the account and of the key.
func (f *monthlyResetFixture) use(t *testing.T, n int) {
	t.Helper()
	ctx := context.Background()
	if err := f.db.UserStore().IncrementRequestsBy(ctx, f.userID, n); err != nil {
		t.Fatalf("IncrementRequestsBy: %v", err)
	}
	if err := f.db.ApiKeyStore().IncrementMonthlyRequestsBy(ctx, f.keyID, n); err != nil {
		t.Fatalf("IncrementMonthlyRequestsBy: %v", err)
	}
}

// counts gives the monthly count of the account and of the key.
func (f *monthlyResetFixture) counts(t *testing.T) (user, key int) {
	t.Helper()
	ctx := context.Background()
	u, err := f.db.UserStore().FindByID(ctx, f.userID)
	if err != nil || u == nil {
		t.Fatalf("find the account: %v", err)
	}
	k, err := f.db.ApiKeyStore().FindByID(ctx, f.keyID)
	if err != nil || k == nil {
		t.Fatalf("find the key: %v", err)
	}
	return u.RequestsThisMonth, k.RequestsThisMonth
}

func (f *monthlyResetFixture) period(t *testing.T) (string, bool) {
	t.Helper()
	period, found, err := f.db.MonthlyResetPeriod(context.Background())
	if err != nil {
		t.Fatalf("MonthlyResetPeriod: %v", err)
	}
	return period, found
}

// eachBackend runs fn on SQLite, and on Postgres when TEST_DATABASE_URL is set.
func eachBackend(t *testing.T, fn func(t *testing.T, f *monthlyResetFixture)) {
	t.Run("sqlite", func(t *testing.T) { fn(t, newMonthlyResetFixture(t, newSQLiteTestDB(t))) })
	t.Run("postgres", func(t *testing.T) { fn(t, newMonthlyResetFixture(t, newPostgresTestDB(t))) })
}

// TestMonthlyResetIsClaimedOneTime: the change of the record is the claim. The
// instance that comes second with the same old record must reset nothing.
func TestMonthlyResetIsClaimedOneTime(t *testing.T) {
	eachBackend(t, func(t *testing.T, f *monthlyResetFixture) {
		ctx := context.Background()
		if _, found := f.period(t); found {
			t.Fatal("a new database has a record")
		}
		if err := f.db.InitMonthlyResetPeriod(ctx, "2026-11"); err != nil {
			t.Fatalf("InitMonthlyResetPeriod: %v", err)
		}
		// A second init must not change the record.
		if err := f.db.InitMonthlyResetPeriod(ctx, "2027-01"); err != nil {
			t.Fatalf("second InitMonthlyResetPeriod: %v", err)
		}
		if period, _ := f.period(t); period != "2026-11" {
			t.Fatalf("record = %q after a second init, want 2026-11", period)
		}
		if user, key := f.counts(t); user != 7 || key != 7 {
			t.Fatalf("the init changed the counters: account %d, key %d", user, key)
		}

		done, err := f.db.ResetMonthlyCounters(ctx, "2026-11", "2026-12")
		if err != nil || !done {
			t.Fatalf("first reset: done=%v err=%v, want done", done, err)
		}
		if user, key := f.counts(t); user != 0 || key != 0 {
			t.Fatalf("counters after the reset: account %d, key %d, want 0", user, key)
		}
		if period, _ := f.period(t); period != "2026-12" {
			t.Fatalf("record = %q after the reset, want 2026-12", period)
		}

		// A second instance read the record before the first one changed it.
		f.use(t, 3)
		done, err = f.db.ResetMonthlyCounters(ctx, "2026-11", "2026-12")
		if err != nil || done {
			t.Fatalf("second reset with the old record: done=%v err=%v, want not done", done, err)
		}
		if user, key := f.counts(t); user != 3 || key != 3 {
			t.Fatalf("the second instance reset the counters: account %d, key %d, want 3", user, key)
		}
	})
}

// TestMonthlyResetWithNoRecord: the run at the start of a month resets also
// when the relay has no record, and writes the record.
func TestMonthlyResetWithNoRecord(t *testing.T) {
	eachBackend(t, func(t *testing.T, f *monthlyResetFixture) {
		ctx := context.Background()
		done, err := f.db.ResetMonthlyCounters(ctx, "", "2026-12")
		if err != nil || !done {
			t.Fatalf("reset with no record: done=%v err=%v, want done", done, err)
		}
		if user, key := f.counts(t); user != 0 || key != 0 {
			t.Fatalf("counters: account %d, key %d, want 0", user, key)
		}
		if period, found := f.period(t); !found || period != "2026-12" {
			t.Fatalf("record = %q (found %v), want 2026-12", period, found)
		}
		f.use(t, 2)
		if done, err := f.db.ResetMonthlyCounters(ctx, "", "2026-12"); err != nil || done {
			t.Fatalf("a second instance with no record: done=%v err=%v, want not done", done, err)
		}
		if user, _ := f.counts(t); user != 2 {
			t.Fatalf("the second instance reset the counters: account %d, want 2", user)
		}
	})
}

// TestFailedMonthlyResetKeepsTheRecord: the claim and the two resets are one
// transaction. When a reset fails, the record and the counters stay, thus the
// next check does the full reset again.
func TestFailedMonthlyResetKeepsTheRecord(t *testing.T) {
	eachBackend(t, func(t *testing.T, f *monthlyResetFixture) {
		ctx := context.Background()
		if err := f.db.InitMonthlyResetPeriod(ctx, "2026-11"); err != nil {
			t.Fatal(err)
		}
		keys := `"ApiKeys"`
		if f.db.dbType == "sqlite" {
			keys = "ApiKeys"
		}
		rename := func(from, to string) {
			if _, err := f.db.sqlDB.ExecContext(ctx, fmt.Sprintf(`ALTER TABLE %s RENAME TO %s`, from, to)); err != nil {
				t.Fatalf("rename %s: %v", from, err)
			}
		}
		// The reset of the keys comes second. With no key table it fails after
		// the claim and the reset of the accounts.
		rename(keys, `"ApiKeysAway"`)
		done, err := f.db.ResetMonthlyCounters(ctx, "2026-11", "2026-12")
		if err == nil || done {
			t.Fatalf("reset with no key table: done=%v err=%v, want an error", done, err)
		}
		rename(`"ApiKeysAway"`, keys)

		if period, _ := f.period(t); period != "2026-11" {
			t.Fatalf("record = %q after a failed reset, want 2026-11", period)
		}
		if user, key := f.counts(t); user != 7 || key != 7 {
			t.Fatalf("a failed reset changed the counters: account %d, key %d, want 7", user, key)
		}

		done, err = f.db.ResetMonthlyCounters(ctx, "2026-11", "2026-12")
		if err != nil || !done {
			t.Fatalf("reset after the fault ended: done=%v err=%v, want done", done, err)
		}
		if user, key := f.counts(t); user != 0 || key != 0 {
			t.Fatalf("counters: account %d, key %d, want 0", user, key)
		}
	})
}
