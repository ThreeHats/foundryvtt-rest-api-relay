package database

// Regression tests: a KnownClient Upsert from re-pair, WS reconnect, or "add
// browser" must never blank stored cross-world settings, fingerprint, publicUrl,
// or world metadata (the COALESCE(NULLIF(...)) preserve-on-empty branch).
//
// SQLite always runs; Postgres runs when TEST_DATABASE_URL is set.

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// preservationBackends returns a freshly migrated DB per available backend.
func preservationBackends(t *testing.T) map[string]*DB {
	t.Helper()
	backends := map[string]*DB{}

	sqlite := newSQLiteTestDB(t)
	if err := sqlite.Migrate(); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	backends["sqlite"] = sqlite

	if hasPostgres() {
		pg := newPostgresTestDB(t)
		if err := pg.Migrate(); err != nil {
			t.Fatalf("migrate postgres: %v", err)
		}
		backends["postgres"] = pg
	}
	return backends
}

func hasPostgres() bool {
	// Mirrors newPostgresTestDB's skip condition without calling t.Skip here.
	return os.Getenv("TEST_DATABASE_URL") != ""
}

func createPreservationUser(t *testing.T, db *DB, email string) *model.User {
	t.Helper()
	apiKey, err := model.GenerateAPIKey()
	if err != nil {
		t.Fatalf("generate api key: %v", err)
	}
	user := &model.User{
		Email:              email,
		Password:           "hashed-password",
		APIKey:             apiKey,
		SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		EmailVerified:      true,
	}
	if err := db.UserStore().Create(context.Background(), user); err != nil {
		t.Fatalf("UserStore.Create: %v", err)
	}
	return user
}

// firstPairUpsert mirrors what the exchange handler writes on a first pair.
func firstPairUpsert(t *testing.T, db *DB, userID int64, clientID string) *model.KnownClient {
	t.Helper()
	kc := &model.KnownClient{
		UserID:            userID,
		ClientID:          clientID,
		WorldID:           sql.NullString{String: "test-world", Valid: true},
		WorldTitle:        sql.NullString{String: "Test World", Valid: true},
		SystemID:          sql.NullString{String: "dnd5e", Valid: true},
		SystemTitle:       sql.NullString{String: "DnD 5e", Valid: true},
		SystemVersion:     sql.NullString{String: "5.0.4", Valid: true},
		FoundryVersion:    sql.NullString{String: "13.348", Valid: true},
		ServerFingerprint: sql.NullString{String: "fp-abc123", Valid: true},
		PublicUrl:         sql.NullString{String: "http://foundry.internal:30000", Valid: true},
	}
	if err := db.KnownClientStore().Upsert(context.Background(), kc); err != nil {
		t.Fatalf("first-pair Upsert: %v", err)
	}
	return kc
}

func TestRemoteRequestsPerHourSurvivesRepair(t *testing.T) {
	for backend, db := range preservationBackends(t) {
		t.Run(backend, func(t *testing.T) {
			ctx := context.Background()
			user := createPreservationUser(t, db, "repair-"+backend+"@migtest.local")

			// First pair + an approval that grants cross-world settings.
			firstPairUpsert(t, db, user.ID, "fvtt_repair")
			kc, err := db.KnownClientStore().FindByClientID(ctx, user.ID, "fvtt_repair")
			if err != nil || kc == nil {
				t.Fatalf("FindByClientID after first pair: %v", err)
			}
			if err := db.KnownClientStore().SetCrossWorldSettings(ctx, kc.ID,
				sql.NullString{String: "fvtt_target", Valid: true},
				sql.NullString{String: "entity:read,roll", Valid: true},
				25,
			); err != nil {
				t.Fatalf("SetCrossWorldSettings: %v", err)
			}

			// A normal pairing code carries no cross-world settings, so the handler
			// skips SetCrossWorldSettings: the Upsert alone must preserve the limit.
			firstPairUpsert(t, db, user.ID, "fvtt_repair")

			after, err := db.KnownClientStore().FindByClientID(ctx, user.ID, "fvtt_repair")
			if err != nil || after == nil {
				t.Fatalf("FindByClientID after re-pair: %v", err)
			}
			if after.RemoteRequestsPerHour != 25 {
				t.Errorf("remoteRequestsPerHour reset to %d on re-pair, want 25", after.RemoteRequestsPerHour)
			}
			if got := after.AllowedTargetClients.String; got != "fvtt_target" {
				t.Errorf("allowedTargetClients = %q after re-pair, want fvtt_target", got)
			}
			if got := after.RemoteScopes.String; got != "entity:read,roll" {
				t.Errorf("remoteScopes = %q after re-pair, want entity:read,roll", got)
			}
		})
	}
}

