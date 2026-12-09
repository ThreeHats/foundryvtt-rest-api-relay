package server

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
)

func TestBodyLimitByPath(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mw := bodyLimitByPath(appmw.BodyLimit(1000), appmw.BodyLimit(100), appmw.BodyLimit(10))(next)

	cases := []struct {
		path string
		size int
		want int
	}{
		{"/auth/register", 5, http.StatusOK},
		{"/auth/register", 500, http.StatusRequestEntityTooLarge},
		{"/upload", 500, http.StatusOK},
		{"/batch", 50, http.StatusOK},
		{"/batch", 500, http.StatusRequestEntityTooLarge},
		{"/upload", 5000, http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodPost, c.path, strings.NewReader(strings.Repeat("a", c.size)))
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("POST %s with %d bytes: got %d, want %d", c.path, c.size, rec.Code, c.want)
		}
	}
}

func TestBatchBodyLimitMB(t *testing.T) {
	cases := []struct{ upload, want int }{
		{500, 250},
		{250, 250},
		{100, 100},
		// No upload limit: the batch keeps its own cap.
		{0, 250},
		{-7, 250},
	}
	for _, c := range cases {
		if got := batchBodyLimitMB(c.upload); got != c.want {
			t.Errorf("batchBodyLimitMB(%d) = %d, want %d", c.upload, got, c.want)
		}
	}
}

// TestClientAPIMaxMessageBytes proves that a file of the batch budget fits in
// one /ws/api message as base64.
func TestClientAPIMaxMessageBytes(t *testing.T) {
	for _, upload := range []int{500, 250, 100, 0, -7} {
		file := int64(batchBodyLimitMB(upload)) << 20
		msg := int64(base64.StdEncoding.EncodedLen(int(file))) + 1024
		if got := clientAPIMaxMessageBytes(upload); got < msg || got > msg+2<<20 {
			t.Errorf("clientAPIMaxMessageBytes(%d) = %d, want about %d", upload, got, msg)
		}
	}
}

func TestStatusHasMaxUploadSizeMB(t *testing.T) {
	s := &Server{cfg: &config.Config{MaxUploadSizeMB: 123}}
	rec := httptest.NewRecorder()
	s.statusHandler(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, rec.Body.String())
	}
	if got, ok := body["maxUploadSizeMB"].(float64); !ok || got != 123 {
		t.Fatalf("maxUploadSizeMB = %v, want 123", body["maxUploadSizeMB"])
	}
}

// With no upload limit, /ws/api keeps a message limit that comes from the
// batch cap. A value of 0 or less would turn the read limit of the socket off.
func TestClientAPIMaxMessageBytesWithNoUploadLimit(t *testing.T) {
	want := clientAPIMaxMessageBytes(250)
	for _, upload := range []int{0, -1, -500} {
		if got := clientAPIMaxMessageBytes(upload); got != want || got <= 0 {
			t.Errorf("clientAPIMaxMessageBytes(%d) = %d, want %d", upload, got, want)
		}
	}
}

// The limits as setupRoutes builds them, with both variables at 0 or less.
func TestBodyLimitByPathWithNoLimit(t *testing.T) {
	var read int64
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n, err := io.Copy(io.Discard, r.Body)
		if err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		read = n
	})
	for _, mb := range []int{0, -3} {
		mw := bodyLimitMiddleware(&config.Config{MaxUploadSizeMB: mb, MaxJSONBodySizeMB: mb})(next)
		for _, path := range []string{"/auth/login", "/create", "/upload"} {
			body := strings.Repeat("a", 2<<20)
			rec := httptest.NewRecorder()
			mw.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
			if rec.Code != http.StatusOK || read != int64(len(body)) {
				t.Errorf("limit %d: POST %s got %d and read %d bytes, want 200 and all bytes", mb, path, rec.Code, read)
			}
		}
		rec := httptest.NewRecorder()
		mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("limit %d: GET /api/health got %d, want 200", mb, rec.Code)
		}
		// The batch cap stays: a request that declares more than 250 MB gets 413.
		req := httptest.NewRequest(http.MethodPost, "/batch", strings.NewReader("{}"))
		req.ContentLength = 251 << 20
		rec = httptest.NewRecorder()
		mw.ServeHTTP(rec, req)
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("limit %d: POST /batch of 251 MB got %d, want 413", mb, rec.Code)
		}
	}
}

func TestStatusMaxUploadSizeMBWithNoLimit(t *testing.T) {
	s := &Server{cfg: &config.Config{MaxUploadSizeMB: 0}}
	rec := httptest.NewRecorder()
	s.statusHandler(rec, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v (body=%s)", err, rec.Body.String())
	}
	if got, ok := body["maxUploadSizeMB"].(float64); !ok || got != config.NoUploadLimitMB {
		t.Fatalf("maxUploadSizeMB = %v, want %d", body["maxUploadSizeMB"], config.NoUploadLimitMB)
	}
}
