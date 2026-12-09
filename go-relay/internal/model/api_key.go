package model

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// db tags are camelCase to match the Sequelize-created columns.
type ApiKey struct {
	ID     int64 `db:"id" json:"id"`
	UserID int64 `db:"userId" json:"userId"`
	// Plaintext in memory only; the column holds a valueless placeholder.
	Key     string `db:"key" json:"key"`
	KeyHash string `db:"keyHash" json:"-"` // SHA-256 of Key. The auth lookups use it, thus they need no plaintext at run time
	// First 8 characters, stored for display since the plaintext is not.
	KeyPrefix         string         `db:"keyPrefix" json:"keyPrefix"`
	Name              string         `db:"name" json:"name"`
	ScopedClientID    sql.NullString `db:"scopedClientId" json:"scopedClientId"`
	ScopedUserID      sql.NullString `db:"scopedUserId" json:"scopedUserId"`
	MonthlyLimit      sql.NullInt64  `db:"monthlyLimit" json:"monthlyLimit"`
	RequestsThisMonth int            `db:"requestsThisMonth" json:"requestsThisMonth"`
	LastResetDate     *SQLiteTime    `db:"lastResetDate" json:"-"`
	Scopes            string         `db:"scopes" json:"scopes"`
	ScopedClientIDs   sql.NullString `db:"scopedClientIds" json:"scopedClientIds"`
	ScopedUserIDs     sql.NullString `db:"scopedUserIds" json:"scopedUserIds"`
	EndpointAllowlist sql.NullString `db:"endpointAllowlist" json:"endpointAllowlist"`
	EndpointDenylist  sql.NullString `db:"endpointDenylist" json:"endpointDenylist"`
	ExpiresAt         *SQLiteTime    `db:"expiresAt" json:"expiresAt"`
	Enabled           bool           `db:"enabled" json:"enabled"`
	LastUsedAt        *SQLiteTime    `db:"lastUsedAt" json:"lastUsedAt"`
	CreatedAt         SQLiteTime     `db:"createdAt" json:"createdAt"`
	UpdatedAt         SQLiteTime     `db:"updatedAt" json:"updatedAt"`
}

func (k *ApiKey) IsExpired() bool {
	return k.ExpiresAt != nil && k.ExpiresAt.Valid && k.ExpiresAt.Time.Before(time.Now())
}

// HasMonthlyLimit reports whether the key has a request limit of its own. NULL
// and 0 both mean no limit. A row from an older release can hold 0 or a
// negative number, thus the check is on the value and not only on NULL.
func (k *ApiKey) HasMonthlyLimit() bool {
	return k.MonthlyLimit.Valid && k.MonthlyLimit.Int64 > 0
}

// MonthlyLimitOrZero gives the limit for a response: 0 means no limit.
func (k *ApiKey) MonthlyLimitOrZero() int64 {
	if !k.HasMonthlyLimit() {
		return 0
	}
	return k.MonthlyLimit.Int64
}

// KeyPlaceholderPrefix fills the `key` column, which Sequelize declared NOT
// NULL UNIQUE. The column must never hold key material. FindByKey matches
// keyHash alone, so a placeholder cannot authenticate.
//
// A presented credential that starts with this prefix is never valid. Each
// auth path refuses it before a lookup: no real key has this form, and a 3.x
// binary can store the hash of a placeholder as the hash of a key.
const KeyPlaceholderPrefix = "no-plaintext:"

func IsKeyPlaceholder(v string) bool {
	return strings.HasPrefix(v, KeyPlaceholderPrefix)
}

// NewKeyPlaceholder returns the prefix and 16 random bytes as hex. The random
// suffix satisfies the column's UNIQUE constraint, and nobody can guess it. A
// 3.x binary accepts a presented value that equals the `key` column, thus a
// placeholder must never be predictable.
func NewKeyPlaceholder() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate key placeholder: %w", err)
	}
	return KeyPlaceholderPrefix + hex.EncodeToString(b), nil
}

