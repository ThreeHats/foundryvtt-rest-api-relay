package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

// TestPairRequestPageUsesTheWorldLookupOfTheApprove: GET
// /auth/pair-request/{code} shows the current grants of the world that the
// approve route would change. It must not show the grants of a different
// world that has the same worldId.
func TestPairRequestPageUsesTheWorldLookupOfTheApprove(t *testing.T) {
	cases := []struct {
		name            string
		worlds          []string // clientIds of the worlds with the worldId "my-world"
		requestClientID string
		wantClientID    string
		wantGrants      bool
	}{
		{"a clientId with no row, and a different world with the same worldId",
			[]string{"client-b"}, "client-x", "client-x", false},
		{"no clientId, and two worlds with the worldId",
			[]string{"client-a", "client-b"}, "", "", false},
		{"no clientId, and one world with the worldId",
			[]string{"client-b"}, "", "client-b", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db := newRevocationTestDB(t)
			user := seedUser(t, db)
			token := seedSession(t, db, user)
			// The page asks the client manager which worlds are online, thus
			// this router has one. authRouter has none.
			router := chi.NewRouter()
			router.Mount("/auth", AuthRouter(db, &config.Config{}, ws.NewClientManager(nil, "test-instance")))
			ctx := context.Background()

			// Each world with the worldId has grants of its own.
			for _, id := range c.worlds {
				kc := &model.KnownClient{UserID: user.ID, ClientID: id,
					WorldID: sql.NullString{String: "my-world", Valid: true}}
				if err := db.KnownClientStore().Upsert(ctx, kc); err != nil {
					t.Fatalf("create known client: %v", err)
				}
				if err := db.KnownClientStore().SetCrossWorldSettings(ctx, kc.ID,
					sql.NullString{String: "target-c", Valid: true},
					sql.NullString{String: "entity:read", Valid: true}, 7); err != nil {
					t.Fatalf("set grants: %v", err)
				}
			}
			const code = "PAGEDATA"
			if err := db.PairRequestStore().Create(ctx, &model.PairRequest{
				Code: code, ClientID: c.requestClientID, WorldID: "my-world", UpgradeOnly: true,
				Status:    model.PairRequestStatusPending,
				ExpiresAt: model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
			}); err != nil {
				t.Fatalf("create pair request: %v", err)
			}

			rec := sessionRequest(router, http.MethodGet, "/auth/pair-request/"+code, token)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
			}
			var page struct {
				ClientID                     string   `json:"clientId"`
				CurrentAllowedTargetClients  []string `json:"currentAllowedTargetClients"`
				CurrentRemoteScopes          []string `json:"currentRemoteScopes"`
				CurrentRemoteRequestsPerHour int      `json:"currentRemoteRequestsPerHour"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatalf("decode the page data: %v (%s)", err, rec.Body.String())
			}
			if page.ClientID != c.wantClientID {
				t.Errorf("clientId = %q, want %q", page.ClientID, c.wantClientID)
			}
			hasGrants := len(page.CurrentAllowedTargetClients) > 0 || len(page.CurrentRemoteScopes) > 0 ||
				page.CurrentRemoteRequestsPerHour != 0
			if !c.wantGrants && hasGrants {
				t.Errorf("the page shows the grants of a different world: targets=%v scopes=%v perHour=%d",
					page.CurrentAllowedTargetClients, page.CurrentRemoteScopes, page.CurrentRemoteRequestsPerHour)
			}
			if c.wantGrants && (len(page.CurrentAllowedTargetClients) != 1 || page.CurrentAllowedTargetClients[0] != "target-c" ||
				len(page.CurrentRemoteScopes) != 1 || page.CurrentRemoteScopes[0] != "entity:read" ||
				page.CurrentRemoteRequestsPerHour != 7) {
				t.Errorf("grants: targets=%v scopes=%v perHour=%d, want target-c, entity:read, 7",
					page.CurrentAllowedTargetClients, page.CurrentRemoteScopes, page.CurrentRemoteRequestsPerHour)
			}
		})
	}
}

// TestPairUpgradeOfADeletedWorldDoesNotClaimTheRequest: the user deletes the
// world after the approve found it and before the grant write. The approve
// must answer 400, and the request must stay pending: the module must not
// read "upgraded" for grants that no row holds.
func TestPairUpgradeOfADeletedWorldDoesNotClaimTheRequest(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	ctx := context.Background()
	const code = "GONEUPG"
	known := seedPairRace(t, db, user, code, true)

	// A trigger deletes the world when the approve claims the request. That is
	// after the lookup of the world and before the grant write.
	if err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
		_, err := tx.Exec(`CREATE TRIGGER delete_world AFTER UPDATE ON PairRequests
			BEGIN DELETE FROM KnownClients WHERE clientId = '` + known.ClientID + `'; END`)
		return err
	}); err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	rec := sendWithSession(router, http.MethodPost, "/auth/pair-request/"+code+"/approve", token,
		`{"remoteScopes":["entity:read"],"allowedTargetClients":["other-client"],"remoteRequestsPerHour":5}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("approve status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	pr, err := db.PairRequestStore().FindByCode(ctx, code)
	if err != nil || pr == nil || pr.Status != model.PairRequestStatusPending {
		t.Errorf("after the refused upgrade the request is %+v (%v), want pending", pr, err)
	}
}
