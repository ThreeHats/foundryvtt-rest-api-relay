package database

// Migration-coverage guard. Fresh-migrates each backend twice (idempotence),
// drives every store's INSERT/UPSERT plus CreateAdminUser, then requires both
// backends to expose identical table -> column sets. A column that reaches an
// INSERT but not both backends' migrations fails here, not with a 500 in staging.
//
// Postgres needs TEST_DATABASE_URL (a throwaway server; the tests create and drop
// scratch databases on it) and skips when unset. CI provides postgres:16. Locally:
//   docker run --rm -e POSTGRES_USER=relay -e POSTGRES_PASSWORD=relay \
//     -e POSTGRES_DB=relay_test -p 55432:5432 postgres:16
//   TEST_DATABASE_URL=postgres://relay:relay@localhost:55432/relay_test?sslmode=disable

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
)

// newSQLiteTestDB mirrors the connection setup in New().
func newSQLiteTestDB(t *testing.T) *DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "migtest.db")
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

// newPostgresTestDB creates a scratch database on the TEST_DATABASE_URL server,
// so parallel test packages cannot interfere, and drops it on cleanup.
func newPostgresTestDB(t *testing.T) *DB {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping Postgres migration coverage")
	}

	admin, err := sqlx.Connect("pgx", base)
	if err != nil {
		t.Fatalf("connect postgres (%s): %v", base, err)
	}

	name := fmt.Sprintf("migtest_%d_%04d", time.Now().UnixNano(), rand.Intn(10000))
	if _, err := admin.Exec(`CREATE DATABASE ` + name); err != nil {
		admin.Close()
		t.Fatalf("create scratch database: %v", err)
	}

	u, err := url.Parse(base)
	if err != nil {
		admin.Close()
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	u.Path = "/" + name

	sqlDB, err := sqlx.Connect("pgx", u.String())
	if err != nil {
		admin.Close()
		t.Fatalf("connect scratch database: %v", err)
	}
	sqlDB = sqlDB.Unsafe()
	sqlDB.MapperFunc(func(s string) string {
		return strings.ToLower(strings.ReplaceAll(s, "_", ""))
	})

	t.Cleanup(func() {
		sqlDB.Close()
		if _, err := admin.Exec(`DROP DATABASE ` + name + ` WITH (FORCE)`); err != nil {
			t.Logf("drop scratch database %s: %v", name, err)
		}
		admin.Close()
	})
	return &DB{sqlDB: sqlDB, dbType: "postgres"}
}

// migrateTwice checks idempotence: every deploy re-runs the migrations.
func migrateTwice(t *testing.T, db *DB) {
	t.Helper()
	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate on empty %s database: %v", db.dbType, err)
	}
	if err := db.Migrate(); err != nil {
		t.Fatalf("second Migrate (idempotence) on %s: %v", db.dbType, err)
	}
}

