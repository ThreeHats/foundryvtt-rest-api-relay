package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

const (
	KeyRequestStatusPending   = "pending"
	KeyRequestStatusApproved  = "approved"
	KeyRequestStatusDenied    = "denied"
	KeyRequestStatusExchanged = "exchanged"
	KeyRequestStatusExpired   = "expired"
)

type KeyRequest struct {
	ID                    int64          `db:"id" json:"id"`
	Code                  string         `db:"code" json:"code"`
	AppName               string         `db:"appName" json:"appName"`
	AppDescription        string         `db:"appDescription" json:"appDescription"`
	AppURL                sql.NullString `db:"appUrl" json:"appUrl"`
	RequestedScopes       string         `db:"requestedScopes" json:"requestedScopes"`
	RequestedClientIDs    string         `db:"requestedClientIds" json:"requestedClientIds"`
	CallbackURL           sql.NullString `db:"callbackUrl" json:"callbackUrl"`
	SuggestedMonthlyLimit sql.NullInt64  `db:"suggestedMonthlyLimit" json:"suggestedMonthlyLimit"`
	SuggestedExpiry       sql.NullString `db:"suggestedExpiry" json:"suggestedExpiry"`
	Status                string         `db:"status" json:"status"`
	ApprovedKeyID         sql.NullInt64  `db:"approvedKeyId" json:"approvedKeyId"`
	ApprovedByID          sql.NullInt64  `db:"approvedById" json:"approvedById"`
	ExchangeCode          sql.NullString `db:"exchangeCode" json:"exchangeCode"`
	// An AES-256-GCM copy of the approved key's plaintext, which the ApiKeys row
	// does not keep. The one successful exchange returns it, and the same claim
	// UPDATE that flips to "exchanged" NULLs these columns.
	EncryptedApiKey    sql.NullString `db:"encryptedApiKey" json:"-"`
	EncryptedApiKeyIv  sql.NullString `db:"encryptedApiKeyIv" json:"-"`
	EncryptedApiKeyTag sql.NullString `db:"encryptedApiKeyTag" json:"-"`
	ExpiresAt          SQLiteTime     `db:"expiresAt" json:"expiresAt"`
	CreatedAt          SQLiteTime     `db:"createdAt" json:"createdAt"`
	UpdatedAt          SQLiteTime     `db:"updatedAt" json:"updatedAt"`
}

type KeyRequestStore interface {
	FindByCode(ctx context.Context, code string) (*KeyRequest, error)
	FindByExchangeCode(ctx context.Context, exchangeCode string) (*KeyRequest, error)
	Create(ctx context.Context, req *KeyRequest) error
	// One guarded UPDATE, so no caller can claim a one-time transition twice.
	// Returns ErrStateConflict when the row has left fromStatus.
	UpdateStatus(ctx context.Context, id int64, fromStatus, toStatus string, updates map[string]any) error
	CleanupExpired(ctx context.Context) (int64, error)
}

type SQLKeyRequestStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLKeyRequestStore) tableName() string {
	if s.DBType == "sqlite" {
		return "KeyRequests"
	}
	return `"KeyRequests"`
}

func (s *SQLKeyRequestStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLKeyRequestStore) FindByCode(ctx context.Context, code string) (*KeyRequest, error) {
	var r KeyRequest
	err := s.DB.GetContext(ctx, &r, fmt.Sprintf("SELECT * FROM %s WHERE code = $1", s.tableName()), code)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &r, err
}

func (s *SQLKeyRequestStore) FindByExchangeCode(ctx context.Context, exchangeCode string) (*KeyRequest, error) {
	var r KeyRequest
	err := s.DB.GetContext(ctx, &r, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", s.tableName(), s.col("exchange_code")), exchangeCode)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &r, err
}

func (s *SQLKeyRequestStore) Create(ctx context.Context, req *KeyRequest) error {
	now := time.Now()
	query := fmt.Sprintf(`INSERT INTO %s (code, %s, %s, %s, %s, %s, %s, %s, %s, status, %s, %s, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		s.tableName(),
		s.col("app_name"), s.col("app_description"), s.col("app_url"),
		s.col("requested_scopes"), s.col("requested_client_ids"), s.col("callback_url"),
		s.col("suggested_monthly_limit"), s.col("suggested_expiry"),
		s.col("expires_at"), s.col("created_at"), s.col("updated_at"))

	if s.DBType != "sqlite" {
		query += " RETURNING id"
		return s.DB.QueryRowContext(ctx, query,
			req.Code, req.AppName, req.AppDescription, req.AppURL,
			req.RequestedScopes, req.RequestedClientIDs, req.CallbackURL,
			req.SuggestedMonthlyLimit, req.SuggestedExpiry, req.Status,
			req.ExpiresAt, now, now,
		).Scan(&req.ID)
	}

	result, err := s.DB.ExecContext(ctx, query,
		req.Code, req.AppName, req.AppDescription, req.AppURL,
		req.RequestedScopes, req.RequestedClientIDs, req.CallbackURL,
		req.SuggestedMonthlyLimit, req.SuggestedExpiry, req.Status,
		req.ExpiresAt, now, now)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	req.ID = id
	req.CreatedAt = NewSQLiteTime(now)
	req.UpdatedAt = NewSQLiteTime(now)
	return nil
}

func (s *SQLKeyRequestStore) UpdateStatus(ctx context.Context, id int64, fromStatus, toStatus string, updates map[string]any) error {
	now := time.Now()

	setClauses := fmt.Sprintf("status=$1, %s=$2", s.col("updated_at"))
	args := []any{toStatus, now}
	paramIdx := 3

	for key, val := range updates {
		setClauses += fmt.Sprintf(", %s=$%d", s.col(key), paramIdx)
		args = append(args, val)
		paramIdx++
	}

	args = append(args, id, fromStatus)
	// Guarded, so concurrent requests cannot both claim the row.
	query := fmt.Sprintf("UPDATE %s SET %s WHERE id=$%d AND status=$%d",
		s.tableName(), setClauses, paramIdx, paramIdx+1)
	return requireOneRow(s.DB.ExecContext(ctx, query, args...))
}

// requestRowRetention is how long a key request or a pair request stays after
// its expiry time. The create routes need no auth, thus rows that never go
// away let any caller fill the database.
const requestRowRetention = 24 * time.Hour

// CleanupExpired marks each pending request past its expiry time as expired,
// and deletes each request, in any state, that expired more than
// requestRowRetention ago. It gives the number of rows that it changed or
// deleted.
func (s *SQLKeyRequestStore) CleanupExpired(ctx context.Context) (int64, error) {
	// SQLiteTime, so the parameter format matches the stored value. See
	// pairing_code.go for the full explanation.
	now := time.Now()
	query := fmt.Sprintf(`UPDATE %s SET status=$1, %s=$2 WHERE status=$3 AND %s < $4`,
		s.tableName(), s.col("updated_at"), s.col("expires_at"))
	result, err := s.DB.ExecContext(ctx, query, KeyRequestStatusExpired, now, KeyRequestStatusPending, NewSQLiteTime(now))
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
