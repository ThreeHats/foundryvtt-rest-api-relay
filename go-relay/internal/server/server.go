package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/worker"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type Server struct {
	cfg     *config.Config
	db      *database.DB
	redis   *config.RedisClient
	version string
	router  *chi.Mux
	ctx     context.Context // shutdown context from main. It stops the background goroutines

	ClientManager       *ws.ClientManager
	PendingReqs         *ws.PendingRequests
	SSEManager          *helpers.SSEManager
	InteractiveSessions *ws.InteractiveSessionManager
	Headless            *worker.HeadlessManager

	Dispatcher           *service.Dispatcher
	RemoteRequestBatcher *service.RemoteRequestBatcher
	WebhookDispatcher    *service.WebhookDispatcher
	// publishWebhook takes the place of WebhookDispatcher.Publish in a test.
	publishWebhook func(clientID, apiKeyHash, event string, data map[string]any)
	AuditRecorder  *service.AuditRecorder

	headlessAutoStart func(masterAPIKey, clientID string) string

	stripePrice *handler.StripePriceCache
}

// maxKnownClientsPerAccount bounds the worlds one account can register. It is
// far above any real deployment, and it stops a token from filling the table.
const maxKnownClientsPerAccount = 250

// upsertKnownClient writes the row unless the account is at its cap with a
// client it has never seen. The connection log still records the attempt.
func upsertKnownClient(ctx context.Context, db *database.DB, atRowCap bool, kc *model.KnownClient) error {
	if atRowCap {
		return nil
	}
	return db.KnownClientStore().Upsert(ctx, kc)
}

