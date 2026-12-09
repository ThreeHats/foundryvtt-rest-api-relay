package ws

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/gorilla/websocket"
)

func TestParseFeatures(t *testing.T) {
	cases := []struct {
		name, raw string
		want      bool
	}{
		{"absent", "", false},
		{"chunked", FeatureUploadChunk, true},
		{"in a list", "other-v2, " + FeatureUploadChunk, true},
		{"unknown name only", "upload-chunk-v2,other", false},
		{"over 256 characters", FeatureUploadChunk + "," + strings.Repeat("x", 257), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			set := ParseFeatures(c.raw)
			if set[FeatureUploadChunk] != c.want {
				t.Fatalf("set = %v, want %s %v", set, FeatureUploadChunk, c.want)
			}
			if len(set) > 1 {
				t.Fatalf("set keeps an unknown name: %v", set)
			}
		})
	}
}

// dialRelayWorld connects a fake module to /relay with the given extra query
// and gives the socket and the registered Client.
func dialRelayWorld(t *testing.T, m *ClientManager, query string) (*websocket.Conn, *Client) {
	t.Helper()
	srv := httptest.NewServer(HandleRelayConnection(m, &RelayConfig{
		PingInterval: time.Minute,
		ValidateConnectionToken: func(string) (string, string, string, int64, string, error) {
			return "acct", "", "token", 7, "fvtt_features", nil
		},
	}))
	t.Cleanup(srv.Close)
	conn, _, err := websocket.DefaultDialer.Dial(
		"ws"+strings.TrimPrefix(srv.URL, "http")+"/relay?id=fvtt_features"+query, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.WriteJSON(map[string]any{"type": "auth", "token": "a-token"}); err != nil {
		t.Fatalf("auth send failed: %v", err)
	}
	var reply map[string]any
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if err := conn.ReadJSON(&reply); err != nil || reply["type"] != "auth-success" {
		t.Fatalf("auth reply = %v, %v", reply, err)
	}
	// The client registers after the auth-success reply.
	deadline := time.Now().Add(2 * time.Second)
	client := m.GetClient("fvtt_features")
	for client == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
		client = m.GetClient("fvtt_features")
	}
	if client == nil {
		t.Fatal("client not registered")
	}
	return conn, client
}

// TestRelayConnectionReadsFeatures: the features query param of /relay ends
// up on the Client.
func TestRelayConnectionReadsFeatures(t *testing.T) {
	for _, c := range []struct {
		query string
		want  bool
	}{
		{"&features=" + FeatureUploadChunk, true},
		{"&features=unknown", false},
		{"", false},
	} {
		t.Run(c.query, func(t *testing.T) {
			_, client := dialRelayWorld(t, NewClientManager(nil, "features-test"), c.query)
			if got := client.HasFeature(FeatureUploadChunk); got != c.want {
				t.Fatalf("query %q: HasFeature = %v, want %v", c.query, got, c.want)
			}
		})
	}
}

// TestRelayDisconnectClosesDone: when the module socket closes, the Done
// channel of the Client closes, thus a running chunked upload stops.
func TestRelayDisconnectClosesDone(t *testing.T) {
	conn, client := dialRelayWorld(t, NewClientManager(nil, "features-test"), "&features="+FeatureUploadChunk)
	conn.Close()
	select {
	case <-client.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("Done did not close after the module socket closed")
	}
}

// TestCleanupStaleMarksExpired: a response from the cleanup is marked, thus
// a handler can tell it from a module answer.
func TestCleanupStaleMarksExpired(t *testing.T) {
	p := NewPendingRequests()
	ch := make(chan *WSResponse, 1)
	p.Store("expire-me", &PendingRequest{ResponseCh: ch, Timestamp: time.Now().Add(-time.Minute), MaxAge: time.Second})
	p.CleanupStale(time.Hour)
	select {
	case resp := <-ch:
		if !resp.Expired || resp.StatusCode != 408 {
			t.Fatalf("response = %+v", resp)
		}
	default:
		t.Fatal("no response from the cleanup")
	}
}

// TestChunkMessagesAreNotClientActions: /ws/api and the cross-world tunnel
// refuse the relay-internal chunk messages as unknown actions.
func TestChunkMessagesAreNotClientActions(t *testing.T) {
	policy := &clientKeyPolicy{principal: PrincipalScopedKey, scopes: model.AllScopes}
	for _, action := range []string{"upload-file-chunk", "upload-file-abort"} {
		if _, known := model.ScopeForAction(action); known {
			t.Fatalf("%s has a scope, thus the tunnel accepts it", action)
		}
		if why := policy.permits(action); !strings.Contains(why, "no scope mapping") {
			t.Fatalf("%s: permits = %q", action, why)
		}
	}
}
