package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

// Stops a hostile key filling the table, while leaving room for real integrations.
const maxWebhooksPerAccount = 50

// Every field is optional on PATCH; url and events are mandatory on POST.
type webhookRequestBody struct {
	URL     *string  `json:"url"`
	Events  []string `json:"events"`
	Label   *string  `json:"label"`
	Enabled *bool    `json:"enabled"`
}

// webhookJSON NEVER holds the HMAC secret; only create returns it, once.
func webhookJSON(wh *model.Webhook) map[string]any {
	out := map[string]any{
		"id":                  wh.ID,
		"url":                 wh.URL,
		"events":              wh.GetEvents(),
		"label":               wh.Label,
		"enabled":             wh.Enabled,
		"consecutiveFailures": wh.ConsecutiveFailures,
		"lastStatus":          nil,
		"lastError":           nil,
		"lastDeliveryAt":      nil,
		"createdAt":           wh.CreatedAt,
		"updatedAt":           wh.UpdatedAt,
	}
	if wh.LastStatus.Valid {
		out["lastStatus"] = wh.LastStatus.Int64
	}
	if wh.LastError.Valid {
		out["lastError"] = wh.LastError.String
	}
	if wh.LastDeliveryAt != nil && wh.LastDeliveryAt.Valid {
		out["lastDeliveryAt"] = *wh.LastDeliveryAt
	}
	return out
}

// maxWebhookURLBytes and maxWebhookLabelChars bound a webhook row. The
// dispatcher loads each enabled row of the account on each event, thus a row
// with no limit lets one account use up the memory of the instance.
const (
	maxWebhookURLBytes   = 2048
	maxWebhookLabelChars = 200
)

func webhookURLLengthError(url string) string {
	if len(url) > maxWebhookURLBytes {
		return fmt.Sprintf("'url' is too long (the limit is %d bytes)", maxWebhookURLBytes)
	}
	return ""
}

func webhookLabelLengthError(label string) string {
	if utf8.RuneCountInString(label) > maxWebhookLabelChars {
		return fmt.Sprintf("'label' is too long (the limit is %d characters)", maxWebhookLabelChars)
	}
	return ""
}

// uniqueWebhookEvents removes each repeated event and keeps the order.
func uniqueWebhookEvents(events []string) []string {
	seen := make(map[string]struct{}, len(model.ValidWebhookEvents))
	out := make([]string, 0, len(model.ValidWebhookEvents))
	for _, e := range events {
		if _, dup := seen[e]; dup {
			continue
		}
		seen[e] = struct{}{}
		out = append(out, e)
	}
	return out
}

func validateWebhookEventsParam(events []string) string {
	if len(events) == 0 {
		return "'events' is required (non-empty array of event types: " + strings.Join(model.ValidWebhookEvents, ", ") + ")"
	}
	if bad := model.ValidateWebhookEvents(events); bad != "" {
		return fmt.Sprintf("Unknown event type %q (valid events: %s)", bad, strings.Join(model.ValidWebhookEvents, ", "))
	}
	return ""
}

// webhookManageableBy mirrors at management time what the client binding does at
// delivery time; without it one delegated key could read another's destination
// URL, redirect its deliveries, or delete it.
//
// A key manages only what it created, and only while it can still reach every
// client that webhook receives events from, thus a binding of "every client"
// needs a key with no client restriction, and narrowing a key drops its
// management along with its deliveries. A caller with no scoped key manages
// nothing.
func webhookManageableBy(wh *model.Webhook, scopedKey *helpers.ScopedKeyInfo) bool {
	if scopedKey == nil {
		return false
	}
	if !wh.ApiKeyID.Valid || wh.ApiKeyID.Int64 != scopedKey.ID {
		return false
	}
	ids := wh.GetScopedClientIDs()
	if len(ids) == 0 {
		return !scopedKey.HasClientRestrictions()
	}
	for _, clientID := range ids {
		if !scopedKey.CanAccessClient(clientID) {
			return false
		}
	}
	return true
}

// refuseUserBoundWebhookKey writes 403 for a key that is bound to a Foundry
// user. A webhook delivers GM-level events, and the dispatcher does not filter
// them for one user. Delete stays open, so such a key can remove what it made.
func refuseUserBoundWebhookKey(w http.ResponseWriter, reqCtx *helpers.RequestContext) bool {
	if reqCtx.ScopedKey == nil || !reqCtx.ScopedKey.IsUserBound() {
		return false
	}
	helpers.WriteError(w, http.StatusForbidden, "A key that is bound to a Foundry user cannot create or change webhooks")
	return true
}

