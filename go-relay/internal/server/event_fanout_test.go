package server

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

func TestFanoutSceneEventUnwrapsModuleEnvelopeBeforeFiltering(t *testing.T) {
	events := make(chan interface{}, 3)
	manager := helpers.NewSSEManager()
	matchingSSE := httptest.NewRecorder()
	unselectedSSE := httptest.NewRecorder()
	matchingFlusher := &testSSEFlusher{flushed: make(chan struct{}, 2)}
	unselectedFlusher := &testSSEFlusher{flushed: make(chan struct{}, 1)}
	done := make(chan struct{})
	if !manager.AddSceneSSE(&helpers.SceneSSEConnection{
		W: matchingSSE, Flusher: matchingFlusher, ClientID: "wands-dev", SceneID: "scene-test", Done: done,
	}) {
		t.Fatal("failed to register selected-scene SSE subscriber")
	}
	if !manager.AddSceneSSE(&helpers.SceneSSEConnection{
		W: unselectedSSE, Flusher: unselectedFlusher, ClientID: "wands-dev", SceneID: "other-scene", Done: done,
	}) {
		t.Fatal("failed to register unselected-scene SSE subscriber")
	}
	if !manager.AddWSEvent(&helpers.WSEventConnection{
		ClientID: "wands-dev", Channel: "scene-events", SceneID: "scene-test",
		SendFunc: func(data interface{}) bool { events <- data; return true },
	}) {
		t.Fatal("failed to register scene subscriber")
	}
	server := &Server{SSEManager: manager}

	server.fanoutSceneEvent("wands-dev", map[string]interface{}{
		"type": "scene-event",
		"data": map[string]interface{}{
			"sceneId": "scene-test", "eventType": "scene-activate", "name": "Acceptance",
		},
	})

	select {
	case raw := <-events:
		message, ok := raw.(map[string]interface{})
		if !ok {
			t.Fatalf("unexpected event type %T", raw)
		}
		if message["event"] != "scene-scene-activate" {
			t.Fatalf("unexpected event name: %#v", message["event"])
		}
		payload, ok := message["data"].(map[string]interface{})
		if !ok || payload["sceneId"] != "scene-test" {
			t.Fatalf("scene payload was not unwrapped: %#v", message["data"])
		}
	case <-time.After(time.Second):
		t.Fatal("matching scene event was not forwarded to WebSocket subscriber")
	}
	awaitFlush(t, matchingFlusher.flushed)
	if !strings.Contains(matchingSSE.Body.String(), `"sceneId":"scene-test"`) {
		t.Fatalf("nested matching event was not forwarded to selected-scene SSE: %s", matchingSSE.Body.String())
	}
	if unselectedSSE.Body.Len() != 0 {
		t.Fatalf("nested event was forwarded to an unselected-scene SSE: %s", unselectedSSE.Body.String())
	}

	server.fanoutSceneEvent("wands-dev", map[string]interface{}{
		"type": "scene-event",
		"data": map[string]interface{}{"sceneId": "other-scene", "eventType": "scene-activate"},
	})
	awaitFlush(t, unselectedFlusher.flushed)
	select {
	case extra := <-events:
		t.Fatalf("unselected scene event was forwarded: %#v", extra)
	default:
	}
	if strings.Count(matchingSSE.Body.String(), `event: scene-scene-activate`) != 1 {
		t.Fatalf("unselected event reached selected-scene SSE: %s", matchingSSE.Body.String())
	}
	if strings.Count(unselectedSSE.Body.String(), `event: scene-scene-activate`) != 1 {
		t.Fatalf("event for other scene did not reach its selected SSE: %s", unselectedSSE.Body.String())
	}

	// Older module payloads place sceneId at top level and may have their own
	// nested data object. Do not mistake that nested scene state for the outer
	// module envelope.
	direct := map[string]interface{}{
		"type": "scene-event", "sceneId": "scene-test", "eventType": "scene-update",
		"data": map[string]interface{}{"active": true},
	}
	server.fanoutSceneEvent("wands-dev", direct)
	awaitFlush(t, matchingFlusher.flushed)
	if strings.Count(matchingSSE.Body.String(), `event: scene-scene-update`) != 1 {
		t.Fatalf("direct scene event was not forwarded to selected-scene SSE: %s", matchingSSE.Body.String())
	}
	select {
	case raw := <-events:
		message := raw.(map[string]interface{})
		payload, ok := message["data"].(map[string]interface{})
		if !ok || payload["sceneId"] != "scene-test" {
			t.Fatalf("direct scene payload was not preserved: %#v", message["data"])
		}
		if nested, ok := payload["data"].(map[string]interface{}); !ok || nested["active"] != true {
			t.Fatalf("nested scene state was not preserved: %#v", payload["data"])
		}
	case <-time.After(time.Second):
		t.Fatal("direct scene event was not forwarded")
	}
}

