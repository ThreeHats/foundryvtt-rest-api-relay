package model

import (
	"strings"
	"testing"
)

func TestValidateWebhookEvents(t *testing.T) {
	if bad := ValidateWebhookEvents([]string{"roll", "chat", "combat-start", "combat-end", "hp-change", "connect", "disconnect"}); bad != "" {
		t.Errorf("all valid events rejected: %q", bad)
	}
	if bad := ValidateWebhookEvents([]string{"roll", "nope"}); bad != "nope" {
		t.Errorf("expected first invalid event 'nope', got %q", bad)
	}
	// Event names are exact: no aliases, no case folding.
	for _, invalid := range []string{"Roll", "combat", "hp_change", "type", ""} {
		if IsValidWebhookEvent(invalid) {
			t.Errorf("event %q should be invalid", invalid)
		}
	}
}

func TestWebhookMatchesEvent(t *testing.T) {
	wh := &Webhook{}
	wh.SetEvents([]string{"roll", "combat-start"})

	if wh.Events != "roll,combat-start" {
		t.Errorf("SetEvents stored %q", wh.Events)
	}
	if !wh.MatchesEvent("roll") || !wh.MatchesEvent("combat-start") {
		t.Error("subscribed events not matched")
	}
	if wh.MatchesEvent("chat") || wh.MatchesEvent("combat-end") || wh.MatchesEvent("") {
		t.Error("unsubscribed events matched")
	}

	got := wh.GetEvents()
	if len(got) != 2 || got[0] != "roll" || got[1] != "combat-start" {
		t.Errorf("GetEvents = %v", got)
	}

	empty := &Webhook{}
	if empty.MatchesEvent("roll") || len(empty.GetEvents()) != 0 {
		t.Error("webhook with no events should match nothing")
	}
}

func TestWebhookMatchesClient(t *testing.T) {
	open := &Webhook{}
	if !open.MatchesClient("foundry-anything") {
		t.Error("empty binding must match every client on the account")
	}

	bound := &Webhook{}
	bound.SetScopedClientIDs([]string{"foundry-a", "foundry-b"})
	if bound.ScopedClientIDs != "foundry-a,foundry-b" {
		t.Errorf("SetScopedClientIDs stored %q", bound.ScopedClientIDs)
	}
	if !bound.MatchesClient("foundry-a") || !bound.MatchesClient("foundry-b") {
		t.Error("bound clients not matched")
	}
	if bound.MatchesClient("foundry-c") || bound.MatchesClient("") {
		t.Error("clients outside the binding matched")
	}
}

func TestGenerateWebhookSecret(t *testing.T) {
	s1, err := GenerateWebhookSecret()
	if err != nil {
		t.Fatalf("GenerateWebhookSecret: %v", err)
	}
	if !strings.HasPrefix(s1, "whsec_") {
		t.Errorf("secret missing whsec_ prefix: %q", s1)
	}
	if len(s1) != len("whsec_")+64 {
		t.Errorf("secret length = %d, want %d", len(s1), len("whsec_")+64)
	}
	s2, err := GenerateWebhookSecret()
	if err != nil {
		t.Fatalf("GenerateWebhookSecret: %v", err)
	}
	if s1 == s2 {
		t.Error("two generated secrets must differ")
	}
}
