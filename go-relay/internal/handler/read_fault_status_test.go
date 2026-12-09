package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
)

// breakTable makes each read of one table fail.
func breakTable(t *testing.T, db *database.DB, table string) {
	t.Helper()
	if err := db.WithTx(context.Background(), func(tx *sqlx.Tx) error {
		_, err := tx.Exec("ALTER TABLE " + table + " RENAME TO " + table + "Away")
		return err
	}); err != nil {
		t.Fatalf("rename %s: %v", table, err)
	}
}

func adminKeyDelete(db *database.DB, id int64) *httptest.ResponseRecorder {
	router := chi.NewRouter()
	router.Mount("/admin/api/keys", AdminKeysRouter(db))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete,
		"/admin/api/keys/"+strconv.FormatInt(id, 10), nil))
	return rec
}

// TestAdminKeyDeleteOfAnUnknownKeyIs404: "Key revoked" for a key that does not
// exist tells the operator that a delete occurred.
func TestAdminKeyDeleteOfAnUnknownKeyIs404(t *testing.T) {
	db := newRevocationTestDB(t)
	if rec := adminKeyDelete(db, 987654); rec.Code != http.StatusNotFound {
		t.Fatalf("delete of an unknown key: %d, want 404: %s", rec.Code, rec.Body.String())
	}
}

// TestKnownClientsListHidesTheDatabaseError: the text of a database error
// names tables and columns. It goes to the log, not to the caller.
func TestKnownClientsListHidesTheDatabaseError(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	breakTable(t, db, "KnownClients")

	rec := sessionRequest(router, http.MethodGet, "/auth/known-clients", token)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	if body := rec.Body.String(); strings.Contains(body, "no such table") || strings.Contains(body, "SQL") {
		t.Fatalf("the answer has the database error text: %s", body)
	}
}

// TestPairApproveAnswers500WhenTheWorldLookupFails: a database fault is not
// "World is not yet paired".
func TestPairApproveAnswers500WhenTheWorldLookupFails(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := authRouter(t, db)
	const code = "LOOKUPFAULT"
	seedPairRace(t, db, user, code, true)
	breakTable(t, db, "KnownClients")

	rec := postWithSession(router, "/auth/pair-request/"+code+"/approve", token, `{"remoteScopes":["entity:read"]}`)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	pr, err := db.PairRequestStore().FindByCode(context.Background(), code)
	if err != nil || pr == nil || pr.Status != model.PairRequestStatusPending {
		t.Fatalf("the failed approve changed the request: %+v (%v)", pr, err)
	}
}

// TestKeyRequestStatusAnswers500WhenTheKeyLookupFails: with "approved" and no
// key in the answer, an app that stops its poll at "approved" never gets the
// key.
func TestKeyRequestStatusAnswers500WhenTheKeyLookupFails(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)
	const code = "KEYFAULT"
	seedKeyRequest(t, db, code)
	if rec := postWithSession(router, "/auth/key-request/"+code+"/approve", token, `{"scopes":["entity:read"]}`); rec.Code != http.StatusOK {
		t.Fatalf("approve: %d: %s", rec.Code, rec.Body.String())
	}
	breakTable(t, db, "ApiKeys")

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/auth/key-request/"+code+"/status", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
	kr, err := db.KeyRequestStore().FindByCode(context.Background(), code)
	if err != nil || kr == nil || kr.Status != model.KeyRequestStatusApproved {
		t.Fatalf("the failed poll changed the request: %+v (%v)", kr, err)
	}
}
