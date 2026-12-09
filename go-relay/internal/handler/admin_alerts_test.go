package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
)

// A refused subscription list must leave the stored destinations as they were.
// If the destinations change and the subscriptions do not, the old alerts go
// to the new destination.
func TestAdminAlertsPutConfigRefusedListKeepsDestinations(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	stored := &model.AlertConfig{
		DiscordWebhookURL: "https://discord.example/api/webhooks/1/old",
		EmailDestination:  "old@example.com",
	}
	if err := db.AlertConfigStore().Save(ctx, stored); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	router := AdminAlertsRouter(db)

	for name, subs := range map[string]string{
		"unknown alert type": `[{"alertType":"not_a_type","channel":"discord"}]`,
		"unknown channel":    `[{"alertType":"admin_login","channel":"pager"}]`,
		"empty channel":      `[{"alertType":"admin_login","channel":""}]`,
	} {
		t.Run(name, func(t *testing.T) {
			body := `{"discordWebhookUrl":"https://discord.example/api/webhooks/2/new","emailDestination":"new@example.com","subscriptions":` + subs + `}`
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/config", strings.NewReader(body)))
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400, body %s", rec.Code, rec.Body.String())
			}
			got, err := db.AlertConfigStore().Get(ctx)
			if err != nil {
				t.Fatalf("read config: %v", err)
			}
			if got.DiscordWebhookURL != stored.DiscordWebhookURL || got.EmailDestination != stored.EmailDestination {
				t.Errorf("destinations changed after a refused request: discord %q, email %q", got.DiscordWebhookURL, got.EmailDestination)
			}
		})
	}
}

// The metrics middleware copies each error body into the request log, thus a
// database error text must not go into the body.
func TestAdminAlertsDatabaseErrorTextStaysOutOfBody(t *testing.T) {
	db := newRevocationTestDB(t)
	router := AdminAlertsRouter(db)
	if err := db.Close(); err != nil {
		t.Fatalf("close database: %v", err)
	}

	requests := []struct {
		method, path, body string
	}{
		{http.MethodGet, "/config", ""},
		{http.MethodPut, "/config", `{"discordWebhookUrl":"","emailDestination":"","subscriptions":[]}`},
	}
	for _, r := range requests {
		t.Run(r.method+" "+r.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, httptest.NewRequest(r.method, r.path, strings.NewReader(r.body)))
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500, body %s", rec.Code, rec.Body.String())
			}
			lower := strings.ToLower(rec.Body.String())
			for _, leak := range []string{"sql", "database is closed", "closed"} {
				if strings.Contains(lower, leak) {
					t.Errorf("body holds driver text %q: %s", leak, rec.Body.String())
				}
			}
		})
	}
}

// A read fault must not look like an empty config. The admin page shows what
// the read returns, and a save of that form then erases the stored
// destinations.
func TestAdminAlertsGetConfigReadFaultIs500(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	stored := &model.AlertConfig{
		DiscordWebhookURL: "https://discord.example/api/webhooks/1/old",
		EmailDestination:  "old@example.com",
	}
	if err := db.AlertConfigStore().Save(ctx, stored); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	router := AdminAlertsRouter(db)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/config", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "old@example.com") {
		t.Fatalf("read before the fault: status %d, body %s", rec.Code, rec.Body.String())
	}

	// Only the config read fails. The subscription read still works.
	if err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
		_, err := tx.ExecContext(ctx, `ALTER TABLE AlertConfig RENAME TO AlertConfigGone`)
		return err
	}); err != nil {
		t.Fatalf("rename table: %v", err)
	}

	if _, err := db.AlertConfigStore().Get(ctx); err == nil {
		t.Error("Get returned no error for a failed read")
	}
	for _, r := range []struct{ method, path, body string }{
		{http.MethodGet, "/config", ""},
		{http.MethodPost, "/test", `{"channel":"discord"}`},
	} {
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(r.method, r.path, strings.NewReader(r.body)))
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s %s: status = %d, want 500, body %s", r.method, r.path, rec.Code, rec.Body.String())
		}
		if strings.Contains(strings.ToLower(rec.Body.String()), "no such table") {
			t.Errorf("%s %s: body holds driver text: %s", r.method, r.path, rec.Body.String())
		}
	}
}

// A database with no config row is not a fault: the config is empty.
func TestAlertConfigGetWithNoRowIsEmpty(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	if err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
		_, err := tx.ExecContext(ctx, `DELETE FROM AlertConfig`)
		return err
	}); err != nil {
		t.Fatalf("delete rows: %v", err)
	}
	cfg, err := db.AlertConfigStore().Get(ctx)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if cfg == nil || cfg.DiscordWebhookURL != "" || cfg.EmailDestination != "" {
		t.Errorf("config = %+v, want an empty config", cfg)
	}
}
