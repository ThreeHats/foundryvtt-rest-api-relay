package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// Get the API audit log
//
// Returns the API calls that the relay recorded for this account, newest
// first. Each entry holds the timestamp, the key id and prefix, the targeted
// Foundry client, the method, the path, the tunneled WS action, the HTTP
// status, and the latency. The relay records the calls asynchronously and as
// well as it can, and the table has a row cap that prunes the oldest entries.
// Thus this log is an operational audit trail, and not a billing-grade ledger.
// The log also holds a row for each request action on the WebSocket client
// API, with the method `WS` and the path `/ws/api`.
// A call that a usage limit refuses has the status 429. For these calls the
// log holds at most one entry for each key in one minute, thus an entry shows
// that the key was refused in that minute, and not the number of refused
// calls. A call with no valid key gets no entry. GET /key gets no entry, and
// DELETE /key gets one.
// To read it, use the dashboard session of the account: send it as a Bearer
// token in the Authorization header. An x-api-key gets 403, because a scoped
// key is a subject of the audit and not a reader of it.
// @tag Utility
// @param {string} Authorization [header,required] Bearer dashboard session token
// @param {string} since [query] Only entries at/after this RFC3339 timestamp
// @param {string} until [query] Only entries at/before this RFC3339 timestamp
// @param {string} clientId [query] Only entries targeting this Foundry client
// @param {string} path [query] Exact request path, or a prefix pattern with a trailing * (e.g. /tables*)
// @param {number} status [query] Only entries with this HTTP status code
// @param {number} limit [query] Page size (default 50, max 200)
// @param {number} offset [query] Pagination offset
// @returns entries array plus total/limit/offset for pagination
func auditLogHandler(db *database.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}
		if reqCtx.ScopedKey != nil {
			helpers.WriteError(w, http.StatusForbidden,
				"The audit log is only readable with a dashboard session. A scoped key is a subject of the audit, and not a reader of it.")
			return
		}
		user, ok := reqCtx.GetUser()
		if !ok {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		q := r.URL.Query()
		filters := model.ApiAuditLogFilters{
			UserID:   user.ID,
			ClientID: q.Get("clientId"),
			Path:     q.Get("path"),
			Limit:    50,
		}
		if v := q.Get("status"); v != "" {
			s, err := strconv.Atoi(v)
			if err != nil || s < 100 || s > 599 {
				helpers.WriteError(w, http.StatusBadRequest, "status must be an HTTP status code (100-599)")
				return
			}
			filters.Status = s
		}
		if v := q.Get("since"); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "since must be an RFC3339 timestamp")
				return
			}
			filters.Since = t
		}
		if v := q.Get("until"); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "until must be an RFC3339 timestamp")
				return
			}
			filters.Until = t
		}
		if v := q.Get("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				filters.Limit = n
			}
		}
		if filters.Limit > 200 {
			filters.Limit = 200
		}
		if v := q.Get("offset"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				filters.Offset = n
			}
		}

		// Count and page are separate queries against an async writer. One read
		// snapshot holds both, so that the total agrees with the rows beside it.
		var entries []*model.ApiAuditLog
		var total int64
		err := db.WithReadSnapshot(r.Context(), func(tx *sqlx.Tx) error {
			var qerr error
			entries, total, qerr = db.TxApiAuditLogStore(tx).FindFiltered(r.Context(), filters)
			return qerr
		})
		if err != nil {
			log.Error().Err(err).Msg("audit log: query failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to query the audit log")
			return
		}
		// The raw sql.Null* structs would marshal as {String, Valid}.
		out := make([]map[string]any, 0, len(entries))
		for _, e := range entries {
			entry := map[string]any{
				"id":        e.ID,
				"keyId":     nil,
				"keyPrefix": e.KeyPrefix,
				"clientId":  nil,
				"method":    e.Method,
				"path":      e.Path,
				"action":    nil,
				"status":    e.Status,
				"latencyMs": e.LatencyMs,
				"createdAt": e.CreatedAt,
			}
			if e.KeyID.Valid {
				entry["keyId"] = e.KeyID.Int64
			}
			if e.ClientID.Valid {
				entry["clientId"] = e.ClientID.String
			}
			if e.Action.Valid {
				entry["action"] = e.Action.String
			}
			out = append(out, entry)
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"entries": out,
			"total":   total,
			"limit":   filters.Limit,
			"offset":  filters.Offset,
		})
	}
}
