package handler

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func TestAdminApiKeyViewPrefix(t *testing.T) {
	// New rows carry a stored display prefix.
	k := &model.ApiKey{ID: 1, KeyPrefix: "abcd1234"}
	if got := newAdminApiKeyView(k).KeyPrefix; got != "abcd1234..." {
		t.Errorf("KeyPrefix = %q, want %q", got, "abcd1234...")
	}
	// Legacy rows fall back to the plaintext key column.
	legacy := &model.ApiKey{ID: 2, Key: "legacykey1234567890"}
	if got := newAdminApiKeyView(legacy).KeyPrefix; got != "legacyke..." {
		t.Errorf("legacy KeyPrefix = %q, want %q", got, "legacyke...")
	}
	// No key material at all: an empty prefix, not a bare ellipsis.
	if got := newAdminApiKeyView(&model.ApiKey{ID: 3}).KeyPrefix; got != "" {
		t.Errorf("empty KeyPrefix = %q, want empty string", got)
	}
}
