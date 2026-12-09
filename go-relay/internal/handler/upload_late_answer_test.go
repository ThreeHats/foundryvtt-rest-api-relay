package handler

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestUploadGetsTheAnswerOfAWorldThatIsSlowerThanTheReadTime: the read time
// applies to the body only. A world that answers after the read time has
// passed still gives its answer to the caller.
func TestUploadGetsTheAnswerOfAWorldThatIsSlowerThanTheReadTime(t *testing.T) {
	old := uploadReadBase
	uploadReadBase = 0
	t.Cleanup(func() { uploadReadBase = old })

	const clientID = "slow-world"
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	world := newWSRig(t, mgr).connect(t, clientID, "master1")
	go func() {
		for m := range world.msgs {
			reqID, _ := m["requestId"].(string)
			// The read time of a 1 KB body is 1 s here.
			time.Sleep(2500 * time.Millisecond)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}
	}()
	upload := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 200})
	audit := appmw.AuditLogMiddleware(func(*model.ApiAuditLog) {})
	srv := httptest.NewServer(appmw.MetricsMiddleware(audit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upload(w, withReqCtx(r, scopedTestCtx("master1", clientID)))
	}))))
	t.Cleanup(srv.Close)

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/upload?clientId="+clientID+"&path=uploads&filename=t.bin",
		bytes.NewReader(bytes.Repeat([]byte("x"), 1024)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte(`"ok":true`)) {
		t.Fatalf("status %d, body %q: want 200 with the answer of the world", resp.StatusCode, body)
	}
}
