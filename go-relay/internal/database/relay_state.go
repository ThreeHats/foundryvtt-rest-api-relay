package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
)

// The RelayState table holds one value for each key. It is for state that every
// instance of a deployment must read the same, and that must move with a
// database backup.

// relayStateMonthlyPeriod is the key of the month that the monthly request
// counters belong to, as "2006-01" in UTC.
const relayStateMonthlyPeriod = "monthly_reset_period"

func (db *DB) relayStateTable() string {
	if db.dbType == "sqlite" {
		return "RelayState"
	}
	return `"RelayState"`
}

func (db *DB) sqlNow() string {
	if db.dbType == "sqlite" {
		return "datetime('now')"
	}
	return "NOW()"
}

// MonthlyResetPeriod gives the month that the monthly request counters belong
// to. found is false when the relay has no record.
func (db *DB) MonthlyResetPeriod(ctx context.Context) (period string, found bool, err error) {
	query := fmt.Sprintf(`SELECT "value" FROM %s WHERE "key" = $1`, db.relayStateTable())
	err = db.sqlDB.QueryRowContext(ctx, query, relayStateMonthlyPeriod).Scan(&period)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return period, true, nil
}

// InitMonthlyResetPeriod writes the record when the relay has none. It changes
// no counter and no record that exists.
func (db *DB) InitMonthlyResetPeriod(ctx context.Context, period string) error {
	query := fmt.Sprintf(`INSERT INTO %s ("key", "value", "updatedAt") VALUES ($1, $2, %s) ON CONFLICT ("key") DO NOTHING`,
		db.relayStateTable(), db.sqlNow())
	_, err := db.sqlDB.ExecContext(ctx, query, relayStateMonthlyPeriod, period)
	return err
}

// ResetMonthlyCounters moves the record from the month `from` to the month `to`
// and sets the monthly request counters of every account and every scoped key
// to 0. An empty `from` means that the relay has no record.
//
// The change of the record is the claim on the reset. It applies only when the
// record still has the value that the caller read, thus two instances cannot
// both reset: done is false for the one that comes second. The claim and the
// two resets are one transaction. A reset that fails leaves the record as it
// was, thus the next check does the reset again.
func (db *DB) ResetMonthlyCounters(ctx context.Context, from, to string) (done bool, err error) {
	err = db.WithTx(ctx, func(tx *sqlx.Tx) error {
		var res sql.Result
		var execErr error
		if from == "" {
			query := fmt.Sprintf(`INSERT INTO %s ("key", "value", "updatedAt") VALUES ($1, $2, %s) ON CONFLICT ("key") DO NOTHING`,
				db.relayStateTable(), db.sqlNow())
			res, execErr = tx.ExecContext(ctx, query, relayStateMonthlyPeriod, to)
		} else {
			query := fmt.Sprintf(`UPDATE %s SET "value" = $1, "updatedAt" = %s WHERE "key" = $2 AND "value" = $3`,
				db.relayStateTable(), db.sqlNow())
			res, execErr = tx.ExecContext(ctx, query, to, relayStateMonthlyPeriod, from)
		}
		if execErr != nil {
			return fmt.Errorf("claim the monthly reset: %w", execErr)
		}
		n, rowsErr := res.RowsAffected()
		if rowsErr != nil {
			return fmt.Errorf("claim the monthly reset: %w", rowsErr)
		}
		if n == 0 {
			return nil
		}
		users := &model.SQLUserStore{DB: tx, DBType: db.dbType}
		if err := users.ResetMonthlyRequests(ctx); err != nil {
			return fmt.Errorf("reset the monthly counters of the accounts: %w", err)
		}
		keys := &model.SQLApiKeyStore{DB: tx, DBType: db.dbType}
		if err := keys.ResetMonthlyCounters(ctx); err != nil {
			return fmt.Errorf("reset the monthly counters of the scoped keys: %w", err)
		}
		done = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return done, nil
}
