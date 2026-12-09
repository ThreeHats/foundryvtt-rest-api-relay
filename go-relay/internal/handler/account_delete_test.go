package handler

// The deletion of an account must leave no row of the account in any table.
// The two delete routes are DELETE /auth/account, for the account owner, and
// DELETE /admin/api/users/{id}, for the operator.
//
// The test does not keep a list of tables. It reads the schema, puts one row
// of the account in each table that can refer to an account, and counts again
// after the delete. Thus a table that a later change adds with a userId column
// fails this test until database.DeleteAccount deletes its rows.

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

// accountRefKind says what an integer column refers to.
type accountRefKind int

const (
	refNone accountRefKind = iota
	refUser
	refKey
	refWorld
	refCredential
	refToken
)

// accountRefOf reads the meaning of a column from its name. KnownUsers.userId
// is a Foundry user ID in a text column, thus only integer columns count.
func accountRefOf(column string, integer bool) accountRefKind {
	if !integer {
		return refNone
	}
	name := model.NormalizeColumnName(column)
	switch {
	case strings.HasSuffix(name, "userid"), name == "approvedbyid":
		return refUser
	case strings.HasSuffix(name, "keyid"):
		return refKey
	case name == "knownclientid":
		return refWorld
	case name == "credentialid":
		return refCredential
	case name == "sourcetokenid":
		return refToken
	}
	return refNone
}

// accountDeleteKeptTables are the tables that keep their rows on purpose.
// AdminAuditLogs is the record of the operator: adminUserId names the admin
// who did the action, and the rows go after ADMIN_AUDIT_LOG_RETENTION_DAYS.
var accountDeleteKeptTables = map[string]bool{
	"AdminAuditLogs": true,
}

// accountParentTables get their row first, in this order. The other tables
// refer to these rows.
var accountParentTables = []string{"ApiKeys", "Credentials", "KnownClients", "ConnectionTokens"}

type schemaColumn struct {
	name       string
	dataType   string
	hasDefault bool
	primaryKey bool
}

func (c schemaColumn) integer() bool {
	return strings.Contains(strings.ToLower(c.dataType), "int")
}

// accountSchema is the live schema of one test database.
type accountSchema struct {
	t      *testing.T
	raw    *sqlx.DB
	dbType string
	tables map[string][]schemaColumn
	serial int
}

