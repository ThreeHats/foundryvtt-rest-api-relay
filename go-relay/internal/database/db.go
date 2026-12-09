package database

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

type DB struct {
	sqlDB  *sqlx.DB
	dbType string
}

func New(cfg *config.Config) (*DB, error) {
	db := &DB{dbType: cfg.DBType}

	switch cfg.DBType {
	case "sqlite":
		log.Info().Msg("SQLite database connected")
		dbPath := os.Getenv("SQLITE_PATH")
		if dbPath == "" {
			if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
				return nil, fmt.Errorf("create data dir: %w", err)
			}
			dbPath = filepath.Join(cfg.DataDir, "relay.db")
		}
		log.Info().Str("path", dbPath).Msg("SQLite database path")

		sqlDB, err := sqlx.Connect("sqlite", SQLiteDSN(dbPath))
		if err != nil {
			return nil, fmt.Errorf("connect sqlite: %w", err)
		}
		// SQLite needs a single writer: limit connections to avoid SQLITE_BUSY
		sqlDB.SetMaxOpenConns(1)
		// Sequelize made camelCase columns; Go tags are snake_case. Unsafe + a
		// lowercasing MapperFunc make the two match.
		sqlDB = sqlDB.Unsafe()
		sqlDB.MapperFunc(func(s string) string {
			return strings.ToLower(strings.ReplaceAll(s, "_", ""))
		})
		db.sqlDB = sqlDB
		return db, nil

	default: // postgres
		if cfg.DBUrl == "" {
			return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
		}
		log.Info().Msg("PostgreSQL database connected")

		sqlDB, err := sqlx.Connect("pgx", cfg.DBUrl)
		if err != nil {
			return nil, fmt.Errorf("connect postgres: %w", err)
		}
		sqlDB.SetMaxOpenConns(50)
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
		sqlDB.SetConnMaxIdleTime(2 * time.Minute)
		// Sequelize made camelCase columns; normalize for the match.
		sqlDB = sqlDB.Unsafe()
		sqlDB.MapperFunc(func(s string) string {
			return strings.ToLower(strings.ReplaceAll(s, "_", ""))
		})
		db.sqlDB = sqlDB
		return db, nil
	}
}

func (db *DB) Close() error {
	if db.sqlDB != nil {
		return db.sqlDB.Close()
	}
	return nil
}

func (db *DB) Migrate() error {
	ctx := context.Background()

	if db.dbType == "sqlite" {
		return db.migrateSQLite(ctx)
	}
	return db.migratePostgres(ctx)
}

