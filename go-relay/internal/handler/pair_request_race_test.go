package handler

import (
	"context"
	"database/sql"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
)

// gatedBody stops the approve handler at its body read, which comes after its
// pending check. The handler continues when the test closes release.
type gatedBody struct {
	reached chan struct{}
	release chan struct{}
	r       io.Reader
	started bool
}

func (g *gatedBody) Read(p []byte) (int, error) {
	if !g.started {
		g.started = true
		close(g.reached)
		<-g.release
	}
	return g.r.Read(p)
}

func seedPairRace(t *testing.T, db *database.DB, user *model.User, code string, upgradeOnly bool) *model.KnownClient {
	t.Helper()
	ctx := context.Background()
	known := &model.KnownClient{
		UserID:   user.ID,
		ClientID: "client-" + code,
		WorldID:  sql.NullString{String: "world-" + code, Valid: true},
	}
	if err := db.KnownClientStore().Upsert(ctx, known); err != nil {
		t.Fatalf("create known client: %v", err)
	}
	// The approve bodies name this world as their cross-world target.
	target := &model.KnownClient{UserID: user.ID, ClientID: "other-client",
		WorldID: sql.NullString{String: "world-other", Valid: true}}
	if err := db.KnownClientStore().Upsert(ctx, target); err != nil {
		t.Fatalf("create target known client: %v", err)
	}
	req := &model.PairRequest{
		Code:        code,
		ClientID:    known.ClientID,
		WorldID:     known.WorldID.String,
		UpgradeOnly: upgradeOnly,
		Status:      model.PairRequestStatusPending,
		ExpiresAt:   model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
	}
	if err := db.PairRequestStore().Create(ctx, req); err != nil {
		t.Fatalf("create pair request: %v", err)
	}
	return known
}

// TestPairApproveLosesToParallelDeny runs a deny between the pending check and
// the claim of an approve. The deny wins. The approve must get 409 and must
// write no cross-world grants.
func TestPairApproveLosesToParallelDeny(t *testing.T) {
	for _, upgradeOnly := range []bool{false, true} {
		name := "pair"
		if upgradeOnly {
			name = "upgrade"
		}
		t.Run(name, func(t *testing.T) {
			db := newRevocationTestDB(t)
			user := seedUser(t, db)
			token := seedSession(t, db, user)
			router := authRouter(t, db)
			code := "RACE" + strings.ToUpper(name)
			known := seedPairRace(t, db, user, code, upgradeOnly)

			body := &gatedBody{
				reached: make(chan struct{}),
				release: make(chan struct{}),
				r:       strings.NewReader(`{"remoteScopes":["entity:read"],"allowedTargetClients":["other-client"],"remoteRequestsPerHour":5}`),
			}
			approveDone := make(chan *httptest.ResponseRecorder)
			go func() {
				req := httptest.NewRequest(http.MethodPost, "/auth/pair-request/"+code+"/approve", body)
				req.Header.Set("Authorization", "Bearer "+token)
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				router.ServeHTTP(rec, req)
				approveDone <- rec
			}()

			select {
			case <-body.reached:
			case rec := <-approveDone:
				t.Fatalf("approve ended before its body read: %d %s", rec.Code, rec.Body.String())
			}

			deny := sessionRequest(router, http.MethodPost, "/auth/pair-request/"+code+"/deny", token)
			if deny.Code != http.StatusOK {
				t.Fatalf("deny status = %d, want 200: %s", deny.Code, deny.Body.String())
			}

			close(body.release)
			approve := <-approveDone
			if approve.Code != http.StatusConflict {
				t.Fatalf("approve status = %d, want 409: %s", approve.Code, approve.Body.String())
			}

			got, err := db.KnownClientStore().FindByClientID(context.Background(), user.ID, known.ClientID)
			if err != nil || got == nil {
				t.Fatalf("find known client: %v", err)
			}
			if got.RemoteScopes.String != "" || got.AllowedTargetClients.String != "" || got.RemoteRequestsPerHour != 0 {
				t.Errorf("denied request stored grants: scopes=%q targets=%q perHour=%d",
					got.RemoteScopes.String, got.AllowedTargetClients.String, got.RemoteRequestsPerHour)
			}

			pr, err := db.PairRequestStore().FindByCode(context.Background(), code)
			if err != nil || pr == nil {
				t.Fatalf("find pair request: %v", err)
			}
			if pr.Status != model.PairRequestStatusDenied {
				t.Errorf("pair request status = %q, want %q", pr.Status, model.PairRequestStatusDenied)
			}
		})
	}
}

