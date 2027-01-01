package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/rs/zerolog/log"
)

type Config struct {
	Port   int
	Env    string // "development" or "production"
	DBType string // "sqlite", "postgres"
	DBUrl  string

	// Per-process random id on /api/health, so a relay can recognize itself when
	// probing a URL. The headless launcher checks a world's paired relay URL.
	BootID string

	RedisURL     string
	RedisEnabled bool

	AdminEmail               string
	AdminPassword            string
	CredentialsEncryptionKey string
	DisableRegistration      bool

	// Hostnames, IPs and CIDRs that user-supplied Foundry URLs may reach even in
	// private address space; "*" disables the check, for a LAN self-hoster.
	FoundryURLAllowlist urlguard.Allowlist
	// The same, for webhook destinations. Separate, so a LAN Foundry exception
	// does not also open webhook deliveries to that LAN.
	//
	// Both lists ADD exceptions. Neither confines the relay to the hosts it names:
	// a public destination stays permitted either way.
	WebhookURLAllowlist urlguard.Allowlist
	// Adds the RFC 1918 LAN ranges to the SSRF deny list. Off by default: a
	// Foundry on the same LAN is the normal self-hosted case.
	SSRFDenyPrivateRanges bool

	MonthlyRequestLimit          int
	AllowHeadless                bool
	MaxHeadlessSessions          int // env: MAX_HEADLESS_SESSIONS, the limit per account. Default 0, which means no limit. Users.maxHeadlessSessions overrides it for one account
	MaxInteractiveSessionsPerKey int
	HeadlessRenderMode           string // continuous (default) or ondemand
	HeadlessInactiveTimeoutSecs  int    // env: HEADLESS_SESSION_TIMEOUT (alias: HEADLESS_INACTIVE_TIMEOUT), default 600. 0 means never time out
	MaxJSONBodySizeMB            int    // env: MAX_JSON_BODY_SIZE_MB, default 250, the limit of each route in 3.x. The body cap of every route but /upload and /batch. 0 means no limit
	MaxUploadSizeMB              int    // env: MAX_UPLOAD_SIZE_MB, default 500. The body cap of POST /upload. 0 means no limit. POST /batch gets the smaller of it and 250, and 250 with no limit
	MaxModuleMessageMB           int    // env: MAX_MODULE_MESSAGE_MB, default 512. The largest WebSocket message that a Foundry module can send. 0 means no limit

	AuthCacheTTLSeconds int

	WSPingIntervalMs        int
	ClientCleanupIntervalMs int

	SMTPHost   string
	SMTPPort   int
	SMTPUser   string
	SMTPPass   string
	SMTPFrom   string
	SMTPSecure bool

	StripeSecretKey     string
	StripeWebhookSecret string
	StripePriceID       string
	StripePortalURL     string
	FrontendURL         string

	FlyAllocID      string
	FlyInternalPort string
	AppName         string
	// Identifies THIS process among instances sharing a Redis: FLY_ALLOC_ID on
	// Fly.io, random elsewhere, because FlyAllocID falls back to "local" on every
	// replica and a shared value makes each drop every peer broadcast as its own
	// echo. Not a routing address: use InstanceID for that.
	NodeID string
	// Set when FLY_ALLOC_ID is set. The client IP then comes from Fly-Client-IP
	// only, and TrustProxy has no effect.
	OnFly bool
	// Enables middleware.TrustedProxyIP on a self-hosted relay. Safe ONLY behind
	// one proxy that sets the forwarded headers on each request: if not, a client
	// can spoof its IP past the admin allowlist and every per-IP rate limit.
	TrustProxy bool

	ChromePath              string
	LogLevel                string
	CaptureBrowserConsole   string
	BrowserLogRetentionDays int    // days to keep browser log files (0 = use default 3)
	DataDir                 string // absolute path to data directory (e.g. browser logs, sqlite)
	ChromeUserDataDir       string // persistent Chrome profile dir for V8 bytecode + HTTP cache
	ChromeJSHeapMB          int    // max V8 old-space heap in MB
	ChromeWindowWidth       int    // headless viewport width
	ChromeWindowHeight      int    // headless viewport height (≥768 for Foundry)
	ChromeEnableSHM         bool   // allow Chrome to use /dev/shm (needs ≥256MB shm)
	ChromeGPUMode           string // rendering backend: auto|gpu|xvfb|swiftshader|nvidia

	AdminJWTSecret             string
	AdminAllowedIPs            string // comma-separated CIDRs and IPs. Empty means allow all
	AdminInternalPort          int    // if >0, serve admin on this internal port (Fly private network)
	AdminSessionMaxHours       int
	AdminAuditLogRetentionDays int
	AdminSecureCookies         bool // env: ADMIN_SECURE_COOKIES. It adds the Secure flag and the __Host- prefix, which need HTTPS

	ConnectionLogRetentionDays    int // env: CONNECTION_LOG_RETENTION_DAYS, default 90
	RemoteRequestLogRetentionDays int // env: REMOTE_REQUEST_LOG_RETENTION_DAYS, default 30
	ModuleEventLogRetentionDays   int // env: MODULE_EVENT_LOG_RETENTION_DAYS, default 7
	ApiAuditLogMaxRows            int // env: AUDIT_LOG_MAX_ROWS, default 50000 (cap for the API-call audit log)
}