func (db *DB) migrateSQLite(ctx context.Context) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS Users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT NOT NULL UNIQUE,
			password TEXT NOT NULL,
			"apiKeyHash" TEXT NOT NULL UNIQUE,
			"requestsThisMonth" INTEGER DEFAULT 0,
			"requestsToday" INTEGER DEFAULT 0,
			"lastRequestDate" TEXT,
			"stripeCustomerId" TEXT,
			"subscriptionStatus" TEXT DEFAULT 'free',
			"subscriptionId" TEXT,
			"subscriptionEndsAt" TEXT,
			"maxHeadlessSessions" INTEGER,
			role TEXT DEFAULT 'user',
			disabled INTEGER DEFAULT 0,
			"lastUsedAt" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS PasswordResetTokens (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"tokenHash" TEXT NOT NULL UNIQUE,
			"expiresAt" TEXT NOT NULL,
			used INTEGER DEFAULT 0,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS ApiKeys (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			key TEXT NOT NULL UNIQUE,
			"keyPrefix" TEXT DEFAULT '',
			name TEXT NOT NULL,
			"scopedClientId" TEXT,
			"scopedUserId" TEXT,
			"monthlyLimit" INTEGER,
			"requestsThisMonth" INTEGER DEFAULT 0,
			"lastResetDate" TEXT,
			"foundryUrl" TEXT,
			"foundryUsername" TEXT,
			"encryptedFoundryPassword" TEXT,
			"passwordIv" TEXT,
			"passwordAuthTag" TEXT,
			"expiresAt" TEXT,
			enabled INTEGER DEFAULT 1,
			"lastUsedAt" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS ConnectionTokens (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"tokenHash" TEXT NOT NULL UNIQUE,
			name TEXT DEFAULT '',
			"allowedIps" TEXT DEFAULT '',
			"allowedTargetClients" TEXT DEFAULT '',
			"remoteScopes" TEXT DEFAULT '',
			"remoteRequestsPerHour" INTEGER DEFAULT 0,
			source TEXT DEFAULT 'dashboard',
			"lastUsedAt" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS PairingCodes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			code TEXT NOT NULL UNIQUE,
			"clientId" TEXT,
			"allowedTargetClients" TEXT DEFAULT '',
			"remoteScopes" TEXT DEFAULT '',
			"remoteRequestsPerHour" INTEGER DEFAULT 0,
			"expiresAt" TEXT NOT NULL,
			used INTEGER DEFAULT 0,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS ConnectionLogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"clientId" TEXT NOT NULL,
			"tokenName" TEXT,
			"ipAddress" TEXT,
			"userAgent" TEXT,
			"worldId" TEXT,
			"worldTitle" TEXT,
			"systemId" TEXT,
			"foundryVersion" TEXT,
			"metadataMatch" INTEGER DEFAULT 1,
			flagged INTEGER DEFAULT 0,
			"flagReason" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS Credentials (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			name TEXT NOT NULL,
			"foundryUrl" TEXT NOT NULL,
			"foundryUsername" TEXT NOT NULL,
			"encryptedFoundryPassword" TEXT NOT NULL,
			"passwordIv" TEXT NOT NULL,
			"passwordAuthTag" TEXT NOT NULL,
			world TEXT NOT NULL DEFAULT '',
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS KnownClients (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"clientId" TEXT NOT NULL,
			"worldId" TEXT,
			"worldTitle" TEXT,
			"systemId" TEXT,
			"systemTitle" TEXT,
			"systemVersion" TEXT,
			"foundryVersion" TEXT,
			"customName" TEXT,
			"lastSeenAt" TEXT,
			"isOnline" INTEGER DEFAULT 0,
			"autoStartOnRemoteRequest" INTEGER DEFAULT 0,
			"credentialId" INTEGER,
			"allowedTargetClients" TEXT DEFAULT '',
			"remoteScopes" TEXT DEFAULT '',
			"remoteRequestsPerHour" INTEGER DEFAULT 0,
			"serverFingerprint" TEXT,
			"publicUrl" TEXT DEFAULT '',
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now')),
			UNIQUE("userId", "clientId")
		)`,
		`CREATE TABLE IF NOT EXISTS KeyRequests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL UNIQUE,
			"appName" TEXT NOT NULL,
			"appDescription" TEXT DEFAULT '',
			"appUrl" TEXT DEFAULT '',
			"requestedScopes" TEXT NOT NULL,
			"requestedClientIds" TEXT DEFAULT '',
			"callbackUrl" TEXT,
			"suggestedMonthlyLimit" INTEGER,
			"suggestedExpiry" TEXT,
			status TEXT DEFAULT 'pending',
			"approvedKeyId" INTEGER,
			"approvedById" INTEGER,
			"exchangeCode" TEXT,
			"encryptedApiKey" TEXT,
			"encryptedApiKeyIv" TEXT,
			"encryptedApiKeyTag" TEXT,
			"expiresAt" TEXT NOT NULL,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS NotificationSettings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL UNIQUE,
			"notifyOnConnect" INTEGER DEFAULT 1,
			"discordWebhookUrl" TEXT,
			"notifyEmail" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS AdminAuditLogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"adminUserId" INTEGER NOT NULL,
			action TEXT NOT NULL,
			"targetType" TEXT NOT NULL,
			"targetId" TEXT,
			details TEXT,
			"ipAddress" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_admin_audit_created ON AdminAuditLogs("createdAt")`,
		`CREATE INDEX IF NOT EXISTS idx_admin_audit_action ON AdminAuditLogs(action)`,
		`CREATE INDEX IF NOT EXISTS idx_admin_audit_admin_user ON AdminAuditLogs("adminUserId")`,
		`CREATE TABLE IF NOT EXISTS JWTDenylist (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"tokenJti" TEXT NOT NULL UNIQUE,
			"expiresAt" TEXT NOT NULL,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_jwt_denylist_jti ON JWTDenylist("tokenJti")`,
		`CREATE INDEX IF NOT EXISTS idx_jwt_denylist_expires ON JWTDenylist("expiresAt")`,
		`CREATE TABLE IF NOT EXISTS AlertSubscriptions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"alertType" TEXT NOT NULL,
			channel TEXT NOT NULL,
			destination TEXT NOT NULL,
			enabled INTEGER DEFAULT 1,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS AlertConfig (
			id INTEGER PRIMARY KEY DEFAULT 1,
			"discordWebhookUrl" TEXT DEFAULT '',
			"emailDestination" TEXT DEFAULT '',
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS Sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"tokenHash" TEXT NOT NULL UNIQUE,
			"userAgent" TEXT,
			"ipAddress" TEXT,
			"expiresAt" TEXT NOT NULL,
			"lastUsedAt" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_token_hash ON Sessions("tokenHash")`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON Sessions("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_expires ON Sessions("expiresAt")`,
		`CREATE TABLE IF NOT EXISTS RemoteRequestLogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"sourceClientId" TEXT NOT NULL,
			"sourceTokenId" INTEGER NOT NULL,
			"targetClientId" TEXT NOT NULL,
			action TEXT NOT NULL,
			success INTEGER NOT NULL,
			"errorMessage" TEXT,
			"sourceIp" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_remote_req_user ON RemoteRequestLogs("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_remote_req_created ON RemoteRequestLogs("createdAt")`,
		`CREATE TABLE IF NOT EXISTS PairRequests (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			code TEXT NOT NULL UNIQUE,
			"worldId" TEXT NOT NULL,
			"worldTitle" TEXT NOT NULL DEFAULT '',
			"systemId" TEXT NOT NULL DEFAULT '',
			"systemTitle" TEXT NOT NULL DEFAULT '',
			"systemVersion" TEXT NOT NULL DEFAULT '',
			"foundryVersion" TEXT NOT NULL DEFAULT '',
			"requestedRemoteScopes" TEXT,
			"requestedTargetClients" TEXT,
			"upgradeOnly" INTEGER DEFAULT 0,
			status TEXT DEFAULT 'pending',
			"pairingCode" TEXT,
			"userId" INTEGER,
			"expiresAt" TEXT NOT NULL,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS KnownUsers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"knownClientId" INTEGER NOT NULL,
			"userId" TEXT NOT NULL,
			name TEXT NOT NULL,
			role INTEGER NOT NULL DEFAULT 1,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now')),
			UNIQUE("knownClientId", "userId"),
			FOREIGN KEY("knownClientId") REFERENCES KnownClients(id) ON DELETE CASCADE
		)`,
		// secret is the HMAC-SHA256 signing key, encrypted with AES-256-GCM
		// (secretIv/secretTag) because the relay must recover the plaintext to sign
		// each delivery. Pre-migration rows hold plaintext with an empty secretIv;
		// readers accept both. Empty scopedClientIds means every client.
		`CREATE TABLE IF NOT EXISTS Webhooks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"apiKeyId" INTEGER,
			"scopedClientIds" TEXT NOT NULL DEFAULT '',
			url TEXT NOT NULL,
			events TEXT NOT NULL,
			label TEXT NOT NULL DEFAULT '',
			secret TEXT NOT NULL,
			"secretIv" TEXT NOT NULL DEFAULT '',
			"secretTag" TEXT NOT NULL DEFAULT '',
			enabled INTEGER NOT NULL DEFAULT 1,
			"consecutiveFailures" INTEGER NOT NULL DEFAULT 0,
			"lastStatus" INTEGER,
			"lastError" TEXT,
			"lastDeliveryAt" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_webhooks_user ON Webhooks("userId")`,
		// Capped to AUDIT_LOG_MAX_ROWS by the hourly cron prune.
		`CREATE TABLE IF NOT EXISTS ApiAuditLogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"keyId" INTEGER,
			"keyPrefix" TEXT NOT NULL DEFAULT '',
			"clientId" TEXT,
			method TEXT NOT NULL,
			path TEXT NOT NULL,
			action TEXT,
			status INTEGER NOT NULL,
			"latencyMs" INTEGER NOT NULL DEFAULT 0,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_api_audit_user ON ApiAuditLogs("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_api_audit_created ON ApiAuditLogs("createdAt")`,
	}

	for _, m := range migrations {
		if _, err := db.sqlDB.ExecContext(ctx, m); err != nil {
			return fmt.Errorf("sqlite migration: %w", err)
		}
	}

	sqliteAlterMigrations := []string{
		`ALTER TABLE ApiKeys ADD COLUMN scopes TEXT DEFAULT ''`,
		`ALTER TABLE ApiKeys ADD COLUMN "scopedClientIds" TEXT DEFAULT ''`,
		`ALTER TABLE Users ADD COLUMN "emailVerified" INTEGER DEFAULT 1`,
		`ALTER TABLE Users ADD COLUMN "verificationTokenHash" TEXT`,
		`ALTER TABLE Users ADD COLUMN "verificationTokenExpiresAt" TEXT`,
		`ALTER TABLE Users ADD COLUMN role TEXT DEFAULT 'user'`,
		`ALTER TABLE Users ADD COLUMN disabled INTEGER DEFAULT 0`,
		`ALTER TABLE Users ADD COLUMN "apiKeyRotationRequired" INTEGER DEFAULT 0`,
		`ALTER TABLE Users ADD COLUMN "apiKeyHash" TEXT`,
		// Drop the plaintext apiKey column; apiKeyRotationRequired=1 forces the
		// user through regenerate-key, which stores only apiKeyHash.
		`ALTER TABLE Users DROP COLUMN "apiKey"`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_api_key_hash ON Users("apiKeyHash") WHERE "apiKeyHash" IS NOT NULL`,
		// Connection token permissions for cross-world tunneling
		`ALTER TABLE ConnectionTokens ADD COLUMN "allowedTargetClients" TEXT DEFAULT ''`,
		`ALTER TABLE ConnectionTokens ADD COLUMN "remoteScopes" TEXT DEFAULT ''`,
		`ALTER TABLE ConnectionTokens ADD COLUMN "remoteRequestsPerHour" INTEGER DEFAULT 0`,
		`ALTER TABLE ConnectionTokens ADD COLUMN source TEXT DEFAULT 'dashboard'`,
		// Links each token to its pairing's world, so the dashboard can group browsers.
		`ALTER TABLE ConnectionTokens ADD COLUMN "clientId" TEXT DEFAULT ''`,
		// Pairing code can be bound to an existing clientId for "add browser" flows
		`ALTER TABLE PairingCodes ADD COLUMN "clientId" TEXT`,
		`ALTER TABLE PairingCodes ADD COLUMN "allowedTargetClients" TEXT DEFAULT ''`,
		`ALTER TABLE PairingCodes ADD COLUMN "remoteScopes" TEXT DEFAULT ''`,
		`ALTER TABLE PairingCodes ADD COLUMN "remoteRequestsPerHour" INTEGER DEFAULT 0`,
		// KnownClients can opt-in to auto-start headless on incoming remote-request
		`ALTER TABLE KnownClients ADD COLUMN "autoStartOnRemoteRequest" INTEGER DEFAULT 0`,
		// Credential for headless auto-start. NULL falls back to the user's first
		// credential, which suits a single-Foundry-server deployment.
		`ALTER TABLE KnownClients ADD COLUMN "credentialId" INTEGER`,
		// Cross-world tunneling permissions live per-world, not per-token; every
		// token of a world inherits them and enforcement reads KnownClient.
		`ALTER TABLE KnownClients ADD COLUMN "allowedTargetClients" TEXT DEFAULT ''`,
		`ALTER TABLE KnownClients ADD COLUMN "remoteScopes" TEXT DEFAULT ''`,
		`ALTER TABLE KnownClients ADD COLUMN "remoteRequestsPerHour" INTEGER DEFAULT 0`,
		// Browser name = name of the connection token that authenticated.
		`ALTER TABLE ConnectionLogs ADD COLUMN "tokenName" TEXT`,
		// PairRequests cross-world fields
		`ALTER TABLE PairRequests ADD COLUMN "requestedRemoteScopes" TEXT`,
		`ALTER TABLE PairRequests ADD COLUMN "requestedTargetClients" TEXT`,
		`ALTER TABLE PairRequests ADD COLUMN "upgradeOnly" INTEGER DEFAULT 0`,
		// Excludes the source world from the target list on the approval page.
		`ALTER TABLE PairRequests ADD COLUMN "clientId" TEXT DEFAULT ''`,
		// Extended notification toggles for account-level NotificationSettings
		`ALTER TABLE NotificationSettings ADD COLUMN "notifyOnDisconnect" INTEGER DEFAULT 1`,
		`ALTER TABLE NotificationSettings ADD COLUMN "notifyOnMetadataMismatch" INTEGER DEFAULT 1`,
		`ALTER TABLE NotificationSettings ADD COLUMN "notifyOnSettingsChange" INTEGER DEFAULT 1`,
		`ALTER TABLE NotificationSettings ADD COLUMN "notifyOnExecuteJs" INTEGER DEFAULT 1`,
		`ALTER TABLE NotificationSettings ADD COLUMN "notifyOnMacroExecute" INTEGER DEFAULT 0`,
		`CREATE TABLE IF NOT EXISTS ApiKeyNotificationSettings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"apiKeyId" INTEGER NOT NULL UNIQUE,
			"discordWebhookUrl" TEXT,
			"notifyEmail" TEXT,
			"notifyOnExecuteJs" INTEGER DEFAULT 0,
			"notifyOnMacroExecute" INTEGER DEFAULT 0,
			"notifyOnRateLimit" INTEGER DEFAULT 0,
			"notifyOnError" INTEGER DEFAULT 0,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		// Dashboard session tokens: the bearer credential of a dashboard login.
		`CREATE TABLE IF NOT EXISTS Sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"tokenHash" TEXT NOT NULL UNIQUE,
			"userAgent" TEXT,
			"ipAddress" TEXT,
			"expiresAt" TEXT NOT NULL,
			"lastUsedAt" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_token_hash ON Sessions("tokenHash")`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON Sessions("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_expires ON Sessions("expiresAt")`,
		// Audit trail for cross-world remote-request operations
		`CREATE TABLE IF NOT EXISTS RemoteRequestLogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"sourceClientId" TEXT NOT NULL,
			"sourceTokenId" INTEGER NOT NULL,
			"targetClientId" TEXT NOT NULL,
			action TEXT NOT NULL,
			success INTEGER NOT NULL,
			"errorMessage" TEXT,
			"sourceIp" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_remote_req_user ON RemoteRequestLogs("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_remote_req_created ON RemoteRequestLogs("createdAt")`,
		// Hash the scoped API keys: keyHash plus its index.
		`ALTER TABLE ApiKeys ADD COLUMN "keyHash" TEXT`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_api_keys_key_hash ON ApiKeys("keyHash") WHERE "keyHash" IS NOT NULL`,
		// v3.0: extended notification settings
		`ALTER TABLE NotificationSettings ADD COLUMN "notifyOnNewClientConnect" INTEGER DEFAULT 1`,
		`ALTER TABLE NotificationSettings ADD COLUMN "notificationDebounceWindowSecs" INTEGER DEFAULT 0`,
		`ALTER TABLE NotificationSettings ADD COLUMN "remoteRequestBatchWindowSecs" INTEGER DEFAULT 300`,
		`CREATE TABLE IF NOT EXISTS KnownClientNotificationSettings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"knownClientId" INTEGER NOT NULL UNIQUE,
			"userId" INTEGER NOT NULL,
			"discordWebhookUrl" TEXT,
			"notifyEmail" TEXT,
			"notifyOnConnect" INTEGER NOT NULL DEFAULT 0,
			"notifyOnDisconnect" INTEGER NOT NULL DEFAULT 0,
			"notifyOnExecuteJs" INTEGER NOT NULL DEFAULT 0,
			"notifyOnMacroExecute" INTEGER NOT NULL DEFAULT 0,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		// Module event log (execute-js, macro-execute, settings-change persistence)
		`CREATE TABLE IF NOT EXISTS ModuleEventLogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"clientId" TEXT NOT NULL,
			"worldTitle" TEXT NOT NULL DEFAULT '',
			"eventType" TEXT NOT NULL,
			actor TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			"createdAt" TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_module_event_user ON ModuleEventLogs("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_module_event_created ON ModuleEventLogs("createdAt")`,
		// Cumulative metrics snapshot (single-row, persists endpoint/user tallies across restarts)
		`CREATE TABLE IF NOT EXISTS MetricsSnapshots (
			id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
			"byEndpoint"  TEXT NOT NULL DEFAULT '{}',
			"byUser"      TEXT NOT NULL DEFAULT '{}',
			"errorsTotal" INTEGER NOT NULL DEFAULT 0,
			"savedAt"     TEXT DEFAULT (datetime('now'))
		)`,
		// State that every instance shares and that a backup must carry, one row
		// for each key. Refer to relay_state.go.
		`CREATE TABLE IF NOT EXISTS RelayState (
			"key"       TEXT PRIMARY KEY,
			"value"     TEXT NOT NULL,
			"updatedAt" TEXT DEFAULT (datetime('now'))
		)`,
		`ALTER TABLE NotificationSettings ADD COLUMN "logCrossWorldRequests" INTEGER NOT NULL DEFAULT 1`,
		// Toggle for the cross-world request notification. It is opt-out, and the default is on
		`ALTER TABLE NotificationSettings ADD COLUMN "notifyOnCrossWorldRequests" INTEGER NOT NULL DEFAULT 1`,
		// Drop credential columns from ApiKeys: credentials moved to KnownClients
		`ALTER TABLE ApiKeys DROP COLUMN "foundryUrl"`,
		`ALTER TABLE ApiKeys DROP COLUMN "foundryUsername"`,
		`ALTER TABLE ApiKeys DROP COLUMN "encryptedFoundryPassword"`,
		`ALTER TABLE ApiKeys DROP COLUMN "passwordIv"`,
		`ALTER TABLE ApiKeys DROP COLUMN "passwordAuthTag"`,
		`ALTER TABLE ApiKeys DROP COLUMN "credentialId"`,
		// Per-client user scoping: JSON map of clientId → userId
		`ALTER TABLE ApiKeys ADD COLUMN "scopedUserIds" TEXT`,
		// Rename dailyLimit → monthlyLimit (and related columns) to match updated model.
		// These statements do nothing when the column is absent or already renamed.
		`ALTER TABLE ApiKeys RENAME COLUMN "dailyLimit" TO "monthlyLimit"`,
		`ALTER TABLE ApiKeys RENAME COLUMN "requestsToday" TO "requestsThisMonth"`,
		`ALTER TABLE ApiKeys RENAME COLUMN "lastRequestDate" TO "lastResetDate"`,
		`ALTER TABLE KeyRequests RENAME COLUMN "suggestedDailyLimit" TO "suggestedMonthlyLimit"`,
		// Stable per-server identity, so re-pairs from one Foundry server reuse a
		// clientId even when worldId slugs collide.
		`ALTER TABLE KnownClients ADD COLUMN "serverFingerprint" TEXT`,
		// Public URL: browser Origin header captured at WebSocket connect time.
		`ALTER TABLE KnownClients ADD COLUMN "publicUrl" TEXT DEFAULT ''`,
		// Two Foundry servers may share a worldId under one account, so the v3.0
		// UNIQUE(userId, worldId) index becomes a plain index.
		`DROP INDEX IF EXISTS idx_kc_user_world`,
		`CREATE INDEX IF NOT EXISTS idx_kc_user_world_lookup ON KnownClients("userId", "worldId")`,
		// Optional default world for headless auto-start.
		`ALTER TABLE Credentials ADD COLUMN world TEXT NOT NULL DEFAULT ''`,
		// An earlier build added this with no default; NULLs cannot scan into the
		// non-nullable Go string.
		`UPDATE Credentials SET world = '' WHERE world IS NULL`,
		// Optional per-key endpoint allowlist/denylist (comma-separated path
		// patterns, where a trailing '*' is a prefix match). Empty or NULL means no restriction.
		`ALTER TABLE ApiKeys ADD COLUMN "endpointAllowlist" TEXT`,
		`ALTER TABLE ApiKeys ADD COLUMN "endpointDenylist" TEXT`,
		// Last-used timestamps for the account (Users) and scoped keys (ApiKeys).
		`ALTER TABLE Users ADD COLUMN "lastUsedAt" TEXT`,
		`ALTER TABLE ApiKeys ADD COLUMN "lastUsedAt" TEXT`,
		// New rows store no plaintext key, so display needs its own prefix column.
		`ALTER TABLE ApiKeys ADD COLUMN "keyPrefix" TEXT DEFAULT ''`,
		// Encrypted one-time copy of an approved key for the device flow.
		`ALTER TABLE KeyRequests ADD COLUMN "encryptedApiKey" TEXT`,
		`ALTER TABLE KeyRequests ADD COLUMN "encryptedApiKeyIv" TEXT`,
		`ALTER TABLE KeyRequests ADD COLUMN "encryptedApiKeyTag" TEXT`,
		// Legacy rows keep a plaintext secret with an empty secretIv; readers accept both.
		`ALTER TABLE Webhooks ADD COLUMN "scopedClientIds" TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE Webhooks ADD COLUMN "secretIv" TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE Webhooks ADD COLUMN "secretTag" TEXT NOT NULL DEFAULT ''`,
		// A webhook with no creating key came from a master key, and no key can
		// manage it now. It runs on every start. The WHERE clause makes it a no-op
		// after the first.
		`UPDATE Webhooks SET enabled = 0 WHERE "apiKeyId" IS NULL AND enabled = 1`,
		// The automation rules feature is gone.
		`DROP INDEX IF EXISTS idx_automation_rules_user`,
		`DROP TABLE IF EXISTS AutomationRules`,
	}
	for _, m := range sqliteAlterMigrations {
		_, _ = db.sqlDB.ExecContext(ctx, m) // ignore "duplicate column" errors
	}

	// One-time force-rotation of every existing user's key.
	forceRotationIfNeeded(ctx, db.sqlDB, "sqlite")

	// Rows with a timestamp in the boolean isOnline column break sqlx scans and
	// carry nothing worth keeping: pairing and the next WS connect rebuild them.
	cleanupCorruptedKnownClients(ctx, db.sqlDB, "sqlite")

	// SQLite 3.37.x cannot DROP COLUMN on a UNIQUE column, so this recreates Users.
	removeUsersAPIKeyColumn(ctx, db.sqlDB)

	backfillAPIKeyHashes(ctx, db.sqlDB, "sqlite")

	// Must run after the hash backfill above.
	scrubApiKeyPlaintext(ctx, db.sqlDB, "sqlite")

	migrateRenamedScopes(ctx, db.sqlDB, "sqlite")

	fixNullScopesInApiKeys(ctx, db.sqlDB, "sqlite")

	purgeUnknownWorldRows(ctx, db.sqlDB, "sqlite")

	backfillEmailVerified(ctx, db.sqlDB, "sqlite")

	return nil
}

// cleanupCorruptedKnownClients deletes KnownClients rows whose isOnline is not
// 0 or 1. Idempotent via SchemaMigrations.
func cleanupCorruptedKnownClients(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	migrationName := "cleanup_corrupted_known_clients_2026"
	tableName := "SchemaMigrations"
	if dbType != "sqlite" {
		tableName = `"SchemaMigrations"`
	}

	var count int
	_ = sqlDB.GetContext(ctx, &count, fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE name = $1`, tableName), migrationName)
	if count > 0 {
		return // Already applied
	}

	knownClientsTable := "KnownClients"
	if dbType != "sqlite" {
		knownClientsTable = `"KnownClients"`
	}

	// SQLite is loosely typed, hence the CAST.
	var deleteQuery string
	if dbType == "sqlite" {
		deleteQuery = fmt.Sprintf(`DELETE FROM %s WHERE CAST("isOnline" AS TEXT) NOT IN ('0', '1')`, knownClientsTable)
	} else {
		// Postgres types isOnline as BOOLEAN, so it cannot go corrupt.
		_, _ = sqlDB.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s (name) VALUES ($1)`, tableName), migrationName)
		return
	}

	result, err := sqlDB.ExecContext(ctx, deleteQuery)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to cleanup corrupted KnownClients")
	} else {
		affected, _ := result.RowsAffected()
		if affected > 0 {
			log.Info().Int64("rowsDeleted", affected).Msg("Deleted KnownClients rows with corrupted isOnline column")
		}
	}

	// The surviving rows can still say "online". This runs one time only,
	// with the cleanup above: the marker below stops it at a later start.
	_, _ = sqlDB.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET "isOnline" = FALSE`, knownClientsTable))

	_, _ = sqlDB.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s (name) VALUES ($1)`, tableName), migrationName)
}

