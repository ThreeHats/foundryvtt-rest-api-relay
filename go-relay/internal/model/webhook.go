package model

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Subscribable outbound webhook events. See internal/service/webhook_dispatcher.go
// for the mapping onto SSE fan-out and connection callbacks.
const (
	WebhookEventRoll        = "roll"
	WebhookEventChat        = "chat"
	WebhookEventCombatStart = "combat-start"
	WebhookEventCombatEnd   = "combat-end"
	WebhookEventHPChange    = "hp-change"
	WebhookEventConnect     = "connect"
	WebhookEventDisconnect  = "disconnect"
)

var ValidWebhookEvents = []string{
	WebhookEventRoll,
	WebhookEventChat,
	WebhookEventCombatStart,
	WebhookEventCombatEnd,
	WebhookEventHPChange,
	WebhookEventConnect,
	WebhookEventDisconnect,
}

func IsValidWebhookEvent(name string) bool {
	return slices.Contains(ValidWebhookEvents, name)
}

// ValidateWebhookEvents returns the first bad event name, or "".
func ValidateWebhookEvents(events []string) string {
	for _, e := range events {
		if !IsValidWebhookEvent(e) {
			return e
		}
	}
	return ""
}

// Webhook is an outbound registration: a URL that receives signed POST callbacks
// for subscribed events on the account's Foundry clients.
//
// EVERY field carries json:"-", and every new one must too. The row holds the
// signing secret, the creating key, the client binding, and LastError (a body
// from the destination), so a stray WriteJSON(w, wh) must write {} and leak
// nothing. handler/webhooks.go builds the API view by hand.
//
// Secret is the HMAC-SHA256 signing key, returned to the caller once at creation
// and never listed. The relay must recover the plaintext to sign each delivery,
// so it is encrypted (AES-256-GCM, SecretIv/SecretTag) rather than hashed.
// Pre-migration rows hold plaintext with an empty SecretIv; readers accept both.
type Webhook struct {
	ID     int64 `db:"id" json:"-"`
	UserID int64 `db:"userId" json:"-"`
	// The creating scoped key. Deliveries stop while it is disabled, expired,
	// deleted, narrowed, or de-scoped, and only it can manage this registration.
	// NULL marks a legacy master-key webhook: the migrations disable it, and no
	// key can manage it.
	ApiKeyID sql.NullInt64 `db:"apiKeyId" json:"-"`
	// The creating key's binding, copied at registration; empty means every client
	// on the account. The dispatcher also reads the key's CURRENT binding, so this
	// copy can never widen what a narrowed key delivers.
	ScopedClientIDs     string         `db:"scopedClientIds" json:"-"`
	URL                 string         `db:"url" json:"-"`
	Events              string         `db:"events" json:"-"` // comma-separated. Use GetEvents()
	Label               string         `db:"label" json:"-"`
	Secret              string         `db:"secret" json:"-"`
	SecretIv            string         `db:"secretIv" json:"-"`
	SecretTag           string         `db:"secretTag" json:"-"`
	Enabled             bool           `db:"enabled" json:"-"`
	ConsecutiveFailures int            `db:"consecutiveFailures" json:"-"`
	LastStatus          sql.NullInt64  `db:"lastStatus" json:"-"`
	LastError           sql.NullString `db:"lastError" json:"-"`
	LastDeliveryAt      *SQLiteTime    `db:"lastDeliveryAt" json:"-"`
	CreatedAt           SQLiteTime     `db:"createdAt" json:"-"`
	UpdatedAt           SQLiteTime     `db:"updatedAt" json:"-"`
}

func (w *Webhook) GetEvents() []string {
	return ParseScopes(w.Events) // same comma-separated storage format as key scopes
}

func (w *Webhook) SetEvents(events []string) {
	w.Events = strings.Join(events, ",")
}

func (w *Webhook) MatchesEvent(event string) bool {
	return slices.Contains(w.GetEvents(), event)
}

func (w *Webhook) GetScopedClientIDs() []string {
	return ParseScopes(w.ScopedClientIDs)
}

func (w *Webhook) SetScopedClientIDs(ids []string) {
	w.ScopedClientIDs = strings.Join(ids, ",")
}

// MatchesClient: an empty binding matches every client on the account.
func (w *Webhook) MatchesClient(clientID string) bool {
	ids := w.GetScopedClientIDs()
	return len(ids) == 0 || slices.Contains(ids, clientID)
}

// GenerateWebhookSecret returns "whsec_" plus 32 random bytes as hex. The prefix
// stops the string being mistaken for an API key.
func GenerateWebhookSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "whsec_" + hex.EncodeToString(b), nil
}

