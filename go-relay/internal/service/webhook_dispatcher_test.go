package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

func TestSignWebhookDelivery(t *testing.T) {
	secret := "test-secret"
	id := "0b7a3f52-6d0e-4c53-9a43-0f3a1c1d2e3f"
	body := []byte(`{"event":"roll","clientId":"foundry-abc"}`)

	got := SignWebhookDelivery(secret, id, body)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(id + "." + string(body)))
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if got != want {
		t.Errorf("SignWebhookDelivery = %q, want %q", got, want)
	}

	if SignWebhookDelivery("other-secret", id, body) == got {
		t.Error("different secrets produced identical signatures")
	}
	if SignWebhookDelivery(secret, id, []byte(`{}`)) == got {
		t.Error("different bodies produced identical signatures")
	}
	if SignWebhookDelivery(secret, "other-id", body) == got {
		t.Error("different delivery IDs produced identical signatures")
	}
}

func TestWebhookRetryBackoff(t *testing.T) {
	cases := []struct {
		retry int
		want  time.Duration
	}{
		{1, 1 * time.Second},
		{2, 5 * time.Second},
		{3, 25 * time.Second},
	}
	for _, c := range cases {
		if got := WebhookRetryBackoff(c.retry); got != c.want {
			t.Errorf("WebhookRetryBackoff(%d) = %v, want %v", c.retry, got, c.want)
		}
	}
}

func TestWebhookEventChannel(t *testing.T) {
	cases := map[string]string{
		model.WebhookEventRoll:        "roll-events",
		model.WebhookEventChat:        "chat-events",
		model.WebhookEventCombatStart: "combat-events",
		model.WebhookEventCombatEnd:   "combat-events",
		model.WebhookEventHPChange:    "actor-events",
		model.WebhookEventConnect:     "",
		model.WebhookEventDisconnect:  "",
	}
	for event, want := range cases {
		if got := WebhookEventChannel(event); got != want {
			t.Errorf("WebhookEventChannel(%q) = %q, want %q", event, got, want)
		}
	}
}

func TestCombatWebhookEvent(t *testing.T) {
	// Wrapped payload, start transition.
	event, payload, ok := CombatWebhookEvent(map[string]any{
		"type": "combat-event",
		"data": map[string]any{"eventType": "start", "encounterId": "abc", "round": float64(1)},
	})
	if !ok || event != model.WebhookEventCombatStart {
		t.Fatalf("expected combat-start, got %q ok=%v", event, ok)
	}
	if payload["encounterId"] != "abc" {
		t.Errorf("payload not unwrapped: %v", payload)
	}

	// Unwrapped payload, end transition.
	event, _, ok = CombatWebhookEvent(map[string]any{"eventType": "end", "encounterId": "abc"})
	if !ok || event != model.WebhookEventCombatEnd {
		t.Fatalf("expected combat-end, got %q ok=%v", event, ok)
	}

	// Turn advances and combatant changes do not produce webhook events.
	for _, et := range []string{"turn", "combatant-add", "combatant-remove", ""} {
		if _, _, ok := CombatWebhookEvent(map[string]any{"eventType": et}); ok {
			t.Errorf("eventType %q should not map to a webhook event", et)
		}
	}
}

func TestHPChangeWebhookEvent(t *testing.T) {
	// Nested hp change (dnd5e-style diff).
	data := map[string]any{
		"actorUuid": "Actor.x",
		"eventType": "update",
		"changes": map[string]any{
			"system": map[string]any{
				"attributes": map[string]any{
					"hp": map[string]any{"value": float64(12)},
				},
			},
		},
	}
	if _, ok := HPChangeWebhookEvent(data); !ok {
		t.Error("nested system.attributes.hp change not detected")
	}

	// Dot-flattened update path.
	flat := map[string]any{
		"eventType": "update",
		"changes":   map[string]any{"system.attributes.hp.value": float64(3)},
	}
	if _, ok := HPChangeWebhookEvent(flat); !ok {
		t.Error("dot-flattened hp path not detected")
	}

	// Non-hp update is not an hp-change.
	noHP := map[string]any{
		"eventType": "update",
		"changes":   map[string]any{"name": "Renamed", "system": map[string]any{"details": map[string]any{"level": float64(4)}}},
	}
	if _, ok := HPChangeWebhookEvent(noHP); ok {
		t.Error("non-hp update incorrectly detected as hp-change")
	}

	// A key merely containing "hp" as a substring must not match.
	substr := map[string]any{
		"eventType": "update",
		"changes":   map[string]any{"morphpoints": float64(2), "system.hpx.value": float64(1)},
	}
	if _, ok := HPChangeWebhookEvent(substr); ok {
		t.Error("substring 'hp' key incorrectly detected as hp-change")
	}

	// Non-update actor events (item-add, effect-remove, ...) never match.
	itemAdd := map[string]any{
		"eventType": "item-add",
		"changes":   map[string]any{"hp": float64(1)},
	}
	if _, ok := HPChangeWebhookEvent(itemAdd); ok {
		t.Error("non-update actor event incorrectly detected as hp-change")
	}
}

func TestNeedsSetFor(t *testing.T) {
	wh1 := &model.Webhook{Events: "roll,connect"}
	wh2 := &model.Webhook{Events: "combat-start"}
	set := needsSetFor([]*model.Webhook{wh1, wh2})

	for _, want := range []string{"roll-events", "combat-events", "event:roll", "event:connect", "event:combat-start"} {
		if !set[want] {
			t.Errorf("needs set missing %q: %v", want, set)
		}
	}
	// connect is relay-local: no module channel required for it.
	if set["chat-events"] || set["actor-events"] {
		t.Errorf("needs set contains channels no webhook requires: %v", set)
	}
}

func TestDispatcherNeedsChannel(t *testing.T) {
	d := NewWebhookDispatcher(nil, nil, nil, urlguard.ParseAllowlist(""), "")
	d.needs = map[int64]map[string]bool{
		7: needsSetFor([]*model.Webhook{{Events: "hp-change,disconnect"}}),
	}
	d.needsLoaded = true

	if !d.NeedsChannel(7, "actor-events") {
		t.Error("expected user 7 to need actor-events")
	}
	if d.NeedsChannel(7, "roll-events") {
		t.Error("user 7 should not need roll-events")
	}
	if d.NeedsChannel(8, "actor-events") {
		t.Error("unknown user should need nothing")
	}
}