// TestPairApproveStoresGrants checks that an approve with no rival gives the
// grants to the world: at the approve for an upgrade, at the exchange for a
// fresh pair.
func TestPairApproveStoresGrants(t *testing.T) {
	for _, upgradeOnly := range []bool{false, true} {
		name := "pair"
		if upgradeOnly {
			name = "upgrade"
		}
		t.Run(name, func(t *testing.T) {
			db := newRevocationTestDB(t)
			user := seedUser(t, db)
			token := seedSession(t, db, user)
			router := authRouter(t, db)
			code := "GRANT" + strings.ToUpper(name)
			known := seedPairRace(t, db, user, code, upgradeOnly)

			req := httptest.NewRequest(http.MethodPost, "/auth/pair-request/"+code+"/approve",
				strings.NewReader(`{"remoteScopes":["entity:read"],"allowedTargetClients":["other-client"],"remoteRequestsPerHour":5}`))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("approve status = %d, want 200: %s", rec.Code, rec.Body.String())
			}

			// A fresh pair stores the grants at the exchange, on the world
			// that the exchange resolves.
			if !upgradeOnly {
				pairWithApprovedCode(t, db, router, code,
					`"worldId":"`+known.WorldID.String+`","existingClientId":"`+known.ClientID+`"`)
			}

			got, err := db.KnownClientStore().FindByClientID(context.Background(), user.ID, known.ClientID)
			if err != nil || got == nil {
				t.Fatalf("find known client: %v", err)
			}
			if got.RemoteScopes.String != "entity:read" || got.AllowedTargetClients.String != "other-client" || got.RemoteRequestsPerHour != 5 {
				t.Errorf("grants: scopes=%q targets=%q perHour=%d, want entity:read, other-client, 5",
					got.RemoteScopes.String, got.AllowedTargetClients.String, got.RemoteRequestsPerHour)
			}
		})
	}
}

// TestPairUpgradeCanRetryAfterAFailedGrantWrite: the upgrade claims the
// request, then the grant write fails. The request must go back to pending,
// thus a second approve works.
func TestPairUpgradeCanRetryAfterAFailedGrantWrite(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	const code = "RETRYUPG"
	known := seedPairRace(t, db, user, code, true)

	// A trigger refuses each update of the known clients: the grant write fails.
	execSQL := func(q string) error {
		return db.WithTx(context.Background(), func(tx *sqlx.Tx) error { _, err := tx.Exec(q); return err })
	}
	if err := execSQL(`CREATE TRIGGER refuse_grants BEFORE UPDATE ON KnownClients
		BEGIN SELECT RAISE(ABORT, 'grant write refused'); END`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	approve := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/auth/pair-request/"+code+"/approve",
			strings.NewReader(`{"remoteScopes":["entity:read"],"allowedTargetClients":["other-client"],"remoteRequestsPerHour":5}`))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if rec := approve(); rec.Code != http.StatusInternalServerError {
		t.Fatalf("approve with a failed grant write: %d, want 500: %s", rec.Code, rec.Body.String())
	}
	pr, err := db.PairRequestStore().FindByCode(context.Background(), code)
	if err != nil || pr == nil || pr.Status != model.PairRequestStatusPending {
		t.Fatalf("after the failed write the request is %+v (%v), want pending", pr, err)
	}

	if err := execSQL(`DROP TRIGGER refuse_grants`); err != nil {
		t.Fatalf("drop trigger: %v", err)
	}
	if rec := approve(); rec.Code != http.StatusOK {
		t.Fatalf("the retry: %d, want 200: %s", rec.Code, rec.Body.String())
	}
	got, err := db.KnownClientStore().FindByClientID(context.Background(), user.ID, known.ClientID)
	if err != nil || got == nil || got.RemoteScopes.String == "" {
		t.Fatalf("the retry stored no grants: %+v (%v)", got, err)
	}
}