// exerciseAllStores drives every store's INSERT/UPSERT once, so a model column
// missing from the migrated schema surfaces here.
func exerciseAllStores(t *testing.T, db *DB) {
	t.Helper()
	ctx := context.Background()

	// The path that failed on fresh Postgres in issue #8.
	if err := db.CreateAdminUser("admin@migtest.local", "AdminMigTest1!"); err != nil {
		t.Fatalf("CreateAdminUser: %v", err)
	}

	apiKey, err := model.GenerateAPIKey()
	if err != nil {
		t.Fatalf("generate api key: %v", err)
	}
	user := &model.User{
		Email:              "user@migtest.local",
		Password:           "hashed-password",
		APIKey:             apiKey,
		SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		EmailVerified:      true,
	}
	if err := db.UserStore().Create(ctx, user); err != nil {
		t.Fatalf("UserStore.Create: %v", err)
	}

	key := &model.ApiKey{
		UserID:  user.ID,
		Key:     "migtest-key-" + apiKey[:16],
		Name:    "migtest",
		Scopes:  "*",
		Enabled: true,
	}
	if err := db.ApiKeyStore().Create(ctx, key); err != nil {
		t.Fatalf("ApiKeyStore.Create: %v", err)
	}

	if err := db.PasswordResetTokenStore().Create(ctx, &model.PasswordResetToken{
		UserID:    user.ID,
		TokenHash: "migtest-reset-hash",
		ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatalf("PasswordResetTokenStore.Create: %v", err)
	}

	if err := db.ConnectionTokenStore().Create(ctx, &model.ConnectionToken{
		UserID:    user.ID,
		TokenHash: "migtest-conn-hash",
		Name:      "migtest",
		Source:    model.TokenSourceDashboard,
	}); err != nil {
		t.Fatalf("ConnectionTokenStore.Create: %v", err)
	}

	if err := db.PairingCodeStore().Create(ctx, &model.PairingCode{
		UserID:    user.ID,
		Code:      "MIGTST",
		ExpiresAt: model.NewSQLiteTime(time.Now().Add(time.Hour)),
	}); err != nil {
		t.Fatalf("PairingCodeStore.Create: %v", err)
	}

	if err := db.ConnectionLogStore().Create(ctx, &model.ConnectionLog{
		UserID:        user.ID,
		ClientID:      "fvtt_migtest",
		MetadataMatch: true,
	}); err != nil {
		t.Fatalf("ConnectionLogStore.Create: %v", err)
	}

	if err := db.CredentialStore().Create(ctx, &model.Credential{
		UserID:                   user.ID,
		Name:                     "migtest",
		FoundryURL:               "https://example.com",
		FoundryUsername:          "Gamemaster",
		EncryptedFoundryPassword: "ct",
		PasswordIV:               "iv",
		PasswordAuthTag:          "tag",
	}); err != nil {
		t.Fatalf("CredentialStore.Create: %v", err)
	}

	kc := &model.KnownClient{
		UserID:   user.ID,
		ClientID: "fvtt_migtest",
		WorldID:  sql.NullString{String: "migtest-world", Valid: true},
	}
	if err := db.KnownClientStore().Upsert(ctx, kc); err != nil {
		t.Fatalf("KnownClientStore.Upsert: %v", err)
	}
	// The ON CONFLICT DO UPDATE branch touches the full column list too.
	if err := db.KnownClientStore().Upsert(ctx, kc); err != nil {
		t.Fatalf("KnownClientStore.Upsert (conflict path): %v", err)
	}

	if err := db.KnownUserStore().UpsertAll(ctx, kc.ID, []*model.KnownUser{
		{KnownClientID: kc.ID, UserID: "u1", Name: "GM", Role: 4},
	}); err != nil {
		t.Fatalf("KnownUserStore.UpsertAll: %v", err)
	}

	if err := db.KeyRequestStore().Create(ctx, &model.KeyRequest{
		Code:            "migtest-kr",
		AppName:         "migtest",
		AppDescription:  "migtest",
		RequestedScopes: "*",
		Status:          "pending",
		ExpiresAt:       model.NewSQLiteTime(time.Now().Add(time.Hour)),
	}); err != nil {
		t.Fatalf("KeyRequestStore.Create: %v", err)
	}

	if err := db.PairRequestStore().Create(ctx, &model.PairRequest{
		Code:           "migtest-pr",
		ClientID:       "fvtt_migtest",
		WorldID:        "migtest-world",
		WorldTitle:     "Migtest",
		SystemID:       "dnd5e",
		SystemTitle:    "DnD5e",
		SystemVersion:  "1.0.0",
		FoundryVersion: "13",
		Status:         "pending",
		ExpiresAt:      model.NewSQLiteTime(time.Now().Add(time.Hour)),
	}); err != nil {
		t.Fatalf("PairRequestStore.Create: %v", err)
	}

	if err := db.NotificationSettingsStore().Upsert(ctx, &model.NotificationSettings{
		UserID: user.ID,
	}); err != nil {
		t.Fatalf("NotificationSettingsStore.Upsert: %v", err)
	}

	if err := db.ApiKeyNotificationSettingsStore().Upsert(ctx, &model.ApiKeyNotificationSettings{
		ApiKeyID: key.ID,
	}); err != nil {
		t.Fatalf("ApiKeyNotificationSettingsStore.Upsert: %v", err)
	}

	if err := db.KnownClientNotificationSettingsStore().Upsert(ctx, &model.KnownClientNotificationSettings{
		KnownClientID: kc.ID,
		UserID:        user.ID,
	}); err != nil {
		t.Fatalf("KnownClientNotificationSettingsStore.Upsert: %v", err)
	}

	if err := db.AuditLogStore().Create(ctx, &model.AdminAuditLog{
		AdminUserID: user.ID,
		Action:      "migtest",
		TargetType:  "user",
	}); err != nil {
		t.Fatalf("AuditLogStore.Create: %v", err)
	}

	if err := db.JWTDenylistStore().Add(ctx, "migtest-jti", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("JWTDenylistStore.Add: %v", err)
	}

	if err := db.AlertSubscriptionStore().Create(ctx, &model.AlertSubscription{
		AlertType: "migtest",
		Channel:   "discord",
		Enabled:   true,
	}); err != nil {
		t.Fatalf("AlertSubscriptionStore.Create: %v", err)
	}

	if err := db.AlertConfigStore().Save(ctx, &model.AlertConfig{
		DiscordWebhookURL: "https://discord.example/webhook",
		EmailDestination:  "ops@migtest.local",
	}); err != nil {
		t.Fatalf("AlertConfigStore.Save: %v", err)
	}

	if err := db.SessionStore().Create(ctx, &model.Session{
		UserID:    user.ID,
		TokenHash: "migtest-session-hash",
		ExpiresAt: model.NewSQLiteTime(time.Now().Add(time.Hour)),
	}); err != nil {
		t.Fatalf("SessionStore.Create: %v", err)
	}

	if err := db.RemoteRequestLogStore().Create(ctx, &model.RemoteRequestLog{
		UserID:         user.ID,
		SourceClientID: "fvtt_migtest",
		SourceTokenID:  1,
		TargetClientID: "fvtt_migtest2",
		Action:         "get",
		Success:        true,
	}); err != nil {
		t.Fatalf("RemoteRequestLogStore.Create: %v", err)
	}

	if err := db.ModuleEventLogStore().Create(ctx, &model.ModuleEventLog{
		UserID:      user.ID,
		ClientID:    "fvtt_migtest",
		WorldTitle:  "Migtest",
		EventType:   "execute-js",
		Actor:       "GM",
		Description: "migtest",
	}); err != nil {
		t.Fatalf("ModuleEventLogStore.Create: %v", err)
	}

	if err := db.SaveMetricsSnapshot(map[string]int{"/get": 1}, map[int64]int{user.ID: 1}, 0); err != nil {
		t.Fatalf("SaveMetricsSnapshot: %v", err)
	}

	wh := &model.Webhook{
		UserID:  user.ID,
		URL:     "https://example.com/migtest-hook",
		Events:  "roll,connect",
		Label:   "migtest",
		Secret:  "migtest-secret",
		Enabled: true,
	}
	if err := db.WebhookStore().Create(ctx, wh); err != nil {
		t.Fatalf("WebhookStore.Create: %v", err)
	}
	// UpdateFields + delivery bookkeeping touch every remaining column.
	whURL, whEvents, whLabel, whEnabled := "https://example.com/migtest-hook-2", "roll,chat", "migtest 2", true
	if err := db.WebhookStore().UpdateFields(ctx, wh.ID, model.WebhookFields{
		URL: &whURL, Events: &whEvents, Label: &whLabel, Enabled: &whEnabled, ResetFailures: true,
	}); err != nil {
		t.Fatalf("WebhookStore.UpdateFields: %v", err)
	}
	if got, err := db.WebhookStore().FindByID(ctx, wh.ID); err != nil || got == nil ||
		got.URL != whURL || got.Events != whEvents || got.Label != whLabel || !got.Enabled {
		t.Fatalf("WebhookStore.UpdateFields did not write the row: %+v (%v)", got, err)
	}
	if err := db.WebhookStore().RecordSuccess(ctx, wh.ID, 200); err != nil {
		t.Fatalf("WebhookStore.RecordSuccess: %v", err)
	}
	if _, err := db.WebhookStore().RecordFailure(ctx, wh.ID, 500, "migtest failure", 10); err != nil {
		t.Fatalf("WebhookStore.RecordFailure: %v", err)
	}

	audit := &model.ApiAuditLog{
		UserID:    user.ID,
		KeyID:     sql.NullInt64{Int64: 1, Valid: true},
		KeyPrefix: "migtest0",
		ClientID:  sql.NullString{String: "migtest-client", Valid: true},
		Method:    "GET",
		Path:      "/world-info",
		Action:    sql.NullString{String: "world-info", Valid: true},
		Status:    200,
		LatencyMs: 12,
	}
	if err := db.ApiAuditLogStore().Create(ctx, audit); err != nil {
		t.Fatalf("ApiAuditLogStore.Create: %v", err)
	}
}

func TestMigrationCoverageSQLite(t *testing.T) {
	db := newSQLiteTestDB(t)
	migrateTwice(t, db)
	exerciseAllStores(t, db)
}

func TestMigrationCoveragePostgres(t *testing.T) {
	db := newPostgresTestDB(t)
	migrateTwice(t, db)
	exerciseAllStores(t, db)
}

func sqliteColumns(t *testing.T, db *DB) map[string]map[string]bool {
	t.Helper()
	out := map[string]map[string]bool{}
	var tables []string
	if err := db.sqlDB.Select(&tables,
		`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`); err != nil {
		t.Fatalf("list sqlite tables: %v", err)
	}
	for _, table := range tables {
		cols := map[string]bool{}
		rows, err := db.sqlDB.Queryx(fmt.Sprintf(`PRAGMA table_info("%s")`, table))
		if err != nil {
			t.Fatalf("table_info %s: %v", table, err)
		}
		for rows.Next() {
			var cid int
			var name, ctype string
			var notnull, pk int
			var dflt sql.NullString
			if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
				t.Fatalf("scan table_info %s: %v", table, err)
			}
			cols[name] = true
		}
		rows.Close()
		out[table] = cols
	}
	return out
}

