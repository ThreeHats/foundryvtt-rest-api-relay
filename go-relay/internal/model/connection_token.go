package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// ErrConnectionTokenNotFound covers both "absent" and "owned by another user".
// Callers MUST NOT distinguish them: an id alone must never confirm existence.
var ErrConnectionTokenNotFound = errors.New("connection token not found")

// Minted by the dashboard pairing flow: a real GM used the pair code UI.
const TokenSourceDashboard = "dashboard"

// Minted by the headless worker.
const TokenSourceHeadless = "headless"

// db tags are camelCase to match the Sequelize-created columns.
type ConnectionToken struct {
	ID         int64          `db:"id" json:"id"`
	UserID     int64          `db:"userId" json:"userId"`
	TokenHash  string         `db:"tokenHash" json:"-"`
	Name       string         `db:"name" json:"name"`
	AllowedIPs sql.NullString `db:"allowedIps" json:"allowedIps"`
	// CSV of remote-request targets. Empty = no cross-world access.
	AllowedTargetClients sql.NullString `db:"allowedTargetClients" json:"allowedTargetClients"`
	// CSV of scopes held on allowed targets. Empty = no cross-world access.
	RemoteScopes sql.NullString `db:"remoteScopes" json:"remoteScopes"`
	// Per-token cross-world rate limit. 0 = unlimited.
	RemoteRequestsPerHour int `db:"remoteRequestsPerHour" json:"remoteRequestsPerHour"`
	// The pairing's world. Empty on a token older than this field.
	ClientID string `db:"clientId" json:"clientId"`
	// TokenSourceDashboard or TokenSourceHeadless.
	Source     string      `db:"source" json:"source"`
	LastUsedAt *SQLiteTime `db:"lastUsedAt" json:"lastUsedAt"`
	CreatedAt  SQLiteTime  `db:"createdAt" json:"createdAt"`
	UpdatedAt  SQLiteTime  `db:"updatedAt" json:"updatedAt"`
}

