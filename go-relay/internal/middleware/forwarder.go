package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/rs/zerolog/log"
)

// Shared, so connections to Fly.io instances pool.
var forwardClient = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     30 * time.Second,
	},
}

// No overall timeout: an SSE stream lives as long as its subscriber.
var sseForwardClient = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       0, // no idle timeout for long-lived streams
		ResponseHeaderTimeout: 15 * time.Second,
	},
	Timeout: 0, // no deadline, bound to the request context
}

type RequestForwarder struct {
	redis        *config.RedisClient
	instanceID   string
	appName      string
	internalPort string
	maxCopyBytes int64
	maxUploadMB  int
}

func NewRequestForwarder(redis *config.RedisClient, cfg *config.Config) *RequestForwarder {
	// Twice the upload limit: a download can carry the largest permitted
	// file plus JSON and base64 overhead. An upload limit of 0 or less means
	// no limit, thus the copy has no cap then.
	maxUploadMB := max(cfg.MaxUploadSizeMB, 0)
	maxCopy := int64(math.MaxInt64)
	if maxUploadMB > 0 {
		maxCopy = 2 * int64(maxUploadMB) << 20
	}
	return &RequestForwarder{
		redis:        redis,
		instanceID:   cfg.InstanceID(),
		appName:      cfg.AppName,
		internalPort: cfg.FlyInternalPort,
		maxCopyBytes: maxCopy,
		maxUploadMB:  maxUploadMB,
	}
}

func (f *RequestForwarder) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.redis == nil || !f.redis.IsConnected() || f.appName == "" {
			next.ServeHTTP(w, r)
			return
		}

		if !forwardable(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		apiKey := r.Header.Get("x-api-key")
		if apiKey == "" {
			next.ServeHTTP(w, r)
			return
		}

		ctx := r.Context()
		var targetInstanceID string

		clientID := clientIDForRouting(r)
		if clientID != "" {
			instanceID, err := f.redis.SafeGet(ctx, fmt.Sprintf("client:%s:instance", clientID))
			if err == nil && instanceID != "" && instanceID != f.instanceID {
				targetInstanceID = instanceID
				log.Info().
					Str("clientId", clientID).
					Str("targetInstance", targetInstanceID).
					Str("thisInstance", f.instanceID).
					Msg("Client on different instance")
			}
		}

		if targetInstanceID == "" {
			next.ServeHTTP(w, r)
			return
		}

		// A fixed timeout would kill an SSE stream mid-flight.
		if r.Header.Get("Accept") == "text/event-stream" {
			f.forwardSSE(w, r, targetInstanceID)
			return
		}

		f.forwardRequest(w, r, targetInstanceID)
	})
}

// forwardable is false for /admin: no admin route needs the instance that holds
// a world, and the admin IP allowlist must run before a hop over the private
// network.
func forwardable(path string) bool {
	if path == "/health" || strings.HasPrefix(path, "/static") || path == "/" {
		return false
	}
	return path != "/admin" && !strings.HasPrefix(path, "/admin/")
}

// timeoutFor gives the time that a forwarded request can take. An upload gets
// the read time of the largest body plus the wait for the module, thus it
// grows with MAX_UPLOAD_SIZE_MB. With no upload limit, the time comes from the
// Content-Length of the request, and a body of unknown size gets the time of
// forwardUnknownUploadMB.
//
// Each other value is the longest time that the handler on the peer can take,
// plus a margin. A shorter time gives 502 for a call that succeeds on a local
// world, while the module continues with the work.
func (f *RequestForwarder) timeoutFor(path string, contentLength int64) time.Duration {
	switch path {
	case "/upload":
		mb := int64(f.maxUploadMB)
		if mb == 0 {
			mb = forwardUnknownUploadMB
			if contentLength >= 0 {
				mb = (contentLength + 1<<20 - 1) >> 20
			}
		}
		return 100*time.Second + time.Duration(mb)*3*time.Second
	case "/batch":
		return forwardBatchTimeout
	}
	return forwardRouteTimeout
}

