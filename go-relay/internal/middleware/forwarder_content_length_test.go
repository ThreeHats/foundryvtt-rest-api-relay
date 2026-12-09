package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestForwardKeepsTheContentLength: the peer takes the read time of an upload
// from the Content-Length. A forward that sends the body in chunks gives the
// peer no length.
func TestForwardKeepsTheContentLength(t *testing.T) {
	const body = `{"path":"worlds/a/map.webp","data":"0123456789"}`
	var length int64
	var wire string
	// The fake peer keeps the request in the form that the transport sends.
	rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		length = r.ContentLength
		var buf bytes.Buffer
		if err := r.Write(&buf); err != nil {
			return nil, err
		}
		wire = buf.String()
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
			Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
	})
	prev := forwardClient
	forwardClient = &http.Client{Transport: rt}
	t.Cleanup(func() { forwardClient = prev })
	f := &RequestForwarder{appName: "relay", internalPort: "3010", maxCopyBytes: 1 << 20, maxUploadMB: 500}

	w := httptest.NewRecorder()
	f.forwardRequest(w, httptest.NewRequest(http.MethodPost, "/upload?clientId=w", strings.NewReader(body)), "peer")
	if w.Code != http.StatusOK {
		t.Fatalf("forward status = %d, want 200 (body=%s)", w.Code, w.Body.String())
	}

	if length != int64(len(body)) {
		t.Errorf("ContentLength at the peer = %d, want %d", length, len(body))
	}
	head, sent, _ := strings.Cut(wire, "\r\n\r\n")
	if strings.Contains(strings.ToLower(head), "transfer-encoding: chunked") {
		t.Errorf("the forward sends a chunked body:\n%s", head)
	}
	if sent != body {
		t.Errorf("body at the peer = %q, want %q", sent, body)
	}
}
