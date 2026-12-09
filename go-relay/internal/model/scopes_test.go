package model

// Guards for the scope catalog: the default set must stay read-only, and the
// D&D 5e path split must agree with the action map that POST /batch and the
// client WebSocket API read.

import (
	"slices"
	"strings"
	"testing"
)

// TestDefaultScopesHoldOnlyReadOnlyScopes pins the default set. A default key
// is what an application gets when nobody chooses, thus every entry must be a
// read scope: nothing that changes the world, and nothing that leaves a
// lasting grant behind, such as a webhook.
func TestDefaultScopesHoldOnlyReadOnlyScopes(t *testing.T) {
	want := []string{
		ScopeEntityRead,
		ScopeRollRead,
		ScopeChatRead,
		ScopeEncounterRead,
		ScopeMacroList,
		ScopeSceneRead,
		ScopeCanvasRead,
		ScopeEffectsRead,
		ScopeUserRead,
		ScopeFileRead,
		ScopeWorldInfo,
		ScopeClientsRead,
		ScopeSheetRead,
		ScopeEventsSubscribe,
		ScopeSearch,
		ScopeStructureRead,
		ScopeDnd5eRead,
	}
	if !slices.Equal(DefaultScopes, want) {
		t.Fatalf("DefaultScopes = %v, want %v. Add a scope only after you prove it changes nothing and grants nothing lasting", DefaultScopes, want)
	}
}

// TestDefaultScopesReachNoMutatingAction is the mechanical half: no default
// scope may open an action that changes the world. It caught the dnd5e scope,
// which gated short-rest, equip-item and modify-currency.
func TestDefaultScopesReachNoMutatingAction(t *testing.T) {
	mutating := []string{
		"create", "update", "delete", "kill", "apply-patch", "modify-hp",
		"chat-send", "chat-flush", "roll", "execute-js", "macro-execute",
		"create-macro", "start-encounter", "spawn-token", "move-token",
		"set-ownership", "upload-file", "create-folder", "switch-scene",
		"set-time", "pause-game", "create-user", "add-effect", "playlist-play",
		"short-rest", "long-rest", "equip-item", "modify-currency",
		"modify-experience", "use-spell", "prepare-spell",
		"player-prompt-create", "environment-export",
	}
	for _, action := range mutating {
		scope, ok := ScopeForAction(action)
		if !ok {
			t.Errorf("action %q is gone from the action map; drop it from this list or map it", action)
			continue
		}
		if HasScope(DefaultScopes, scope) {
			t.Errorf("the default scopes hold %q, which opens the mutating action %q", scope, action)
		}
	}
}

// TestDnd5eScopeForPathMatchesTheActionMap keeps the HTTP path gate and the
// action map from drifting: the same call must need the same scope on every
// transport.
func TestDnd5eScopeForPathMatchesTheActionMap(t *testing.T) {
	checked := 0
	for action, path := range ActionToRoutePath {
		if !strings.HasPrefix(path, "/dnd5e/") {
			continue
		}
		checked++
		want, ok := ScopeForAction(action)
		if !ok {
			t.Errorf("D&D 5e action %q has no scope", action)
			continue
		}
		if got := Dnd5eScopeForPath(path); got != want {
			t.Errorf("path %s gates on %q but action %q needs %q", path, got, action, want)
		}
	}
	if checked == 0 {
		t.Fatal("no D&D 5e route paths found, so this test proves nothing")
	}
}

// TestNormalizeScopes covers the legacy alias gate. A caller written against
// the old "dnd5e" scope must keep the reach it had, and the relay must store
// the two scopes that replaced it, never the alias.
func TestNormalizeScopes(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		want []string
	}{
		{"expands the alias alone", []string{"dnd5e"}, []string{ScopeDnd5eRead, ScopeDnd5eWrite}},
		{"expands the alias in a list", []string{ScopeEntityRead, "dnd5e"}, []string{ScopeEntityRead, ScopeDnd5eRead, ScopeDnd5eWrite}},
		{"adds no duplicate beside one half", []string{ScopeDnd5eRead, "dnd5e"}, []string{ScopeDnd5eRead, ScopeDnd5eWrite}},
		{"adds no duplicate beside both halves", []string{ScopeDnd5eRead, ScopeDnd5eWrite, "dnd5e"}, []string{ScopeDnd5eRead, ScopeDnd5eWrite}},
		{"keeps the order of first use", []string{ScopeSearch, "dnd5e", ScopeEntityRead}, []string{ScopeSearch, ScopeDnd5eRead, ScopeDnd5eWrite, ScopeEntityRead}},
		{"removes a plain duplicate", []string{ScopeEntityRead, ScopeEntityRead}, []string{ScopeEntityRead}},
		{"leaves an unknown scope in place", []string{"made:up"}, []string{"made:up"}},
		{"handles an empty list", nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := NormalizeScopes(tc.in); !slices.Equal(got, tc.want) {
				t.Errorf("NormalizeScopes(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

// TestValidateAndNormalizeScopes pins the input gate: an alias passes, an
// unknown scope is refused, and the list that comes back holds no alias.
func TestValidateAndNormalizeScopes(t *testing.T) {
	got, invalid := ValidateAndNormalizeScopes([]string{ScopeEntityRead, "dnd5e"})
	if invalid != "" {
		t.Fatalf("the legacy alias was refused: %q", invalid)
	}
	if !slices.Equal(got, []string{ScopeEntityRead, ScopeDnd5eRead, ScopeDnd5eWrite}) {
		t.Errorf("normalized list = %v", got)
	}
	for _, s := range got {
		if !IsValidScope(s) {
			t.Errorf("stored scope %q is not in the catalog", s)
		}
	}

	if _, invalid := ValidateAndNormalizeScopes([]string{ScopeEntityRead, "made:up"}); invalid != "made:up" {
		t.Errorf("invalid scope = %q, want %q", invalid, "made:up")
	}
	if _, invalid := ValidateAndNormalizeScopes([]string{""}); invalid != EmptyScopeName {
		t.Errorf("an empty scope name must be refused, got %q", invalid)
	}
}

// TestLegacyAliasesStayOutOfTheCatalog: an alias is accepted on input only. In
// AllScopes it would reach the /api/status catalog and the scope picker.
func TestLegacyAliasesStayOutOfTheCatalog(t *testing.T) {
	for alias, replacements := range LegacyScopeAliases {
		if slices.Contains(AllScopes, alias) {
			t.Errorf("legacy alias %q is in AllScopes", alias)
		}
		if IsValidScope(alias) {
			t.Errorf("IsValidScope(%q) = true, want false", alias)
		}
		if !IsAcceptedScope(alias) {
			t.Errorf("IsAcceptedScope(%q) = false, want true", alias)
		}
		if len(replacements) == 0 {
			t.Errorf("legacy alias %q replaces nothing", alias)
		}
		for _, r := range replacements {
			if !IsValidScope(r) {
				t.Errorf("alias %q maps to %q, which is not a catalog scope", alias, r)
			}
		}
	}
}