// removeUsersAPIKeyColumn drops the legacy plaintext apiKey column by recreating
// Users: SQLite 3.37.x cannot DROP COLUMN on a UNIQUE column.
//
// The new table must have every Users column that the ALTER list adds before
// this step. A column that is absent here is gone until the next start.
func removeUsersAPIKeyColumn(ctx context.Context, sqlDB *sqlx.DB) {
	const migrationName = "remove_users_api_key_column_2026"

	var count int
	_ = sqlDB.GetContext(ctx, &count, `SELECT COUNT(*) FROM SchemaMigrations WHERE name = $1`, migrationName)
	if count > 0 {
		return // Already applied
	}

	var hasCol int
	_ = sqlDB.GetContext(ctx, &hasCol,
		`SELECT COUNT(*) FROM pragma_table_info('Users') WHERE name = 'apiKey'`)
	if hasCol == 0 {
		_, _ = sqlDB.ExecContext(ctx, `INSERT INTO SchemaMigrations (name) VALUES ($1)`, migrationName)
		return
	}

	// One statement at a time: the SQLite driver rejects multi-statement Exec.
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("Failed to start transaction for Users apiKey removal")
		return
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS Users_migrate_tmp (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email VARCHAR(255) NOT NULL UNIQUE,
			password VARCHAR(255) NOT NULL,
			"requestsThisMonth" INTEGER DEFAULT 0,
			"stripeCustomerId" VARCHAR(255),
			"subscriptionStatus" VARCHAR(255) DEFAULT 'free',
			"subscriptionId" VARCHAR(255),
			"subscriptionEndsAt" DATETIME,
			"createdAt" DATETIME NOT NULL,
			"updatedAt" DATETIME NOT NULL,
			"requestsToday" INTEGER DEFAULT 0,
			"lastRequestDate" DATE,
			"maxHeadlessSessions" INTEGER,
			"emailVerified" INTEGER DEFAULT 1,
			"verificationTokenHash" TEXT,
			"verificationTokenExpiresAt" TEXT,
			role TEXT DEFAULT 'user',
			disabled INTEGER DEFAULT 0,
			"apiKeyRotationRequired" INTEGER DEFAULT 0,
			"apiKeyHash" TEXT,
			"lastUsedAt" TEXT
		)`,
		`INSERT INTO Users_migrate_tmp
			SELECT id, email, password, "requestsThisMonth", "stripeCustomerId",
			       "subscriptionStatus", "subscriptionId", "subscriptionEndsAt",
			       "createdAt", "updatedAt", "requestsToday", "lastRequestDate",
			       "maxHeadlessSessions", "emailVerified", "verificationTokenHash",
			       "verificationTokenExpiresAt", role, disabled, "apiKeyRotationRequired",
			       "apiKeyHash", "lastUsedAt"
			FROM Users`,
		`DROP TABLE Users`,
		`ALTER TABLE Users_migrate_tmp RENAME TO Users`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_api_key_hash ON Users("apiKeyHash") WHERE "apiKeyHash" IS NOT NULL`,
	}
	for _, stmt := range stmts {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			_ = tx.Rollback()
			log.Error().Err(err).Str("stmt", stmt[:min(50, len(stmt))]).Msg("Failed to remove apiKey column from Users table")
			return
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO SchemaMigrations (name) VALUES ($1)`, migrationName); err != nil {
		_ = tx.Rollback()
		log.Error().Err(err).Msg("Failed to record migration completion")
		return
	}
	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Msg("Failed to commit Users apiKey removal migration")
		return
	}
	log.Info().Msg("Removed legacy apiKey column from Users table")
}

// backfillAPIKeyHashes populates keyHash for scoped API keys older than the
// hash migration. Later creates store the hash themselves.
func backfillAPIKeyHashes(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	tableName := "ApiKeys"
	hashCol := `"keyHash"`
	if dbType != "sqlite" {
		tableName = `"ApiKeys"`
	}

	rows, err := sqlDB.QueryContext(ctx, fmt.Sprintf(`SELECT id, key FROM %s WHERE %s IS NULL OR %s = ''`, tableName, hashCol, hashCol))
	if err != nil {
		return
	}
	defer rows.Close()

	type row struct {
		ID  int64
		Key string
	}
	var toUpdate []row
	for rows.Next() {
		var r row
		// A placeholder is not a key. Its hash would make it one.
		if err := rows.Scan(&r.ID, &r.Key); err == nil && r.Key != "" && !model.IsKeyPlaceholder(r.Key) {
			toUpdate = append(toUpdate, r)
		}
	}
	_ = rows.Close()

	for _, r := range toUpdate {
		sum := sha256.Sum256([]byte(r.Key))
		hash := hex.EncodeToString(sum[:])
		_, _ = sqlDB.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET %s = $1 WHERE id = $2`, tableName, hashCol), hash, r.ID)
	}
	if len(toUpdate) > 0 {
		log.Info().Int("count", len(toUpdate)).Msg("Backfilled keyHash for scoped API keys")
	}
}

