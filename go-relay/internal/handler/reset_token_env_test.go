package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/go-chi/chi/v5"
)

// TestResetTokenIsReturnedOnlyInDevelopmentAndTest: RETURN_RESET_TOKEN gives
// the reset token of any account to an anonymous caller. A relay with a
// different APP_ENV (staging, production, a typing error) must not do that.
func TestResetTokenIsReturnedOnlyInDevelopmentAndTest(t *testing.T) {
	t.Setenv("RETURN_RESET_TOKEN", "true")
	db := newRevocationTestDB(t)
	user := seedPasswordUser(t, db)

	for i, tc := range []struct {
		env       string
		wantToken bool
	}{
		{"development", true},
		{"test", true},
		{"production", false},
		{"staging", false},
		{"prod", false},
		{"", false},
	} {
		router := chi.NewRouter()
		router.Mount("/auth", AuthRouter(db, &config.Config{Env: tc.env}, nil))
		req := httptest.NewRequest(http.MethodPost, "/auth/forgot-password",
			strings.NewReader(`{"email":"`+user.Email+`"}`))
		req.Header.Set("Content-Type", "application/json")
		// The reset limiter counts by address.
		req.RemoteAddr = fmt.Sprintf("198.51.100.%d:5000", 20+i)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("APP_ENV %q: status = %d: %s", tc.env, rec.Code, rec.Body.String())
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("APP_ENV %q: decode: %v", tc.env, err)
		}
		if got := body["token"] != ""; got != tc.wantToken {
			t.Errorf("APP_ENV %q: token in the answer = %v, wanted %v", tc.env, got, tc.wantToken)
		}
	}
}