func (t *ConnectionToken) GetAllowedTargets() []string {
	if !t.AllowedTargetClients.Valid || t.AllowedTargetClients.String == "" {
		return nil
	}
	out := []string{}
	for s := range strings.SplitSeq(t.AllowedTargetClients.String, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// CanTarget: "*" in the allow-list matches every target.
func (t *ConnectionToken) CanTarget(clientID string) bool {
	if clientID == "" {
		return false
	}
	return slices.ContainsFunc(t.GetAllowedTargets(), func(allowed string) bool {
		return allowed == "*" || allowed == clientID
	})
}

func (t *ConnectionToken) GetRemoteScopes() []string {
	if !t.RemoteScopes.Valid || t.RemoteScopes.String == "" {
		return nil
	}
	out := []string{}
	for s := range strings.SplitSeq(t.RemoteScopes.String, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (t *ConnectionToken) HasRemoteScope(scope string) bool {
	if scope == "" {
		return false
	}
	return slices.Contains(t.GetRemoteScopes(), scope)
}

type ConnectionTokenStore interface {
	FindByTokenHash(ctx context.Context, hash string) (*ConnectionToken, error)
	FindByID(ctx context.Context, id int64) (*ConnectionToken, error)
	FindAllByUser(ctx context.Context, userID int64) ([]*ConnectionToken, error)
	Create(ctx context.Context, token *ConnectionToken) error
	UpdatePermissions(ctx context.Context, id int64, name string, allowedIPs, allowedTargetClients, remoteScopes sql.NullString, remoteRequestsPerHour int) error
	// The userID predicate is the ownership check and is NOT optional; without it
	// one account could delete another's token.
	Delete(ctx context.Context, id int64, userID int64) error
	DeleteAllByUser(ctx context.Context, userID int64) (int64, error)
	DeleteAllByClientID(ctx context.Context, userID int64, clientID string) (int64, error)
	// BindClientID writes the clientId of the first world that used the token.
	// It binds only an unbound row, thus a bound token cannot be re-pointed.
	BindClientID(ctx context.Context, id int64, clientID string) (bool, error)
	UpdateLastUsed(ctx context.Context, id int64) error
}

type SQLConnectionTokenStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLConnectionTokenStore) tableName() string {
	if s.DBType == "sqlite" {
		return "ConnectionTokens"
	}
	return `"ConnectionTokens"`
}

func (s *SQLConnectionTokenStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLConnectionTokenStore) FindByTokenHash(ctx context.Context, hash string) (*ConnectionToken, error) {
	var token ConnectionToken
	err := s.DB.GetContext(ctx, &token, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", s.tableName(), s.col("token_hash")), hash)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &token, err
}

func (s *SQLConnectionTokenStore) FindByID(ctx context.Context, id int64) (*ConnectionToken, error) {
	var token ConnectionToken
	err := s.DB.GetContext(ctx, &token, fmt.Sprintf("SELECT * FROM %s WHERE id = $1", s.tableName()), id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &token, err
}

func (s *SQLConnectionTokenStore) FindAllByUser(ctx context.Context, userID int64) ([]*ConnectionToken, error) {
	var tokens []*ConnectionToken
	err := s.DB.SelectContext(ctx, &tokens, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", s.tableName(), s.col("user_id")), userID)
	if tokens == nil {
		tokens = []*ConnectionToken{}
	}
	return tokens, err
}

func (s *SQLConnectionTokenStore) Create(ctx context.Context, token *ConnectionToken) error {
	now := NewSQLiteTime(time.Now())
	if token.Source == "" {
		token.Source = TokenSourceDashboard
	}
	query := fmt.Sprintf(`INSERT INTO %s (%s, %s, name, %s, %s, %s, source, %s, %s, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		s.tableName(),
		s.col("user_id"), s.col("token_hash"), s.col("allowed_ips"),
		s.col("allowed_target_clients"), s.col("remote_scopes"),
		s.col("client_id"), s.col("created_at"), s.col("updated_at"))

	if s.DBType != "sqlite" {
		query += " RETURNING id"
		return s.DB.QueryRowContext(ctx, query,
			token.UserID, token.TokenHash, token.Name, token.AllowedIPs,
			token.AllowedTargetClients, token.RemoteScopes, token.Source,
			token.ClientID, now, now,
		).Scan(&token.ID)
	}

	result, err := s.DB.ExecContext(ctx, query,
		token.UserID, token.TokenHash, token.Name, token.AllowedIPs,
		token.AllowedTargetClients, token.RemoteScopes, token.Source,
		token.ClientID, now, now)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	token.ID = id
	token.CreatedAt = now
	token.UpdatedAt = now
	return nil
}

// UpdatePermissions edits a token in place, with no re-pairing.
func (s *SQLConnectionTokenStore) UpdatePermissions(ctx context.Context, id int64, name string, allowedIPs, allowedTargetClients, remoteScopes sql.NullString, remoteRequestsPerHour int) error {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf(`UPDATE %s SET name = $1, %s = $2, %s = $3, %s = $4, %s = $5, %s = $6 WHERE id = $7`,
		s.tableName(),
		s.col("allowed_ips"),
		s.col("allowed_target_clients"), s.col("remote_scopes"),
		s.col("remote_requests_per_hour"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, name, allowedIPs, allowedTargetClients, remoteScopes, remoteRequestsPerHour, now, id)
	return err
}

func (s *SQLConnectionTokenStore) Delete(ctx context.Context, id int64, userID int64) error {
	result, err := s.DB.ExecContext(ctx,
		fmt.Sprintf("DELETE FROM %s WHERE id = $1 AND %s = $2", s.tableName(), s.col("user_id")),
		id, userID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConnectionTokenNotFound
	}
	return nil
}

func (s *SQLConnectionTokenStore) DeleteAllByClientID(ctx context.Context, userID int64, clientID string) (int64, error) {
	result, err := s.DB.ExecContext(ctx,
		fmt.Sprintf("DELETE FROM %s WHERE %s = $1 AND %s = $2", s.tableName(), s.col("user_id"), s.col("client_id")),
		userID, clientID)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return n, nil
}

func (s *SQLConnectionTokenStore) DeleteAllByUser(ctx context.Context, userID int64) (int64, error) {
	result, err := s.DB.ExecContext(ctx,
		fmt.Sprintf("DELETE FROM %s WHERE %s = $1", s.tableName(), s.col("user_id")),
		userID)
	if err != nil {
		return 0, err
	}
	n, _ := result.RowsAffected()
	return n, nil
}

func (s *SQLConnectionTokenStore) BindClientID(ctx context.Context, id int64, clientID string) (bool, error) {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf("UPDATE %s SET %s = $1, %s = $2 WHERE id = $3 AND (%s IS NULL OR %s = '')",
		s.tableName(), s.col("client_id"), s.col("updated_at"), s.col("client_id"), s.col("client_id"))
	result, err := s.DB.ExecContext(ctx, query, clientID, now, id)
	if err != nil {
		return false, err
	}
	n, _ := result.RowsAffected()
	return n > 0, nil
}

func (s *SQLConnectionTokenStore) UpdateLastUsed(ctx context.Context, id int64) error {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf("UPDATE %s SET %s = $1, %s = $2 WHERE id = $3",
		s.tableName(), s.col("last_used_at"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, now, now, id)
	return err
}
