package server

import (
	"net/http"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

func TestClientAPIAuditEntry(t *testing.T) {
	e := clientAPIAuditEntry(ws.ClientAPICall{
		Action: "execute-js", UserID: 42, APIKeyID: 9, KeyPrefix: "abcd1234",
		ClientID: "fvtt_x", Status: http.StatusForbidden, Latency: 1500 * time.Millisecond,
	})
	if e.UserID != 42 || !e.KeyID.Valid || e.KeyID.Int64 != 9 || e.KeyPrefix != "abcd1234" {
		t.Errorf("identity fields = %+v", e)
	}
	if e.Method != "WS" || e.Path != "/ws/api" {
		t.Errorf("method %q and path %q, want WS and /ws/api", e.Method, e.Path)
	}
	if !e.Action.Valid || e.Action.String != "execute-js" || !e.ClientID.Valid || e.ClientID.String != "fvtt_x" {
		t.Errorf("action and client = %+v", e)
	}
	if e.Status != http.StatusForbidden || e.LatencyMs != 1500 {
		t.Errorf("status %d and latency %d, want 403 and 1500", e.Status, e.LatencyMs)
	}
}
