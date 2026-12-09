package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// JWTDenylistEntry revokes one admin session, by jti, before it expires.
type JWTDenylistEntry struct {
	ID        int64      `db:"id" json:"id"`
	TokenJTI  string     `db:"tokenJti" json:"tokenJti"`
	ExpiresAt SQLiteTime `db:"expiresAt" json:"expiresAt"`
	CreatedAt SQLiteTime `db:"createdAt" json:"createdAt"`
}

// AdminBlanketDenyKey names the row that denies every admin session of one
// account that began at or before the row's createdAt. A jti is a UUID, thus
// this prefixed value can never collide with one.
func AdminBlanketDenyKey(subject string) string {
	return "admin-all:" + subject
}

type JWTDenylistStore interface {
	Add(ctx context.Context, jti string, expiresAt time.Time) error
	IsDenied(ctx context.Context, jti string) (bool, error)
	// DenyAll marks one blanket-denial key. There is one row per key, thus a
	// later call moves the mark forward.
	DenyAll(ctx context.Context, key string, expiresAt time.Time) error
	// FindEntry gives the row of a key, or nil. The caller reads CreatedAt to
	// learn when the denial started.
	FindEntry(ctx context.Context, key string) (*JWTDenylistEntry, error)
	CleanupExpired(ctx context.Context) (int64, error)
}

type SQLJWTDenylistStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLJWTDenylistStore) tableName() string {
	if s.DBType == "sqlite" {
		return "JWTDenylist"
	}
	return `"JWTDenylist"`
}

func (s *SQLJWTDenylistStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLJWTDenylistStore) Add(ctx context.Context, jti string, expiresAt time.Time) error {
	now := time.Now()
	query := fmt.Sprintf(`INSERT INTO %s (%s, %s, %s) VALUES ($1, $2, $3)`,
		s.tableName(), s.col("token_jti"), s.col("expires_at"), s.col("created_at"))
	_, err := s.DB.ExecContext(ctx, query, jti, expiresAt, now)
	return err
}

func (s *SQLJWTDenylistStore) IsDenied(ctx context.Context, jti string) (bool, error) {
	var count int
	query := fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE %s = $1`,
		s.tableName(), s.col("token_jti"))
	err := s.DB.GetContext(ctx, &count, query, jti)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return count > 0, err
}

func (s *SQLJWTDenylistStore) DenyAll(ctx context.Context, key string, expiresAt time.Time) error {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf(
		`INSERT INTO %s (%s, %s, %s) VALUES ($1, $2, $3)
		 ON CONFLICT (%s) DO UPDATE SET %s = $2, %s = $3`,
		s.tableName(), s.col("token_jti"), s.col("expires_at"), s.col("created_at"),
		s.col("token_jti"), s.col("expires_at"), s.col("created_at"))
	_, err := s.DB.ExecContext(ctx, query, key, NewSQLiteTime(expiresAt), now)
	return err
}

func (s *SQLJWTDenylistStore) FindEntry(ctx context.Context, key string) (*JWTDenylistEntry, error) {
	var entry JWTDenylistEntry
	query := fmt.Sprintf(`SELECT * FROM %s WHERE %s = $1`, s.tableName(), s.col("token_jti"))
	if err := s.DB.GetContext(ctx, &entry, query, key); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &entry, nil
}

func (s *SQLJWTDenylistStore) CleanupExpired(ctx context.Context) (int64, error) {
	query := fmt.Sprintf(`DELETE FROM %s WHERE %s < $1`,
		s.tableName(), s.col("expires_at"))
	result, err := s.DB.ExecContext(ctx, query, time.Now())
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