type WebhookStore interface {
	Create(ctx context.Context, wh *Webhook) error
	FindByID(ctx context.Context, id int64) (*Webhook, error)
	FindAllByUser(ctx context.Context, userID int64) ([]*Webhook, error)
	FindEnabledByUser(ctx context.Context, userID int64) ([]*Webhook, error)
	// Spans every user; startup uses it to warm the dispatcher's needs cache.
	// Each row holds UserID and Events only, the two columns that the cache
	// reads: a full row of each webhook of each account is too much for one read.
	FindAllEnabled(ctx context.Context) ([]*Webhook, error)
	// UpdateFields writes only the columns that f names. The dispatcher writes
	// the delivery columns and the auto-disable at the same time as a caller
	// edits a webhook, and a write of the full row would put the values back
	// that the caller read. Thus the store has no write of the full row.
	UpdateFields(ctx context.Context, id int64, f WebhookFields) error
	Delete(ctx context.Context, id int64) error
	DeleteByApiKey(ctx context.Context, apiKeyID int64) (int64, error)
	// The user's rows with apiKeyId set, for a master-key regeneration.
	DeleteKeyBoundByUser(ctx context.Context, userID int64) (int64, error)
	DeleteAllByUser(ctx context.Context, userID int64) (int64, error)
	RecordSuccess(ctx context.Context, id int64, status int) error
	// RecordFailure disables the webhook at disableAfter, and reports whether THIS
	// call did so.
	RecordFailure(ctx context.Context, id int64, status int, errMsg string, disableAfter int) (bool, error)
}

// WebhookFields names the columns that one edit changes. A nil pointer leaves
// its column as it is.
type WebhookFields struct {
	URL     *string
	Events  *string
	Label   *string
	Enabled *bool
	// ResetFailures sets the failure count to zero and clears the last error,
	// for a webhook that the caller enables again.
	ResetFailures bool
}

type SQLWebhookStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLWebhookStore) tableName() string {
	if s.DBType == "sqlite" {
		return "Webhooks"
	}
	return `"Webhooks"`
}

