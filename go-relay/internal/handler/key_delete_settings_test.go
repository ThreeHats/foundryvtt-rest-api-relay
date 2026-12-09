package handler

import (
	"context"
	"database/sql"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// The notification settings of a key hold a mail address and a webhook URL.
// A delete of the key must delete them, and the settings of a second key stay.
func TestKeyDeleteRemovesItsNotificationSettings(t *testing.T) {
	forEachAccountDeleteBackend(t, func(t *testing.T, db *database.DB, _ *accountSchema) {
		ctx := context.Background()
		user := seedUser(t, db)
		keys := make([]*model.ApiKey, 3)
		for i := range keys {
			keys[i] = &model.ApiKey{UserID: user.ID, Name: "k", Scopes: "entity:read", Enabled: true}
			if err := db.ApiKeyStore().Create(ctx, keys[i]); err != nil {
				t.Fatalf("create key: %v", err)
			}
			settings := &model.ApiKeyNotificationSettings{
				ApiKeyID:    keys[i].ID,
				NotifyEmail: sql.NullString{String: "owner@example.com", Valid: true},
			}
			if err := db.ApiKeyNotificationSettingsStore().Upsert(ctx, settings); err != nil {
				t.Fatalf("save settings: %v", err)
			}
		}
		has := func(key *model.ApiKey) bool {
			t.Helper()
			settings, err := db.ApiKeyNotificationSettingsStore().FindByApiKey(ctx, key.ID)
			if err != nil {
				t.Fatalf("read settings: %v", err)
			}
			return settings != nil
		}

		if err := db.ApiKeyStore().Delete(ctx, keys[0].ID); err != nil {
			t.Fatalf("delete key: %v", err)
		}
		if has(keys[0]) {
			t.Fatal("the settings of the deleted key are still there")
		}
		if !has(keys[1]) || !has(keys[2]) {
			t.Fatal("the delete of one key removed the settings of a different key")
		}

		if _, err := db.ApiKeyStore().DeleteAllByUser(ctx, user.ID); err != nil {
			t.Fatalf("delete all keys: %v", err)
		}
		if has(keys[1]) || has(keys[2]) {
			t.Fatal("settings are still there after the delete of all keys")
		}
	})
}