// APIKeyPrefix returns the first 8 characters, for display and audit logs. A
// placeholder holds no key material, so it gets "" rather than a misleading prefix.
func APIKeyPrefix(key string) string {
	if IsKeyPlaceholder(key) {
		return ""
	}
	if len(key) > 8 {
		return key[:8]
	}
	return key
}

// GetScopes: an empty scopes string means NO scopes, so every scope check
// fails.
func (k *ApiKey) GetScopes() []string {
	if k.Scopes == "" {
		return nil
	}
	return ParseScopes(k.Scopes)
}

func (k *ApiKey) GetScopedUserIDs() map[string]string {
	if !k.ScopedUserIDs.Valid || k.ScopedUserIDs.String == "" {
		return nil
	}
	m := map[string]string{}
	_ = json.Unmarshal([]byte(k.ScopedUserIDs.String), &m)
	if len(m) == 0 {
		return nil
	}
	return m
}

// IsUserBound: the key runs its requests as a Foundry user, not as GM.
func (k *ApiKey) IsUserBound() bool {
	return (k.ScopedUserID.Valid && k.ScopedUserID.String != "") || len(k.GetScopedUserIDs()) > 0
}

// WebhooksManageUserBoundError is the refusal for a key that is bound to a
// Foundry user and holds webhooks:manage. A webhook delivers GM-level events
// and does not filter them for the user of the key.
const WebhooksManageUserBoundError = "A key that is bound to a Foundry user cannot have the webhooks:manage scope"

// HasUserBoundWebhookScope is true when the key holds webhooks:manage and a
// user binding. The key create and edit paths refuse this state.
func (k *ApiKey) HasUserBoundWebhookScope() bool {
	return k.IsUserBound() && HasScope(k.GetScopes(), ScopeWebhooksManage)
}

func (k *ApiKey) GetScopedClientIDs() []string {
	if k.ScopedClientIDs.Valid && k.ScopedClientIDs.String != "" {
		return strings.Split(k.ScopedClientIDs.String, ",")
	}
	if k.ScopedClientID.Valid && k.ScopedClientID.String != "" {
		return []string{k.ScopedClientID.String}
	}
	return nil
}

// GetEndpointAllowlist returns nil when there is no allowlist, in which case
// every endpoint outside the denylist passes.
func (k *ApiKey) GetEndpointAllowlist() []string {
	return parseEndpointList(k.EndpointAllowlist)
}

func (k *ApiKey) GetEndpointDenylist() []string {
	return parseEndpointList(k.EndpointDenylist)
}

