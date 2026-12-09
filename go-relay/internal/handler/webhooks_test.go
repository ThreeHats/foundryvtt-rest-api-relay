package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/go-chi/chi/v5"
)

// ── webhook management authorization ────────────────────────────────────────
//
// One account, two delegated keys, one world each. Key A must never see or
// touch the webhook key B created: its destination URL is credential
// material (third-party endpoints carry tokens in the path), and rewriting
// that URL would redirect world B's events to wherever key A likes.

const webhookOwnerUserID int64 = 1

func newWebhookTestDB(t *testing.T) *database.DB {
	t.Helper()
	t.Setenv("SQLITE_PATH", filepath.Join(t.TempDir(), "webhooks.db"))
	db, err := database.New(&config.Config{DBType: "sqlite"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// seedWebhook stores one webhook created by keyID and bound to clientIDs.
func seedWebhook(t *testing.T, db *database.DB, keyID int64, url string, clientIDs ...string) *model.Webhook {
	t.Helper()
	wh := &model.Webhook{UserID: webhookOwnerUserID, URL: url, Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	if keyID > 0 {
		wh.ApiKeyID = sql.NullInt64{Int64: keyID, Valid: true}
	}
	wh.SetScopedClientIDs(clientIDs)
	if err := db.WebhookStore().Create(context.Background(), wh); err != nil {
		t.Fatalf("seed webhook: %v", err)
	}
	return wh
}

// webhookRouter mounts the webhook routes with a fixed auth context, so each
// case runs as one specific key.
func webhookRouter(t *testing.T, db *database.DB, scopedKey *helpers.ScopedKeyInfo) http.Handler {
	t.Helper()
	cfg := &config.Config{WebhookURLAllowlist: urlguard.ParseAllowlist("*"), CredentialsEncryptionKey: testEncryptionKey}
	disp := service.NewWebhookDispatcher(db.WebhookStore(), db.UserStore(), db.ApiKeyStore(),
		cfg.WebhookURLAllowlist, "")

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			rc := &helpers.RequestContext{
				User:      &model.User{ID: webhookOwnerUserID},
				ScopedKey: scopedKey,
			}
			next.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), helpers.RequestContextKey, rc)))
		})
	})
	r.Post("/webhooks", webhookCreateHandler(db, cfg, disp))
	r.Get("/webhooks", webhookListHandler(db))
	r.Patch("/webhooks/{webhookId}", webhookUpdateHandler(db, cfg, disp))
	r.Delete("/webhooks/{webhookId}", webhookDeleteHandler(db, disp))
	return r
}

func doWebhookRequest(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// listedWebhookIDs returns the webhook IDs a list response exposed.
func listedWebhookIDs(t *testing.T, rec *httptest.ResponseRecorder) []int64 {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("list returned %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Webhooks []struct {
			ID int64 `json:"id"`
		} `json:"webhooks"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	ids := make([]int64, 0, len(out.Webhooks))
	for _, wh := range out.Webhooks {
		ids = append(ids, wh.ID)
	}
	if out.Total != len(ids) {
		t.Errorf("total = %d but %d webhooks returned", out.Total, len(ids))
	}
	return ids
}

// TestScopedKeyCannotSeeAnotherKeysWebhook covers the disclosure half: the
// list endpoint returns the caller's own webhooks only.
func TestScopedKeyCannotSeeAnotherKeysWebhook(t *testing.T) {
	db := newWebhookTestDB(t)
	mine := seedWebhook(t, db, 1, "https://example.com/mine", "foundry-x")
	theirs := seedWebhook(t, db, 2, "https://example.com/secret-token", "foundry-y")

	keyA := &helpers.ScopedKeyInfo{ID: 1, KeyPrefix: "keyA0000", ScopedClientIDs: []string{"foundry-x"}}
	got := listedWebhookIDs(t, doWebhookRequest(t, webhookRouter(t, db, keyA), http.MethodGet, "/webhooks", ""))
	if len(got) != 1 || got[0] != mine.ID {
		t.Fatalf("key A listed %v, want only its own webhook %d", got, mine.ID)
	}

	// The other key's destination URL must not appear anywhere in the body.
	rec := doWebhookRequest(t, webhookRouter(t, db, keyA), http.MethodGet, "/webhooks", "")
	if strings.Contains(rec.Body.String(), "secret-token") {
		t.Fatalf("another key's destination URL leaked: %s", rec.Body.String())
	}

	// A caller with no scoped key has no authority over any webhook: master
	// keys are not a credential any more.
	all := listedWebhookIDs(t, doWebhookRequest(t, webhookRouter(t, db, nil), http.MethodGet, "/webhooks", ""))
	if len(all) != 0 {
		t.Fatalf("a caller with no scoped key listed %v, want nothing (%d, %d exist)", all, mine.ID, theirs.ID)
	}
}

// TestScopedKeyCannotPatchOrDeleteAnotherKeysWebhook covers the tampering
// half: rewriting the destination URL would exfiltrate every event of a
// world the calling key cannot reach, and deleting it would blind the
// legitimate subscriber.
func TestScopedKeyCannotPatchOrDeleteAnotherKeysWebhook(t *testing.T) {
	db := newWebhookTestDB(t)
	victim := seedWebhook(t, db, 2, "https://example.com/legit", "foundry-y")

	keyA := &helpers.ScopedKeyInfo{ID: 1, KeyPrefix: "keyA0000", ScopedClientIDs: []string{"foundry-x"}}
	h := webhookRouter(t, db, keyA)
	path := "/webhooks/" + strconv.FormatInt(victim.ID, 10)

	rec := doWebhookRequest(t, h, http.MethodPatch, path, `{"url":"https://attacker.example/collect"}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("PATCH by a foreign key = %d, want 404: %s", rec.Code, rec.Body.String())
	}

	stored, err := db.WebhookStore().FindByID(context.Background(), victim.ID)
	if err != nil || stored == nil {
		t.Fatalf("reload webhook: %v", err)
	}
	if stored.URL != "https://example.com/legit" {
		t.Fatalf("destination URL was rewritten to %q", stored.URL)
	}

	rec = doWebhookRequest(t, h, http.MethodDelete, path, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE by a foreign key = %d, want 404", rec.Code)
	}
	if stored, _ := db.WebhookStore().FindByID(context.Background(), victim.ID); stored == nil {
		t.Fatal("a foreign key deleted the webhook")
	}
}

