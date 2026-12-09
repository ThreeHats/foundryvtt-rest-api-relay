package model

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// HashAPIKey is what the Users table stores. The plaintext of an account key
// exists only in memory while the relay makes the key, and no response holds
// it. SHA-256 rather than bcrypt: the input
// is already a 256-bit random token, so there is nothing to brute-force, and
// this runs on every authenticated request.
func HashAPIKey(plaintext string) string {
	if plaintext == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

type SQLiteTime struct {
	Time  time.Time
	Valid bool
}

func (t *SQLiteTime) Scan(src any) error {
	if src == nil {
		t.Valid = false
		return nil
	}
	switch v := src.(type) {
	case time.Time:
		t.Time = v
		t.Valid = true
	case string:
		if v == "" {
			t.Valid = false
			return nil
		}
		// A raw time.Time bound by some paths reaches SQLite via time.Time.String(),
		// whose " m=+..." monotonic suffix time.Parse rejects as extra text.
		if i := strings.Index(v, " m="); i >= 0 {
			v = strings.TrimSpace(v[:i])
		}
		// Read as UTC to match Value(), so a round trip does not shift.
		layouts := []string{
			"2006-01-02 15:04:05", // canonical Value() output (UTC)
			time.RFC3339Nano,
			time.RFC3339,
			"2006-01-02 15:04:05.999999999 -0700 MST", // Go time.Time.String()
			"2006-01-02 15:04:05 -0700 MST",
			"2006-01-02 15:04:05.999999999 -07:00", // legacy Sequelize (Node backend)
			"2006-01-02 15:04:05 -07:00",
			"2006-01-02", // date only
		}
		var parsed time.Time
		var err error
		for _, layout := range layouts {
			if parsed, err = time.Parse(layout, v); err == nil {
				break
			}
		}
		if err != nil {
			t.Valid = false
			return nil
		}
		t.Time = parsed
		t.Valid = true
	default:
		t.Valid = false
	}
	return nil
}

// Value forces UTC. Format() would use the value's own zone while Scan() reads
// a bare timestamp as UTC, so a local time would silently shift on the round
// trip and a pairing code would look instantly "expired" outside UTC.
func (t SQLiteTime) Value() (driver.Value, error) {
	if !t.Valid {
		return nil, nil
	}
	return t.Time.UTC().Format("2006-01-02 15:04:05"), nil
}

// MarshalJSON emits an ISO 8601 string, or null. The default struct shape
// {"Time":...,"Valid":...} is unreadable by new Date() in the frontend.
func (t SQLiteTime) MarshalJSON() ([]byte, error) {
	if !t.Valid {
		return []byte("null"), nil
	}
	formatted := t.Time.UTC().Format(time.RFC3339)
	return []byte(`"` + formatted + `"`), nil
}

func (t *SQLiteTime) UnmarshalJSON(data []byte) error {
	s := string(data)
	if s == "null" || s == `""` {
		t.Valid = false
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	parsed, err := time.Parse(time.RFC3339, s)
	if err != nil {
		parsed, err = time.Parse("2006-01-02 15:04:05", s)
	}
	if err != nil {
		t.Valid = false
		return nil
	}
	t.Time = parsed
	t.Valid = true
	return nil
}

func NewSQLiteTime(t time.Time) SQLiteTime {
	return SQLiteTime{Time: t, Valid: true}
}

// LooseBool scans int64, []byte, string, bool or nil; anything but 1, "1",
// "true" and true is false. It guards SQLite columns where a binding bug can
// leave a string or timestamp, which the standard bool scanner errors on.
type LooseBool bool

func (b *LooseBool) Scan(src any) error {
	if src == nil {
		*b = false
		return nil
	}
	switch v := src.(type) {
	case bool:
		*b = LooseBool(v)
	case int64:
		*b = v != 0
	case float64:
		*b = v != 0
	case []byte:
		s := string(v)
		*b = s == "1" || s == "true" || s == "TRUE" || s == "True"
	case string:
		*b = v == "1" || v == "true" || v == "TRUE" || v == "True"
	default:
		*b = false
	}
	return nil
}

func (b LooseBool) Value() (driver.Value, error) {
	if bool(b) {
		return int64(1), nil
	}
	return int64(0), nil
}

func (b LooseBool) MarshalJSON() ([]byte, error) {
	if bool(b) {
		return []byte("true"), nil
	}
	return []byte("false"), nil
}

func (b *LooseBool) UnmarshalJSON(data []byte) error {
	s := string(data)
	*b = LooseBool(s == "true" || s == "1")
	return nil
}

// db tags are camelCase to match the Sequelize-created columns; col() maps them
// for PostgreSQL.
type User struct {
	ID       int64  `db:"id" json:"id"`
	Email    string `db:"email" json:"email"`
	Password string `db:"password" json:"-"`
	// TRANSIENT (db:"-"): holds a new account key until Create or Update hashes
	// it into APIKeyHash. No response returns it.
	APIKey string `db:"-" json:"-"`
	// The only key material in the DB; a lookup hashes its input to match it.
	APIKeyHash                 sql.NullString `db:"apiKeyHash" json:"-"`
	RequestsThisMonth          int            `db:"requestsThisMonth" json:"requestsThisMonth"`
	RequestsToday              int            `db:"requestsToday" json:"requestsToday"`
	LastRequestDate            *SQLiteTime    `db:"lastRequestDate" json:"-"`
	StripeCustomerID           sql.NullString `db:"stripeCustomerId" json:"-"`
	SubscriptionStatus         sql.NullString `db:"subscriptionStatus" json:"subscriptionStatus"`
	SubscriptionID             sql.NullString `db:"subscriptionId" json:"-"`
	SubscriptionEndsAt         *SQLiteTime    `db:"subscriptionEndsAt" json:"-"`
	MaxHeadlessSessions        sql.NullInt64  `db:"maxHeadlessSessions" json:"-"`
	EmailVerified              bool           `db:"emailVerified" json:"emailVerified"`
	VerificationTokenHash      sql.NullString `db:"verificationTokenHash" json:"-"`
	VerificationTokenExpiresAt *SQLiteTime    `db:"verificationTokenExpiresAt" json:"-"`
	Role                       string         `db:"role" json:"role"`
	Disabled                   bool           `db:"disabled" json:"disabled"`
	APIKeyRotationRequired     bool           `db:"apiKeyRotationRequired" json:"apiKeyRotationRequired"`
	LastUsedAt                 *SQLiteTime    `db:"lastUsedAt" json:"lastUsedAt"`
	CreatedAt                  SQLiteTime     `db:"createdAt" json:"createdAt"`
	UpdatedAt                  SQLiteTime     `db:"updatedAt" json:"updatedAt"`
}

func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}

func (u *User) GetSubscriptionStatus() string {
	if u.SubscriptionStatus.Valid {
		return u.SubscriptionStatus.String
	}
	return "free"
}

func GenerateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate API key: %w", err)
	}
	return hex.EncodeToString(b), nil
}

