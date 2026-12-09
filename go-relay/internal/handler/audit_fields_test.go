package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestAuditRowOfHandlersOutsideCreateAPIRoute: the upload, sheet, scene image
// and session handlers do not use CreateAPIRoute. Their audit row must have
// the client and the action, else the clientId filter of the audit log does
// not show the call. The request goes through the real audit middleware.
func TestAuditRowOfHandlersOutsideCreateAPIRoute(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	world := newWSRig(t, mgr).connect(t, "audit-world", "master1")
	autoRespond(pending, world)

	cases := []struct {
		name, method, url, contentType string
		body                           []byte
		handler                        http.HandlerFunc
		wantClient, wantAction         string
	}{
		{"upload", http.MethodPost, "/upload?clientId=audit-world&path=uploads&filename=t.png", "image/png", pngBytes,
			uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1}), "audit-world", "upload-file"},
		{"upload refused early", http.MethodPost, "/upload?clientId=audit-world", "multipart/form-data; boundary=X", pngBytes,
			uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1}), "", "upload-file"},
		{"sheet", http.MethodGet, "/sheet?clientId=audit-world&uuid=Actor.a", "", nil,
			sheetHandler(mgr, pending), "audit-world", "sheet-screenshot"},
		{"scene image", http.MethodGet, "/scene/image?clientId=audit-world", "", nil,
			sceneImageHandler(mgr, pending), "audit-world", "scene-screenshot"},
		{"session list", http.MethodGet, "/session", "", nil,
			sessionListHandler(nil, mgr), "", "list-sessions"},
		{"session end", http.MethodDelete, "/end-session?sessionId=s1", "", nil,
			sessionEndHandler(nil), "", "end-session"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var row *model.ApiAuditLog
			audit := appmw.AuditLogMiddleware(func(e *model.ApiAuditLog) { row = e })
			r := httptest.NewRequest(c.method, c.url, bytes.NewReader(c.body))
			if c.contentType != "" {
				r.Header.Set("Content-Type", c.contentType)
			}
			ctx := scopedTestCtx("master1", "audit-world")
			ctx.User = &model.User{ID: 7}
			audit(c.handler).ServeHTTP(httptest.NewRecorder(), withReqCtx(r, ctx))
			if row == nil {
				t.Fatal("no audit row")
			}
			if row.ClientID.String != c.wantClient || row.Action.String != c.wantAction {
				t.Fatalf("audit row: clientId = %q, action = %q, want %q and %q", row.ClientID.String, row.Action.String, c.wantClient, c.wantAction)
			}
		})
	}
}