// refuseKeyWithNoSubscribeScope writes 400 for a key that does not hold
// events:subscribe. The dispatcher sends an event only while the creating key
// holds that scope, thus the webhook of such a key would look active and never
// deliver. A caller with no scoped key does not get to this check: create
// refuses it, and it manages no webhook.
func refuseKeyWithNoSubscribeScope(w http.ResponseWriter, reqCtx *helpers.RequestContext) bool {
	if reqCtx.ScopedKey == nil || reqCtx.ScopedKey.HasScope(model.ScopeEventsSubscribe) {
		return false
	}
	helpers.WriteError(w, http.StatusBadRequest,
		"This API key does not have the "+model.ScopeEventsSubscribe+" scope. A webhook sends events only while its key has that scope. Add the scope to the key, then send the request again.")
	return true
}

// requireWebhookOwner needs both account ownership and key authority (see
// webhookManageableBy). Both refusals return 404, not 403, so a caller cannot
// confirm a webhook exists. Returns nil after writing the error response.
func requireWebhookOwner(w http.ResponseWriter, r *http.Request, db *database.DB, reqCtx *helpers.RequestContext, userID int64) *model.Webhook {
	id, err := strconv.ParseInt(chi.URLParam(r, "webhookId"), 10, 64)
	if err != nil || id <= 0 {
		helpers.WriteError(w, http.StatusBadRequest, "Invalid webhook ID")
		return nil
	}
	wh, err := db.WebhookStore().FindByID(r.Context(), id)
	if err != nil {
		helpers.WriteError(w, http.StatusInternalServerError, "Failed to load webhook")
		return nil
	}
	if wh == nil || wh.UserID != userID {
		helpers.WriteError(w, http.StatusNotFound, "Webhook not found")
		return nil
	}
	if !webhookManageableBy(wh, reqCtx.ScopedKey) {
		keyPrefix := ""
		if reqCtx.ScopedKey != nil {
			keyPrefix = reqCtx.ScopedKey.KeyPrefix
		}
		log.Warn().Int64("webhookId", wh.ID).Int64("userId", userID).
			Str("keyPrefix", keyPrefix).
			Msg("Key tried to manage a webhook it did not create")
		helpers.WriteError(w, http.StatusNotFound, "Webhook not found")
		return nil
	}
	return wh
}

// reloadWebhookNeeds reloads the needs cache of the account after a webhook
// write. The row is written, thus the reload must complete also when the
// caller closed the connection: nothing does the reload again, and events
// would follow the old state until the next webhook change of the account.
func reloadWebhookNeeds(r *http.Request, disp *service.WebhookDispatcher, userID int64) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 10*time.Second)
	defer cancel()
	disp.ReloadUser(ctx, userID)
}

