package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
)

// hookedBody runs hook one time, at the first read. The PATCH handler reads the
// body after it reads the webhook row, thus the hook runs between the read and
// the write of the handler.
type hookedBody struct {
	io.Reader
	hook func()
}

func (b *hookedBody) Read(p []byte) (int, error) {
	if b.hook != nil {
		b.hook()
		b.hook = nil
	}
	return b.Reader.Read(p)
}

// TestWebhookPatchKeepsAnAutoDisable: the dispatcher disables a webhook while
// a PATCH of its label is in progress. The PATCH must not enable it again.
func TestWebhookPatchKeepsAnAutoDisable(t *testing.T) {
	db := newWebhookTestDB(t)
	ctx := context.Background()
	wh := seedWebhook(t, db, 2, "https://example.com/hook", "foundry-y")
	key := &helpers.ScopedKeyInfo{ID: 2, KeyPrefix: "keyB0000", ScopedClientIDs: []string{"foundry-y"}}
	h := webhookRouter(t, db, key)

	for _, body := range []string{`{"label":"renamed"}`, `{"label":"renamed","enabled":true}`} {
		if err := db.WebhookStore().UpdateFields(ctx, wh.ID, model.WebhookFields{Enabled: ptrTo(true), ResetFailures: true}); err != nil {
			t.Fatalf("reset webhook: %v", err)
		}
		req := httptest.NewRequest(http.MethodPatch, "/webhooks/"+strconv.FormatInt(wh.ID, 10), &hookedBody{
			Reader: strings.NewReader(body),
			hook: func() {
				for range service.WebhookDisableAfterFailures {
					if _, err := db.WebhookStore().RecordFailure(ctx, wh.ID, 500, "endpoint returned status 500", service.WebhookDisableAfterFailures); err != nil {
						t.Errorf("record failure: %v", err)
					}
				}
			},
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("PATCH %s = %d: %s", body, rec.Code, rec.Body.String())
		}

		stored, _ := db.WebhookStore().FindByID(ctx, wh.ID)
		if stored.Label != "renamed" {
			t.Errorf("PATCH %s: label = %q, want the new value", body, stored.Label)
		}
		if stored.Enabled {
			t.Errorf("PATCH %s enabled a webhook that the dispatcher disabled", body)
		}
		if stored.ConsecutiveFailures != service.WebhookDisableAfterFailures || !stored.LastError.Valid {
			t.Errorf("PATCH %s replaced the delivery columns: failures=%d lastError=%v", body, stored.ConsecutiveFailures, stored.LastError)
		}
		if !strings.Contains(rec.Body.String(), `"enabled":false`) {
			t.Errorf("PATCH %s: the response does not show the current state: %s", body, rec.Body.String())
		}
	}
}

// TestWebhookPatchEnablesADisabledWebhook: the caller reads a disabled webhook
// and enables it. The failure count and the last error start again.
func TestWebhookPatchEnablesADisabledWebhook(t *testing.T) {
	db := newWebhookTestDB(t)
	ctx := context.Background()
	wh := seedWebhook(t, db, 2, "https://example.com/hook", "foundry-y")
	for range service.WebhookDisableAfterFailures {
		if _, err := db.WebhookStore().RecordFailure(ctx, wh.ID, 500, "endpoint returned status 500", service.WebhookDisableAfterFailures); err != nil {
			t.Fatalf("record failure: %v", err)
		}
	}
	key := &helpers.ScopedKeyInfo{ID: 2, KeyPrefix: "keyB0000", ScopedClientIDs: []string{"foundry-y"}, Scopes: webhookKeyScopes}
	rec := doWebhookRequest(t, webhookRouter(t, db, key), http.MethodPatch,
		"/webhooks/"+strconv.FormatInt(wh.ID, 10), `{"enabled":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH = %d: %s", rec.Code, rec.Body.String())
	}
	stored, _ := db.WebhookStore().FindByID(ctx, wh.ID)
	if !stored.Enabled || stored.ConsecutiveFailures != 0 || stored.LastError.Valid {
		t.Errorf("enabled=%v failures=%d lastError=%v, want an enabled webhook with no failures",
			stored.Enabled, stored.ConsecutiveFailures, stored.LastError)
	}
}

// TestFindAllEnabledReadsOnlyTheNeedsColumns: the startup load reads each
// enabled webhook of each account, thus it must not read the large columns.
func TestFindAllEnabledReadsOnlyTheNeedsColumns(t *testing.T) {
	db := newWebhookTestDB(t)
	ctx := context.Background()
	seedWebhook(t, db, 2, "https://example.com/hook", "foundry-y")
	off := seedWebhook(t, db, 2, "https://example.com/off", "foundry-y")
	if err := db.WebhookStore().UpdateFields(ctx, off.ID, model.WebhookFields{Enabled: ptrTo(false)}); err != nil {
		t.Fatalf("disable webhook: %v", err)
	}

	rows, err := db.WebhookStore().FindAllEnabled(ctx)
	if err != nil {
		t.Fatalf("FindAllEnabled: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want the 1 enabled webhook", len(rows))
	}
	row := rows[0]
	if row.UserID != webhookOwnerUserID || !row.MatchesEvent(model.WebhookEventRoll) {
		t.Errorf("row lacks the columns that the needs cache reads: %+v", row)
	}
	if row.URL != "" || row.Secret != "" || row.ScopedClientIDs != "" {
		t.Errorf("row holds columns that the needs cache does not read: %+v", row)
	}
}

func ptrTo[T any](v T) *T { return &v }