type UserStore interface {
	FindByID(ctx context.Context, id int64) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	// Looks a user up by the hash of the master key. The plaintext master key is
	// not a credential, thus no store method accepts one.
	FindByAPIKeyHash(ctx context.Context, hash string) (*User, error)
	FindByStripeCustomerID(ctx context.Context, customerID string) (*User, error)
	FindAllPaginated(ctx context.Context, offset, limit int) ([]*User, int64, error)
	FindFilteredPaginated(ctx context.Context, q UserQuery) ([]*User, int64, error)
	Create(ctx context.Context, user *User) error
	// Update writes the account columns of the row. It does not write the
	// request counts, the Stripe customer or the subscription columns.
	Update(ctx context.Context, user *User) error
	ApplySubscriptionState(ctx context.Context, read *User, next SubscriptionState) (bool, error)
	SetStripeCustomerID(ctx context.Context, id int64, oldCustomerID, customerID string) (bool, error)
	SetSubscriptionStatus(ctx context.Context, id int64, status string) error
	Delete(ctx context.Context, id int64) error
	SetDisabled(ctx context.Context, id int64, disabled bool) error
	SetRole(ctx context.Context, id int64, role string) error
	IncrementRequests(ctx context.Context, id int64) error
	IncrementRequestsBy(ctx context.Context, id int64, count int) error
	UpdateLastUsed(ctx context.Context, id int64) error
	ResetMonthlyRequests(ctx context.Context) error
	ResetDailyRequests(ctx context.Context) error
}

type SQLUserStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLUserStore) tableName() string {
	if s.DBType == "sqlite" {
		return "Users"
	}
	return `"Users"`
}