// TestCreatingKeyManagesItsOwnWebhook proves the rule does not lock the
// rightful owner out.
func TestCreatingKeyManagesItsOwnWebhook(t *testing.T) {
	db := newWebhookTestDB(t)
	wh := seedWebhook(t, db, 2, "https://example.com/legit", "foundry-y")

	keyB := &helpers.ScopedKeyInfo{ID: 2, KeyPrefix: "keyB0000", ScopedClientIDs: []string{"foundry-y"}}
	h := webhookRouter(t, db, keyB)
	path := "/webhooks/" + strconv.FormatInt(wh.ID, 10)

	rec := doWebhookRequest(t, h, http.MethodPatch, path, `{"url":"https://example.com/moved"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH by the creating key = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	stored, _ := db.WebhookStore().FindByID(context.Background(), wh.ID)
	if stored.URL != "https://example.com/moved" {
		t.Fatalf("URL = %q, want the updated value", stored.URL)
	}

	if rec := doWebhookRequest(t, h, http.MethodDelete, path, ""); rec.Code != http.StatusOK {
		t.Fatalf("DELETE by the creating key = %d, want 200", rec.Code)
	}
}

// TestNarrowedKeyLosesItsWebhook covers the second half of the rule: a key
// that can no longer reach the bound world loses the registration with it,
// so management authority never outlives the access it was granted for.
func TestNarrowedKeyLosesItsWebhook(t *testing.T) {
	db := newWebhookTestDB(t)
	wh := seedWebhook(t, db, 2, "https://example.com/legit", "foundry-y")

	narrowed := &helpers.ScopedKeyInfo{ID: 2, KeyPrefix: "keyB0000", ScopedClientIDs: []string{"foundry-z"}}
	h := webhookRouter(t, db, narrowed)

	if ids := listedWebhookIDs(t, doWebhookRequest(t, h, http.MethodGet, "/webhooks", "")); len(ids) != 0 {
		t.Fatalf("narrowed key listed %v, want nothing", ids)
	}
	rec := doWebhookRequest(t, h, http.MethodDelete, "/webhooks/"+strconv.FormatInt(wh.ID, 10), "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("DELETE by a narrowed key = %d, want 404", rec.Code)
	}
}

// TestAccountWideWebhookNeedsAnUnrestrictedKey covers the binding-free case:
// a webhook that receives events from every world can only be managed by a
// key that reaches every world.
func TestAccountWideWebhookNeedsAnUnrestrictedKey(t *testing.T) {
	db := newWebhookTestDB(t)
	wh := seedWebhook(t, db, 3, "https://example.com/all")

	restricted := &helpers.ScopedKeyInfo{ID: 3, KeyPrefix: "keyC0000", ScopedClientIDs: []string{"foundry-x"}}
	if ids := listedWebhookIDs(t, doWebhookRequest(t, webhookRouter(t, db, restricted), http.MethodGet, "/webhooks", "")); len(ids) != 0 {
		t.Fatalf("client-restricted key listed the account-wide webhook %v", ids)
	}

	unrestricted := &helpers.ScopedKeyInfo{ID: 3, KeyPrefix: "keyC0000"}
	ids := listedWebhookIDs(t, doWebhookRequest(t, webhookRouter(t, db, unrestricted), http.MethodGet, "/webhooks", ""))
	if len(ids) != 1 || ids[0] != wh.ID {
		t.Fatalf("unrestricted creating key listed %v, want %d", ids, wh.ID)
	}
}

// webhookLimitKey is a key with no client restriction, thus it can create and
// update a webhook in the limit tests.
// webhookKeyScopes are the two scopes that a key needs to create a webhook.
var webhookKeyScopes = []string{model.ScopeWebhooksManage, model.ScopeEventsSubscribe}

var webhookLimitKey = &helpers.ScopedKeyInfo{ID: 7, KeyPrefix: "keyL0000", Scopes: webhookKeyScopes}

// urlOfLen gives a valid webhook URL of exactly n bytes.
func urlOfLen(n int) string {
	const base = "https://example.com/"
	return base + strings.Repeat("a", n-len(base))
}

// TestWebhookFieldLimits: url and label have a size limit on create and on
// update. A value at the limit passes, and one over it gets 400 with a
// message that names the limit.
func TestWebhookFieldLimits(t *testing.T) {
	db := newWebhookTestDB(t)
	h := webhookRouter(t, db, webhookLimitKey)
	wh := seedWebhook(t, db, webhookLimitKey.ID, "https://example.com/seed")
	path := "/webhooks/" + strconv.FormatInt(wh.ID, 10)

	// "é" is 2 bytes: the label limit counts characters, not bytes.
	labelAt := strings.Repeat("é", maxWebhookLabelChars)
	cases := []struct {
		name, field, value string
		want               int
		wantMsg            string
	}{
		{"url at the limit", "url", urlOfLen(maxWebhookURLBytes), 0, ""},
		{"url over the limit", "url", urlOfLen(maxWebhookURLBytes + 1), http.StatusBadRequest, "2048 bytes"},
		{"label at the limit", "label", labelAt, 0, ""},
		{"label over the limit", "label", labelAt + "é", http.StatusBadRequest, "200 characters"},
	}
	for _, c := range cases {
		for _, method := range []string{http.MethodPost, http.MethodPatch} {
			t.Run(c.name+" "+method, func(t *testing.T) {
				fields := map[string]any{c.field: c.value}
				target, okStatus := path, http.StatusOK
				if method == http.MethodPost {
					target, okStatus = "/webhooks", http.StatusCreated
					fields["events"] = []string{"roll"}
					if c.field != "url" {
						fields["url"] = "https://example.com/hook"
					}
				}
				body, _ := json.Marshal(fields)
				rec := doWebhookRequest(t, h, method, target, string(body))
				want := c.want
				if want == 0 {
					want = okStatus
				}
				if rec.Code != want {
					t.Fatalf("status = %d, want %d: %.200s", rec.Code, want, rec.Body.String())
				}
				if c.wantMsg != "" && !strings.Contains(rec.Body.String(), c.wantMsg) {
					t.Fatalf("body = %s, want the limit %q in it", rec.Body.String(), c.wantMsg)
				}
			})
		}
	}

	// A refused update changed nothing.
	stored, _ := db.WebhookStore().FindByID(context.Background(), wh.ID)
	if len(stored.URL) > maxWebhookURLBytes || len([]rune(stored.Label)) > maxWebhookLabelChars {
		t.Fatalf("a value over the limit was stored: url %d bytes, label %d characters",
			len(stored.URL), len([]rune(stored.Label)))
	}
}

// TestWebhookDuplicateEventsStoredOnce: a repeated event is stored one time,
// on create and on update, and the order of the first occurrences stays.
func TestWebhookDuplicateEventsStoredOnce(t *testing.T) {
	db := newWebhookTestDB(t)
	h := webhookRouter(t, db, webhookLimitKey)

	rec := doWebhookRequest(t, h, http.MethodPost, "/webhooks",
		`{"url":"https://example.com/hook","events":["roll","chat","roll","roll","chat"]}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Webhook struct {
			ID     int64    `json:"id"`
			Events []string `json:"events"`
		} `json:"webhook"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got := strings.Join(created.Webhook.Events, ","); got != "roll,chat" {
		t.Fatalf("events in the create response = %q, want roll,chat", got)
	}
	stored, _ := db.WebhookStore().FindByID(context.Background(), created.Webhook.ID)
	if stored.Events != "roll,chat" {
		t.Fatalf("stored events after create = %q, want roll,chat", stored.Events)
	}

	rec = doWebhookRequest(t, h, http.MethodPatch, "/webhooks/"+strconv.FormatInt(created.Webhook.ID, 10),
		`{"events":["connect","connect","roll","connect"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update = %d: %s", rec.Code, rec.Body.String())
	}
	stored, _ = db.WebhookStore().FindByID(context.Background(), created.Webhook.ID)
	if stored.Events != "connect,roll" {
		t.Fatalf("stored events after update = %q, want connect,roll", stored.Events)
	}
}
