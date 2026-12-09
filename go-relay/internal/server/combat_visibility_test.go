package server

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

// combatant builds one entry of the enriched payload the module sends.
func combatant(id, name string, hidden bool, owners ...string) map[string]any {
	list := make([]any, 0, len(owners))
	for _, o := range owners {
		list = append(list, o)
	}
	return map[string]any{
		"id":         id,
		"name":       name,
		"uuid":       "Combat.c1.Combatant." + id,
		"initiative": float64(10),
		"defeated":   false,
		"hidden":     hidden,
		"owners":     list,
	}
}

// moduleCombatEvent is the envelope the module sends: {type, data:{...}}.
func moduleCombatEvent(payload map[string]any) map[string]any {
	return map[string]any{"type": "combat-event", "data": payload}
}

func turnEvent() map[string]any {
	return map[string]any{
		"eventType":           "turn",
		"combatantVisibility": true,
		"encounterId":         "combat-1",
		"round":               float64(2),
		"turn":                float64(1),
		"combatants": []any{
			combatant("c1", "Goblin", false),
			combatant("c2", "Ambusher", true, "gm1"),
			combatant("c3", "Pet", true, "gm1", "player1"),
		},
	}
}

func combatantIDs(t *testing.T, payload map[string]any) []string {
	t.Helper()
	list, ok := payload["combatants"].([]any)
	if !ok {
		t.Fatalf("no combatants in %v", payload)
	}
	ids := make([]string, 0, len(list))
	for _, item := range list {
		entry, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("combatant is not an object: %v", item)
		}
		if _, leaked := entry["owners"]; leaked {
			t.Fatalf("the owner list reached a bound subscriber: %v", entry)
		}
		id, _ := entry["id"].(string)
		ids = append(ids, id)
	}
	return ids
}

// TestCombatEventDropsHiddenCombatants pins the rule of Foundry: a hidden
// combatant goes to its owners only.
func TestCombatEventDropsHiddenCombatants(t *testing.T) {
	out, send, filterable := combatEventForUser(turnEvent(), "player1")
	if !filterable || !send {
		t.Fatalf("send=%v filterable=%v, want both true", send, filterable)
	}
	if got := combatantIDs(t, out); strings.Join(got, ",") != "c1,c3" {
		t.Fatalf("combatants = %v, want the visible one and the one player1 owns", got)
	}

	out, _, _ = combatEventForUser(turnEvent(), "player2")
	if got := combatantIDs(t, out); strings.Join(got, ",") != "c1" {
		t.Fatalf("combatants = %v, want the visible one only", got)
	}

	out, _, _ = combatEventForUser(turnEvent(), "gm1")
	if got := combatantIDs(t, out); strings.Join(got, ",") != "c1,c2,c3" {
		t.Fatalf("combatants = %v, want every combatant for a GM-bound key", got)
	}
}

// turnEventOn is turnEvent with a different active combatant.
func turnEventOn(turn any) map[string]any {
	event := turnEvent()
	event["turn"] = turn
	return event
}

// TestCombatTurnPointsIntoTheListOfTheUser: turn is an index into the full
// list. A bound key gets a shorter list, thus the index must change with it,
// and it must not tell that a hidden combatant is active.
func TestCombatTurnPointsIntoTheListOfTheUser(t *testing.T) {
	cases := []struct {
		name string
		turn any
		user string
		want any
	}{
		{"the active combatant is hidden from the user", float64(1), "player1", nil},
		{"a hidden combatant comes before the active one", float64(2), "player1", 1},
		{"the active combatant is the first one", float64(0), "player1", 0},
		{"the user owns no hidden combatant", float64(2), "player2", nil},
		{"a GM-bound key reads the full list", float64(2), "gm1", 2},
		{"no combatant is active", nil, "player1", nil},
		{"the index is past the list", float64(7), "player1", nil},
		{"the index is not a whole number", 1.5, "player1", nil},
	}
	for _, tc := range cases {
		out, send, _ := combatEventForUser(turnEventOn(tc.turn), tc.user)
		if !send {
			t.Fatalf("%s: the event was dropped", tc.name)
		}
		got, present := out["turn"]
		if !present {
			t.Fatalf("%s: the event lost its turn field", tc.name)
		}
		if got != tc.want {
			t.Fatalf("%s: turn = %v, want %v", tc.name, got, tc.want)
		}
	}

	// An event with no turn gets none.
	end := map[string]any{"eventType": "end", "combatantVisibility": true, "round": float64(2)}
	out, _, _ := combatEventForUser(end, "player1")
	if _, present := out["turn"]; present {
		t.Fatalf("an event with no turn got one: %v", out)
	}
}

