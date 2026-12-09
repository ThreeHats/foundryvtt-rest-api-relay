package ws

// handleRemoteRequest's validation ladder. The integration suite cannot reach
// it: the API-key WS surface rejects the remote-request message type before
// the handler runs, so this is the only coverage these branches have.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func newTunnelDB(t *testing.T) *database.DB {
	t.Helper()
	resetRateBuckets(t)
	t.Setenv("SQLITE_PATH", filepath.Join(t.TempDir(), "tunnel.db"))
	db, err := database.New(&config.Config{DBType: "sqlite"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// tunnelAccount is the account of every client that tunnelClient builds.
const tunnelAccount = "tunnel-account-hash"

// tunnelClient builds a Client without a websocket; Send lands on sendCh.
func tunnelClient(id string, tokenID int64) *Client {
	return &Client{
		id:                id,
		apiKey:            tunnelAccount,
		connectionTokenID: tokenID,
		connected:         true,
		sendCh:            make(chan []byte, 16),
		done:              make(chan struct{}),
	}
}

func remoteResponse(t *testing.T, c *Client) map[string]any {
	t.Helper()
	select {
	case raw := <-c.sendCh:
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		return out
	case <-time.After(3 * time.Second):
		t.Fatal("no remote-response sent")
		return nil
	}
}

func expectRejection(t *testing.T, resp map[string]any, errSubstring string) {
	t.Helper()
	if resp["type"] != "remote-response" {
		t.Fatalf("type = %v, want remote-response", resp["type"])
	}
	if resp["success"] != false {
		t.Fatalf("success = %v, want false", resp["success"])
	}
	errMsg, _ := resp["error"].(string)
	if !strings.Contains(errMsg, errSubstring) {
		t.Fatalf("error %q does not contain %q", errMsg, errSubstring)
	}
}

func TestHandleRemoteRequestValidation(t *testing.T) {
	db := newTunnelDB(t)
	ctx := context.Background()

	// One registered source world holding entity:read against fvtt_target.
	token := &model.ConnectionToken{UserID: 1, TokenHash: "hash-src", Name: "Source module"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	registerSource(t, db, 1, "fvtt_source", "fvtt_target", "entity:read", 0)

	cfg := RemoteRequestConfig{
		Manager: NewClientManager(nil, "test"),
		Pending: NewPendingRequests(),
		DB:      db,
	}
	// "get" requires entity:read; "create" requires entity:write.
	valid := func() map[string]any {
		return map[string]any{
			"requestId":      "req-1",
			"targetClientId": "fvtt_target",
			"action":         "get",
		}
	}

	run := func(source *Client, msg map[string]any) map[string]any {
		handleRemoteRequest(cfg, source, msg)
		return remoteResponse(t, source)
	}

	t.Run("missing required fields", func(t *testing.T) {
		source := tunnelClient("fvtt_source", token.ID)
		msg := valid()
		delete(msg, "targetClientId")
		expectRejection(t, run(source, msg), "missing required fields")
	})

	t.Run("api-key source has no connection token", func(t *testing.T) {
		source := tunnelClient("fvtt_source", 0)
		expectRejection(t, run(source, valid()), "connection-token-authenticated")
	})

	t.Run("token not in database", func(t *testing.T) {
		source := tunnelClient("fvtt_source", 99999)
		expectRejection(t, run(source, valid()), "source token not found")
	})

	t.Run("source world not registered", func(t *testing.T) {
		source := tunnelClient("fvtt_unregistered", token.ID)
		expectRejection(t, run(source, valid()), "source world not registered")
	})

	t.Run("self-target rejected", func(t *testing.T) {
		source := tunnelClient("fvtt_source", token.ID)
		msg := valid()
		msg["targetClientId"] = "fvtt_source"
		expectRejection(t, run(source, msg), "source world itself")
	})

	t.Run("target not in allow list", func(t *testing.T) {
		source := tunnelClient("fvtt_source", token.ID)
		msg := valid()
		msg["targetClientId"] = "fvtt_other"
		expectRejection(t, run(source, msg), "not in allowed clients")
	})

	t.Run("unknown action", func(t *testing.T) {
		source := tunnelClient("fvtt_source", token.ID)
		msg := valid()
		msg["action"] = "no-such-action"
		expectRejection(t, run(source, msg), "not exposed via remote-request")
	})

	t.Run("scope not granted", func(t *testing.T) {
		source := tunnelClient("fvtt_source", token.ID)
		msg := valid()
		msg["action"] = "create" // needs entity:write; source holds entity:read
		expectRejection(t, run(source, msg), "not granted to source world")
	})

	t.Run("target not owned by account", func(t *testing.T) {
		// fvtt_target passes the allow-list but has no KnownClient row.
		source := tunnelClient("fvtt_source", token.ID)
		expectRejection(t, run(source, valid()), "target not owned by source account")
	})

	t.Run("target offline without autoStart", func(t *testing.T) {
		registerTarget(t, db, 1, "fvtt_target", false)
		source := tunnelClient("fvtt_source", token.ID)
		expectRejection(t, run(source, valid()), "set autoStartIfOffline:true")
	})

	t.Run("auto-start not enabled for target", func(t *testing.T) {
		source := tunnelClient("fvtt_source", token.ID)
		msg := valid()
		msg["autoStartIfOffline"] = true
		expectRejection(t, run(source, msg), "auto-start not enabled")
	})

	t.Run("headless worker unavailable", func(t *testing.T) {
		registerTarget(t, db, 1, "fvtt_target", true)
		source := tunnelClient("fvtt_source", token.ID)
		msg := valid()
		msg["autoStartIfOffline"] = true
		expectRejection(t, run(source, msg), "headless worker not available")
	})
}

// registerSource registers a world and grants its cross-world permissions.
// Upsert alone is not enough: it never writes the permission columns, which
// only SetCrossWorldSettings touches.
func registerSource(t *testing.T, db *database.DB, userID int64, clientID, allowedTargets, scopes string, perHour int) *model.KnownClient {
	t.Helper()
	ctx := context.Background()
	kc := &model.KnownClient{UserID: userID, ClientID: clientID}
	if err := db.KnownClientStore().Upsert(ctx, kc); err != nil {
		t.Fatalf("upsert source: %v", err)
	}
	if err := db.KnownClientStore().SetCrossWorldSettings(ctx,
		kc.ID,
		sql.NullString{String: allowedTargets, Valid: true},
		sql.NullString{String: scopes, Valid: true},
		perHour,
	); err != nil {
		t.Fatalf("set cross-world settings: %v", err)
	}
	return kc
}

// registerTarget registers a target world. Like the permission columns,
// autoStartOnRemoteRequest is not written by Upsert and needs its own setter.
func registerTarget(t *testing.T, db *database.DB, userID int64, clientID string, autoStart bool) {
	t.Helper()
	ctx := context.Background()
	if err := db.KnownClientStore().Upsert(ctx, &model.KnownClient{UserID: userID, ClientID: clientID}); err != nil {
		t.Fatalf("upsert target: %v", err)
	}
	// Re-fetch: Upsert's conflict path does not report the row id.
	kc, err := db.KnownClientStore().FindByClientID(ctx, userID, clientID)
	if err != nil || kc == nil {
		t.Fatalf("find target: %v", err)
	}
	if err := db.KnownClientStore().SetAutoStartOnRemoteRequest(ctx, kc.ID, autoStart); err != nil {
		t.Fatalf("set auto-start: %v", err)
	}
}

func TestHandleRemoteRequestRateLimit(t *testing.T) {
	db := newTunnelDB(t)
	ctx := context.Background()

	token := &model.ConnectionToken{UserID: 2, TokenHash: "hash-rate", Name: "Rate module"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	registerSource(t, db, 2, "fvtt_rate_source", "*", "entity:read", 1)

	cfg := RemoteRequestConfig{Manager: NewClientManager(nil, "test"), Pending: NewPendingRequests(), DB: db}
	msg := func() map[string]any {
		return map[string]any{
			"requestId":      "req-rate",
			"targetClientId": "fvtt_rate_target",
			"action":         "get",
		}
	}

	// First call consumes the hour's budget (it fails later, on ownership).
	source := tunnelClient("fvtt_rate_source", token.ID)
	handleRemoteRequest(cfg, source, msg())
	expectRejection(t, remoteResponse(t, source), "target not owned")

	handleRemoteRequest(cfg, source, msg())
	expectRejection(t, remoteResponse(t, source), "rate limit exceeded")
}

// The tunnel's forward path: message reaches the target with a relay-minted
// requestId, and the target's result is returned with that id stripped.
func TestHandleRemoteRequestForwardsToTarget(t *testing.T) {
	db := newTunnelDB(t)
	ctx := context.Background()

	token := &model.ConnectionToken{UserID: 3, TokenHash: "hash-fwd", Name: "Forward module"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	registerSource(t, db, 3, "fvtt_fwd_source", "fvtt_fwd_target", "entity:read", 0)
	registerTarget(t, db, 3, "fvtt_fwd_target", false)

	manager := NewClientManager(nil, "test")
	target := tunnelClient("fvtt_fwd_target", 0)
	manager.mu.Lock()
	manager.clients["fvtt_fwd_target"] = target
	manager.mu.Unlock()

	cfg := RemoteRequestConfig{Manager: manager, Pending: NewPendingRequests(), DB: db}
	source := tunnelClient("fvtt_fwd_source", token.ID)

	done := make(chan struct{})
	go func() {
		defer close(done)
		handleRemoteRequest(cfg, source, map[string]any{
			"requestId":      "src-42",
			"targetClientId": "fvtt_fwd_target",
			"action":         "get",
			"payload": map[string]any{
				"uuid":    "Actor.abc",
				"userId":  "smuggled-gm",
				"_scopes": []any{"*"},
			},
		})
	}()

	// The target sees the action with the payload and a relay requestId.
	var forwarded map[string]any
	var forwardedRaw []byte
	select {
	case forwardedRaw = <-target.sendCh:
		if err := json.Unmarshal(forwardedRaw, &forwarded); err != nil {
			t.Fatalf("unmarshal forwarded: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("nothing forwarded to target")
	}
	if forwarded["type"] != "get" || forwarded["uuid"] != "Actor.abc" {
		t.Fatalf("forwarded = %v", forwarded)
	}
	relayID, _ := forwarded["requestId"].(string)
	if relayID == "" || relayID == "src-42" {
		t.Fatalf("relay requestId = %q, want a fresh internal id", relayID)
	}
	if _, ok := forwarded["userId"]; ok {
		t.Fatalf("caller-supplied userId must be stripped: %v", forwarded)
	}
	scopes, _ := forwarded["_scopes"].([]any)
	if len(scopes) != 1 || scopes[0] != "entity:read" {
		t.Fatalf("_scopes = %v, want the source world's granted remoteScopes", forwarded["_scopes"])
	}
	// A list, never null: an absent _scopes means "every scope" to the module.
	if !strings.Contains(string(forwardedRaw), `"_scopes":[`) {
		t.Fatalf("_scopes must marshal as a list: %s", forwardedRaw)
	}

	// Answer as the target would.
	cfg.Pending.ResolveRaw(relayID, 200, []byte(`{"requestId":"`+relayID+`","type":"get-result","name":"Akra"}`))
	<-done

	resp := remoteResponse(t, source)
	if resp["success"] != true {
		t.Fatalf("success = %v (error %v)", resp["success"], resp["error"])
	}
	data, _ := resp["data"].(map[string]any)
	if data["name"] != "Akra" {
		t.Fatalf("data = %v", data)
	}
	if _, leaked := data["requestId"]; leaked {
		t.Fatal("relay-internal requestId leaked to the source")
	}
	if resp["requestId"] != "src-42" {
		t.Fatalf("requestId = %v, want the source's own", resp["requestId"])
	}
}

func TestCheckRemoteRequestRateWindow(t *testing.T) {
	resetRateBuckets(t)
	const tokenID = 987654
	if !checkRemoteRequestRate(tokenID, 2) || !checkRemoteRequestRate(tokenID, 2) {
		t.Fatal("first two requests should pass")
	}
	if checkRemoteRequestRate(tokenID, 2) {
		t.Fatal("third request should be limited")
	}
	// An expired window resets the budget.
	rateBucketsMu.Lock()
	rateBuckets[tokenID].windowStart = time.Now().Add(-2 * time.Hour)
	rateBucketsMu.Unlock()
	if !checkRemoteRequestRate(tokenID, 2) {
		t.Fatal("new window should pass")
	}
}

func TestRateBucketsPruned(t *testing.T) {
	resetRateBuckets(t)
	rateBucketsMu.Lock()
	rateBuckets[111] = &rateBucket{count: 1, windowStart: time.Now().Add(-2 * time.Hour)}
	rateBuckets[222] = &rateBucket{count: 1, windowStart: time.Now()}
	rateBucketsSweptAt = time.Time{} // force the sweep on the next check
	rateBucketsMu.Unlock()

	checkRemoteRequestRate(333, 5)

	rateBucketsMu.Lock()
	defer rateBucketsMu.Unlock()
	if _, ok := rateBuckets[111]; ok {
		t.Fatal("expired bucket must be pruned")
	}
	if _, ok := rateBuckets[222]; !ok {
		t.Fatal("live bucket must survive the sweep")
	}
}

// TestRemoteRequestAppliesActionParamRules is the fourth dispatcher's share of
// the parameter registry. The fog endpoints repaint a scene-size image per
// entry, thus the cap is a resource limit and must hold on every transport.
func TestRemoteRequestAppliesActionParamRules(t *testing.T) {
	db := newTunnelDB(t)
	ctx := context.Background()

	token := &model.ConnectionToken{UserID: 4, TokenHash: "hash-params", Name: "Params module"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	registerSource(t, db, 4, "fvtt_param_source", "fvtt_param_target", "canvas:write,execute-js", 0)
	registerTarget(t, db, 4, "fvtt_param_target", false)

	cfg := RemoteRequestConfig{Manager: NewClientManager(nil, "test"), Pending: NewPendingRequests(), DB: db}

	t.Run("fog users over the cap", func(t *testing.T) {
		users := make([]any, model.MaxFogUsers+1)
		for i := range users {
			users[i] = fmt.Sprintf("user-%d", i)
		}
		source := tunnelClient("fvtt_param_source", token.ID)
		handleRemoteRequest(cfg, source, map[string]any{
			"requestId":      "req-fog",
			"targetClientId": "fvtt_param_target",
			"action":         "fog-reveal",
			"payload":        map[string]any{"users": users},
		})
		expectRejection(t, remoteResponse(t, source), "entries or less")
	})

	t.Run("script blocklist", func(t *testing.T) {
		source := tunnelClient("fvtt_param_source", token.ID)
		handleRemoteRequest(cfg, source, map[string]any{
			"requestId":      "req-js",
			"targetClientId": "fvtt_param_target",
			"action":         "execute-js",
			"payload":        map[string]any{"script": "document.cookie"},
		})
		expectRejection(t, remoteResponse(t, source), "forbidden patterns")
	})
}

// TestRemoteRequestBindsTokenToClientID: the tunnel reads its authorization
// from the claimed clientId, thus a paired token must not act as another world.
func TestRemoteRequestBindsTokenToClientID(t *testing.T) {
	db := newTunnelDB(t)
	ctx := context.Background()

	// The token is paired with the low-privilege world.
	token := &model.ConnectionToken{
		UserID: 5, TokenHash: "hash-bind", Name: "Bound module", ClientID: "fvtt_low_priv",
	}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	// The privileged world holds the grant the attacker wants.
	registerSource(t, db, 5, "fvtt_privileged", "*", "entity:read", 0)
	registerSource(t, db, 5, "fvtt_low_priv", "", "", 0)
	registerTarget(t, db, 5, "fvtt_target_world", false)

	cfg := RemoteRequestConfig{Manager: NewClientManager(nil, "test"), Pending: NewPendingRequests(), DB: db}

	msg := map[string]any{
		"requestId":      "req-bind",
		"targetClientId": "fvtt_target_world",
		"action":         "get",
	}

	// Claiming the privileged world is refused.
	spoof := tunnelClient("fvtt_privileged", token.ID)
	handleRemoteRequest(cfg, spoof, msg)
	expectRejection(t, remoteResponse(t, spoof), "not paired with this client ID")

	// The paired world reaches the later checks, so the gate is not a blanket
	// refusal.
	real := tunnelClient("fvtt_low_priv", token.ID)
	handleRemoteRequest(cfg, real, msg)
	expectRejection(t, remoteResponse(t, real), "not in allowed clients")
}

// TestRemoteRequestRefusesLiveTargetOfAnotherAccount: a KnownClient row proves
// only that the source account connected a world with the target ID one time.
// The socket that holds the ID now can belong to a different account, and the
// tunnel must not send to it.
func TestRemoteRequestRefusesLiveTargetOfAnotherAccount(t *testing.T) {
	db := newTunnelDB(t)
	ctx := context.Background()

	token := &model.ConnectionToken{UserID: 7, TokenHash: "hash-owner", Name: "Source module"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create token: %v", err)
	}
	// Account 7 has a row for the target ID, and sets its own grants.
	registerSource(t, db, 7, "fvtt_owner_source", "fvtt_shared_target", "entity:read", 0)
	registerTarget(t, db, 7, "fvtt_shared_target", false)

	manager := NewClientManager(nil, "test")
	target := tunnelClient("fvtt_shared_target", 0)
	target.apiKey = "other-account-hash"
	manager.mu.Lock()
	manager.clients["fvtt_shared_target"] = target
	manager.mu.Unlock()

	cfg := RemoteRequestConfig{Manager: manager, Pending: NewPendingRequests(), DB: db}
	source := tunnelClient("fvtt_owner_source", token.ID)

	done := make(chan struct{})
	go func() {
		defer close(done)
		handleRemoteRequest(cfg, source, map[string]any{
			"requestId":      "src-cross",
			"targetClientId": "fvtt_shared_target",
			"action":         "get",
			"payload":        map[string]any{"uuid": "Actor.abc"},
		})
	}()

	select {
	case raw := <-target.sendCh:
		t.Fatalf("the tunnel sent to the world of a different account: %s", raw)
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("the handler did not return")
	}
	select {
	case raw := <-target.sendCh:
		t.Fatalf("the tunnel sent to the world of a different account: %s", raw)
	default:
	}
	expectRejection(t, remoteResponse(t, source), "target not owned by source account")
}
