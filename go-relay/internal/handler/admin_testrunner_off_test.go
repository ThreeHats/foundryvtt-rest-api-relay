package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestTestRunnerRoutesRefuseWhileOff sends the two routes that start a process
// on the host. With ADMIN_ENABLE_TEST_RUNNER off, each must give 403 and start
// nothing. The test does not send them with the value on: that starts the Jest
// suites.
func TestTestRunnerRoutesRefuseWhileOff(t *testing.T) {
	router := AdminTestRunnerRouter(nil, nil)
	for _, value := range []string{"", "false", "1", "yes"} {
		t.Setenv("ADMIN_ENABLE_TEST_RUNNER", value)
		for _, path := range []string{"/run", "/docs/run"} {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, nil))
			if w.Code != http.StatusForbidden {
				t.Errorf("POST %s with ADMIN_ENABLE_TEST_RUNNER=%q: status = %d, want 403 (body=%s)",
					path, value, w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), "ADMIN_ENABLE_TEST_RUNNER") {
				t.Errorf("POST %s: the refusal does not name the variable: %s", path, w.Body.String())
			}
		}
	}

	// A run holds the operation lock until it ends. A free lock shows that no
	// refused request started a run.
	if !operationMutex.TryLock() {
		t.Fatal("a refused request took the operation lock")
	}
	operationMutex.Unlock()
}
