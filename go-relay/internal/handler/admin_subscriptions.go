package handler

import (
	"net/http"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/go-chi/chi/v5"
)

// The answer holds aggregate counts and the shared admin user view, which has
// the email address. It holds no Stripe customer IDs and no payment details.
func AdminSubscriptionsRouter(db *database.DB) chi.Router {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		offset, limit := parsePagination(req)
		users, total, err := db.UserStore().FindAllPaginated(req.Context(), offset, limit)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to query subscriptions")
			return
		}

		// Counts cover the current page only.
		statusCounts := map[string]int{}
		subscribers := make([]adminUserView, 0, len(users))
		for _, u := range users {
			status := "free"
			if u.SubscriptionStatus.Valid && u.SubscriptionStatus.String != "" {
				status = u.SubscriptionStatus.String
			}
			statusCounts[status]++
			if status != "free" {
				subscribers = append(subscribers, newAdminUserView(u))
			}
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"total":        total,
			"offset":       offset,
			"limit":        limit,
			"statusCounts": statusCounts,
			"subscribers":  subscribers,
		})
	})

	return r
}
