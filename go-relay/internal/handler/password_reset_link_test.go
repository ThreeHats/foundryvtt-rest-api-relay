package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// captureResetLink sends the log to a buffer and turns LOG_PASSWORD_RESET_LINK
// on. With no SMTP host, the log line then holds the link that the mail would
// hold. The function that it returns gives that link.
func captureResetLink(t *testing.T) func() string {
	t.Helper()
	t.Setenv("LOG_PASSWORD_RESET_LINK", "true")
	var buf bytes.Buffer
	orig := log.Logger
	log.Logger = zerolog.New(&buf)
	t.Cleanup(func() { log.Logger = orig })
	return func() string {
		t.Helper()
		for _, line := range strings.Split(buf.String(), "\n") {
			var entry map[string]any
			if json.Unmarshal([]byte(line), &entry) != nil {
				continue
			}
			if link, ok := entry["resetURL"].(string); ok {
				return link
			}
		}
		t.Fatalf("the log has no resetURL: %s", buf.String())
		return ""
	}
}

func adminSendReset(t *testing.T, url string, headers map[string]string) (link string, linkBase string) {
	t.Helper()
	db := newRevocationTestDB(t)
	user := seedPasswordUser(t, db)
	resetLink := captureResetLink(t)

	// The default that Load gives when FRONTEND_URL is absent.
	router := AdminUsersRouter(db, &config.Config{FrontendURL: config.DefaultFrontendURL}, nil)
	req := httptest.NewRequest(http.MethodPost, url+"/"+strconv.FormatInt(user.ID, 10)+"/send-password-reset", nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return resetLink(), body["linkBase"]
}

// TestAdminResetLinkUsesTheRequestHostWithNoFrontendURL: a self-hosted relay
// with no FRONTEND_URL must not send the user to the public site.
func TestAdminResetLinkUsesTheRequestHostWithNoFrontendURL(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")

	link, base := adminSendReset(t, "http://relay.lan:3010", nil)
	if !strings.HasPrefix(link, "http://relay.lan:3010?reset-token=") {
		t.Errorf("link = %q, want the host of the request", link)
	}
	if base != "http://relay.lan:3010" {
		t.Errorf("linkBase = %q, want the host of the request", base)
	}
	if strings.Contains(link, "foundryrestapi.com") {
		t.Errorf("link = %q goes to the public site", link)
	}
}

// TestAdminResetLinkIsHTTPSBehindATLSProxy: the proxy ends TLS and sends
// X-Forwarded-Proto.
func TestAdminResetLinkIsHTTPSBehindATLSProxy(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")

	link, _ := adminSendReset(t, "http://relay.example.org", map[string]string{"X-Forwarded-Proto": "https"})
	if !strings.HasPrefix(link, "https://relay.example.org?reset-token=") {
		t.Errorf("link = %q, want https and the host of the request", link)
	}
}

// TestAdminResetLinkUsesAnExplicitFrontendURL: the value of the operator wins
// over the host of the request.
func TestAdminResetLinkUsesAnExplicitFrontendURL(t *testing.T) {
	t.Setenv("FRONTEND_URL", "https://relay.example.com/")

	link, base := adminSendReset(t, "http://localhost:3010", nil)
	if !strings.HasPrefix(link, "https://relay.example.com?reset-token=") {
		t.Errorf("link = %q, want the FRONTEND_URL base", link)
	}
	if base != "https://relay.example.com" {
		t.Errorf("linkBase = %q, want the FRONTEND_URL base", base)
	}
}

// TestForgotPasswordLinkIgnoresTheHostHeader: this route has no
// authentication. A caller who sets Host must not get the reset token of
// another person sent to a host of the caller.
func TestForgotPasswordLinkIgnoresTheHostHeader(t *testing.T) {
	for i, tc := range []struct {
		name        string
		frontendURL string // the value in the environment
		cfgURL      string // what Load puts in the config for that value
	}{
		{"FRONTEND_URL is absent", "", config.DefaultFrontendURL},
		{"FRONTEND_URL is set", "https://relay.example.com", "https://relay.example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FRONTEND_URL", tc.frontendURL)
			db := newRevocationTestDB(t)
			user := seedPasswordUser(t, db)
			resetLink := captureResetLink(t)

			router := chi.NewRouter()
			router.Mount("/auth", AuthRouter(db, &config.Config{FrontendURL: tc.cfgURL}, nil))
			req := httptest.NewRequest(http.MethodPost, "http://relay.lan:3010/auth/forgot-password",
				strings.NewReader(`{"email":"`+user.Email+`"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Host = "attacker.example"
			req.Header.Set("X-Forwarded-Host", "attacker.example")
			req.Header.Set("X-Forwarded-Proto", "https")
			// The reset limiter counts by address.
			req.RemoteAddr = "198.51.100." + strconv.Itoa(60+i) + ":5000"
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
			}

			link := resetLink()
			if !strings.HasPrefix(link, tc.cfgURL+"?reset-token=") {
				t.Errorf("link = %q, want the configured base %q", link, tc.cfgURL)
			}
			if strings.Contains(link, "attacker.example") || strings.Contains(link, "relay.lan") {
				t.Errorf("link = %q has a host from the request", link)
			}
			if strings.Contains(rec.Body.String(), "linkBase") {
				t.Errorf("the answer names a link base: %s", rec.Body.String())
			}
		})
	}
}