// New builds a Server. ctx must be the application shutdown context, so the
// background goroutines stop on SIGTERM.
func New(ctx context.Context, cfg *config.Config, db *database.DB, redis *config.RedisClient, version string) *Server {
	s := &Server{
		cfg:                 cfg,
		db:                  db,
		redis:               redis,
		version:             version,
		ctx:                 ctx,
		ClientManager:       ws.NewClientManager(redis, cfg.InstanceID()),
		PendingReqs:         ws.NewPendingRequests(),
		SSEManager:          helpers.NewSSEManager(), // callback wired below
		InteractiveSessions: ws.NewInteractiveSessionManager(cfg.MaxInteractiveSessionsPerKey),
	}
	// Lets the module enable hooks on demand instead of always streaming.
	s.SSEManager.OnSubscriberCountChanged = s.notifyModuleChannelCount

	if cfg.AllowHeadless {
		s.Headless = worker.NewHeadlessManager(s.ClientManager, redis, cfg)
		// Wired after construction to avoid an import cycle in worker.
		s.Headless.SetDeps(&worker.HeadlessDeps{DB: db, Cfg: cfg})
		s.PendingReqs.SetOnStore(s.Headless.MarkActivity)
		helpers.HoldClientActivity = s.Headless.HoldActivity
		helpers.MarkClientActivity = s.Headless.MarkActivity
	} else {
		log.Warn().Msg("Headless sessions are off (ALLOW_HEADLESS=false). Auto-start of an offline world is not available")
	}

	// User-supplied URLs, so they follow the webhook SSRF policy. Must be set
	// before any notification fires.
	service.SetNotificationURLAllowlist(cfg.WebhookURLAllowlist)

	smtpCfg := &service.NotificationConfig{
		SMTPHost:    cfg.SMTPHost,
		SMTPPort:    cfg.SMTPPort,
		SMTPUser:    cfg.SMTPUser,
		SMTPPass:    cfg.SMTPPass,
		SMTPFrom:    cfg.SMTPFrom,
		FrontendURL: cfg.FrontendURL,
	}
	s.Dispatcher = service.NewDispatcher(
		service.NotificationStores{
			NotificationSettings:            db.NotificationSettingsStore(),
			ApiKeyNotificationSettings:      db.ApiKeyNotificationSettingsStore(),
			KnownClientNotificationSettings: db.KnownClientNotificationSettingsStore(),
			KnownClients:                    db.KnownClientStore(),
		},
		smtpCfg,
		cfg.FrontendURL,
	)
	s.Dispatcher.Start(ctx)

	// Lets any middleware or handler call Fire/Track with no extra dependencies.
	alerts.Init(db, cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPFrom, cfg.FrontendURL)
	// The alert destination is a stored setting, thus it follows the same SSRF
	// policy as a user webhook. Must be set before any alert fires.
	alerts.SetURLAllowlist(cfg.WebhookURLAllowlist)

	// Destination URLs have their own SSRF allowlist (WEBHOOK_URL_ALLOWLIST).
	s.WebhookDispatcher = service.NewWebhookDispatcher(db.WebhookStore(), db.UserStore(), db.ApiKeyStore(),
		cfg.WebhookURLAllowlist, cfg.CredentialsEncryptionKey)
	// A change to an account's channel needs must resync its modules here and,
	// via broadcast, on every other instance.
	s.WebhookDispatcher.OnNeedsChanged = func(userID int64) {
		s.syncWebhookChannelsForUser(userID)
		s.publishWebhookNeedsChanged(userID)
	}
	// A late first load means that the modules got every channel. Resync the
	// modules on this instance. Each instance runs its own load.
	s.WebhookDispatcher.OnNeedsLoaded = s.syncWebhookChannelsForAllLocalClients
	s.WebhookDispatcher.Start(ctx)

	// main stops the recorder after the HTTP drain, thus the rows of requests
	// that finish during shutdown still reach the database.
	s.AuditRecorder = service.NewAuditRecorder(db.ApiAuditLogStore(), 0)

	s.ClientManager.OnClientRemoved = func(clientID, apiKey string) {
		s.InteractiveSessions.TerminateSessionsForClient(clientID)
		if s.Headless != nil {
			s.Headless.OnClientDisconnected(clientID)
		}
		// At shutdown the world connects again to another instance. Thus send no
		// disconnect alert, notification or webhook, and do not mark it offline:
		// that write can land after the reconnect.
		if s.ClientManager.ShuttingDown() {
			return
		}

		if alerts.Track("client_disconnect", 5, 2*time.Minute, 15*time.Minute) {
			alerts.Fire(alerts.Event{
				Type:     alerts.TypeClientDisconnectSpike,
				Severity: "warning",
				Message:  "5+ Foundry clients disconnected within 2 minutes",
				Details:  map[string]any{"clientId": clientID},
			})
		}

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			// apiKey is already the apiKeyHash: use the hash variant, do not re-hash.
			user, _ := db.UserStore().FindByAPIKeyHash(ctx, apiKey)
			if user == nil {
				return
			}

			// Read metadata before marking offline, so it can go in the notification.
			known, _ := db.KnownClientStore().FindByClientID(ctx, user.ID, clientID)

			db.KnownClientStore().SetOffline(ctx, user.ID, clientID)

			nc := service.NotificationContext{
				Event:    service.EventDisconnect,
				UserID:   user.ID,
				ClientID: clientID,
			}
			if known != nil {
				nc.WorldID = known.WorldID.String
				nc.WorldTitle = known.WorldTitle.String
				nc.SystemID = known.SystemID.String
			}
			s.Dispatcher.Dispatch(nc)

			disconnectData := map[string]any{
				"worldId":    nc.WorldID,
				"worldTitle": nc.WorldTitle,
				"systemId":   nc.SystemID,
			}
			s.WebhookDispatcher.PublishForUser(user.ID, clientID, model.WebhookEventDisconnect, disconnectData)
		}()
	}

	// Silent alarm for a refused duplicate connection. apiKey is the apiKeyHash of
	// the account that owns the true connection; that user gets the notification.
	s.ClientManager.OnDuplicateConnectionRejected = func(clientID, apiKey, newIP, existingIP string) {
		go func() {
			newHost, _, err := net.SplitHostPort(newIP)
			if err != nil {
				newHost = newIP
			}
			existingHost, _, err := net.SplitHostPort(existingIP)
			if err != nil {
				existingHost = existingIP
			}
			sameHost := newHost == existingHost && newHost != ""

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			user, _ := db.UserStore().FindByAPIKeyHash(ctx, apiKey)
			if user == nil {
				return
			}

			// Only another IP is suspicious; two tabs on one machine are normal.
			if !sameHost {
				if alerts.Track("dup_conn:"+fmt.Sprintf("%d", user.ID), 3, 10*time.Minute, 30*time.Minute) {
					alerts.Fire(alerts.Event{
						Type:     alerts.TypeDuplicateConnectionSpike,
						Severity: "warning",
						Message:  "3+ duplicate WebSocket connection rejections for the same user in 10 minutes",
						Details:  map[string]any{"userId": user.ID, "clientId": clientID, "newIp": newIP, "existingIp": existingIP},
					})
				}
				s.Dispatcher.Dispatch(service.NotificationContext{
					Event:     service.EventDuplicateConnectionRejected,
					UserID:    user.ID,
					ClientID:  clientID,
					IPAddress: newIP,
					Severity:  "alert",
					Reason:    "Another client tried to connect with this clientId from a different IP while the legitimate client was already connected. The attempt was rejected.",
				})
			}
		}()
	}

	// Without this the SSE client keeps a stale subscription and silently drops
	// events instead of reconnecting to the instance the module now reaches.
	s.ClientManager.OnSSEClose = s.SSEManager.CloseForClientID
	ws.CloseSSEForScopedKey = s.SSEManager.CloseForScopedKey
	appmw.RegisterForwardedSSE = func(clientID string, cancel context.CancelFunc) func() {
		return s.SSEManager.RegisterSSECancel(clientID, 0, cancel)
	}

	s.ClientManager.OnClientConnected = func(clientID, apiKey string, metadata ws.ClientInfo) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			// apiKey is already the apiKeyHash: look the row up by it directly.
			user, _ := db.UserStore().FindByAPIKeyHash(ctx, apiKey)
			if user == nil {
				return
			}

			metadataMatch := true
			var flagged bool
			var flagReason string

			existing, _ := db.KnownClientStore().FindByClientID(ctx, user.ID, clientID)
			if existing != nil {
				var mismatches []string
				if existing.WorldID.Valid && metadata.WorldID != "" && existing.WorldID.String != metadata.WorldID {
					mismatches = append(mismatches, fmt.Sprintf("worldId changed from %q to %q", existing.WorldID.String, metadata.WorldID))
				}
				if existing.SystemID.Valid && metadata.SystemID != "" && existing.SystemID.String != metadata.SystemID {
					mismatches = append(mismatches, fmt.Sprintf("systemId changed from %q to %q", existing.SystemID.String, metadata.SystemID))
				}
				if existing.FoundryVersion.Valid && metadata.FoundryVersion != "" && existing.FoundryVersion.String != metadata.FoundryVersion {
					mismatches = append(mismatches, fmt.Sprintf("foundryVersion changed from %q to %q", existing.FoundryVersion.String, metadata.FoundryVersion))
				}
				if len(mismatches) > 0 {
					metadataMatch = false
					flagged = true
					flagReason = "metadata mismatch: " + strings.Join(mismatches, "; ")
					log.Warn().Str("clientId", clientID).Str("reason", flagReason).Msg("Connection metadata mismatch detected")
				}
			}

			// A caller picks its own clientId, thus a fresh one makes a row and a
			// "new world" message every time. Cap the rows an account can hold.
			atRowCap := false
			if existing == nil {
				rows, err := db.KnownClientStore().FindAllByUser(ctx, user.ID)
				if err == nil && len(rows) >= maxKnownClientsPerAccount {
					atRowCap = true
					log.Warn().Str("clientId", clientID).Int64("userId", user.ID).Int("rows", len(rows)).
						Msg("Known client limit reached: the relay did not record this world. Delete a world in the dashboard")
				}
			}

			if err := upsertKnownClient(ctx, db, atRowCap, &model.KnownClient{
				UserID:         user.ID,
				ClientID:       clientID,
				WorldID:        sql.NullString{String: metadata.WorldID, Valid: metadata.WorldID != ""},
				WorldTitle:     sql.NullString{String: metadata.WorldTitle, Valid: metadata.WorldTitle != ""},
				SystemID:       sql.NullString{String: metadata.SystemID, Valid: metadata.SystemID != ""},
				SystemTitle:    sql.NullString{String: metadata.SystemTitle, Valid: metadata.SystemTitle != ""},
				SystemVersion:  sql.NullString{String: metadata.SystemVersion, Valid: metadata.SystemVersion != ""},
				FoundryVersion: sql.NullString{String: metadata.FoundryVersion, Valid: metadata.FoundryVersion != ""},
				CustomName:     sql.NullString{String: metadata.CustomName, Valid: metadata.CustomName != ""},
				PublicUrl:      sql.NullString{String: metadata.PublicUrl, Valid: metadata.PublicUrl != ""},
				IsOnline:       true,
			}); err != nil {
				// Non-fatal, but never hide it: after a failed upsert the dashboard
				// shows the world offline and cross-world lookups miss it.
				log.Error().Err(err).Str("clientId", clientID).Int64("userId", user.ID).Msg("Failed to upsert known client on connect")
			}

			// Same worldId under another account is a multi-account abuse signal.
			if metadata.WorldID != "" {
				if conflict, err := db.KnownClientStore().FindByWorldIDCrossUser(ctx, metadata.WorldID, user.ID); err == nil && conflict != nil {
					if alerts.Track("world_cross:"+metadata.WorldID, 1, 24*time.Hour, 24*time.Hour) {
						alerts.Fire(alerts.Event{
							Type:     alerts.TypeWorldIDCrossAccount,
							Severity: "warning",
							Message:  "Foundry world connected under a different user account than previously seen",
							Details:  map[string]any{"worldId": metadata.WorldID, "currentUserId": user.ID, "previousUserId": conflict.UserID},
						})
					}
				}
			}

			db.ConnectionLogStore().Create(ctx, &model.ConnectionLog{
				UserID:         user.ID,
				ClientID:       clientID,
				TokenName:      sql.NullString{String: metadata.TokenName, Valid: metadata.TokenName != ""},
				IPAddress:      sql.NullString{String: metadata.IPAddress, Valid: metadata.IPAddress != ""},
				WorldID:        sql.NullString{String: metadata.WorldID, Valid: metadata.WorldID != ""},
				WorldTitle:     sql.NullString{String: metadata.WorldTitle, Valid: metadata.WorldTitle != ""},
				SystemID:       sql.NullString{String: metadata.SystemID, Valid: metadata.SystemID != ""},
				FoundryVersion: sql.NullString{String: metadata.FoundryVersion, Valid: metadata.FoundryVersion != ""},
				MetadataMatch:  metadataMatch,
				Flagged:        flagged,
				FlagReason:     sql.NullString{String: flagReason, Valid: flagReason != ""},
			})

			if flagged {
				alerts.Fire(alerts.Event{
					Type:     alerts.TypeFlaggedConnection,
					Severity: "warning",
					Message:  "Connection flagged due to metadata mismatch",
					Details:  map[string]any{"userId": user.ID, "clientId": clientID, "reason": flagReason},
				})
				if alerts.Track("meta:"+clientID, 3, 10*time.Minute, 1*time.Hour) {
					alerts.Fire(alerts.Event{
						Type:     alerts.TypeMetadataMismatchSpike,
						Severity: "warning",
						Message:  "3+ metadata mismatches from the same client in 10 minutes",
						Details:  map[string]any{"userId": user.ID, "clientId": clientID},
					})
				}
			}

			if notifSettings, err := db.NotificationSettingsStore().FindByUser(ctx, user.ID); err == nil && notifSettings != nil {
				if notifSettings.RemoteRequestBatchWindowSecs > 0 {
					s.RemoteRequestBatcher.SetUserWindow(user.ID, time.Duration(notifSettings.RemoteRequestBatchWindowSecs)*time.Second)
				}
			}

			// A client with no KnownClients row also gets a "new world" event.
			if existing == nil && !atRowCap {
				s.Dispatcher.Dispatch(service.NotificationContext{
					Event:      service.EventNewClientConnect,
					UserID:     user.ID,
					ClientID:   clientID,
					WorldID:    metadata.WorldID,
					WorldTitle: metadata.WorldTitle,
					SystemID:   metadata.SystemID,
					IPAddress:  metadata.IPAddress,
				})
			}

			s.Dispatcher.Dispatch(service.NotificationContext{
				Event:      service.EventConnect,
				UserID:     user.ID,
				ClientID:   clientID,
				WorldID:    metadata.WorldID,
				WorldTitle: metadata.WorldTitle,
				SystemID:   metadata.SystemID,
				IPAddress:  metadata.IPAddress,
			})

			connectData := map[string]any{
				"worldId":        metadata.WorldID,
				"worldTitle":     metadata.WorldTitle,
				"systemId":       metadata.SystemID,
				"foundryVersion": metadata.FoundryVersion,
			}
			s.WebhookDispatcher.PublishForUser(user.ID, clientID, model.WebhookEventConnect, connectData)

			// The module starts with every channel disabled, so enable the ones this
			// account's webhooks need.
			s.syncWebhookChannelsForClient(user.ID, clientID)

			// A separate event, so a user can toggle it apart from plain connects.
			if flagged {
				s.Dispatcher.Dispatch(service.NotificationContext{
					Event:      service.EventMetadataMismatch,
					UserID:     user.ID,
					ClientID:   clientID,
					WorldID:    metadata.WorldID,
					WorldTitle: metadata.WorldTitle,
					SystemID:   metadata.SystemID,
					IPAddress:  metadata.IPAddress,
					Reason:     flagReason,
					Severity:   "alert",
				})
			}
		}()
	}

	ws.RegisterMessageHandlers(s.ClientManager, s.PendingReqs, s.eventFanout(), s.InteractiveSessions)

	// Cross-world tunnel, gated by the source token's allowedTargetClients and
	// remoteScopes. Headless comes through an interface so the handler can
	// auto-start an offline target.
	var headlessAutoStarter ws.HeadlessAutoStarter
	if s.Headless != nil {
		headlessAutoStarter = s.Headless
	}
	// Batches cross-world calls into one summary per window. Held on the Server
	// so OnClientConnected can update per-user windows.
	remoteRequestBatcher := service.NewRemoteRequestBatcher(s.Dispatcher, 5*time.Minute)
	s.RemoteRequestBatcher = remoteRequestBatcher

	var forwardToInstance func(ctx context.Context, instanceID, sourceAccount, targetClientID, action string, payload map[string]any) (map[string]any, error)
	if s.redis != nil && s.redis.IsConnected() && s.cfg.AppName != "" {
		appName := s.cfg.AppName
		internalPort := s.cfg.FlyInternalPort
		if internalPort == "" {
			internalPort = "3010"
		}
		fwdClient := &http.Client{Timeout: 65 * time.Second}
		forwardToInstance = func(ctx context.Context, instanceID, sourceAccount, targetClientID, action string, payload map[string]any) (map[string]any, error) {
			url := fmt.Sprintf("http://%s.vm.%s.internal:%s/internal/forward-action", instanceID, appName, internalPort)
			bodyBytes, err := json.Marshal(map[string]any{
				"sourceAccount":  sourceAccount,
				"targetClientId": targetClientID,
				"action":         action,
				"payload":        payload,
			})
			if err != nil {
				return nil, err
			}
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
			if err != nil {
				return nil, err
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(handler.InternalForwardAuthHeader, handler.InternalForwardToken(s.cfg.AdminJWTSecret))
			resp, err := fwdClient.Do(req)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			var result struct {
				Success bool           `json:"success"`
				Data    map[string]any `json:"data"`
				Error   string         `json:"error"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				return nil, fmt.Errorf("decode forward response: %w", err)
			}
			if !result.Success {
				return nil, fmt.Errorf("%s", result.Error)
			}
			return result.Data, nil
		}
	}

	ws.RegisterRemoteRequestHandler(ws.RemoteRequestConfig{
		Manager:           s.ClientManager,
		Pending:           s.PendingReqs,
		DB:                s.db,
		Headless:          headlessAutoStarter,
		Batcher:           remoteRequestBatcher,
		ForwardToInstance: forwardToInstance,
	})

	// Lets a module list every world on its account for the transfer picker.
	ws.RegisterKnownClientsHandler(ws.KnownClientsConfig{
		Manager: s.ClientManager,
		DB:      s.db,
	})

	// In-Foundry events the relay cannot observe directly.
	ws.RegisterModuleNotifyHandler(s.ClientManager, func(event ws.ModuleNotifyEvent) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			// event.APIKey is already the apiKeyHash: do not re-hash it.
			user, _ := db.UserStore().FindByAPIKeyHash(ctx, event.APIKey)
			if user == nil {
				return
			}

			// Only settings-change is unobservable from the HTTP layer; execute-js and
			// macro-execute dispatch there instead, with full ApiKeyID context.
			var dispEvent service.NotificationEvent
			switch event.EventName {
			case "settings-change":
				dispEvent = service.EventSettingsChange
			default:
				return
			}

			desc := event.Details
			if event.Actor != "" && desc != "" {
				desc = "**Triggered by:** " + event.Actor + "\n" + desc
			} else if event.Actor != "" {
				desc = "**Triggered by:** " + event.Actor
			}

			s.Dispatcher.Dispatch(service.NotificationContext{
				Event:       dispEvent,
				UserID:      user.ID,
				ClientID:    event.ClientID,
				WorldTitle:  event.World,
				Description: desc,
			})

			_ = db.ModuleEventLogStore().Create(ctx, &model.ModuleEventLog{
				UserID:      user.ID,
				ClientID:    event.ClientID,
				WorldTitle:  event.World,
				EventType:   event.EventName,
				Actor:       event.Actor,
				Description: desc,
			})
		}()
	})

	// Stored in KnownUsers so scoped-key user selection works while offline.
	s.ClientManager.OnMessageType("player-list", func(client *ws.Client, data map[string]any) {
		raw, _ := json.Marshal(data["users"])
		var incoming []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Role int    `json:"role"`
		}
		if err := json.Unmarshal(raw, &incoming); err != nil || len(incoming) == 0 {
			return
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			user, err := db.UserStore().FindByAPIKeyHash(ctx, client.APIKey())
			if err != nil || user == nil {
				return
			}
			known, err := db.KnownClientStore().FindByClientID(ctx, user.ID, client.ID())
			if err != nil || known == nil {
				return
			}
			users := make([]*model.KnownUser, 0, len(incoming))
			for _, u := range incoming {
				users = append(users, &model.KnownUser{
					KnownClientID: known.ID,
					UserID:        u.ID,
					Name:          u.Name,
					Role:          u.Role,
				})
			}
			if err := db.KnownUserStore().UpsertAll(ctx, known.ID, users); err != nil {
				log.Warn().Err(err).Str("clientId", client.ID()).Msg("Failed to upsert player list")
			} else {
				log.Debug().Int("count", len(users)).Str("clientId", client.ID()).Msg("Stored player list")
			}
		}()
	})

	s.ClientManager.StartCleanupLoop(s.ctx, time.Duration(cfg.ClientCleanupIntervalMs)*time.Millisecond)
	// So a revocation kills sessions pinned to any instance, not just this one.
	s.ClientManager.StartDisconnectSubscriber(s.ctx)
	// Webhook CRUD can land on a different instance than the module's WebSocket.
	s.startWebhookNeedsSubscriber(s.ctx)
	appmw.SetAuthInvalidationPublisher(s.publishAuthInvalidation)
	s.startAuthInvalidateSubscriber(s.ctx)
	// A key change can land on an instance that does not hold the streams of
	// the key.
	ws.PublishScopedKeyClose = s.publishKeyClose
	s.startKeyCloseSubscriber(s.ctx)
	appmw.StartAuthCacheSweep(s.ctx)
	// Safety net for a disconnect broadcast lost in a Redis outage.
	s.startReconciliationLoop(s.ctx, 30*time.Second)
	s.PendingReqs.StartCleanupLoop(s.ctx, 30*time.Second, 30*time.Second)
	s.InteractiveSessions.StartCleanupLoop(s.ctx)
	s.stripePrice = handler.NewStripePriceCache(cfg)
	s.stripePrice.Start(s.ctx)
	if s.Headless != nil {
		s.Headless.StartCleanupLoop(s.ctx)
		go s.Headless.WarmUpBrowser()
	}

	if s.Headless != nil {
		autoStart := func(userID int64, targetClientID string) string {
			if targetClientID == "" {
				return ""
			}
			log.Info().
				Str("clientId", targetClientID).
				Int64("userId", userID).
				Msg("Headless auto-start requested for offline world")
			if s.Headless.IsLaunching(userID, targetClientID) {
				log.Info().Str("clientId", targetClientID).Msg("Headless session launching, queuing request")
				clientID, err := s.Headless.WaitForLaunch(userID, targetClientID, 5*time.Minute)
				if err != nil {
					log.Warn().Err(err).Str("clientId", targetClientID).Msg("Queued request: launch wait failed")
					return ""
				}
				return clientID
			}
			startCtx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			clientID, err := s.Headless.AutoStartForKnownClient(startCtx, userID, targetClientID)
			if err != nil {
				log.Warn().Err(err).Str("clientId", targetClientID).Msg("Auto-start headless failed")
				return ""
			}
			return clientID
		}

		helpers.AutoStartFunc = func(reqCtx *helpers.RequestContext, targetClientID string) string {
			if reqCtx == nil {
				return ""
			}
			if targetClientID == "" {
				log.Debug().Msg("Auto-start skipped: request has no target clientId (pass ?clientId=... or bind the scoped key to a client)")
				return ""
			}
			user, ok := reqCtx.GetUser()
			if !ok {
				log.Warn().Str("clientId", targetClientID).Msg("Auto-start skipped: no authenticated user on request")
				return ""
			}
			return autoStart(user.ID, targetClientID)
		}

		s.headlessAutoStart = func(masterAPIKey, scopedClientID string) string {
			if scopedClientID == "" {
				return ""
			}
			user, err := s.db.UserStore().FindByAPIKeyHash(context.Background(), masterAPIKey)
			if err != nil || user == nil {
				return ""
			}
			return autoStart(user.ID, scopedClientID)
		}
	}

	s.router = s.setupRouter()
	return s
}

func (s *Server) Router() *chi.Mux {
	return s.router
}

// clientAPIAuditEntry makes the audit row of one /ws/api request action. The
// row has the method WS and the path /ws/api, thus a reader can tell it from
// the row of an HTTP call. The action names the operation.
func clientAPIAuditEntry(call ws.ClientAPICall) *model.ApiAuditLog {
	entry := &model.ApiAuditLog{
		UserID:    call.UserID,
		KeyPrefix: call.KeyPrefix,
		Method:    "WS",
		Path:      "/ws/api",
		Status:    call.Status,
		LatencyMs: call.Latency.Milliseconds(),
		CreatedAt: model.NewSQLiteTime(time.Now()),
	}
	if call.APIKeyID != 0 {
		entry.KeyID = sql.NullInt64{Int64: call.APIKeyID, Valid: true}
	}
	if call.ClientID != "" {
		entry.ClientID = sql.NullString{String: call.ClientID, Valid: true}
	}
	if call.Action != "" {
		entry.Action = sql.NullString{String: call.Action, Valid: true}
	}
	return entry
}

// batchMaxBodyMB is the highest body cap of POST /batch. Large files go
// through POST /upload.
const batchMaxBodyMB = 250

// batchBodyLimitMB gives the body cap of POST /batch: the upload limit, but at
// most batchMaxBodyMB. An upload limit of 0 or less means no upload limit, and
// the batch then gets batchMaxBodyMB: a batch is decoded in memory, thus it
// always has a cap.
func batchBodyLimitMB(maxUploadMB int) int {
	if maxUploadMB <= 0 {
		return batchMaxBodyMB
	}
	return min(maxUploadMB, batchMaxBodyMB)
}

// clientAPIMaxMessageBytes gives the largest message on /ws/api: the batch
// budget as base64, plus 1 MB for the other fields. An upload-file message
// carries its file as base64.
func clientAPIMaxMessageBytes(maxUploadMB int) int64 {
	raw := int64(batchBodyLimitMB(maxUploadMB)) << 20
	return (raw+2)/3*4 + 1<<20
}

// bodyLimitByPath gives the upload limit to POST /upload, the batch limit to
// POST /batch (an operation of a batch can be an upload), and the JSON limit
// to every other route.
func bodyLimitByPath(uploadMw, batchMw, jsonMw func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		upload := uploadMw(next)
		batch := batchMw(next)
		small := jsonMw(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/upload":
				upload.ServeHTTP(w, r)
			case "/batch":
				batch.ServeHTTP(w, r)
			default:
				small.ServeHTTP(w, r)
			}
		})
	}
}

// bodyLimitMiddleware builds the body limits from the configuration. A limit
// of 0 means no limit for the upload and the JSON routes.
func bodyLimitMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	return bodyLimitByPath(
		appmw.BodyLimit(int64(cfg.MaxUploadSizeMB)<<20),
		appmw.BodyLimit(int64(batchBodyLimitMB(cfg.MaxUploadSizeMB))<<20),
		appmw.BodyLimit(int64(cfg.MaxJSONBodySizeMB)<<20),
	)
}

// selfUnpairMaxBodyBytes is the body cap of POST /api/self-unpair. The body is
// one JSON object with one token in it.
const selfUnpairMaxBodyBytes = 4 << 10

// statusHandler serves GET /api/status. It is public: the frontend reads
// billingEnabled from it to detect self-hosting.
func (s *Server) statusHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          "ok",
		"version":         s.version,
		"websocket":       "/relay",
		"billingEnabled":  s.cfg.StripeSecretKey != "",
		"headlessEnabled": s.cfg.AllowHeadless,
		"price":           s.stripePrice.Price(),
		// The admin login page shows it as the longest admin session.
		"adminSessionMaxHours": handler.AdminSessionMaxHours(s.cfg),
		// The largest request body of POST /upload, in MB. With no limit it
		// is config.NoUploadLimitMB.
		"maxUploadSizeMB": s.cfg.ReportedMaxUploadSizeMB(),
		// The scope catalog. The dashboard reads it instead of keeping a
		// second copy of the list, which could drift from this one.
		"scopes": map[string]any{
			"all":     model.AllScopes,
			"default": model.DefaultScopes,
		},
	})
}

// corsAllowedHeaders lists the request headers that a browser page of a
// different origin can send. The x-foundry-url, x-username and x-world-name
// headers belong to the session start route.
var corsAllowedHeaders = []string{
	"Accept", "Authorization", "Content-Type", "X-API-Key", "x-api-key",
	"x-foundry-url", "x-username", "x-world-name",
}

// corsExposedHeaders lists the response headers that such a page can read. A
// browser hides each header that is not in this list, the limit headers too.
var corsExposedHeaders = []string{
	"Content-Disposition", "Content-Type", "X-Image-Width", "X-Image-Height", "X-Image-Offscreen",
	"X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset",
	"X-RateLimit-Monthly-Limit", "X-RateLimit-Monthly-Remaining", "Retry-After",
}

func (s *Server) setupRouter() *chi.Mux {
	r := chi.NewRouter()

	baseDir := os.Getenv("STATIC_DIR")
	if baseDir == "" {
		baseDir = ".." // Relative to go-relay directory (local dev)
	}

	// Every reader of RemoteAddr (rate limits, admin login, the IP allowlists)
	// gets the address that these set. TrustedProxyIP reads the header of one
	// reverse proxy, so behind a trusted proxy only. The Fly.io edge keeps the
	// forwarded headers that a client sends, thus on Fly the relay reads
	// Fly-Client-IP only.
	switch {
	case s.cfg.OnFly:
		appmw.SetForwardSecret(s.cfg.AdminJWTSecret)
		r.Use(appmw.FlyClientIP)
	case s.cfg.TrustProxy:
		r.Use(appmw.TrustedProxyIP)
	}
	r.Use(middleware.Recoverer)
	r.Use(handler.MaintenanceModeMiddleware)
	r.Use(appmw.MetricsMiddleware)
	// Only the routes that carry file bytes get the upload limit. Every other
	// route, the unauthenticated ones included, gets the smaller JSON limit: a
	// JSON body costs several times its own size in the decoder.
	r.Use(bodyLimitMiddleware(s.cfg))
	// The root origin serves the dashboard, whose session token lives in
	// localStorage. A cross-origin page must not frame a page of this origin and
	// read it. 'self' keeps the same-origin embeds. AdminCSP replaces both
	// headers with its own, stricter pair.
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", "frame-ancestors 'self'")
			w.Header().Set("X-Frame-Options", "SAMEORIGIN")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			next.ServeHTTP(w, r)
		})
	})
	// Credentials stay off: auth is the x-api-key header, the panels are
	// same-origin, and a wildcard origin with AllowCredentials breaks the fetch
	// spec and the docs API tester.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   corsAllowedHeaders,
		ExposedHeaders:   corsExposedHeaders,
		AllowCredentials: false,
		MaxAge:           300,
	}))

	if s.redis != nil && s.redis.IsConnected() {
		forwarder := appmw.NewRequestForwarder(s.redis, s.cfg)
		r.Use(forwarder.Middleware)
	}

	r.Get("/api/status", s.statusHandler)

	r.Get("/api/health", s.healthHandler)

	// Proxies an action to the instance holding the target client. A shared
	// secret gates it, so the public edge cannot drive it.
	r.Post("/internal/forward-action", handler.InternalForwardActionHandler(s.ClientManager, s.PendingReqs, handler.InternalForwardToken(s.cfg.AdminJWTSecret)))

	// Public liveness probe for the module's init wizard: does another GM already
	// hold this clientId? The clientId is not a secret (every player can read it
	// from world settings) and the reply is one bit. An unknown clientId returns
	// 404 rather than distinguishing "absent" from "offline".
	r.With(appmw.ProbeRateLimiter.Middleware).Get("/api/clients/{clientId}/active",
		handler.ClientActiveHandler(s.db, s.ClientManager))

	// Authenticates with the connection token in the body, not the master key.
	// A per-IP limit and a small body cap keep an unauthenticated caller from
	// making the relay hold memory: the body carries one token and nothing more.
	r.With(appmw.PairingRateLimiter.Middleware, appmw.BodyLimit(selfUnpairMaxBodyBytes)).
		Post("/api/self-unpair", handler.SelfUnpairHandler(s.db, s.ClientManager))

	r.Mount("/auth", handler.AuthRouter(s.db, s.cfg, s.ClientManager))

	// IP allowlist plus JWT-cookie auth and CSRF inside. AdminCSP covers the
	// sub-routes only, so Astro's inline hydration scripts can run on the page.
	r.Group(func(adm chi.Router) {
		adm.Use(appmw.AdminIPAllowlist(s.cfg.AdminAllowedIPs))
		adm.Mount("/admin", handler.AdminRouter(&handler.AdminDeps{
			DB:            s.db,
			Cfg:           s.cfg,
			ClientManager: s.ClientManager,
			PendingReqs:   s.PendingReqs,
			Headless:      s.Headless,
			Redis:         s.redis,
			Version:       s.version,
			// Must live inside AdminRouter at "/": chi's Mount claims the exact
			// /admin path before an outer Get("/admin") can match.
			AdminPageHandler: func(w http.ResponseWriter, r *http.Request) {
				p := filepath.Join(baseDir, "public-dist/admin/index.html")
				if _, err := os.Stat(p); err == nil {
					http.ServeFile(w, r, p)
					return
				}
				http.NotFound(w, r)
			},
		}))
	})

	authMw := appmw.AuthMiddleware(s.db, s.ClientManager)
	usageMw := appmw.TrackAPIUsage(s.cfg.MonthlyRequestLimit, s.db)

	r.Route("/api/subscriptions", func(sub chi.Router) {
		sub.Use(authMw)
		sub.Mount("/", handler.StripeRouter(s.db, s.cfg))
	})
	r.Mount("/api/webhooks", handler.WebhookRouter(s.db, s.cfg))

	// Registered before the API group to avoid a catch-all conflict.
	relayCfg := &ws.RelayConfig{
		PingInterval:            time.Duration(s.cfg.WSPingIntervalMs) * time.Millisecond,
		CleanupInterval:         time.Duration(s.cfg.ClientCleanupIntervalMs) * time.Millisecond,
		MaxMessageBytes:         int64(s.cfg.MaxModuleMessageMB) << 20,
		ValidateConnectionToken: service.MakeWSValidateConnectionToken(s.db),
		// A token with no clientId takes the one of the first world that uses it.
		BindConnectionTokenClientID: service.MakeBindConnectionTokenClientID(s.db),
		// Lets the module re-enable channels that already have subscribers.
		OnClientConnected: func(clientID string) {
			channels := []string{"chat-events", "roll-events", "hooks", "combat-events", "actor-events", "scene-events"}
			for _, ch := range channels {
				count := s.SSEManager.TotalForChannel(clientID, ch)
				if count > 0 {
					s.notifyModuleChannelCount(clientID, ch, count)
				}
			}
		},
	}
	relayHandler := ws.HandleRelayConnection(s.ClientManager, relayCfg)
	r.HandleFunc("/relay", relayHandler)
	r.HandleFunc("/relay/", relayHandler)

	clientWSHandler := ws.HandleClientAPIConnection(s.ClientManager, s.PendingReqs, &ws.ClientAPIConfig{
		PingInterval:            time.Duration(s.cfg.WSPingIntervalMs) * time.Millisecond,
		MaxMessageBytes:         clientAPIMaxMessageBytes(s.cfg.MaxUploadSizeMB),
		ValidateAPIKey:          service.MakeWSValidateAPIKey(s.db),
		ValidateConnectionToken: service.MakeWSValidateConnectionToken(s.db),
		TrackUsage: func(apiKey string) *ws.UsageRefusal {
			ctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
			defer cancel()
			refusal := appmw.ClientAPIUsage(ctx, s.db, s.cfg.MonthlyRequestLimit, apiKey)
			if refusal == nil {
				return nil
			}
			return &ws.UsageRefusal{Error: refusal.Message, RetryAfterSeconds: refusal.RetryAfterSeconds}
		},
		MonthlyLimitReached: func(apiKey string) string {
			ctx, cancel := context.WithTimeout(s.ctx, 5*time.Second)
			defer cancel()
			return appmw.ClientAPIMonthlyLimitReached(ctx, s.db, s.cfg.MonthlyRequestLimit, apiKey)
		},
		AutoStart: func(masterAPIKey, scopedClientID, _ string) string {
			if s.headlessAutoStart == nil {
				return ""
			}
			return s.headlessAutoStart(masterAPIKey, scopedClientID)
		},
		AfterForward: service.NewScriptRunRecorder(s.Dispatcher, s.db).ClientAPIHook(),
		Audit: func(call ws.ClientAPICall) {
			s.AuditRecorder.Record(clientAPIAuditEntry(call))
		},
		SSEManager:          s.SSEManager,
		InteractiveSessions: s.InteractiveSessions,
	})
	r.HandleFunc("/ws/api", clientWSHandler)

	handler.RegisterAPIRoutes(r, s.ClientManager, s.PendingReqs, s.cfg, s.db, s.SSEManager, s.Headless, s.Dispatcher, s.WebhookDispatcher, s.AuditRecorder.Record, authMw, usageMw)

	if p := findStaticFile(baseDir, "public/openapi.json"); p != "" {
		r.Get("/openapi.json", handler.OpenAPIHandler(p))
	}
	if p := findStaticFile(baseDir, "public/asyncapi.json"); p != "" {
		r.Get("/asyncapi.json", handler.AsyncAPIHandler(p))
	}
	if p := findStaticFile(baseDir, "public/api-docs.json"); p != "" {
		r.Get("/api/docs", handler.APIDocsHandler(p))
	}

	astroDir := filepath.Join(baseDir, "public-dist/_astro")
	r.Handle("/_astro/*", cacheControl("public, max-age=31536000, immutable", http.StripPrefix("/_astro/", http.FileServer(http.Dir(astroDir)))))

	// Resolved per request, so it still works if public-dist is built after startup.
	r.Get("/favicon.svg", handler.ServeStaticPage(
		filepath.Join(baseDir, "public-dist/favicon.svg"),
	))

	r.Get("/privacy", handler.ServeStaticPage(
		filepath.Join(baseDir, "public-dist/privacy/index.html"),
	))
	r.Get("/subscription-success", handler.ServeStaticPage(
		filepath.Join(baseDir, "public-dist/subscription-success/index.html"),
	))
	r.Get("/subscription-cancel", handler.ServeStaticPage(
		filepath.Join(baseDir, "public-dist/subscription-cancel/index.html"),
	))

	docsDir := filepath.Join(baseDir, "docs/build")
	if info, err := os.Stat(docsDir); err == nil && info.IsDir() {
		docsHandler := handler.DocsFileServer(docsDir)
		r.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age=3600")
			docsHandler(w, r)
		})
		r.Get("/docs/*", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age=3600")
			docsHandler(w, r)
		})
	}

	// Serve index.html so the Astro frontend can route on the path itself.
	spaHandler := func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(baseDir, "public-dist/index.html")
		if _, err := os.Stat(p); err == nil {
			http.ServeFile(w, r, p)
			return
		}
		http.NotFound(w, r)
	}
	r.Get("/approve/{code}", spaHandler)
	r.Get("/pair/{code}", spaHandler)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Upgrade") == "websocket" {
			relayHandler(w, r)
			return
		}
		p := filepath.Join(baseDir, "public-dist/index.html")
		if _, err := os.Stat(p); err == nil {
			http.ServeFile(w, r, p)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return r
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	health := map[string]any{
		"status":     "ok",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"instanceId": s.cfg.InstanceID(),
		// Lets a relay recognize itself when probing a URL, so the headless
		// launcher fails fast on a world paired to another relay.
		"bootId": s.cfg.BootID,
	}

	if s.redis != nil {
		status, _ := s.redis.CheckHealth(r.Context())
		health["redis"] = status
	}

	writeJSON(w, http.StatusOK, health)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// notifyModuleChannelCount tells the module to enable or disable a channel's
// hooks. An enabled webhook counts as a virtual subscriber, so the count never
// drops to 0 while a webhook still needs the channel.
func (s *Server) notifyModuleChannelCount(clientID, channel string, count int) {
	client := s.ClientManager.GetClient(clientID)
	if client == nil {
		return
	}
	if count == 0 && s.webhookChannelNeededForHash(client.APIKey(), channel) {
		count = 1
	}
	client.Send(map[string]any{
		"type":    "event-subscription-update",
		"channel": channel,
		"count":   count,
	})
}

func (s *Server) webhookChannelNeededForHash(apiKeyHash, channel string) bool {
	return s.WebhookDispatcher != nil && s.WebhookDispatcher.ChannelNeededForHash(apiKeyHash, channel)
}

// eventFanout gives the handlers for the events of a module. Each handler feeds
// the stream subscribers and then the webhook dispatcher (enqueue only).
//
// The `data` of a webhook delivery holds the fields of the event with no
// envelope of the module, for every event type.
func (s *Server) eventFanout() *ws.EventFanout {
	return &ws.EventFanout{
		OnChatEvent: func(clientID string, data map[string]any) {
			s.fanoutChatEvent(clientID, data)
			s.publishAccountEvent(clientID, model.WebhookEventChat, chatWebhookData(data))
		},
		OnRollData: func(clientID string, data map[string]any) {
			s.fanoutRollData(clientID, data)
			s.publishAccountEvent(clientID, model.WebhookEventRoll, moduleEventBody(data))
		},
		OnHookEvent: func(clientID string, data map[string]any) {
			s.fanoutHookEvent(clientID, data)
		},
		OnCombatEvent: func(clientID string, data map[string]any) {
			s.fanoutCombatEvent(clientID, data)
			if event, payload, ok := service.CombatWebhookEvent(data); ok {
				s.publishAccountEvent(clientID, event, payload)
			}
		},
		OnActorEvent: func(clientID string, data map[string]any) {
			s.fanoutActorEvent(clientID, data)
			if payload, ok := service.HPChangeWebhookEvent(data); ok {
				s.publishAccountEvent(clientID, model.WebhookEventHPChange, payload)
			}
		},
		OnSceneEvent: func(clientID string, data map[string]any) {
			s.fanoutSceneEvent(clientID, data)
		},
	}
}

// chatWebhookData gives the `data` of a chat webhook: the fields of the message
// and the event type ("create", "update" or "delete"). The module sends
// {type, data:{eventType, data:{message}}}.
func chatWebhookData(data map[string]any) map[string]any {
	body := moduleEventBody(data)
	msg, _ := body["data"].(map[string]any)
	out := make(map[string]any, len(msg)+1)
	for k, v := range msg {
		out[k] = v
	}
	eventType, _ := body["eventType"].(string)
	if eventType == "" {
		eventType = "create"
	}
	out["eventType"] = eventType
	return out
}

// publishAccountEvent hands one event to the webhook dispatcher, which resolves
// subscribers asynchronously and never blocks the event source.
func (s *Server) publishAccountEvent(clientID, event string, data map[string]any) {
	client := s.ClientManager.GetClient(clientID)
	if client == nil {
		return
	}
	apiKeyHash := client.APIKey()
	if s.publishWebhook != nil {
		s.publishWebhook(clientID, apiKeyHash, event, data)
		return
	}
	s.WebhookDispatcher.Publish(clientID, apiKeyHash, event, data)
}

// Module-side channels only; connect/disconnect are relay-local.
var webhookModuleChannels = []string{"roll-events", "chat-events", "combat-events", "actor-events"}

// syncWebhookChannelsForClient pushes the effective subscriber count (real plus
// webhook virtual) for every webhook-relevant channel to one client.
func (s *Server) syncWebhookChannelsForClient(userID int64, clientID string) {
	client := s.ClientManager.GetClient(clientID)
	if client == nil {
		return
	}
	for _, channel := range webhookModuleChannels {
		count := s.SSEManager.TotalForChannel(clientID, channel)
		if count == 0 && s.WebhookDispatcher.NeedsChannel(userID, channel) {
			count = 1
		}
		client.Send(map[string]any{
			"type":    "event-subscription-update",
			"channel": channel,
			"count":   count,
		})
	}
}

// syncWebhookChannelsForAllLocalClients resyncs every client on this instance.
func (s *Server) syncWebhookChannelsForAllLocalClients() {
	for _, c := range s.ClientManager.SnapshotLocalClients() {
		for _, channel := range webhookModuleChannels {
			s.notifyModuleChannelCount(c.ID(), channel, s.SSEManager.TotalForChannel(c.ID(), channel))
		}
	}
}

// syncWebhookChannelsForUser resyncs every locally-connected client of a user.
func (s *Server) syncWebhookChannelsForUser(userID int64) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	user, err := s.db.UserStore().FindByID(ctx, userID)
	if err != nil || user == nil || !user.APIKeyHash.Valid {
		return
	}
	for _, clientID := range s.ClientManager.GetConnectedClients(user.APIKeyHash.String) {
		s.syncWebhookChannelsForClient(userID, clientID)
	}
}

// webhookNeedsChannel broadcasts a user's changed channel needs. A webhook POST
// can land on instance A while that user's module is pinned to instance B.
const webhookNeedsChannel = "relay:webhook-needs"

type webhookNeedsMsg struct {
	UserID int64  `json:"userId"`
	Origin string `json:"origin"` // NodeID of the publisher
}

// publishWebhookNeedsChanged notifies the other instances. No-op without Redis:
// a single instance already synced locally.
func (s *Server) publishWebhookNeedsChanged(userID int64) {
	if s.redis == nil || !s.redis.IsConnected() {
		return
	}
	// NodeID, not InstanceID: outside Fly.io every replica reports "local" and
	// would drop a peer's broadcast as its own.
	payload, err := json.Marshal(webhookNeedsMsg{UserID: userID, Origin: s.cfg.NodeID})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.redis.SafePublish(ctx, webhookNeedsChannel, payload); err != nil {
		log.Warn().Err(err).Int64("userId", userID).Msg("Failed to broadcast webhook needs change")
	}
}

// startWebhookNeedsSubscriber consumes webhook-needs broadcasts.
func (s *Server) startWebhookNeedsSubscriber(ctx context.Context) {
	s.subscribeLoop(ctx, webhookNeedsChannel, s.handleWebhookNeedsMessage)
}

// subscribeLoop gives each message on a Redis channel to fn. It retries every
// 5s rather than giving up: Redis is often unreachable for the first seconds of
// a rolling deploy, and an instance that quit then would miss every peer
// broadcast until its next restart.
func (s *Server) subscribeLoop(ctx context.Context, channel string, fn func(payload string)) {
	if s.redis == nil {
		return
	}
	wait := func() bool {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(5 * time.Second):
			return true
		}
	}
	go func() {
		for ctx.Err() == nil {
			if !s.redis.IsConnected() {
				if !wait() {
					return
				}
				continue
			}
			pubsub := s.redis.Subscribe(ctx, channel)
			if pubsub == nil {
				if !wait() {
					return
				}
				continue
			}
			ch := pubsub.Channel()
		recvLoop:
			for {
				select {
				case <-ctx.Done():
					_ = pubsub.Close()
					return
				case msg, ok := <-ch:
					if !ok {
						_ = pubsub.Close()
						break recvLoop
					}
					fn(msg.Payload)
				}
			}
			log.Warn().Str("channel", channel).Msg("Redis subscriber channel closed, reconnecting in 5s")
			if !wait() {
				return
			}
		}
	}()
}

// webhookNeedsFromPeer reports the user whose needs changed. ok is false for a
// malformed payload and for our own broadcasts, already resynced at publish.
func (s *Server) webhookNeedsFromPeer(payload string) (userID int64, ok bool) {
	var msg webhookNeedsMsg
	if err := json.Unmarshal([]byte(payload), &msg); err != nil || msg.UserID == 0 {
		return 0, false
	}
	if msg.Origin == s.cfg.NodeID {
		return 0, false
	}
	return msg.UserID, true
}

// authInvalidateChannel broadcasts an auth-cache eviction. The cache is per
// instance, thus without this a revoked key keeps working on every other
// instance until its entry expires.
const authInvalidateChannel = "relay:auth-invalidate"

// authInvalidateMsg carries the hash of a key, never the key: every instance
// that can read the channel must not learn a credential from it.
type authInvalidateMsg struct {
	UserID  int64  `json:"userId"`
	KeyHash string `json:"keyHash"`
	Origin  string `json:"origin"` // NodeID of the publisher
}

// publishAuthInvalidation notifies the other instances. No-op without Redis: a
// single instance already evicted locally.
func (s *Server) publishAuthInvalidation(userID int64, keyHash string) {
	if s.redis == nil || !s.redis.IsConnected() {
		return
	}
	payload, err := json.Marshal(authInvalidateMsg{UserID: userID, KeyHash: keyHash, Origin: s.cfg.NodeID})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.redis.SafePublish(ctx, authInvalidateChannel, payload); err != nil {
		log.Warn().Err(err).Msg("Failed to broadcast an auth cache eviction")
	}
}

func (s *Server) handleAuthInvalidateMessage(payload string) {
	var msg authInvalidateMsg
	if err := json.Unmarshal([]byte(payload), &msg); err != nil {
		return
	}
	if msg.Origin == s.cfg.NodeID {
		return
	}
	// The local variants only: a re-publish here would loop between instances.
	if msg.KeyHash != "" {
		appmw.InvalidateCachedAuthLocal(msg.KeyHash)
	}
	if msg.UserID != 0 {
		appmw.InvalidateCachedAuthForUserLocal(msg.UserID)
	}
}

// startAuthInvalidateSubscriber consumes eviction broadcasts.
func (s *Server) startAuthInvalidateSubscriber(ctx context.Context) {
	s.subscribeLoop(ctx, authInvalidateChannel, s.handleAuthInvalidateMessage)
}

// keyCloseChannel broadcasts the close of the consumer connections and SSE
// streams of one scoped key. A delete or an edit of a key lands on any
// instance, but the streams of the key can be on another one.
const keyCloseChannel = "relay:key-close"

// keyCloseMsg carries the key id, never the key.
type keyCloseMsg struct {
	KeyID     int64  `json:"keyId"`
	CloseCode int    `json:"closeCode"`
	Reason    string `json:"reason"`
	Origin    string `json:"origin"` // NodeID of the publisher
}

// publishKeyClose notifies the other instances. No-op without Redis: a single
// instance already closed the connections locally.
func (s *Server) publishKeyClose(keyID int64, closeCode int, reason string) {
	if s.redis == nil || !s.redis.IsConnected() {
		return
	}
	payload, err := json.Marshal(keyCloseMsg{KeyID: keyID, CloseCode: closeCode, Reason: reason, Origin: s.cfg.NodeID})
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.redis.SafePublish(ctx, keyCloseChannel, payload); err != nil {
		log.Warn().Err(err).Int64("apiKeyId", keyID).Msg("Failed to broadcast a scoped key close")
	}
}

func (s *Server) handleKeyCloseMessage(payload string) {
	var msg keyCloseMsg
	if err := json.Unmarshal([]byte(payload), &msg); err != nil {
		return
	}
	if msg.Origin == s.cfg.NodeID || msg.KeyID == 0 {
		return
	}
	// The local variants only: a re-publish here would loop between instances.
	// The cache goes first, thus a client that reconnects at once is checked
	// against the database.
	appmw.InvalidateCachedAuthForKeyIDLocal(msg.KeyID)
	ws.CloseClientAPIConnectionsForScopedKeyLocal(msg.KeyID, msg.CloseCode, msg.Reason)
}

// startKeyCloseSubscriber consumes key close broadcasts.
func (s *Server) startKeyCloseSubscriber(ctx context.Context) {
	s.subscribeLoop(ctx, keyCloseChannel, s.handleKeyCloseMessage)
}

func (s *Server) handleWebhookNeedsMessage(payload string) {
	userID, ok := s.webhookNeedsFromPeer(payload)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s.WebhookDispatcher.RefreshUser(ctx, userID)
	s.syncWebhookChannelsForUser(userID)
}

// chatEventPayload finds the chat message in the envelope of the module,
// {type, data:{eventType, data:{message}}}. A message already at the top level
// is given back unchanged.
func chatEventPayload(data map[string]any) map[string]any {
	m := data
	for range 2 {
		inner, ok := m["data"].(map[string]any)
		if !ok {
			break
		}
		m = inner
	}
	return m
}

// chatWhisperTargets gives the user IDs of a whisper. It is empty for a
// message that everybody can read.
func chatWhisperTargets(msg map[string]any) []string {
	out, _ := whisperList(msg)
	return out
}

// whisperList gives the user IDs in the whisper field of msg. ok is false when
// msg has no whisper array.
func whisperList(msg map[string]any) (ids []string, ok bool) {
	raw, ok := msg["whisper"].([]any)
	if !ok {
		return nil, false
	}
	ids = make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok {
			ids = append(ids, s)
		}
	}
	return ids, true
}

func chatAuthorID(msg map[string]any) string {
	if a, ok := msg["author"].(map[string]any); ok {
		if id, ok := a["id"].(string); ok {
			return id
		}
	}
	if id, ok := msg["user"].(string); ok {
		return id
	}
	return ""
}

// chatEventAllowed applies the filters of one chat subscriber.
func chatEventAllowed(f helpers.SSEFilters, data map[string]any, whisper []string, blind bool, authorID string) bool {
	if f.Speaker != "" {
		if speaker, ok := data["speaker"].(string); ok && speaker != f.Speaker {
			return false
		}
	}
	if f.Type != nil {
		if msgType, ok := data["type"].(float64); ok && int(msgType) != *f.Type {
			return false
		}
	}
	if f.WhisperOnly && len(whisper) == 0 {
		return false
	}
	// A key bound to a Foundry user reads no more than that user reads.
	if f.BoundUserID != "" && !helpers.CanUserSeeMessage(whisper, blind, authorID, f.BoundUserID) {
		return false
	}
	return true
}

func (s *Server) fanoutChatEvent(clientID string, data map[string]any) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	jsonStr := string(jsonBytes)

	// The module sends {type, data:{eventType, data:{message}}}, thus the event
	// type is one level into the envelope.
	eventType := "chat-create"
	if et, ok := moduleEventBody(data)["eventType"].(string); ok && et != "" {
		eventType = "chat-" + et
	}

	msg := chatEventPayload(data)
	whisper := chatWhisperTargets(msg)
	blind, _ := msg["blind"].(bool)
	authorID := chatAuthorID(msg)

	// The handler goroutine of each subscriber does the write. Refer to
	// handler.EnqueueSSE.
	frame := fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, jsonStr)
	for _, conn := range s.SSEManager.GetChatSSE(clientID) {
		if !chatEventAllowed(conn.Filters, data, whisper, blind, authorID) {
			continue
		}
		handler.EnqueueSSE(conn, frame)
	}

	for _, conn := range s.SSEManager.GetWSEvents(clientID) {
		if conn.Channel != "chat-events" {
			continue
		}
		if !chatEventAllowed(conn.Filters, data, whisper, blind, authorID) {
			continue
		}
		conn.SendFunc(map[string]any{"type": "chat-event", "event": eventType, "data": data})
	}
}

// moduleEventBody gives the fields of an event without the envelope of the
// module, {type, data:{...}}. A map with no envelope is given back unchanged.
func moduleEventBody(data map[string]any) map[string]any {
	if inner, ok := data["data"].(map[string]any); ok {
		return inner
	}
	return data
}

// rollEventBody finds the roll in the envelope of the module, {type, data:{...}}.
func rollEventBody(data map[string]any) map[string]any {
	return moduleEventBody(data)
}

// rollEventUserID finds the Foundry user of a roll in the envelope of the
// module, {type, data:{user:{id}}}.
func rollEventUserID(data map[string]any) string {
	m := rollEventBody(data)
	if uid, ok := m["userId"].(string); ok {
		return uid
	}
	if u, ok := m["user"].(map[string]any); ok {
		if id, ok := u["id"].(string); ok {
			return id
		}
	}
	return ""
}

// rollVisibility is what the fan-out needs to know about one roll event to
// apply the rule of a bound key.
type rollVisibility struct {
	userID     string
	whisper    []string
	hasWhisper bool
	blind      bool
}

func rollEventVisibility(data map[string]any) rollVisibility {
	m := rollEventBody(data)
	v := rollVisibility{userID: rollEventUserID(data)}
	v.whisper, v.hasWhisper = whisperList(m)
	v.blind, _ = m["blind"].(bool)
	return v
}

// rollEventAllowed applies the user filters of one roll subscriber. A bound key
// gets the rolls its user can see in Foundry. A roll event with no whisper
// list (a module older than 4.0.0) gives the rolls of the bound user only. An
// unknown user ID fails closed.
func rollEventAllowed(boundUserID, userID string, v rollVisibility) bool {
	if boundUserID != "" {
		if v.hasWhisper {
			return helpers.CanUserSeeMessage(v.whisper, v.blind, v.userID, boundUserID)
		}
		return v.userID == boundUserID
	}
	return userID == "" || v.userID == userID
}

func (s *Server) fanoutRollData(clientID string, data map[string]any) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	jsonStr := string(jsonBytes)

	vis := rollEventVisibility(data)

	frame := fmt.Sprintf("event: roll\ndata: %s\n\n", jsonStr)
	for _, conn := range s.SSEManager.GetRollSSE(clientID) {
		if !rollEventAllowed(conn.Filters.BoundUserID, conn.Filters.UserID, vis) {
			continue
		}
		handler.EnqueueSSE(conn, frame)
	}

	for _, conn := range s.SSEManager.GetWSEvents(clientID) {
		if conn.Channel != "roll-events" {
			continue
		}
		if !rollEventAllowed(conn.Filters.BoundUserID, conn.Filters.UserID, vis) {
			continue
		}
		conn.SendFunc(map[string]any{"type": "roll-event", "data": data})
	}
}

func (s *Server) fanoutHookEvent(clientID string, data map[string]any) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	jsonStr := string(jsonBytes)

	hookName, _ := data["hook"].(string)
	if hookName == "" {
		if innerData, ok := data["data"].(map[string]any); ok {
			hookName, _ = innerData["hook"].(string)
		}
	}

	for _, conn := range s.SSEManager.GetGenericSSE(clientID) {
		if len(conn.HookFilters) > 0 {
			matched := false
			for _, f := range conn.HookFilters {
				if f == hookName {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		handler.EnqueueSSE(conn, fmt.Sprintf("event: %s\ndata: %s\n\n", hookName, jsonStr))
	}

	for _, conn := range s.SSEManager.GetWSEvents(clientID) {
		if conn.Channel != "hooks" {
			continue
		}
		if len(conn.HookFilters) > 0 {
			matched := false
			for _, f := range conn.HookFilters {
				if f == hookName {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		conn.SendFunc(map[string]any{"type": "hook-event", "hook": hookName, "data": data})
	}
}

// combatVisibilityKey is the promise of the module that every combatant of this
// event holds a hidden flag and an owner list. An older module does not send it.
const combatVisibilityKey = "combatantVisibility"

// StaleCombatModuleNotice goes to a bound subscriber one time when the module is
// too old to filter. Without it the subscriber reads an empty stream and cannot
// tell why.
const StaleCombatModuleNotice = "The Foundry module of this world is too old to filter combat events for a " +
	"user-bound API key. The relay drops these events. Update the module, or use an unbound key."

// staleCombatFrame is the SSE form of StaleCombatModuleNotice.
var staleCombatFrame = func() string {
	b, _ := json.Marshal(map[string]string{"error": StaleCombatModuleNotice})
	return fmt.Sprintf("event: error\ndata: %s\n\n", string(b))
}()

// visibleCombatant applies the rule of Foundry: a hidden combatant goes to its
// owners only. It also removes the owner list, which is relay data, and the hit
// points of a combatant that the user does not own.
// It gives keep=false for an entry that the user must not see, and for a
// malformed entry.
func visibleCombatant(item any, userID string) (map[string]any, bool) {
	entry, ok := item.(map[string]any)
	if !ok {
		return nil, false
	}
	owned := false
	if owners, ok := entry["owners"].([]any); ok {
		for _, o := range owners {
			if id, _ := o.(string); id != "" && id == userID {
				owned = true
				break
			}
		}
	}
	if hidden, _ := entry["hidden"].(bool); hidden {
		if _, ok := entry["owners"].([]any); !ok || !owned {
			return nil, false
		}
	}
	out := make(map[string]any, len(entry))
	for k, v := range entry {
		// The module sends the GM view of the hit points. A user reads the HP of a
		// combatant that the user owns only.
		if k == "owners" || (k == "hp" && !owned) {
			continue
		}
		out[k] = v
	}
	return out, true
}

// combatEventForUser gives the payload that one bound user may read.
//
// filterable is false when the module does not stamp combatVisibilityKey. The
// relay then drops the event: an old module sends no hidden flag, thus the relay
// must not guess. send is false when the whole event is about a combatant that
// this user must not see, such as a hidden NPC that a GM adds.
//
// turn becomes the position of the active combatant in the list that the user
// gets, and null when the user must not see that combatant.
func combatEventForUser(payload map[string]any, userID string) (out map[string]any, send, filterable bool) {
	if flag, _ := payload[combatVisibilityKey].(bool); !flag {
		return nil, false, false
	}

	out = make(map[string]any, len(payload))
	for k, v := range payload {
		if k == combatVisibilityKey {
			continue
		}
		out[k] = v
	}

	// turn is an index into the full list of the module. The user gets a shorter
	// list, thus the index must point into that list. An index that stays as it
	// is tells the user how many hidden combatants come before the active one.
	active := -1
	if turn, ok := payload["turn"].(float64); ok && turn >= 0 && turn == float64(int(turn)) {
		active = int(turn)
	}
	userTurn := -1
	if list, ok := payload["combatants"].([]any); ok {
		kept := make([]any, 0, len(list))
		for i, item := range list {
			if entry, keep := visibleCombatant(item, userID); keep {
				if i == active {
					userTurn = len(kept)
				}
				kept = append(kept, entry)
			}
		}
		out["combatants"] = kept
	}
	if _, ok := payload["turn"]; ok {
		if userTurn >= 0 {
			out["turn"] = userTurn
		} else {
			// The active combatant is hidden from this user, or the event has no
			// list to find it in.
			out["turn"] = nil
		}
	}

	if item, ok := payload["combatant"]; ok {
		entry, keep := visibleCombatant(item, userID)
		if !keep {
			return nil, false, true
		}
		out["combatant"] = entry
	}

	return out, true, true
}

func (s *Server) fanoutCombatEvent(clientID string, data map[string]any) {
	// The module wraps the payload as {type:"combat-event", data:{...}}; unwrap so
	// eventType and encounterId sit at the top level for SSE consumers.
	payload := data
	if nested, ok := data["data"].(map[string]any); ok {
		payload = nested
	}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return
	}
	jsonStr := string(jsonBytes)

	eventType, _ := payload["eventType"].(string)
	encounterId, _ := payload["encounterId"].(string)

	// One filtered copy per bound user, made on the first subscriber that needs
	// it. Most worlds have no bound subscriber, thus this stays empty.
	type combatView struct {
		payload    map[string]any
		frame      string
		send       bool
		filterable bool
	}
	views := map[string]combatView{}
	viewFor := func(userID string) combatView {
		if v, ok := views[userID]; ok {
			return v
		}
		v := combatView{}
		v.payload, v.send, v.filterable = combatEventForUser(payload, userID)
		if v.send {
			if b, err := json.Marshal(v.payload); err == nil {
				v.frame = fmt.Sprintf("event: combat-%s\ndata: %s\n\n", eventType, string(b))
			} else {
				v.send = false
			}
		}
		views[userID] = v
		return v
	}

	for _, conn := range s.SSEManager.GetCombatSSE(clientID) {
		if conn.EncounterID != "" && conn.EncounterID != encounterId {
			continue
		}
		if conn.BoundUserID == "" {
			handler.EnqueueSSE(conn, fmt.Sprintf("event: combat-%s\ndata: %s\n\n", eventType, jsonStr))
			continue
		}
		v := viewFor(conn.BoundUserID)
		if !v.filterable {
			if conn.WarnStaleModule() {
				handler.EnqueueSSE(conn, staleCombatFrame)
			}
			continue
		}
		if !v.send {
			continue
		}
		handler.EnqueueSSE(conn, v.frame)
	}

	for _, conn := range s.SSEManager.GetWSEvents(clientID) {
		if conn.Channel != "combat-events" {
			continue
		}
		if conn.Filters.BoundUserID == "" {
			conn.SendFunc(map[string]any{"type": "combat-event", "event": "combat-" + eventType, "data": payload})
			continue
		}
		v := viewFor(conn.Filters.BoundUserID)
		if !v.filterable {
			if conn.WarnStaleModule() {
				conn.SendFunc(map[string]any{"type": "error", "channel": "combat-events", "error": StaleCombatModuleNotice})
			}
			continue
		}
		if !v.send {
			continue
		}
		conn.SendFunc(map[string]any{"type": "combat-event", "event": "combat-" + eventType, "data": v.payload})
	}
}

func (s *Server) fanoutActorEvent(clientID string, data map[string]any) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	jsonStr := string(jsonBytes)

	actorUUID, _ := data["actorUuid"].(string)
	eventType, _ := data["eventType"].(string)

	for _, conn := range s.SSEManager.GetActorSSE(clientID) {
		if conn.ActorUUID != "" && conn.ActorUUID != actorUUID {
			continue
		}
		handler.EnqueueSSE(conn, fmt.Sprintf("event: actor-%s\ndata: %s\n\n", eventType, jsonStr))
	}

	for _, conn := range s.SSEManager.GetWSEvents(clientID) {
		if conn.Channel != "actor-events" {
			continue
		}
		if conn.ActorUUID != "" && conn.ActorUUID != actorUUID {
			continue
		}
		conn.SendFunc(map[string]any{"type": "actor-event", "event": "actor-" + eventType, "data": data})
	}
}

func (s *Server) fanoutSceneEvent(clientID string, data map[string]any) {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return
	}
	jsonStr := string(jsonBytes)

	sceneID, _ := data["sceneId"].(string)
	eventType, _ := data["eventType"].(string)

	for _, conn := range s.SSEManager.GetSceneSSE(clientID) {
		if conn.SceneID != "" && conn.SceneID != sceneID {
			continue
		}
		handler.EnqueueSSE(conn, fmt.Sprintf("event: scene-%s\ndata: %s\n\n", eventType, jsonStr))
	}

	for _, conn := range s.SSEManager.GetWSEvents(clientID) {
		if conn.Channel != "scene-events" {
			continue
		}
		if conn.SceneID != "" && conn.SceneID != sceneID {
			continue
		}
		conn.SendFunc(map[string]any{"type": "scene-event", "event": "scene-" + eventType, "data": data})
	}
}

func findStaticFile(baseDir, relPath string) string {
	p := filepath.Join(baseDir, relPath)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

func cacheControl(maxAge string, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", maxAge)
		handler.ServeHTTP(w, r)
	})
}

// startReconciliationLoop revalidates every local client against the database
// and closes any with a revoked key or token, or an account that cannot use the
// relay (4002). It is the safety net behind
// the disconnect broadcast, which is fire-and-forget and disappears during a
// Redis outage. Each instance reconciles only its own clients.
func (s *Server) startReconciliationLoop(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.reconcileConnections(ctx)
			}
		}
	}()
}

func (s *Server) reconcileConnections(ctx context.Context) {
	clients := s.ClientManager.SnapshotLocalClients()
	if len(clients) == 0 {
		return
	}

	disconnected := 0
	for _, c := range clients {
		if !c.IsAlive() {
			continue
		}
		// Short per-client context, so one slow query cannot stall the pass.
		lookupCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

		// Catches rotation and account deletion. c.APIKey() is already the hash.
		user, err := s.db.UserStore().FindByAPIKeyHash(lookupCtx, c.APIKey())
		if err != nil {
			cancel()
			log.Warn().Err(err).Str("clientId", c.ID()).Msg("Reconciliation: FindByAPIKey failed, skipping client")
			continue
		}
		if user == nil {
			cancel()
			log.Info().Str("clientId", c.ID()).Msg("Reconciliation: master API key no longer valid, disconnecting")
			s.ClientManager.ForceDisconnectLocal(c, 4002, "Master API key revoked")
			s.ClientManager.RemoveClient(c.ID())
			ws.CloseClientAPIConnectionsForKey(c.APIKey(), 4002, "Master API key revoked")
			disconnected++
			continue
		}

		// An account can lose its standing while a world stays connected: an
		// admin disables it, or an operator flags a key rotation. The same three
		// checks gate every new HTTP request and every new WebSocket connection.
		if user.Disabled || !user.EmailVerified || user.APIKeyRotationRequired {
			cancel()
			log.Info().Str("clientId", c.ID()).Int64("userId", user.ID).
				Msg("Reconciliation: the account cannot use the relay, disconnecting")
			s.ClientManager.ForceDisconnectLocal(c, 4002, "Account is not able to use the relay")
			s.ClientManager.RemoveClient(c.ID())
			ws.CloseClientAPIConnectionsForKey(c.APIKey(), 4002, "Account is not able to use the relay")
			disconnected++
			continue
		}

		if tokenID := c.ConnectionTokenID(); tokenID != 0 {
			token, err := s.db.ConnectionTokenStore().FindByID(lookupCtx, tokenID)
			if err != nil {
				cancel()
				log.Warn().Err(err).Str("clientId", c.ID()).Int64("tokenId", tokenID).Msg("Reconciliation: FindByID failed, skipping client")
				continue
			}
			if token == nil || token.UserID != user.ID {
				cancel()
				log.Info().Str("clientId", c.ID()).Int64("tokenId", tokenID).Msg("Reconciliation: connection token revoked, disconnecting")
				s.ClientManager.ForceDisconnectLocal(c, 4002, "Connection token revoked")
				s.ClientManager.RemoveClient(c.ID())
				disconnected++
				continue
			}
		}

		cancel()
	}

	if disconnected > 0 {
		log.Info().Int("disconnected", disconnected).Int("scanned", len(clients)).Msg("Reconciliation pass complete")
	}
}
