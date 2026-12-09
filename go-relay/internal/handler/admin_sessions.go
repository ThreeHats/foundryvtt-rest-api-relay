package handler

import (
	"net/http"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/worker"
	"github.com/go-chi/chi/v5"
)

func AdminSessionsRouter(db *database.DB, headless *worker.HeadlessManager) chi.Router {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		if headless == nil {
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"total":    0,
				"sessions": []any{},
			})
			return
		}
		// Every tenant: this route is behind the admin JWT.
		sessions := headless.ListAllSessions()
		// The Foundry username is a credential identifier, so it stays out.
		safeSessions := make([]map[string]any, 0, len(sessions))
		for _, s := range sessions {
			safeSessions = append(safeSessions, map[string]any{
				"sessionId":    s.SessionID,
				"clientId":     s.ClientID,
				"foundryUrl":   s.FoundryURL,
				"worldName":    s.WorldName,
				"startedAt":    s.StartedAt,
				"lastActivity": s.LastActivity,
			})
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"total":    len(safeSessions),
			"sessions": safeSessions,
		})
	})

	r.Delete("/{id}", func(w http.ResponseWriter, req *http.Request) {
		if headless == nil {
			helpers.WriteError(w, http.StatusServiceUnavailable, "Headless sessions disabled")
			return
		}
		id := chi.URLParam(req, "id")
		if err := headless.EndSession(id); err != nil {
			helpers.WriteError(w, http.StatusNotFound, "Session not found, or the relay could not end it")
			return
		}
		auditAdmin(req, db, "session.kill", "headless_session", id, "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Session ended"})
	})

	return r
}
