package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/cron"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/server"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

var version = "dev"

func main() {
	godotenv.Load()          // .env in current directory
	godotenv.Load("../.env") // .env in parent (worktree root)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	// Re-initialize now that .env is loaded.
	middleware.InitRateLimiters(ctx)
	middleware.InitAdminRateLimiters(ctx)
	middleware.InitAdminSlowDown(ctx)

	cfg := config.Load()

	// Before EnsureSecrets, so a startup warning is formatted correctly.
	setupLogging(cfg.LogLevel)

	if err := cfg.Validate(); err != nil {
		log.Fatal().Err(err).Msg("Invalid configuration")
	}

	if warning := cfg.FrontendURLWarning(); warning != "" {
		log.Warn().Msg(warning)
	}

	// Generated keys go to <dataDir>/.secrets.env, so they survive a restart.
	secrets, err := cfg.EnsureSecrets(cfg.DataDir)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize secrets")
	}
	if secrets.GeneratedEncryptionKey {
		log.Warn().Str("file", secrets.SecretsFilePath).
			Msg("CREDENTIALS_ENCRYPTION_KEY was auto-generated and saved — if this file is lost, users will need to re-enter their stored Foundry credentials")
	}
	if secrets.GeneratedJWTSecret {
		log.Warn().Str("file", secrets.SecretsFilePath).
			Msg("ADMIN_JWT_SECRET was auto-generated and saved")
	}

	middleware.SetAuthCacheTTL(time.Duration(cfg.AuthCacheTTLSeconds) * time.Second)

	log.Info().Str("version", version).Msg("Starting FoundryVTT REST API Relay")

	db, err := database.New(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize database")
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		log.Fatal().Err(err).Msg("Failed to run database migrations")
	}

	// Rolling time-window stats always reset on restart; only totals are restored.
	if ep, usr, errs, snapErr := db.LoadMetricsSnapshot(); snapErr != nil {
		log.Warn().Err(snapErr).Msg("Failed to load metrics snapshot")
	} else if len(ep) > 0 || errs > 0 {
		metrics.Global.Import(ep, usr, errs)
		log.Info().Int("endpoints", len(ep)).Msg("Restored metrics snapshot")
	}

	if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
		if err := db.CreateAdminUser(cfg.AdminEmail, cfg.AdminPassword); err != nil {
			log.Warn().Err(err).Msg("Failed to create admin user")
		}
	}

	// After CreateAdminUser, which makes or promotes the account that this
	// changes. A bad value must not stop the relay: the operator then has no
	// panel and no API.
	if err := handler.ApplyAdminPasswordReset(context.Background(), db, cfg.AdminEmail,
		os.Getenv("ADMIN_PASSWORD_RESET"), cfg.AdminSessionMaxHours); err != nil {
		log.Error().Err(err).Msg("ADMIN_PASSWORD_RESET did not complete. The error tells if the password changed")
	}

	var redisClient *config.RedisClient
	if cfg.RedisEnabled {
		redisClient, err = config.NewRedisClient(cfg)
		if err != nil {
			log.Warn().Err(err).Msg("Failed to initialize Redis, continuing without it")
		} else {
			defer redisClient.Close()
		}
	}

	// Clear isOnline flags left by an unclean shutdown. Single-instance only:
	// with Redis, a peer instance may hold genuinely connected clients.
	if redisClient == nil {
		if err := db.KnownClientStore().ResetAllOnline(context.Background()); err != nil {
			log.Warn().Err(err).Msg("Failed to reset stale online flags")
		}
	}

	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				middleware.RequestCounts.Flush(context.Background(), db.UserStore())
			case <-ctx.Done():
				middleware.RequestCounts.Flush(context.Background(), db.UserStore())
				return
			}
		}
	}()

	// Snapshot totals so a restart keeps them. Rolling stats reset by design.
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				saveMetricsSnapshot(db)
			case <-ctx.Done():
				return
			}
		}
	}()

	scheduler := cron.NewScheduler(db, cfg, redisClient, cfg.DataDir, cfg.BrowserLogRetentionDays)
	scheduler.Start()
	defer scheduler.Stop()

	srv := server.New(ctx, cfg, db, redisClient, version)
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      srv.Router(),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 600 * time.Second, // Long for a large download. An SSE stream moves its own deadline.
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Info().Int("port", cfg.Port).Msg("Server listening on all interfaces (0.0.0.0)")
		log.Info().Str("url", fmt.Sprintf("http://localhost:%d", cfg.Port)).Msg("Local URL")
		for _, ip := range lanIPs() {
			log.Info().Str("url", fmt.Sprintf("http://%s:%d", ip, cfg.Port)).Msg("LAN URL (reachable from other devices on your network)")
		}
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed")
		}
	}()

	// Private admin listener. It binds every interface, thus the network must
	// keep the port private: on Fly.io only flyctl proxy or an app of the same
	// organization reaches it. It serves the full router plus /metrics, which
	// the public listener does not have.
	var internalServer *http.Server
	if cfg.AdminInternalPort > 0 {
		// Not a ServeMux: that would redirect non-canonical paths the chi
		// router accepts today.
		router := srv.Router()
		promHandler := promhttp.Handler()
		internalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/metrics" {
				promHandler.ServeHTTP(w, r)
				return
			}
			router.ServeHTTP(w, r)
		})
		internalServer = &http.Server{
			Addr:         fmt.Sprintf("[::]:%d", cfg.AdminInternalPort),
			Handler:      internalHandler,
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 600 * time.Second,
			IdleTimeout:  120 * time.Second,
		}
		go func() {
			log.Info().Int("port", cfg.AdminInternalPort).Msg("Admin internal server listening (Fly private network)")
			if err := internalServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Error().Err(err).Msg("Admin internal server failed")
			}
		}()
	}

	<-ctx.Done()
	// From here a second signal has its default effect, thus an operator can
	// stop a drain that takes too long.
	stop()
	log.Info().Msg("Shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Shutdown waits for each open request, and an SSE stream does not end on
	// its own. This runs after the listeners close and ends the streams, thus
	// the drain does not wait for its timeout.
	streamsClosed := make(chan struct{})
	httpServer.RegisterOnShutdown(func() {
		defer close(streamsClosed)
		n := srv.SSEManager.CloseAll()
		log.Info().Int("sseStreams", n).Msg("Closed open SSE streams")
	})

	// Before the drain: the drain can take 15 seconds, and a container runtime
	// can kill the process before that. The totals since the last periodic
	// snapshot must not depend on the end of the drain.
	saveMetricsSnapshot(db)

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}
	// After the drain: the requests that ended in the drain are in these
	// counts. The flush loop made its last flush when the signal came.
	middleware.RequestCounts.Flush(context.Background(), db.UserStore())
	saveMetricsSnapshot(db)
	select {
	case <-streamsClosed:
	case <-shutdownCtx.Done():
	}
	// After the drain: a request that waits for a module answer needs the
	// module socket until then. 4005 tells the module to connect again.
	sockets := srv.ClientManager.CloseAllLocal(ws.CloseServerShutdown, "Server shutting down")
	log.Info().Int("webSockets", sockets).Msg("Closed WebSockets")
	if internalServer != nil {
		_ = internalServer.Shutdown(shutdownCtx)
	}
	if srv.Headless != nil {
		srv.Headless.Shutdown()
	}
	// The signal stopped the webhook workers and each delivery in flight. A
	// delivery writes its result to the database, thus the process waits for
	// them before the database closes.
	if !waitBounded(srv.WebhookDispatcher.Wait, webhookShutdownWait) {
		log.Warn().Dur("waited", webhookShutdownWait).Msg("Webhook deliveries did not stop in time")
	}
	srv.AuditRecorder.Stop()

	log.Info().Msg("Server stopped")
}

