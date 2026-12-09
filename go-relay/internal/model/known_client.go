package model

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"
)

type KnownClient struct {
	ID             int64          `db:"id" json:"id"`
	UserID         int64          `db:"userId" json:"userId"`
	ClientID       string         `db:"clientId" json:"clientId"`
	WorldID        sql.NullString `db:"worldId" json:"worldId"`
	WorldTitle     sql.NullString `db:"worldTitle" json:"worldTitle"`
	SystemID       sql.NullString `db:"systemId" json:"systemId"`
	SystemTitle    sql.NullString `db:"systemTitle" json:"systemTitle"`
	SystemVersion  sql.NullString `db:"systemVersion" json:"systemVersion"`
	FoundryVersion sql.NullString `db:"foundryVersion" json:"foundryVersion"`
	CustomName     sql.NullString `db:"customName" json:"customName"`
	LastSeenAt     *SQLiteTime    `db:"lastSeenAt" json:"lastSeenAt"`
	// LooseBool, so corrupt SQLite data from an old binding bug cannot break the
	// endpoint.
	IsOnline LooseBool `db:"isOnline" json:"isOnline"`
	// Opt-in (default false): allows a headless spawn when a sibling's
	// remote-request finds this client offline.
	AutoStartOnRemoteRequest LooseBool `db:"autoStartOnRemoteRequest" json:"autoStartOnRemoteRequest"`
	// NULL falls back to the user's first credential, which suits a
	// single-Foundry-server deployment.
	CredentialID sql.NullInt64 `db:"credentialId" json:"credentialId"`
	// A stable per-world ID in a world-scoped Foundry setting, separating a
	// re-pair of one server (reuse the clientId) from a different server sharing
	// the worldId slug (mint a new one).
	ServerFingerprint sql.NullString `db:"serverFingerprint" json:"-"`
	// The browser Origin header, captured when the module connects to /relay.
	PublicUrl sql.NullString `db:"publicUrl" json:"publicUrl"`
	// CSV of remote-request targets. Empty = no cross-world access.
	AllowedTargetClients sql.NullString `db:"allowedTargetClients" json:"allowedTargetClients"`
	// CSV of scopes held on allowed targets. Empty = no cross-world access.
	RemoteScopes sql.NullString `db:"remoteScopes" json:"remoteScopes"`
	// Per-world cross-world rate limit. 0 = unlimited.
	RemoteRequestsPerHour int        `db:"remoteRequestsPerHour" json:"remoteRequestsPerHour"`
	CreatedAt             SQLiteTime `db:"createdAt" json:"createdAt"`
	UpdatedAt             SQLiteTime `db:"updatedAt" json:"updatedAt"`
}