// Register an outbound webhook
//
// Registers a URL that receives signed POST callbacks. A callback goes out
// each time a subscribed event happens on any Foundry world that is connected
// under this account. The supported events are roll, chat, combat-start,
// combat-end, hp-change, connect, and disconnect. The response holds the HMAC
// secret ONE time, thus you must store it. Every delivery carries an
// X-Webhook-Id header, which identifies one event for one webhook. Each retry
// of a delivery has the same X-Webhook-Id, thus a receiver can drop a repeat.
// Every delivery carries an X-Webhook-Signature: sha256=&lt;hex&gt; header.
// That header holds the HMAC-SHA256, with this secret, of the X-Webhook-Id
// value, a dot, and the raw request body. Every delivery also carries an
// X-Webhook-Event header. A delivery retries up to 3 times with exponential
// backoff. After 10 failed deliveries in a row, the relay disables
// the webhook. The relay refuses a destination that reaches its own
// infrastructure: a loopback, link-local, or cloud-internal address. A private
// LAN address is permitted, and WEBHOOK_URL_ALLOWLIST adds more exceptions. A webhook that you create with a client-scoped
// key receives events only from the clients that the key can reach. Its
// deliveries stop when you delete, disable, or expire that key, when you
// narrow it to other clients, or when you remove the events:subscribe scope.
// This endpoint needs the webhooks:manage scope, which is not a default scope:
// a webhook is a lasting outbound destination, thus it is more than the
// read-only events:subscribe scope that the deliveries need. A key that is
// bound to a Foundry user cannot have this scope, and gets 403. The key must
// also have the events:subscribe scope. A key without it gets 400, because its
// webhook could never deliver. Only the creating key can list, update, or
// delete the webhook. Every other key on the account gets 404. A url of more
// than 2048 bytes or a label of more than 200 characters gets 400.
// @tag Webhooks
// @param {string} url [body,required] Destination URL (http/https, not a loopback or cloud-internal address) that receives the POST callbacks. At most 2048 bytes
// @param {array} events [body,required] Event types to subscribe to (roll, chat, combat-start, combat-end, hp-change, connect, disconnect). The relay stores a repeated event one time
// @param {string} label [body] Optional human-readable label. At most 200 characters
// @returns webhook object plus the signing `secret` (shown only in this response)
func webhookCreateHandler(db *database.DB, cfg *config.Config, disp *service.WebhookDispatcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		user, ok := reqCtx.GetUser()
		if !ok {
			helpers.WriteError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		// The route group refuses a caller with no scoped key. A webhook with no
		// creating key would pass each key check, thus this handler refuses too.
		if reqCtx.ScopedKey == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "A scoped API key is required for API calls. Create one from your dashboard.")
			return
		}
		if refuseUserBoundWebhookKey(w, reqCtx) {
			return
		}
		if refuseKeyWithNoSubscribeScope(w, reqCtx) {
			return
		}

		var body webhookRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
			return
		}
		if body.URL == nil || strings.TrimSpace(*body.URL) == "" {
			helpers.WriteError(w, http.StatusBadRequest, "'url' is required")
			return
		}
		url := strings.TrimSpace(*body.URL)
		if msg := webhookURLLengthError(url); msg != "" {
			helpers.WriteError(w, http.StatusBadRequest, msg)
			return
		}
		label := ""
		if body.Label != nil {
			label = strings.TrimSpace(*body.Label)
		}
		if msg := webhookLabelLengthError(label); msg != "" {
			helpers.WriteError(w, http.StatusBadRequest, msg)
			return
		}
		if msg := validateWebhookEventsParam(body.Events); msg != "" {
			helpers.WriteError(w, http.StatusBadRequest, msg)
			return
		}
		// SSRF guard (WEBHOOK_URL_ALLOWLIST), re-checked at every dispatch.
		if err := urlguard.Validate(r.Context(), url, cfg.WebhookURLAllowlist); err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid webhook URL: "+err.Error())
			return
		}

		existing, err := db.WebhookStore().FindAllByUser(r.Context(), user.ID)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to check existing webhooks")
			return
		}
		if len(existing) >= maxWebhooksPerAccount {
			helpers.WriteError(w, http.StatusBadRequest,
				fmt.Sprintf("Webhook limit reached (%d per account)", maxWebhooksPerAccount))
			return
		}

		secret, err := model.GenerateWebhookSecret()
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate webhook secret")
			return
		}
		enc, err := service.Encrypt(secret, cfg.CredentialsEncryptionKey)
		if err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to encrypt webhook secret")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to store webhook secret")
			return
		}

		wh := &model.Webhook{
			UserID:    user.ID,
			URL:       url,
			Secret:    enc.Ciphertext,
			SecretIv:  enc.IV,
			SecretTag: enc.AuthTag,
			Label:     label,
			Enabled:   true,
		}
		wh.SetEvents(uniqueWebhookEvents(body.Events))
		wh.ApiKeyID = sql.NullInt64{Int64: reqCtx.ScopedKey.ID, Valid: true}
		ids := reqCtx.ScopedKey.ScopedClientIDs
		if len(ids) == 0 && reqCtx.ScopedKey.ScopedClientID != "" {
			ids = []string{reqCtx.ScopedKey.ScopedClientID}
		}
		wh.SetScopedClientIDs(ids)

		if err := db.WebhookStore().Create(r.Context(), wh); err != nil {
			log.Error().Err(err).Int64("userId", user.ID).Msg("Failed to create webhook")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to create webhook")
			return
		}

		reloadWebhookNeeds(r, disp, user.ID)
		log.Info().Int64("webhookId", wh.ID).Int64("userId", user.ID).Str("events", wh.Events).Msg("Webhook registered")

		helpers.WriteJSON(w, http.StatusCreated, map[string]any{
			"webhook": webhookJSON(wh),
			"secret":  secret,
		})
	}
}

// List registered webhooks
//
// Returns the outbound webhooks of this account that the calling key may
// manage, including enabled state, consecutive failure count and last
// delivery status and error. A key sees only the webhooks it created, and only
// while it can still reach the clients that those webhooks are bound to. The
// API never returns an HMAC secret again, because it shows the secret one time
// at creation.
// @tag Webhooks
// @returns webhooks array plus total count
func webhookListHandler(db *database.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		user, ok := reqCtx.GetUser()
		if !ok {
			helpers.WriteError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		webhooks, err := db.WebhookStore().FindAllByUser(r.Context(), user.ID)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to list webhooks")
			return
		}
		out := make([]map[string]any, 0, len(webhooks))
		for _, wh := range webhooks {
			// A destination URL is credential material (a third-party endpoint can
			// carry a token in its path), so a scoped key sees only its own.
			if !webhookManageableBy(wh, reqCtx.ScopedKey) {
				continue
			}
			out = append(out, webhookJSON(wh))
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"webhooks": out,
			"total":    len(out),
		})
	}
}

