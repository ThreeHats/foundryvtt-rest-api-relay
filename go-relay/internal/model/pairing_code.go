package model

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrStateConflict means a concurrent request claimed the row first. Handlers
// map it to 409.
var ErrStateConflict = errors.New("row is not in the expected state")

func requireOneRow(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrStateConflict
	}
	return nil
}

// db tags are camelCase to match the Sequelize-created columns.
type PairingCode struct {
	ID     int64  `db:"id" json:"id"`
	UserID int64  `db:"userId" json:"userId"`
	Code   string `db:"code" json:"code"`
	// Non-null reuses an existing clientId rather than minting one, the "add this
	// browser" flow for a second GM on a paired world.
	ClientID sql.NullString `db:"clientId" json:"clientId"`
	// CSV of remote-request targets. Empty = no cross-world access.
	AllowedTargetClients sql.NullString `db:"allowedTargetClients" json:"allowedTargetClients"`
	// CSV of cross-world scopes. Empty = no cross-world access.
	RemoteScopes sql.NullString `db:"remoteScopes" json:"remoteScopes"`
	// The approver's rate limit, carried to POST /auth/pair. 0 = no limit.
	RemoteRequestsPerHour int        `db:"remoteRequestsPerHour" json:"remoteRequestsPerHour"`
	ExpiresAt             SQLiteTime `db:"expiresAt" json:"expiresAt"`
	Used                  bool       `db:"used" json:"used"`
	CreatedAt             SQLiteTime `db:"createdAt" json:"createdAt"`
}

type PairingCodeStore interface {
	FindByCode(ctx context.Context, code string) (*PairingCode, error)
	Create(ctx context.Context, code *PairingCode) error
	MarkUsed(ctx context.Context, id int64) error
	CleanupExpired(ctx context.Context) (int64, error)
}

type SQLPairingCodeStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLPairingCodeStore) tableName() string {
	if s.DBType == "sqlite" {
		return "PairingCodes"
	}
	return `"PairingCodes"`
}

func (s *SQLPairingCodeStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLPairingCodeStore) boolTrue() string {
	if s.DBType == "sqlite" {
		return "1"
	}
	return "TRUE"
}

func (s *SQLPairingCodeStore) boolFalse() string {
	if s.DBType == "sqlite" {
		return "0"
	}
	return "FALSE"
}

func (s *SQLPairingCodeStore) FindByCode(ctx context.Context, code string) (*PairingCode, error) {
	var pc PairingCode
	// MUST be a SQLiteTime, not a raw time.Time: only its "2006-01-02 15:04:05"
	// formatting matches the stored value. A raw time.Now() silently makes the
	// string compare wrong and every row look expired.
	now := NewSQLiteTime(time.Now())
	// Ignores used status, so a caller can tell 404 from 410. Expired still 404s.
	query := fmt.Sprintf("SELECT * FROM %s WHERE code = $1 AND %s > $2",
		s.tableName(), s.col("expires_at"))
	err := s.DB.GetContext(ctx, &pc, query, code, now)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &pc, err
}

func (s *SQLPairingCodeStore) Create(ctx context.Context, code *PairingCode) error {
	now := time.Now()
	query := fmt.Sprintf(`INSERT INTO %s (%s, code, %s, %s, %s, %s, %s, used, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, %s, $8)`,
		s.tableName(),
		s.col("user_id"),
		s.col("client_id"),
		s.col("allowed_target_clients"),
		s.col("remote_scopes"),
		s.col("remote_requests_per_hour"),
		s.col("expires_at"),
		s.col("created_at"),
		s.boolFalse())

	if s.DBType != "sqlite" {
		query += " RETURNING id"
		return s.DB.QueryRowContext(ctx, query,
			code.UserID, code.Code, code.ClientID, code.AllowedTargetClients,
			code.RemoteScopes, code.RemoteRequestsPerHour, code.ExpiresAt, now,
		).Scan(&code.ID)
	}

	result, err := s.DB.ExecContext(ctx, query,
		code.UserID, code.Code, code.ClientID, code.AllowedTargetClients,
		code.RemoteScopes, code.RemoteRequestsPerHour, code.ExpiresAt, now)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	code.ID = id
	code.CreatedAt = NewSQLiteTime(now)
	return nil
}

// MarkUsed is guarded: of two concurrent claims exactly one wins, and the other
// gets ErrStateConflict.
func (s *SQLPairingCodeStore) MarkUsed(ctx context.Context, id int64) error {
	query := fmt.Sprintf("UPDATE %s SET used = %s WHERE id = $1 AND used = %s",
		s.tableName(), s.boolTrue(), s.boolFalse())
	return requireOneRow(s.DB.ExecContext(ctx, query, id))
}

func (s *SQLPairingCodeStore) CleanupExpired(ctx context.Context) (int64, error) {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf("DELETE FROM %s WHERE used = %s OR %s < $1",
		s.tableName(), s.boolTrue(), s.col("expires_at"))
	result, err := s.DB.ExecContext(ctx, query, now)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
