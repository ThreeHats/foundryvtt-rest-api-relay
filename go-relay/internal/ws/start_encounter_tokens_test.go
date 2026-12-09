package ws

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

const encounterTokenUUID = "Scene.s1.Token.t1"

func assertTokenUuidsOnly(t *testing.T, m map[string]any) {
	t.Helper()
	if m["type"] != "start-encounter" {
		t.Fatalf("forwarded type = %v", m["type"])
	}
	if _, ok := m["tokens"]; ok {
		t.Fatalf("payload still holds tokens: %v", m)
	}
	uuids, _ := m["tokenUuids"].([]any)
	if len(uuids) != 1 || uuids[0] != encounterTokenUUID {
		t.Fatalf("tokenUuids = %v, want [%s]", m["tokenUuids"], encounterTokenUUID)
	}
}

func TestClientAPIForwardsStartEncounterTokensAsTokenUuids(t *testing.T) {
	validation := scopedValidation(model.ScopeEncounterManage)
	validation.ScopedUserID = "player-user"
	rig := newClientAPIRig(t, "ws-encounter-world", validation)

	if err := rig.consumer.WriteJSON(map[string]any{
		"type": "start-encounter", "requestId": "r1",
		"tokens": []string{encounterTokenUUID}, "startWithSelected": false,
	}); err != nil {
		t.Fatalf("send failed: %v", err)
	}

	select {
	case forwarded := <-rig.forwards:
		assertTokenUuidsOnly(t, forwarded)
		if forwarded["userId"] != "player-user" {
			t.Fatalf("userId = %v, want the bound player-user", forwarded["userId"])
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the module never received the forwarded message")
	}
}

func TestRemoteRequestForwardsStartEncounterTokensAsTokenUuids(t *testing.T) {
	db := newTunnelDB(t)
	ctx := context.Background()

	token := &model.ConnectionToken{UserID: 5, TokenHash: "hash-encounter", Name: "Encounter module"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	registerSource(t, db, 5, "fvtt_enc_source", "fvtt_enc_target", model.ScopeEncounterManage, 0)
	registerTarget(t, db, 5, "fvtt_enc_target", false)

	manager := NewClientManager(nil, "test")
	target := tunnelClient("fvtt_enc_target", 0)
	manager.mu.Lock()
	manager.clients["fvtt_enc_target"] = target
	manager.mu.Unlock()

	cfg := RemoteRequestConfig{Manager: manager, Pending: NewPendingRequests(), DB: db}
	source := tunnelClient("fvtt_enc_source", token.ID)

	done := make(chan struct{})
	go func() {
		defer close(done)
		handleRemoteRequest(cfg, source, map[string]any{
			"requestId":      "src-enc",
			"targetClientId": "fvtt_enc_target",
			"action":         "start-encounter",
			"payload": map[string]any{
				"tokens":            []any{encounterTokenUUID},
				"startWithSelected": false,
			},
		})
	}()

	var forwarded map[string]any
	select {
	case raw := <-target.sendCh:
		if err := json.Unmarshal(raw, &forwarded); err != nil {
			t.Fatalf("unmarshal forwarded: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("nothing forwarded to target")
	}
	assertTokenUuidsOnly(t, forwarded)
	if _, ok := forwarded["userId"]; ok {
		t.Fatalf("the tunnel must not forward a userId: %v", forwarded)
	}

	relayID, _ := forwarded["requestId"].(string)
	cfg.Pending.ResolveRaw(relayID, 200, []byte(`{"requestId":"`+relayID+`","type":"start-encounter-result"}`))
	<-done
	if resp := remoteResponse(t, source); resp["success"] != true {
		t.Fatalf("success = %v (error %v)", resp["success"], resp["error"])
	}
}
