package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestDeadlinesThroughWriterWrappers: a handler behind the middlewares that
// wrap the ResponseWriter must reach the connection, or it cannot move the
// read and write deadlines of the server.
func TestDeadlinesThroughWriterWrappers(t *testing.T) {
	var readErr, writeErr error
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rc := http.NewResponseController(w)
		readErr = rc.SetReadDeadline(time.Now().Add(time.Minute))
		writeErr = rc.SetWriteDeadline(time.Now().Add(time.Minute))
		w.WriteHeader(http.StatusNoContent)
	})
	audit := AuditLogMiddleware(func(*model.ApiAuditLog) {})
	srv := httptest.NewServer(MetricsMiddleware(BodyLimit(1 << 20)(audit(handler))))
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/upload", "application/octet-stream", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", resp.StatusCode)
	}
	if readErr != nil {
		t.Errorf("SetReadDeadline: %v", readErr)
	}
	if writeErr != nil {
		t.Errorf("SetWriteDeadline: %v", writeErr)
	}
}
