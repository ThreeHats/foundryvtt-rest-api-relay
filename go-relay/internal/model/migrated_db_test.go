package model

import (
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
)

// MigrateTestDB runs the production migration on a database. For "sqlite" the
// target is a directory, and the database file is relay.db in it. For
// "postgres" the target is a connection URL. The database package imports this
// package, thus only the external test package can supply the function.
var MigrateTestDB func(dbType, target string) error

// scratchPostgresURL creates a database on the TEST_DATABASE_URL server and
// returns its URL. The cleanup drops the database. A suite must never use the
// database that TEST_DATABASE_URL names: that database can hold data that a
// developer wants to keep.
func scratchPostgresURL(t *testing.T) string {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres dialect check")
	}
	admin, err := sqlx.Connect("pgx", base)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	name := fmt.Sprintf("modeltest_%d_%04d", time.Now().UnixNano(), rand.Intn(10000))
	if _, err := admin.Exec(`CREATE DATABASE ` + name); err != nil {
		admin.Close()
		t.Fatalf("create scratch database: %v", err)
	}
	// The caller registers the cleanup of its connection after this one, thus
	// that connection closes before the drop.
	t.Cleanup(func() {
		if _, err := admin.Exec(`DROP DATABASE ` + name + ` WITH (FORCE)`); err != nil {
			t.Logf("drop scratch database %s: %v", name, err)
		}
		admin.Close()
	})
	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

// connectTestDB opens a connection with the column mapper that the relay uses.
func connectTestDB(t *testing.T, driver, dsn string) *sqlx.DB {
	t.Helper()
	db, err := sqlx.Connect(driver, dsn)
	if err != nil {
		t.Fatalf("connect %s: %v", driver, err)
	}
	db = db.Unsafe()
	db.MapperFunc(func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "_", "")) })
	t.Cleanup(func() { db.Close() })
	return db
}

// openMigratedTestDB returns a new database that has the schema of the
// production migration. A store test on this schema fails when a migration
// loses a column or a constraint that the store needs.
func openMigratedTestDB(t *testing.T, dbType string) *sqlx.DB {
	t.Helper()
	if MigrateTestDB == nil {
		t.Fatal("MigrateTestDB is not set; migrated_db_external_test.go sets it")
	}
	if dbType == "sqlite" {
		dir := t.TempDir()
		if err := MigrateTestDB("sqlite", dir); err != nil {
			t.Fatalf("migrate sqlite: %v", err)
		}
		return connectTestDB(t, "sqlite", filepath.Join(dir, "relay.db")+"?_pragma=busy_timeout(5000)")
	}
	target := scratchPostgresURL(t)
	if err := MigrateTestDB("postgres", target); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	return connectTestDB(t, "pgx", target)
}