func Load() *Config {
	cfg := &Config{
		Port:   getEnvInt("PORT", 3010),
		Env:    getEnv("APP_ENV", getEnv("NODE_ENV", "development")),
		DBType: getEnv("DB_TYPE", "sqlite"),
		DBUrl:  getEnv("DATABASE_URL", ""),
		BootID: newBootID(),

		RedisURL:     getEnv("REDIS_URL", ""),
		RedisEnabled: getEnvBool("REDIS_ENABLED", true),

		AdminEmail:               getEnv("ADMIN_EMAIL", ""),
		AdminPassword:            getEnv("ADMIN_PASSWORD", ""),
		CredentialsEncryptionKey: getEnv("CREDENTIALS_ENCRYPTION_KEY", ""),
		DisableRegistration:      getEnvBool("DISABLE_REGISTRATION", false),

		FoundryURLAllowlist: urlguard.ParseAllowlistFor(getEnv("FOUNDRY_URL_ALLOWLIST", ""), "Foundry URL", "FOUNDRY_URL_ALLOWLIST"),
		WebhookURLAllowlist: urlguard.ParseAllowlistFor(getEnv("WEBHOOK_URL_ALLOWLIST", ""), "webhook URL", "WEBHOOK_URL_ALLOWLIST"),

		SSRFDenyPrivateRanges: getEnvBool("SSRF_DENY_PRIVATE_RANGES", false),

		MonthlyRequestLimit:          getEnvIntWithFallback("MONTHLY_REQUEST_LIMIT", "FREE_API_REQUESTS_LIMIT", 0),
		AllowHeadless:                getEnvBool("ALLOW_HEADLESS", true),
		MaxHeadlessSessions:          getEnvInt("MAX_HEADLESS_SESSIONS", 0),
		MaxInteractiveSessionsPerKey: getEnvInt("MAX_INTERACTIVE_SESSIONS_PER_KEY", 3),
		HeadlessRenderMode:           getEnv("HEADLESS_RENDER_MODE", "continuous"),
		HeadlessInactiveTimeoutSecs:  getEnvIntWithFallback("HEADLESS_SESSION_TIMEOUT", "HEADLESS_INACTIVE_TIMEOUT", 600),
		MaxJSONBodySizeMB:            bodyLimitMB("MAX_JSON_BODY_SIZE_MB", 250),
		MaxUploadSizeMB:              bodyLimitMB("MAX_UPLOAD_SIZE_MB", 500),
		MaxModuleMessageMB:           getEnvInt("MAX_MODULE_MESSAGE_MB", 512),

		AuthCacheTTLSeconds: getEnvInt("AUTH_CACHE_TTL_SECONDS", 30),

		WSPingIntervalMs:        getEnvInt("WEBSOCKET_PING_INTERVAL_MS", 20000),
		ClientCleanupIntervalMs: getEnvInt("CLIENT_CLEANUP_INTERVAL_MS", 15000),

		SMTPHost:   getEnv("SMTP_HOST", ""),
		SMTPPort:   getEnvInt("SMTP_PORT", 587),
		SMTPUser:   getEnv("SMTP_USER", ""),
		SMTPPass:   getEnv("SMTP_PASS", ""),
		SMTPFrom:   getEnv("SMTP_FROM", "noreply@foundryvtt-relay.com"),
		SMTPSecure: getEnvBool("SMTP_SECURE", false),

		StripeSecretKey:     getEnv("STRIPE_SECRET_KEY", ""),
		StripeWebhookSecret: getEnv("STRIPE_WEBHOOK_SECRET", ""),
		StripePriceID:       getEnv("STRIPE_PRICE_ID", ""),
		StripePortalURL:     getEnv("STRIPE_PORTAL_URL", ""),
		FrontendURL:         getEnv("FRONTEND_URL", DefaultFrontendURL),

		FlyAllocID:      getEnv("FLY_ALLOC_ID", "local"),
		FlyInternalPort: getEnv("FLY_INTERNAL_PORT", "3010"),
		NodeID:          newNodeID(),
		OnFly:           getEnv("FLY_ALLOC_ID", "") != "",
		TrustProxy:      getEnvBool("TRUST_PROXY", false),
		AppName: func() string {
			if v := getEnv("APP_NAME", ""); v != "" {
				return v
			}
			return getEnv("FLY_APP_NAME", "")
		}(),

		ChromePath:              getEnv("PUPPETEER_EXECUTABLE_PATH", ""),
		LogLevel:                getEnv("LOG_LEVEL", "info"),
		CaptureBrowserConsole:   getEnv("CAPTURE_BROWSER_CONSOLE", ""),
		BrowserLogRetentionDays: getEnvInt("BROWSER_LOG_RETENTION_DAYS", 3),
		ChromeUserDataDir:       getEnv("CHROME_USER_DATA_DIR", ""),
		ChromeJSHeapMB:          getEnvInt("CHROME_JS_HEAP_MB", 2048),
		ChromeWindowWidth:       getEnvInt("CHROME_WINDOW_WIDTH", 1280),
		ChromeWindowHeight:      getEnvInt("CHROME_WINDOW_HEIGHT", 800),
		ChromeEnableSHM:         getEnvBool("CHROME_ENABLE_SHM", false),
		ChromeGPUMode:           getEnv("CHROME_GPU_MODE", "auto"),

		AdminJWTSecret:             getEnv("ADMIN_JWT_SECRET", ""),
		AdminAllowedIPs:            getEnv("ADMIN_ALLOWED_IPS", ""),
		AdminInternalPort:          getEnvInt("ADMIN_INTERNAL_PORT", 0),
		AdminSessionMaxHours:       getEnvInt("ADMIN_SESSION_MAX_HOURS", 8),
		AdminAuditLogRetentionDays: getEnvInt("ADMIN_AUDIT_LOG_RETENTION_DAYS", 90),
		AdminSecureCookies:         getEnvBool("ADMIN_SECURE_COOKIES", false),

		ConnectionLogRetentionDays:    getEnvInt("CONNECTION_LOG_RETENTION_DAYS", 90),
		RemoteRequestLogRetentionDays: getEnvInt("REMOTE_REQUEST_LOG_RETENTION_DAYS", 30),
		ModuleEventLogRetentionDays:   getEnvInt("MODULE_EVENT_LOG_RETENTION_DAYS", 7),
		ApiAuditLogMaxRows:            getEnvInt("AUDIT_LOG_MAX_ROWS", 50000),
	}

	// Absolute, so it survives any working directory. "../data" puts it at the
	// project root when the server runs from go-relay/.
	dataDir, _ := filepath.Abs(getEnv("DATA_DIR", "../data"))
	cfg.DataDir = dataDir

	if cfg.DBType == "sqlite" {
		cfg.RedisEnabled = false
	}

	// The guard is package state, thus it must learn the switch here.
	urlguard.SetDenyPrivateRanges(cfg.SSRFDenyPrivateRanges)

	return cfg
}