// webhookShutdownWait is the time that the shutdown gives the webhook
// dispatcher to stop.
const webhookShutdownWait = 5 * time.Second

// waitBounded runs wait and gives true when it returns in d. After d it gives
// false and lets wait run on, thus a stuck wait cannot hold the shutdown.
func waitBounded(wait func(), d time.Duration) bool {
	done := make(chan struct{})
	go func() {
		defer close(done)
		wait()
	}()
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

// saveMetricsSnapshot writes the request totals, thus a restart keeps them.
func saveMetricsSnapshot(db *database.DB) {
	ep, usr, errs := metrics.Global.Export()
	if err := db.SaveMetricsSnapshot(ep, usr, errs); err != nil {
		log.Warn().Err(err).Msg("Failed to save metrics snapshot")
	}
}

// lanIPs lists non-loopback IPv4 addresses, so the startup banner can show the
// URLs other devices on the network can use.
func lanIPs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var ips []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			ip4 := ip.To4()
			if ip4 == nil {
				continue
			}
			ips = append(ips, ip4.String())
		}
	}
	return ips
}

func setupLogging(level string) {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	// Colors only for a terminal. A Docker log or a file then has plain text.
	// NO_COLOR turns the colors off in a terminal also.
	noColor := os.Getenv("NO_COLOR") != ""
	if info, err := os.Stdout.Stat(); err != nil || info.Mode()&os.ModeCharDevice == 0 {
		noColor = true
	}
	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339, NoColor: noColor}
	log.Logger = zerolog.New(output).With().Timestamp().Logger()

	switch level {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "warn":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}
}
