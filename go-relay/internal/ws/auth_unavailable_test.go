package ws

import (
	"errors"
	"net/http"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestAuthUnavailableKeepsTheSession: a key check that cannot run, for example
// on a database fault, does not close a live /ws/api session. A refusal does.
func TestAuthUnavailableKeepsTheSession(t *testing.T) {
	v := scopedValidation(model.DefaultScopes...)
	var fault error
	cfg := &ClientAPIConfig{ValidateAPIKey: func(string) (*APIKeyValidation, error) {
		if fault != nil {
			return nil, fault
		}
		return v, nil
	}}
	state := &clientWSState{
		apiKey:       "a-token",
		masterAPIKey: "acct-ws",
		clientID:     "world-a",
		policy:       policyFromValidation(v),
	}

	fault = ErrAuthUnavailable
	if reason := revalidateClientAPIState(nil, cfg, state); reason != "" {
		t.Errorf("a database fault closed the session: %s", reason)
	}

	fault = errors.New("some other error")
	if reason := revalidateClientAPIState(nil, cfg, state); reason == "" {
		t.Error("a failed check that is not a fault left the session open")
	}
}

// TestAuthUnavailableAtConnectIsNotABadKey: the connect gets 503 and a retry
// text, not the 401 of a bad key.
func TestAuthUnavailableAtConnectIsNotABadKey(t *testing.T) {
	mgr := NewClientManager(nil, "auth-unavailable")
	cfg := &ClientAPIConfig{ValidateAPIKey: func(string) (*APIKeyValidation, error) {
		return nil, ErrAuthUnavailable
	}}
	_, _, _, _, errMsg, status := clientAPIResolveAndValidate(mgr, cfg, "a-token", "world-a")
	if status != http.StatusServiceUnavailable || errMsg == "" {
		t.Fatalf("connect during a fault gave %d %q, want 503 and a reason", status, errMsg)
	}
}
