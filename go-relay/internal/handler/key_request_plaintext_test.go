package handler

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
)

// testEncryptionKey is a throwaway 32-byte key in hex.
const testEncryptionKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// TestKeyRequestPlaintext covers the device-flow delivery guard. The ApiKeys
// key column holds no usable key any more, so the legacy fallback must fail
// instead of handing the caller a string that cannot authenticate.
func TestKeyRequestPlaintext(t *testing.T) {
	cfg := &config.Config{CredentialsEncryptionKey: testEncryptionKey}

	t.Run("returns the encrypted copy", func(t *testing.T) {
		enc, err := service.Encrypt("the-real-plaintext-key", testEncryptionKey)
		if err != nil {
			t.Fatalf("encrypt: %v", err)
		}
		req := &model.KeyRequest{
			EncryptedApiKey:    sql.NullString{String: enc.Ciphertext, Valid: true},
			EncryptedApiKeyIv:  sql.NullString{String: enc.IV, Valid: true},
			EncryptedApiKeyTag: sql.NullString{String: enc.AuthTag, Valid: true},
		}
		key := &model.ApiKey{Key: model.KeyPlaceholderPrefix + "1", KeyHash: "abc"}
		got, err := keyRequestPlaintext(req, key, cfg)
		if err != nil {
			t.Fatalf("keyRequestPlaintext: %v", err)
		}
		if got != "the-real-plaintext-key" {
			t.Errorf("plaintext = %q, want the decrypted key", got)
		}
	})

	// Each of these values would be handed back to the caller as an API key by
	// the unguarded fallback. None of them can authenticate.
	deadKeys := map[string]*model.ApiKey{
		"a placeholder":      {Key: model.KeyPlaceholderPrefix + "9f8e", KeyHash: "hash-value"},
		"a copy of the hash": {Key: "hash-value", KeyHash: "hash-value"},
		"an empty column":    {Key: "", KeyHash: "hash-value"},
	}
	for name, key := range deadKeys {
		t.Run("refuses "+name, func(t *testing.T) {
			req := &model.KeyRequest{}
			if _, err := keyRequestPlaintext(req, key, cfg); !errors.Is(err, errKeyPlaintextGone) {
				t.Fatalf("keyRequestPlaintext error = %v, want errKeyPlaintextGone", err)
			}
			msg := keyPlaintextErrorMessage(errKeyPlaintextGone)
			if !strings.Contains(msg, "new key request") {
				t.Errorf("message = %q, want the text that asks for a new key request", msg)
			}
		})
	}

	t.Run("still serves a legacy plaintext row", func(t *testing.T) {
		key := &model.ApiKey{Key: "legacyplaintextkey123", KeyHash: model.HashAPIKey("legacyplaintextkey123")}
		got, err := keyRequestPlaintext(&model.KeyRequest{}, key, cfg)
		if err != nil {
			t.Fatalf("keyRequestPlaintext: %v", err)
		}
		if got != "legacyplaintextkey123" {
			t.Errorf("plaintext = %q, want the legacy plaintext", got)
		}
	})
}
