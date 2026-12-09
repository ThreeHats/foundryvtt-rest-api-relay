package middleware

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestForwardedSSEOutlivesTheServerWriteTimeout: the write timeout of the
// server counts from the start of a request. A stream that this instance
// proxies to a peer must continue after that time. The test goes through a
// real server, because only a real connection has a write deadline.
func TestForwardedSSEOutlivesTheServerWriteTimeout(t *testing.T) {
	const (
		writeTimeout = 300 * time.Millisecond
		events       = 8
		interval     = 100 * time.Millisecond
	)

	// The peer sends one event each interval, for longer than the timeout.
	prevClient := sseForwardClient
	sseForwardClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		pr, pw := io.Pipe()
		go func() {
			for i := 0; i < events; i++ {
				select {
				case <-r.Context().Done():
					pw.CloseWithError(r.Context().Err())
					return
				case <-time.After(interval):
				}
				if _, err := fmt.Fprintf(pw, "data: %d\n\n", i); err != nil {
					return
				}
			}
			pw.Close()
		}()
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/event-stream"}},
			Body: pr, Request: r}, nil
	})}
	t.Cleanup(func() { sseForwardClient = prevClient })

	f := &RequestForwarder{appName: "relay", internalPort: "3010"}
	// The metrics wrapper is in front of the forwarder in the server, thus the
	// deadline call must pass through it.
	srv := httptest.NewUnstartedServer(MetricsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.forwardSSE(w, r, "peer")
	})))
	srv.Config.WriteTimeout = writeTimeout
	srv.Start()
	t.Cleanup(srv.Close)

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/rolls/subscribe?clientId=world-b", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Accept", "text/event-stream")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("open the stream: %v", err)
	}
	defer resp.Body.Close()

	got := 0
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		if strings.HasPrefix(scanner.Text(), "data: ") {
			got++
		}
	}
	if got != events {
		t.Fatalf("the client got %d of %d events (read error: %v): the stream ended at the server write timeout", got, events, scanner.Err())
	}
}
