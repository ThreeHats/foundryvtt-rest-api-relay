package ws

import "testing"

func TestEventPayloadUnwrapsTheModuleEnvelope(t *testing.T) {
	got := eventPayload(map[string]any{
		"type": "actor-event",
		"data": map[string]any{"actorUuid": "Actor.a1", "eventType": "update"},
	})
	if got["actorUuid"] != "Actor.a1" || got["eventType"] != "update" {
		t.Fatalf("payload = %v, want the nested data", got)
	}
}

func TestEventPayloadKeepsAFlatMessage(t *testing.T) {
	got := eventPayload(map[string]any{"sceneId": "s1", "eventType": "activate"})
	if got["sceneId"] != "s1" {
		t.Fatalf("payload = %v, want the message unchanged", got)
	}
}