func readAccountSchema(t *testing.T, raw *sqlx.DB, dbType string) *accountSchema {
	t.Helper()
	s := &accountSchema{t: t, raw: raw, dbType: dbType, tables: map[string][]schemaColumn{}}
	if dbType == "sqlite" {
		var names []string
		if err := raw.Select(&names, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`); err != nil {
			t.Fatalf("list tables: %v", err)
		}
		for _, table := range names {
			rows, err := raw.Queryx(`PRAGMA table_info("` + table + `")`)
			if err != nil {
				t.Fatalf("table_info %s: %v", table, err)
			}
			for rows.Next() {
				var (
					cid, notNull, pk int
					name, dataType   string
					dflt             *string
				)
				if err := rows.Scan(&cid, &name, &dataType, &notNull, &dflt, &pk); err != nil {
					rows.Close()
					t.Fatalf("scan table_info %s: %v", table, err)
				}
				s.tables[table] = append(s.tables[table], schemaColumn{
					name: name, dataType: dataType, hasDefault: dflt != nil, primaryKey: pk > 0,
				})
			}
			rows.Close()
		}
		return s
	}

	rows, err := raw.Queryx(`SELECT table_name, column_name, data_type, column_default IS NOT NULL
		FROM information_schema.columns WHERE table_schema = current_schema()
		ORDER BY table_name, ordinal_position`)
	if err != nil {
		t.Fatalf("list columns: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			table, name, dataType string
			hasDefault            bool
		)
		if err := rows.Scan(&table, &name, &dataType, &hasDefault); err != nil {
			t.Fatalf("scan column: %v", err)
		}
		s.tables[table] = append(s.tables[table], schemaColumn{name: name, dataType: dataType, hasDefault: hasDefault})
	}
	return s
}

// accountRef is one column that can name an account, directly or through a
// key, a world, a stored credential or a connection token.
type accountRef struct {
	table  string
	column string
	kind   accountRefKind
}

func (r accountRef) String() string { return r.table + "." + r.column }

// refs gives each such column of the schema, but not those of the kept tables.
func (s *accountSchema) refs() []accountRef {
	var out []accountRef
	for table, cols := range s.tables {
		if accountDeleteKeptTables[table] || table == "Users" {
			continue
		}
		for _, c := range cols {
			if kind := accountRefOf(c.name, c.integer()); kind != refNone {
				out = append(out, accountRef{table: table, column: c.name, kind: kind})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out
}

// accountIDs are the ids that the rows of one account can refer to.
type accountIDs map[accountRefKind]int64

func (s *accountSchema) count(ref accountRef, ids accountIDs) int {
	s.t.Helper()
	var n int
	query := fmt.Sprintf(`SELECT COUNT(*) FROM "%s" WHERE "%s" = $1`, ref.table, ref.column)
	if err := s.raw.Get(&n, query, ids[ref.kind]); err != nil {
		s.t.Fatalf("count %s: %v", ref, err)
	}
	return n
}

// insert adds one row of the account to the table. A column that refers to
// the account gets the id of the account, of its key, and so on. Each other
// column with no default gets a value that is unique in the test.
func (s *accountSchema) insert(table string, ids accountIDs) {
	s.t.Helper()
	var names, marks []string
	var args []any
	for _, c := range s.tables[table] {
		var value any
		kind := accountRefOf(c.name, c.integer())
		_, known := ids[kind]
		lower := strings.ToLower(c.dataType)
		switch {
		case kind != refNone && known:
			value = ids[kind]
		case c.primaryKey || c.hasDefault:
			continue
		case strings.Contains(lower, "bool"):
			value = true
		case c.integer():
			value = 1
		case strings.Contains(lower, "timestamp"), strings.Contains(lower, "date"),
			strings.HasSuffix(c.name, "At"), strings.HasSuffix(c.name, "Date"):
			value = time.Now().Add(time.Hour).UTC()
		default:
			s.serial++
			value = "v" + strconv.Itoa(s.serial)
		}
		names = append(names, `"`+c.name+`"`)
		args = append(args, value)
		marks = append(marks, "$"+strconv.Itoa(len(args)))
	}
	query := fmt.Sprintf(`INSERT INTO "%s" (%s) VALUES (%s)`, table, strings.Join(names, ", "), strings.Join(marks, ", "))
	if _, err := s.raw.Exec(query, args...); err != nil {
		s.t.Fatalf("insert into %s: %v\n%s", table, err, query)
	}
}

// fill puts one row of the account in each table that can refer to it, and
// returns the ids of the account.
func (s *accountSchema) fill(user *model.User) accountIDs {
	s.t.Helper()
	ids := accountIDs{refUser: user.ID}
	parentKind := map[string]accountRefKind{
		"ApiKeys": refKey, "Credentials": refCredential, "KnownClients": refWorld, "ConnectionTokens": refToken,
	}
	for _, table := range accountParentTables {
		if _, ok := s.tables[table]; !ok {
			s.t.Fatalf("the schema has no %s table", table)
		}
		s.insert(table, ids)
		var id int64
		if err := s.raw.Get(&id, fmt.Sprintf(`SELECT MAX(id) FROM "%s" WHERE "userId" = $1`, table), user.ID); err != nil {
			s.t.Fatalf("read the id of the %s row: %v", table, err)
		}
		ids[parentKind[table]] = id
	}

	done := map[string]bool{}
	for _, table := range accountParentTables {
		done[table] = true
	}
	for _, ref := range s.refs() {
		if done[ref.table] {
			continue
		}
		done[ref.table] = true
		s.insert(ref.table, ids)
	}
	return ids
}

// forEachAccountDeleteBackend runs the test on SQLite, and also on Postgres
// when TEST_DATABASE_URL names a server. Each run gets a new database.
func forEachAccountDeleteBackend(t *testing.T, test func(t *testing.T, db *database.DB, schema *accountSchema)) {
	t.Helper()
	open := func(t *testing.T, driver, dsn, dbType string) *accountSchema {
		raw, err := sqlx.Connect(driver, dsn)
		if err != nil {
			t.Fatalf("open second connection: %v", err)
		}
		t.Cleanup(func() { raw.Close() })
		return readAccountSchema(t, raw, dbType)
	}
	t.Run("sqlite", func(t *testing.T) {
		db := newRevocationTestDB(t)
		test(t, db, open(t, "sqlite", database.SQLiteDSN(os.Getenv("SQLITE_PATH")), "sqlite"))
	})
	t.Run("postgres", func(t *testing.T) {
		target := stripeScratchPostgresURL(t)
		db, err := database.New(&config.Config{DBType: "postgres", DBUrl: target})
		if err != nil {
			t.Fatalf("open test database: %v", err)
		}
		t.Cleanup(func() { db.Close() })
		if err := db.Migrate(); err != nil {
			t.Fatalf("migrate: %v", err)
		}
		test(t, db, open(t, "pgx", target, "postgres"))
	})
}

// checkAccountDeleted runs one delete route and compares the rows before and
// after. The account must have a row at each reference before the delete, or
// the test proves nothing. A second account must keep all its rows.
func checkAccountDeleted(t *testing.T, db *database.DB, schema *accountSchema, deleteAccount func(t *testing.T, victim *model.User, session string)) {
	t.Helper()
	ctx := context.Background()
	victim := seedPasswordUser(t, db)
	bystander := seedPasswordUser(t, db)
	victimIDs := schema.fill(victim)
	bystanderIDs := schema.fill(bystander)
	session := seedSession(t, db, victim)

	for _, u := range []*model.User{victim, bystander} {
		if err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
			return db.TxAdminPasswordResetStore(tx).SetAppliedHash(ctx, u.ID, "applied-hash")
		}); err != nil {
			t.Fatalf("record the applied admin password reset: %v", err)
		}
		metrics.Global.Record(u.ID, "/account-delete-test", http.StatusOK)
	}

	refs := schema.refs()
	if len(refs) < 20 {
		t.Fatalf("the schema gave %d account references, want 20 or more: %v", len(refs), refs)
	}
	bystanderBefore := map[string]int{}
	for _, ref := range refs {
		if n := schema.count(ref, victimIDs); n == 0 {
			t.Fatalf("%s has no row of the account before the delete", ref)
		}
		bystanderBefore[ref.String()] = schema.count(ref, bystanderIDs)
	}

	deleteAccount(t, victim, session)

	if u, err := db.UserStore().FindByID(ctx, victim.ID); err != nil || u != nil {
		t.Errorf("the Users row of the account is still there (err %v)", err)
	}
	for _, ref := range refs {
		if n := schema.count(ref, victimIDs); n != 0 {
			t.Errorf("%s keeps %d row(s) of the deleted account", ref, n)
		}
		if n := schema.count(ref, bystanderIDs); n != bystanderBefore[ref.String()] {
			t.Errorf("%s has %d row(s) of the other account, want %d", ref, n, bystanderBefore[ref.String()])
		}
	}
	if u, err := db.UserStore().FindByID(ctx, bystander.ID); err != nil || u == nil {
		t.Errorf("the Users row of the other account is gone (err %v)", err)
	}

	if hash, err := db.AdminPasswordResetStore().AppliedHash(ctx, victim.ID); err != nil || hash != "" {
		t.Errorf("admin password reset record of the deleted account = %q, err %v, want none", hash, err)
	}
	if hash, err := db.AdminPasswordResetStore().AppliedHash(ctx, bystander.ID); err != nil || hash == "" {
		t.Errorf("admin password reset record of the other account = %q, err %v, want it kept", hash, err)
	}
	_, byUser, _ := metrics.Global.Export()
	if _, ok := byUser[victim.ID]; ok {
		t.Errorf("the request count of the deleted account is still in the metrics")
	}
	if _, ok := byUser[bystander.ID]; !ok {
		t.Errorf("the request count of the other account is gone from the metrics")
	}
}

func TestAccountDeleteLeavesNoRow(t *testing.T) {
	forEachAccountDeleteBackend(t, func(t *testing.T, db *database.DB, schema *accountSchema) {
		t.Run("owner route", func(t *testing.T) {
			root := chi.NewRouter()
			root.Mount("/auth", AuthRouter(db, &config.Config{}, nil))
			checkAccountDeleted(t, db, schema, func(t *testing.T, victim *model.User, session string) {
				body := fmt.Sprintf(`{"confirmEmail":%q,"password":%q}`, victim.Email, pwTestPassword)
				req := httptest.NewRequest(http.MethodDelete, "/auth/account", bytes.NewBufferString(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Authorization", "Bearer "+session)
				req.RemoteAddr = "203.0.113.77:1234"
				rec := httptest.NewRecorder()
				root.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("DELETE /auth/account status = %d, body %s", rec.Code, rec.Body.String())
				}
			})
		})
		t.Run("admin route", func(t *testing.T) {
			router := AdminUsersRouter(db, &config.Config{}, nil)
			checkAccountDeleted(t, db, schema, func(t *testing.T, victim *model.User, _ string) {
				req := httptest.NewRequest(http.MethodDelete, "/"+strconv.FormatInt(victim.ID, 10), nil)
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				if rec.Code != http.StatusOK {
					t.Fatalf("DELETE /{id} status = %d, body %s", rec.Code, rec.Body.String())
				}
			})
		})
	})
}

// A refused delete must delete nothing.
func TestAccountDeleteWithWrongPasswordKeepsEveryRow(t *testing.T) {
	forEachAccountDeleteBackend(t, func(t *testing.T, db *database.DB, schema *accountSchema) {
		user := seedPasswordUser(t, db)
		ids := schema.fill(user)
		session := seedSession(t, db, user)
		refs := schema.refs()
		before := map[string]int{}
		for _, ref := range refs {
			before[ref.String()] = schema.count(ref, ids)
		}

		root := chi.NewRouter()
		root.Mount("/auth", AuthRouter(db, &config.Config{}, nil))
		body := fmt.Sprintf(`{"confirmEmail":%q,"password":"WrongHorse1"}`, user.Email)
		req := httptest.NewRequest(http.MethodDelete, "/auth/account", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+session)
		req.RemoteAddr = "203.0.113.78:1234"
		rec := httptest.NewRecorder()
		root.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("DELETE /auth/account with a wrong password: status = %d, want 401", rec.Code)
		}
		for _, ref := range refs {
			if n := schema.count(ref, ids); n != before[ref.String()] {
				t.Errorf("%s has %d row(s) after a refused delete, want %d", ref, n, before[ref.String()])
			}
		}
	})
}
