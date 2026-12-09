package handler

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// stallServer runs the upload handler behind the middlewares that wrap the
// ResponseWriter on the real server, with a short stall time.
func stallServer(t *testing.T, clientID string, maxMB int) *httptest.Server {
	t.Helper()
	old := uploadStallTime
	uploadStallTime = 300 * time.Millisecond
	t.Cleanup(func() { uploadStallTime = old })

	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	autoRespond(pending, newWSRig(t, mgr).connect(t, clientID, "master1"))
	upload := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: maxMB})
	audit := appmw.AuditLogMiddleware(func(*model.ApiAuditLog) {})
	withCtx := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upload(w, withReqCtx(r, scopedTestCtx("master1", clientID)))
	})
	srv := httptest.NewServer(appmw.MetricsMiddleware(audit(withCtx)))
	t.Cleanup(srv.Close)
	return srv
}

// openStalledUpload declares a body of 100 MB, sends 10 bytes and then sends
// nothing more.
func openStalledUpload(t *testing.T, srv *httptest.Server, clientID string) net.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	fmt.Fprintf(conn, "POST /upload?clientId=%s&path=uploads&filename=t.bin HTTP/1.1\r\nHost: relay\r\n"+
		"Content-Type: application/octet-stream\r\nContent-Length: %d\r\n\r\n0123456789", clientID, 100<<20)
	return conn
}

func readResponse(t *testing.T, conn net.Conn, within time.Duration) (int, string) {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(within))
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("no answer in %v: %v", within, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

// TestUploadStalledBodyEndsAndFreesTheSlot: a caller declares a large body and
// sends nothing. The read time of a declared 100 MB is 130 s, and the upload
// held its slot for that time. Two accounts could thus hold all 4 slots of an
// instance with no data. Now the read ends when no byte arrives for the stall
// time, and the slot is free again.
func TestUploadStalledBodyEndsAndFreesTheSlot(t *testing.T) {
	srv := stallServer(t, "stall-world", 200)

	// One account has 2 slots. Both stall.
	first := openStalledUpload(t, srv, "stall-world")
	second := openStalledUpload(t, srv, "stall-world")
	for _, conn := range []net.Conn{first, second} {
		status, body := readResponse(t, conn, 5*time.Second)
		if status != http.StatusBadRequest {
			t.Fatalf("stalled upload: status = %d, want 400 (body=%s)", status, body)
		}
		if strings.TrimSpace(body) != `{"error":"`+uploadTimedOutError+`"}` {
			t.Errorf("stalled upload: body = %s, want the fixed text", body)
		}
		// The text of the read error has the two socket addresses in it.
		for _, leak := range []string{"127.0.0.1", "tcp", "i/o timeout"} {
			if strings.Contains(body, leak) {
				t.Errorf("the answer has %q in it: %s", leak, body)
			}
		}
	}

	// Both slots are free: a third upload of the same account passes.
	req, err := http.NewRequest(http.MethodPost,
		srv.URL+"/upload?clientId=stall-world&path=uploads&filename=t.png", strings.NewReader(string(pngBytes)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "image/png")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("upload after the stalled ones: status = %d, want 200 (body=%s)", resp.StatusCode, body)
	}
}

// TestUploadSlowButLiveBodyPasses: a body that takes longer than the stall
// time in total, but sends some bytes in each interval, is not a stalled body.
func TestUploadSlowButLiveBodyPasses(t *testing.T) {
	srv := stallServer(t, "live-world", 1)

	const parts = 10
	pr, pw := io.Pipe()
	go func() {
		for i := 0; i < parts; i++ {
			time.Sleep(100 * time.Millisecond)
			if _, err := pw.Write(pngBytes); err != nil {
				return
			}
		}
		pw.Close()
	}()
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/upload?clientId=live-world&path=uploads&filename=t.png", pr)
	if err != nil {
		t.Fatal(err)
	}
	req.ContentLength = int64(parts * len(pngBytes))
	req.Header.Set("Content-Type", "image/png")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, want 200 (body=%s)", resp.StatusCode, body)
	}
}