type SecretsResult struct {
	GeneratedEncryptionKey bool
	GeneratedJWTSecret     bool
	SecretsFilePath        string
}

// EnsureSecrets resolves CREDENTIALS_ENCRYPTION_KEY and ADMIN_JWT_SECRET, in
// order: environment variable, persisted file, generated. A generated key goes
// to <dataDir>/.secrets.env (0600) so it survives a restart.
//
// CREDENTIALS_ENCRYPTION_KEY must stay stable: rotating it makes every stored
// Foundry credential permanently unreadable.
func (c *Config) EnsureSecrets(dataDir string) (*SecretsResult, error) {
	secretsFile := filepath.Join(dataDir, ".secrets.env")
	result := &SecretsResult{SecretsFilePath: secretsFile}

	persisted, err := loadSecretsFile(secretsFile)
	if err != nil {
		return nil, fmt.Errorf("read secrets file: %w", err)
	}

	needsWrite := false

	if c.CredentialsEncryptionKey == "" {
		if v := persisted["CREDENTIALS_ENCRYPTION_KEY"]; v != "" {
			c.CredentialsEncryptionKey = v
		} else {
			key, err := generateHexKey(32)
			if err != nil {
				return nil, fmt.Errorf("generate CREDENTIALS_ENCRYPTION_KEY: %w", err)
			}
			c.CredentialsEncryptionKey = key
			persisted["CREDENTIALS_ENCRYPTION_KEY"] = key
			result.GeneratedEncryptionKey = true
			needsWrite = true
		}
	}

	if c.AdminJWTSecret == "" {
		if v := persisted["ADMIN_JWT_SECRET"]; v != "" {
			c.AdminJWTSecret = v
		} else {
			secret, err := generateBase64Key(32)
			if err != nil {
				return nil, fmt.Errorf("generate ADMIN_JWT_SECRET: %w", err)
			}
			c.AdminJWTSecret = secret
			persisted["ADMIN_JWT_SECRET"] = secret
			result.GeneratedJWTSecret = true
			needsWrite = true
		}
	}

	if needsWrite {
		if err := os.MkdirAll(dataDir, 0700); err != nil {
			return nil, fmt.Errorf("create data directory: %w", err)
		}
		if err := writeSecretsFile(secretsFile, persisted); err != nil {
			return nil, fmt.Errorf("write secrets file: %w", err)
		}
	}

	return result, nil
}