func (s *SQLUserStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLUserStore) FindByID(ctx context.Context, id int64) (*User, error) {
	var user User
	err := s.DB.GetContext(ctx, &user, fmt.Sprintf("SELECT * FROM %s WHERE id = $1", s.tableName()), id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

func (s *SQLUserStore) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := s.DB.GetContext(ctx, &user, fmt.Sprintf("SELECT * FROM %s WHERE email = $1", s.tableName()), email)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

func (s *SQLUserStore) FindByAPIKeyHash(ctx context.Context, hash string) (*User, error) {
	if hash == "" {
		return nil, nil
	}
	var user User
	err := s.DB.GetContext(ctx, &user,
		fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", s.tableName(), s.col("api_key_hash")),
		hash)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

func (s *SQLUserStore) FindByStripeCustomerID(ctx context.Context, customerID string) (*User, error) {
	var user User
	err := s.DB.GetContext(ctx, &user, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", s.tableName(), s.col("stripe_customer_id")), customerID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &user, err
}

func (s *SQLUserStore) Create(ctx context.Context, user *User) error {
	now := time.Now()
	status := "free"
	if user.SubscriptionStatus.Valid {
		status = user.SubscriptionStatus.String
	}

	role := user.Role
	if role == "" {
		role = "user"
	}

	// The plaintext lives only on the transient APIKey field, never in the DB.
	if user.APIKey != "" {
		user.APIKeyHash = sql.NullString{String: HashAPIKey(user.APIKey), Valid: true}
	}

	if s.DBType == "sqlite" {
		query := fmt.Sprintf(`INSERT INTO Users (email, password, %s, %s, %s, %s, %s, %s, %s, role, disabled, %s, %s, %s)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
			s.col("api_key_hash"), s.col("requests_this_month"), s.col("requests_today"),
			s.col("subscription_status"), s.col("email_verified"),
			s.col("verification_token_hash"), s.col("verification_token_expires_at"),
			s.col("api_key_rotation_required"),
			s.col("created_at"), s.col("updated_at"))
		result, err := s.DB.ExecContext(ctx, query,
			user.Email, user.Password, user.APIKeyHash, user.RequestsThisMonth, user.RequestsToday, status,
			user.EmailVerified, user.VerificationTokenHash, user.VerificationTokenExpiresAt,
			role, user.Disabled, user.APIKeyRotationRequired,
			now, now)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		user.ID = id
		user.Role = role
		user.CreatedAt = NewSQLiteTime(now)
		user.UpdatedAt = NewSQLiteTime(now)
		return nil
	}

	query := fmt.Sprintf(`INSERT INTO %s (email, password, %s, %s, %s, %s, %s, %s, %s, role, disabled, %s, %s, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14) RETURNING id`,
		s.tableName(),
		s.col("api_key_hash"), s.col("requests_this_month"), s.col("requests_today"),
		s.col("subscription_status"), s.col("email_verified"),
		s.col("verification_token_hash"), s.col("verification_token_expires_at"),
		s.col("api_key_rotation_required"),
		s.col("created_at"), s.col("updated_at"))
	if err := s.DB.QueryRowContext(ctx, query,
		user.Email, user.Password, user.APIKeyHash, user.RequestsThisMonth, user.RequestsToday, status,
		user.EmailVerified, user.VerificationTokenHash, user.VerificationTokenExpiresAt,
		role, user.Disabled, user.APIKeyRotationRequired,
		now, now,
	).Scan(&user.ID); err != nil {
		return err
	}
	user.Role = role
	return nil
}

func (s *SQLUserStore) Update(ctx context.Context, user *User) error {
	user.UpdatedAt = NewSQLiteTime(time.Now())
	if user.Role == "" {
		user.Role = "user"
	}
	// Re-derived every update, so a caller rotating user.APIKey needs no extra step.
	if user.APIKey != "" {
		user.APIKeyHash = sql.NullString{String: HashAPIKey(user.APIKey), Valid: true}
	}
	// requestsThisMonth, requestsToday and lastRequestDate are not in the
	// list. The caller holds an old read of the row, and a write of those
	// columns would erase the requests counted since that read.
	//
	// stripeCustomerId, subscriptionStatus, subscriptionId and
	// subscriptionEndsAt are not in the list for the same reason: a Stripe
	// event can write them between the read and this write. Only
	// ApplySubscriptionState, SetStripeCustomerID and SetSubscriptionStatus
	// write them.
	query := fmt.Sprintf(`UPDATE %s SET email=$1, password=$2, %s=$3,
		%s=$4, %s=$5,
		%s=$6, %s=$7, %s=$8,
		role=$9, disabled=$10, %s=$11
		WHERE id=$12`,
		s.tableName(),
		s.col("api_key_hash"),
		s.col("max_headless_sessions"), s.col("updated_at"),
		s.col("email_verified"), s.col("verification_token_hash"),
		s.col("verification_token_expires_at"),
		s.col("api_key_rotation_required"))
	_, err := s.DB.ExecContext(ctx, query,
		user.Email, user.Password, user.APIKeyHash,
		user.MaxHeadlessSessions, user.UpdatedAt,
		user.EmailVerified, user.VerificationTokenHash, user.VerificationTokenExpiresAt,
		user.Role, user.Disabled, user.APIKeyRotationRequired,
		user.ID)
	return err
}

// SubscriptionState is the set of user columns that a Stripe event can change.
type SubscriptionState struct {
	Status         sql.NullString
	SubscriptionID sql.NullString
	EndsAt         *SQLiteTime
}

// ApplySubscriptionState writes the subscription columns, and no other column.
// Stripe can send events to more than one relay instance at the same time.
// Thus the write applies only when the status and the subscription ID of the
// row are the same as in read, the row that gave the decision. The result is
// false when the write changed no row: the caller must read the row and
// decide again.
//
// The end of the period is not in the compare. SQLite holds the column as
// text, and rows from older versions have other time formats, thus a compare
// of the text could fail for a row that did not change, each time. An old end
// that this write puts back does not stay: after each write the webhook
// handler gets the subscription from Stripe again and compares the end.
func (s *SQLUserStore) ApplySubscriptionState(ctx context.Context, read *User, next SubscriptionState) (bool, error) {
	query := fmt.Sprintf(`UPDATE %s SET %s=$1, %s=$2, %s=$3, %s=$4
		WHERE id=$5
		AND COALESCE(%s, '') = $6
		AND COALESCE(%s, '') = $7`,
		s.tableName(),
		s.col("subscription_status"), s.col("subscription_id"),
		s.col("subscription_ends_at"), s.col("updated_at"),
		s.col("subscription_status"), s.col("subscription_id"))
	result, err := s.DB.ExecContext(ctx, query,
		next.Status, next.SubscriptionID, next.EndsAt, NewSQLiteTime(time.Now()),
		read.ID, read.SubscriptionStatus.String, read.SubscriptionID.String)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

// SetStripeCustomerID writes the Stripe customer of the account, and no other
// column. The caller can hold an old read of the row, and a full-row write
// would put old subscription columns back. The write applies only when the
// row still has oldCustomerID, where the empty string means no customer.
// The result is false when a different request changed the customer first:
// the caller must read the row and use the customer that it has.
func (s *SQLUserStore) SetStripeCustomerID(ctx context.Context, id int64, oldCustomerID, customerID string) (bool, error) {
	query := fmt.Sprintf(`UPDATE %s SET %s=$1, %s=$2 WHERE id=$3 AND COALESCE(%s, '') = $4`,
		s.tableName(), s.col("stripe_customer_id"), s.col("updated_at"), s.col("stripe_customer_id"))
	result, err := s.DB.ExecContext(ctx, query, customerID, NewSQLiteTime(time.Now()), id, oldCustomerID)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

// SetSubscriptionStatus writes the subscription status of the account, and no
// other column. It is for an operator who sets the status in the admin panel.
// The Stripe customer and the subscription ID of the row stay as they are.
func (s *SQLUserStore) SetSubscriptionStatus(ctx context.Context, id int64, status string) error {
	query := fmt.Sprintf(`UPDATE %s SET %s=$1, %s=$2 WHERE id=$3`,
		s.tableName(), s.col("subscription_status"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, status, NewSQLiteTime(time.Now()), id)
	return err
}

func (s *SQLUserStore) FindAllPaginated(ctx context.Context, offset, limit int) ([]*User, int64, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	users := []*User{}
	query := fmt.Sprintf(`SELECT * FROM %s ORDER BY id ASC LIMIT $1 OFFSET $2`, s.tableName())
	if err := s.DB.SelectContext(ctx, &users, query, limit, offset); err != nil {
		return nil, 0, err
	}
	var total int64
	if err := s.DB.GetContext(ctx, &total, fmt.Sprintf(`SELECT COUNT(*) FROM %s`, s.tableName())); err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

// Pointer bools are tri-state: nil means "no filter".
type UserQuery struct {
	Search           string
	Role             string
	Disabled         *bool
	EmailVerified    *bool
	RotationRequired *bool
	Subscription     string
	SortBy           string
	SortDesc         bool
	Offset           int
	Limit            int
}

// Sort keys are never interpolated into SQL; only values from this map are.
var userSortColumns = map[string]string{
	"id":                     "id",
	"email":                  "email",
	"role":                   "role",
	"disabled":               "disabled",
	"emailVerified":          "email_verified",
	"apiKeyRotationRequired": "api_key_rotation_required",
	"subscriptionStatus":     "subscription_status",
	"requestsToday":          "requests_today",
	"requestsThisMonth":      "requests_this_month",
	"createdAt":              "created_at",
}

// FindFilteredPaginated binds every user-supplied value as a parameter; only
// whitelisted column names are interpolated.
func (s *SQLUserStore) FindFilteredPaginated(ctx context.Context, q UserQuery) ([]*User, int64, error) {
	limit := q.Limit
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	offset := q.Offset
	if offset < 0 {
		offset = 0
	}

	where := []string{}
	args := []any{}
	ph := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	if q.Search != "" {
		pattern := "%" + strings.ToLower(q.Search) + "%"
		where = append(where, fmt.Sprintf("(LOWER(email) LIKE %s OR CAST(id AS TEXT) LIKE %s)", ph(pattern), ph(pattern)))
	}
	if q.Role != "" {
		where = append(where, "role = "+ph(q.Role))
	}
	if q.Disabled != nil {
		where = append(where, "disabled = "+ph(*q.Disabled))
	}
	if q.EmailVerified != nil {
		where = append(where, s.col("email_verified")+" = "+ph(*q.EmailVerified))
	}
	if q.RotationRequired != nil {
		where = append(where, s.col("api_key_rotation_required")+" = "+ph(*q.RotationRequired))
	}
	if q.Subscription != "" {
		col := s.col("subscription_status")
		if q.Subscription == "free" {
			where = append(where, "("+col+" = "+ph("free")+" OR "+col+" IS NULL)")
		} else {
			where = append(where, col+" = "+ph(q.Subscription))
		}
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", s.tableName(), whereSQL)
	if err := s.DB.GetContext(ctx, &total, countQuery, args...); err != nil {
		return nil, 0, err
	}

	sortCol := userSortColumns[q.SortBy]
	if sortCol == "" {
		sortCol = "id"
	}
	dir := "ASC"
	if q.SortDesc {
		dir = "DESC"
	}
	orderSQL := fmt.Sprintf(" ORDER BY %s %s", s.col(sortCol), dir)
	if sortCol != "id" {
		orderSQL += ", id ASC"
	}

	listQuery := fmt.Sprintf("SELECT * FROM %s%s%s LIMIT %s OFFSET %s",
		s.tableName(), whereSQL, orderSQL, ph(limit), ph(offset))
	users := []*User{}
	if err := s.DB.SelectContext(ctx, &users, listQuery, args...); err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (s *SQLUserStore) SetDisabled(ctx context.Context, id int64, disabled bool) error {
	query := fmt.Sprintf(`UPDATE %s SET disabled=$1, %s=$2 WHERE id=$3`,
		s.tableName(), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, disabled, time.Now(), id)
	return err
}

func (s *SQLUserStore) SetRole(ctx context.Context, id int64, role string) error {
	if role == "" {
		role = "user"
	}
	query := fmt.Sprintf(`UPDATE %s SET role=$1, %s=$2 WHERE id=$3`,
		s.tableName(), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, role, time.Now(), id)
	return err
}

func (s *SQLUserStore) Delete(ctx context.Context, id int64) error {
	_, err := s.DB.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE id = $1", s.tableName()), id)
	return err
}

func (s *SQLUserStore) UpdateLastUsed(ctx context.Context, id int64) error {
	query := fmt.Sprintf("UPDATE %s SET %s = $1 WHERE id = $2",
		s.tableName(), s.col("last_used_at"))
	_, err := s.DB.ExecContext(ctx, query, NewSQLiteTime(time.Now()), id)
	return err
}

func (s *SQLUserStore) IncrementRequests(ctx context.Context, id int64) error {
	query := fmt.Sprintf(`UPDATE %s SET %s = %s + 1,
		%s = %s + 1, %s = $1, %s = $2 WHERE id = $3`,
		s.tableName(),
		s.col("requests_this_month"), s.col("requests_this_month"),
		s.col("requests_today"), s.col("requests_today"),
		s.col("last_request_date"), s.col("updated_at"))
	now := time.Now()
	_, err := s.DB.ExecContext(ctx, query, now, now, id)
	return err
}

func (s *SQLUserStore) IncrementRequestsBy(ctx context.Context, id int64, count int) error {
	query := fmt.Sprintf(`UPDATE %s SET %s = %s + $1,
		%s = %s + $1, %s = $2, %s = $3 WHERE id = $4`,
		s.tableName(),
		s.col("requests_this_month"), s.col("requests_this_month"),
		s.col("requests_today"), s.col("requests_today"),
		s.col("last_request_date"), s.col("updated_at"))
	now := time.Now()
	_, err := s.DB.ExecContext(ctx, query, count, now, now, id)
	return err
}

func (s *SQLUserStore) ResetMonthlyRequests(ctx context.Context) error {
	query := fmt.Sprintf(`UPDATE %s SET %s = 0, %s = 0, %s = $1`,
		s.tableName(), s.col("requests_this_month"), s.col("requests_today"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, time.Now())
	return err
}

func (s *SQLUserStore) ResetDailyRequests(ctx context.Context) error {
	query := fmt.Sprintf(`UPDATE %s SET %s = 0, %s = $1`,
		s.tableName(), s.col("requests_today"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, time.Now())
	return err
}

// AdminPasswordResetStore records which ADMIN_PASSWORD_RESET value the relay
// applied to an account. The relay must apply one value one time only: a second
// apply at the next start would undo a password change from the dashboard.
//
// The record is a row in SchemaMigrations, which holds the other things that
// the relay does one time. Its name ends with a bcrypt hash of the value, never
// the value.
type AdminPasswordResetStore interface {
	// AppliedHash gives the hash of the value applied last, or "" for none.
	AppliedHash(ctx context.Context, userID int64) (string, error)
	SetAppliedHash(ctx context.Context, userID int64, hash string) error
	// Forget removes the record of the account. Call it when the account is
	// deleted.
	Forget(ctx context.Context, userID int64) error
}

type SQLAdminPasswordResetStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLAdminPasswordResetStore) tableName() string {
	if s.DBType == "sqlite" {
		return "SchemaMigrations"
	}
	return `"SchemaMigrations"`
}

func adminPasswordResetPrefix(userID int64) string {
	return fmt.Sprintf("admin-password-reset:%d:", userID)
}

func (s *SQLAdminPasswordResetStore) AppliedHash(ctx context.Context, userID int64) (string, error) {
	prefix := adminPasswordResetPrefix(userID)
	var names []string
	query := fmt.Sprintf(`SELECT name FROM %s WHERE name LIKE $1`, s.tableName())
	if err := s.DB.SelectContext(ctx, &names, query, prefix+"%"); err != nil {
		return "", err
	}
	if len(names) == 0 {
		return "", nil
	}
	return strings.TrimPrefix(names[0], prefix), nil
}

// SetAppliedHash replaces the record of the account. Call it after the
// sessions of the account end, in a transaction: a delete with no insert makes
// the next start apply the value again.
func (s *SQLAdminPasswordResetStore) SetAppliedHash(ctx context.Context, userID int64, hash string) error {
	prefix := adminPasswordResetPrefix(userID)
	if _, err := s.DB.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE name LIKE $1`, s.tableName()), prefix+"%"); err != nil {
		return err
	}
	_, err := s.DB.ExecContext(ctx,
		fmt.Sprintf(`INSERT INTO %s (name) VALUES ($1)`, s.tableName()), prefix+hash)
	return err
}

func (s *SQLAdminPasswordResetStore) Forget(ctx context.Context, userID int64) error {
	_, err := s.DB.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE name LIKE $1`, s.tableName()), adminPasswordResetPrefix(userID)+"%")
	return err
}