// scrubApiKeyPlaintext replaces key material in the legacy ApiKeys.key column
// with a per-row placeholder. The column is NOT NULL UNIQUE, so it cannot be
// emptied. It held either the plaintext key or a copy of the hash that auth
// once matched, and either lets a database reader authenticate. Idempotent.
//
// The placeholder must be random. A 3.x binary accepts a presented value that
// equals this column, and row ids are sequential. Thus a placeholder that a
// caller can compute from the row id is a working key on a 3.x instance that
// reads the same database.
//
// The random data comes from Go, not from SQL, thus the statements are the
// same on SQLite and on Postgres. Only the table name differs.
//
// backfillAPIKeyHashes MUST run first, or a row with plaintext and no hash
// loses the only copy of its key.
func scrubApiKeyPlaintext(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	tableName := "ApiKeys"
	if dbType != "sqlite" {
		tableName = `"ApiKeys"`
	}
	placeholderLike := model.KeyPlaceholderPrefix + "%"

	// Prefixes derive from the plaintext, so fill them before it goes. On a
	// failure the plaintext stays, and the next start tries again.
	if _, err := sqlDB.ExecContext(ctx, fmt.Sprintf(
		`UPDATE %s SET "keyPrefix" = substr(key, 1, 8)
			WHERE ("keyPrefix" IS NULL OR "keyPrefix" = '') AND key <> ''
			AND ("keyHash" IS NULL OR key <> "keyHash") AND key NOT LIKE $1`,
		tableName), placeholderLike); err != nil {
		log.Error().Err(err).Msg("scrubApiKeyPlaintext: failed to fill the key prefixes. The legacy key column stays as it is until the next start")
		return
	}

	// Two kinds of row need a new placeholder:
	//   - a row with key material. Only a row with a usable hash qualifies: a
	//     row without one holds the sole copy of its key.
	//   - a row that holds the prefix and its own row id, which a caller can
	//     guess. Such a value is no key material, thus the hash does not matter.
	// $1 is the LIKE pattern of a placeholder and $2 is the placeholder prefix.
	needsScrub := `(("keyHash" IS NOT NULL AND "keyHash" <> '' AND key NOT LIKE $1)
			OR key = CAST($2 AS TEXT) || CAST(id AS TEXT))`

	var ids []int64
	if err := sqlDB.SelectContext(ctx, &ids, fmt.Sprintf(
		`SELECT id FROM %s WHERE %s ORDER BY id`, tableName, needsScrub),
		placeholderLike, model.KeyPlaceholderPrefix); err != nil {
		log.Error().Err(err).Msg("scrubApiKeyPlaintext: failed to list the rows of the legacy key column")
		return
	}
	if len(ids) == 0 {
		return
	}

	// One transaction: a start that fails part way leaves no row changed, and
	// the next start does the full set again.
	tx, err := sqlDB.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("scrubApiKeyPlaintext: failed to start the transaction")
		return
	}
	defer func() { _ = tx.Rollback() }()

	// The condition is in the UPDATE again, thus a second instance that starts
	// at the same time does not replace a placeholder that is already random.
	update := fmt.Sprintf(`UPDATE %s SET key = $3 WHERE id = $4 AND %s`, tableName, needsScrub)
	var scrubbed int64
	for _, id := range ids {
		placeholder, err := model.NewKeyPlaceholder()
		if err != nil {
			log.Error().Err(err).Msg("scrubApiKeyPlaintext: failed to make a placeholder")
			return
		}
		result, err := tx.ExecContext(ctx, update, placeholderLike, model.KeyPlaceholderPrefix, placeholder, id)
		if err != nil {
			log.Error().Err(err).Int64("keyId", id).Msg("scrubApiKeyPlaintext: failed to clear the legacy key column")
			return
		}
		if n, _ := result.RowsAffected(); n > 0 {
			scrubbed += n
		}
	}
	if err := tx.Commit(); err != nil {
		log.Error().Err(err).Msg("scrubApiKeyPlaintext: failed to commit")
		return
	}
	if scrubbed > 0 {
		log.Info().Int64("count", scrubbed).Msg("Removed key material from the legacy ApiKeys.key column")
	}
}

// renamedScopes maps a removed scope to the scopes that replace it. An empty
// list drops the scope. A list of two or more splits it.
//
// The entries here are scopes the input boundaries refuse. A scope the relay
// still accepts on input lives in model.LegacyScopeAliases, which init() adds
// below: the rename then has one definition and two consumers.
var renamedScopes = []struct {
	from string
	to   []string
}{
	{"player:prompt", []string{model.ScopePlayerInteract}},
	{"display:control", []string{model.ScopePlayerInteract}},
	{"automation:manage", nil},
}

func init() {
	for _, from := range slices.Sorted(maps.Keys(model.LegacyScopeAliases)) {
		renamedScopes = append(renamedScopes, struct {
			from string
			to   []string
		}{from, model.LegacyScopeAliases[from]})
	}
}

// rewriteScopeList applies renamedScopes to one comma-separated list, keeping
// order and de-duplicating (two removed scopes can share a replacement, and a
// list can hold both an old scope and its replacement).
func rewriteScopeList(csv string) (string, bool) {
	parts := strings.Split(csv, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	changed := false
	add := func(scope string) {
		if scope == "" || seen[scope] {
			return
		}
		seen[scope] = true
		out = append(out, scope)
	}
	for _, part := range parts {
		scope := strings.TrimSpace(part)
		renamed := false
		for _, r := range renamedScopes {
			if scope != r.from {
				continue
			}
			renamed = true
			changed = true
			for _, replacement := range r.to {
				add(replacement)
			}
			break
		}
		if !renamed {
			add(scope)
		}
	}
	return strings.Join(out, ","), changed
}

// migrateRenamedScopes rewrites stored scope lists holding a removed scope.
// Without it those keys 403 on every request, and the admin panel cannot repair
// them either, because it rejects the stale scope on update. Idempotent.
func migrateRenamedScopes(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	targets := []struct{ table, column string }{
		{"ApiKeys", "scopes"},
		{"ConnectionTokens", "remoteScopes"},
		{"KnownClients", "remoteScopes"},
		{"KeyRequests", "requestedScopes"},
		{"PairingCodes", "remoteScopes"},
		{"PairRequests", "requestedRemoteScopes"},
	}

	for _, target := range targets {
		table := target.table
		if dbType != "sqlite" {
			table = `"` + target.table + `"`
		}
		column := model.Col(dbType, target.column)

		conditions := make([]string, 0, len(renamedScopes))
		args := make([]any, 0, len(renamedScopes))
		for i, r := range renamedScopes {
			// Match a whole element, not a substring: "dnd5e" is a prefix of "dnd5e:read".
			// REPLACE covers a list stored with spaces after the commas.
			conditions = append(conditions, fmt.Sprintf(
				"(',' || REPLACE(%s, ' ', '') || ',') LIKE $%d", column, i+1))
			args = append(args, "%,"+r.from+",%")
		}
		query := fmt.Sprintf(`SELECT id, %s FROM %s WHERE %s`,
			column, table, strings.Join(conditions, " OR "))

		rows, err := sqlDB.QueryContext(ctx, query, args...)
		if err != nil {
			log.Warn().Err(err).Str("table", target.table).Msg("migrateRenamedScopes: failed to read scope lists")
			continue
		}
		type update struct {
			id     int64
			scopes string
		}
		var updates []update
		for rows.Next() {
			var id int64
			var stored sql.NullString
			if err := rows.Scan(&id, &stored); err != nil {
				continue
			}
			if rewritten, changed := rewriteScopeList(stored.String); changed {
				updates = append(updates, update{id: id, scopes: rewritten})
			}
		}
		_ = rows.Close()

		for _, u := range updates {
			if _, err := sqlDB.ExecContext(ctx, fmt.Sprintf(
				`UPDATE %s SET %s = $1 WHERE id = $2`, table, column), u.scopes, u.id); err != nil {
				log.Warn().Err(err).Str("table", target.table).Int64("id", u.id).Msg("migrateRenamedScopes: failed to write the new scope list")
			}
		}
		if len(updates) > 0 {
			log.Info().Str("table", target.table).Int("count", len(updates)).Msg("Rewrote scope lists that held a removed scope")
		}
	}
}

// fixNullScopesInApiKeys repairs rows left by an INSERT column-order bug that
// swapped scopes and scopedClientIds, leaving NULL scopes that sqlx cannot scan.
func fixNullScopesInApiKeys(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	tableName := "ApiKeys"
	scopedClientIdsCol := `"scopedClientIds"`
	if dbType != "sqlite" {
		tableName = `"ApiKeys"`
	}
	query := fmt.Sprintf(
		`UPDATE %s SET scopes = COALESCE(%s, ''), %s = NULL WHERE scopes IS NULL`,
		tableName, scopedClientIdsCol, scopedClientIdsCol)
	result, err := sqlDB.ExecContext(ctx, query)
	if err != nil {
		log.Warn().Err(err).Msg("fixNullScopesInApiKeys: failed")
		return
	}
	if n, _ := result.RowsAffected(); n > 0 {
		log.Info().Int64("count", n).Msg("Fixed NULL scopes in ApiKeys")
	}
}

// backfillEmailVerified grandfathers pre-v3.1 accounts, which hold the
// Sequelize default of false.
func backfillEmailVerified(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	const migrationName = "backfill_email_verified_v3_1"
	smTable := "SchemaMigrations"
	usersTable := "Users"
	if dbType != "sqlite" {
		smTable = `"SchemaMigrations"`
		usersTable = `"Users"`
	}

	var count int
	_ = sqlDB.GetContext(ctx, &count, fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE name = $1`, smTable), migrationName)
	if count > 0 {
		return
	}

	result, err := sqlDB.ExecContext(ctx, fmt.Sprintf(
		`UPDATE %s SET "emailVerified" = 1 WHERE "emailVerified" = 0 OR "emailVerified" IS NULL`, usersTable))
	if dbType != "sqlite" {
		result, err = sqlDB.ExecContext(ctx, fmt.Sprintf(
			`UPDATE %s SET "emailVerified" = TRUE WHERE "emailVerified" IS NOT TRUE`, usersTable))
	}
	if err != nil {
		log.Warn().Err(err).Msg("backfillEmailVerified: failed to update users")
	} else if n, _ := result.RowsAffected(); n > 0 {
		log.Info().Int64("count", n).Msg("Grandfathered pre-v3.1 accounts as email-verified")
	}

	_, _ = sqlDB.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s (name) VALUES ($1)`, smTable), migrationName)
}

// backfillUserAPIKeyHashes gives a fresh hash to Sequelize-era rows whose
// apiKeyHash is NULL, where a migration dropped the plaintext column before the
// hash existed. Without it, WS connection-token validation always fails: the
// user lookup returns an empty identifier. The key itself is random and unknown
// to the user; only apiKeyHash matters, as the per-account id in ClientManager
// and Redis. The dashboard can regenerate a usable key on demand.
func backfillUserAPIKeyHashes(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	const migrationName = "backfill_user_api_key_hashes_v3_1"
	smTable := "SchemaMigrations"
	usersTable := "Users"
	if dbType != "sqlite" {
		smTable = `"SchemaMigrations"`
		usersTable = `"Users"`
	}

	var count int
	_ = sqlDB.GetContext(ctx, &count, fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE name = $1`, smTable), migrationName)
	if count > 0 {
		return
	}

	rows, err := sqlDB.QueryContext(ctx, fmt.Sprintf(`SELECT id FROM %s WHERE "apiKeyHash" IS NULL OR "apiKeyHash" = ''`, usersTable))
	if err != nil {
		log.Warn().Err(err).Msg("backfillUserAPIKeyHashes: failed to query users")
		return
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	_ = rows.Close()

	for _, id := range ids {
		rawKey, err := model.GenerateAPIKey()
		if err != nil {
			log.Warn().Err(err).Int64("userId", id).Msg("backfillUserAPIKeyHashes: failed to generate key")
			continue
		}
		sum := sha256.Sum256([]byte(rawKey))
		hash := hex.EncodeToString(sum[:])
		if _, err := sqlDB.ExecContext(ctx,
			fmt.Sprintf(`UPDATE %s SET "apiKeyHash" = $1, "apiKeyRotationRequired" = TRUE WHERE id = $2`, usersTable),
			hash, id,
		); err != nil {
			log.Warn().Err(err).Int64("userId", id).Msg("backfillUserAPIKeyHashes: failed to update user")
		} else {
			log.Info().Int64("userId", id).Msg("backfillUserAPIKeyHashes: generated apiKeyHash for user")
		}
	}

	if len(ids) > 0 {
		log.Info().Int("count", len(ids)).Msg("backfillUserAPIKeyHashes: populated missing apiKeyHash values")
	}
	_, _ = sqlDB.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s (name) VALUES ($1)`, smTable), migrationName)
}

