package handler

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
)

func execTestSQL(t *testing.T, db *database.DB, query string) {
	t.Helper()
	if err := db.WithTx(context.Background(), func(tx *sqlx.Tx) error {
		_, err := tx.Exec(query)
		return err
	}); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

// TestPairExchangeCanRetryAfterAFailedWorldWrite: the exchange is the only
// step that writes the grants of a fresh pair. When the world row cannot be
// written, the module must get an error and must be able to use the code
// again. An answer of 200 would pair the world without the approved grants.
func TestPairExchangeCanRetryAfterAFailedWorldWrite(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	ctx := context.Background()
	const code = "EXCHRETRY"

	target := &model.KnownClient{UserID: user.ID, ClientID: "target-c",
		WorldID: sql.NullString{String: "world-c", Valid: true}}
	if err := db.KnownClientStore().Upsert(ctx, target); err != nil {
		t.Fatalf("create known client: %v", err)
	}
	if err := db.PairRequestStore().Create(ctx, &model.PairRequest{
		Code: code, WorldID: "new-world", Status: model.PairRequestStatusPending,
		ExpiresAt: model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
	}); err != nil {
		t.Fatalf("create pair request: %v", err)
	}
	rec := sendWithSession(router, http.MethodPost, "/auth/pair-request/"+code+"/approve", token,
		`{"remoteScopes":["entity:write"],"allowedTargetClients":["target-c"],"remoteRequestsPerHour":7}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	pr, err := db.PairRequestStore().FindByCode(ctx, code)
	if err != nil || pr == nil || !pr.PairingCode.Valid {
		t.Fatalf("the approved request has no pairing code: %+v (%v)", pr, err)
	}

	exchange := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/auth/pair",
			strings.NewReader(`{"code":"`+pr.PairingCode.String+`","worldId":"new-world"}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	execTestSQL(t, db, `CREATE TRIGGER refuse_world BEFORE INSERT ON KnownClients
		BEGIN SELECT RAISE(ABORT, 'world write refused'); END`)
	if rec := exchange(); rec.Code != http.StatusInternalServerError {
		t.Fatalf("exchange with a failed world write: status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	if tokens, err := db.ConnectionTokenStore().FindAllByUser(ctx, user.ID); err != nil || len(tokens) != 0 {
		t.Errorf("the failed exchange left %d connection tokens (%v)", len(tokens), err)
	}

	execTestSQL(t, db, `DROP TRIGGER refuse_world`)
	rec = exchange()
	if rec.Code != http.StatusOK {
		t.Fatalf("the retry: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	worlds, err := db.KnownClientStore().FindAllByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("list worlds: %v", err)
	}
	var paired *model.KnownClient
	for _, w := range worlds {
		if w.WorldID.String == "new-world" {
			paired = w
		}
	}
	if paired == nil || paired.RemoteScopes.String != "entity:write" || paired.AllowedTargetClients.String != "target-c" || paired.RemoteRequestsPerHour != 7 {
		t.Fatalf("the paired world has no grants: %+v", paired)
	}
}
