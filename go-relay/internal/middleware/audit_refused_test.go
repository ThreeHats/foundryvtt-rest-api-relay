package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestRefusedAuditGateGivesOneRowForEachKeyAndMinute pins the bound that keeps
// a flood of refused calls out of the audit table.
func TestRefusedAuditGateGivesOneRowForEachKeyAndMinute(t *testing.T) {
	gate := &refusedAuditLimiter{last: make(map[int64]time.Time)}
	t0 := time.Now()
	if !gate.allow(1, t0) {
		t.Fatal("the first refused call of a key got no row")
	}
	if gate.allow(1, t0.Add(59*time.Second)) {
		t.Error("a second row for the same key in the same minute")
	}
	if !gate.allow(2, t0.Add(time.Second)) {
		t.Error("a different key got no row")
	}
	if !gate.allow(1, t0.Add(refusedAuditInterval)) {
		t.Error("no row for the key after the minute")
	}
}

// TestRefusedAuditGateRemovesOldEntries: the map must not keep each key that
// was refused one time.
func TestRefusedAuditGateRemovesOldEntries(t *testing.T) {
	gate := &refusedAuditLimiter{last: make(map[int64]time.Time)}
	t0 := time.Now()
	for id := int64(1); id <= refusedAuditSweepSize; id++ {
		gate.allow(id, t0)
	}
	gate.allow(refusedAuditSweepSize+1, t0.Add(2*refusedAuditInterval))
	if n := len(gate.last); n != 1 {
		t.Errorf("the gate keeps %d entries after the sweep, want 1", n)
	}
}

// TestRefusedAuditLeavesTheNormalRowAlone: a handler that answers 429 is past
// the limits. AuditLogMiddleware records it, and the outer middleware must not
// add a second row.
func TestRefusedAuditLeavesTheNormalRowAlone(t *testing.T) {
	ResetRefusedAuditGate()
	// The outer middleware reads the identity from the key header and the auth
	// cache. With no key in the cache it writes no row, and the test proves
	// nothing.
	const rawKey = "audit-normal-row-key"
	cacheTestKey(t, rawKey, &model.ApiKey{ID: 3, UserID: 11, Enabled: true})
	var rows []*model.ApiAuditLog
	record := func(e *model.ApiAuditLog) { rows = append(rows, e) }
	h := AuditRefusedMiddleware(record)(AuditLogMiddleware(record)(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })))
	for range 3 {
		r := auditTestRequest()
		r.Header.Set("X-API-Key", rawKey)
		h.ServeHTTP(httptest.NewRecorder(), r)
	}
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want the 3 normal rows and no more", len(rows))
	}
}

// TestRefusedAuditHasNoRowWithoutAnIdentity: a 429 for a request whose key is
// not in the auth cache has no account to record it for.
func TestRefusedAuditHasNoRowWithoutAnIdentity(t *testing.T) {
	ResetRefusedAuditGate()
	var rows []*model.ApiAuditLog
	h := AuditRefusedMiddleware(func(e *model.ApiAuditLog) { rows = append(rows, e) })(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) }))
	r := httptest.NewRequest(http.MethodGet, "/world-info", nil)
	r.Header.Set("X-API-Key", "a-key-that-the-auth-never-saw")
	h.ServeHTTP(httptest.NewRecorder(), r)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/world-info", nil))
	if len(rows) != 0 {
		t.Fatalf("rows = %d, want 0", len(rows))
	}
}
