export interface UserData {
  id: number;
  email: string;
  sessionToken: string;
  sessionExpiresAt?: string;
  emailVerified?: boolean;
  apiKeyRotationRequired?: boolean;
  role?: 'user' | 'admin';
  subscriptionStatus: 'free' | 'active' | 'past_due';
  subscriptionEndsAt?: string;
  requestsThisMonth: number;
  lastUsedAt?: string | null;
  limits?: {
    monthlyLimit: number;
    unlimitedMonthly: boolean;
  };
}

// /auth/register and /auth/login both return this.
export interface AuthResponse extends UserData {}

// --- Admin dashboard types ---

export interface AdminUserView {
  id: number;
  email: string;
  role: 'user' | 'admin';
  disabled: boolean;
  emailVerified: boolean;
  subscriptionStatus: string;
  requestsToday: number;
  requestsThisMonth: number;
  maxHeadlessSessions: number | null;
  apiKeyRotationRequired: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface AdminApiKeyView {
  id: number;
  userId: number;
  name: string;
  keyPrefix: string;
  enabled: boolean;
  isExpired: boolean;
  scopes: string[];
  scopedClientIds: string[];
  scopedUserId: string;
  monthlyLimit: number;
  requestsThisMonth: number;
  expiresAt?: string;
  createdAt: string;
}

export interface AdminClientInfo {
  clientId: string;
  instanceId?: string;
  lastSeen: number;
  connectedSince: number;
  worldId?: string;
  worldTitle?: string;
  foundryVersion?: string;
  systemId?: string;
  systemTitle?: string;
  customName?: string;
  ipAddress?: string;
}

export interface AdminAuditLogEntry {
  id: number;
  adminUserId: number;
  action: string;
  targetType: string;
  targetId: { String: string; Valid: boolean } | string | null;
  details: { String: string; Valid: boolean } | string | null;
  ipAddress: { String: string; Valid: boolean } | string | null;
  createdAt: string;
}

export interface AdminSystemHealth {
  status: string;
  version: string;
  goroutines: number;
  memoryAllocBytes: number;
  memoryHeapBytes: number;
  memorySysBytes: number;
  gcCount: number;
  wsConnectionCount: number;
  pendingRequestCount?: number;
  headlessSessionCount?: number;
  redisStatus?: string;
}

export interface AdminMetricsOverview {
  requestsPerMinute: number;
  requestsPerHour: number;
  requestsPerDay: number;
  errorsTotal: number;
}

export interface AdminFeatureFlags {
  disable_registration: boolean;
  maintenance_mode: boolean;
}

export interface AdminSession {
  email: string;
  role: 'admin';
  csrfToken: string;
}

export interface ScopedKey {
  id: number;
  name: string;
  key: string;
  enabled: boolean;
  isExpired: boolean;
  scopedClientId?: string | null;
  scopedClientIds?: string | string[] | null;
  scopedUserId?: string | null;
  scopedUserIds?: Record<string, string> | null;
  scopes: string[] | null;
  endpointAllowlist?: string[] | null;
  endpointDenylist?: string[] | null;
  monthlyLimit: number | null;
  requestsThisMonth: number;
  expiresAt: string | null;
  lastUsedAt: string | null;
  createdAt: string;
}

export interface KnownUser {
  id: number;
  knownClientId: number;
  userId: string;
  name: string;
  role: number;
}

export interface ConnectedClient {
  id: string;
  clientId: string;
  customName?: string;
}

export interface Player {
  id: string;
  name: string;
  role: number;
  active: boolean;
}

export interface ApiError {
  error: string;
}

export interface ConnectionToken {
  id: number;
  name: string;
  // Empty on a token that predates this field.
  clientId: string;
  allowedIps: string;
  // "headless" marks a token the relay mints for one of its own sessions.
  source: 'dashboard' | 'headless';
  lastUsedAt: string | null;
  createdAt: string;
}

export interface KnownClient {
  id: number;
  clientId: string;
  worldId: string;
  worldTitle: string;
  systemId: string;
  systemTitle: string;
  systemVersion: string;
  foundryVersion: string;
  customName: string;
  lastSeenAt: string | null;
  isOnline: boolean;
  // When on, an incoming remote-request for this world starts a headless session.
  autoStartOnRemoteRequest: boolean;
  // null falls back to the account's only credential, if it has exactly one.
  credentialId: number | null;
  // Cross-world tunnel. Every browser paired to this world shares these three.
  allowedTargetClients: string[];
  remoteScopes: string[];
  remoteRequestsPerHour: number; // 0 = unlimited
  createdAt: string;
  tokens: KnownClientToken[];
  activeTokenId: number; // 0 = no live connection
}

// The ConnectionToken view that GET /auth/known-clients embeds: no secrets.
export interface KnownClientToken {
  id: number;
  name: string;
  clientId: string;
  source: 'dashboard' | 'headless';
  allowedIps: string;
  lastUsedAt: string | null;
  createdAt: string;
}

export interface Credential {
  id: number;
  name: string;
  foundryUrl: string;
  foundryUsername: string;
  // World title or id that an auto-started headless session opens. "" = not set.
  world: string;
  createdAt: string;
  updatedAt: string;
}

export interface PairRequestDetails {
  code: string;
  clientId: string;
  worldId: string;
  worldTitle: string;
  systemId: string;
  systemTitle: string;
  systemVersion: string;
  foundryVersion: string;
  requestedRemoteScopes: string[];
  requestedTargetClients: string[];
  currentAllowedTargetClients: string[];
  currentRemoteScopes: string[];
  currentRemoteRequestsPerHour: number;
  upgradeOnly: boolean;
  status: string;
  expiresAt: string;
  knownClients: KnownClient[];
}

export interface KeyRequestDetails {
  code: string;
  appName: string;
  appDescription: string;
  appUrl: string;
  requestedScopes: string[];
  requestedClientIds: string[];
  callbackUrl: string;
  suggestedMonthlyLimit: number;
  suggestedExpiry: string;
  status: string;
  expiresAt: string;
}

export interface NotificationSettings {
  discordWebhookUrl: string;
  notifyEmail: string;
  notifyOnNewClientConnect: boolean;
  notifyOnConnect: boolean;
  notifyOnDisconnect: boolean;
  notifyOnMetadataMismatch: boolean;
  notifyOnSettingsChange: boolean;
  notifyOnExecuteJs: boolean;
  notifyOnMacroExecute: boolean;
  notificationDebounceWindowSecs: number;
  remoteRequestBatchWindowSecs: number;
  logCrossWorldRequests: boolean;
  notifyOnCrossWorldRequests: boolean;
  smtpAvailable: boolean;
}

export interface ActivityEvent {
  id: number;
  type: 'connection' | 'remote_request' | 'module_event';
  eventSubtype?: 'connect' | 'disconnect';
  clientId: string;
  worldTitle?: string;
  targetClientId?: string;
  action?: string;
  success?: boolean;
  errorMessage?: string;
  tokenName?: string;
  ipAddress?: string;
  flagged?: boolean;
  actor?: string;
  description?: string;
  userId?: number;
  createdAt: string;
}

export interface ApiKeyNotificationSettings {
  apiKeyId: number;
  discordWebhookUrl: string;
  notifyEmail: string;
  notifyOnExecuteJs: boolean;
  notifyOnMacroExecute: boolean;
  notifyOnRateLimit: boolean;
  notifyOnError: boolean;
  smtpAvailable: boolean;
}

export interface KnownClientNotificationSettings {
  knownClientId: number;
  discordWebhookUrl: string;
  notifyEmail: string;
  notifyOnConnect: boolean;
  notifyOnDisconnect: boolean;
  notifyOnExecuteJs: boolean;
  notifyOnMacroExecute: boolean;
  smtpAvailable: boolean;
}

export interface ConnectionLog {
  id: number;
  clientId: string;
  tokenName?: string;
  ipAddress: string;
  userAgent?: string;
  worldId?: string;
  worldTitle?: string;
  systemId?: string;
  foundryVersion?: string;
  metadataMatch: boolean;
  flagged: boolean;
  flagReason?: string;
  createdAt: string;
}

export interface AlertConfig {
  discordWebhookUrl: string;
  emailDestination: string;
  subscriptions: Array<{ alertType: string; channel: 'discord' | 'email' }>;
}

export interface AlertEvent {
  type: string;
  severity: 'info' | 'warning' | 'critical';
  message: string;
  details?: Record<string, unknown>;
  timestamp: string;
}
