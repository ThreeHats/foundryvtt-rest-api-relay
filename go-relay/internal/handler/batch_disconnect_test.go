package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

func TestBatchStopsWhenTheCallerDisconnects(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_gone", "master-gone")

	r := withReqCtx(batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{"type": "world-info"}, {"type": "world-info"}},
	}), batchCtx("master-gone", model.ScopeWorldInfo))
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go func() {
		select {
		case <-world.msgs:
			cancel()
		case <-time.After(5 * time.Second):
		}
	}()

	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		batchHandler(mgr, pending, nil, nil, nil)(w, r.WithContext(ctx))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the batch kept waiting after the caller disconnected")
	}

	results := decodeBatch(t, w.Body.Bytes())["results"].([]any)
	first := results[0].(map[string]any)
	if first["success"] != false || !strings.Contains(first["error"].(string), "disconnected") {
		t.Fatalf("op 0 should fail with the disconnect error: %v", first)
	}
	second := results[1].(map[string]any)
	if second["skipped"] != true || !strings.Contains(second["error"].(string), "disconnected") {
		t.Fatalf("op 1 should be skipped after the disconnect: %v", second)
	}
	assertNoMessage(t, world)
}
