package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

func TestRevokeAllCredentialsDeletesEveryCredential(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	other := seedUser(t, db)
	oldHash := user.APIKeyHash.String

	key, plaintext := seedScopedKey(t, db, user)
	_, otherPlaintext := seedScopedKey(t, db, other)
	session := seedSession(t, db, user)

	token := &model.ConnectionToken{
		UserID:    user.ID,
		TokenHash: model.HashAPIKey("revoke-connection-token"),
		Name:      "revoke world",
		ClientID:  "client-revoke",
	}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create connection token: %v", err)
	}

	wh := &model.Webhook{UserID: user.ID, URL: "https://example.com/hook", Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	wh.ApiKeyID = sql.NullInt64{Int64: key.ID, Valid: true}
	if err := db.WebhookStore().Create(ctx, wh); err != nil {
		t.Fatalf("create webhook: %v", err)
	}

	// Fill the auth cache, so the test proves the revoke clears it.
	if got := authStatus(t, db, plaintext); got != http.StatusOK {
		t.Fatalf("scoped key before revoke: got %d, want 200", got)
	}

	// An open SSE stream of the key must end with the revoke.
	sseMgr := helpers.NewSSEManager()
	prevClose := ws.CloseSSEForScopedKey
	ws.CloseSSEForScopedKey = sseMgr.CloseForScopedKey
	t.Cleanup(func() { ws.CloseSSEForScopedKey = prevClose })
	streamCtx, cancelStream := context.WithCancel(ctx)
	defer cancelStream()
	sseMgr.RegisterSSECancel("client-revoke", key.ID, cancelStream)

	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "client-revoke", oldHash)

	res, err := revokeAllCredentials(ctx, db, &config.Config{AdminSessionMaxHours: 8}, mgr, user.ID)
	if err != nil {
		t.Fatalf("revokeAllCredentials: %v", err)
	}
	want := credentialRevokeResult{ScopedKeys: 1, ConnectionTokens: 1, Webhooks: 1, Sessions: 1, ClientsDisconnected: 1}
	if *res != want {
		t.Fatalf("result: got %+v, want %+v", *res, want)
	}

	if got := authStatus(t, db, plaintext); got != http.StatusUnauthorized {
		t.Errorf("scoped key after revoke: got %d, want 401", got)
	}
	if sessionAlive(t, db, session) {
		t.Error("session survived the revoke")
	}
	deny, err := db.JWTDenylistStore().FindEntry(ctx, model.AdminBlanketDenyKey(strconv.FormatInt(user.ID, 10)))
	if err != nil || deny == nil {
		t.Errorf("admin sessions not denied after the revoke: entry %v, err %v", deny, err)
	}
	select {
	case <-connClosed(world.msgs):
	case <-time.After(2 * time.Second):
		t.Error("module connection still open after the revoke")
	}
	if streamCtx.Err() == nil {
		t.Error("SSE stream of the revoked key still open after the revoke")
	}

	after, err := db.UserStore().FindByID(ctx, user.ID)
	if err != nil || after == nil {
		t.Fatalf("reload user: %v", err)
	}
	if after.APIKeyHash.String == oldHash || after.APIKeyHash.String == "" {
		t.Error("account hash did not change")
	}

	if got := authStatus(t, db, otherPlaintext); got != http.StatusOK {
		t.Errorf("key of another account after revoke: got %d, want 200", got)
	}
}

func TestRevokeAllCredentialsUnknownUser(t *testing.T) {
	db := newRevocationTestDB(t)
	if _, err := revokeAllCredentials(context.Background(), db, &config.Config{}, nil, 999999); !errors.Is(err, errRevokeUserNotFound) {
		t.Fatalf("got %v, want errRevokeUserNotFound", err)
	}
}

// connClosed returns a channel that closes when msgs closes, which happens when the
// relay ends the connection.
func connClosed(msgs chan map[string]any) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		for range msgs {
		}
		close(done)
	}()
	return done
}
