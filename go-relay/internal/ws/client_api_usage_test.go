package ws

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// usageGate stands in for the usage limits of the relay.
type usageGate struct {
	mu     sync.Mutex
	keys   []string
	refuse atomic.Bool
}

func (g *usageGate) track(apiKey string) *UsageRefusal {
	g.mu.Lock()
	g.keys = append(g.keys, apiKey)
	g.mu.Unlock()
	if g.refuse.Load() {
		return &UsageRefusal{Error: "Per-minute request limit of this API key reached. Try again in 2 s.", RetryAfterSeconds: 2}
	}
	return nil
}

func (g *usageGate) calls() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.keys...)
}

// TestClientAPIAppliesTheUsageLimitsToRequestActions: a request action goes
// through the usage gate, and a ping and a subscription do not. A refused
// action gets a result with the error and the retry time, goes to no module,
// writes no audit row, and the connection stays open.
func TestClientAPIAppliesTheUsageLimitsToRequestActions(t *testing.T) {
	gate := &usageGate{}
	audit := &auditCapture{}
	validation := scopedValidation(model.ScopeWorldInfo, model.ScopeEventsSubscribe)
	rig := newClientAPIRigWithConfig(t, "ws-usage-world", validation,
		&ClientAPIConfig{TrackUsage: gate.track, Audit: audit.record})

	// Messages that are not request actions do not count.
	gate.refuse.Store(true)
	if err := rig.consumer.WriteJSON(map[string]any{"type": "ping", "requestId": "p1"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["type"] != "pong" {
		t.Fatalf("reply to the ping = %v", got)
	}
	if err := rig.consumer.WriteJSON(map[string]any{"type": "subscribe", "channel": "chat-events", "requestId": "s1"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["type"] != "subscribed" {
		t.Fatalf("reply to the subscription = %v", got)
	}
	if err := rig.consumer.WriteJSON(map[string]any{"type": "no-such-action", "requestId": "u1"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["type"] != "error" {
		t.Fatalf("reply to the unknown type = %v", got)
	}
	if calls := gate.calls(); len(calls) != 0 {
		t.Fatalf("the usage gate ran %d times for messages that are not request actions", len(calls))
	}

	// A refused request action.
	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r1"}); err != nil {
		t.Fatal(err)
	}
	got := rig.read(t)
	if got["type"] != "world-info-result" || got["requestId"] != "r1" {
		t.Fatalf("refusal = %v, want a world-info-result for r1", got)
	}
	if msg, _ := got["error"].(string); msg == "" {
		t.Fatalf("the refusal has no error: %v", got)
	}
	if got["retryAfter"] != float64(2) {
		t.Fatalf("retryAfter = %v, want 2", got["retryAfter"])
	}
	// The gate gets the scoped key of the connection. The buckets and the
	// counters of the HTTP API have that key, not the account, as their key.
	if calls := gate.calls(); len(calls) != 1 || calls[0] != "a-token" {
		t.Fatalf("the usage gate got %v, want one call with the scoped key", calls)
	}

	// The connection is open, and the next action goes to the module.
	gate.refuse.Store(false)
	if err := rig.consumer.WriteJSON(map[string]any{"type": "world-info", "requestId": "r2"}); err != nil {
		t.Fatal(err)
	}
	select {
	case forwarded := <-rig.forwards:
		rig.pending.Resolve(forwarded["requestId"].(string), 200, map[string]any{"world": "w"})
	case <-time.After(3 * time.Second):
		t.Fatal("the action after the refusal did not reach the module")
	}
	if got := rig.read(t); got["type"] != "world-info-result" || got["requestId"] != "r2" || got["error"] != nil {
		t.Fatalf("result of r2 = %v", got)
	}

	// One audit row: the action that went through. The refused action was the
	// only other one, thus it reached no module and wrote no row.
	calls := audit.wait(t, 1)
	time.Sleep(50 * time.Millisecond)
	audit.mu.Lock()
	n := len(audit.calls)
	audit.mu.Unlock()
	if n != 1 || calls[0].Status != 200 {
		t.Fatalf("%d audit calls (first %+v), want 1 with status 200", n, calls[0])
	}
	select {
	case extra := <-rig.forwards:
		t.Fatalf("the refused action reached the module: %v", extra)
	default:
	}
}

// removalSSEManager counts the subscriptions that were removed.
type removalSSEManager struct {
	removed atomic.Int32
}

func (m *removalSSEManager) AddWSEventFunc(_, _, _ string, _ func(data any) bool) (func(), bool) {
	return func() { m.removed.Add(1) }, true
}

// TestClientAPISubscriptionsEndAtAMonthlyLimit: an SSE stream ends when its key
// or its account reaches a monthly limit. A subscription on /ws/api must end
// too, with a message that tells why, and a new subscription must not start.
// The connection stays open.
func TestClientAPISubscriptionsEndAtAMonthlyLimit(t *testing.T) {
	const limitMessage = "Monthly API request limit reached"
	var atLimit atomic.Bool
	sse := &removalSSEManager{}
	validation := scopedValidation(model.ScopeEventsSubscribe)
	rig := newClientAPIRigWithConfig(t, "ws-monthly-world", validation, &ClientAPIConfig{
		SSEManager:         sse,
		RevalidateInterval: 20 * time.Millisecond,
		MonthlyLimitReached: func(string) string {
			if atLimit.Load() {
				return limitMessage
			}
			return ""
		},
	})

	if err := rig.consumer.WriteJSON(map[string]any{"type": "subscribe", "channel": "chat-events", "requestId": "s1"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["type"] != "subscribed" {
		t.Fatalf("reply to the subscription = %v", got)
	}
	// Some checks run under the limit. The subscription must stay.
	time.Sleep(80 * time.Millisecond)
	if n := sse.removed.Load(); n != 0 {
		t.Fatalf("%d subscriptions were removed under the limit", n)
	}

	atLimit.Store(true)
	got := rig.read(t)
	if got["type"] != "unsubscribed" || got["channel"] != "chat-events" || got["error"] != limitMessage {
		t.Fatalf("message at the limit = %v, want unsubscribed for chat-events with the limit message", got)
	}
	if n := sse.removed.Load(); n != 1 {
		t.Fatalf("%d subscriptions were removed at the limit, want 1", n)
	}

	if err := rig.consumer.WriteJSON(map[string]any{"type": "subscribe", "channel": "roll-events", "requestId": "s2"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["type"] != "error" || got["error"] != limitMessage || got["requestId"] != "s2" {
		t.Fatalf("reply to a subscription at the limit = %v, want the limit message", got)
	}

	if err := rig.consumer.WriteJSON(map[string]any{"type": "ping", "requestId": "p1"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["type"] != "pong" {
		t.Fatalf("the connection did not stay open: %v", got)
	}
}

// TestClientAPIRefusesAnInteractiveSessionStartAtALimit: the start of an
// interactive session goes through the usage gate as one request. A refused
// start gets an error with the retry time, and the connection stays open.
func TestClientAPIRefusesAnInteractiveSessionStartAtALimit(t *testing.T) {
	gate := &usageGate{}
	validation := scopedValidation(model.ScopeWorldInfo, model.ScopeEventsSubscribe)
	rig := newClientAPIRigWithConfig(t, "ws-usage-interactive", validation,
		&ClientAPIConfig{TrackUsage: gate.track})

	gate.refuse.Store(true)
	if err := rig.consumer.WriteJSON(map[string]any{"type": "interactive-session-start", "requestId": "i1"}); err != nil {
		t.Fatal(err)
	}
	got := rig.read(t)
	if got["type"] != "interactive-session-error" || got["requestId"] != "i1" || got["retryAfter"] != float64(2) {
		t.Fatalf("answer to a refused session start = %v", got)
	}
	if calls := gate.calls(); len(calls) != 1 {
		t.Fatalf("the usage gate got %d calls, want 1", len(calls))
	}

	if err := rig.consumer.WriteJSON(map[string]any{"type": "ping", "requestId": "p1"}); err != nil {
		t.Fatal(err)
	}
	if got := rig.read(t); got["type"] != "pong" {
		t.Fatalf("answer to the ping after the refusal = %v", got)
	}
}
