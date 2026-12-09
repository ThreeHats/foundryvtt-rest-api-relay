CREATE TABLE Users (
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
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		, "emailVerified" INTEGER DEFAULT 1, "verificationTokenHash" TEXT, "verificationTokenExpiresAt" TEXT, "apiKeyRotationRequired" INTEGER DEFAULT 0);

CREATE TABLE PasswordResetTokens (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"tokenHash" TEXT NOT NULL UNIQUE,
			"expiresAt" TEXT NOT NULL,
			used INTEGER DEFAULT 0,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		);

CREATE TABLE ApiKeys (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			key TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			"scopedClientId" TEXT,
			"scopedUserId" TEXT,
			"monthlyLimit" INTEGER,
			"requestsThisMonth" INTEGER DEFAULT 0,
			"lastResetDate" TEXT,
			"expiresAt" TEXT,
			enabled INTEGER DEFAULT 1,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		, scopes TEXT DEFAULT '', "scopedClientIds" TEXT DEFAULT '', "keyHash" TEXT, "scopedUserIds" TEXT);

CREATE TABLE ConnectionTokens (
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
		, "clientId" TEXT DEFAULT '');

CREATE TABLE PairingCodes (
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
		);

CREATE TABLE ConnectionLogs (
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
		);

CREATE TABLE Credentials (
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
		);

CREATE TABLE KnownClients (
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
		);

CREATE TABLE KeyRequests (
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
			"expiresAt" TEXT NOT NULL,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		);

CREATE TABLE NotificationSettings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL UNIQUE,
			"notifyOnConnect" INTEGER DEFAULT 1,
			"discordWebhookUrl" TEXT,
			"notifyEmail" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		, "notifyOnDisconnect" INTEGER DEFAULT 1, "notifyOnMetadataMismatch" INTEGER DEFAULT 1, "notifyOnSettingsChange" INTEGER DEFAULT 1, "notifyOnExecuteJs" INTEGER DEFAULT 1, "notifyOnMacroExecute" INTEGER DEFAULT 0, "notifyOnNewClientConnect" INTEGER DEFAULT 1, "notificationDebounceWindowSecs" INTEGER DEFAULT 0, "remoteRequestBatchWindowSecs" INTEGER DEFAULT 300, "logCrossWorldRequests" INTEGER NOT NULL DEFAULT 1, "notifyOnCrossWorldRequests" INTEGER NOT NULL DEFAULT 1);

CREATE TABLE AdminAuditLogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"adminUserId" INTEGER NOT NULL,
			action TEXT NOT NULL,
			"targetType" TEXT NOT NULL,
			"targetId" TEXT,
			details TEXT,
			"ipAddress" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now'))
		);

CREATE INDEX idx_admin_audit_created ON AdminAuditLogs("createdAt");

CREATE INDEX idx_admin_audit_action ON AdminAuditLogs(action);

CREATE INDEX idx_admin_audit_admin_user ON AdminAuditLogs("adminUserId");

CREATE TABLE JWTDenylist (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"tokenJti" TEXT NOT NULL UNIQUE,
			"expiresAt" TEXT NOT NULL,
			"createdAt" TEXT DEFAULT (datetime('now'))
		);

CREATE INDEX idx_jwt_denylist_jti ON JWTDenylist("tokenJti");

CREATE INDEX idx_jwt_denylist_expires ON JWTDenylist("expiresAt");

CREATE TABLE AlertSubscriptions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"alertType" TEXT NOT NULL,
			channel TEXT NOT NULL,
			destination TEXT NOT NULL,
			enabled INTEGER DEFAULT 1,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now'))
		);

CREATE TABLE AlertConfig (
			id INTEGER PRIMARY KEY DEFAULT 1,
			"discordWebhookUrl" TEXT DEFAULT '',
			"emailDestination" TEXT DEFAULT '',
			"updatedAt" TEXT DEFAULT (datetime('now'))
		);

CREATE TABLE Sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"tokenHash" TEXT NOT NULL UNIQUE,
			"userAgent" TEXT,
			"ipAddress" TEXT,
			"expiresAt" TEXT NOT NULL,
			"lastUsedAt" TEXT,
			"createdAt" TEXT DEFAULT (datetime('now'))
		);

CREATE INDEX idx_sessions_token_hash ON Sessions("tokenHash");

CREATE INDEX idx_sessions_user_id ON Sessions("userId");

CREATE INDEX idx_sessions_expires ON Sessions("expiresAt");

CREATE TABLE RemoteRequestLogs (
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
		);

CREATE INDEX idx_remote_req_user ON RemoteRequestLogs("userId");

CREATE INDEX idx_remote_req_created ON RemoteRequestLogs("createdAt");

CREATE TABLE PairRequests (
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
		, "clientId" TEXT DEFAULT '');

CREATE TABLE KnownUsers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"knownClientId" INTEGER NOT NULL,
			"userId" TEXT NOT NULL,
			name TEXT NOT NULL,
			role INTEGER NOT NULL DEFAULT 1,
			"createdAt" TEXT DEFAULT (datetime('now')),
			"updatedAt" TEXT DEFAULT (datetime('now')),
			UNIQUE("knownClientId", "userId"),
			FOREIGN KEY("knownClientId") REFERENCES KnownClients(id) ON DELETE CASCADE
		);

CREATE UNIQUE INDEX idx_users_api_key_hash ON Users("apiKeyHash") WHERE "apiKeyHash" IS NOT NULL;

CREATE TABLE ApiKeyNotificationSettings (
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
		);

CREATE UNIQUE INDEX idx_api_keys_key_hash ON ApiKeys("keyHash") WHERE "keyHash" IS NOT NULL;

CREATE TABLE KnownClientNotificationSettings (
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
		);

CREATE TABLE ModuleEventLogs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			"userId" INTEGER NOT NULL,
			"clientId" TEXT NOT NULL,
			"worldTitle" TEXT NOT NULL DEFAULT '',
			"eventType" TEXT NOT NULL,
			actor TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			"createdAt" TEXT DEFAULT (datetime('now'))
		);

CREATE INDEX idx_module_event_user ON ModuleEventLogs("userId");

CREATE INDEX idx_module_event_created ON ModuleEventLogs("createdAt");

CREATE TABLE MetricsSnapshots (
			id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
			"byEndpoint"  TEXT NOT NULL DEFAULT '{}',
			"byUser"      TEXT NOT NULL DEFAULT '{}',
			"errorsTotal" INTEGER NOT NULL DEFAULT 0,
			"savedAt"     TEXT DEFAULT (datetime('now'))
		);

CREATE INDEX idx_kc_user_world_lookup ON KnownClients("userId", "worldId");

CREATE TABLE SchemaMigrations (
			name TEXT PRIMARY KEY,
			"appliedAt" TEXT DEFAULT (datetime('now'))
		);