// TestCombatEventKeepsTheOtherFields proves the filter keeps the event type,
// the encounter id and the round, and removes the visibility flag.
func TestCombatEventKeepsTheOtherFields(t *testing.T) {
	out, _, _ := combatEventForUser(turnEvent(), "player1")
	if out["eventType"] != "turn" || out["encounterId"] != "combat-1" || out["round"] != float64(2) {
		t.Fatalf("payload = %v", out)
	}
	if _, present := out[combatVisibilityKey]; present {
		t.Fatalf("the visibility flag is relay data and must not go out: %v", out)
	}
}

// TestCombatantAddOfAHiddenNPCIsDropped is the leak this filter closes. A GM
// stages an ambush; a player-bound key must not learn of it.
func TestCombatantAddOfAHiddenNPCIsDropped(t *testing.T) {
	add := map[string]any{
		"eventType":           "combatant-add",
		"combatantVisibility": true,
		"encounterId":         "combat-1",
		"combatant":           combatant("c2", "Ambusher", true, "gm1"),
	}
	if _, send, filterable := combatEventForUser(add, "player1"); send || !filterable {
		t.Fatalf("send=%v filterable=%v, want the event dropped", send, filterable)
	}
	if _, send, _ := combatEventForUser(add, "gm1"); !send {
		t.Fatal("a GM-bound key lost the event")
	}

	own := map[string]any{
		"eventType":           "combatant-add",
		"combatantVisibility": true,
		"encounterId":         "combat-1",
		"combatant":           combatant("c3", "Pet", true, "gm1", "player1"),
	}
	out, send, _ := combatEventForUser(own, "player1")
	if !send {
		t.Fatal("an owner lost the event for its own hidden combatant")
	}
	entry, _ := out["combatant"].(map[string]any)
	if _, leaked := entry["owners"]; leaked {
		t.Fatalf("the owner list reached a bound subscriber: %v", entry)
	}
}

// TestCombatEventFailsClosedForAnOldModule: an older module sends no visibility
// data. The relay must drop the event rather than guess, or the leak this
// filter closes reopens on every world that did not update.
func TestCombatEventFailsClosedForAnOldModule(t *testing.T) {
	old := map[string]any{
		"eventType":   "turn",
		"encounterId": "combat-1",
		"combatants": []any{
			map[string]any{"id": "c2", "name": "Ambusher", "initiative": float64(9)},
		},
	}
	if _, send, filterable := combatEventForUser(old, "player1"); send || filterable {
		t.Fatalf("send=%v filterable=%v, want both false", send, filterable)
	}

	// A flag with no owner list on a hidden combatant fails closed per entry.
	lying := map[string]any{
		"eventType":           "turn",
		"combatantVisibility": true,
		"combatants": []any{
			map[string]any{"id": "c2", "hidden": true},
			map[string]any{"id": "c1", "hidden": false},
		},
	}
	out, send, filterable := combatEventForUser(lying, "player1")
	if !send || !filterable {
		t.Fatalf("send=%v filterable=%v", send, filterable)
	}
	if got := combatantIDs(t, out); strings.Join(got, ",") != "c1" {
		t.Fatalf("combatants = %v, want the hidden entry with no owner list dropped", got)
	}
}

// TestCombatEndEventReachesABoundKey: the end event holds no combatant data,
// thus there is nothing to drop.
func TestCombatEndEventReachesABoundKey(t *testing.T) {
	end := map[string]any{
		"eventType":           "end",
		"combatantVisibility": true,
		"encounterId":         "combat-1",
		"round":               float64(2),
	}
	if _, send, filterable := combatEventForUser(end, "player1"); !send || !filterable {
		t.Fatalf("send=%v filterable=%v, want both true", send, filterable)
	}
}

// capture collects what the WebSocket fan-out sends to one subscriber.
type capture struct {
	mu   sync.Mutex
	msgs []map[string]any
}

func (c *capture) send(data any) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, _ := json.Marshal(data)
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	c.msgs = append(c.msgs, m)
	return true
}

func (c *capture) all() []map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]map[string]any(nil), c.msgs...)
}

