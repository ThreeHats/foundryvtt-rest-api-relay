package handler

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
)

var deviceRequestCaller int

// postNoAuth sends a create request with no auth. Each call uses a new source
// address, thus the per-address limiter of the route does not stop the test.
func postNoAuth(router chi.Router, path, body string) *httptest.ResponseRecorder {
	deviceRequestCaller++
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.RemoteAddr = fmt.Sprintf("198.51.100.%d:4000", deviceRequestCaller%250+1)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// TestKeyRequestCreateLimitsItsText: the route needs no auth and stores each
// field as sent. A field with no limit lets one caller fill the database.
func TestKeyRequestCreateLimitsItsText(t *testing.T) {
	db := newRevocationTestDB(t)
	router := authRouter(t, db)
	long := func(n int) string { return strings.Repeat("a", n) }
	manyIDs := `"` + strings.Repeat(`x","`, 100) + `x"`

	for name, body := range map[string]string{
		"appName":         `{"appName":"` + long(256) + `","scopes":["entity:read"]}`,
		"appDescription":  `{"appName":"a","appDescription":"` + long(2001) + `","scopes":["entity:read"]}`,
		"appUrl":          `{"appName":"a","appUrl":"https://example.com/` + long(2048) + `","scopes":["entity:read"]}`,
		"callbackUrl":     `{"appName":"a","callbackUrl":"https://example.com/` + long(2048) + `","scopes":["entity:read"]}`,
		"suggestedExpiry": `{"appName":"a","suggestedExpiry":"` + long(256) + `","scopes":["entity:read"]}`,
		"clientIds count": `{"appName":"a","clientIds":[` + manyIDs + `],"scopes":["entity:read"]}`,
		"clientIds entry": `{"appName":"a","clientIds":["` + long(256) + `"],"scopes":["entity:read"]}`,
	} {
		if rec := postNoAuth(router, "/auth/key-request", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s past its limit: status = %d, want 400: %.200s", name, rec.Code, rec.Body.String())
		}
	}

	if rec := postNoAuth(router, "/auth/key-request",
		`{"appName":"a","appDescription":"`+long(70<<10)+`","scopes":["entity:read"]}`); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("a 70 KB body: status = %d, want 413", rec.Code)
	}

	// Each field at its limit passes.
	if rec := postNoAuth(router, "/auth/key-request",
		`{"appName":"`+long(255)+`","appDescription":"`+long(2000)+`","clientIds":["`+long(255)+`"],"scopes":["entity:read"]}`); rec.Code != http.StatusCreated {
		t.Errorf("each field at its limit: status = %d, want 201: %.200s", rec.Code, rec.Body.String())
	}
}

func TestPairRequestCreateLimitsItsText(t *testing.T) {
	db := newRevocationTestDB(t)
	router := authRouter(t, db)
	long := strings.Repeat("a", 256)

	for _, field := range []string{"clientId", "worldId", "worldTitle", "systemId", "systemTitle", "systemVersion", "foundryVersion"} {
		body := `{"worldId":"w","` + field + `":"` + long + `"}`
		if field == "worldId" {
			body = `{"worldId":"` + long + `"}`
		}
		if rec := postNoAuth(router, "/auth/pair-request", body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s past its limit: status = %d, want 400: %.200s", field, rec.Code, rec.Body.String())
		}
	}
	manyIDs := `"` + strings.Repeat(`x","`, 100) + `x"`
	if rec := postNoAuth(router, "/auth/pair-request",
		`{"worldId":"w","requestedTargetClients":[`+manyIDs+`]}`); rec.Code != http.StatusBadRequest {
		t.Errorf("101 target clients: status = %d, want 400", rec.Code)
	}
	if rec := postNoAuth(router, "/auth/pair-request",
		`{"worldId":"w","worldTitle":"`+strings.Repeat("a", 70<<10)+`"}`); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("a 70 KB body: status = %d, want 413", rec.Code)
	}
	if rec := postNoAuth(router, "/auth/pair-request",
		`{"worldId":"w","worldTitle":"`+long[:255]+`","requestedTargetClients":["`+long[:255]+`"]}`); rec.Code != http.StatusCreated {
		t.Errorf("each field at its limit: status = %d, want 201: %.200s", rec.Code, rec.Body.String())
	}
}

