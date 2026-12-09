package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
)

// pairWithApprovedCode does the module step after an approve: it exchanges the
// pairing code of the request at POST /auth/pair. bodyFields are the JSON
// fields of the exchange after "code". It gives the clientId of the answer.
func pairWithApprovedCode(t *testing.T, db *database.DB, router chi.Router, requestCode, bodyFields string) string {
	t.Helper()
	pr, err := db.PairRequestStore().FindByCode(context.Background(), requestCode)
	if err != nil || pr == nil || !pr.PairingCode.Valid {
		t.Fatalf("the approved request has no pairing code: %+v (%v)", pr, err)
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/pair",
		strings.NewReader(`{"code":"`+pr.PairingCode.String+`",`+bodyFields+`}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("exchange status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		ClientID string `json:"clientId"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.ClientID == "" {
		t.Fatalf("exchange answer has no clientId: %s", rec.Body.String())
	}
	return out.ClientID
}

// TestFreshPairGivesGrantsOnlyToTheWorldItPairs: two Foundry servers of one
// account can have the same worldId. A fresh pair request names no clientId,
// thus the approve step cannot know which world the module is. The grants must
// go to the world that the exchange resolves, and to no other world.
func TestFreshPairGivesGrantsOnlyToTheWorldItPairs(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	ctx := context.Background()
	const code = "SAMESLUG"

	// Server A is paired already, with the same world slug and its own origin.
	serverA := &model.KnownClient{
		UserID: user.ID, ClientID: "client-of-server-a",
		WorldID:   sql.NullString{String: "my-world", Valid: true},
		PublicUrl: sql.NullString{String: "https://a.example", Valid: true},
	}
	target := &model.KnownClient{UserID: user.ID, ClientID: "target-c",
		WorldID: sql.NullString{String: "world-c", Valid: true}}
	for _, kc := range []*model.KnownClient{serverA, target} {
		if err := db.KnownClientStore().Upsert(ctx, kc); err != nil {
			t.Fatalf("create known client: %v", err)
		}
	}
	// Server B asks for a fresh pair. The module sends no clientId.
	if err := db.PairRequestStore().Create(ctx, &model.PairRequest{
		Code: code, WorldID: "my-world", Status: model.PairRequestStatusPending,
		ExpiresAt: model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
	}); err != nil {
		t.Fatalf("create pair request: %v", err)
	}

	// The user gives B a grant on C, and on A.
	req := httptest.NewRequest(http.MethodPost, "/auth/pair-request/"+code+"/approve",
		strings.NewReader(`{"remoteScopes":["entity:write"],"allowedTargetClients":["target-c","client-of-server-a"],"remoteRequestsPerHour":7}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	assertNoGrantsOnA := func(when string) {
		t.Helper()
		a, err := db.KnownClientStore().FindByClientID(ctx, user.ID, serverA.ClientID)
		if err != nil || a == nil {
			t.Fatalf("find server A: %v", err)
		}
		if a.RemoteScopes.String != "" || a.AllowedTargetClients.String != "" || a.RemoteRequestsPerHour != 0 {
			t.Fatalf("%s, server A holds grants that the user gave to server B: scopes=%q targets=%q perHour=%d",
				when, a.RemoteScopes.String, a.AllowedTargetClients.String, a.RemoteRequestsPerHour)
		}
	}
	assertNoGrantsOnA("after the approve")

	clientB := pairWithApprovedCode(t, db, router, code, `"worldId":"my-world","serverOrigin":"https://b.example"`)
	if clientB == serverA.ClientID {
		t.Fatalf("server B got the clientId of server A")
	}
	assertNoGrantsOnA("after the exchange")

	b, err := db.KnownClientStore().FindByClientID(ctx, user.ID, clientB)
	if err != nil || b == nil {
		t.Fatalf("find server B: %v", err)
	}
	// A is a different world, thus B keeps it as a target.
	if b.RemoteScopes.String != "entity:write" || b.AllowedTargetClients.String != "target-c,client-of-server-a" || b.RemoteRequestsPerHour != 7 {
		t.Fatalf("server B grants: scopes=%q targets=%q perHour=%d, want entity:write, target-c,client-of-server-a, 7",
			b.RemoteScopes.String, b.AllowedTargetClients.String, b.RemoteRequestsPerHour)
	}
}

// TestPairExchangeRemovesTheWorldFromItsOwnTargets: a world cannot be a target
// of itself. For a fresh pair only the exchange knows which world pairs.
func TestPairExchangeRemovesTheWorldFromItsOwnTargets(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	ctx := context.Background()
	const code = "SELFTGT"

	world := &model.KnownClient{UserID: user.ID, ClientID: "client-self",
		WorldID: sql.NullString{String: "self-world", Valid: true}}
	target := &model.KnownClient{UserID: user.ID, ClientID: "target-c",
		WorldID: sql.NullString{String: "world-c", Valid: true}}
	for _, kc := range []*model.KnownClient{world, target} {
		if err := db.KnownClientStore().Upsert(ctx, kc); err != nil {
			t.Fatalf("create known client: %v", err)
		}
	}
	if err := db.PairRequestStore().Create(ctx, &model.PairRequest{
		Code: code, WorldID: "self-world", Status: model.PairRequestStatusPending,
		ExpiresAt: model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
	}); err != nil {
		t.Fatalf("create pair request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/pair-request/"+code+"/approve",
		strings.NewReader(`{"remoteScopes":["entity:read"],"allowedTargetClients":["client-self","target-c"]}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	if got := pairWithApprovedCode(t, db, router, code, `"worldId":"self-world"`); got != world.ClientID {
		t.Fatalf("the re-pair got clientId %q, want %q", got, world.ClientID)
	}
	kc, err := db.KnownClientStore().FindByClientID(ctx, user.ID, world.ClientID)
	if err != nil || kc == nil {
		t.Fatalf("find the world: %v", err)
	}
	if kc.AllowedTargetClients.String != "target-c" {
		t.Fatalf("targets = %q, want target-c", kc.AllowedTargetClients.String)
	}
}