const (
	// The size in MB that sets the time of an upload with no Content-Length
	// when there is no upload limit. It is the default of MAX_UPLOAD_SIZE_MB.
	forwardUnknownUploadMB = 500
	// The longest route timeout in the handler package is 60 s.
	forwardRouteTimeout = 65 * time.Second
	// The total budget of POST /batch in the handler package is 540 s. The
	// value stays under the 600 s write timeout of the server.
	forwardBatchTimeout = 550 * time.Second
)

func (f *RequestForwarder) forwardRequest(w http.ResponseWriter, r *http.Request, targetInstanceID string) {
	port := f.internalPort
	if port == "" {
		port = "3010"
	}
	targetURL := fmt.Sprintf("http://%s.vm.%s.internal:%s%s", targetInstanceID, f.appName, port, r.RequestURI)
	log.Info().Str("url", targetURL).Msg("Forwarding request")

	timeout := f.timeoutFor(r.URL.Path, r.ContentLength)

	// The server ReadTimeout of 30 s would cut the upload body that this
	// instance streams to the target. The deadlines get the same budget as the
	// forward.
	if r.URL.Path == "/upload" {
		rc := http.NewResponseController(w)
		deadline := time.Now().Add(timeout)
		if err := errors.Join(rc.SetReadDeadline(deadline), rc.SetWriteDeadline(deadline)); err != nil {
			log.Warn().Err(err).Msg("Forward of an upload: could not set the deadlines, the server timeouts apply")
		}
	}

	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	defer cancel()

	proxyReq, err := http.NewRequestWithContext(ctx, r.Method, targetURL, r.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create proxy request")
		http.Error(w, "Bad Gateway: failed to forward request", http.StatusBadGateway)
		return
	}
	// The peer takes the read time of an upload from the Content-Length. With
	// no length, it uses the time of the largest body.
	proxyReq.ContentLength = r.ContentLength

	for key, values := range r.Header {
		if strings.EqualFold(key, "host") {
			continue
		}
		for _, v := range values {
			proxyReq.Header.Add(key, v)
		}
	}
	SetForwardedClientIP(proxyReq, r)

	resp, err := forwardClient.Do(proxyReq)
	if err != nil {
		log.Error().Err(err).Str("targetInstance", targetInstanceID).Msg("Forward request failed")
		http.Error(w, "Bad Gateway: upstream instance unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		lower := strings.ToLower(key)
		if lower == "connection" || lower == "content-length" || lower == "transfer-encoding" {
			continue
		}
		// Replace: the middleware of this instance already set the CORS and
		// security headers, and the peer sets them again.
		w.Header()[key] = values
	}

	w.WriteHeader(resp.StatusCode)
	// Bounded: a peer that never stops sending must not hold this connection.
	io.Copy(w, io.LimitReader(resp.Body, f.maxCopyBytes))
}

// RegisterForwardedSSE registers the cancel function of an SSE stream that this
// instance proxies to a peer, thus a shutdown can end it. The server sets it at
// start. It gives the unregister function.
var RegisterForwardedSSE func(clientID string, cancel context.CancelFunc) (unregister func())

// forwardSSE proxies an SSE subscription with no fixed timeout, bounded only by
// the original request context, and flushes each event immediately.
func (f *RequestForwarder) forwardSSE(w http.ResponseWriter, r *http.Request, targetInstanceID string) {
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	if RegisterForwardedSSE != nil {
		defer RegisterForwardedSSE(r.URL.Query().Get("clientId"), cancel)()
	}
	r = r.WithContext(ctx)

	port := f.internalPort
	if port == "" {
		port = "3010"
	}
	targetURL := fmt.Sprintf("http://%s.vm.%s.internal:%s%s", targetInstanceID, f.appName, port, r.RequestURI)
	log.Info().Str("url", targetURL).Msg("Forwarding SSE request")

	proxyReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create SSE proxy request")
		http.Error(w, "Bad Gateway: failed to forward SSE", http.StatusBadGateway)
		return
	}
	for key, values := range r.Header {
		if strings.EqualFold(key, "host") {
			continue
		}
		for _, v := range values {
			proxyReq.Header.Add(key, v)
		}
	}
	SetForwardedClientIP(proxyReq, r)

	resp, err := sseForwardClient.Do(proxyReq)
	if err != nil {
		log.Error().Err(err).Str("targetInstance", targetInstanceID).Msg("SSE forward failed")
		http.Error(w, "Bad Gateway: upstream SSE unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for key, values := range resp.Header {
		lower := strings.ToLower(key)
		if lower == "connection" || lower == "content-length" || lower == "transfer-encoding" {
			continue
		}
		// Replace: the middleware of this instance already set the CORS and
		// security headers, and the peer sets them again.
		w.Header()[key] = values
	}
	w.WriteHeader(resp.StatusCode)

	flusher, canFlush := w.(http.Flusher)
	rc := http.NewResponseController(w)
	buf := make([]byte, 4096)
	canMoveDeadline := true
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			// The server write timeout counts from the start of the request.
			// Move the deadline at each write, or the stream ends at that time.
			if canMoveDeadline {
				if derr := rc.SetWriteDeadline(time.Now().Add(proxiedSSEWriteTimeout)); errors.Is(derr, http.ErrNotSupported) {
					// A response wrapper with no Unwrap hides the connection.
					// The stream still works until the server write timeout.
					canMoveDeadline = false
					log.Warn().Str("path", r.URL.Path).Msg("Proxied SSE: the response writer has no write deadline, thus the stream ends at the server write timeout")
				} else if derr != nil {
					// The connection is in a state that the next write cannot
					// use. End the stream: the client then connects again.
					log.Warn().Err(derr).Str("path", r.URL.Path).Msg("Proxied SSE: could not move the write deadline. The stream ends")
					break
				}
			}
			if _, werr := w.Write(buf[:n]); werr != nil {
				break
			}
			if canFlush {
				flusher.Flush()
			}
		}
		if err != nil {
			break
		}
	}
}

