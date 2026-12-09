package middleware

// Tests for the auth cache. A cached entry must not keep a key alive after
// the key expires: the cache TTL is a performance device, not a grace period
// on revocation.

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// verifiedUser is an account that passes every account-level check, so a
// rejection can only come from the scoped key.
func verifiedUser() *model.User {
	return &model.User{
		ID:            11,
		EmailVerified: true,
		APIKeyHash:    sql.NullString{String: "acct-hash", Valid: true},
	}
}

// cacheTestKey caches an entry for rawKey and drops it at the end of the test.
func cacheTestKey(t *testing.T, rawKey string, key *model.ApiKey) {
	t.Helper()
	keyHash := model.HashAPIKey(rawKey)
	t.Cleanup(func() { InvalidateCachedAuthLocal(keyHash) })
	setCachedAuth(keyHash, verifiedUser(), key, authCacheGeneration())
}

// capturePublisher records each eviction broadcast for the length of the test.
func capturePublisher(t *testing.T) *[]string {
	t.Helper()
	var sent []string
	SetAuthInvalidationPublisher(func(_ int64, keyHash string) { sent = append(sent, keyHash) })
	t.Cleanup(func() { SetAuthInvalidationPublisher(nil) })
	return &sent
}

func TestAuthCacheRejectsAnExpiredKeyOnAHit(t *testing.T) {
	const rawKey = "cached-expired-key"
	sent := capturePublisher(t)

	past := &model.SQLiteTime{Time: time.Now().Add(-time.Hour), Valid: true}
	cacheTestKey(t, rawKey, &model.ApiKey{ID: 2, UserID: 11, Enabled: true, ExpiresAt: past})

	w := recordAuth(t, rawKey)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (body=%s)", w.Code, w.Body.String())
	}
	if _, stillCached := getCachedAuth(model.HashAPIKey(rawKey)); stillCached {
		t.Fatal("a rejected entry must be dropped from the cache")
	}
	// Every instance sees the same expiry, thus the eviction stays local.
	if len(*sent) != 0 {
		t.Fatalf("an expired key was broadcast: %q", *sent)
	}
}

func TestAuthCacheAcceptsALiveKeyOnAHit(t *testing.T) {
	const rawKey = "cached-live-key"

	future := &model.SQLiteTime{Time: time.Now().Add(time.Hour), Valid: true}
	cacheTestKey(t, rawKey, &model.ApiKey{ID: 3, UserID: 11, Enabled: true, ExpiresAt: future})

	w := recordAuth(t, rawKey)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}
}

func TestInvalidateCachedAuthBroadcastsOnlyTheHash(t *testing.T) {
	const rawKey = "cached-revoked-key"
	sent := capturePublisher(t)
	cacheTestKey(t, rawKey, &model.ApiKey{ID: 5, UserID: 11, Enabled: true})

	keyHash := model.HashAPIKey(rawKey)
	InvalidateCachedAuth(keyHash)

	if _, stillCached := getCachedAuth(keyHash); stillCached {
		t.Fatal("the entry is still in the local cache")
	}
	if len(*sent) != 1 || (*sent)[0] != keyHash {
		t.Fatalf("broadcast = %q, want only the hash %q", *sent, keyHash)
	}
}

// recordAuth runs AuthMiddleware over a request that hits the auth cache. The
// request carries no clientId, so the middleware needs neither a database nor
// a client manager. A lookup under any key but the hash misses the cache and
// fails on the nil database.
func recordAuth(t *testing.T, rawKey string) *httptest.ResponseRecorder {
	t.Helper()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	r := httptest.NewRequest(http.MethodGet, "/world-info", nil)
	r.Header.Set("x-api-key", rawKey)
	w := httptest.NewRecorder()
	AuthMiddleware(nil, nil)(next).ServeHTTP(w, r)
	return w
}
