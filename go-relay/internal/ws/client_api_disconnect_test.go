package ws

import (
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	dto "github.com/prometheus/client_model/go"
)

// TestClientAPIRequestEndsWhenTheModuleDisconnects: a request in flight gets
// its error result when the module socket closes. It must not wait for the
// 30 s timer, which also holds a request slot of the consumer.
func TestClientAPIRequestEndsWhenTheModuleDisconnects(t *testing.T) {
	rig := newClientAPIRig(t, "ws-gone-world", scopedValidation(model.ScopeWorldInfo))

	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r1"}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-rig.forwards:
	case <-time.After(3 * time.Second):
		t.Fatal("the module got no request")
	}

	rig.mgr.GetClient("ws-gone-world").Disconnect()

	got := rig.read(t) // fails after 3 s
	if got["type"] != "world-info-result" || got["requestId"] != "r1" || got["error"] != "Foundry client disconnected" {
		t.Fatalf("reply = %v, want the disconnect error for r1", got)
	}
	if n := rig.pending.Count(); n != 0 {
		t.Errorf("%d pending entries stay after the disconnect", n)
	}
}

// TestSameIPEvictionKeepsTheConnectionGauge: a reconnect from the same address
// replaces the old client. The gauge must count one connection, not two.
func TestSameIPEvictionKeepsTheConnectionGauge(t *testing.T) {
	mgr := NewClientManager(nil, "gauge-test")
	gauge := func() float64 {
		var m dto.Metric
		if err := metrics.WSConnectionsActive.Write(&m); err != nil {
			t.Fatal(err)
		}
		return m.GetGauge().GetValue()
	}
	before := gauge()

	connectFoundryClient(t, mgr, "gauge-world", "acct-gauge")
	first := mgr.GetClient("gauge-world")
	connectFoundryClient(t, mgr, "gauge-world", "acct-gauge")
	deadline := time.Now().Add(2 * time.Second)
	for mgr.GetClient("gauge-world") == first {
		if time.Now().After(deadline) {
			t.Fatal("the reconnect did not replace the first client")
		}
		time.Sleep(5 * time.Millisecond)
	}

	// AddClient raises the gauge after the client is in the map.
	time.Sleep(100 * time.Millisecond)
	if got := gauge() - before; got != 1 {
		t.Errorf("the gauge rose by %v for one world, want 1", got)
	}
}