func (s *SQLWebhookStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLWebhookStore) Create(ctx context.Context, wh *Webhook) error {
	now := time.Now()
	query := fmt.Sprintf(`INSERT INTO %s (%s, %s, %s, url, events, label, secret, %s, %s, enabled,
		%s, %s, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		s.tableName(),
		s.col("user_id"), s.col("api_key_id"), s.col("scoped_client_ids"),
		s.col("secret_iv"), s.col("secret_tag"),
		s.col("consecutive_failures"), s.col("created_at"), s.col("updated_at"))

	if s.DBType != "sqlite" {
		query += " RETURNING id"
		err := s.DB.QueryRowContext(ctx, query,
			wh.UserID, wh.ApiKeyID, wh.ScopedClientIDs, wh.URL, wh.Events, wh.Label,
			wh.Secret, wh.SecretIv, wh.SecretTag, wh.Enabled,
			wh.ConsecutiveFailures, now, now,
		).Scan(&wh.ID)
		if err != nil {
			return err
		}
		wh.CreatedAt = NewSQLiteTime(now)
		wh.UpdatedAt = NewSQLiteTime(now)
		return nil
	}

	result, err := s.DB.ExecContext(ctx, query,
		wh.UserID, wh.ApiKeyID, wh.ScopedClientIDs, wh.URL, wh.Events, wh.Label,
		wh.Secret, wh.SecretIv, wh.SecretTag, wh.Enabled,
		wh.ConsecutiveFailures, now, now)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	wh.ID = id
	wh.CreatedAt = NewSQLiteTime(now)
	wh.UpdatedAt = NewSQLiteTime(now)
	return nil
}

func (s *SQLWebhookStore) FindByID(ctx context.Context, id int64) (*Webhook, error) {
	var wh Webhook
	err := s.DB.GetContext(ctx, &wh, fmt.Sprintf("SELECT * FROM %s WHERE id = $1", s.tableName()), id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &wh, err
}

func (s *SQLWebhookStore) FindAllByUser(ctx context.Context, userID int64) ([]*Webhook, error) {
	var whs []*Webhook
	err := s.DB.SelectContext(ctx, &whs,
		fmt.Sprintf("SELECT * FROM %s WHERE %s = $1 ORDER BY id ASC", s.tableName(), s.col("user_id")), userID)
	if whs == nil {
		whs = []*Webhook{}
	}
	return whs, err
}

func (s *SQLWebhookStore) FindEnabledByUser(ctx context.Context, userID int64) ([]*Webhook, error) {
	var whs []*Webhook
	err := s.DB.SelectContext(ctx, &whs,
		fmt.Sprintf("SELECT * FROM %s WHERE %s = $1 AND enabled = %s ORDER BY id ASC",
			s.tableName(), s.col("user_id"), s.boolTrue()), userID)
	if whs == nil {
		whs = []*Webhook{}
	}
	return whs, err
}

func (s *SQLWebhookStore) FindAllEnabled(ctx context.Context) ([]*Webhook, error) {
	var whs []*Webhook
	err := s.DB.SelectContext(ctx, &whs,
		fmt.Sprintf("SELECT %s, events FROM %s WHERE enabled = %s", s.col("user_id"), s.tableName(), s.boolTrue()))
	if whs == nil {
		whs = []*Webhook{}
	}
	return whs, err
}

// SQLite stores a boolean as INTEGER 0/1; Postgres has a real BOOLEAN.
func (s *SQLWebhookStore) boolTrue() string {
	if s.DBType == "sqlite" {
		return "1"
	}
	return "TRUE"
}

func (s *SQLWebhookStore) UpdateFields(ctx context.Context, id int64, f WebhookFields) error {
	sets := []string{}
	args := []any{}
	set := func(column string, value any) {
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
	}
	if f.URL != nil {
		set("url", *f.URL)
	}
	if f.Events != nil {
		set("events", *f.Events)
	}
	if f.Label != nil {
		set("label", *f.Label)
	}
	if f.Enabled != nil {
		set("enabled", *f.Enabled)
	}
	if f.ResetFailures {
		sets = append(sets, s.col("consecutive_failures")+" = 0", s.col("last_error")+" = NULL")
	}
	if len(sets) == 0 {
		return nil
	}
	set(s.col("updated_at"), time.Now())
	args = append(args, id)
	query := fmt.Sprintf("UPDATE %s SET %s WHERE id = $%d", s.tableName(), strings.Join(sets, ", "), len(args))
	_, err := s.DB.ExecContext(ctx, query, args...)
	return err
}

func (s *SQLWebhookStore) Delete(ctx context.Context, id int64) error {
	_, err := s.DB.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE id = $1", s.tableName()), id)
	return err
}

func (s *SQLWebhookStore) DeleteByApiKey(ctx context.Context, apiKeyID int64) (int64, error) {
	result, err := s.DB.ExecContext(ctx,
		fmt.Sprintf("DELETE FROM %s WHERE %s = $1", s.tableName(), s.col("api_key_id")), apiKeyID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *SQLWebhookStore) DeleteKeyBoundByUser(ctx context.Context, userID int64) (int64, error) {
	result, err := s.DB.ExecContext(ctx,
		fmt.Sprintf("DELETE FROM %s WHERE %s = $1 AND %s IS NOT NULL",
			s.tableName(), s.col("user_id"), s.col("api_key_id")), userID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *SQLWebhookStore) DeleteAllByUser(ctx context.Context, userID int64) (int64, error) {
	result, err := s.DB.ExecContext(ctx,
		fmt.Sprintf("DELETE FROM %s WHERE %s = $1", s.tableName(), s.col("user_id")), userID)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func (s *SQLWebhookStore) RecordSuccess(ctx context.Context, id int64, status int) error {
	now := time.Now()
	query := fmt.Sprintf(`UPDATE %s SET %s = 0, %s = $1, %s = NULL, %s = $2, %s = $3 WHERE id = $4`,
		s.tableName(),
		s.col("consecutive_failures"), s.col("last_status"), s.col("last_error"),
		s.col("last_delivery_at"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, status, now, now, id)
	return err
}

func (s *SQLWebhookStore) RecordFailure(ctx context.Context, id int64, status int, errMsg string, disableAfter int) (bool, error) {
	now := time.Now()
	failCol := s.col("consecutive_failures")
	query := fmt.Sprintf(`UPDATE %s SET %s = %s + 1, %s = $1, %s = $2, %s = $3, %s = $4 WHERE id = $5`,
		s.tableName(),
		failCol, failCol, s.col("last_status"), s.col("last_error"),
		s.col("last_delivery_at"), s.col("updated_at"))
	var lastStatus sql.NullInt64
	if status > 0 {
		lastStatus = sql.NullInt64{Int64: int64(status), Valid: true}
	}
	if _, err := s.DB.ExecContext(ctx, query, lastStatus, errMsg, now, now, id); err != nil {
		return false, err
	}

	// A separate UPDATE keeps the SQL portable across both backends, and
	// RowsAffected tells whether THIS call flipped the flag.
	disableQuery := fmt.Sprintf(`UPDATE %s SET enabled = %s, %s = $1 WHERE id = $2 AND enabled = %s AND %s >= $3`,
		s.tableName(), s.boolFalse(), s.col("updated_at"), s.boolTrue(), failCol)
	result, err := s.DB.ExecContext(ctx, disableQuery, now, id, disableAfter)
	if err != nil {
		return false, err
	}
	n, _ := result.RowsAffected()
	return n > 0, nil
}

func (s *SQLWebhookStore) boolFalse() string {
	if s.DBType == "sqlite" {
		return "0"
	}
	return "FALSE"
}
