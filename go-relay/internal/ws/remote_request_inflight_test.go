package ws

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestRemoteRequestInFlightLimit: one source world can have
// maxRemoteRequestsInFlight requests at work. The next frame gets a refusal
// with its requestId and makes no log row. A slot is free again when a request
// ends.
func TestRemoteRequestInFlightLimit(t *testing.T) {
	db := newTunnelDB(t)
	ctx := context.Background()

	token := &model.ConnectionToken{UserID: 5, TokenHash: "hash-inflight", Name: "Flood module"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	registerSource(t, db, 5, "fvtt_flood_source", "fvtt_flood_target", "entity:read", 0)
	registerTarget(t, db, 5, "fvtt_flood_target", false)

	manager := NewClientManager(nil, "test")
	target := tunnelClient("fvtt_flood_target", 0)
	target.sendCh = make(chan []byte, maxRemoteRequestsInFlight+8)
	manager.mu.Lock()
	manager.clients["fvtt_flood_target"] = target
	manager.mu.Unlock()

	cfg := RemoteRequestConfig{Manager: manager, Pending: NewPendingRequests(), DB: db}
	source := tunnelClient("fvtt_flood_source", token.ID)
	source.sendCh = make(chan []byte, maxRemoteRequestsInFlight+8)

	frame := func(id string) map[string]any {
		return map[string]any{
			"requestId":      id,
			"targetClientId": "fvtt_flood_target",
			"action":         "get",
			"payload":        map[string]any{"uuid": "Actor.abc"},
		}
	}

	// The target does not answer, thus each request stays in flight.
	var relayIDs []string
	for i := 0; i < maxRemoteRequestsInFlight; i++ {
		dispatchRemoteRequest(cfg, source, frame("held"))
	}
	for i := 0; i < maxRemoteRequestsInFlight; i++ {
		select {
		case raw := <-target.sendCh:
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				t.Fatal(err)
			}
			id, _ := m["requestId"].(string)
			relayIDs = append(relayIDs, id)
		case <-time.After(10 * time.Second):
			t.Fatalf("the target got %d requests, want %d", i, maxRemoteRequestsInFlight)
		}
	}

	dispatchRemoteRequest(cfg, source, frame("one-too-many"))
	resp := remoteResponse(t, source)
	expectRejection(t, resp, "too many remote requests in flight")
	if resp["requestId"] != "one-too-many" {
		t.Errorf("requestId = %v, want that of the refused frame", resp["requestId"])
	}
	select {
	case raw := <-target.sendCh:
		t.Fatalf("the refused frame reached the target: %s", raw)
	case <-time.After(50 * time.Millisecond):
	}
	if _, total, err := db.RemoteRequestLogStore().FindRecentByUser(ctx, 5, 10, 0); err != nil || total != 0 {
		t.Errorf("%d log rows (err %v) while every request is in flight or refused, want 0", total, err)
	}

	// One request ends, thus one more can start.
	cfg.Pending.ResolveRaw(relayIDs[0], 200, []byte(`{"name":"Akra"}`))
	if r := remoteResponse(t, source); r["success"] != true {
		t.Fatalf("the answered request failed: %v", r)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		remoteInFlightMu.Lock()
		n := remoteInFlight[tunnelAccount+"\x00fvtt_flood_source"]
		remoteInFlightMu.Unlock()
		if n < maxRemoteRequestsInFlight {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the slot of an ended request is not free")
		}
		time.Sleep(5 * time.Millisecond)
	}
	dispatchRemoteRequest(cfg, source, frame("after-release"))
	select {
	case raw := <-target.sendCh:
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		id, _ := m["requestId"].(string)
		relayIDs = append(relayIDs, id)
	case <-time.After(3 * time.Second):
		t.Fatal("a request after a release did not reach the target")
	}

	// End the held requests, thus no goroutine outlives the test database.
	for _, id := range relayIDs[1:] {
		cfg.Pending.ResolveRaw(id, 200, []byte(`{}`))
	}
	deadline = time.Now().Add(10 * time.Second)
	for {
		remoteInFlightMu.Lock()
		n := len(remoteInFlight)
		remoteInFlightMu.Unlock()
		if n == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d source worlds still have requests in flight", n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
