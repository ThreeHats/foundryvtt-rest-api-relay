package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// AuditLogMiddleware records authenticated API-key calls. Strictly best-effort:
// record must never block, and the recorder drops entries on a full queue. A nil
// record turns the audit off.
//
// Chain position matters: it must run AFTER AuthMiddleware, which fills the
// request context, and it must wrap the handler to see the AuditClientID and
// AuditAction that CreateAPIRoute writes through the shared pointer. A limit
// that answers 429 before this middleware gets its row from
// AuditRefusedMiddleware.
func AuditLogMiddleware(record func(*model.ApiAuditLog)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if record == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			if reached, ok := r.Context().Value(auditReachedKey).(*bool); ok {
				*reached = true
			}
			rec := &statusRecorder{ResponseWriter: w, status: 200}
			// A handler that panics must also leave a row. The recoverer of the
			// server answers that call with 500, thus the row has 500, and the
			// panic continues to the recoverer.
			defer func() {
				if p := recover(); p != nil {
					recordAuditEntry(record, r, http.StatusInternalServerError, start)
					panic(p)
				}
			}()
			next.ServeHTTP(rec, r)
			recordAuditEntry(record, r, rec.status, start)
		})
	}
}

// recordAuditEntry builds the row of one call and gives it to record.
func recordAuditEntry(record func(*model.ApiAuditLog), r *http.Request, status int, start time.Time) {
	reqCtx := helpers.GetRequestContext(r)
	if reqCtx == nil || reqCtx.IsSessionAuth {
		// API-key calls only: session traffic has its own activity log.
		return
	}
	user, ok := reqCtx.GetUser()
	if !ok {
		return
	}

	entry := &model.ApiAuditLog{
		UserID:    user.ID,
		Method:    r.Method,
		Path:      r.URL.Path,
		Status:    status,
		LatencyMs: time.Since(start).Milliseconds(),
		CreatedAt: model.NewSQLiteTime(time.Now()),
	}
	if reqCtx.ScopedKey != nil {
		entry.KeyID = sql.NullInt64{Int64: reqCtx.ScopedKey.ID, Valid: true}
		entry.KeyPrefix = reqCtx.ScopedKey.KeyPrefix
	}
	if reqCtx.AuditClientID != "" {
		entry.ClientID = sql.NullString{String: reqCtx.AuditClientID, Valid: true}
	}
	if reqCtx.AuditAction != "" {
		entry.Action = sql.NullString{String: reqCtx.AuditAction, Valid: true}
	}
	record(entry)
}

type auditContextKey string

// auditReachedKey holds a *bool that AuditLogMiddleware sets. It tells
// AuditRefusedMiddleware that the call has its normal row.
const auditReachedKey auditContextKey = "auditReached"

// AuditRefusedMiddleware records a call of a valid key that a limit refused
// with 429: the monthly limit of the key, the per-minute limit of the key, or
// the monthly limit of the account. These limits answer before
// AuditLogMiddleware runs, thus without this middleware the owner cannot see
// in the audit log that a key is at a limit.
//
// A client at a limit can send refused calls without end, and one row for each
// would push the other rows out of the table. Thus one key gets one such row
// for each minute. The row tells that the key was refused in that minute, not
// how many times.
//
// Chain position: BEFORE AuthMiddleware, because that middleware answers 429
// for the monthly limit of a key. A call with no valid key (401) has no
// identity and gets no row. A nil record turns the audit off.
func AuditRefusedMiddleware(record func(*model.ApiAuditLog)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if record == nil {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			reached := false
			rec := &statusRecorder{ResponseWriter: w, status: 200}
			next.ServeHTTP(rec, r.WithContext(context.WithValue(r.Context(), auditReachedKey, &reached)))
			if rec.status != http.StatusTooManyRequests || reached {
				return
			}
			recordRefusedAuditEntry(record, r, start)
		})
	}
}

// recordRefusedAuditEntry writes the row of a call that a limit refused. The
// auth middleware does not give its request context to an outer middleware,
// thus the identity comes from the auth cache. Each of the three limits
// answers after the auth put the key there. A session call is not an API-key
// call and gets no row.
func recordRefusedAuditEntry(record func(*model.ApiAuditLog), r *http.Request, start time.Time) {
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" || hasBearerHeader(r) {
		return
	}
	cached, ok := getCachedAuth(model.HashAPIKey(apiKey))
	if !ok || cached.user == nil || cached.scopedKey == nil {
		return
	}
	now := time.Now()
	if !refusedAuditGate.allow(cached.scopedKey.ID, now) {
		return
	}
	record(&model.ApiAuditLog{
		UserID: cached.user.ID,
		KeyID:  sql.NullInt64{Int64: cached.scopedKey.ID, Valid: true},
		// The cached row holds the prefix of the key in place of the key.
		KeyPrefix: keyPrefix(cached.scopedKey.Key),
		Method:    r.Method,
		Path:      r.URL.Path,
		Status:    http.StatusTooManyRequests,
		LatencyMs: now.Sub(start).Milliseconds(),
		CreatedAt: model.NewSQLiteTime(now),
	})
}

// refusedAuditInterval is the time in which one key gets one row for its
// refused calls.
const refusedAuditInterval = time.Minute

// refusedAuditSweepSize is the number of keys in the gate at which a call
// removes the old entries.
const refusedAuditSweepSize = 1024

// refusedAuditLimiter remembers when each key got its last row for a refused
// call. Only a valid key gets an entry, thus the number of keys of the relay
// bounds the map.
type refusedAuditLimiter struct {
	mu   sync.Mutex
	last map[int64]time.Time
}

var refusedAuditGate = &refusedAuditLimiter{last: make(map[int64]time.Time)}

// allow reports whether the key can get a row at now, and counts that row.
func (l *refusedAuditLimiter) allow(keyID int64, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if last, ok := l.last[keyID]; ok && now.Sub(last) < refusedAuditInterval {
		return false
	}
	if len(l.last) >= refusedAuditSweepSize {
		for id, last := range l.last {
			if now.Sub(last) >= refusedAuditInterval {
				delete(l.last, id)
			}
		}
	}
	l.last[keyID] = now
	return true
}

// ResetRefusedAuditGate forgets the refused calls of each key. Tests call it:
// the key IDs of a new test database start again at 1.
func ResetRefusedAuditGate() {
	refusedAuditGate.mu.Lock()
	refusedAuditGate.last = make(map[int64]time.Time)
	refusedAuditGate.mu.Unlock()
}