// purgeUnknownWorldRows deletes KnownClients rows with a NULL worldId (v2.x
// orphans). It once also made a UNIQUE(userId, worldId) index, since retired and
// dropped by the alter migrations. The marker name stays for idempotency.
func purgeUnknownWorldRows(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	const migrationName = "add_world_id_unique_constraint_v3"
	smTable := "SchemaMigrations"
	kcTable := "KnownClients"
	if dbType != "sqlite" {
		smTable = `"SchemaMigrations"`
		kcTable = `"KnownClients"`
	}

	var count int
	_ = sqlDB.GetContext(ctx, &count, fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE name = $1`, smTable), migrationName)
	if count > 0 {
		return
	}

	result, err := sqlDB.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s WHERE "worldId" IS NULL`, kcTable))
	if err != nil {
		log.Warn().Err(err).Msg("purgeUnknownWorldRows: failed to delete NULL worldId rows")
	} else if n, _ := result.RowsAffected(); n > 0 {
		log.Info().Int64("count", n).Msg("Deleted unknown-world KnownClients rows (v3.0 migration)")
	}

	_, _ = sqlDB.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s (name) VALUES ($1)`, smTable), migrationName)
	log.Info().Msg("purgeUnknownWorldRows migration applied")
}

// forceRotationIfNeeded sets apiKeyRotationRequired=1 for every existing user,
// once, tracked by a metadata row.
func forceRotationIfNeeded(ctx context.Context, sqlDB *sqlx.DB, dbType string) {
	if dbType == "sqlite" {
		_, _ = sqlDB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS SchemaMigrations (
			name TEXT PRIMARY KEY,
			"appliedAt" TEXT DEFAULT (datetime('now'))
		)`)
	} else {
		_, _ = sqlDB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS "SchemaMigrations" (
			name VARCHAR(255) PRIMARY KEY,
			"appliedAt" TIMESTAMPTZ DEFAULT NOW()
		)`)
	}

	var count int
	var tableName string
	if dbType == "sqlite" {
		tableName = "SchemaMigrations"
	} else {
		tableName = `"SchemaMigrations"`
	}
	_ = sqlDB.GetContext(ctx, &count, fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE name = $1`, tableName), "force_master_key_rotation_2026")
	if count > 0 {
		return // Already applied
	}

	var usersTable string
	if dbType == "sqlite" {
		usersTable = "Users"
	} else {
		usersTable = `"Users"`
	}
	result, err := sqlDB.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET "apiKeyRotationRequired" = TRUE`, usersTable))
	if err != nil {
		log.Warn().Err(err).Msg("Failed to apply force_master_key_rotation migration (this is OK on first install)")
		// A fresh install lacks the column; marking it applied stops a retry loop.
	} else {
		affected, _ := result.RowsAffected()
		log.Info().Int64("usersAffected", affected).Msg("Force master key rotation applied to existing users")
	}

	_, _ = sqlDB.ExecContext(ctx, fmt.Sprintf(`INSERT INTO %s (name) VALUES ($1)`, tableName), "force_master_key_rotation_2026")
}

func (db *DB) migratePostgres(ctx context.Context) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS "Users" (
			id SERIAL PRIMARY KEY,
			email VARCHAR(255) NOT NULL UNIQUE,
			password VARCHAR(255) NOT NULL,
			"apiKeyHash" VARCHAR(64) NOT NULL UNIQUE,
			"requestsThisMonth" INTEGER DEFAULT 0,
			"requestsToday" INTEGER DEFAULT 0,
			"lastRequestDate" DATE,
			"stripeCustomerId" VARCHAR(255),
			"subscriptionStatus" VARCHAR(50) DEFAULT 'free',
			"subscriptionId" VARCHAR(255),
			"subscriptionEndsAt" TIMESTAMPTZ,
			"maxHeadlessSessions" INTEGER,
			role VARCHAR(20) DEFAULT 'user',
			disabled BOOLEAN DEFAULT FALSE,
			"lastUsedAt" TIMESTAMPTZ,
			"createdAt" TIMESTAMPTZ DEFAULT NOW(),
			"updatedAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "PasswordResetTokens" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			token_hash VARCHAR(255) NOT NULL UNIQUE,
			expires_at TIMESTAMPTZ NOT NULL,
			used BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "ApiKeys" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			key VARCHAR(64) NOT NULL UNIQUE,
			"keyPrefix" TEXT DEFAULT '',
			name VARCHAR(255) NOT NULL,
			scoped_client_id VARCHAR(255),
			scoped_user_id VARCHAR(255),
			monthly_limit INTEGER,
			requests_this_month INTEGER DEFAULT 0,
			last_reset_date DATE,
			expires_at TIMESTAMPTZ,
			enabled BOOLEAN DEFAULT TRUE,
			"lastUsedAt" TIMESTAMPTZ,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "ConnectionTokens" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			token_hash VARCHAR(255) NOT NULL UNIQUE,
			name VARCHAR(255) DEFAULT '',
			allowed_ips TEXT DEFAULT '',
			"allowedTargetClients" TEXT DEFAULT '',
			"remoteScopes" TEXT DEFAULT '',
			"remoteRequestsPerHour" INTEGER DEFAULT 0,
			source VARCHAR(20) DEFAULT 'dashboard',
			"lastUsedAt" TIMESTAMPTZ,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "PairingCodes" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			code VARCHAR(32) NOT NULL UNIQUE,
			"clientId" VARCHAR(255),
			"allowedTargetClients" TEXT DEFAULT '',
			"remoteScopes" TEXT DEFAULT '',
			"remoteRequestsPerHour" INTEGER DEFAULT 0,
			expires_at TIMESTAMPTZ NOT NULL,
			used BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "ConnectionLogs" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			client_id VARCHAR(255) NOT NULL,
			"tokenName" VARCHAR(255),
			ip_address VARCHAR(255),
			user_agent TEXT,
			world_id VARCHAR(255),
			world_title VARCHAR(255),
			system_id VARCHAR(255),
			foundry_version VARCHAR(50),
			metadata_match BOOLEAN DEFAULT TRUE,
			flagged BOOLEAN DEFAULT FALSE,
			flag_reason TEXT,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "Credentials" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			name VARCHAR(255) NOT NULL,
			foundry_url TEXT NOT NULL,
			foundry_username VARCHAR(255) NOT NULL,
			encrypted_foundry_password TEXT NOT NULL,
			password_iv VARCHAR(255) NOT NULL,
			password_auth_tag VARCHAR(255) NOT NULL,
			world TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "KnownClients" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			client_id VARCHAR(255) NOT NULL,
			world_id VARCHAR(255),
			world_title VARCHAR(255),
			system_id VARCHAR(255),
			system_title VARCHAR(255),
			system_version VARCHAR(50),
			foundry_version VARCHAR(50),
			custom_name VARCHAR(255),
			last_seen_at TIMESTAMPTZ,
			is_online BOOLEAN DEFAULT FALSE,
			"autoStartOnRemoteRequest" BOOLEAN DEFAULT FALSE,
			"credentialId" INTEGER,
			"allowedTargetClients" TEXT DEFAULT '',
			"remoteScopes" TEXT DEFAULT '',
			"remoteRequestsPerHour" INTEGER DEFAULT 0,
			"serverFingerprint" TEXT,
			"publicUrl" TEXT DEFAULT '',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW(),
			UNIQUE(user_id, client_id)
		)`,
		`CREATE TABLE IF NOT EXISTS "KeyRequests" (
			id SERIAL PRIMARY KEY,
			code VARCHAR(255) NOT NULL UNIQUE,
			app_name VARCHAR(255) NOT NULL,
			app_description TEXT DEFAULT '',
			app_url TEXT DEFAULT '',
			requested_scopes TEXT NOT NULL,
			requested_client_ids TEXT DEFAULT '',
			callback_url TEXT,
			suggested_monthly_limit INTEGER,
			suggested_expiry VARCHAR(255),
			status VARCHAR(50) DEFAULT 'pending',
			approved_key_id INTEGER,
			approved_by_id INTEGER,
			exchange_code VARCHAR(255),
			"encryptedApiKey" TEXT,
			"encryptedApiKeyIv" TEXT,
			"encryptedApiKeyTag" TEXT,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "PairRequests" (
			id SERIAL PRIMARY KEY,
			code VARCHAR(255) NOT NULL UNIQUE,
			"clientId" VARCHAR(255) NOT NULL DEFAULT '',
			world_id VARCHAR(255) NOT NULL,
			world_title VARCHAR(255) NOT NULL DEFAULT '',
			system_id VARCHAR(255) NOT NULL DEFAULT '',
			system_title VARCHAR(255) NOT NULL DEFAULT '',
			system_version VARCHAR(255) NOT NULL DEFAULT '',
			foundry_version VARCHAR(255) NOT NULL DEFAULT '',
			requested_remote_scopes TEXT,
			requested_target_clients TEXT,
			upgrade_only BOOLEAN DEFAULT FALSE,
			status VARCHAR(50) DEFAULT 'pending',
			pairing_code VARCHAR(255),
			user_id INTEGER,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "NotificationSettings" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL UNIQUE,
			notify_on_connect BOOLEAN DEFAULT TRUE,
			discord_webhook_url TEXT,
			notify_email VARCHAR(255),
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "AdminAuditLogs" (
			id SERIAL PRIMARY KEY,
			"adminUserId" INTEGER NOT NULL,
			action VARCHAR(100) NOT NULL,
			"targetType" VARCHAR(50) NOT NULL,
			"targetId" VARCHAR(255),
			details TEXT,
			"ipAddress" VARCHAR(64),
			"createdAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_admin_audit_created ON "AdminAuditLogs"("createdAt")`,
		`CREATE INDEX IF NOT EXISTS idx_admin_audit_action ON "AdminAuditLogs"(action)`,
		`CREATE INDEX IF NOT EXISTS idx_admin_audit_admin_user ON "AdminAuditLogs"("adminUserId")`,
		`CREATE TABLE IF NOT EXISTS "JWTDenylist" (
			id SERIAL PRIMARY KEY,
			"tokenJti" VARCHAR(255) NOT NULL UNIQUE,
			"expiresAt" TIMESTAMPTZ NOT NULL,
			"createdAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_jwt_denylist_jti ON "JWTDenylist"("tokenJti")`,
		`CREATE INDEX IF NOT EXISTS idx_jwt_denylist_expires ON "JWTDenylist"("expiresAt")`,
		`CREATE TABLE IF NOT EXISTS "AlertSubscriptions" (
			id SERIAL PRIMARY KEY,
			"alertType" VARCHAR(64) NOT NULL,
			channel VARCHAR(32) NOT NULL,
			destination TEXT NOT NULL,
			enabled BOOLEAN DEFAULT TRUE,
			"createdAt" TIMESTAMPTZ DEFAULT NOW(),
			"updatedAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "AlertConfig" (
			id INTEGER PRIMARY KEY DEFAULT 1,
			"discordWebhookUrl" TEXT DEFAULT '',
			"emailDestination" TEXT DEFAULT '',
			"updatedAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "Sessions" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			token_hash VARCHAR(64) NOT NULL UNIQUE,
			user_agent TEXT,
			ip_address VARCHAR(64),
			expires_at TIMESTAMPTZ NOT NULL,
			last_used_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "RemoteRequestLogs" (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL,
			source_client_id VARCHAR(255) NOT NULL,
			source_token_id INTEGER NOT NULL,
			target_client_id VARCHAR(255) NOT NULL,
			action VARCHAR(64) NOT NULL,
			success BOOLEAN NOT NULL,
			error_message TEXT,
			source_ip VARCHAR(64),
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS "KnownUsers" (
			id SERIAL PRIMARY KEY,
			"knownClientId" INTEGER NOT NULL,
			"userId" VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			role INTEGER NOT NULL DEFAULT 1,
			"createdAt" TIMESTAMPTZ DEFAULT NOW(),
			"updatedAt" TIMESTAMPTZ DEFAULT NOW(),
			UNIQUE("knownClientId", "userId"),
			FOREIGN KEY("knownClientId") REFERENCES "KnownClients"(id) ON DELETE CASCADE
		)`,
		// See the SQLite migration above for the secret-encryption rationale.
		`CREATE TABLE IF NOT EXISTS "Webhooks" (
			id SERIAL PRIMARY KEY,
			"userId" INTEGER NOT NULL,
			"apiKeyId" INTEGER,
			"scopedClientIds" TEXT NOT NULL DEFAULT '',
			url TEXT NOT NULL,
			events TEXT NOT NULL,
			label TEXT NOT NULL DEFAULT '',
			secret TEXT NOT NULL,
			"secretIv" TEXT NOT NULL DEFAULT '',
			"secretTag" TEXT NOT NULL DEFAULT '',
			enabled BOOLEAN NOT NULL DEFAULT TRUE,
			"consecutiveFailures" INTEGER NOT NULL DEFAULT 0,
			"lastStatus" INTEGER,
			"lastError" TEXT,
			"lastDeliveryAt" TIMESTAMPTZ,
			"createdAt" TIMESTAMPTZ DEFAULT NOW(),
			"updatedAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_webhooks_user ON "Webhooks"("userId")`,
		`CREATE TABLE IF NOT EXISTS "ApiAuditLogs" (
			id SERIAL PRIMARY KEY,
			"userId" INTEGER NOT NULL,
			"keyId" INTEGER,
			"keyPrefix" TEXT NOT NULL DEFAULT '',
			"clientId" TEXT,
			method TEXT NOT NULL,
			path TEXT NOT NULL,
			action TEXT,
			status INTEGER NOT NULL,
			"latencyMs" BIGINT NOT NULL DEFAULT 0,
			"createdAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_api_audit_user ON "ApiAuditLogs"("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_api_audit_created ON "ApiAuditLogs"("createdAt")`,
	}

	for _, m := range migrations {
		if _, err := db.sqlDB.ExecContext(ctx, m); err != nil {
			return fmt.Errorf("postgres migration: %w", err)
		}
	}

	alterMigrations := []string{
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS "maxHeadlessSessions" INTEGER`,
		`ALTER TABLE "ApiKeys" ADD COLUMN IF NOT EXISTS scopes TEXT DEFAULT ''`,
		`ALTER TABLE "ApiKeys" ADD COLUMN IF NOT EXISTS "scopedClientIds" TEXT DEFAULT ''`,
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS "emailVerified" BOOLEAN DEFAULT TRUE`,
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS "verificationTokenHash" VARCHAR(255)`,
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS "verificationTokenExpiresAt" TIMESTAMPTZ`,
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS role VARCHAR(20) DEFAULT 'user'`,
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS disabled BOOLEAN DEFAULT FALSE`,
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS "apiKeyRotationRequired" BOOLEAN DEFAULT FALSE`,
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS "apiKeyHash" VARCHAR(64)`,
		// See the SQLite migration above for the rationale.
		`ALTER TABLE "Users" DROP COLUMN IF EXISTS "apiKey"`,
		`ALTER TABLE "Users" DROP COLUMN IF EXISTS api_key`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_api_key_hash ON "Users"("apiKeyHash") WHERE "apiKeyHash" IS NOT NULL`,
		// Connection token permissions for cross-world tunneling
		`ALTER TABLE "ConnectionTokens" ADD COLUMN IF NOT EXISTS "allowedTargetClients" TEXT DEFAULT ''`,
		`ALTER TABLE "ConnectionTokens" ADD COLUMN IF NOT EXISTS "remoteScopes" TEXT DEFAULT ''`,
		`ALTER TABLE "ConnectionTokens" ADD COLUMN IF NOT EXISTS "remoteRequestsPerHour" INTEGER DEFAULT 0`,
		`ALTER TABLE "ConnectionTokens" ADD COLUMN IF NOT EXISTS source VARCHAR(20) DEFAULT 'dashboard'`,
		`ALTER TABLE "ConnectionTokens" ADD COLUMN IF NOT EXISTS "clientId" VARCHAR(255) DEFAULT ''`,
		`ALTER TABLE "ConnectionTokens" ADD COLUMN IF NOT EXISTS "lastUsedAt" TIMESTAMPTZ`,
		// Pairing code can be bound to an existing clientId for "add browser" flows
		`ALTER TABLE "PairingCodes" ADD COLUMN IF NOT EXISTS "clientId" VARCHAR(255)`,
		`ALTER TABLE "PairingCodes" ADD COLUMN IF NOT EXISTS "allowedTargetClients" TEXT DEFAULT ''`,
		`ALTER TABLE "PairingCodes" ADD COLUMN IF NOT EXISTS "remoteScopes" TEXT DEFAULT ''`,
		`ALTER TABLE "PairingCodes" ADD COLUMN IF NOT EXISTS "remoteRequestsPerHour" INTEGER DEFAULT 0`,
		// KnownClients can opt-in to auto-start headless on incoming remote-request
		`ALTER TABLE "KnownClients" ADD COLUMN IF NOT EXISTS "autoStartOnRemoteRequest" BOOLEAN DEFAULT FALSE`,
		`ALTER TABLE "KnownClients" ADD COLUMN IF NOT EXISTS "credentialId" INTEGER`,
		// Cross-world tunneling settings moved to per-world (KnownClient)
		`ALTER TABLE "KnownClients" ADD COLUMN IF NOT EXISTS "allowedTargetClients" TEXT DEFAULT ''`,
		`ALTER TABLE "KnownClients" ADD COLUMN IF NOT EXISTS "remoteScopes" TEXT DEFAULT ''`,
		`ALTER TABLE "KnownClients" ADD COLUMN IF NOT EXISTS "remoteRequestsPerHour" INTEGER DEFAULT 0`,
		// Browser name = name of the connection token that authenticated.
		`ALTER TABLE "ConnectionLogs" ADD COLUMN IF NOT EXISTS "tokenName" VARCHAR(255)`,
		// Extended notification toggles
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "notifyOnDisconnect" BOOLEAN DEFAULT TRUE`,
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "notifyOnMetadataMismatch" BOOLEAN DEFAULT TRUE`,
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "notifyOnSettingsChange" BOOLEAN DEFAULT TRUE`,
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "notifyOnExecuteJs" BOOLEAN DEFAULT TRUE`,
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "notifyOnMacroExecute" BOOLEAN DEFAULT FALSE`,
		`CREATE TABLE IF NOT EXISTS "ApiKeyNotificationSettings" (
			id SERIAL PRIMARY KEY,
			"apiKeyId" INTEGER NOT NULL UNIQUE,
			"discordWebhookUrl" TEXT,
			"notifyEmail" TEXT,
			"notifyOnExecuteJs" BOOLEAN DEFAULT FALSE,
			"notifyOnMacroExecute" BOOLEAN DEFAULT FALSE,
			"notifyOnRateLimit" BOOLEAN DEFAULT FALSE,
			"notifyOnError" BOOLEAN DEFAULT FALSE,
			"createdAt" TIMESTAMPTZ DEFAULT NOW(),
			"updatedAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		// Dashboard session tokens: the bearer credential of a dashboard login.
		`CREATE TABLE IF NOT EXISTS "Sessions" (
			id SERIAL PRIMARY KEY,
			"userId" INTEGER NOT NULL,
			"tokenHash" VARCHAR(64) NOT NULL UNIQUE,
			"userAgent" TEXT,
			"ipAddress" VARCHAR(64),
			"expiresAt" TIMESTAMPTZ NOT NULL,
			"lastUsedAt" TIMESTAMPTZ,
			"createdAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_token_hash ON "Sessions"("tokenHash")`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON "Sessions"("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_expires ON "Sessions"("expiresAt")`,
		// Audit trail for cross-world remote-request operations
		`CREATE TABLE IF NOT EXISTS "RemoteRequestLogs" (
			id SERIAL PRIMARY KEY,
			"userId" INTEGER NOT NULL,
			"sourceClientId" VARCHAR(255) NOT NULL,
			"sourceTokenId" INTEGER NOT NULL,
			"targetClientId" VARCHAR(255) NOT NULL,
			action VARCHAR(64) NOT NULL,
			success BOOLEAN NOT NULL,
			"errorMessage" TEXT,
			"sourceIp" VARCHAR(64),
			"createdAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_remote_req_user ON "RemoteRequestLogs"("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_remote_req_created ON "RemoteRequestLogs"("createdAt")`,
		// Hash the scoped API keys.
		`ALTER TABLE "ApiKeys" ADD COLUMN IF NOT EXISTS "keyHash" VARCHAR(64)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_api_keys_key_hash ON "ApiKeys"("keyHash") WHERE "keyHash" IS NOT NULL`,
		// v3.0: extended notification settings
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "notifyOnNewClientConnect" BOOLEAN DEFAULT TRUE`,
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "notificationDebounceWindowSecs" INTEGER DEFAULT 0`,
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "remoteRequestBatchWindowSecs" INTEGER DEFAULT 300`,
		`CREATE TABLE IF NOT EXISTS "KnownClientNotificationSettings" (
			id SERIAL PRIMARY KEY,
			"knownClientId" INTEGER NOT NULL UNIQUE,
			"userId" INTEGER NOT NULL,
			"discordWebhookUrl" TEXT,
			"notifyEmail" TEXT,
			"notifyOnConnect" BOOLEAN NOT NULL DEFAULT FALSE,
			"notifyOnDisconnect" BOOLEAN NOT NULL DEFAULT FALSE,
			"notifyOnExecuteJs" BOOLEAN NOT NULL DEFAULT FALSE,
			"notifyOnMacroExecute" BOOLEAN NOT NULL DEFAULT FALSE,
			"createdAt" TIMESTAMPTZ DEFAULT NOW(),
			"updatedAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		// Module event log (execute-js, macro-execute, settings-change persistence)
		`CREATE TABLE IF NOT EXISTS "ModuleEventLogs" (
			id SERIAL PRIMARY KEY,
			"userId" INTEGER NOT NULL,
			"clientId" VARCHAR(255) NOT NULL,
			"worldTitle" VARCHAR(255) NOT NULL DEFAULT '',
			"eventType" VARCHAR(64) NOT NULL,
			actor VARCHAR(255) NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			"createdAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_module_event_user ON "ModuleEventLogs"("userId")`,
		`CREATE INDEX IF NOT EXISTS idx_module_event_created ON "ModuleEventLogs"("createdAt")`,
		// Cumulative metrics snapshot (single-row, persists endpoint/user tallies across restarts)
		`CREATE TABLE IF NOT EXISTS "MetricsSnapshots" (
			id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
			"byEndpoint"  TEXT NOT NULL DEFAULT '{}',
			"byUser"      TEXT NOT NULL DEFAULT '{}',
			"errorsTotal" INTEGER NOT NULL DEFAULT 0,
			"savedAt"     TIMESTAMPTZ DEFAULT NOW()
		)`,
		// State that every instance shares and that a backup must carry, one row
		// for each key. Refer to relay_state.go.
		`CREATE TABLE IF NOT EXISTS "RelayState" (
			"key"       TEXT PRIMARY KEY,
			"value"     TEXT NOT NULL,
			"updatedAt" TIMESTAMPTZ DEFAULT NOW()
		)`,
		// Log cross-world request toggle
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "logCrossWorldRequests" BOOLEAN NOT NULL DEFAULT TRUE`,
		// Toggle for the cross-world request notification. It is opt-out, and the default is on
		`ALTER TABLE "NotificationSettings" ADD COLUMN IF NOT EXISTS "notifyOnCrossWorldRequests" BOOLEAN NOT NULL DEFAULT TRUE`,
		// Drop credential columns from ApiKeys: credentials moved to KnownClients
		`ALTER TABLE "ApiKeys" DROP COLUMN IF EXISTS "foundryUrl"`,
		`ALTER TABLE "ApiKeys" DROP COLUMN IF EXISTS "foundryUsername"`,
		`ALTER TABLE "ApiKeys" DROP COLUMN IF EXISTS "encryptedFoundryPassword"`,
		`ALTER TABLE "ApiKeys" DROP COLUMN IF EXISTS "passwordIv"`,
		`ALTER TABLE "ApiKeys" DROP COLUMN IF EXISTS "passwordAuthTag"`,
		`ALTER TABLE "ApiKeys" DROP COLUMN IF EXISTS "credentialId"`,
		// Per-client user scoping: JSON map of clientId → userId
		`ALTER TABLE "ApiKeys" ADD COLUMN IF NOT EXISTS "scopedUserIds" TEXT`,
		// Server fingerprint: stable per-server identity for re-pair matching.
		`ALTER TABLE "KnownClients" ADD COLUMN IF NOT EXISTS "serverFingerprint" TEXT`,
		// Public URL: browser Origin header captured at WebSocket connect time.
		`ALTER TABLE "KnownClients" ADD COLUMN IF NOT EXISTS "publicUrl" TEXT DEFAULT ''`,
		// Optional default world for headless auto-start.
		`ALTER TABLE "Credentials" ADD COLUMN IF NOT EXISTS world TEXT NOT NULL DEFAULT ''`,
		// An earlier build added this with no default; NULLs cannot scan into the
		// non-nullable Go string.
		`UPDATE "Credentials" SET world = '' WHERE world IS NULL`,
		// CREATE TABLE covers fresh installs only; without this ALTER an existing
		// database returns 500.
		`ALTER TABLE "PairRequests" ADD COLUMN IF NOT EXISTS "clientId" VARCHAR(255) NOT NULL DEFAULT ''`,
		// Two Foundry servers may share a worldId under one account, so the v3.0
		// UNIQUE(userId, worldId) index becomes a plain index.
		`DROP INDEX IF EXISTS idx_kc_user_world`,
		`CREATE INDEX IF NOT EXISTS idx_kc_user_world_lookup ON "KnownClients"("userId", "worldId")`,
		// Orphans from migrations that added camelCase duplicates before the rename
		// could run. IF EXISTS makes the re-run a no-op.
		`ALTER TABLE "Users" DROP COLUMN IF EXISTS api_key_hash`,
		`ALTER TABLE "Users" DROP COLUMN IF EXISTS max_headless_sessions`,
		`ALTER TABLE "ConnectionTokens" DROP COLUMN IF EXISTS allowed_target_clients`,
		`ALTER TABLE "ConnectionTokens" DROP COLUMN IF EXISTS remote_scopes`,
		`ALTER TABLE "ConnectionTokens" DROP COLUMN IF EXISTS remote_requests_per_hour`,
		`ALTER TABLE "ConnectionTokens" DROP COLUMN IF EXISTS last_used_at`,
		`ALTER TABLE "ConnectionLogs" DROP COLUMN IF EXISTS token_name`,
		`ALTER TABLE "KnownClients" DROP COLUMN IF EXISTS auto_start_on_remote_request`,
		`ALTER TABLE "KnownClients" DROP COLUMN IF EXISTS credential_id`,
		`ALTER TABLE "KnownClients" DROP COLUMN IF EXISTS allowed_target_clients`,
		`ALTER TABLE "KnownClients" DROP COLUMN IF EXISTS remote_scopes`,
		`ALTER TABLE "KnownClients" DROP COLUMN IF EXISTS remote_requests_per_hour`,
		`ALTER TABLE "PairingCodes" DROP COLUMN IF EXISTS client_id`,
		`ALTER TABLE "PairingCodes" DROP COLUMN IF EXISTS allowed_target_clients`,
		`ALTER TABLE "PairingCodes" DROP COLUMN IF EXISTS remote_scopes`,
		// Optional per-key endpoint allowlist/denylist (comma-separated path
		// patterns, where a trailing '*' is a prefix match). Empty or NULL means no restriction.
		`ALTER TABLE "ApiKeys" ADD COLUMN IF NOT EXISTS "endpointAllowlist" TEXT`,
		`ALTER TABLE "ApiKeys" ADD COLUMN IF NOT EXISTS "endpointDenylist" TEXT`,
		// Last-used timestamps for the account (Users) and scoped keys (ApiKeys).
		`ALTER TABLE "Users" ADD COLUMN IF NOT EXISTS "lastUsedAt" TIMESTAMPTZ`,
		`ALTER TABLE "ApiKeys" ADD COLUMN IF NOT EXISTS "lastUsedAt" TIMESTAMPTZ`,
		// New rows store no plaintext key, so display needs its own prefix column.
		`ALTER TABLE "ApiKeys" ADD COLUMN IF NOT EXISTS "keyPrefix" TEXT DEFAULT ''`,
		// Encrypted one-time copy of an approved key for the device flow.
		`ALTER TABLE "KeyRequests" ADD COLUMN IF NOT EXISTS "encryptedApiKey" TEXT`,
		`ALTER TABLE "KeyRequests" ADD COLUMN IF NOT EXISTS "encryptedApiKeyIv" TEXT`,
		`ALTER TABLE "KeyRequests" ADD COLUMN IF NOT EXISTS "encryptedApiKeyTag" TEXT`,
		// Legacy rows keep a plaintext secret with an empty secretIv; readers accept both.
		`ALTER TABLE "Webhooks" ADD COLUMN IF NOT EXISTS "scopedClientIds" TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE "Webhooks" ADD COLUMN IF NOT EXISTS "secretIv" TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE "Webhooks" ADD COLUMN IF NOT EXISTS "secretTag" TEXT NOT NULL DEFAULT ''`,
		// A webhook with no creating key came from a master key, and no key can
		// manage it now. It runs on every start. The WHERE clause makes it a no-op
		// after the first.
		`UPDATE "Webhooks" SET enabled = FALSE WHERE "apiKeyId" IS NULL AND enabled = TRUE`,
		// The automation rules feature is gone.
		`DROP INDEX IF EXISTS idx_automation_rules_user`,
		`DROP TABLE IF EXISTS "AutomationRules"`,
	}
	for _, m := range alterMigrations {
		_, _ = db.sqlDB.ExecContext(ctx, m) // Idempotent: errors expected if column already exists
	}

	forceRotationIfNeeded(ctx, db.sqlDB, "postgres")

	// Rename snake_case columns to the Sequelize camelCase convention. Re-runnable.
	renames := []struct{ table, from, to string }{
		// ApiKeys table
		{"ApiKeys", "user_id", "userId"},
		{"ApiKeys", "scoped_client_id", "scopedClientId"},
		{"ApiKeys", "scoped_user_id", "scopedUserId"},
		{"ApiKeys", "daily_limit", "dailyLimit"},
		{"ApiKeys", "requests_today", "requestsToday"},
		{"ApiKeys", "last_request_date", "lastRequestDate"},
		{"ApiKeys", "dailyLimit", "monthlyLimit"},
		{"ApiKeys", "requestsToday", "requestsThisMonth"},
		{"ApiKeys", "lastRequestDate", "lastResetDate"},
		{"ApiKeys", "monthly_limit", "monthlyLimit"},
		{"ApiKeys", "requests_this_month", "requestsThisMonth"},
		{"ApiKeys", "last_reset_date", "lastResetDate"},
		{"ApiKeys", "expires_at", "expiresAt"},
		{"ApiKeys", "created_at", "createdAt"},
		{"ApiKeys", "updated_at", "updatedAt"},
		// PasswordResetTokens table
		{"PasswordResetTokens", "user_id", "userId"},
		{"PasswordResetTokens", "token_hash", "tokenHash"},
		{"PasswordResetTokens", "expires_at", "expiresAt"},
		{"PasswordResetTokens", "created_at", "createdAt"},
		{"PasswordResetTokens", "updated_at", "updatedAt"},
		// ConnectionTokens table
		{"ConnectionTokens", "user_id", "userId"},
		{"ConnectionTokens", "token_hash", "tokenHash"},
		{"ConnectionTokens", "allowed_ips", "allowedIps"},
		{"ConnectionTokens", "allowed_target_clients", "allowedTargetClients"},
		{"ConnectionTokens", "remote_scopes", "remoteScopes"},
		{"ConnectionTokens", "last_used_at", "lastUsedAt"},
		{"ConnectionTokens", "created_at", "createdAt"},
		{"ConnectionTokens", "updated_at", "updatedAt"},
		// PairingCodes table
		{"PairingCodes", "user_id", "userId"},
		{"PairingCodes", "client_id", "clientId"},
		{"PairingCodes", "allowed_target_clients", "allowedTargetClients"},
		{"PairingCodes", "remote_scopes", "remoteScopes"},
		{"PairingCodes", "expires_at", "expiresAt"},
		{"PairingCodes", "created_at", "createdAt"},
		// ConnectionLogs table
		{"ConnectionLogs", "user_id", "userId"},
		{"ConnectionLogs", "client_id", "clientId"},
		{"ConnectionLogs", "ip_address", "ipAddress"},
		{"ConnectionLogs", "user_agent", "userAgent"},
		{"ConnectionLogs", "world_id", "worldId"},
		{"ConnectionLogs", "world_title", "worldTitle"},
		{"ConnectionLogs", "system_id", "systemId"},
		{"ConnectionLogs", "foundry_version", "foundryVersion"},
		{"ConnectionLogs", "metadata_match", "metadataMatch"},
		{"ConnectionLogs", "flag_reason", "flagReason"},
		{"ConnectionLogs", "created_at", "createdAt"},
		// Credentials table
		{"Credentials", "user_id", "userId"},
		{"Credentials", "foundry_url", "foundryUrl"},
		{"Credentials", "foundry_username", "foundryUsername"},
		{"Credentials", "encrypted_foundry_password", "encryptedFoundryPassword"},
		{"Credentials", "password_iv", "passwordIv"},
		{"Credentials", "password_auth_tag", "passwordAuthTag"},
		{"Credentials", "created_at", "createdAt"},
		{"Credentials", "updated_at", "updatedAt"},
		// KnownClients table
		{"KnownClients", "user_id", "userId"},
		{"KnownClients", "client_id", "clientId"},
		{"KnownClients", "world_id", "worldId"},
		{"KnownClients", "world_title", "worldTitle"},
		{"KnownClients", "system_id", "systemId"},
		{"KnownClients", "system_title", "systemTitle"},
		{"KnownClients", "system_version", "systemVersion"},
		{"KnownClients", "foundry_version", "foundryVersion"},
		{"KnownClients", "custom_name", "customName"},
		{"KnownClients", "last_seen_at", "lastSeenAt"},
		{"KnownClients", "is_online", "isOnline"},
		{"KnownClients", "auto_start_on_remote_request", "autoStartOnRemoteRequest"},
		{"KnownClients", "credential_id", "credentialId"},
		{"KnownClients", "created_at", "createdAt"},
		{"KnownClients", "updated_at", "updatedAt"},
		// Users table: rename all snake_case columns created by the initial migration
		{"Users", "api_key_hash", "apiKeyHash"},
		{"Users", "requests_this_month", "requestsThisMonth"},
		{"Users", "requests_today", "requestsToday"},
		{"Users", "last_request_date", "lastRequestDate"},
		{"Users", "stripe_customer_id", "stripeCustomerId"},
		{"Users", "subscription_status", "subscriptionStatus"},
		{"Users", "subscription_id", "subscriptionId"},
		{"Users", "subscription_ends_at", "subscriptionEndsAt"},
		{"Users", "max_headless_sessions", "maxHeadlessSessions"},
		{"Users", "created_at", "createdAt"},
		{"Users", "updated_at", "updatedAt"},
		// Sessions table (Postgres might create with snake_case if Sequelize ever touches it)
		{"Sessions", "user_id", "userId"},
		{"Sessions", "token_hash", "tokenHash"},
		{"Sessions", "user_agent", "userAgent"},
		{"Sessions", "ip_address", "ipAddress"},
		{"Sessions", "expires_at", "expiresAt"},
		{"Sessions", "last_used_at", "lastUsedAt"},
		{"Sessions", "created_at", "createdAt"},
		// RemoteRequestLogs table
		{"RemoteRequestLogs", "user_id", "userId"},
		{"RemoteRequestLogs", "source_client_id", "sourceClientId"},
		{"RemoteRequestLogs", "source_token_id", "sourceTokenId"},
		{"RemoteRequestLogs", "target_client_id", "targetClientId"},
		{"RemoteRequestLogs", "error_message", "errorMessage"},
		{"RemoteRequestLogs", "source_ip", "sourceIp"},
		{"RemoteRequestLogs", "created_at", "createdAt"},
		// PairRequests table
		{"PairRequests", "client_id", "clientId"},
		{"PairRequests", "world_id", "worldId"},
		{"PairRequests", "world_title", "worldTitle"},
		{"PairRequests", "system_id", "systemId"},
		{"PairRequests", "system_title", "systemTitle"},
		{"PairRequests", "system_version", "systemVersion"},
		{"PairRequests", "foundry_version", "foundryVersion"},
		{"PairRequests", "requested_remote_scopes", "requestedRemoteScopes"},
		{"PairRequests", "requested_target_clients", "requestedTargetClients"},
		{"PairRequests", "upgrade_only", "upgradeOnly"},
		{"PairRequests", "pairing_code", "pairingCode"},
		{"PairRequests", "user_id", "userId"},
		{"PairRequests", "expires_at", "expiresAt"},
		{"PairRequests", "created_at", "createdAt"},
		// KeyRequests table
		{"KeyRequests", "app_name", "appName"},
		{"KeyRequests", "app_description", "appDescription"},
		{"KeyRequests", "app_url", "appUrl"},
		{"KeyRequests", "requested_scopes", "requestedScopes"},
		{"KeyRequests", "requested_client_ids", "requestedClientIds"},
		{"KeyRequests", "callback_url", "callbackUrl"},
		{"KeyRequests", "suggested_daily_limit", "suggestedDailyLimit"},
		{"KeyRequests", "suggestedDailyLimit", "suggestedMonthlyLimit"},
		{"KeyRequests", "suggested_monthly_limit", "suggestedMonthlyLimit"},
		{"KeyRequests", "suggested_expiry", "suggestedExpiry"},
		{"KeyRequests", "approved_key_id", "approvedKeyId"},
		{"KeyRequests", "approved_by_id", "approvedById"},
		{"KeyRequests", "exchange_code", "exchangeCode"},
		{"KeyRequests", "expires_at", "expiresAt"},
		{"KeyRequests", "created_at", "createdAt"},
		{"KeyRequests", "updated_at", "updatedAt"},
		// NotificationSettings table
		{"NotificationSettings", "user_id", "userId"},
		{"NotificationSettings", "notify_on_connect", "notifyOnConnect"},
		{"NotificationSettings", "discord_webhook_url", "discordWebhookUrl"},
		{"NotificationSettings", "notify_email", "notifyEmail"},
		{"NotificationSettings", "created_at", "createdAt"},
		{"NotificationSettings", "updated_at", "updatedAt"},
	}
	for _, r := range renames {
		_, _ = db.sqlDB.ExecContext(ctx, fmt.Sprintf(
			`ALTER TABLE "%s" RENAME COLUMN "%s" TO "%s"`, r.table, r.from, r.to))
	}

	backfillAPIKeyHashes(ctx, db.sqlDB, "postgres")

	// Must run after the hash backfill above.
	scrubApiKeyPlaintext(ctx, db.sqlDB, "postgres")

	migrateRenamedScopes(ctx, db.sqlDB, "postgres")

	fixNullScopesInApiKeys(ctx, db.sqlDB, "postgres")

	purgeUnknownWorldRows(ctx, db.sqlDB, "postgres")

	backfillEmailVerified(ctx, db.sqlDB, "postgres")

	backfillUserAPIKeyHashes(ctx, db.sqlDB, "postgres")

	return nil
}

// CreateAdminUser creates the first admin user, or promotes an existing one.
func (db *DB) CreateAdminUser(email, password string) error {
	ctx := context.Background()

	existing, err := db.UserStore().FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if existing != nil {
		if existing.Role != "admin" {
			if err := db.UserStore().SetRole(ctx, existing.ID, "admin"); err != nil {
				return fmt.Errorf("promote existing user to admin: %w", err)
			}
			log.Info().Str("email", email).Msg("Promoted existing user to admin")
		} else {
			log.Info().Str("email", email).Msg("Admin user already exists")
		}
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	apiKey, err := model.GenerateAPIKey()
	if err != nil {
		return fmt.Errorf("generate API key: %w", err)
	}

	user := &model.User{
		Email:              email,
		Password:           string(hash),
		APIKey:             apiKey,
		RequestsThisMonth:  0,
		RequestsToday:      0,
		SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		Role:               "admin",
		EmailVerified:      true,
	}

	if err := db.UserStore().Create(ctx, user); err != nil {
		return err
	}

	log.Info().Str("email", email).Msg("Admin user created")
	return nil
}

// TxAdminPasswordResetStore gives the record of the applied
// ADMIN_PASSWORD_RESET value, in the transaction that writes the password.
func (db *DB) TxAdminPasswordResetStore(tx *sqlx.Tx) model.AdminPasswordResetStore {
	return &model.SQLAdminPasswordResetStore{DB: tx, DBType: db.dbType}
}

func (db *DB) AdminPasswordResetStore() model.AdminPasswordResetStore {
	return &model.SQLAdminPasswordResetStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) UserStore() model.UserStore {
	return &model.SQLUserStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) ApiKeyStore() model.ApiKeyStore {
	return &model.SQLApiKeyStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) PasswordResetTokenStore() model.PasswordResetTokenStore {
	return &model.SQLPasswordResetTokenStore{DB: db.sqlDB, DBType: db.dbType}
}

// SQLiteDSN builds a SQLite connection string. modernc.org/sqlite honours
// pragmas only in the _pragma=name(value) form.
func SQLiteDSN(path string) string {
	return path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
}

func (db *DB) WithTx(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := db.sqlDB.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start transaction: %w", err)
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// WithReadSnapshot gives fn one consistent view across several queries. Postgres
// needs REPEATABLE READ, as READ COMMITTED re-snapshots per statement; SQLite is
// already serializable and ignores the option.
func (db *DB) WithReadSnapshot(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	opts := &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true}
	tx, err := db.sqlDB.BeginTxx(ctx, opts)
	if err != nil {
		return fmt.Errorf("start read snapshot: %w", err)
	}
	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (db *DB) TxApiAuditLogStore(tx *sqlx.Tx) model.ApiAuditLogStore {
	return &model.SQLApiAuditLogStore{DB: tx, DBType: db.dbType}
}

func (db *DB) TxUserStore(tx *sqlx.Tx) model.UserStore {
	return &model.SQLUserStore{DB: tx, DBType: db.dbType}
}

func (db *DB) TxApiKeyStore(tx *sqlx.Tx) model.ApiKeyStore {
	return &model.SQLApiKeyStore{DB: tx, DBType: db.dbType}
}

func (db *DB) TxPasswordResetTokenStore(tx *sqlx.Tx) model.PasswordResetTokenStore {
	return &model.SQLPasswordResetTokenStore{DB: tx, DBType: db.dbType}
}

func (db *DB) ConnectionTokenStore() model.ConnectionTokenStore {
	return &model.SQLConnectionTokenStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) PairingCodeStore() model.PairingCodeStore {
	return &model.SQLPairingCodeStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) ConnectionLogStore() model.ConnectionLogStore {
	return &model.SQLConnectionLogStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) TxConnectionTokenStore(tx *sqlx.Tx) model.ConnectionTokenStore {
	return &model.SQLConnectionTokenStore{DB: tx, DBType: db.dbType}
}

func (db *DB) TxPairingCodeStore(tx *sqlx.Tx) model.PairingCodeStore {
	return &model.SQLPairingCodeStore{DB: tx, DBType: db.dbType}
}

func (db *DB) TxConnectionLogStore(tx *sqlx.Tx) model.ConnectionLogStore {
	return &model.SQLConnectionLogStore{DB: tx, DBType: db.dbType}
}

func (db *DB) CredentialStore() model.CredentialStore {
	return &model.SQLCredentialStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) KnownClientStore() model.KnownClientStore {
	return &model.SQLKnownClientStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) TxKnownClientStore(tx *sqlx.Tx) model.KnownClientStore {
	return &model.SQLKnownClientStore{DB: tx, DBType: db.dbType}
}

func (db *DB) TxPairRequestStore(tx *sqlx.Tx) model.PairRequestStore {
	return &model.SQLPairRequestStore{DB: tx, DBType: db.dbType}
}

func (db *DB) KeyRequestStore() model.KeyRequestStore {
	return &model.SQLKeyRequestStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) PairRequestStore() model.PairRequestStore {
	return &model.SQLPairRequestStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) NotificationSettingsStore() model.NotificationSettingsStore {
	return &model.SQLNotificationSettingsStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) ApiKeyNotificationSettingsStore() model.ApiKeyNotificationSettingsStore {
	return &model.SQLApiKeyNotificationSettingsStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) KnownClientNotificationSettingsStore() model.KnownClientNotificationSettingsStore {
	return &model.SQLKnownClientNotificationSettingsStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) AuditLogStore() model.AuditLogStore {
	return &model.SQLAuditLogStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) JWTDenylistStore() model.JWTDenylistStore {
	return &model.SQLJWTDenylistStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) AlertSubscriptionStore() model.AlertSubscriptionStore {
	return &model.SQLAlertSubscriptionStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) AlertConfigStore() model.AlertConfigStore {
	return &model.SQLAlertConfigStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) SessionStore() model.SessionStore {
	return &model.SQLSessionStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) RemoteRequestLogStore() model.RemoteRequestLogStore {
	return &model.SQLRemoteRequestLogStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) ModuleEventLogStore() model.ModuleEventLogStore {
	return &model.SQLModuleEventLogStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) WebhookStore() model.WebhookStore {
	return &model.SQLWebhookStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) ApiAuditLogStore() model.ApiAuditLogStore {
	return &model.SQLApiAuditLogStore{DB: db.sqlDB, DBType: db.dbType}
}

func (db *DB) KnownUserStore() model.KnownUserStore {
	return &model.SQLKnownUserStore{DB: db.sqlDB, DBType: db.dbType}
}
