package server

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// webhookPublish is one call of the fan-out to the webhook dispatcher.
type webhookPublish struct {
	event string
	data  map[string]any
}

// TestWebhookDataHasNoModuleEnvelope sends each module event through the
// handlers that the relay registers. The `data` of each webhook must hold the
// fields of the event at its top level, the same for every event type.
func TestWebhookDataHasNoModuleEnvelope(t *testing.T) {
	rig := newSSEFanoutRig(t)
	var got []webhookPublish
	rig.s.publishWebhook = func(clientID, apiKeyHash, event string, data map[string]any) {
		if clientID != sseTestWorld || apiKeyHash != sseTestAccount {
			t.Errorf("publish for client %q of account %q", clientID, apiKeyHash)
		}
		got = append(got, webhookPublish{event, data})
	}
	fanout := rig.s.eventFanout()

	update := moduleChatEvent(nil, "gm1")
	update["data"].(map[string]any)["eventType"] = "update"
	fanout.OnChatEvent(sseTestWorld, update)
	fanout.OnChatEvent(sseTestWorld, map[string]any{
		"type": "chat-event",
		"data": map[string]any{"eventType": "delete", "data": map[string]any{"id": "msg1"}},
	})
	fanout.OnRollData(sseTestWorld, moduleRollEvent("gm1", nil, false))
	start := turnEvent()
	start["eventType"] = "start"
	fanout.OnCombatEvent(sseTestWorld, moduleCombatEvent(start))
	fanout.OnCombatEvent(sseTestWorld, moduleCombatEvent(map[string]any{
		"eventType": "end", "encounterId": "combat-1", "round": float64(2),
	}))
	// The message handler removes the envelope of an actor event before the
	// fan-out. Refer to ws.RegisterMessageHandlers.
	fanout.OnActorEvent(sseTestWorld, map[string]any{
		"actorUuid": "Actor.a1",
		"eventType": "update",
		"changes":   map[string]any{"system": map[string]any{"attributes": map[string]any{"hp": map[string]any{"value": 3.0}}}},
	})

	want := []struct {
		event string
		key   string
		value any
	}{
		{model.WebhookEventChat, "content", "secret"},
		{model.WebhookEventChat, "id", "msg1"},
		{model.WebhookEventRoll, "id", "roll1"},
		{model.WebhookEventCombatStart, "encounterId", "combat-1"},
		{model.WebhookEventCombatEnd, "encounterId", "combat-1"},
		{model.WebhookEventHPChange, "actorUuid", "Actor.a1"},
	}
	if len(got) != len(want) {
		t.Fatalf("the fan-out published %d webhook events, want %d: %v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.event != w.event {
			t.Fatalf("event %d is %q, want %q", i, g.event, w.event)
		}
		if g.data[w.key] != w.value {
			t.Errorf("%s: data[%q] = %v, want %v at the top level: %v", w.event, w.key, g.data[w.key], w.value, g.data)
		}
		if _, nested := g.data["data"]; nested {
			t.Errorf("%s: data has a second envelope: %v", w.event, g.data)
		}
		if g.data["type"] == "chat-event" || g.data["type"] == "roll-data" || g.data["type"] == "combat-event" {
			t.Errorf("%s: data has the message type of the module: %v", w.event, g.data)
		}
	}
	if got[0].data["eventType"] != "update" || got[1].data["eventType"] != "delete" {
		t.Errorf("chat event types = %v, %v, want update and delete", got[0].data["eventType"], got[1].data["eventType"])
	}
}
