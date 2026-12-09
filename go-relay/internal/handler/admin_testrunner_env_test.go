package handler

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
)

// TestEnvUpdateCannotAddALine: POST /env permits a fixed list of keys. A line
// break in a value, or in the version token that makes a key name, would add
// a line with any other key (NODE_OPTIONS, for example) to the file that the
// next test run loads.
func TestEnvUpdateCannotAddALine(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PROJECT_ROOT", root)
	envPath := filepath.Join(root, ".env.test")
	const before = "TEST_BASE_URL=http://localhost:3010\n"
	if err := os.WriteFile(envPath, []byte(before), 0600); err != nil {
		t.Fatalf("write .env.test: %v", err)
	}
	router := AdminTestRunnerRouter(newRevocationTestDB(t), &config.Config{})

	post := func(body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/env", strings.NewReader(body))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	for name, body := range map[string]string{
		"a line feed in a value":         `{"TEST_BASE_URL":"http://x\nNODE_OPTIONS=--require /tmp/a.js"}`,
		"a carriage return in a value":   `{"TEST_DEFAULT_WORLD":"w\rNODE_OPTIONS=--require /tmp/a.js"}`,
		"a line feed in a version":       `{"TEST_FOUNDRY_VERSIONS":"13\nNODE_OPTIONS=x","FOUNDRY_V13\nNODE_OPTIONS=x_URL":"http://y"}`,
		"a version that is not a number": `{"TEST_FOUNDRY_VERSIONS":"13,X=1 Y","FOUNDRY_VX=1 Y_URL":"http://y"}`,
	} {
		rec := post(body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400: %s", name, rec.Code, rec.Body.String())
		}
		got, err := os.ReadFile(envPath)
		if err != nil {
			t.Fatalf("read .env.test: %v", err)
		}
		if string(got) != before {
			t.Fatalf("%s: the refused request changed .env.test:\n%s", name, got)
		}
	}

	// A normal update still works, with the per-version keys.
	rec := post(`{"TEST_BASE_URL":"http://localhost:3011","TEST_FOUNDRY_VERSIONS":"13, 14","FOUNDRY_V14_URL":"http://localhost:30014"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("a normal update: status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	got, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatalf("read .env.test: %v", err)
	}
	for _, line := range []string{"TEST_BASE_URL=http://localhost:3011", "TEST_FOUNDRY_VERSIONS=13, 14", "FOUNDRY_V14_URL=http://localhost:30014"} {
		if !strings.Contains(string(got), line+"\n") {
			t.Errorf(".env.test has no line %q:\n%s", line, got)
		}
	}
	if strings.Contains(string(got), "NODE_OPTIONS") {
		t.Errorf(".env.test has a key that is not in the list:\n%s", got)
	}
}
