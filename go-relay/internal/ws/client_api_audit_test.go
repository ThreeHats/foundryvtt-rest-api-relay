package ws

import (
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

type auditCapture struct {
	mu    sync.Mutex
	calls []ClientAPICall
}

func (c *auditCapture) record(call ClientAPICall) {
	c.mu.Lock()
	c.calls = append(c.calls, call)
	c.mu.Unlock()
}

func (c *auditCapture) wait(t *testing.T, n int) []ClientAPICall {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		c.mu.Lock()
		got := append([]ClientAPICall(nil), c.calls...)
		c.mu.Unlock()
		if len(got) >= n {
			return got
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d audit calls, want %d: %+v", len(got), n, got)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestClientAPIAuditsEachRequestAction: each request action on /ws/api gives
// one audit call, as each HTTP call gives one audit row. A sent action gets
// the status of the module answer, and a refused action gets the status of the
// refusal.
func TestClientAPIAuditsEachRequestAction(t *testing.T) {
	capture := &auditCapture{}
	validation := scopedValidation(model.ScopeWorldInfo)
	validation.ScopedKeyID = 9
	rig := newClientAPIRigWithConfig(t, "ws-audit-world", validation, &ClientAPIConfig{Audit: capture.record})

	// A sent action that the module answers.
	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r1"}); err != nil {
		t.Fatal(err)
	}
	var forwarded map[string]any
	select {
	case forwarded = <-rig.forwards:
	case <-time.After(3 * time.Second):
		t.Fatal("the module got no request")
	}
	internalID, _ := forwarded["requestId"].(string)
	rig.pending.Resolve(internalID, http.StatusOK, map[string]any{"world": "w"})
	if got := rig.read(t); got["type"] != "world-info-result" {
		t.Fatalf("reply = %v", got)
	}
	calls := capture.wait(t, 1)
	want := ClientAPICall{Action: "world-info", UserID: 7, APIKeyID: 9, KeyPrefix: "a-token", ClientID: "ws-audit-world", Status: http.StatusOK}
	got := calls[0]
	got.Latency = 0
	if got != want {
		t.Errorf("audit call = %+v, want %+v", got, want)
	}

	// An action outside the scopes of the key.
	if err := rig.consumer.WriteJSON(map[string]any{"type": "execute-js", "requestId": "r2", "script": "return 1"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["error"] == nil {
		t.Fatalf("want a refusal, got %v", got)
	}
	calls = capture.wait(t, 2)
	if calls[1].Action != "execute-js" || calls[1].Status != http.StatusForbidden {
		t.Errorf("audit call of the refusal = %+v, want execute-js with 403", calls[1])
	}

	// A message that is not a request action gives no audit call.
	if err := rig.consumer.WriteJSON(map[string]any{"type": "ping", "requestId": "r3"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["type"] != "pong" {
		t.Fatalf("reply = %v", got)
	}
	time.Sleep(50 * time.Millisecond)
	capture.mu.Lock()
	defer capture.mu.Unlock()
	if len(capture.calls) != 2 {
		t.Errorf("%d audit calls, want 2: %+v", len(capture.calls), capture.calls)
	}
}
