package server

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

// The envelope the module sends is {type, data:{eventType, data:{message}}}.
func moduleChatEvent(whisper []any, authorID string) map[string]any {
	return map[string]any{
		"type": "chat-event",
		"data": map[string]any{
			"eventType": "create",
			"data": map[string]any{
				"id":      "msg1",
				"content": "secret",
				"whisper": whisper,
				"author":  map[string]any{"id": authorID, "name": "GM"},
			},
		},
	}
}

func TestChatEventPayloadFindsTheMessage(t *testing.T) {
	msg := chatEventPayload(moduleChatEvent([]any{"player1"}, "gm1"))
	if msg["id"] != "msg1" {
		t.Fatalf("got %v, want the message", msg)
	}
	if got := chatWhisperTargets(msg); len(got) != 1 || got[0] != "player1" {
		t.Fatalf("whisper targets are %v", got)
	}
	if got := chatAuthorID(msg); got != "gm1" {
		t.Fatalf("author is %q", got)
	}
}

func TestCanUserSeeMessage(t *testing.T) {
	cases := []struct {
		name     string
		whisper  []string
		blind    bool
		authorID string
		userID   string
		want     bool
	}{
		{"public message", nil, false, "gm1", "player1", true},
		{"public blind message", nil, true, "gm1", "player1", true},
		{"whisper to this user", []string{"player1"}, false, "gm1", "player1", true},
		{"whisper from this user", []string{"player2"}, false, "player1", "player1", true},
		{"whisper to another user", []string{"player2"}, false, "gm1", "player1", false},
		{"own blind message", []string{"gm1"}, true, "player1", "player1", false},
		{"blind message with this user in whisper", []string{"gm1", "player1"}, true, "player1", "player1", true},
		{"unknown author", []string{"gm1"}, false, "", "player1", false},
	}
	for _, c := range cases {
		if got := helpers.CanUserSeeMessage(c.whisper, c.blind, c.authorID, c.userID); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestBoundKeyDoesNotReadItsOwnBlindChat(t *testing.T) {
	s := &Server{SSEManager: helpers.NewSSEManager()}

	unbound := &capture{}
	if _, ok := s.SSEManager.AddWSEventFunc("world-a", "chat-events", "", unbound.send); !ok {
		t.Fatal("could not add the unbound subscriber")
	}
	bound := &capture{}
	if _, ok := s.SSEManager.AddWSEventFunc("world-a", "chat-events", "player1", bound.send); !ok {
		t.Fatal("could not add the bound subscriber")
	}

	event := moduleChatEvent([]any{"gm1"}, "player1")
	chatEventPayload(event)["blind"] = true
	s.fanoutChatEvent("world-a", event)

	if got := len(unbound.all()); got != 1 {
		t.Fatalf("the unbound subscriber got %d messages, want 1", got)
	}
	if got := len(bound.all()); got != 0 {
		t.Fatalf("a key bound to player1 got %d messages, want 0: it read its own blind message", got)
	}
}

func TestBoundKeyDoesNotReadAnotherUsersWhisper(t *testing.T) {
	data := moduleChatEvent([]any{"player2"}, "gm1")
	msg := chatEventPayload(data)
	whisper := chatWhisperTargets(msg)
	author := chatAuthorID(msg)

	bound := helpers.SSEFilters{BoundUserID: "player1"}
	if chatEventAllowed(bound, data, whisper, false, author) {
		t.Fatal("a key bound to player1 read a whisper addressed to player2")
	}

	recipient := helpers.SSEFilters{BoundUserID: "player2"}
	if !chatEventAllowed(recipient, data, whisper, false, author) {
		t.Fatal("a key bound to player2 lost a whisper addressed to it")
	}

	unbound := helpers.SSEFilters{}
	if !chatEventAllowed(unbound, data, whisper, false, author) {
		t.Fatal("an unbound key lost a whisper")
	}
}

func TestWhisperOnlyDropsPublicMessages(t *testing.T) {
	data := moduleChatEvent(nil, "gm1")
	msg := chatEventPayload(data)
	f := helpers.SSEFilters{WhisperOnly: true}
	if chatEventAllowed(f, data, chatWhisperTargets(msg), false, chatAuthorID(msg)) {
		t.Fatal("whisperOnly kept a public message")
	}
}

func TestRollEventUserID(t *testing.T) {
	data := map[string]any{
		"type": "roll-data",
		"data": map[string]any{
			"id":   "roll1",
			"user": map[string]any{"id": "gm1", "name": "GM"},
		},
	}
	if got := rollEventUserID(data); got != "gm1" {
		t.Fatalf("got %q, want gm1", got)
	}

	flat := map[string]any{"data": map[string]any{"userId": "player1"}}
	if got := rollEventUserID(flat); got != "player1" {
		t.Fatalf("got %q, want player1", got)
	}

	if got := rollEventUserID(map[string]any{"data": map[string]any{}}); got != "" {
		t.Fatalf("got %q, want an empty string", got)
	}
}
