package server

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

// moduleRollEvent is the envelope the module sends, {type, data:{...}}. A nil
// whisper gives the event of a module older than 4.0.0, with no whisper field.
func moduleRollEvent(authorID string, whisper []any, blind bool) map[string]any {
	roll := map[string]any{
		"id":        "roll1",
		"user":      map[string]any{"id": authorID, "name": authorID},
		"rollTotal": 17,
	}
	if whisper != nil {
		roll["whisper"] = whisper
		roll["blind"] = blind
	}
	return map[string]any{"type": "roll-data", "data": roll}
}

func TestRollEventAllowed(t *testing.T) {
	cases := []struct {
		name  string
		event map[string]any
		want  bool
	}{
		{"public roll of another user", moduleRollEvent("player2", []any{}, false), true},
		{"roll whispered to the user", moduleRollEvent("gm1", []any{"player1"}, false), true},
		{"roll whispered to another user", moduleRollEvent("gm1", []any{"player2"}, false), false},
		{"own gm roll", moduleRollEvent("player1", []any{"gm1"}, false), true},
		{"own blind roll", moduleRollEvent("player1", []any{"gm1"}, true), false},
		{"blind roll with the user in whisper", moduleRollEvent("gm1", []any{"gm1", "player1"}, true), true},
		{"no whisper field, own roll", moduleRollEvent("player1", nil, false), true},
		{"no whisper field, roll of another user", moduleRollEvent("player2", nil, false), false},
	}

	// The filters that the HTTP stream and the client WebSocket give a key bound
	// to player1.
	subscribers := map[string]struct{ bound, user string }{
		"SSE": {bound: "player1"},
		"WS":  {bound: "player1", user: "player1"},
	}
	for transport, f := range subscribers {
		for _, c := range cases {
			got := rollEventAllowed(f.bound, f.user, rollEventVisibility(c.event))
			if got != c.want {
				t.Errorf("%s, %s: got %v, want %v", transport, c.name, got, c.want)
			}
		}
	}
}

func TestRollUserFilterOfAnUnboundKey(t *testing.T) {
	whispered := rollEventVisibility(moduleRollEvent("player2", []any{"gm1"}, true))
	if !rollEventAllowed("", "", whispered) {
		t.Fatal("an unbound key with no filter lost a roll")
	}
	if !rollEventAllowed("", "player2", whispered) {
		t.Fatal("the userId filter dropped a roll of that user")
	}
	public := rollEventVisibility(moduleRollEvent("player3", []any{}, false))
	if rollEventAllowed("", "player2", public) {
		t.Fatal("the userId filter kept a roll of another user")
	}
}

func TestFanoutRollDataPerSubscriber(t *testing.T) {
	s := &Server{SSEManager: helpers.NewSSEManager()}

	unbound := &capture{}
	if _, ok := s.SSEManager.AddWSEventFunc("world-a", "roll-events", "", unbound.send); !ok {
		t.Fatal("could not add the unbound subscriber")
	}
	bound := &capture{}
	if _, ok := s.SSEManager.AddWSEventFunc("world-a", "roll-events", "player1", bound.send); !ok {
		t.Fatal("could not add the bound subscriber")
	}

	s.fanoutRollData("world-a", moduleRollEvent("player2", []any{}, false))
	s.fanoutRollData("world-a", moduleRollEvent("player1", []any{"gm1"}, true))

	if got := len(unbound.all()); got != 2 {
		t.Fatalf("the unbound subscriber got %d rolls, want 2", got)
	}
	got := bound.all()
	if len(got) != 1 {
		t.Fatalf("the bound subscriber got %d rolls, want 1", len(got))
	}
	if got[0]["type"] != "roll-event" {
		t.Fatalf("the bound subscriber got %v", got[0])
	}
	roll, _ := got[0]["data"].(map[string]any)
	inner, _ := roll["data"].(map[string]any)
	if blind, _ := inner["blind"].(bool); blind {
		t.Fatal("the bound subscriber read its own blind roll")
	}
}
