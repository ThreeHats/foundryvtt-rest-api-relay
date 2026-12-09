package handler

import (
	"context"
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func hasNoGrants(kc *model.KnownClient) bool {
	return kc.RemoteScopes.String == "" && kc.AllowedTargetClients.String == "" && kc.RemoteRequestsPerHour == 0
}

// TestPairUpgradeDoesNotGoToADifferentWorldWithTheSameSlug: two Foundry
// servers of one account have the same worldId. The module of server B sends
// its clientId with the upgrade, but the account has no row for it. The grants
// must not go to server A.
func TestPairUpgradeDoesNotGoToADifferentWorldWithTheSameSlug(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	ctx := context.Background()

	serverA := &model.KnownClient{UserID: user.ID, ClientID: "client-of-server-a",
		WorldID: sql.NullString{String: "my-world", Valid: true}}
	target := &model.KnownClient{UserID: user.ID, ClientID: "target-c",
		WorldID: sql.NullString{String: "world-c", Valid: true}}
	for _, kc := range []*model.KnownClient{serverA, target} {
		if err := db.KnownClientStore().Upsert(ctx, kc); err != nil {
			t.Fatalf("create known client: %v", err)
		}
	}
	const code = "UPGSLUG"
	if err := db.PairRequestStore().Create(ctx, &model.PairRequest{
		Code: code, ClientID: "client-of-server-b", WorldID: "my-world", UpgradeOnly: true,
		Status:    model.PairRequestStatusPending,
		ExpiresAt: model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
	}); err != nil {
		t.Fatalf("create pair request: %v", err)
	}

	rec := sendWithSession(router, http.MethodPost, "/auth/pair-request/"+code+"/approve", token,
		`{"remoteScopes":["entity:write"],"allowedTargetClients":["target-c"],"remoteRequestsPerHour":7}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("approve status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	a, err := db.KnownClientStore().FindByClientID(ctx, user.ID, serverA.ClientID)
	if err != nil || a == nil {
		t.Fatalf("find server A: %v", err)
	}
	if !hasNoGrants(a) {
		t.Errorf("server A holds the grants of server B: scopes=%q targets=%q perHour=%d",
			a.RemoteScopes.String, a.AllowedTargetClients.String, a.RemoteRequestsPerHour)
	}
	pr, err := db.PairRequestStore().FindByCode(ctx, code)
	if err != nil || pr == nil || pr.Status != model.PairRequestStatusPending {
		t.Errorf("the refused upgrade changed the request: %+v (%v)", pr, err)
	}
}

// TestPairUpgradeWithNoClientIDRefusesAnAmbiguousSlug: a module that sends no
// clientId is known only by its worldId. With two worlds of that worldId the
// relay cannot know which one asks.
func TestPairUpgradeWithNoClientIDRefusesAnAmbiguousSlug(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	ctx := context.Background()

	first := &model.KnownClient{UserID: user.ID, ClientID: "client-one",
		WorldID: sql.NullString{String: "my-world", Valid: true}}
	if err := db.KnownClientStore().Upsert(ctx, first); err != nil {
		t.Fatalf("create known client: %v", err)
	}
	seedUpgrade := func(code string) {
		if err := db.PairRequestStore().Create(ctx, &model.PairRequest{
			Code: code, WorldID: "my-world", UpgradeOnly: true,
			Status:    model.PairRequestStatusPending,
			ExpiresAt: model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
		}); err != nil {
			t.Fatalf("create pair request: %v", err)
		}
	}

	// One world with the worldId: the upgrade applies to it.
	seedUpgrade("UPGONE")
	rec := sendWithSession(router, http.MethodPost, "/auth/pair-request/UPGONE/approve", token,
		`{"remoteScopes":["entity:read"],"remoteRequestsPerHour":3}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("upgrade of the only world: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	second := &model.KnownClient{UserID: user.ID, ClientID: "client-two",
		WorldID: sql.NullString{String: "my-world", Valid: true}}
	if err := db.KnownClientStore().Upsert(ctx, second); err != nil {
		t.Fatalf("create known client: %v", err)
	}
	seedUpgrade("UPGTWO")
	rec = sendWithSession(router, http.MethodPost, "/auth/pair-request/UPGTWO/approve", token,
		`{"remoteScopes":["entity:write"],"remoteRequestsPerHour":9}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("upgrade with two worlds of one worldId: status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	for _, id := range []string{"client-one", "client-two"} {
		kc, err := db.KnownClientStore().FindByClientID(ctx, user.ID, id)
		if err != nil || kc == nil {
			t.Fatalf("find %s: %v", id, err)
		}
		if kc.RemoteScopes.String == "entity:write" {
			t.Errorf("%s got the grants of the refused upgrade", id)
		}
	}
}