// proxiedSSEWriteTimeout is the time one write of a proxied stream can take.
const proxiedSSEWriteTimeout = 30 * time.Second

// A batch body that names its client after this point is not forwarded: it
// stays on the instance that received it.
const routingBodyPeekLimit = 1 << 20 // 1 MB

type bodyReadCloser struct {
	io.Reader
	io.Closer
}

// clientIDForRouting also looks in the JSON body, because POST /batch names its
// world there. A batch with no routing clientId stays on this instance.
func clientIDForRouting(r *http.Request) string {
	if id := r.URL.Query().Get("clientId"); id != "" {
		return id
	}
	if r.Method != http.MethodPost || r.URL.Path != "/batch" || r.Body == nil {
		return ""
	}
	return peekBodyClientID(r)
}

// peekBodyClientID puts the bytes back, so the handler still reads a complete
// body. A body past the peek limit is given up on rather than buffered.
//
// The buffer grows with the bytes that arrive. A fixed buffer would let an
// unauthenticated request (this middleware runs before authentication) ask
// for the whole peek limit with a body of a few bytes.
func peekBodyClientID(r *http.Request) string {
	orig := r.Body

	// A declared length past the peek limit needs no read at all.
	if r.ContentLength > routingBodyPeekLimit {
		log.Warn().
			Str("path", r.URL.Path).
			Int64("contentLength", r.ContentLength).
			Msg("Batch body is larger than the routing peek limit. The request stays on this instance: put clientId in the query to route it")
		return ""
	}

	var buf bytes.Buffer
	n, err := buf.ReadFrom(io.LimitReader(orig, routingBodyPeekLimit))
	if err != nil {
		r.Body = bodyReadCloser{Reader: io.MultiReader(&buf, orig), Closer: orig}
		return ""
	}

	if n >= routingBodyPeekLimit {
		// The limit stopped the read, so the JSON is incomplete: no forward.
		r.Body = bodyReadCloser{Reader: io.MultiReader(&buf, orig), Closer: orig}
		log.Warn().
			Str("path", r.URL.Path).
			Int64("peekBytes", n).
			Msg("Batch body is larger than the routing peek limit. The request stays on this instance: put clientId in the query to route it")
		return ""
	}

	raw := buf.Bytes()
	r.Body = bodyReadCloser{Reader: bytes.NewReader(raw), Closer: orig}

	var body struct {
		ClientID string `json:"clientId"`
	}
	if jsonErr := json.Unmarshal(raw, &body); jsonErr != nil {
		return ""
	}
	return body.ClientID
}