func postgresColumns(t *testing.T, db *DB) map[string]map[string]bool {
	t.Helper()
	out := map[string]map[string]bool{}
	rows, err := db.sqlDB.Queryx(
		`SELECT table_name, column_name FROM information_schema.columns
		 WHERE table_schema = 'public' ORDER BY table_name, column_name`)
	if err != nil {
		t.Fatalf("list postgres columns: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var table, col string
		if err := rows.Scan(&table, &col); err != nil {
			t.Fatalf("scan postgres columns: %v", err)
		}
		if out[table] == nil {
			out[table] = map[string]bool{}
		}
		out[table][col] = true
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func TestSchemaParityAcrossBackends(t *testing.T) {
	pg := newPostgresTestDB(t) // skips first if TEST_DATABASE_URL unset
	lite := newSQLiteTestDB(t)
	migrateTwice(t, pg)
	migrateTwice(t, lite)

	liteSchema := sqliteColumns(t, lite)
	pgSchema := postgresColumns(t, pg)

	for _, table := range sortedKeys(liteSchema) {
		if pgSchema[table] == nil {
			t.Errorf("table %s exists in SQLite but not in Postgres migrations", table)
		}
	}
	for _, table := range sortedKeys(pgSchema) {
		if liteSchema[table] == nil {
			t.Errorf("table %s exists in Postgres but not in SQLite migrations", table)
		}
	}

	for _, table := range sortedKeys(liteSchema) {
		pgCols := pgSchema[table]
		if pgCols == nil {
			continue
		}
		liteCols := liteSchema[table]
		for _, col := range sortedKeys(liteCols) {
			if !pgCols[col] {
				t.Errorf("%s.%s exists in SQLite but is missing from the Postgres schema — add the matching CREATE/ALTER to migratePostgres", table, col)
			}
		}
		for _, col := range sortedKeys(pgCols) {
			if !liteCols[col] {
				t.Errorf("%s.%s exists in Postgres but is missing from the SQLite schema — add the matching CREATE/ALTER to migrateSQLite", table, col)
			}
		}
	}
}

// checkLegacyWebhookAndRuleCleanup seeds an upgraded database with a master-key
// webhook, a key-bound webhook and the old AutomationRules table, then migrates
// again: the master-key webhook is disabled and the table and its index are gone.
func checkLegacyWebhookAndRuleCleanup(t *testing.T, db *DB) {
	t.Helper()
	ctx := context.Background()
	q := func(name string) string {
		if db.dbType == "sqlite" {
			return name
		}
		return `"` + name + `"`
	}

	stmts := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (id INTEGER PRIMARY KEY, "userId" INTEGER NOT NULL)`, q("AutomationRules")),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_automation_rules_user ON %s("userId")`, q("AutomationRules")),
	}
	for _, stmt := range stmts {
		if _, err := db.sqlDB.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("seed AutomationRules: %v", err)
		}
	}

	legacy := &model.Webhook{UserID: 1, URL: "https://example.com/legacy", Events: "roll", Secret: "s", Enabled: true}
	bound := &model.Webhook{UserID: 1, ApiKeyID: sql.NullInt64{Int64: 5, Valid: true}, URL: "https://example.com/bound", Events: "roll", Secret: "s", Enabled: true}
	for _, wh := range []*model.Webhook{legacy, bound} {
		if err := db.WebhookStore().Create(ctx, wh); err != nil {
			t.Fatalf("WebhookStore.Create: %v", err)
		}
	}

	if err := db.Migrate(); err != nil {
		t.Fatalf("Migrate after seeding legacy rows on %s: %v", db.dbType, err)
	}

	got, err := db.WebhookStore().FindByID(ctx, legacy.ID)
	if err != nil || got == nil {
		t.Fatalf("find legacy webhook: %v", err)
	}
	if got.Enabled {
		t.Errorf("webhook with no creating key is still enabled on %s", db.dbType)
	}
	got, err = db.WebhookStore().FindByID(ctx, bound.ID)
	if err != nil || got == nil {
		t.Fatalf("find key-bound webhook: %v", err)
	}
	if !got.Enabled {
		t.Errorf("key-bound webhook was disabled on %s", db.dbType)
	}

	var tables, indexes int
	// A query that fails must not read as "the table is gone".
	count := func(dest *int, query string) {
		t.Helper()
		if err := db.sqlDB.GetContext(ctx, dest, query); err != nil {
			t.Fatalf("count on %s: %v\n%s", db.dbType, err, query)
		}
	}
	if db.dbType == "sqlite" {
		count(&tables, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'AutomationRules'`)
		count(&indexes, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_automation_rules_user'`)
	} else {
		count(&tables, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'AutomationRules'`)
		count(&indexes, `SELECT COUNT(*) FROM pg_indexes WHERE schemaname = 'public' AND indexname = 'idx_automation_rules_user'`)
	}
	if tables != 0 || indexes != 0 {
		t.Errorf("AutomationRules left on %s: tables=%d indexes=%d", db.dbType, tables, indexes)
	}
}

func TestLegacyWebhookAndRuleCleanupSQLite(t *testing.T) {
	db := newSQLiteTestDB(t)
	migrateTwice(t, db)
	checkLegacyWebhookAndRuleCleanup(t, db)
}

func TestLegacyWebhookAndRuleCleanupPostgres(t *testing.T) {
	db := newPostgresTestDB(t)
	migrateTwice(t, db)
	checkLegacyWebhookAndRuleCleanup(t, db)
}
