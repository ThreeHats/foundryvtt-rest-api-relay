package ws

import (
	"fmt"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestClientAPIRefusedRequestNeverReachesFoundry fills the 100 response slots
// of one connection. The next request gets the refusal, and the module never
// sees it: a refusal after Send would run the action with no reply.
func TestClientAPIRefusedRequestNeverReachesFoundry(t *testing.T) {
	rig := newClientAPIRig(t, "ws-concurrency-world", scopedValidation(model.ScopeWorldInfo))
	const slots = 100

	for i := range slots {
		if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": fmt.Sprintf("r%d", i)}); err != nil {
			t.Fatalf("send %d failed: %v", i, err)
		}
		select {
		case <-rig.forwards:
		case <-time.After(3 * time.Second):
			t.Fatalf("request %d never reached the module", i)
		}
	}

	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "over"}); err != nil {
		t.Fatalf("send failed: %v", err)
	}
	got := rig.read(t)
	if got["requestId"] != "over" || got["error"] != "Too many concurrent requests; try again shortly" {
		t.Fatalf("reply = %v, want the concurrency refusal", got)
	}

	select {
	case m := <-rig.forwards:
		t.Fatalf("the refused request reached the module: %v", m)
	case <-time.After(300 * time.Millisecond):
	}
}
