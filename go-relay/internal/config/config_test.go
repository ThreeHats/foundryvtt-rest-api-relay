package config

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// captureLog sends the global logger to a buffer for one test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := log.Logger
	log.Logger = zerolog.New(&buf)
	t.Cleanup(func() { log.Logger = old })
	return &buf
}

func TestEnvBool(t *testing.T) {
	const key = "RELAY_TEST_BOOL"
	cases := []struct {
		value    string
		fallback bool
		want     bool
		warn     bool
	}{
		{"true", false, true, false},
		{"TRUE", false, true, false},
		{"1", false, true, false},
		{"yes", false, true, false},
		{"Yes", false, true, false},
		{"on", false, true, false},
		{" on ", false, true, false},
		{"false", true, false, false},
		{"0", true, false, false},
		{"no", true, false, false},
		{"OFF", true, false, false},
		{"", true, true, false},
		{"", false, false, false},
		{"  ", true, true, false},
		{"enabled", false, false, true},
		{"enabled", true, true, true},
		{"2", true, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			buf := captureLog(t)
			t.Setenv(key, tc.value)
			if got := EnvBool(key, tc.fallback); got != tc.want {
				t.Errorf("EnvBool(%q, %v) = %v, want %v", tc.value, tc.fallback, got, tc.want)
			}
			if n := strings.Count(buf.String(), "\n"); (n == 1) != tc.warn || n > 1 {
				t.Errorf("EnvBool(%q): %d log lines, want warning = %v: %s", tc.value, n, tc.warn, buf.String())
			}
			if tc.warn && (!strings.Contains(buf.String(), key) || !strings.Contains(buf.String(), tc.value)) {
				t.Errorf("the warning does not name the variable and the value: %s", buf.String())
			}
		})
	}
}

func TestEnvBoolAbsentKeepsTheDefault(t *testing.T) {
	const key = "RELAY_TEST_BOOL_ABSENT"
	os.Unsetenv(key)
	if !EnvBool(key, true) || EnvBool(key, false) {
		t.Fatal("an absent variable must keep the default")
	}
}

// DISABLE_REGISTRATION=yes left registration open before, with no message.
func TestLoadDisableRegistrationForms(t *testing.T) {
	for value, want := range map[string]bool{"yes": true, "on": true, "TRUE": true, "1": true, "no": false, "": false, "maybe": false} {
		captureLog(t)
		t.Setenv("DISABLE_REGISTRATION", value)
		if got := Load().DisableRegistration; got != want {
			t.Errorf("DISABLE_REGISTRATION=%q: DisableRegistration = %v, want %v", value, got, want)
		}
	}
}

func TestEnvIntBadValueKeepsTheDefaultWithOneWarning(t *testing.T) {
	const key = "RELAY_TEST_INT"
	cases := []struct {
		value string
		want  int
		warn  bool
	}{
		{"12", 12, false},
		{" 12 ", 12, false},
		{"0", 0, false},
		{"-3", -3, false},
		{"", 7, false},
		{"12MB", 7, true},
		{"1.5", 7, true},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			buf := captureLog(t)
			t.Setenv(key, tc.value)
			if got := EnvInt(key, 7); got != tc.want {
				t.Errorf("EnvInt(%q) = %d, want %d", tc.value, got, tc.want)
			}
			if n := strings.Count(buf.String(), "\n"); (n == 1) != tc.warn || n > 1 {
				t.Errorf("EnvInt(%q): %d log lines, want warning = %v: %s", tc.value, n, tc.warn, buf.String())
			}
			if tc.warn && (!strings.Contains(buf.String(), key) || !strings.Contains(buf.String(), tc.value)) {
				t.Errorf("the warning does not name the variable and the value: %s", buf.String())
			}
		})
	}
}

