package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestPendingCleanupKeepsARouteWithALongTimeout: a route with a timeout of
// 60 s must get the module answer that comes after 40 s. The cleanup loop of
// the server uses a maximum age of 30 s, and it must not end this request.
func TestPendingCleanupKeepsARouteWithALongTimeout(t *testing.T) {
	const cleanupMaxAge = 30 * time.Second // as in server.New

	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	world := rig.connectModule4(t, "slow-world", "master1")
	pending := ws.NewPendingRequests()

	route := helpers.CreateAPIRoute(mgr, pending, helpers.APIRouteConfig{
		Type:    "rebuild-compendium-index",
		Timeout: 60 * time.Second,
	})

	rc := scopedTestCtx("master1", "slow-world")
	r := withReqCtx(httptest.NewRequest(http.MethodGet, "/x?clientId=slow-world", nil), rc)
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		route(w, r)
	}()

	var requestID string
	select {
	case m := <-world.msgs:
		requestID, _ = m["requestId"].(string)
	case <-time.After(2 * time.Second):
		t.Fatal("the world got no request")
	}
	entry, ok := pending.Load(requestID)
	if !ok {
		t.Fatalf("no pending entry for %q", requestID)
	}

	// 40 s pass. The handler does not read Timestamp, thus this write is safe.
	entry.Timestamp = time.Now().Add(-40 * time.Second)
	pending.CleanupStale(cleanupMaxAge)

	pending.Resolve(requestID, http.StatusOK, map[string]any{"answeredBy": "slow-world"})
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("the route did not return")
	}
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "slow-world") {
		t.Fatalf("status %d, body %q; want the module answer with 200", w.Code, w.Body.String())
	}

	// An entry older than the route timeout still goes.
	entry2 := &ws.PendingRequest{ResponseCh: make(chan *ws.WSResponse, 1), Timestamp: time.Now().Add(-70 * time.Second), MaxAge: entry.MaxAge}
	pending.Store("old", entry2)
	pending.CleanupStale(cleanupMaxAge)
	if _, ok := pending.Load("old"); ok {
		t.Error("an entry older than the route timeout stayed in the map")
	}
}
