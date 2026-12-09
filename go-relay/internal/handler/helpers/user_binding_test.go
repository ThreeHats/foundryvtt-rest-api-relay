package helpers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// requestWithKey builds a request that carries the given scoped key.
func requestWithKey(key *ScopedKeyInfo) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/sheet?uuid=Actor.1", nil)
	if key == nil {
		return req
	}
	ctx := context.WithValue(req.Context(), RequestContextKey, &RequestContext{
		MasterAPIKey: "acct-a",
		ScopedKey:    key,
	})
	return req.WithContext(ctx)
}

// TestApplyUserBindingOverridesCaller proves the binding wins over the userId
// of the caller. A key bound to a player must never read as GM, and dropping
// the parameter must not lift the binding.
func TestApplyUserBindingOverridesCaller(t *testing.T) {
	cases := []struct {
		name      string
		key       *ScopedKeyInfo
		requested string
		wantUser  string
		wantBound bool
		wantOK    bool
	}{
		{
			name:      "no scoped key keeps the caller value",
			key:       nil,
			requested: "player-1",
			wantUser:  "player-1",
		},
		{
			name:      "an unbound key keeps the caller value",
			key:       &ScopedKeyInfo{KeyPrefix: "unbound"},
			requested: "player-1",
			wantUser:  "player-1",
		},
		{
			name:      "a single binding overrides the caller value",
			key:       &ScopedKeyInfo{KeyPrefix: "bound", ScopedUserID: "player-1"},
			requested: "gm-user",
			wantUser:  "player-1",
			wantBound: true,
		},
		{
			name:      "a single binding applies when the caller sends nothing",
			key:       &ScopedKeyInfo{KeyPrefix: "bound", ScopedUserID: "player-1"},
			requested: "",
			wantUser:  "player-1",
			wantBound: true,
		},
		{
			name: "a per-client binding uses the entry of this client",
			key: &ScopedKeyInfo{KeyPrefix: "bound", ScopedUserIDs: map[string]string{
				"client-a": "player-1", "client-b": "player-2",
			}},
			requested: "gm-user",
			wantUser:  "player-1",
			wantBound: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			user, bound := ApplyUserBinding(requestWithKey(tc.key), "client-a", tc.requested)
			if user != tc.wantUser {
				t.Errorf("userId = %q, want %q", user, tc.wantUser)
			}
			if bound != tc.wantBound {
				t.Errorf("bound = %v, want %v", bound, tc.wantBound)
			}
		})
	}
}

// TestApplyUserBindingLeavesAnUnmappedClientUnbound proves the 3.x rule for a
// key with a per-client map and no entry for this client: the key has no
// binding there, and the caller value stays.
func TestApplyUserBindingLeavesAnUnmappedClientUnbound(t *testing.T) {
	key := &ScopedKeyInfo{KeyPrefix: "bound", ScopedUserIDs: map[string]string{
		"client-b": "player-2",
	}}
	user, bound := ApplyUserBinding(requestWithKey(key), "client-a", "gm-user")
	if bound {
		t.Error("bound = true for a client with no entry")
	}
	if user != "gm-user" {
		t.Errorf("userId = %q, want the caller value gm-user", user)
	}
}
