package database

// FindFiltered counts and pages in two separate queries. Reading them outside
// a snapshot let a row land between the two, so the total disagreed with the
// rows returned beside it: GET /audit-log answered "4" next to 5 entries
// while asynchronous recording was still settling.

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
)

// openSQLiteAt opens another handle on an existing database file. The test
// pool caps at one connection, which an open snapshot holds for its duration,
// so a writer racing that snapshot needs its own.
func openSQLiteAt(t *testing.T, path string) *DB {
	t.Helper()
	sqlDB, err := sqlx.Connect("sqlite", SQLiteDSN(path))
	if err != nil {
		t.Fatalf("connect sqlite: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB = sqlDB.Unsafe()
	sqlDB.MapperFunc(func(s string) string {
		return strings.ToLower(strings.ReplaceAll(s, "_", ""))
	})
	t.Cleanup(func() { sqlDB.Close() })
	return &DB{sqlDB: sqlDB, dbType: "sqlite"}
}

func appendAuditRow(t *testing.T, db *DB, path string) {
	t.Helper()
	err := db.ApiAuditLogStore().Create(context.Background(), &model.ApiAuditLog{
		UserID:    1,
		KeyPrefix: "abcd1234",
		ClientID:  sql.NullString{String: "client-0", Valid: true},
		Method:    "GET",
		Path:      path,
		Status:    200,
		CreatedAt: model.NewSQLiteTime(time.Now()),
	})
	if err != nil {
		t.Fatalf("append audit row: %v", err)
	}
}

// readSnapshotHoldsStill checks that both reads inside one snapshot see the
// same data even while another connection is writing. reader runs the
// snapshot; writer inserts from outside it.
func readSnapshotHoldsStill(t *testing.T, reader, writer *DB) {
	t.Helper()
	ctx := context.Background()
	const seeded = 5
	for i := 0; i < seeded; i++ {
		appendAuditRow(t, writer, "/world-info")
	}

	filters := model.ApiAuditLogFilters{UserID: 1, Path: "/world-info", Limit: 50}
	var firstTotal, secondTotal int64
	var firstLen, secondLen int

	err := reader.WithReadSnapshot(ctx, func(tx *sqlx.Tx) error {
		store := reader.TxApiAuditLogStore(tx)

		entries, total, err := store.FindFiltered(ctx, filters)
		if err != nil {
			return err
		}
		firstTotal, firstLen = total, len(entries)

		// The race under test: a row arriving between the handler's two
		// queries. Inside the snapshot it must be invisible to both.
		appendAuditRow(t, writer, "/world-info")

		entries, total, err = store.FindFiltered(ctx, filters)
		if err != nil {
			return err
		}
		secondTotal, secondLen = total, len(entries)
		return nil
	})
	if err != nil {
		t.Fatalf("read snapshot: %v", err)
	}

	if firstTotal != seeded || firstLen != seeded {
		t.Fatalf("snapshot opened on %d rows/%d total, want %d of each", firstLen, firstTotal, seeded)
	}
	if secondTotal != firstTotal || secondLen != firstLen {
		t.Errorf("snapshot shifted under a concurrent insert: %d rows/%d total became %d rows/%d total",
			firstLen, firstTotal, secondLen, secondTotal)
	}

	// The write is real, just not in the snapshot's view.
	_, total, err := reader.ApiAuditLogStore().FindFiltered(ctx, filters)
	if err != nil {
		t.Fatalf("find after snapshot: %v", err)
	}
	if total != seeded+1 {
		t.Errorf("after the snapshot closed, total = %d, want %d", total, seeded+1)
	}
}

func TestApiAuditLogReadSnapshotSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit-snapshot.db")
	reader := openSQLiteAt(t, path)
	if err := reader.migrateSQLite(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	readSnapshotHoldsStill(t, reader, openSQLiteAt(t, path))
}

// Postgres is the backend this actually guards: it defaults to READ COMMITTED,
// where each statement takes a fresh snapshot, so a plain transaction would
// still let the two queries disagree.
func TestApiAuditLogReadSnapshotPostgres(t *testing.T) {
	db := newPostgresTestDB(t)
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// The Postgres pool is not capped at one connection, so the snapshot and
	// the writer can share it.
	readSnapshotHoldsStill(t, db, db)
}

// A page past the end still reports how many rows matched. Deriving the total
// from the page instead (COUNT(*) OVER (), the tempting one-query fix)
// would answer 0 here, because no row comes back to carry it.
func TestApiAuditLogEmptyPageKeepsTotal(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.migrateSQLite(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	ctx := context.Background()
	const seeded = 5
	for i := 0; i < seeded; i++ {
		appendAuditRow(t, db, fmt.Sprintf("/route-%d", i))
	}

	entries, total, err := db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{
		UserID: 1, Limit: 5, Offset: 10,
	})
	if err != nil {
		t.Fatalf("find (offset past end): %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("offset past the end returned %d rows, want none", len(entries))
	}
	if total != seeded {
		t.Errorf("total = %d on an empty page, want %d", total, seeded)
	}
}
