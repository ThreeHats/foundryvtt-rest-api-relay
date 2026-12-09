package database

// Upgrade guard. The other migration tests start from an empty database. A
// relay that a self-hoster upgrades starts from the schema of release 3.4.1.
// An ALTER that the new CREATE TABLE makes unnecessary is missing only there.
//
// testdata/schema-3.4.1-sqlite.sql is the content of sqlite_master after the
// migration of tag 3.4.1 ran on an empty SQLite database. Do not edit it.
// Postgres has no such fixture: scripts/shared/postgres-backend.sh runs the
// Postgres upgrade against a live relay.

import (
	"context"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// newSQLite341DB gives a database with the 3.4.1 schema and rows that a 3.4.1
// relay wrote.
func newSQLite341DB(t *testing.T) *DB {
	t.Helper()
	db := newSQLiteTestDB(t)
	schema, err := os.ReadFile("testdata/schema-3.4.1-sqlite.sql")
	if err != nil {
		t.Fatalf("read the 3.4.1 schema: %v", err)
	}
	for _, stmt := range strings.Split(string(schema), ";\n") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := db.sqlDB.Exec(stmt); err != nil {
			t.Fatalf("3.4.1 schema statement failed: %v\n%s", err, stmt)
		}
	}
	return db
}

// sqliteIndexes gives table -> sorted index descriptions. A description holds
// the columns of the index and the unique flag, not the name: SQLite gives the
// index of a UNIQUE column a generated name.
func sqliteIndexes(t *testing.T, db *DB) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	var tables []string
	if err := db.sqlDB.Select(&tables,
		`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`); err != nil {
		t.Fatalf("list sqlite tables: %v", err)
	}
	for _, table := range tables {
		var list []struct {
			Name   string `db:"name"`
			Unique int    `db:"unique"`
		}
		if err := db.sqlDB.Select(&list, `SELECT name, "unique" FROM pragma_index_list($1)`, table); err != nil {
			t.Fatalf("index_list %s: %v", table, err)
		}
		for _, idx := range list {
			var cols []string
			if err := db.sqlDB.Select(&cols, `SELECT COALESCE(name, '<expr>') FROM pragma_index_info($1) ORDER BY seqno`, idx.Name); err != nil {
				t.Fatalf("index_info %s: %v", idx.Name, err)
			}
			desc := "index(" + strings.Join(cols, ",") + ")"
			if idx.Unique == 1 {
				desc = "unique " + desc
			}
			out[table] = append(out[table], desc)
		}
		sort.Strings(out[table])
	}
	return out
}

// TestUpgradeFrom341SQLite migrates a 3.4.1 database and requires the result to
// work as a new database does.
func TestUpgradeFrom341SQLite(t *testing.T) {
	ctx := context.Background()
	db := newSQLite341DB(t)

	// Rows in the 3.4.1 shape. 3.4.1 kept the key in the key column and its
	// hash in keyHash.
	legacyKey, err := model.GenerateAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	seed := []struct {
		query string
		args  []any
	}{
		{`INSERT INTO Users (id, email, password, "apiKeyHash") VALUES (7, 'owner@upgrade.test', 'x', 'account-hash-7')`, nil},
		{`INSERT INTO ApiKeys ("userId", key, "keyHash", name, scopes) VALUES (7, $1, $2, 'legacy key', 'entity:read')`,
			[]any{legacyKey, model.HashAPIKey(legacyKey)}},
		{`INSERT INTO ConnectionTokens (id, "userId", "tokenHash", name) VALUES (3, 7, 'legacy-token-hash', 'legacy world')`, nil},
		{`INSERT INTO JWTDenylist ("tokenJti", "expiresAt") VALUES ('legacy-jti', '2099-01-01 00:00:00')`, nil},
	}
	for _, s := range seed {
		if _, err := db.sqlDB.Exec(s.query, s.args...); err != nil {
			t.Fatalf("seed a 3.4.1 row: %v\n%s", err, s.query)
		}
	}

	migrateTwice(t, db)

	// The upgraded schema must have each table, column and index of a new one.
	fresh := newSQLiteTestDB(t)
	migrateTwice(t, fresh)
	freshCols, gotCols := sqliteColumns(t, fresh), sqliteColumns(t, db)
	for _, table := range sortedKeys(freshCols) {
		if gotCols[table] == nil {
			t.Errorf("table %s is in a new database but not in an upgraded 3.4.1 database", table)
			continue
		}
		for _, col := range sortedKeys(freshCols[table]) {
			if !gotCols[table][col] {
				t.Errorf("%s.%s is in a new database but not in an upgraded 3.4.1 database", table, col)
			}
		}
	}
	freshIdx, gotIdx := sqliteIndexes(t, fresh), sqliteIndexes(t, db)
	for _, table := range sortedKeys(freshIdx) {
		have := map[string]bool{}
		for _, desc := range gotIdx[table] {
			have[desc] = true
		}
		for _, desc := range freshIdx[table] {
			if !have[desc] {
				t.Errorf("%s: a new database has %q, an upgraded 3.4.1 database does not", table, desc)
			}
		}
	}

	// The rows of 3.4.1 still work.
	key, err := db.ApiKeyStore().FindByKey(ctx, legacyKey)
	if err != nil || key == nil {
		t.Fatalf("a 3.4.1 key does not authenticate after the upgrade: key=%v err=%v", key, err)
	}
	if key.Name != "legacy key" || key.UserID != 7 {
		t.Errorf("the 3.4.1 key came back as %q of user %d", key.Name, key.UserID)
	}
	var storedKey string
	if err := db.sqlDB.Get(&storedKey, `SELECT key FROM ApiKeys WHERE name = 'legacy key'`); err != nil {
		t.Fatalf("read the key column: %v", err)
	}
	if storedKey == legacyKey {
		t.Error("the key column still holds the 3.4.1 key after the upgrade")
	}

	// A store operation that needs a constraint or a column that 3.4.1 did not
	// have, on the upgraded tables.
	if bound, err := db.ConnectionTokenStore().BindClientID(ctx, 3, "fvtt_upgraded"); err != nil || !bound {
		t.Errorf("BindClientID on a 3.4.1 token: bound=%v err=%v", bound, err)
	}
	if bound, err := db.ConnectionTokenStore().BindClientID(ctx, 3, "fvtt_other"); err != nil || bound {
		t.Errorf("a second BindClientID moved a bound 3.4.1 token: bound=%v err=%v", bound, err)
	}
	denyKey := model.AdminBlanketDenyKey("7")
	for i := 0; i < 2; i++ {
		if err := db.JWTDenylistStore().DenyAll(ctx, denyKey, time.Now().Add(time.Hour)); err != nil {
			t.Fatalf("DenyAll number %d on an upgraded database: %v", i+1, err)
		}
	}
	if denied, err := db.JWTDenylistStore().IsDenied(ctx, "legacy-jti"); err != nil || !denied {
		t.Errorf("a 3.4.1 denylist row is lost: denied=%v err=%v", denied, err)
	}

	// Each store INSERT and UPSERT of this release works on the upgraded schema.
	exerciseAllStores(t, db)
}
