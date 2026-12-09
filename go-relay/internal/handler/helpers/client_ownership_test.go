package helpers

// Tests for the cross-account (IDOR) gate in ResolveClientID and for the
// fail-closed per-client user binding.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ownedLister connects world-a to account "acct-a" and world-b to "acct-b".
var ownedLister = fakeLister{
	clients: map[string][]string{
		"acct-a": {"world-a"},
		"acct-b": {"world-b"},
	},
	owners: map[string]string{
		"world-a": "acct-a",
		"world-b": "acct-b",
	},
}

func TestResolveClientIDRefusesAnotherAccountsClient(t *testing.T) {
	saved := AutoStartFunc
	AutoStartFunc = nil
	t.Cleanup(func() { AutoStartFunc = saved })

	tests := []struct {
		name      string
		ctx       *RequestContext
		requested string
		wantID    string
		wantOK    bool
	}{
		{
			// The core IDOR case: an unrestricted scoped key on account A
			// naming account B's world. The key has no client restrictions, so
			// the ScopedClientIDs check does not fire; only the ownership
			// check stops it.
			name:      "unrestricted key cannot reach another account's world",
			ctx:       &RequestContext{MasterAPIKey: "acct-a", ScopedKey: &ScopedKeyInfo{KeyPrefix: "attacker", Scopes: []string{"entity:read"}}},
			requested: "world-b",
			wantOK:    false,
		},
		{
			name:      "unrestricted key reaches its own world",
			ctx:       &RequestContext{MasterAPIKey: "acct-a", ScopedKey: &ScopedKeyInfo{KeyPrefix: "owner", Scopes: []string{"entity:read"}}},
			requested: "world-a",
			wantID:    "world-a",
			wantOK:    true,
		},
		{
			// A key that names an offline or remote client has no local record
			// to compare against; the request continues and is stopped later.
			name:      "an id with no local record passes through",
			ctx:       &RequestContext{MasterAPIKey: "acct-a", ScopedKey: &ScopedKeyInfo{KeyPrefix: "owner", Scopes: []string{"entity:read"}}},
			requested: "world-offline",
			wantID:    "world-offline",
			wantOK:    true,
		},
		{
			// Session (Bearer) auth carries no scoped key but does carry the
			// account identifier, so the gate still applies.
			name:      "session auth cannot reach another account's world",
			ctx:       &RequestContext{MasterAPIKey: "acct-a", IsSessionAuth: true},
			requested: "world-b",
			wantOK:    false,
		},
		{
			// No authenticated principal at all: nothing to compare, so refuse.
			name:      "no auth context is refused for a connected client",
			ctx:       nil,
			requested: "world-a",
			wantOK:    false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			got, ok := ResolveClientID(w, reqWithCtx(tc.ctx), ownedLister, tc.requested)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (status=%d body=%s)", ok, tc.wantOK, w.Code, w.Body.String())
			}
			if tc.wantOK {
				if got != tc.wantID {
					t.Fatalf("clientID = %q, want %q", got, tc.wantID)
				}
				return
			}
			if w.Code != http.StatusForbidden {
				t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), "not authorized for this client ID") {
				t.Fatalf("body = %s", w.Body.String())
			}
		})
	}
}

// TestResolveClientIDOwnershipBeatsAScopedBinding proves the ownership check
// also covers the branch that pins a key to its bound client. A key whose
// stored binding names another account's world must not reach it.
func TestResolveClientIDOwnershipBeatsAScopedBinding(t *testing.T) {
	saved := AutoStartFunc
	AutoStartFunc = nil
	t.Cleanup(func() { AutoStartFunc = saved })

	rc := &RequestContext{
		MasterAPIKey: "acct-a",
		ScopedKey: &ScopedKeyInfo{
			KeyPrefix:       "stalekey",
			ScopedClientID:  "world-b",
			ScopedClientIDs: []string{"world-b"},
			Scopes:          []string{"entity:read"},
		},
	}

	w := httptest.NewRecorder()
	if _, ok := ResolveClientID(w, reqWithCtx(rc), ownedLister, ""); ok {
		t.Fatal("a key bound to another account's world must not resolve")
	}
	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403 (body=%s)", w.Code, w.Body.String())
	}
}

func TestUserIDForClient(t *testing.T) {
	tests := []struct {
		name     string
		key      *ScopedKeyInfo
		clientID string
		wantID   string
	}{
		{"no binding at all", &ScopedKeyInfo{}, "world-a", ""},
		{"global binding applies everywhere", &ScopedKeyInfo{ScopedUserID: "u1"}, "world-a", "u1"},
		{"per-client binding with an entry", &ScopedKeyInfo{ScopedUserIDs: map[string]string{"world-a": "u1"}}, "world-a", "u1"},
		{
			// As in 3.x: the key has no binding on this world and runs at GM
			// level there.
			name:     "per-client binding with no entry gives no user",
			key:      &ScopedKeyInfo{ScopedUserIDs: map[string]string{"world-a": "u1"}},
			clientID: "world-b",
		},
		{
			name:     "per-client binding with an empty entry gives no user",
			key:      &ScopedKeyInfo{ScopedUserIDs: map[string]string{"world-a": ""}},
			clientID: "world-a",
		},
		{
			// The per-client map wins over the global binding, so a client
			// missing from the map does not fall back to it.
			name:     "per-client binding wins over the global binding",
			key:      &ScopedKeyInfo{ScopedUserID: "global", ScopedUserIDs: map[string]string{"world-a": "u1"}},
			clientID: "world-b",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotID := tc.key.UserIDForClient(tc.clientID)
			if gotID != tc.wantID {
				t.Fatalf("userID = %q, want %q", gotID, tc.wantID)
			}
		})
	}
}