func (c *KnownClient) GetAllowedTargets() []string {
	if !c.AllowedTargetClients.Valid || c.AllowedTargetClients.String == "" {
		return nil
	}
	out := []string{}
	for s := range strings.SplitSeq(c.AllowedTargetClients.String, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// CanTarget: "*" in the allow-list matches every target.
func (c *KnownClient) CanTarget(clientID string) bool {
	if clientID == "" {
		return false
	}
	return slices.ContainsFunc(c.GetAllowedTargets(), func(allowed string) bool {
		return allowed == "*" || allowed == clientID
	})
}

func (c *KnownClient) GetRemoteScopes() []string {
	if !c.RemoteScopes.Valid || c.RemoteScopes.String == "" {
		return nil
	}
	out := []string{}
	for s := range strings.SplitSeq(c.RemoteScopes.String, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (c *KnownClient) HasRemoteScope(scope string) bool {
	if scope == "" {
		return false
	}
	return slices.Contains(c.GetRemoteScopes(), scope)
}

type KnownClientStore interface {
	Upsert(ctx context.Context, client *KnownClient) error
	FindByID(ctx context.Context, id int64) (*KnownClient, error)
	FindAllByUser(ctx context.Context, userID int64) ([]*KnownClient, error)
	FindByClientID(ctx context.Context, userID int64, clientID string) (*KnownClient, error)
	// No user filter: the public liveness probe must confirm a clientId exists
	// without revealing its owner.
	FindAnyByClientID(ctx context.Context, clientID string) (*KnownClient, error)
	FindByWorldID(ctx context.Context, userID int64, worldID string) (*KnownClient, error)
	// Separates two instances sharing a worldId slug on different servers.
	FindByWorldIDAndPublicUrl(ctx context.Context, userID int64, worldID, publicUrl string) (*KnownClient, error)
	// Reuses the clientId when the same physical server pairs again, even if
	// another server shares its worldId slug.
	FindByServerFingerprint(ctx context.Context, userID int64, fingerprint string) (*KnownClient, error)
	// Detects multi-account abuse: the same worldId under a different user.
	FindByWorldIDCrossUser(ctx context.Context, worldID string, excludeUserID int64) (*KnownClient, error)
	SetOnline(ctx context.Context, userID int64, clientID string) error
	SetOffline(ctx context.Context, userID int64, clientID string) error
	// Clears stale flags at startup. NOT safe on a running multi-instance cluster.
	ResetAllOnline(ctx context.Context) error
	SetAutoStartOnRemoteRequest(ctx context.Context, id int64, enabled bool) error
	SetCredentialID(ctx context.Context, id int64, credentialID sql.NullInt64) error
	SetCrossWorldSettings(ctx context.Context, id int64, allowedTargetClients, remoteScopes sql.NullString, remoteRequestsPerHour int) error
	Delete(ctx context.Context, id int64) error
}

type SQLKnownClientStore struct {
	DB     DBTX
	DBType string
}

func (s *SQLKnownClientStore) tableName() string {
	if s.DBType == "sqlite" {
		return "KnownClients"
	}
	return `"KnownClients"`
}

func (s *SQLKnownClientStore) col(name string) string {
	return Col(s.DBType, name)
}

func (s *SQLKnownClientStore) Upsert(ctx context.Context, client *KnownClient) error {
	now := NewSQLiteTime(time.Now())

	insertCols := []string{
		"user_id", "client_id", "world_id", "world_title", "system_id", "system_title",
		"system_version", "foundry_version", "custom_name", "server_fingerprint",
		"is_online", "created_at", "updated_at", "last_seen_at", "public_url",
	}
	args := []any{
		client.UserID, client.ClientID, client.WorldID, client.WorldTitle, client.SystemID, client.SystemTitle,
		client.SystemVersion, client.FoundryVersion, client.CustomName, client.ServerFingerprint,
		bool(client.IsOnline), now, now, now, client.PublicUrl,
	}

	colList := make([]string, len(insertCols))
	placeholders := make([]string, len(insertCols))
	for i, c := range insertCols {
		colList[i] = s.col(c)
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}

	keyword := "EXCLUDED"
	if s.DBType == "sqlite" {
		keyword = "excluded"
	}

	// Preserve on empty: a WS-connect upsert carries no serverFingerprint and an
	// "add browser" carries no world metadata, so an unconditional overwrite would
	// NULL them.
	preserveOnEmpty := map[string]bool{
		"world_id": true, "world_title": true, "system_id": true, "system_title": true,
		"system_version": true, "foundry_version": true, "custom_name": true,
		"server_fingerprint": true, "public_url": true,
	}
	setClauses := make([]string, 0, len(insertCols))
	for _, c := range insertCols {
		if c == "user_id" || c == "client_id" || c == "created_at" {
			continue
		}
		col := s.col(c)
		if preserveOnEmpty[c] {
			// Table-qualified: Postgres rejects a bare name in DO UPDATE as ambiguous
			// against EXCLUDED (42702).
			setClauses = append(setClauses, fmt.Sprintf("%s=COALESCE(NULLIF(%s.%s, ''), %s.%s)", col, keyword, col, s.tableName(), col))
		} else {
			setClauses = append(setClauses, fmt.Sprintf("%s=%s.%s", col, keyword, col))
		}
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s, %s) DO UPDATE SET %s",
		s.tableName(), strings.Join(colList, ", "), strings.Join(placeholders, ", "),
		s.col("user_id"), s.col("client_id"), strings.Join(setClauses, ", "))

	if s.DBType == "sqlite" {
		result, err := s.DB.ExecContext(ctx, query, args...)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		if id > 0 {
			client.ID = id
		}
		client.CreatedAt = now
		client.UpdatedAt = now
		return nil
	}

	return s.DB.QueryRowContext(ctx, query+" RETURNING id", args...).Scan(&client.ID)
}

func (s *SQLKnownClientStore) FindAllByUser(ctx context.Context, userID int64) ([]*KnownClient, error) {
	var clients []*KnownClient
	err := s.DB.SelectContext(ctx, &clients, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1", s.tableName(), s.col("user_id")), userID)
	if clients == nil {
		clients = []*KnownClient{}
	}
	return clients, err
}

func (s *SQLKnownClientStore) FindByID(ctx context.Context, id int64) (*KnownClient, error) {
	var c KnownClient
	err := s.DB.GetContext(ctx, &c, fmt.Sprintf("SELECT * FROM %s WHERE id = $1", s.tableName()), id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (s *SQLKnownClientStore) FindByClientID(ctx context.Context, userID int64, clientID string) (*KnownClient, error) {
	var c KnownClient
	err := s.DB.GetContext(ctx, &c, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1 AND %s = $2",
		s.tableName(), s.col("user_id"), s.col("client_id")), userID, clientID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (s *SQLKnownClientStore) FindAnyByClientID(ctx context.Context, clientID string) (*KnownClient, error) {
	var c KnownClient
	err := s.DB.GetContext(ctx, &c, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1 LIMIT 1",
		s.tableName(), s.col("client_id")), clientID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (s *SQLKnownClientStore) FindByWorldID(ctx context.Context, userID int64, worldID string) (*KnownClient, error) {
	var c KnownClient
	err := s.DB.GetContext(ctx, &c, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1 AND %s = $2 LIMIT 1",
		s.tableName(), s.col("user_id"), s.col("world_id")), userID, worldID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (s *SQLKnownClientStore) FindByWorldIDAndPublicUrl(ctx context.Context, userID int64, worldID, publicUrl string) (*KnownClient, error) {
	var c KnownClient
	err := s.DB.GetContext(ctx, &c, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1 AND %s = $2 AND %s = $3 LIMIT 1",
		s.tableName(), s.col("user_id"), s.col("world_id"), s.col("public_url")), userID, worldID, publicUrl)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (s *SQLKnownClientStore) FindByServerFingerprint(ctx context.Context, userID int64, fingerprint string) (*KnownClient, error) {
	var c KnownClient
	err := s.DB.GetContext(ctx, &c, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1 AND %s = $2 LIMIT 1",
		s.tableName(), s.col("user_id"), s.col("server_fingerprint")), userID, fingerprint)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (s *SQLKnownClientStore) FindByWorldIDCrossUser(ctx context.Context, worldID string, excludeUserID int64) (*KnownClient, error) {
	var c KnownClient
	err := s.DB.GetContext(ctx, &c, fmt.Sprintf("SELECT * FROM %s WHERE %s = $1 AND %s != $2 LIMIT 1",
		s.tableName(), s.col("world_id"), s.col("user_id")), worldID, excludeUserID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (s *SQLKnownClientStore) SetOnline(ctx context.Context, userID int64, clientID string) error {
	// SQLiteTime.Value() writes UTC ISO. A raw time.Time takes the driver's own
	// formatter, which can add zone information SQLiteTime.Scan() rejects.
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf(`UPDATE %s SET %s = 1, %s = $1, %s = $2 WHERE %s = $3 AND %s = $4`,
		s.tableName(), s.col("is_online"), s.col("last_seen_at"), s.col("updated_at"),
		s.col("user_id"), s.col("client_id"))
	_, err := s.DB.ExecContext(ctx, query, now, now, userID, clientID)
	return err
}

func (s *SQLKnownClientStore) SetOffline(ctx context.Context, userID int64, clientID string) error {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf(`UPDATE %s SET %s = 0, %s = $1, %s = $2 WHERE %s = $3 AND %s = $4`,
		s.tableName(), s.col("is_online"), s.col("last_seen_at"), s.col("updated_at"),
		s.col("user_id"), s.col("client_id"))
	_, err := s.DB.ExecContext(ctx, query, now, now, userID, clientID)
	return err
}

func (s *SQLKnownClientStore) ResetAllOnline(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET %s = $1`, s.tableName(), s.col("is_online")), false)
	return err
}

func (s *SQLKnownClientStore) SetCredentialID(ctx context.Context, id int64, credentialID sql.NullInt64) error {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf(`UPDATE %s SET %s = $1, %s = $2 WHERE id = $3`,
		s.tableName(), s.col("credential_id"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, credentialID, now, id)
	return err
}

func (s *SQLKnownClientStore) SetAutoStartOnRemoteRequest(ctx context.Context, id int64, enabled bool) error {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf(`UPDATE %s SET %s = $1, %s = $2 WHERE id = $3`,
		s.tableName(), s.col("auto_start_on_remote_request"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, enabled, now, id)
	return err
}

func (s *SQLKnownClientStore) SetCrossWorldSettings(ctx context.Context, id int64, allowedTargetClients, remoteScopes sql.NullString, remoteRequestsPerHour int) error {
	now := NewSQLiteTime(time.Now())
	query := fmt.Sprintf(`UPDATE %s SET %s = $1, %s = $2, %s = $3, %s = $4 WHERE id = $5`,
		s.tableName(),
		s.col("allowed_target_clients"), s.col("remote_scopes"),
		s.col("remote_requests_per_hour"), s.col("updated_at"))
	_, err := s.DB.ExecContext(ctx, query, allowedTargetClients, remoteScopes, remoteRequestsPerHour, now, id)
	return err
}

func (s *SQLKnownClientStore) Delete(ctx context.Context, id int64) error {
	_, err := s.DB.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE id = $1", s.tableName()), id)
	return err
}
