package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// ApiAuditLog is the per-account trail behind GET /audit-log, distinct from
// AdminAuditLogs (dashboard actions) and RemoteRequestLogs (tunnel calls).
// Recording is async and best-effort: a dropped entry must never fail or slow
// the API call.
type ApiAuditLog struct {
	ID        int64          `db:"id" json:"id"`
	UserID    int64          `db:"userId" json:"userId"`
	KeyID     sql.NullInt64  `db:"keyId" json:"keyId"`         // scoped key id. Each recorded call has one
	KeyPrefix string         `db:"keyPrefix" json:"keyPrefix"` // first chars of the key for display
	ClientID  sql.NullString `db:"clientId" json:"clientId"`   // Foundry client the call targeted (when resolved)
	Method    string         `db:"method" json:"method"`
	Path      string         `db:"path" json:"path"`
	Action    sql.NullString `db:"action" json:"action"` // WS action type for tunneled routes
	Status    int            `db:"status" json:"status"`
	LatencyMs int64          `db:"latencyMs" json:"latencyMs"`
	CreatedAt SQLiteTime     `db:"createdAt" json:"createdAt"`
}

// The handler always enforces UserID: an account sees only its own calls.
type ApiAuditLogFilters struct {
	UserID   int64
	ClientID string
	Path     string // exact path, or prefix when it ends with '*'
	Status   int    // 0 = any
	Since    time.Time
	Until    time.Time
	Limit    int
	Offset   int
}

type ApiAuditLogStore interface {
	Create(ctx context.Context, entry *ApiAuditLog) error
	FindFiltered(ctx context.Context, filters ApiAuditLogFilters) ([]*ApiAuditLog, int64, error)
	PruneToCap(ctx context.Context, maxRows int) (int64, error)
}

type SQLApiAuditLogStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLApiAuditLogStore) tableName() string {
	if s.DBType == "sqlite" {
		return "ApiAuditLogs"
	}
	return `"ApiAuditLogs"`
}

func (s *SQLApiAuditLogStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLApiAuditLogStore) Create(ctx context.Context, entry *ApiAuditLog) error {
	if !entry.CreatedAt.Valid {
		entry.CreatedAt = NewSQLiteTime(time.Now())
	}
	query := fmt.Sprintf(`INSERT INTO %s
		(%s, %s, %s, %s, method, path, action, status, %s, %s)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		s.tableName(),
		s.col("user_id"),
		s.col("key_id"),
		s.col("key_prefix"),
		s.col("client_id"),
		s.col("latency_ms"),
		s.col("created_at"))

	if s.DBType != "sqlite" {
		query += " RETURNING id"
		return s.DB.QueryRowContext(ctx, query,
			entry.UserID, entry.KeyID, entry.KeyPrefix, entry.ClientID,
			entry.Method, entry.Path, entry.Action, entry.Status,
			entry.LatencyMs, entry.CreatedAt,
		).Scan(&entry.ID)
	}

	result, err := s.DB.ExecContext(ctx, query,
		entry.UserID, entry.KeyID, entry.KeyPrefix, entry.ClientID,
		entry.Method, entry.Path, entry.Action, entry.Status,
		entry.LatencyMs, entry.CreatedAt)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	entry.ID = id
	return nil
}

func (s *SQLApiAuditLogStore) FindFiltered(ctx context.Context, filters ApiAuditLogFilters) ([]*ApiAuditLog, int64, error) {
	limit := filters.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filters.Offset
	if offset < 0 {
		offset = 0
	}

	args := []any{}
	where := ""
	argN := 1

	addAnd := func(clause string, vals ...any) {
		if where == "" {
			where = " WHERE "
		} else {
			where += " AND "
		}
		where += clause
		args = append(args, vals...)
		argN += len(vals)
	}

	addAnd(fmt.Sprintf("%s = $%d", s.col("user_id"), argN), filters.UserID)
	if filters.ClientID != "" {
		addAnd(fmt.Sprintf("%s = $%d", s.col("client_id"), argN), filters.ClientID)
	}
	if filters.Path != "" {
		if strings.HasSuffix(filters.Path, "*") {
			// Escape the LIKE wildcards in the user-supplied prefix.
			prefix := strings.TrimSuffix(filters.Path, "*")
			prefix = strings.ReplaceAll(prefix, `\`, `\\`)
			prefix = strings.ReplaceAll(prefix, "%", `\%`)
			prefix = strings.ReplaceAll(prefix, "_", `\_`)
			addAnd(fmt.Sprintf(`path LIKE $%d ESCAPE '\'`, argN), prefix+"%")
		} else {
			addAnd(fmt.Sprintf("path = $%d", argN), filters.Path)
		}
	}
	if filters.Status != 0 {
		addAnd(fmt.Sprintf("status = $%d", argN), filters.Status)
	}
	if !filters.Since.IsZero() {
		addAnd(fmt.Sprintf("%s >= $%d", s.col("created_at"), argN), NewSQLiteTime(filters.Since))
	}
	if !filters.Until.IsZero() {
		addAnd(fmt.Sprintf("%s <= $%d", s.col("created_at"), argN), NewSQLiteTime(filters.Until))
	}

	var total int64
	countQ := fmt.Sprintf("SELECT COUNT(*) FROM %s%s", s.tableName(), where)
	if err := s.DB.GetContext(ctx, &total, countQ, args...); err != nil {
		return nil, 0, err
	}

	entries := []*ApiAuditLog{}
	dataQ := fmt.Sprintf("SELECT * FROM %s%s ORDER BY id DESC LIMIT $%d OFFSET $%d",
		s.tableName(), where, argN, argN+1)
	args = append(args, limit, offset)
	if err := s.DB.SelectContext(ctx, &entries, dataQ, args...); err != nil {
		return nil, 0, err
	}
	return entries, total, nil
}

func (s *SQLApiAuditLogStore) PruneToCap(ctx context.Context, maxRows int) (int64, error) {
	if maxRows <= 0 {
		return 0, nil
	}
	query := fmt.Sprintf(`DELETE FROM %s WHERE id < (
		SELECT COALESCE(MIN(id), 0) FROM (
			SELECT id FROM %s ORDER BY id DESC LIMIT $1
		) newest
	)`, s.tableName(), s.tableName())
	result, err := s.DB.ExecContext(ctx, query, maxRows)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