func loadSecretsFile(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	result := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			result[k] = v
		}
	}
	return result, nil
}

func writeSecretsFile(path string, secrets map[string]string) error {
	var sb strings.Builder
	sb.WriteString("# Auto-generated secrets — do not edit or delete.\n")
	sb.WriteString("# If CREDENTIALS_ENCRYPTION_KEY is lost, users will need to re-enter their stored Foundry credentials.\n")
	for _, k := range []string{"CREDENTIALS_ENCRYPTION_KEY", "ADMIN_JWT_SECRET"} {
		if v, ok := secrets[k]; ok {
			fmt.Fprintf(&sb, "%s=%s\n", k, v)
		}
	}
	return os.WriteFile(path, []byte(sb.String()), 0600)
}

func generateHexKey(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func generateBase64Key(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// An alias, so String() does not recurse.
type configForLog Config

// String redacts the secrets, so a log line cannot leak them.
func (c Config) String() string {
	redact := func(s string) string {
		if s == "" {
			return ""
		}
		return "[redacted]"
	}
	c.AdminPassword = redact(c.AdminPassword)
	c.CredentialsEncryptionKey = redact(c.CredentialsEncryptionKey)
	c.AdminJWTSecret = redact(c.AdminJWTSecret)
	c.StripeSecretKey = redact(c.StripeSecretKey)
	c.StripeWebhookSecret = redact(c.StripeWebhookSecret)
	c.SMTPPass = redact(c.SMTPPass)
	return fmt.Sprintf("%+v", configForLog(c))
}

// Validate reports a configuration that the relay must not start with.
func (c *Config) Validate() error {
	switch c.HeadlessRenderMode {
	case "", "continuous", "ondemand":
	default:
		return errors.New("HEADLESS_RENDER_MODE must be continuous or ondemand")
	}
	// With no secret, the webhook route cannot check a signature, thus no
	// Stripe event could ever apply.
	if c.StripeSecretKey != "" && c.StripeWebhookSecret == "" {
		return errors.New("STRIPE_WEBHOOK_SECRET is empty, but STRIPE_SECRET_KEY turns billing on. Set the webhook signing secret or remove STRIPE_SECRET_KEY")
	}
	return nil
}

// DefaultFrontendURL is the public site. It is correct only for the hosted relay.
const DefaultFrontendURL = "https://foundryrestapi.com"

// FrontendURLWarning returns a warning for a relay that makes account links
// with no FRONTEND_URL, and "" for each other relay. The relay does not use
// the Host header for these links: a client sets that header, and a reset link
// to a host of the client gives the reset token to that host.
func (c *Config) FrontendURLWarning() string {
	if strings.TrimSpace(os.Getenv("FRONTEND_URL")) != "" {
		return ""
	}
	if c.SMTPHost == "" && !EnvBool("LOG_PASSWORD_RESET_LINK", false) {
		return ""
	}
	return "FRONTEND_URL is not set. The password reset link and the email verification link go to " + c.FrontendURL +
		". If that is not the address of this relay, set FRONTEND_URL to the public address of this relay. A reset that an admin starts in the admin panel uses the address of the admin panel"
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

func (c *Config) InstanceID() string {
	return c.FlyAllocID
}

// newNodeID: the Fly allocation ID, else random. Otherwise every self-hosted
// replica shares the "local" default and reads a peer broadcast as its own.
func newNodeID() string {
	if v := getEnv("FLY_ALLOC_ID", ""); v != "" {
		return v
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("node-%d", os.Getpid())
	}
	return "node-" + hex.EncodeToString(b)
}

func newBootID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("boot-%d", os.Getpid())
	}
	return hex.EncodeToString(b)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// EnvInt reads an integer variable. A value that is not an integer keeps
// fallback and gets one warning: a relay that does not start for one bad line
// is a worse result than a default.
func EnvInt(key string, fallback int) int {
	if v, ok := lookupInt(key); ok {
		return v
	}
	return fallback
}

// EnvBool reads an on/off variable. true, 1, yes and on are true. false, 0,
// no and off are false. Case and the spaces around the value do not count. An
// empty value is the same as an absent variable: it keeps fallback. Each
// other value keeps fallback and gets one warning.
func EnvBool(key string, fallback bool) bool {
	raw := os.Getenv(key)
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return fallback
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	}
	log.Warn().Str("variable", key).Str("value", raw).Bool("used", fallback).
		Msg("The value is not one of true, 1, yes, on, false, 0, no, off. The relay uses the default")
	return fallback
}

// lookupInt gives the integer value of key. ok is false when the variable is
// absent, empty or not an integer. Only the last case gets a warning.
func lookupInt(key string) (value int, ok bool) {
	raw := os.Getenv(key)
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, false
	}
	v, err := strconv.Atoi(trimmed)
	if err != nil {
		log.Warn().Str("variable", key).Str("value", raw).
			Msg("The value is not an integer. The relay ignores it")
		return 0, false
	}
	return v, true
}

