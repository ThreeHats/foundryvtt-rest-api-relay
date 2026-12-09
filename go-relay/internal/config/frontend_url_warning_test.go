package config

import (
	"strings"
	"testing"
)

// TestFrontendURLWarning: a relay that makes account links with no
// FRONTEND_URL gets one warning. A relay that makes no such link, or that has
// an explicit FRONTEND_URL, gets none.
func TestFrontendURLWarning(t *testing.T) {
	tests := []struct {
		name        string
		frontendURL string
		smtpHost    string
		logLink     string
		wantWarning bool
	}{
		{"no SMTP and no link in the log", "", "", "", false},
		{"SMTP with no FRONTEND_URL", "", "smtp.example.com", "", true},
		{"SMTP with FRONTEND_URL", "https://relay.example.com", "smtp.example.com", "", false},
		{"link in the log with no FRONTEND_URL", "", "", "true", true},
		{"link in the log with FRONTEND_URL", "http://192.168.1.42:3010", "", "true", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("FRONTEND_URL", tt.frontendURL)
			t.Setenv("SMTP_HOST", tt.smtpHost)
			t.Setenv("LOG_PASSWORD_RESET_LINK", tt.logLink)

			got := Load().FrontendURLWarning()
			if tt.wantWarning != (got != "") {
				t.Fatalf("warning = %q, want a warning: %v", got, tt.wantWarning)
			}
			if tt.wantWarning && (!strings.Contains(got, "FRONTEND_URL is not set") || !strings.Contains(got, DefaultFrontendURL)) {
				t.Errorf("warning = %q, want the variable name and the address that the links use", got)
			}
		})
	}
}

// TestFrontendURLDefaultIsThePublicSite: the hosted relay sets no FRONTEND_URL
// in fly.toml, thus its links need this default.
func TestFrontendURLDefaultIsThePublicSite(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	if got := Load().FrontendURL; got != "https://foundryrestapi.com" {
		t.Errorf("FrontendURL = %q, want the public site", got)
	}
}
