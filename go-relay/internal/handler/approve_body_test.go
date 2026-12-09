package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
)

func approveRouter(t *testing.T, db *database.DB) chi.Router {
	t.Helper()
	router := chi.NewRouter()
	router.Mount("/auth", AuthRouter(db, &config.Config{CredentialsEncryptionKey: testEncryptionKey}, nil))
	return router
}

func postWithSession(router chi.Router, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func seedKeyRequest(t *testing.T, db *database.DB, code string) {
	t.Helper()
	if err := db.KeyRequestStore().Create(context.Background(), &model.KeyRequest{
		Code: code, AppName: "Test app", RequestedScopes: "entity:read,entity:write",
		Status:    model.KeyRequestStatusPending,
		ExpiresAt: model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
	}); err != nil {
		t.Fatalf("create key request: %v", err)
	}
}

// TestKeyApproveRefusesABodyItCannotRead: the decoder skips a field of the
// wrong type. Without an error the approve would make a key with no value for
// that field: no expiry, or each client of the account.
func TestKeyApproveRefusesABodyItCannotRead(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)
	ctx := context.Background()

	for name, body := range map[string]string{
		"expiresAt as a number": `{"scopes":["entity:read"],"expiresAt":1767225600}`,
		"clientIds as a string": `{"scopes":["entity:read"],"clientIds":"client-1"}`,
		"not JSON":              `scopes=entity:read`,
		"a cut body":            `{"scopes":["entity:read"]`,
	} {
		t.Run(name, func(t *testing.T) {
			code := "BODY" + strings.ToUpper(strings.ReplaceAll(name, " ", ""))
			seedKeyRequest(t, db, code)
			rec := postWithSession(router, "/auth/key-request/"+code+"/approve", token, body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
			}
			kr, err := db.KeyRequestStore().FindByCode(ctx, code)
			if err != nil || kr == nil || kr.Status != model.KeyRequestStatusPending {
				t.Fatalf("the refused approve changed the request: %+v (%v)", kr, err)
			}
			keys, err := db.ApiKeyStore().FindAllByUser(ctx, user.ID)
			if err != nil || len(keys) != 0 {
				t.Fatalf("the refused approve made %d keys (%v)", len(keys), err)
			}
		})
	}

	// A body with correct types still passes.
	seedKeyRequest(t, db, "BODYGOOD")
	if rec := postWithSession(router, "/auth/key-request/BODYGOOD/approve", token,
		`{"scopes":["entity:read"],"monthlyLimit":100,"expiresAt":null}`); rec.Code != http.StatusOK {
		t.Fatalf("a correct body: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

// TestPairApproveRefusesABodyItCannotRead: the same for the pair approve. A
// refused body must leave the request pending and write no grants.
func TestPairApproveRefusesABodyItCannotRead(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)
	ctx := context.Background()

	for name, body := range map[string]string{
		"remoteRequestsPerHour as a string": `{"remoteScopes":["entity:read"],"allowedTargetClients":["other-client"],"remoteRequestsPerHour":"5"}`,
		"remoteScopes as a string":          `{"remoteScopes":"entity:read"}`,
		"not JSON":                          `approve`,
	} {
		for _, upgradeOnly := range []bool{false, true} {
			kind := "pair"
			if upgradeOnly {
				kind = "upgrade"
			}
			t.Run(name+"/"+kind, func(t *testing.T) {
				code := strings.ToUpper(kind + strings.ReplaceAll(name, " ", ""))
				known := seedPairRace(t, db, user, code, upgradeOnly)
				rec := postWithSession(router, "/auth/pair-request/"+code+"/approve", token, body)
				if rec.Code != http.StatusBadRequest {
					t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
				}
				pr, err := db.PairRequestStore().FindByCode(ctx, code)
				if err != nil || pr == nil || pr.Status != model.PairRequestStatusPending {
					t.Fatalf("the refused approve changed the request: %+v (%v)", pr, err)
				}
				got, err := db.KnownClientStore().FindByClientID(ctx, user.ID, known.ClientID)
				if err != nil || got == nil || got.RemoteScopes.String != "" {
					t.Fatalf("the refused approve wrote grants: %+v (%v)", got, err)
				}
			})
		}
	}

	// The dashboard sends "{}" for an approve with no grants.
	seedPairRace(t, db, user, "EMPTYOBJ", false)
	if rec := postWithSession(router, "/auth/pair-request/EMPTYOBJ/approve", token, `{}`); rec.Code != http.StatusOK {
		t.Fatalf("an empty object: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	// An empty body is the same as an empty object.
	seedPairRace(t, db, user, "EMPTYBODY", false)
	if rec := postWithSession(router, "/auth/pair-request/EMPTYBODY/approve", token, ``); rec.Code != http.StatusOK {
		t.Fatalf("an empty body: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}
