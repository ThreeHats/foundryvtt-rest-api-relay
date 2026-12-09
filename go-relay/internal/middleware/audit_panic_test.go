package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

func auditTestRequest() *http.Request {
	rc := &helpers.RequestContext{
		User:      &model.User{ID: 7},
		ScopedKey: &helpers.ScopedKeyInfo{ID: 3, KeyPrefix: "auditpre"},
	}
	r := httptest.NewRequest(http.MethodPost, "/create", nil)
	return r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc))
}

// TestAuditLogRecordsACallWhoseHandlerPanics: the call that failed worst must
// have a row. The panic continues to the recoverer of the server.
func TestAuditLogRecordsACallWhoseHandlerPanics(t *testing.T) {
	var rows []*model.ApiAuditLog
	h := AuditLogMiddleware(func(e *model.ApiAuditLog) { rows = append(rows, e) })(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("handler fault") }))

	func() {
		defer func() {
			if recover() == nil {
				t.Error("the middleware stopped the panic: the recoverer must still see it")
			}
		}()
		h.ServeHTTP(httptest.NewRecorder(), auditTestRequest())
	}()

	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	if rows[0].Status != http.StatusInternalServerError || rows[0].UserID != 7 || rows[0].Path != "/create" {
		t.Errorf("row = %+v, want status 500 for user 7 on /create", rows[0])
	}
}

// TestAuditLogRecordsTheStatusOfANormalCall is the control.
func TestAuditLogRecordsTheStatusOfANormalCall(t *testing.T) {
	var rows []*model.ApiAuditLog
	h := AuditLogMiddleware(func(e *model.ApiAuditLog) { rows = append(rows, e) })(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	h.ServeHTTP(httptest.NewRecorder(), auditTestRequest())
	if len(rows) != 1 || rows[0].Status != http.StatusForbidden || !rows[0].KeyID.Valid || rows[0].KeyID.Int64 != 3 {
		t.Fatalf("rows = %+v, want one 403 row for key 3", rows)
	}
}
