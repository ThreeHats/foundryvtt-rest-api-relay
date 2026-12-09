package server

import (
	"encoding/json"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
)

// TestWebhookNeedsCrossesInstancesWithoutFlyAllocID proves two self-hosted
// replicas exchange webhook-needs broadcasts. Both carry the same InstanceID
// ("local") outside Fly.io, so an origin check on that value made every
// replica discard its peers' messages as its own, silencing exactly the
// deployment the channel exists for.
func TestWebhookNeedsCrossesInstancesWithoutFlyAllocID(t *testing.T) {
	// An empty value reads as "not set" everywhere in config.
	t.Setenv("FLY_ALLOC_ID", "")
	cfgA, cfgB := config.Load(), config.Load()

	if cfgA.InstanceID() != cfgB.InstanceID() {
		t.Fatalf("test premise broken: InstanceID differs (%q vs %q)", cfgA.InstanceID(), cfgB.InstanceID())
	}
	if cfgA.NodeID == "" || cfgA.NodeID == cfgB.NodeID {
		t.Fatalf("each instance needs its own NodeID, got %q and %q", cfgA.NodeID, cfgB.NodeID)
	}

	a, b := &Server{cfg: cfgA}, &Server{cfg: cfgB}

	fromA, err := json.Marshal(webhookNeedsMsg{UserID: 42, Origin: cfgA.NodeID})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// B applies its peer's broadcast.
	userID, ok := b.webhookNeedsFromPeer(string(fromA))
	if !ok || userID != 42 {
		t.Fatalf("peer broadcast dropped: userID=%d ok=%v", userID, ok)
	}

	// A still ignores the echo of its own broadcast: it resynced locally at
	// publish time.
	if _, ok := a.webhookNeedsFromPeer(string(fromA)); ok {
		t.Error("an instance applied its own broadcast a second time")
	}

	// Malformed and userless payloads are dropped.
	for _, payload := range []string{"", "{", `{"userId":0,"origin":"other"}`} {
		if _, ok := b.webhookNeedsFromPeer(payload); ok {
			t.Errorf("payload %q should be dropped", payload)
		}
	}
}

// TestNodeIDPrefersFlyAllocID keeps the Fly.io identity: the allocation ID is
// stable for the machine, so a restarted instance keeps the same origin.
func TestNodeIDPrefersFlyAllocID(t *testing.T) {
	t.Setenv("FLY_ALLOC_ID", "alloc-123")
	cfg := config.Load()
	if cfg.NodeID != "alloc-123" {
		t.Errorf("NodeID = %q, want the FLY_ALLOC_ID value", cfg.NodeID)
	}
}
