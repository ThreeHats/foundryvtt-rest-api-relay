package handler

import (
	"net/http"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

func AdminAlertsRouter(db *database.DB) chi.Router {
	r := chi.NewRouter()

	validAlertTypes := map[string]bool{
		// Security
		alerts.TypeFailedAuthSpike:          true,
		alerts.TypeFlaggedConnection:        true,
		alerts.TypeWorldIDCrossAccount:      true,
		alerts.TypeRegistrationSpike:        true,
		alerts.TypeRateLimitBurst:           true,
		alerts.TypeAdminLogin:               true,
		alerts.TypeDuplicateConnectionSpike: true,
		alerts.TypeMetadataMismatchSpike:    true,
		alerts.TypeExecuteJsBurst:           true,
		alerts.TypePasswordResetFlood:       true,
		alerts.TypeInvalidTokenSpike:        true,
		alerts.TypeNewIPForToken:            true,
		alerts.TypeAccountPasswordChange:    true,
		// Operations
		alerts.TypeClientDisconnectSpike: true,
		alerts.TypeSystemUnhealthy:       true,
		alerts.TypeHeadlessSessionFlood:  true,
		alerts.TypeStripePaymentFailed:   true,
		alerts.TypeStripeConfigFault:     true,
		// Analytics
		alerts.TypeNewUserRegistration:           true,
		alerts.TypeNewSubscription:               true,
		alerts.TypeSubscriptionCancelled:         true,
		alerts.TypeUserMonthlyLimitApproach:      true,
		alerts.TypeScopedKeyMonthlyLimitApproach: true,
	}

	r.Get("/config", func(w http.ResponseWriter, req *http.Request) {
		cfg, err := db.AlertConfigStore().Get(req.Context())
		if err != nil {
			log.Error().Err(err).Msg("admin alerts: config read failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to read the alert config")
			return
		}
		subs, err := db.AlertSubscriptionStore().FindAll(req.Context())
		if err != nil {
			log.Error().Err(err).Msg("admin alerts: subscription read failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to read the alert subscriptions")
			return
		}
		type subEntry struct {
			AlertType string `json:"alertType"`
			Channel   string `json:"channel"`
		}
		entries := make([]subEntry, 0, len(subs))
		for _, s := range subs {
			entries = append(entries, subEntry{AlertType: s.AlertType, Channel: s.Channel})
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"discordWebhookUrl": cfg.DiscordWebhookURL,
			"emailDestination":  cfg.EmailDestination,
			"subscriptions":     entries,
		})
	})

	r.Put("/config", func(w http.ResponseWriter, req *http.Request) {
		body, err := parseBody(req)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}

		// The subscription checks come before the first write. A refused
		// request must not change the destinations.
		rawSubs, _ := body["subscriptions"].([]any)
		newSubs := make([]*model.AlertSubscription, 0, len(rawSubs))
		for _, item := range rawSubs {
			m, ok := item.(map[string]any)
			if !ok {
				continue
			}
			at, _ := m["alertType"].(string)
			ch, _ := m["channel"].(string)
			if at == "" || ch == "" {
				helpers.WriteError(w, http.StatusBadRequest, "each subscription must have alertType and channel")
				return
			}
			if !validAlertTypes[at] {
				helpers.WriteError(w, http.StatusBadRequest, "invalid alertType: "+at)
				return
			}
			if ch != "discord" && ch != "email" {
				helpers.WriteError(w, http.StatusBadRequest, "channel must be 'discord' or 'email'")
				return
			}
			newSubs = append(newSubs, &model.AlertSubscription{AlertType: at, Channel: ch, Enabled: true})
		}

		cfg := &model.AlertConfig{
			DiscordWebhookURL: bodyStr(body, "discordWebhookUrl"),
			EmailDestination:  bodyStr(body, "emailDestination"),
		}
		if err := db.AlertConfigStore().Save(req.Context(), cfg); err != nil {
			log.Error().Err(err).Msg("admin alerts: config save failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to save the alert config")
			return
		}
		if err := db.AlertSubscriptionStore().BulkReplace(req.Context(), newSubs); err != nil {
			log.Error().Err(err).Msg("admin alerts: subscription save failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to save the alert subscriptions")
			return
		}

		auditAdmin(req, db, "alerts.config_updated", "alert", "", "")

		type subEntry struct {
			AlertType string `json:"alertType"`
			Channel   string `json:"channel"`
		}
		entries := make([]subEntry, 0, len(newSubs))
		for _, s := range newSubs {
			entries = append(entries, subEntry{AlertType: s.AlertType, Channel: s.Channel})
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"discordWebhookUrl": cfg.DiscordWebhookURL,
			"emailDestination":  cfg.EmailDestination,
			"subscriptions":     entries,
		})
	})

	r.Post("/test", func(w http.ResponseWriter, req *http.Request) {
		body, err := parseBody(req)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		channel := bodyStr(body, "channel")
		if channel != "discord" && channel != "email" {
			helpers.WriteError(w, http.StatusBadRequest, "channel must be 'discord' or 'email'")
			return
		}
		cfg, err := db.AlertConfigStore().Get(req.Context())
		if err != nil {
			log.Error().Err(err).Msg("admin alerts: config read failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to read the alert config")
			return
		}
		dest := ""
		if channel == "discord" {
			dest = cfg.DiscordWebhookURL
		} else {
			dest = cfg.EmailDestination
		}
		if dest == "" {
			helpers.WriteError(w, http.StatusBadRequest, "No destination is configured for this channel")
			return
		}
		if err := alerts.TestChannel(channel, dest); err != nil {
			// The error carries the destination, and the path of a Discord webhook
			// URL is the credential. It goes to the log, never to the body. The
			// metrics middleware copies an error body into every request log.
			log.Warn().Err(err).Str("channel", channel).Msg("admin: test alert failed")
			helpers.WriteError(w, http.StatusInternalServerError, "Test alert failed. Check the destination and try again.")
			return
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Test alert sent"})
	})

	r.Get("/recent", func(w http.ResponseWriter, req *http.Request) {
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"events": alerts.RecentEvents(),
		})
	})

	return r
}
