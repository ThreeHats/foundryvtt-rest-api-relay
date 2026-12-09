package middleware

import (
	"net/http"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// A value that starts with the placeholder prefix is never a key. A 3.x binary
// on the same database can store the hash of such a value as the hash of a
// real key, thus the middleware must refuse it before the cache and before the
// database.

// TestAuthRefusesAPlaceholderBeforeTheLookup: the database is nil, thus a
// lookup would panic.
func TestAuthRefusesAPlaceholderBeforeTheLookup(t *testing.T) {
	for _, presented := range []string{
		model.KeyPlaceholderPrefix + "5",
		model.KeyPlaceholderPrefix + "0123456789abcdef0123456789abcdef",
		model.KeyPlaceholderPrefix,
	} {
		w := recordAuth(t, presented)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%q: status = %d, want 401 (body=%s)", presented, w.Code, w.Body.String())
		}
	}
}

// TestAuthRefusesAPlaceholderOnACacheHit: a row that matches the hash of the
// presented value must not make the value valid.
func TestAuthRefusesAPlaceholderOnACacheHit(t *testing.T) {
	presented := model.KeyPlaceholderPrefix + "5"
	cacheTestKey(t, presented, &model.ApiKey{ID: 5, UserID: 11, Enabled: true})

	w := recordAuth(t, presented)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (body=%s)", w.Code, w.Body.String())
	}
}
