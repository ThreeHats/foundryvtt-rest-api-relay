package handler

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// pngBytes is the start of a PNG file. The relay does not read the image, thus
// the signature and a few bytes are sufficient.
var pngBytes = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0xff, 0x00}

func TestUploadHandlerBodyLimit(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	newWSRig(t, mgr).connect(t, "w", "master1")
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})
	big := strings.Repeat("a", 3<<19)

	cases := []struct {
		name, contentType, body string
	}{
		{"json", "application/json", `{"path":"uploads","filename":"t.txt","fileData":"` + big + `"}`},
		{"binary", "application/octet-stream", big},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/upload?clientId=w&path=uploads&filename=t.bin",
				strings.NewReader(c.body))
			r.Header.Set("Content-Type", c.contentType)
			w := httptest.NewRecorder()
			handler(w, withReqCtx(r, scopedTestCtx("master1", "w")))
			if w.Code != http.StatusRequestEntityTooLarge {
				t.Fatalf("status = %d, want 413 (body=%s)", w.Code, w.Body.String())
			}
		})
	}
}

func TestUploadHandlerBinaryDataURL(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "upload-bin-world", "master1")
	captured := autoRespond(pending, world)
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})

	cases := []struct {
		name, query, contentType, wantMIME string
	}{
		{"content type", "", "image/png", "image/png"},
		{"mimeType param wins", "&mimeType=image/webp", "image/png", "image/webp"},
		{"content type params dropped", "", "image/png; name=x", "image/png"},
		{"fallback", "", "application/x-unknown-garbage;;", "application/octet-stream"},
		{"invalid mimeType param ignored", "&mimeType=x%3Bbase64%2CAAAA", "image/png", "image/png"},
		{"mimeType param params dropped", "&mimeType=image%2Fwebp%3B%20q%3D1", "image/png", "image/webp"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost,
				"/upload?clientId=upload-bin-world&path=uploads&filename=t.png"+c.query, bytes.NewReader(pngBytes))
			r.Header.Set("Content-Type", c.contentType)
			m := forwarded(t, handler, withReqCtx(r, scopedTestCtx("master1", "upload-bin-world")), captured)
			fd, _ := m["fileData"].(string)
			prefix := "data:" + c.wantMIME + ";base64,"
			if !strings.HasPrefix(fd, prefix) {
				t.Fatalf("fileData = %q, want prefix %q", fd, prefix)
			}
			got, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(fd, prefix))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !bytes.Equal(got, pngBytes) {
				t.Fatalf("decoded bytes = %v, want %v", got, pngBytes)
			}
		})
	}
}

func TestUploadHandlerPendingMaxAge(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "upload-age-world", "master1")
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})

	maxAge := make(chan time.Duration, 1)
	go func() {
		m := <-world.msgs
		reqID, _ := m["requestId"].(string)
		req, ok := pending.Load(reqID)
		if ok {
			maxAge <- req.MaxAge
		} else {
			maxAge <- 0
		}
		pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
	}()

	r := httptest.NewRequest(http.MethodPost,
		"/upload?clientId=upload-age-world&path=uploads&filename=t.bin", bytes.NewReader(make([]byte, 1<<19)))
	r.Header.Set("Content-Type", "application/octet-stream")
	w := httptest.NewRecorder()
	handler(w, withReqCtx(r, scopedTestCtx("master1", "upload-age-world")))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	if got, want := <-maxAge, 61*time.Second; got != want {
		t.Fatalf("MaxAge = %v, want %v", got, want)
	}
}

func TestUploadTimes(t *testing.T) {
	if got := uploadWaitTime(100 << 20); got != 260*time.Second {
		t.Errorf("uploadWaitTime(100 MB) = %v, want 260s", got)
	}
	if got := uploadWaitTime(0); got != 60*time.Second {
		t.Errorf("uploadWaitTime(0) = %v, want 60s", got)
	}
}

// TestUploadSlowBodyPassesReadTimeout: the body of an upload arrives slower
// than the server ReadTimeout. The handler moves the read deadline, thus the
// upload passes. The request goes through the middlewares that wrap the
// ResponseWriter on the real server.
func TestUploadSlowBodyPassesReadTimeout(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	world := newWSRig(t, mgr).connect(t, "slow-world", "master1")
	autoRespond(pending, world)
	upload := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})

	audit := appmw.AuditLogMiddleware(func(*model.ApiAuditLog) {})
	withCtx := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upload(w, withReqCtx(r, scopedTestCtx("master1", "slow-world")))
	})
	srv := httptest.NewUnstartedServer(appmw.MetricsMiddleware(appmw.BodyLimit(1 << 20)(audit(withCtx))))
	srv.Config.ReadTimeout = 300 * time.Millisecond
	srv.Start()
	defer srv.Close()

	const parts = 8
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
	req, err := http.NewRequest(http.MethodPost,
		srv.URL+"/upload?clientId=slow-world&path=uploads&filename=t.png", pr)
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
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", resp.StatusCode, body)
	}
}

