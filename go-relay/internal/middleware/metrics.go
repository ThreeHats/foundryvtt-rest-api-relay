package middleware

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

var accessLogFieldsPool = sync.Pool{
	New: func() any { return &AccessLogFields{} },
}

// AccessLogFields is injected before next runs, so the downstream AuthMiddleware
// can backfill userId and keyPrefix through the pointer without rebuilding the
// context upstream.
type AccessLogFields struct {
	UserID    int64
	KeyPrefix string
}

type accessLogFieldsKeyType struct{}

var AccessLogFieldsKey = accessLogFieldsKeyType{}

// GetAccessLogFields returns nil when MetricsMiddleware is not in the chain.
func GetAccessLogFields(r *http.Request) *AccessLogFields {
	f, _ := r.Context().Value(AccessLogFieldsKey).(*AccessLogFields)
	return f
}

// statusRecorder captures the status code and the first 512 bytes of an error
// body. It must implement Hijack and Flush explicitly: embedding
// http.ResponseWriter exposes only that interface's methods, so a WebSocket
// upgrade or an SSE stream would break behind this middleware.
type statusRecorder struct {
	http.ResponseWriter
	status    int
	errorBody []byte // up to 512 bytes of non-2xx response body for log enrichment
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status >= 400 && len(r.errorBody) < 512 {
		remaining := 512 - len(r.errorBody)
		if len(b) <= remaining {
			r.errorBody = append(r.errorBody, b...)
		} else {
			r.errorBody = append(r.errorBody, b[:remaining]...)
		}
	}
	return r.ResponseWriter.Write(b)
}

func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("underlying ResponseWriter does not implement http.Hijacker")
	}
	return hijacker.Hijack()
}

// Unwrap lets http.ResponseController reach the connection. Without it, a
// handler behind this wrapper cannot move the read or write deadline.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func (r *statusRecorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// MetricsMiddleware labels by chi route pattern, not the URL, to bound cardinality.
func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}

		logFields := accessLogFieldsPool.Get().(*AccessLogFields)
		*logFields = AccessLogFields{} // zero before reuse
		defer accessLogFieldsPool.Put(logFields)
		r = r.WithContext(context.WithValue(r.Context(), AccessLogFieldsKey, logFields))

		next.ServeHTTP(rec, r)

		path := chi.RouteContext(r.Context()).RoutePattern()
		if path == "" {
			path = "unknown"
		}
		// gorilla writes the 101 straight to the wire without WriteHeader, so a
		// successful upgrade would log as 200/userId=0. The WS handlers log the
		// real connect and disconnect. Rejected upgrades still appear here.
		if rec.status == 200 && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			return
		}

		duration := time.Since(start)
		metrics.HTTPRequestDuration.WithLabelValues(r.Method, path).Observe(duration.Seconds())
		metrics.HTTPRequestsTotal.WithLabelValues(r.Method, path, strconv.Itoa(rec.status)).Inc()
		metrics.Global.Record(logFields.UserID, path, rec.status)

		if rec.status == 101 {
			return
		}

		var errMsg string
		if rec.status >= 400 && len(rec.errorBody) > 0 {
			var errJSON map[string]any
			if jsonErr := json.Unmarshal(rec.errorBody, &errJSON); jsonErr == nil {
				if msg, ok := errJSON["error"].(string); ok {
					errMsg = msg
				}
			}
		}

		// Dashboard polls are noise; API key callers keep Info so reads stay visible.
		isDashboardRead := r.Method == "GET" && rec.status < 400 && logFields.KeyPrefix == ""
		isAnonPollFail := r.Method == "GET" && rec.status == 401 && logFields.UserID == 0 && logFields.KeyPrefix == ""

		logEvent := log.Info()
		if rec.status >= 500 {
			logEvent = log.Error()
		} else if rec.status >= 400 && !isAnonPollFail {
			logEvent = log.Warn()
		} else if isDashboardRead || isAnonPollFail {
			logEvent = log.Debug()
		}
		logEvent = logEvent.
			Str("method", r.Method).
			Str("path", path).
			Int("status", rec.status).
			Int64("latencyMs", duration.Milliseconds()).
			Int64("userId", logFields.UserID).
			Str("keyPrefix", logFields.KeyPrefix)
		if errMsg != "" {
			logEvent = logEvent.Str("error", errMsg)
		}
		logEvent.Msg("request")
	})
}