// TestPairApproveRefusesAnUnknownTarget: a cross-world target must be a world
// of the account, as on the connection page.
func TestPairApproveRefusesAnUnknownTarget(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	const code = "BADTARGET"
	seedPairRace(t, db, user, code, true)

	req := httptest.NewRequest(http.MethodPost, "/auth/pair-request/"+code+"/approve",
		strings.NewReader(`{"remoteScopes":["entity:read"],"allowedTargetClients":["no-such-world"],"remoteRequestsPerHour":5}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("approve with an unknown target: %d, want 400: %s", rec.Code, rec.Body.String())
	}
	pr, err := db.PairRequestStore().FindByCode(context.Background(), code)
	if err != nil || pr == nil || pr.Status != model.PairRequestStatusPending {
		t.Fatalf("the refused approve changed the request: %+v (%v)", pr, err)
	}
}

// TestPairUpgradeClaimAndGrantsAreOneStep: the claim of an upgrade and its
// grant write must succeed together or not at all. If the claim is visible
// while the grant write can still fail, the module poll can read "upgraded"
// for an upgrade that stored no grants. Here the grant write fails, and so
// does each later write that puts the request back to pending.
func TestPairUpgradeClaimAndGrantsAreOneStep(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	const code = "ONESTEP"
	known := seedPairRace(t, db, user, code, true)

	execSQL := func(q string) {
		t.Helper()
		if err := db.WithTx(context.Background(), func(tx *sqlx.Tx) error { _, err := tx.Exec(q); return err }); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	execSQL(`CREATE TRIGGER refuse_grants BEFORE UPDATE ON KnownClients
		BEGIN SELECT RAISE(ABORT, 'grant write refused'); END`)
	execSQL(`CREATE TRIGGER refuse_back_to_pending BEFORE UPDATE ON PairRequests
		WHEN NEW.status = 'pending'
		BEGIN SELECT RAISE(ABORT, 'no way back'); END`)

	req := httptest.NewRequest(http.MethodPost, "/auth/pair-request/"+code+"/approve",
		strings.NewReader(`{"remoteScopes":["entity:read"],"allowedTargetClients":["other-client"],"remoteRequestsPerHour":5}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	// The test database has one connection, and the transaction holds it. A
	// store that is not on the transaction thus waits with no end.
	done := make(chan struct{})
	go func() {
		defer close(done)
		router.ServeHTTP(rec, req)
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("the approve did not end: the claim or the grant write does not use the store of the transaction")
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("approve with a failed grant write: %d, want 500: %s", rec.Code, rec.Body.String())
	}

	pr, err := db.PairRequestStore().FindByCode(context.Background(), code)
	if err != nil || pr == nil {
		t.Fatalf("find pair request: %v", err)
	}
	if pr.Status != model.PairRequestStatusPending {
		t.Fatalf("the request is %q after a failed grant write, want pending: the module poll would read an upgrade that stored no grants", pr.Status)
	}
	got, err := db.KnownClientStore().FindByClientID(context.Background(), user.ID, known.ClientID)
	if err != nil || got == nil || got.RemoteScopes.String != "" {
		t.Fatalf("the failed upgrade stored grants: %+v (%v)", got, err)
	}
}