// TestUploadReadTimeFollowsContentLength: the read time comes from the size
// that the caller declared, not from the largest permitted size.
func TestUploadReadTimeFollowsContentLength(t *testing.T) {
	cases := []struct {
		name          string
		contentLength int64
		maxMB         int
		want          time.Duration
	}{
		{"no length uses the limit", -1, 500, 530 * time.Second},
		{"empty body", 0, 500, 30 * time.Second},
		{"one byte counts as 1 MB", 1, 500, 31 * time.Second},
		{"10 MB", 10 << 20, 500, 40 * time.Second},
		{"10 MB and 1 byte", 10<<20 + 1, 500, 41 * time.Second},
		{"at the limit", 500 << 20, 500, 530 * time.Second},
		{"over the limit uses the limit", 900 << 20, 500, 530 * time.Second},
		{"no limit, no length", -1, 0, 530 * time.Second},
		{"no limit, 10 MB", 10 << 20, 0, 40 * time.Second},
		{"no limit, 2000 MB", 2000 << 20, 0, 2030 * time.Second},
		{"negative limit is no limit", 2000 << 20, -1, 2030 * time.Second},
	}
	for _, c := range cases {
		if got := uploadReadTime(c.contentLength, c.maxMB); got != c.want {
			t.Errorf("%s: uploadReadTime(%d, %d) = %v, want %v", c.name, c.contentLength, c.maxMB, got, c.want)
		}
	}
}

// An account row can have no hash. Two such accounts must not share one cap.
func TestUploadSlotKeyOfAnAccountWithNoHash(t *testing.T) {
	a := uploadSlotKey(&helpers.RequestContext{User: &model.User{ID: 7}})
	b := uploadSlotKey(&helpers.RequestContext{User: &model.User{ID: 8}})
	if a == "" || b == "" || a == b {
		t.Errorf("slot keys = %q and %q, want two different keys", a, b)
	}
	if got := uploadSlotKey(&helpers.RequestContext{MasterAPIKey: "hash-1", User: &model.User{ID: 7}}); got != "hash-1" {
		t.Errorf("slot key = %q, want the account hash", got)
	}
}

// TestUploadWithNoLimit: with MAX_UPLOAD_SIZE_MB=0 and MAX_JSON_BODY_SIZE_MB=0
// the handler takes a body that a limit of 1 MB refuses. Before, each body
// with a byte in it got 413.
func TestUploadWithNoLimit(t *testing.T) {
	big := strings.Repeat("a", 3<<19)
	cases := []struct {
		name, contentType, body string
	}{
		{"json", "application/json", `{"path":"uploads","filename":"t.txt","pad":"` + big + `","fileData":"data:text/plain;base64,` + big + `"}`},
		{"binary", "application/octet-stream", big},
	}
	for _, limit := range []int{0, -1} {
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				mgr := ws.NewClientManager(nil, "test-instance")
				pending := ws.NewPendingRequests()
				world := newWSRig(t, mgr).connect(t, "w", "master1")
				autoRespond(pending, world)
				handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: limit, MaxUploadSizeMB: limit})
				r := httptest.NewRequest(http.MethodPost, "/upload?clientId=w&path=uploads&filename=t.bin",
					strings.NewReader(c.body))
				r.Header.Set("Content-Type", c.contentType)
				w := httptest.NewRecorder()
				handler(w, withReqCtx(r, scopedTestCtx("master1", "w")))
				if w.Code != http.StatusOK {
					t.Fatalf("limit %d: status = %d, want 200 (body=%s)", limit, w.Code, w.Body.String())
				}
			})
		}
	}
}

// TestUploadRefusesMultipartForm: a form body was saved as the file, with the
// boundary lines in it. Now it gets 415, and nothing goes to the world.
func TestUploadRefusesMultipartForm(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	world := newWSRig(t, mgr).connect(t, "form-world", "master1")
	handler := uploadHandler(mgr, pending, &config.Config{MaxJSONBodySizeMB: 10, MaxUploadSizeMB: 1})

	body := "--XX\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.png\"\r\n\r\nabc\r\n--XX--\r\n"
	for _, contentType := range []string{"multipart/form-data; boundary=XX", "Multipart/Form-Data;boundary=XX", "multipart/form-data"} {
		r := httptest.NewRequest(http.MethodPost, "/upload?clientId=form-world&path=uploads&filename=a.png", strings.NewReader(body))
		r.Header.Set("Content-Type", contentType)
		w := httptest.NewRecorder()
		handler(w, withReqCtx(r, scopedTestCtx("master1", "form-world")))
		if w.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("%s: status = %d, want 415 (body=%s)", contentType, w.Code, w.Body.String())
		}
		for _, want := range []string{"multipart/form-data", "JSON", "fileData", "raw bytes"} {
			if !strings.Contains(w.Body.String(), want) {
				t.Errorf("%s: the error text does not name %q: %s", contentType, want, w.Body.String())
			}
		}
	}
	select {
	case m := <-world.msgs:
		t.Fatalf("the world got a message: %v", m)
	case <-time.After(100 * time.Millisecond):
	}
}
