package handler

// Two admin-panel guards: the login slow-down must be scoped so that a caller can
// slow down only itself, and the test runner must be off unless the operator
// turns it on.

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminSlowDownKeyIsScopedToTheSourceAddress(t *testing.T) {
	attacker := httptest.NewRequest("POST", "/admin/auth/login", nil)
	attacker.RemoteAddr = "203.0.113.9:51544"
	operator := httptest.NewRequest("POST", "/admin/auth/login", nil)
	operator.RemoteAddr = "198.51.100.4:33210"

	if adminSlowDownKey("admin@example.com", attacker) == adminSlowDownKey("admin@example.com", operator) {
		t.Fatal("two addresses must not share one slow-down key, or a caller can slow down the operator")
	}

	// The port changes on every connection, thus it must not reach the key.
	second := httptest.NewRequest("POST", "/admin/auth/login", nil)
	second.RemoteAddr = "203.0.113.9:60001"
	if adminSlowDownKey("admin@example.com", attacker) != adminSlowDownKey("admin@example.com", second) {
		t.Fatal("the source port must not be part of the slow-down key")
	}

	if adminSlowDownKey("Admin@Example.com", attacker) != adminSlowDownKey("admin@example.com", attacker) {
		t.Fatal("the email part of the key must not be case sensitive")
	}
	if !strings.Contains(adminSlowDownKey("admin@example.com", attacker), "203.0.113.9") {
		t.Fatal("the key must carry the source address")
	}
}

func TestTestRunnerIsOffUnlessTurnedOn(t *testing.T) {
	t.Setenv("ADMIN_ENABLE_TEST_RUNNER", "")
	if testRunnerEnabled() {
		t.Fatal("the test runner must be off by default: it starts a process on the host")
	}
	t.Setenv("ADMIN_ENABLE_TEST_RUNNER", "false")
	if testRunnerEnabled() {
		t.Fatal("false must keep the test runner off")
	}
	t.Setenv("ADMIN_ENABLE_TEST_RUNNER", "true")
	if !testRunnerEnabled() {
		t.Fatal("true must turn the test runner on")
	}
}

func TestEveryTestEnvCredentialIsMasked(t *testing.T) {
	for _, key := range []string{"TEST_API_KEY", "FOUNDRY_PASSWORD", "TEST_USER_PASSWORD", "TEST_ADMIN_PASSWORD"} {
		if !envSecretKeys[key] {
			t.Fatalf("%s must never leave the relay in plaintext", key)
		}
	}
}
