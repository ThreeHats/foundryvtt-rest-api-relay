package database

// Unit tests for the API audit log store (SQLite backend; the
// migration-coverage test guards backend parity and the Postgres INSERT path).

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func seedAuditEntries(t *testing.T, db *DB, n int) []*model.ApiAuditLog {
	t.Helper()
	ctx := context.Background()
	entries := make([]*model.ApiAuditLog, 0, n)
	base := time.Now().Add(-time.Duration(n) * time.Minute)
	for i := 0; i < n; i++ {
		entry := &model.ApiAuditLog{
			UserID:    1,
			KeyID:     sql.NullInt64{Int64: int64(i%3 + 1), Valid: i%3 != 0},
			KeyPrefix: "abcd1234",
			ClientID:  sql.NullString{String: fmt.Sprintf("client-%d", i%2), Valid: true},
			Method:    "GET",
			Path:      fmt.Sprintf("/route-%d", i%4),
			Action:    sql.NullString{String: "world-info", Valid: i%2 == 0},
			Status:    200 + (i%2)*203, // alternates 200 / 403
			LatencyMs: int64(i),
			CreatedAt: model.NewSQLiteTime(base.Add(time.Duration(i) * time.Minute)),
		}
		if err := db.ApiAuditLogStore().Create(ctx, entry); err != nil {
			t.Fatalf("create audit entry %d: %v", i, err)
		}
		entries = append(entries, entry)
	}
	return entries
}

func TestApiAuditLogStoreFindFiltered(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.migrateSQLite(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	seedAuditEntries(t, db, 8)
	ctx := context.Background()

	// User scoping: other users see nothing.
	got, total, err := db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 2})
	if err != nil {
		t.Fatalf("find (other user): %v", err)
	}
	if total != 0 || len(got) != 0 {
		t.Fatalf("expected no rows for user 2, got %d/%d", len(got), total)
	}

	// All rows, newest first.
	got, total, err = db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 1})
	if err != nil {
		t.Fatalf("find all: %v", err)
	}
	if total != 8 || len(got) != 8 {
		t.Fatalf("expected 8 rows, got %d/%d", len(got), total)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].ID < got[i].ID {
			t.Fatalf("expected newest-first ordering")
		}
	}

	// Path exact + prefix.
	_, total, _ = db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 1, Path: "/route-1"})
	if total != 2 {
		t.Fatalf("path exact: expected 2, got %d", total)
	}
	_, total, _ = db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 1, Path: "/route*"})
	if total != 8 {
		t.Fatalf("path prefix: expected 8, got %d", total)
	}
	// LIKE wildcards in the prefix are escaped, not interpreted.
	_, total, _ = db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 1, Path: "/route%*"})
	if total != 0 {
		t.Fatalf("escaped %%: expected 0, got %d", total)
	}

	// Status filter.
	got, total, _ = db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 1, Status: 403})
	if total != 4 {
		t.Fatalf("status: expected 4, got %d", total)
	}
	for _, e := range got {
		if e.Status != 403 {
			t.Fatalf("status filter leaked %d", e.Status)
		}
	}

	// ClientID filter.
	_, total, _ = db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 1, ClientID: "client-1"})
	if total != 4 {
		t.Fatalf("clientId: expected 4, got %d", total)
	}

	// Since/Until window.
	window := model.ApiAuditLogFilters{
		UserID: 1,
		Since:  time.Now().Add(-5*time.Minute - 30*time.Second),
		Until:  time.Now().Add(-2*time.Minute - 30*time.Second),
	}
	_, total, err = db.ApiAuditLogStore().FindFiltered(ctx, window)
	if err != nil {
		t.Fatalf("window: %v", err)
	}
	if total != 3 {
		t.Fatalf("window: expected 3, got %d", total)
	}

	// Pagination.
	got, total, _ = db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 1, Limit: 3, Offset: 6})
	if total != 8 || len(got) != 2 {
		t.Fatalf("pagination: expected 2 of 8, got %d/%d", len(got), total)
	}
}

func TestApiAuditLogStorePruneToCap(t *testing.T) {
	db := newSQLiteTestDB(t)
	if err := db.migrateSQLite(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	entries := seedAuditEntries(t, db, 10)
	ctx := context.Background()

	deleted, err := db.ApiAuditLogStore().PruneToCap(ctx, 4)
	if err != nil {
		t.Fatalf("prune: %v", err)
	}
	if deleted != 6 {
		t.Fatalf("expected 6 deleted, got %d", deleted)
	}
	got, total, err := db.ApiAuditLogStore().FindFiltered(ctx, model.ApiAuditLogFilters{UserID: 1})
	if err != nil {
		t.Fatalf("find after prune: %v", err)
	}
	if total != 4 {
		t.Fatalf("expected 4 remaining, got %d", total)
	}
	// The newest 4 survive.
	wantOldest := entries[6].ID
	if got[len(got)-1].ID != wantOldest {
		t.Fatalf("expected oldest surviving id %d, got %d", wantOldest, got[len(got)-1].ID)
	}

	// Under-cap and zero-cap are no-ops.
	if deleted, _ = db.ApiAuditLogStore().PruneToCap(ctx, 100); deleted != 0 {
		t.Fatalf("under-cap prune deleted %d", deleted)
	}
	if deleted, _ = db.ApiAuditLogStore().PruneToCap(ctx, 0); deleted != 0 {
		t.Fatalf("zero-cap prune deleted %d", deleted)
	}
}
