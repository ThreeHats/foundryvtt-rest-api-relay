package middleware

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestEvictionDuringALookupKeepsTheOldRowOut: a lookup reads a key row, a
// revoke then clears the cache, and the lookup ends. The old row must not go
// into the cache, or the revoked key works for the rest of the TTL.
func TestEvictionDuringALookupKeepsTheOldRowOut(t *testing.T) {
	const hash = "gen-test-hash"
	user := verifiedUser()
	key := &model.ApiKey{ID: 91, UserID: user.ID, Key: "plaintext-key-value-0123456789"}

	gen := authCacheGeneration() // the lookup starts
	InvalidateCachedAuthForUserLocal(user.ID)
	setCachedAuth(hash, user, key, gen) // the lookup ends
	if _, ok := getCachedAuth(hash); ok {
		t.Fatal("a row read before the eviction went into the cache")
	}

	setCachedAuth(hash, user, key, authCacheGeneration())
	entry, ok := getCachedAuth(hash)
	if !ok {
		t.Fatal("a lookup with no eviction did not cache its row")
	}
	if entry.scopedKey.Key != "plaintex" {
		t.Errorf("the cached row holds %q, want the 8-character prefix only", entry.scopedKey.Key)
	}
	if key.Key != "plaintext-key-value-0123456789" {
		t.Error("setCachedAuth changed the row of the caller")
	}
	InvalidateCachedAuthLocal(hash)
}

// TestInvalidateByKeyIDClearsOnlyThatKey: the key-close broadcast clears the
// cached rows of its key and leaves the other keys.
func TestInvalidateByKeyIDClearsOnlyThatKey(t *testing.T) {
	user := verifiedUser()
	setCachedAuth("hash-key-71", user, &model.ApiKey{ID: 71, UserID: user.ID}, authCacheGeneration())
	setCachedAuth("hash-key-72", user, &model.ApiKey{ID: 72, UserID: user.ID}, authCacheGeneration())
	t.Cleanup(func() { InvalidateCachedAuthLocal("hash-key-71"); InvalidateCachedAuthLocal("hash-key-72") })

	InvalidateCachedAuthForKeyIDLocal(71)
	if _, ok := getCachedAuth("hash-key-71"); ok {
		t.Error("the row of key 71 is still cached")
	}
	if _, ok := getCachedAuth("hash-key-72"); !ok {
		t.Error("the row of key 72 was cleared")
	}
}
