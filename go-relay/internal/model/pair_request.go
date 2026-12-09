package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

const (
	PairRequestStatusPending   = "pending"
	PairRequestStatusApproved  = "approved"
	PairRequestStatusDenied    = "denied"
	PairRequestStatusExchanged = "exchanged"
	PairRequestStatusExpired   = "expired"
)

// PairRequest starts unauthenticated from the module, is approved in the web UI,
// and is then polled for the pairing code.
type PairRequest struct {
	ID             int64  `db:"id" json:"id"`
	Code           string `db:"code" json:"code"`
	ClientID       string `db:"clientId" json:"clientId"`
	WorldID        string `db:"worldId" json:"worldId"`
	WorldTitle     string `db:"worldTitle" json:"worldTitle"`
	SystemID       string `db:"systemId" json:"systemId"`
	SystemTitle    string `db:"systemTitle" json:"systemTitle"`
	SystemVersion  string `db:"systemVersion" json:"systemVersion"`
	FoundryVersion string `db:"foundryVersion" json:"foundryVersion"`
	// Hints only: the approving user sees them pre-selected but may change them.
	RequestedRemoteScopes  sql.NullString `db:"requestedRemoteScopes" json:"requestedRemoteScopes"`
	RequestedTargetClients sql.NullString `db:"requestedTargetClients" json:"requestedTargetClients"`
	// The world is already paired: update the cross-world permissions, mint no token.
	UpgradeOnly bool   `db:"upgradeOnly" json:"upgradeOnly"`
	Status      string `db:"status" json:"status"`
	// Set on approval, exchanged at POST /auth/pair. Empty when UpgradeOnly.
	PairingCode sql.NullString `db:"pairingCode" json:"-"`
	UserID      sql.NullInt64  `db:"userId" json:"-"`
	ExpiresAt   SQLiteTime     `db:"expiresAt" json:"expiresAt"`
	CreatedAt   SQLiteTime     `db:"createdAt" json:"createdAt"`
}

type PairRequestStore interface {
	FindByCode(ctx context.Context, code string) (*PairRequest, error)
	Create(ctx context.Context, req *PairRequest) error
	// Returns ErrStateConflict when the request is no longer pending.
	SetApproved(ctx context.Context, id int64, pairingCode string, userID int64) error
	// Returns ErrStateConflict when the row has left fromStatus.
	SetStatus(ctx context.Context, id int64, fromStatus, toStatus string) error
	CleanupExpired(ctx context.Context) (int64, error)
}

type SQLPairRequestStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLPairRequestStore) tableName() string {
	if s.DBType == "sqlite" {
		return "PairRequests"
	}
	return `"PairRequests"`
}

func (s *SQLPairRequestStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLPairRequestStore) FindByCode(ctx context.Context, code string) (*PairRequest, error) {
	var r PairRequest
	err := s.DB.GetContext(ctx, &r,
		fmt.Sprintf("SELECT * FROM %s WHERE code = $1", s.tableName()), code)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &r, err
}

func (s *SQLPairRequestStore) Create(ctx context.Context, req *PairRequest) error {
	now := time.Now()
	query := fmt.Sprintf(
		`INSERT INTO %s (code, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, status, %s, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`,
		s.tableName(),
		s.col("client_id"),
		s.col("world_id"), s.col("world_title"),
		s.col("system_id"), s.col("system_title"),
		s.col("system_version"), s.col("foundry_version"),
		s.col("requested_remote_scopes"), s.col("requested_target_clients"),
		s.col("upgrade_only"),
		s.col("expires_at"), s.col("created_at"))

	if s.DBType != "sqlite" {
		query += " RETURNING id"
		return s.DB.QueryRowContext(ctx, query,
			req.Code, req.ClientID, req.WorldID, req.WorldTitle,
			req.SystemID, req.SystemTitle, req.SystemVersion, req.FoundryVersion,
			req.RequestedRemoteScopes, req.RequestedTargetClients, req.UpgradeOnly,
			req.Status, req.ExpiresAt, now,
		).Scan(&req.ID)
	}

	result, err := s.DB.ExecContext(ctx, query,
		req.Code, req.ClientID, req.WorldID, req.WorldTitle,
		req.SystemID, req.SystemTitle, req.SystemVersion, req.FoundryVersion,
		req.RequestedRemoteScopes, req.RequestedTargetClients, req.UpgradeOnly,
		req.Status, req.ExpiresAt, now)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	req.ID = id
	req.CreatedAt = NewSQLiteTime(now)
	return nil
}

func (s *SQLPairRequestStore) SetApproved(ctx context.Context, id int64, pairingCode string, userID int64) error {
	query := fmt.Sprintf(`UPDATE %s SET status=$1, %s=$2, %s=$3 WHERE id=$4 AND status=$5`,
		s.tableName(), s.col("pairing_code"), s.col("user_id"))
	return requireOneRow(s.DB.ExecContext(ctx, query,
		PairRequestStatusApproved, pairingCode, userID, id, PairRequestStatusPending))
}

func (s *SQLPairRequestStore) SetStatus(ctx context.Context, id int64, fromStatus, toStatus string) error {
	// Guarded, so concurrent requests cannot both claim the row.
	query := fmt.Sprintf(`UPDATE %s SET status=$1 WHERE id=$2 AND status=$3`, s.tableName())
	return requireOneRow(s.DB.ExecContext(ctx, query, toStatus, id, fromStatus))
}

// CleanupExpired marks each pending request past its expiry time as expired,
// and deletes each request, in any state, that expired more than
// requestRowRetention ago. It gives the number of rows that it changed or
// deleted.
func (s *SQLPairRequestStore) CleanupExpired(ctx context.Context) (int64, error) {
	now := time.Now()
	query := fmt.Sprintf(`UPDATE %s SET status=$1 WHERE status=$2 AND %s < $3`,
		s.tableName(), s.col("expires_at"))
	result, err := s.DB.ExecContext(ctx, query, PairRequestStatusExpired, PairRequestStatusPending, NewSQLiteTime(now))
	if err != nil {
		return 0, err
	}
	expired, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	result, err = s.DB.ExecContext(ctx,
		fmt.Sprintf(`DELETE FROM %s WHERE %s < $1`, s.tableName(), s.col("expires_at")),
		NewSQLiteTime(now.Add(-requestRowRetention)))
	if err != nil {
		return expired, err
	}
	deleted, err := result.RowsAffected()
	return expired + deleted, err
}