func getEnvInt(key string, fallback int) int { return EnvInt(key, fallback) }

func getEnvIntWithFallback(key, fallbackKey string, fallback int) int {
	if v, ok := lookupInt(key); ok {
		return v
	}
	if v, ok := lookupInt(fallbackKey); ok {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool { return EnvBool(key, fallback) }

// bodyLimitMB reads a body limit in MB. 0 means no limit. A negative value has
// no meaning as a size, thus it also means no limit, with a warning.
func bodyLimitMB(key string, fallback int) int {
	v := EnvInt(key, fallback)
	if v < 0 {
		log.Warn().Str("variable", key).Int("value", v).
			Msg("A body limit cannot be negative. The relay uses 0, which means no limit")
		return 0
	}
	return v
}

// NoUploadLimitMB is the value that GET /api/status and GET /clients give as
// maxUploadSizeMB when MAX_UPLOAD_SIZE_MB is 0. A client that compares a file
// size with the value then lets each file through. A 0 would tell such a
// client that no file is permitted.
const NoUploadLimitMB = 1 << 20

// ReportedMaxUploadSizeMB gives the upload limit in the form that API answers
// show it.
func (c *Config) ReportedMaxUploadSizeMB() int {
	if c.MaxUploadSizeMB <= 0 {
		return NoUploadLimitMB
	}
	return c.MaxUploadSizeMB
}