type testSSEFlusher struct {
	flushed chan struct{}
}

func (f *testSSEFlusher) Flush() { f.flushed <- struct{}{} }

func awaitFlush(t *testing.T, flushed <-chan struct{}) {
	t.Helper()
	select {
	case <-flushed:
	case <-time.After(time.Second):
		t.Fatal("SSE event was not flushed")
	}
}

func TestFanoutRollDataUnwrapsModuleEnvelopeAndPreservesDirectPayloads(t *testing.T) {
	events := make(chan interface{}, 3)
	manager := helpers.NewSSEManager()
	if !manager.AddWSEvent(&helpers.WSEventConnection{
		ClientID: "wands-dev", Channel: "roll-events",
		SendFunc: func(data interface{}) bool { events <- data; return true },
	}) {
		t.Fatal("failed to register roll subscriber")
	}
	server := &Server{SSEManager: manager}
	roll := map[string]interface{}{
		"messageId": "chat-test", "speaker": map[string]interface{}{"actor": "actor-test"},
		"rollTotal": float64(12),
	}

	server.fanoutRollData("wands-dev", map[string]interface{}{"type": "roll-data", "data": roll})
	assertRollPayload(t, events, roll)

	server.fanoutRollData("wands-dev", roll)
	assertRollPayload(t, events, roll)

	// A direct payload may have its own nested data property. Preserve it when
	// the stable message identifier is already at the top level.
	direct := map[string]interface{}{
		"type": "roll-data", "messageId": "chat-direct", "speaker": map[string]interface{}{"actor": "actor-test"},
		"data": map[string]interface{}{"detail": "preserved"},
	}
	server.fanoutRollData("wands-dev", direct)
	assertRollPayload(t, events, direct)
}

func TestFanoutRollDataPreservesEnvelopeUserFilter(t *testing.T) {
	gmEvents := make(chan interface{}, 1)
	playerEvents := make(chan interface{}, 1)
	manager := helpers.NewSSEManager()
	manager.AddWSEvent(&helpers.WSEventConnection{
		ClientID: "wands-dev", Channel: "roll-events", Filters: helpers.SSEFilters{UserID: "gm"},
		SendFunc: func(data interface{}) bool { gmEvents <- data; return true },
	})
	manager.AddWSEvent(&helpers.WSEventConnection{
		ClientID: "wands-dev", Channel: "roll-events", Filters: helpers.SSEFilters{UserID: "player"},
		SendFunc: func(data interface{}) bool { playerEvents <- data; return true },
	})
	server := &Server{SSEManager: manager}
	server.fanoutRollData("wands-dev", map[string]interface{}{
		"type": "roll-data", "userId": "gm",
		"data": map[string]interface{}{
			"messageId": "chat-gm", "speaker": map[string]interface{}{"actor": "actor-test"},
			"rollTotal": float64(17), "userId": "player",
		},
	})
	select {
	case <-gmEvents:
	default:
		t.Fatal("matching envelope user did not receive the roll event")
	}
	select {
	case event := <-playerEvents:
		t.Fatalf("roll event crossed its user filter: %#v", event)
	default:
	}
}

func assertRollPayload(t *testing.T, events <-chan interface{}, expected map[string]interface{}) {
	t.Helper()
	select {
	case raw := <-events:
		message, ok := raw.(map[string]interface{})
		if !ok {
			t.Fatalf("unexpected event type %T", raw)
		}
		if message["type"] != "roll-event" {
			t.Fatalf("unexpected event type: %#v", message["type"])
		}
		payload, ok := message["data"].(map[string]interface{})
		if !ok || payload["messageId"] != expected["messageId"] {
			t.Fatalf("roll payload was not unwrapped: %#v", message["data"])
		}
	case <-time.After(time.Second):
		t.Fatal("roll event was not forwarded")
	}
}