// TestRequestCleanupDeletesOldRows: a request in any state goes away one day
// after its expiry time. A newer request stays, and a pending one past its
// expiry time becomes expired.
func TestRequestCleanupDeletesOldRows(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	old := model.NewSQLiteTime(time.Now().Add(-25 * time.Hour))
	recent := model.NewSQLiteTime(time.Now().Add(-1 * time.Hour))
	live := model.NewSQLiteTime(time.Now().Add(10 * time.Minute))

	states := []string{model.KeyRequestStatusPending, model.KeyRequestStatusApproved,
		model.KeyRequestStatusDenied, model.KeyRequestStatusExchanged, model.KeyRequestStatusExpired}
	for _, st := range states {
		for age, exp := range map[string]model.SQLiteTime{"OLD": old, "RECENT": recent} {
			code := age + strings.ToUpper(st)
			if err := db.KeyRequestStore().Create(ctx, &model.KeyRequest{Code: code, AppName: "a",
				RequestedScopes: "entity:read", Status: st, ExpiresAt: exp}); err != nil {
				t.Fatalf("create key request: %v", err)
			}
			if err := db.PairRequestStore().Create(ctx, &model.PairRequest{Code: code, WorldID: "w",
				Status: st, ExpiresAt: exp}); err != nil {
				t.Fatalf("create pair request: %v", err)
			}
		}
	}
	if err := db.KeyRequestStore().Create(ctx, &model.KeyRequest{Code: "LIVE", AppName: "a",
		RequestedScopes: "entity:read", Status: model.KeyRequestStatusPending, ExpiresAt: live}); err != nil {
		t.Fatalf("create key request: %v", err)
	}
	if err := db.PairRequestStore().Create(ctx, &model.PairRequest{Code: "LIVE", WorldID: "w",
		Status: model.PairRequestStatusPending, ExpiresAt: live}); err != nil {
		t.Fatalf("create pair request: %v", err)
	}

	if _, err := db.KeyRequestStore().CleanupExpired(ctx); err != nil {
		t.Fatalf("key request cleanup: %v", err)
	}
	if _, err := db.PairRequestStore().CleanupExpired(ctx); err != nil {
		t.Fatalf("pair request cleanup: %v", err)
	}

	keyStatus := func(code string) string {
		r, err := db.KeyRequestStore().FindByCode(ctx, code)
		if err != nil {
			t.Fatalf("find key request %s: %v", code, err)
		}
		if r == nil {
			return "deleted"
		}
		return r.Status
	}
	pairStatus := func(code string) string {
		r, err := db.PairRequestStore().FindByCode(ctx, code)
		if err != nil {
			t.Fatalf("find pair request %s: %v", code, err)
		}
		if r == nil {
			return "deleted"
		}
		return r.Status
	}
	for name, status := range map[string]func(string) string{"key request": keyStatus, "pair request": pairStatus} {
		for _, st := range states {
			if got := status("OLD" + strings.ToUpper(st)); got != "deleted" {
				t.Errorf("%s, %s, expired 25 hours ago: %s, want deleted", name, st, got)
			}
			want := st
			if st == model.KeyRequestStatusPending {
				want = model.KeyRequestStatusExpired
			}
			if got := status("RECENT" + strings.ToUpper(st)); got != want {
				t.Errorf("%s, %s, expired 1 hour ago: %s, want %s", name, st, got, want)
			}
		}
		if got := status("LIVE"); got != model.KeyRequestStatusPending {
			t.Errorf("%s, not expired: %s, want pending", name, got)
		}
	}
}
