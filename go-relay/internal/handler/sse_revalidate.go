package handler

import (
	"context"
	"net/http"
	"reflect"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/rs/zerolog/log"
)

// sseRevalidateInterval sets how often an open SSE stream checks its key. The
// key-close broadcast ends the stream at once. This check is the safety net
// when that broadcast is lost. The check reads the auth cache, thus on another
// instance a lost broadcast can keep a changed key in service for the cache TTL
// plus this interval.
var sseRevalidateInterval = 30 * time.Second

// sseAuthRecheck runs the auth of a stream again. It gives the new request
// context, or nil and the status of the refusal.
type sseAuthRecheck func(r *http.Request) (*helpers.RequestContext, int)

// newSSEAuthRecheck sends a copy of the request through the auth middleware
// that admitted the stream. It gives nil for a nil middleware. The middleware
// refuses a key at its own monthly limit with 429. accountLimit is the
// free-tier limit of the account (0 = none): a stream at that limit also gets
// 429, because a stream does not pass the usage middleware again.
func newSSEAuthRecheck(authMw func(http.Handler) http.Handler, accountLimit int) sseAuthRecheck {
	if authMw == nil {
		return nil
	}
	return func(r *http.Request) (*helpers.RequestContext, int) {
		var got *helpers.RequestContext
		h := authMw(http.HandlerFunc(func(_ http.ResponseWriter, r2 *http.Request) {
			got = helpers.GetRequestContext(r2)
		}))
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		// A new context: the copy must not carry the request context of the
		// first auth.
		rw := &discardResponseWriter{header: http.Header{}}
		h.ServeHTTP(rw, r.Clone(ctx))
		if got != nil {
			if appmw.AccountMonthlyLimitReached(got, accountLimit) {
				return nil, http.StatusTooManyRequests
			}
			return got, http.StatusOK
		}
		return nil, rw.status
	}
}

// discardResponseWriter takes the response of the auth middleware when it
// refuses the credential. It keeps the status only. The stream does not send
// that response.
type discardResponseWriter struct {
	header http.Header
	status int
}

func (d *discardResponseWriter) Header() http.Header { return d.header }
func (d *discardResponseWriter) Write(b []byte) (int, error) {
	if d.status == 0 {
		d.status = http.StatusOK
	}
	return len(b), nil
}
func (d *discardResponseWriter) WriteHeader(code int) {
	if d.status == 0 {
		d.status = code
	}
}

// sseRefusalEndsStream tells a refusal of the credential from a failure of the
// check. 401, 403, 404 and 429 (a monthly limit) end the stream. A server
// error does not: a short database fault must not drop every open stream.
func sseRefusalEndsStream(status int) bool {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusTooManyRequests:
		return true
	}
	return false
}

// keyAuthority is the part of a request context that sets what a stream may
// receive. A change of the request count or of the limit does not count.
type keyAuthority struct {
	MasterAPIKey    string
	HasScopedKey    bool
	KeyID           int64
	ScopedClientID  string
	ScopedClientIDs []string
	ScopedUserID    string
	ScopedUserIDs   map[string]string
	Scopes          []string
	Allowlist       []string
	Denylist        []string
}

func authorityOf(rc *helpers.RequestContext) keyAuthority {
	a := keyAuthority{MasterAPIKey: rc.MasterAPIKey}
	if k := rc.ScopedKey; k != nil {
		a.HasScopedKey = true
		a.KeyID = k.ID
		a.ScopedClientID = k.ScopedClientID
		a.ScopedClientIDs = k.ScopedClientIDs
		a.ScopedUserID = k.ScopedUserID
		a.ScopedUserIDs = k.ScopedUserIDs
		a.Scopes = k.Scopes
		a.Allowlist = k.EndpointAllowlist
		a.Denylist = k.EndpointDenylist
	}
	return a
}

// sseAuthorityChange gives the reason to end the stream, or "" while the
// credential holds. As on /ws/api, each change ends the stream. The client then
// connects again and gets the current rules.
func sseAuthorityChange(before, now *helpers.RequestContext) string {
	if now == nil {
		return "Credential is no longer valid"
	}
	if !reflect.DeepEqual(authorityOf(before), authorityOf(now)) {
		return "API key permissions changed"
	}
	return ""
}

// sseRevalidateLoop checks the credential of a stream on a timer until ctx
// ends. It calls cancel when the check fails.
func sseRevalidateLoop(ctx context.Context, cancel context.CancelFunc, r *http.Request, before *helpers.RequestContext, recheck sseAuthRecheck, clientID string) {
	ticker := time.NewTicker(sseRevalidateInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now, status := recheck(r)
			if now == nil && !sseRefusalEndsStream(status) {
				log.Warn().Str("clientId", clientID).Int("status", status).
					Msg("SSE key check could not run; the stream stays open")
				continue
			}
			reason := sseAuthorityChange(before, now)
			if reason == "" {
				continue
			}
			log.Info().Str("clientId", clientID).Str("reason", reason).
				Msg("Closing SSE stream: the credential no longer holds")
			cancel()
			return
		}
	}
}
