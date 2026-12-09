package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// A webhook delivers only while its key holds events:subscribe. A key with no
// such scope must not get a webhook that looks active and never delivers.
func TestWebhookCreateNeedsTheSubscribeScope(t *testing.T) {
	db := newWebhookTestDB(t)
	body := `{"url":"https://example.com/hook","events":["roll"]}`

	without := &helpers.ScopedKeyInfo{ID: 1, KeyPrefix: "keyA0000", Scopes: []string{model.ScopeWebhooksManage}}
	rec := doWebhookRequest(t, webhookRouter(t, db, without), http.MethodPost, "/webhooks", body)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), model.ScopeEventsSubscribe) {
		t.Fatalf("create with no events:subscribe = %d %s, want 400 that names the scope", rec.Code, rec.Body.String())
	}
	if rows, _ := db.WebhookStore().FindAllByUser(context.Background(), webhookOwnerUserID); len(rows) != 0 {
		t.Fatalf("the refused create stored %d webhooks", len(rows))
	}

	with := &helpers.ScopedKeyInfo{ID: 1, KeyPrefix: "keyA0000", Scopes: []string{model.ScopeWebhooksManage, model.ScopeEventsSubscribe}}
	rec = doWebhookRequest(t, webhookRouter(t, db, with), http.MethodPost, "/webhooks", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create with events:subscribe = %d %s, want 201", rec.Code, rec.Body.String())
	}
}

// A key that lost events:subscribe can still disable, rename and move its
// webhook. It cannot enable the webhook or change its events: those changes
// tell the caller that deliveries will come.
func TestWebhookPatchNeedsTheSubscribeScopeToEnableOrChangeEvents(t *testing.T) {
	db := newWebhookTestDB(t)
	without := &helpers.ScopedKeyInfo{ID: 1, KeyPrefix: "keyA0000", Scopes: []string{model.ScopeWebhooksManage}}
	router := webhookRouter(t, db, without)

	disabled := seedWebhook(t, db, 1, "https://example.com/off")
	if err := db.WebhookStore().UpdateFields(context.Background(), disabled.ID, model.WebhookFields{Enabled: ptrTo(false)}); err != nil {
		t.Fatalf("disable: %v", err)
	}
	enabled := seedWebhook(t, db, 1, "https://example.com/on")
	path := func(wh *model.Webhook) string { return "/webhooks/" + strconv.FormatInt(wh.ID, 10) }

	refused := []struct{ name, path, body string }{
		{"enable", path(disabled), `{"enabled":true}`},
		{"change events", path(enabled), `{"events":["chat"]}`},
	}
	for _, c := range refused {
		rec := doWebhookRequest(t, router, http.MethodPatch, c.path, c.body)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), model.ScopeEventsSubscribe) {
			t.Errorf("%s with no events:subscribe = %d %s, want 400 that names the scope", c.name, rec.Code, rec.Body.String())
		}
	}
	if got, _ := db.WebhookStore().FindByID(context.Background(), disabled.ID); got.Enabled {
		t.Error("the refused PATCH enabled the webhook")
	}
	if got, _ := db.WebhookStore().FindByID(context.Background(), enabled.ID); got.Events != model.WebhookEventRoll {
		t.Errorf("the refused PATCH changed the events to %q", got.Events)
	}

	permitted := []struct{ name, path, body string }{
		{"disable", path(enabled), `{"enabled":false}`},
		{"label", path(enabled), `{"label":"new"}`},
		{"url", path(enabled), `{"url":"https://example.com/moved"}`},
		// The webhook is already disabled, thus this value enables nothing.
		{"enabled value that does not change", path(disabled), `{"enabled":false}`},
	}
	for _, c := range permitted {
		if rec := doWebhookRequest(t, router, http.MethodPatch, c.path, c.body); rec.Code != http.StatusOK {
			t.Errorf("%s with no events:subscribe = %d %s, want 200", c.name, rec.Code, rec.Body.String())
		}
	}

	with := &helpers.ScopedKeyInfo{ID: 1, KeyPrefix: "keyA0000", Scopes: []string{model.ScopeWebhooksManage, model.ScopeEventsSubscribe}}
	router = webhookRouter(t, db, with)
	for _, c := range refused {
		if rec := doWebhookRequest(t, router, http.MethodPatch, c.path, c.body); rec.Code != http.StatusOK {
			t.Errorf("%s with events:subscribe = %d %s, want 200", c.name, rec.Code, rec.Body.String())
		}
	}
}
