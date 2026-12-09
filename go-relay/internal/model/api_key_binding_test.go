package model

import (
	"database/sql"
	"testing"
)

func TestHasUserBoundWebhookScope(t *testing.T) {
	user := sql.NullString{String: "Xb3kP9qL2mN8vR1t", Valid: true}
	perClient := sql.NullString{String: `{"foundry-x":"Xb3kP9qL2mN8vR1t"}`, Valid: true}
	cases := []struct {
		name string
		key  ApiKey
		want bool
	}{
		{"no binding", ApiKey{Scopes: "webhooks:manage,events:subscribe"}, false},
		{"one user", ApiKey{Scopes: "webhooks:manage", ScopedUserID: user}, true},
		{"user per client", ApiKey{Scopes: "webhooks:manage", ScopedUserIDs: perClient}, true},
		{"bound without the scope", ApiKey{Scopes: "events:subscribe", ScopedUserID: user}, false},
		{"empty binding map", ApiKey{Scopes: "webhooks:manage", ScopedUserIDs: sql.NullString{String: "{}", Valid: true}}, false},
		{"empty user id", ApiKey{Scopes: "webhooks:manage", ScopedUserID: sql.NullString{Valid: true}}, false},
	}
	for _, c := range cases {
		if got := c.key.HasUserBoundWebhookScope(); got != c.want {
			t.Errorf("%s: HasUserBoundWebhookScope = %v, want %v", c.name, got, c.want)
		}
	}
}