// Update a webhook
//
// Updates url, events, label and/or enabled state of a webhook. The URL is
// checked again against the SSRF policy. When you enable a webhook again, the
// relay resets the counter of failures in a row and clears the last error. A
// key can update only the webhooks it created. Any other webhook returns 404.
// A key that is bound to a Foundry user gets 403. A url of more than 2048 bytes
// or a label of more than 200 characters gets 400. A request that enables a
// disabled webhook or sends events needs a key with the events:subscribe scope.
// A key without it gets 400. Such a key can still disable the webhook and
// change its url and label.
// @tag Webhooks
// @param {string} webhookId [params,required] Webhook ID
// @param {string} url [body] New destination URL (re-validated). At most 2048 bytes
// @param {array} events [body] Replacement event type list (non-empty). The relay stores a repeated event one time. Needs a key with the events:subscribe scope
// @param {string} label [body] New label. At most 200 characters
// @param {boolean} enabled [body] Enable or disable deliveries. To enable a disabled webhook, the key needs the events:subscribe scope
// @returns updated webhook object (no secret)
func webhookUpdateHandler(db *database.DB, cfg *config.Config, disp *service.WebhookDispatcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		user, ok := reqCtx.GetUser()
		if !ok {
			helpers.WriteError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		if refuseUserBoundWebhookKey(w, reqCtx) {
			return
		}
		wh := requireWebhookOwner(w, r, db, reqCtx, user.ID)
		if wh == nil {
			return
		}

		var body webhookRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
			return
		}
		// A change of the label, the url, or a disable stays open to a key that
		// lost the scope. These two changes tell the caller that events will
		// come.
		enables := body.Enabled != nil && *body.Enabled && !wh.Enabled
		if (enables || body.Events != nil) && refuseKeyWithNoSubscribeScope(w, reqCtx) {
			return
		}

		var fields model.WebhookFields
		if body.URL != nil {
			url := strings.TrimSpace(*body.URL)
			if url == "" {
				helpers.WriteError(w, http.StatusBadRequest, "'url' cannot be empty")
				return
			}
			if msg := webhookURLLengthError(url); msg != "" {
				helpers.WriteError(w, http.StatusBadRequest, msg)
				return
			}
			if err := urlguard.Validate(r.Context(), url, cfg.WebhookURLAllowlist); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid webhook URL: "+err.Error())
				return
			}
			wh.URL = url
			fields.URL = &wh.URL
		}
		if body.Events != nil {
			if msg := validateWebhookEventsParam(body.Events); msg != "" {
				helpers.WriteError(w, http.StatusBadRequest, msg)
				return
			}
			wh.SetEvents(uniqueWebhookEvents(body.Events))
			fields.Events = &wh.Events
		}
		if body.Label != nil {
			label := strings.TrimSpace(*body.Label)
			if msg := webhookLabelLengthError(label); msg != "" {
				helpers.WriteError(w, http.StatusBadRequest, msg)
				return
			}
			wh.Label = label
			fields.Label = &wh.Label
		}
		// The enabled column is written only when the caller changes it. A
		// caller that sends the value it read must not enable a webhook that
		// the dispatcher disabled in the meantime.
		if body.Enabled != nil && *body.Enabled != wh.Enabled {
			if *body.Enabled {
				wh.ConsecutiveFailures = 0
				wh.LastError = sql.NullString{}
				fields.ResetFailures = true
			}
			wh.Enabled = *body.Enabled
			fields.Enabled = &wh.Enabled
		}

		if err := db.WebhookStore().UpdateFields(r.Context(), wh.ID, fields); err != nil {
			log.Error().Err(err).Int64("webhookId", wh.ID).Msg("Failed to update webhook")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to update webhook")
			return
		}
		// The response shows the row as it is now, with the delivery columns
		// that the dispatcher wrote during this request.
		if current, err := db.WebhookStore().FindByID(r.Context(), wh.ID); err == nil && current != nil {
			wh = current
		}

		reloadWebhookNeeds(r, disp, user.ID)
		helpers.WriteJSON(w, http.StatusOK, map[string]any{"webhook": webhookJSON(wh)})
	}
}

// Delete a webhook
//
// Removes a webhook registration permanently. The relay drops the deliveries
// that are in flight. A key can delete only the webhooks it created. Any other
// webhook returns 404.
// @tag Webhooks
// @param {string} webhookId [params,required] Webhook ID
// @returns success confirmation
func webhookDeleteHandler(db *database.DB, disp *service.WebhookDispatcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		user, ok := reqCtx.GetUser()
		if !ok {
			helpers.WriteError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		wh := requireWebhookOwner(w, r, db, reqCtx, user.ID)
		if wh == nil {
			return
		}
		if err := db.WebhookStore().Delete(r.Context(), wh.ID); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete webhook")
			return
		}
		reloadWebhookNeeds(r, disp, user.ID)
		log.Info().Int64("webhookId", wh.ID).Int64("userId", user.ID).Msg("Webhook deleted")
		helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "message": "Webhook deleted"})
	}
}
