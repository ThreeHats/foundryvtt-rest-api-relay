package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/go-chi/chi/v5"
)

// TestRegisterObeysTheOpsSwitch: the disable_registration switch of the admin
// panel stops registration, as DISABLE_REGISTRATION does. The refusal comes
// before the database, thus the router needs none.
func TestRegisterObeysTheOpsSwitch(t *testing.T) {
	post := func(cfg *config.Config) int {
		router := chi.NewRouter()
		router.Mount("/auth", AuthRouter(nil, cfg, nil))
		req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader("not json"))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	FeatureFlags.Set("disable_registration", true)
	t.Cleanup(func() { FeatureFlags.Set("disable_registration", false) })
	if code := post(&config.Config{}); code != http.StatusForbidden {
		t.Fatalf("switch on: status = %d, want 403", code)
	}

	FeatureFlags.Set("disable_registration", false)
	if code := post(&config.Config{}); code == http.StatusForbidden {
		t.Fatal("switch off: registration is refused")
	}
	if code := post(&config.Config{DisableRegistration: true}); code != http.StatusForbidden {
		t.Fatalf("DISABLE_REGISTRATION: status = %d, want 403", code)
	}
}
