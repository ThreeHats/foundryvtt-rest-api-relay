package handler

import (
	"net/http"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/worker"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

type AdminDeps struct {
	DB               *database.DB
	Cfg              *config.Config
	ClientManager    *ws.ClientManager
	PendingReqs      *ws.PendingRequests
	Headless         *worker.HeadlessManager
	Redis            *config.RedisClient
	Version          string
	AdminPageHandler http.HandlerFunc // serves public-dist/admin/index.html at GET /admin
}

func AdminRouter(deps *AdminDeps) chi.Router {
	r := chi.NewRouter()

	// No CSP on the page itself: script-src 'self' would block Astro's inline
	// bootstrap and the theme script, breaking Svelte hydration.
	if deps.AdminPageHandler != nil {
		r.Get("/", deps.AdminPageHandler)
	}

	authCfg := buildAdminAuthConfig(deps.Cfg)

	r.Group(func(api chi.Router) {
		api.Use(appmw.AdminCSP)

		api.Mount("/auth", AdminAuthRouter(deps.DB, authCfg))

		api.Route("/api", func(apiRoutes chi.Router) {
			apiRoutes.Group(func(protected chi.Router) {
				protected.Use(appmw.RequireAdmin(deps.DB, authCfg))

				// The JWT covers it: a failed test embeds the response body,
				// which can hold a key, a connection token or a one-time code.
				// The IP allowlist is empty unless the operator sets it.
				protected.Get("/tests/report", TestReportHandler)
				protected.Mount("/users", AdminUsersRouter(deps.DB, deps.Cfg, deps.ClientManager))
				protected.Mount("/keys", AdminKeysRouter(deps.DB))
				protected.Mount("/clients", AdminClientsRouter(deps.DB, deps.ClientManager))
				protected.Mount("/audit-logs", AdminAuditRouter(deps.DB))
				protected.Mount("/activity", AdminActivityRouter(deps.DB))
				protected.Mount("/headless-sessions", AdminSessionsRouter(deps.DB, deps.Headless))
				protected.Mount("/system/health", AdminHealthRouter(deps.Cfg, deps.ClientManager, deps.PendingReqs, deps.Headless, deps.Redis, deps.Version))
				protected.Mount("/ops", AdminOpsRouter(deps.DB, deps.ClientManager))
				protected.Mount("/subscriptions", AdminSubscriptionsRouter(deps.DB))
				protected.Mount("/metrics", AdminMetricsRouter())
				protected.Mount("/tests", AdminTestRunnerRouter(deps.DB, deps.Cfg))
				protected.Mount("/alerts", AdminAlertsRouter(deps.DB))
			})
		})
	})

	return r
}

// AdminSessionMaxHours is the longest admin session: ADMIN_SESSION_MAX_HOURS,
// or 8 when that value is not positive.
func AdminSessionMaxHours(cfg *config.Config) int {
	if cfg.AdminSessionMaxHours <= 0 {
		return 8
	}
	return cfg.AdminSessionMaxHours
}

func buildAdminAuthConfig(cfg *config.Config) *appmw.AdminAuthConfig {
	secret := cfg.AdminJWTSecret
	if secret == "" {
		// EnsureSecrets should have caught this; last-resort guard.
		log.Fatal().Msg("ADMIN_JWT_SECRET is empty. This must never happen after EnsureSecrets()")
	}
	maxHrs := AdminSessionMaxHours(cfg)
	isProd := cfg.IsProduction()
	// Long dev sessions spare the operator a re-login during a work session.
	tokenTTL := appmw.DefaultAccessTTL
	if !isProd {
		tokenTTL = time.Duration(maxHrs) * time.Hour
	}
	return &appmw.AdminAuthConfig{
		JWTSecret:     []byte(secret),
		SessionMaxHrs: maxHrs,
		TokenTTL:      tokenTTL,
		SecureCookies: cfg.AdminSecureCookies,
	}
}