// A bad value of the first name must not hide a good value of the old name.
func TestEnvIntWithFallbackName(t *testing.T) {
	buf := captureLog(t)
	t.Setenv("RELAY_TEST_NEW", "many")
	t.Setenv("RELAY_TEST_OLD", "40")
	if got := getEnvIntWithFallback("RELAY_TEST_NEW", "RELAY_TEST_OLD", 9); got != 40 {
		t.Errorf("got %d, want 40", got)
	}
	if n := strings.Count(buf.String(), "\n"); n != 1 {
		t.Errorf("%d log lines, want 1: %s", n, buf.String())
	}
}

func TestValidateStripeWebhookSecret(t *testing.T) {
	cases := []struct {
		name          string
		secretKey     string
		webhookSecret string
		wantErr       bool
	}{
		{"billing off", "", "", false},
		{"billing on with a secret", "sk_test_x", "whsec_x", false},
		{"billing on with no secret", "sk_test_x", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &Config{StripeSecretKey: tc.secretKey, StripeWebhookSecret: tc.webhookSecret}
			if err := c.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

func TestMaxHeadlessSessions(t *testing.T) {
	cases := []struct {
		name  string
		value string
		set   bool
		want  int
	}{
		{"unset", "", false, 0},
		{"explicit 0", "0", true, 0},
		{"explicit value", "12", true, 12},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MAX_HEADLESS_SESSIONS", tc.value)
			if !tc.set {
				os.Unsetenv("MAX_HEADLESS_SESSIONS")
			}
			if got := Load().MaxHeadlessSessions; got != tc.want {
				t.Errorf("MaxHeadlessSessions = %d, want %d", got, tc.want)
			}
		})
	}
}

// A body limit of 0 means no limit, and the relay starts with it. A negative
// value is read as 0, with one warning.
func TestBodyLimitValues(t *testing.T) {
	cases := []struct {
		value  string
		upload int
		json   int
		warns  int
	}{
		{"", 500, 250, 0},
		{"0", 0, 0, 0},
		{"25", 25, 25, 0},
		{"-1", 0, 0, 2},
		{"big", 500, 250, 2},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			buf := captureLog(t)
			t.Setenv("MAX_UPLOAD_SIZE_MB", tc.value)
			t.Setenv("MAX_JSON_BODY_SIZE_MB", tc.value)
			cfg := Load()
			if cfg.MaxUploadSizeMB != tc.upload || cfg.MaxJSONBodySizeMB != tc.json {
				t.Errorf("limits = %d and %d, want %d and %d", cfg.MaxUploadSizeMB, cfg.MaxJSONBodySizeMB, tc.upload, tc.json)
			}
			if err := cfg.Validate(); err != nil {
				t.Errorf("Validate() = %v, want no error", err)
			}
			if n := strings.Count(buf.String(), "\n"); n != tc.warns {
				t.Errorf("%d log lines, want %d: %s", n, tc.warns, buf.String())
			}
		})
	}
}

func TestReportedMaxUploadSizeMB(t *testing.T) {
	for limit, want := range map[int]int{500: 500, 1: 1, 0: NoUploadLimitMB, -1: NoUploadLimitMB} {
		if got := (&Config{MaxUploadSizeMB: limit}).ReportedMaxUploadSizeMB(); got != want {
			t.Errorf("limit %d: reported %d, want %d", limit, got, want)
		}
	}
}

func TestHeadlessRenderMode(t *testing.T) {
	for _, tc := range []struct {
		value, want string
		valid       bool
	}{
		{"", "continuous", true},
		{"continuous", "continuous", true},
		{"ondemand", "ondemand", true},
		{"on-demand", "on-demand", false},
	} {
		t.Run("value="+tc.value, func(t *testing.T) {
			t.Setenv("HEADLESS_RENDER_MODE", tc.value)
			t.Setenv("STRIPE_SECRET_KEY", "")
			cfg := Load()
			if cfg.HeadlessRenderMode != tc.want {
				t.Fatalf("got %q, want %q", cfg.HeadlessRenderMode, tc.want)
			}
			if err := cfg.Validate(); (err == nil) != tc.valid {
				t.Errorf("valid=%v, Validate returned %v", tc.valid, err)
			}
		})
	}
}