func TestUpsertPreservesFingerprintAcrossReconnect(t *testing.T) {
	for backend, db := range preservationBackends(t) {
		t.Run(backend, func(t *testing.T) {
			ctx := context.Background()
			user := createPreservationUser(t, db, "reconnect-"+backend+"@migtest.local")
			firstPairUpsert(t, db, user.ID, "fvtt_reconnect")

			// A WS connect carries no fingerprint or publicUrl; both must survive.
			wsConnect := &model.KnownClient{
				UserID:         user.ID,
				ClientID:       "fvtt_reconnect",
				WorldID:        sql.NullString{String: "test-world", Valid: true},
				WorldTitle:     sql.NullString{String: "Test World", Valid: true},
				SystemID:       sql.NullString{String: "dnd5e", Valid: true},
				FoundryVersion: sql.NullString{String: "13.348", Valid: true},
				IsOnline:       true,
			}
			if err := db.KnownClientStore().Upsert(ctx, wsConnect); err != nil {
				t.Fatalf("WS-connect Upsert: %v", err)
			}

			after, err := db.KnownClientStore().FindByClientID(ctx, user.ID, "fvtt_reconnect")
			if err != nil || after == nil {
				t.Fatalf("FindByClientID after reconnect: %v", err)
			}
			if got := after.ServerFingerprint.String; got != "fp-abc123" {
				t.Errorf("serverFingerprint = %q after reconnect, want fp-abc123 (blanked by upsert?)", got)
			}
			if got := after.PublicUrl.String; got != "http://foundry.internal:30000" {
				t.Errorf("publicUrl = %q after reconnect, want preserved value", got)
			}
			if !bool(after.IsOnline) {
				t.Error("isOnline should be overwritten (not preserved) on reconnect")
			}

			// A later re-pair finds the row by fingerprint and reuses the clientId.
			byFP, err := db.KnownClientStore().FindByServerFingerprint(ctx, user.ID, "fp-abc123")
			if err != nil || byFP == nil {
				t.Fatalf("FindByServerFingerprint after reconnect: %v", err)
			}
			if byFP.ClientID != "fvtt_reconnect" {
				t.Errorf("re-pair via fingerprint resolves clientId %q, want fvtt_reconnect", byFP.ClientID)
			}
		})
	}
}

func TestAddBrowserExchangeKeepsWorldMetadata(t *testing.T) {
	for backend, db := range preservationBackends(t) {
		t.Run(backend, func(t *testing.T) {
			ctx := context.Background()
			user := createPreservationUser(t, db, "addbrowser-"+backend+"@migtest.local")
			firstPairUpsert(t, db, user.ID, "fvtt_addbrowser")

			// "Add browser" upserts userId+clientId only, no world/system fields.
			addBrowser := &model.KnownClient{
				UserID:    user.ID,
				ClientID:  "fvtt_addbrowser",
				PublicUrl: sql.NullString{String: "http://foundry.internal:30000", Valid: true},
			}
			if err := db.KnownClientStore().Upsert(ctx, addBrowser); err != nil {
				t.Fatalf("add-browser Upsert: %v", err)
			}

			after, err := db.KnownClientStore().FindByClientID(ctx, user.ID, "fvtt_addbrowser")
			if err != nil || after == nil {
				t.Fatalf("FindByClientID after add-browser: %v", err)
			}
			checks := map[string][2]string{
				"worldId":        {after.WorldID.String, "test-world"},
				"worldTitle":     {after.WorldTitle.String, "Test World"},
				"systemId":       {after.SystemID.String, "dnd5e"},
				"systemTitle":    {after.SystemTitle.String, "DnD 5e"},
				"systemVersion":  {after.SystemVersion.String, "5.0.4"},
				"foundryVersion": {after.FoundryVersion.String, "13.348"},
			}
			for field, gotWant := range checks {
				if gotWant[0] != gotWant[1] {
					t.Errorf("%s = %q after add-browser exchange, want %q (metadata blanked)", field, gotWant[0], gotWant[1])
				}
			}
		})
	}
}
