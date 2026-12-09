package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
)

func TestAdminUsersPatchMaxHeadlessSessions(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	router := AdminUsersRouter(db, &config.Config{}, nil)
	path := "/" + strconv.FormatInt(user.ID, 10)

	getView := func(t *testing.T) map[string]any {
		t.Helper()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET status = %d, body %s", rec.Code, rec.Body.String())
		}
		var view map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
			t.Fatalf("decode GET body: %v", err)
		}
		return view
	}

	// Each step starts from the state of the step before it. A rejected value
	// must leave the stored override as it was.
	steps := []struct {
		name       string
		body       string
		wantStatus int
		wantValid  bool
		wantValue  int64
	}{
		{"three sets the override", `{"maxHeadlessSessions": 3}`, http.StatusOK, true, 3},
		{"negative is rejected", `{"maxHeadlessSessions": -1}`, http.StatusBadRequest, true, 3},
		{"fraction is rejected", `{"maxHeadlessSessions": 1.5}`, http.StatusBadRequest, true, 3},
		{"string is rejected", `{"maxHeadlessSessions": "5"}`, http.StatusBadRequest, true, 3},
		{"too large is rejected", `{"maxHeadlessSessions": 3e9}`, http.StatusBadRequest, true, 3},
		{"zero sets an explicit zero", `{"maxHeadlessSessions": 0}`, http.StatusOK, true, 0},
		{"null clears the override", `{"maxHeadlessSessions": null}`, http.StatusOK, false, 0},
	}
	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, path, bytes.NewBufferString(s.body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(rec, req)
			if rec.Code != s.wantStatus {
				t.Fatalf("PATCH %s status = %d, want %d, body %s", s.body, rec.Code, s.wantStatus, rec.Body.String())
			}

			stored, err := db.UserStore().FindByID(context.Background(), user.ID)
			if err != nil || stored == nil {
				t.Fatalf("load user: %v", err)
			}
			got := stored.MaxHeadlessSessions
			if got.Valid != s.wantValid || (s.wantValid && got.Int64 != s.wantValue) {
				t.Fatalf("stored maxHeadlessSessions = %+v, want valid=%v value=%d", got, s.wantValid, s.wantValue)
			}

			view := getView(t)
			raw, present := view["maxHeadlessSessions"]
			if !present {
				t.Fatalf("GET view has no maxHeadlessSessions field")
			}
			if !s.wantValid {
				if raw != nil {
					t.Fatalf("GET maxHeadlessSessions = %v, want null", raw)
				}
				return
			}
			n, ok := raw.(float64)
			if !ok || int64(n) != s.wantValue {
				t.Fatalf("GET maxHeadlessSessions = %v, want %d", raw, s.wantValue)
			}
		})
	}
}
