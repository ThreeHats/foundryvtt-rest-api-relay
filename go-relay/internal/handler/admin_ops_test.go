package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The relay has no store for a rate limit override. An answer of 200 tells the
// operator that the limit of the user changed.
func TestAdminOpsRateLimitOverrideIsNotImplemented(t *testing.T) {
	db := newRevocationTestDB(t)
	router := AdminOpsRouter(db, nil)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/rate-limit-override", strings.NewReader(`{"userId":"1","limit":100}`))
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotImplemented {
		t.Fatalf("status = %d, want 501, body %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %s", rec.Body.String())
	}
	text, _ := body["error"].(string)
	if !strings.Contains(text, "not available") || !strings.Contains(text, "changed nothing") {
		t.Errorf("error text = %q, want a text that says the override is not available and changed nothing", text)
	}
}