func parseEndpointList(v sql.NullString) []string {
	if !v.Valid || v.String == "" {
		return nil
	}
	parts := strings.Split(v.String, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ValidateEndpointPattern accepts an exact path ("/roll") or a '*'-terminated
// prefix ("/tables*"). Returns an error message, or "".
func ValidateEndpointPattern(p string) string {
	if p == "" {
		return "endpoint pattern cannot be empty"
	}
	if !strings.HasPrefix(p, "/") {
		return fmt.Sprintf("endpoint pattern %q must start with '/'", p)
	}
	if strings.ContainsAny(p, " \t\n,") {
		return fmt.Sprintf("endpoint pattern %q must not contain whitespace or commas", p)
	}
	if i := strings.Index(p, "*"); i >= 0 && i != len(p)-1 {
		return fmt.Sprintf("endpoint pattern %q may only use '*' as the final character (prefix match)", p)
	}
	return ""
}

func MatchesEndpointPattern(path, pattern string) bool {
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(path, pattern[:len(pattern)-1])
	}
	return path == pattern
}

// EndpointPermitted is deny-then-allow: the denylist rejects outright, then a
// non-empty allowlist must match. Empty lists restrict nothing.
func EndpointPermitted(path string, allowlist, denylist []string) bool {
	return EndpointPermittedAny([]string{path}, allowlist, denylist)
}

// EndpointPermittedAny applies the same policy to every name one request has.
// An HTTP request has two: the concrete path (/tables/abc) and the chi route
// template that served it (/tables/{tableId}). POST /batch and the client
// WebSocket API know the template only, thus a rule written in either
// vocabulary must hold on all three transports. A deny on any name wins, and
// any name can satisfy the allowlist.
func EndpointPermittedAny(paths []string, allowlist, denylist []string) bool {
	for _, p := range denylist {
		for _, path := range paths {
			if MatchesEndpointPattern(path, p) {
				return false
			}
		}
	}
	if len(allowlist) == 0 {
		return true
	}
	for _, p := range allowlist {
		for _, path := range paths {
			if MatchesEndpointPattern(path, p) {
				return true
			}
		}
	}
	return false
}

type ApiKeyStore interface {
	FindByKey(ctx context.Context, key string) (*ApiKey, error)
	FindByID(ctx context.Context, id int64) (*ApiKey, error)
	FindAllByUser(ctx context.Context, userID int64) ([]*ApiKey, error)
	FindAllPaginated(ctx context.Context, offset, limit int) ([]*ApiKey, int64, error)
	Create(ctx context.Context, key *ApiKey) error
	Update(ctx context.Context, key *ApiKey) error
	Delete(ctx context.Context, id int64) error
	DeleteAllByUser(ctx context.Context, userID int64) (int64, error)
	ResetMonthlyCounters(ctx context.Context) error
	IncrementMonthlyRequests(ctx context.Context, id int64) error
	IncrementMonthlyRequestsBy(ctx context.Context, id int64, n int) error
	UpdateLastUsed(ctx context.Context, id int64) error
	// RegenerateKey stores only the hash and returns the plaintext once.
	RegenerateKey(ctx context.Context, id int64) (string, error)
}

type SQLApiKeyStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLApiKeyStore) tableName() string {
	if s.DBType == "sqlite" {
		return "ApiKeys"
	}
	return `"ApiKeys"`
}

