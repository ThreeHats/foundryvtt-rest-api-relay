package handler

import (
	"net/http"
	"strconv"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/go-chi/chi/v5"
)

// PII-safe: user IDs only, never emails.
func AdminMetricsRouter() chi.Router {
	r := chi.NewRouter()

	r.Get("/overview", func(w http.ResponseWriter, req *http.Request) {
		helpers.WriteJSON(w, http.StatusOK, metrics.Global.Overview())
	})

	r.Get("/by-endpoint", func(w http.ResponseWriter, req *http.Request) {
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"endpoints": metrics.Global.ByEndpoint(),
		})
	})

	r.Get("/top-consumers", func(w http.ResponseWriter, req *http.Request) {
		limit := 10
		if v := req.URL.Query().Get("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
				limit = n
			}
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"users": metrics.Global.TopConsumers(limit),
		})
	})

	r.Get("/errors", func(w http.ResponseWriter, req *http.Request) {
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"errorsTotal": metrics.Global.Errors(),
		})
	})

	return r
}