// TestFanoutCombatEventPerSubscriber proves the binding reaches the fan-out and
// that an unbound subscriber keeps the payload of the module.
func TestFanoutCombatEventPerSubscriber(t *testing.T) {
	s := &Server{SSEManager: helpers.NewSSEManager()}

	unbound := &capture{}
	if _, ok := s.SSEManager.AddWSEventFunc("world-a", "combat-events", "", unbound.send); !ok {
		t.Fatal("could not add the unbound subscriber")
	}
	bound := &capture{}
	if _, ok := s.SSEManager.AddWSEventFunc("world-a", "combat-events", "player1", bound.send); !ok {
		t.Fatal("could not add the bound subscriber")
	}

	s.fanoutCombatEvent("world-a", moduleCombatEvent(turnEvent()))

	got := unbound.all()
	if len(got) != 1 {
		t.Fatalf("the unbound subscriber got %d messages, want 1", len(got))
	}
	unboundPayload, _ := got[0]["data"].(map[string]any)
	list, _ := unboundPayload["combatants"].([]any)
	if len(list) != 3 {
		t.Fatalf("the unbound subscriber lost combatants: %v", unboundPayload)
	}
	if flag, _ := unboundPayload[combatVisibilityKey].(bool); !flag {
		t.Fatalf("the unbound subscriber got a rewritten payload: %v", unboundPayload)
	}

	got = bound.all()
	if len(got) != 1 {
		t.Fatalf("the bound subscriber got %d messages, want 1", len(got))
	}
	boundPayload, _ := got[0]["data"].(map[string]any)
	if ids := combatantIDs(t, boundPayload); strings.Join(ids, ",") != "c1,c3" {
		t.Fatalf("the bound subscriber read %v", ids)
	}
	if turn, present := boundPayload["turn"]; !present || turn != nil {
		t.Fatalf("the bound subscriber got turn %v for a hidden active combatant, want null", turn)
	}
	if unboundPayload["turn"] != float64(1) {
		t.Fatalf("the unbound subscriber got turn %v, want the index of the module", unboundPayload["turn"])
	}
}

// TestFanoutWarnsOnceForAnOldModule: a silent empty stream gives the caller no
// way to find the cause, thus the relay sends one notice.
func TestFanoutWarnsOnceForAnOldModule(t *testing.T) {
	s := &Server{SSEManager: helpers.NewSSEManager()}

	bound := &capture{}
	if _, ok := s.SSEManager.AddWSEventFunc("world-a", "combat-events", "player1", bound.send); !ok {
		t.Fatal("could not add the bound subscriber")
	}
	unbound := &capture{}
	if _, ok := s.SSEManager.AddWSEventFunc("world-a", "combat-events", "", unbound.send); !ok {
		t.Fatal("could not add the unbound subscriber")
	}

	old := moduleCombatEvent(map[string]any{
		"eventType":   "combatant-add",
		"encounterId": "combat-1",
		"combatant":   map[string]any{"id": "c2", "name": "Ambusher"},
	})
	s.fanoutCombatEvent("world-a", old)
	s.fanoutCombatEvent("world-a", old)

	got := bound.all()
	if len(got) != 1 {
		t.Fatalf("the bound subscriber got %d messages, want the one notice", len(got))
	}
	if got[0]["type"] != "error" {
		t.Fatalf("message = %v, want an error", got[0])
	}
	if msg, _ := got[0]["error"].(string); !strings.Contains(msg, "too old") {
		t.Fatalf("error = %q", msg)
	}

	// An old module must cost an unbound key nothing.
	if len(unbound.all()) != 2 {
		t.Fatalf("the unbound subscriber got %d messages, want 2", len(unbound.all()))
	}
}

// TestCombatantHitPointsGoToTheOwnerOnly: the module sends the GM view of the HP.
func TestCombatantHitPointsGoToTheOwnerOnly(t *testing.T) {
	monster := combatant("c1", "Goblin", false, "gm1")
	monster["hp"] = map[string]any{"value": 3.0, "max": 7.0}
	hero := combatant("c2", "Hero", false, "gm1", "player1")
	hero["hp"] = map[string]any{"value": 20.0, "max": 30.0}
	event := map[string]any{
		"eventType":           "turn",
		"combatantVisibility": true,
		"combatants":          []any{monster, hero},
	}
	out, _, _ := combatEventForUser(event, "player1")
	list, _ := out["combatants"].([]any)
	if len(list) != 2 {
		t.Fatalf("combatants = %v, want 2", list)
	}
	if _, leaked := list[0].(map[string]any)["hp"]; leaked {
		t.Fatalf("the HP of a monster reached a player: %v", list[0])
	}
	if _, kept := list[1].(map[string]any)["hp"]; !kept {
		t.Fatalf("the owner lost the HP of its own character: %v", list[1])
	}
}
