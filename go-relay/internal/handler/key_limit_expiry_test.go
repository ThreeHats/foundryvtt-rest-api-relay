package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
)

// monthlyLimitCases holds the JSON text of a monthlyLimit value and the limit
// that the stored key must have. A want of 0 means no limit, and a want of -1
// means that the route must answer 400.
var monthlyLimitCases = []struct {
	json string
	want int64
}{
	{`500`, 500},
	{`"500"`, 500},
	{`" 500 "`, 500},
	{`0`, 0},
	{`"0"`, 0},
	{`null`, 0},
	{`""`, 0},
	{`-1`, -1},
	{`"-1"`, -1},
	{`"many"`, -1},
	{`1.5`, -1},
	{`"1.5"`, -1},
	{`true`, -1},
	{`[500]`, -1},
}

func sendWithSession(router chi.Router, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// storedLimit gives the limit of the key row: 0 when the column is NULL.
func storedLimit(t *testing.T, db *database.DB, keyID int64) int64 {
	t.Helper()
	key, err := db.ApiKeyStore().FindByID(context.Background(), keyID)
	if err != nil || key == nil {
		t.Fatalf("find key %d: %v", keyID, err)
	}
	if !key.MonthlyLimit.Valid {
		return 0
	}
	if key.MonthlyLimit.Int64 == 0 {
		t.Errorf("key %d has a stored limit of 0, wanted NULL for no limit", keyID)
	}
	return key.MonthlyLimit.Int64
}

func TestKeyCreateReadsMonthlyLimitAsNumberOrString(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)

	check := func(name, body string, want int64) {
		rec := sendWithSession(router, http.MethodPost, "/auth/api-keys", token, body)
		if want < 0 {
			if rec.Code != http.StatusBadRequest {
				t.Errorf("%s: status = %d, want 400: %s", name, rec.Code, rec.Body.String())
			}
			return
		}
		if rec.Code != http.StatusCreated {
			t.Errorf("%s: status = %d, want 201: %s", name, rec.Code, rec.Body.String())
			return
		}
		var resp struct {
			ID           int64 `json:"id"`
			MonthlyLimit int64 `json:"monthlyLimit"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("%s: decode: %v", name, err)
		}
		if got := storedLimit(t, db, resp.ID); got != want {
			t.Errorf("%s: stored limit = %d, want %d", name, got, want)
		}
		if resp.MonthlyLimit != want {
			t.Errorf("%s: monthlyLimit in the answer = %d, want %d", name, resp.MonthlyLimit, want)
		}
	}
	for _, tc := range monthlyLimitCases {
		check("monthlyLimit "+tc.json,
			`{"name":"k","scopes":["entity:read"],"monthlyLimit":`+tc.json+`}`, tc.want)
	}
	check("monthlyLimit absent", `{"name":"k","scopes":["entity:read"]}`, 0)
}

func TestKeyPatchReadsMonthlyLimitAsNumberOrString(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)
	ctx := context.Background()

	for _, tc := range monthlyLimitCases {
		key := &model.ApiKey{UserID: user.ID, Name: "k", Scopes: "entity:read", Enabled: true}
		key.MonthlyLimit.Int64, key.MonthlyLimit.Valid = 42, true
		if err := db.ApiKeyStore().Create(ctx, key); err != nil {
			t.Fatalf("create key: %v", err)
		}
		rec := sendWithSession(router, http.MethodPatch, fmt.Sprintf("/auth/api-keys/%d", key.ID), token,
			`{"monthlyLimit":`+tc.json+`}`)
		if tc.want < 0 {
			if rec.Code != http.StatusBadRequest {
				t.Errorf("monthlyLimit %s: status = %d, want 400: %s", tc.json, rec.Code, rec.Body.String())
			}
			if got := storedLimit(t, db, key.ID); got != 42 {
				t.Errorf("monthlyLimit %s: a refused PATCH changed the limit to %d", tc.json, got)
			}
			continue
		}
		if rec.Code != http.StatusOK {
			t.Errorf("monthlyLimit %s: status = %d, want 200: %s", tc.json, rec.Code, rec.Body.String())
			continue
		}
		if got := storedLimit(t, db, key.ID); got != tc.want {
			t.Errorf("monthlyLimit %s: stored limit = %d, want %d", tc.json, got, tc.want)
		}
	}
}

func TestKeyApproveReadsMonthlyLimitAsNumberOrString(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)

	for i, tc := range monthlyLimitCases {
		code := fmt.Sprintf("LIMIT%02d", i)
		seedKeyRequest(t, db, code)
		rec := sendWithSession(router, http.MethodPost, "/auth/key-request/"+code+"/approve", token,
			`{"scopes":["entity:read"],"monthlyLimit":`+tc.json+`}`)
		if tc.want < 0 {
			if rec.Code != http.StatusBadRequest {
				t.Errorf("monthlyLimit %s: status = %d, want 400: %s", tc.json, rec.Code, rec.Body.String())
			}
			continue
		}
		if rec.Code != http.StatusOK {
			t.Errorf("monthlyLimit %s: status = %d, want 200: %s", tc.json, rec.Code, rec.Body.String())
			continue
		}
		var resp struct {
			KeyID int64 `json:"keyId"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if got := storedLimit(t, db, resp.KeyID); got != tc.want {
			t.Errorf("monthlyLimit %s: stored limit = %d, want %d", tc.json, got, tc.want)
		}
	}
}

// TestKeyListShowsZeroForAStoredLimitOfZero: a row from an older release can
// hold 0 or a negative number. The list shows 0, which means no limit.
func TestKeyListShowsZeroForAStoredLimitOfZero(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)
	ctx := context.Background()

	key, _ := seedScopedKey(t, db, user)
	key.MonthlyLimit.Int64, key.MonthlyLimit.Valid = -5, true
	if err := db.ApiKeyStore().Update(ctx, key); err != nil {
		t.Fatalf("set the limit: %v", err)
	}
	rec := sendWithSession(router, http.MethodGet, "/auth/api-keys", token, "")
	var resp struct {
		Keys []struct {
			MonthlyLimit int64 `json:"monthlyLimit"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Keys) != 1 {
		t.Fatalf("list: %v: %s", err, rec.Body.String())
	}
	if resp.Keys[0].MonthlyLimit != 0 {
		t.Errorf("monthlyLimit = %d, want 0", resp.Keys[0].MonthlyLimit)
	}
}

func TestKeyCreateAndApproveRefuseAnExpiryInThePast(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)
	ctx := context.Background()

	past := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	future := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)

	rec := sendWithSession(router, http.MethodPost, "/auth/api-keys", token,
		`{"name":"k","scopes":["entity:read"],"expiresAt":"`+past+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("create with a past expiry: status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if keys, _ := db.ApiKeyStore().FindAllByUser(ctx, user.ID); len(keys) != 0 {
		t.Errorf("the refused create made %d keys", len(keys))
	}
	rec = sendWithSession(router, http.MethodPost, "/auth/api-keys", token,
		`{"name":"k","scopes":["entity:read"],"expiresAt":"`+future+`"}`)
	if rec.Code != http.StatusCreated {
		t.Errorf("create with a future expiry: status = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	seedKeyRequest(t, db, "PASTEXPIRY")
	rec = sendWithSession(router, http.MethodPost, "/auth/key-request/PASTEXPIRY/approve", token,
		`{"scopes":["entity:read"],"expiresAt":"`+past+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("approve with a past expiry: status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	kr, err := db.KeyRequestStore().FindByCode(ctx, "PASTEXPIRY")
	if err != nil || kr == nil || kr.Status != model.KeyRequestStatusPending {
		t.Errorf("the refused approve changed the request: %+v (%v)", kr, err)
	}
	rec = sendWithSession(router, http.MethodPost, "/auth/key-request/PASTEXPIRY/approve", token,
		`{"scopes":["entity:read"],"expiresAt":"`+future+`"}`)
	if rec.Code != http.StatusOK {
		t.Errorf("approve with a future expiry: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}

// TestKeyPatchRefusesAPastExpiryOnALiveKey: the disable switch stops a key
// now. A key that is expired already keeps a past time, because the dashboard
// sends the stored time back with each edit.
func TestKeyPatchRefusesAPastExpiryOnALiveKey(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	token := seedSession(t, db, user)
	router := approveRouter(t, db)
	ctx := context.Background()

	past := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	live, _ := seedScopedKey(t, db, user)
	path := fmt.Sprintf("/auth/api-keys/%d", live.ID)

	rec := sendWithSession(router, http.MethodPatch, path, token, `{"expiresAt":"`+past+`"}`)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("past expiry on a live key: status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if got, _ := db.ApiKeyStore().FindByID(ctx, live.ID); got == nil || got.ExpiresAt != nil {
		t.Errorf("the refused PATCH changed the expiry: %+v", got)
	}

	expired, _ := seedScopedKey(t, db, user)
	old := model.NewSQLiteTime(time.Now().Add(-48 * time.Hour))
	expired.ExpiresAt = &old
	if err := db.ApiKeyStore().Update(ctx, expired); err != nil {
		t.Fatalf("expire the key: %v", err)
	}
	rec = sendWithSession(router, http.MethodPatch, fmt.Sprintf("/auth/api-keys/%d", expired.ID), token,
		`{"name":"new name","expiresAt":"`+past+`"}`)
	if rec.Code != http.StatusOK {
		t.Errorf("past expiry on an expired key: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}