func (s *SQLApiKeyStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLApiKeyStore) FindByKey(ctx context.Context, key string) (*ApiKey, error) {
	if key == "" || IsKeyPlaceholder(key) {
		return nil, nil
	}
	var k ApiKey
	// Match on keyHash ONLY. Never fall back to the legacy `key` column: on older
	// rows it held a copy of the hash, which would then authenticate as the key.
	// backfillAPIKeyHashes fills in pre-keyHash rows before the relay serves.
	err := s.DB.GetContext(ctx, &k, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", s.tableName(), s.col("key_hash")), HashAPIKey(key))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Restore the plaintext from the caller's input for in-memory consumers.
	k.Key = key
	return &k, nil
}

func (s *SQLApiKeyStore) FindByID(ctx context.Context, id int64) (*ApiKey, error) {
	var k ApiKey
	err := s.DB.GetContext(ctx, &k, fmt.Sprintf("SELECT * FROM %s WHERE id = $1", s.tableName()), id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	// No row on an error: a caller that drops the error must not get an
	// empty key that looks like a real one.
	if err != nil {
		return nil, err
	}
	return &k, nil
}

func (s *SQLApiKeyStore) FindAllByUser(ctx context.Context, userID int64) ([]*ApiKey, error) {
	var keys []*ApiKey
	err := s.DB.SelectContext(ctx, &keys, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", s.tableName(), s.col("user_id")), userID)
	if keys == nil {
		keys = []*ApiKey{}
	}
	return keys, err
}

func (s *SQLApiKeyStore) FindAllPaginated(ctx context.Context, offset, limit int) ([]*ApiKey, int64, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	keys := []*ApiKey{}
	query := fmt.Sprintf(`SELECT * FROM %s ORDER BY id ASC LIMIT $1 OFFSET $2`, s.tableName())
	if err := s.DB.SelectContext(ctx, &keys, query, limit, offset); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := s.DB.GetContext(ctx, &total, fmt.Sprintf(`SELECT COUNT(*) FROM %s`, s.tableName())); err != nil {
		return nil, 0, err
	}
	return keys, total, nil
}

func (s *SQLApiKeyStore) Create(ctx context.Context, key *ApiKey) error {
	now := time.Now()
	if key.Key == "" {
		generatedKey, err := GenerateAPIKey()
		if err != nil {
			return fmt.Errorf("generate API key: %w", err)
		}
		key.Key = generatedKey
	}
	// Only the hash and a display prefix persist. The legacy NOT NULL UNIQUE key
	// column takes a random placeholder: "" collides on the second insert, and the
	// hash there would be a working credential for anyone reading the row.
	key.KeyHash = HashAPIKey(key.Key)
	key.KeyPrefix = APIKeyPrefix(key.Key)
	placeholder, err := NewKeyPlaceholder()
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`INSERT INTO %s (%s, key, %s, %s, name, %s, %s,
		%s, %s, scopes, %s, %s, %s, %s, %s,
		enabled, %s, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
		s.tableName(),
		s.col("user_id"), s.col("key_hash"), s.col("key_prefix"), s.col("scoped_client_id"), s.col("scoped_user_id"),
		s.col("monthly_limit"), s.col("requests_this_month"),
		s.col("scoped_client_ids"), s.col("scoped_user_ids"),
		s.col("endpoint_allowlist"), s.col("endpoint_denylist"), s.col("expires_at"),
		s.col("created_at"), s.col("updated_at"))

	if s.DBType != "sqlite" {
		query += " RETURNING id"
		return s.DB.QueryRowContext(ctx, query,
			key.UserID, placeholder, key.KeyHash, key.KeyPrefix, key.Name, key.ScopedClientID, key.ScopedUserID,
			key.MonthlyLimit, key.RequestsThisMonth, key.Scopes, key.ScopedClientIDs, key.ScopedUserIDs,
			key.EndpointAllowlist, key.EndpointDenylist,
			key.ExpiresAt, key.Enabled, now, now,
		).Scan(&key.ID)
	}

	result, err := s.DB.ExecContext(ctx, query,
		key.UserID, placeholder, key.KeyHash, key.KeyPrefix, key.Name, key.ScopedClientID, key.ScopedUserID,
		key.MonthlyLimit, key.RequestsThisMonth, key.Scopes, key.ScopedClientIDs, key.ScopedUserIDs,
		key.EndpointAllowlist, key.EndpointDenylist,
		key.ExpiresAt, key.Enabled, now, now)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	key.ID = id
	key.CreatedAt = NewSQLiteTime(now)
	key.UpdatedAt = NewSQLiteTime(now)
	return nil
}

// Update does not write requestsThisMonth and lastResetDate. The caller holds
// an old read of the row, and a write of those columns would erase the
// requests counted since that read.
func (s *SQLApiKeyStore) Update(ctx context.Context, key *ApiKey) error {
	key.UpdatedAt = NewSQLiteTime(time.Now())
	query := fmt.Sprintf(`UPDATE %s SET name=$1, %s=$2, %s=$3,
		%s=$4, %s=$5,
		enabled=$6, %s=$7, scopes=$8, %s=$9, %s=$10, %s=$11, %s=$12
		WHERE id=$13`,
		s.tableName(),
		s.col("scoped_client_id"), s.col("scoped_user_id"),
		s.col("monthly_limit"),
		s.col("expires_at"), s.col("updated_at"),
		s.col("scoped_client_ids"), s.col("scoped_user_ids"),
		s.col("endpoint_allowlist"), s.col("endpoint_denylist"))
	_, err := s.DB.ExecContext(ctx, query,
		key.Name, key.ScopedClientID, key.ScopedUserID,
		key.MonthlyLimit,
		key.ExpiresAt, key.Enabled, key.UpdatedAt,
		key.Scopes, key.ScopedClientIDs, key.ScopedUserIDs,
		key.EndpointAllowlist, key.EndpointDenylist,
		key.ID)
	return err
}

func (s *SQLApiKeyStore) Delete(ctx context.Context, id int64) error {
	if _, err := s.DB.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE id = $1", s.tableName()), id); err != nil {
		return err
	}
	return s.deleteOrphanNotificationSettings(ctx)
}

func (s *SQLApiKeyStore) DeleteAllByUser(ctx context.Context, userID int64) (int64, error) {
	result, err := s.DB.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE %s = $1", s.tableName(), s.col("user_id")), userID)
	if err != nil {
		return 0, err
	}
	if err := s.deleteOrphanNotificationSettings(ctx); err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// deleteOrphanNotificationSettings deletes the notification settings of each
// key that no longer exists. The settings hold a mail address and a webhook
// URL, thus they must not stay after the key.
func (s *SQLApiKeyStore) deleteOrphanNotificationSettings(ctx context.Context) error {
	settings := &SQLApiKeyNotificationSettingsStore{DBType: s.DBType}
	_, err := s.DB.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE %s NOT IN (SELECT id FROM %s)",
		settings.tableName(), settings.col("api_key_id"), s.tableName()))
	return err
}

func (s *SQLApiKeyStore) ResetMonthlyCounters(ctx context.Context) error {
	query := fmt.Sprintf(`UPDATE %s SET %s = 0, %s = NULL, %s = $1`,
		s.tableName(), s.col("requests_this_month"), s.col("last_reset_date"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, time.Now())
	return err
}

func (s *SQLApiKeyStore) UpdateLastUsed(ctx context.Context, id int64) error {
	query := fmt.Sprintf("UPDATE %s SET %s = $1 WHERE id = $2",
		s.tableName(), s.col("last_used_at"))
	_, err := s.DB.ExecContext(ctx, query, NewSQLiteTime(time.Now()), id)
	return err
}

func (s *SQLApiKeyStore) IncrementMonthlyRequests(ctx context.Context, id int64) error {
	query := fmt.Sprintf(`UPDATE %s SET %s = %s + 1, %s = $1, %s = $2 WHERE id = $3`,
		s.tableName(),
		s.col("requests_this_month"), s.col("requests_this_month"),
		s.col("last_reset_date"), s.col("updated_at"))
	now := time.Now()
	_, err := s.DB.ExecContext(ctx, query, now, now, id)
	return err
}

// One statement, not a loop: a short context would drop the later increments of
// a batch billing every sub-operation.
func (s *SQLApiKeyStore) IncrementMonthlyRequestsBy(ctx context.Context, id int64, n int) error {
	if n <= 0 {
		return nil
	}
	query := fmt.Sprintf(`UPDATE %s SET %s = %s + $1, %s = $2, %s = $3 WHERE id = $4`,
		s.tableName(),
		s.col("requests_this_month"), s.col("requests_this_month"),
		s.col("last_reset_date"), s.col("updated_at"))
	now := time.Now()
	_, err := s.DB.ExecContext(ctx, query, n, now, now, id)
	return err
}

func (s *SQLApiKeyStore) RegenerateKey(ctx context.Context, id int64) (string, error) {
	newKey, err := GenerateAPIKey()
	if err != nil {
		return "", fmt.Errorf("generate API key: %w", err)
	}
	newHash := HashAPIKey(newKey)
	// Same storage rule as Create.
	placeholder, err := NewKeyPlaceholder()
	if err != nil {
		return "", err
	}
	query := fmt.Sprintf(`UPDATE %s SET key = $1, %s = $2, %s = $3, %s = $4 WHERE id = $5`,
		s.tableName(), s.col("key_hash"), s.col("key_prefix"), s.col("updated_at"))
	_, err = s.DB.ExecContext(ctx, query, placeholder, newHash, APIKeyPrefix(newKey), time.Now(), id)
	if err != nil {
		return "", err
	}
	return newKey, nil
}
