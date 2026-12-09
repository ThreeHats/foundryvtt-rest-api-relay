package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/rs/zerolog/log"
)

// NotificationEvent maps to a per-event toggle on NotificationSettings and/or
// ApiKeyNotificationSettings.
type NotificationEvent string

const (
	EventConnect          NotificationEvent = "connect"
	EventDisconnect       NotificationEvent = "disconnect"
	EventMetadataMismatch NotificationEvent = "metadata-mismatch"
	EventSettingsChange   NotificationEvent = "settings-change"
	EventExecuteJs        NotificationEvent = "execute-js"
	EventMacroExecute     NotificationEvent = "macro-execute"
	EventRateLimit        NotificationEvent = "rate-limit"
	EventError            NotificationEvent = "error"
	// Always on, and sent only through the batcher, never directly.
	EventRemoteRequest NotificationEvent = "remote-request"
	// The silent alarm: a stolen connection token cannot take over while the true
	// client is online, and this tells the owner somebody tried. Always on.
	EventDuplicateConnectionRejected NotificationEvent = "duplicate-connection-rejected"
	// First connect of a clientId only; EventConnect fires on every reconnect.
	EventNewClientConnect NotificationEvent = "new-client-connect"
)

// NotificationContext carries whatever metadata is available; only Event is
// required.
type NotificationContext struct {
	Event       NotificationEvent
	UserID      int64  // Account that owns the affected client/key (always required)
	ApiKeyID    int64  // Optional: scoped key associated with this event (0 if N/A)
	ClientID    string // Foundry client ID, if applicable
	WorldID     string
	WorldTitle  string
	SystemID    string
	IPAddress   string
	Description string // Free-form description (e.g., the script for execute-js)
	Reason      string // For metadata mismatches: details of the mismatch
	Severity    string // "info" | "alert"; "alert" forces a red embed and an [ALERT] mail subject
}

type NotificationStores struct {
	NotificationSettings            NotificationSettingsLookup
	ApiKeyNotificationSettings      ApiKeyNotificationSettingsLookup
	KnownClientNotificationSettings KnownClientNotificationSettingsLookup
	KnownClients                    KnownClientLookup
}

// An interface, not the store type, to avoid an import cycle with model.
type NotificationSettingsLookup interface {
	FindByUser(ctx context.Context, userID int64) (*model.NotificationSettings, error)
}

type ApiKeyNotificationSettingsLookup interface {
	FindByApiKey(ctx context.Context, apiKeyID int64) (*model.ApiKeyNotificationSettings, error)
}

type KnownClientNotificationSettingsLookup interface {
	FindByKnownClient(ctx context.Context, knownClientID int64) (*model.KnownClientNotificationSettings, error)
}

type KnownClientLookup interface {
	FindByClientID(ctx context.Context, userID int64, clientID string) (*model.KnownClient, error)
}

// Dispatcher routes an event to the account-level destinations and, when the
// event carries an ApiKeyID, the per-key ones as well; both can fire for one
// event. Fire-and-forget: failures are logged, never returned. A per-user
// debounce suppresses repeats of the same event for the same client within
// NotificationDebounceWindowSecs.
type Dispatcher struct {
	stores      NotificationStores
	smtpCfg     *NotificationConfig
	frontendURL string
	// debounceEntry values, keyed "{userID}:{event}:{clientID}".
	debounce sync.Map
	// debounceMu makes the check and the record of one send a single step.
	debounceMu sync.Mutex
	// afterDebounceCheck runs between the check and the record. A test sets
	// it to hold a call at that point. nil in production.
	afterDebounceCheck func()
}

// debounceEntry holds the last send time and the window of the account that
// sent it.
type debounceEntry struct {
	last   time.Time
	window time.Duration
}

func NewDispatcher(stores NotificationStores, smtpCfg *NotificationConfig, frontendURL string) *Dispatcher {
	return &Dispatcher{
		stores:      stores,
		smtpCfg:     smtpCfg,
		frontendURL: frontendURL,
	}
}

// debounceKey names the window one notification shares.
//
// A new-world event drops the clientId: the caller picks that value, thus a
// per-client key lets one credential mint an unlimited number of fresh ids and
// send one message for each. Every other event keeps the clientId, because there
// the id names a world the account already owns.
func (d *Dispatcher) debounceKey(nc NotificationContext) string {
	if nc.Event == EventNewClientConnect {
		return fmt.Sprintf("%d:%s", nc.UserID, nc.Event)
	}
	return fmt.Sprintf("%d:%s:%s", nc.UserID, nc.Event, nc.ClientID)
}

// debounceRetention keeps an entry well past the window of its account, so a
// sweep does not revive a suppressed notification when the account makes its
// window longer.
const debounceRetention = 24 * time.Hour

// debounceSweepInterval is how often Start sweeps the debounce map.
const debounceSweepInterval = 10 * time.Minute

// Start sweeps the debounce map until ctx ends. Nothing else removes an entry,
// thus without it the map would hold one entry per event for the life of the
// process.
func (d *Dispatcher) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(debounceSweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				d.sweepDebounce(now)
			}
		}
	}()
}

// sweepDebounce drops each entry that its own account window can no longer use.
func (d *Dispatcher) sweepDebounce(now time.Time) {
	d.debounce.Range(func(k, v any) bool {
		e, ok := v.(debounceEntry)
		if !ok {
			d.debounce.Delete(k)
			return true
		}
		keep := e.window * 4
		if keep < debounceRetention {
			keep = debounceRetention
		}
		if now.Sub(e.last) > keep {
			d.debounce.Delete(k)
		}
		return true
	})
}

// passDebounce tells if a send for key can go out now, and records it when it
// can. The check and the record are one step under the lock, thus of two
// calls at the same time only one passes.
func (d *Dispatcher) passDebounce(key string, window time.Duration, now time.Time) bool {
	d.debounceMu.Lock()
	defer d.debounceMu.Unlock()
	if raw, loaded := d.debounce.Load(key); loaded {
		if e, ok := raw.(debounceEntry); ok && now.Sub(e.last) < window {
			return false
		}
	}
	if d.afterDebounceCheck != nil {
		d.afterDebounceCheck()
	}
	d.debounce.Store(key, debounceEntry{last: now, window: window})
	return true
}

// Dispatch sends to every matching destination. Call it from a goroutine: it
// makes blocking HTTP and SMTP calls.
func (d *Dispatcher) Dispatch(nc NotificationContext) {
	if nc.UserID == 0 {
		log.Warn().Str("event", string(nc.Event)).Msg("Dispatch called with no UserID")
		return
	}

	ctx := context.Background()

	if d.stores.NotificationSettings != nil {
		acct, err := d.stores.NotificationSettings.FindByUser(ctx, nc.UserID)
		if err == nil && acct != nil && acct.NotificationDebounceWindowSecs > 0 {
			debounceKey := d.debounceKey(nc)
			window := time.Duration(acct.NotificationDebounceWindowSecs) * time.Second
			// A suppressed event goes to no destination: the account, the key
			// and the world destinations below all stay silent.
			if !d.passDebounce(debounceKey, window, time.Now()) {
				log.Debug().
					Str("event", string(nc.Event)).
					Str("clientId", nc.ClientID).
					Int64("userId", nc.UserID).
					Msg("Notification suppressed by debounce window")
				return
			}
		}

		if acct != nil && d.accountEventEnabled(acct, nc.Event) {
			d.sendToDestination(
				acct.DiscordWebhookURL.String,
				acct.NotifyEmail.String,
				nc,
			)
		}
	}

	if nc.ApiKeyID != 0 && d.stores.ApiKeyNotificationSettings != nil {
		keyNS, err := d.stores.ApiKeyNotificationSettings.FindByApiKey(ctx, nc.ApiKeyID)
		if err == nil && keyNS != nil && d.keyEventEnabled(keyNS, nc.Event) {
			d.sendToDestination(
				keyNS.DiscordWebhookURL.String,
				keyNS.NotifyEmail.String,
				nc,
			)
		}
	}

	if nc.ClientID != "" &&
		d.stores.KnownClients != nil &&
		d.stores.KnownClientNotificationSettings != nil {
		switch nc.Event {
		case EventConnect, EventDisconnect, EventExecuteJs, EventMacroExecute:
			kc, err := d.stores.KnownClients.FindByClientID(ctx, nc.UserID, nc.ClientID)
			if err == nil && kc != nil {
				worldNS, err := d.stores.KnownClientNotificationSettings.FindByKnownClient(ctx, kc.ID)
				if err == nil && worldNS != nil && d.worldEventEnabled(worldNS, nc.Event) {
					d.sendToDestination(
						worldNS.DiscordWebhookURL.String,
						worldNS.NotifyEmail.String,
						nc,
					)
				}
			}
		}
	}
}

func (d *Dispatcher) accountEventEnabled(s *model.NotificationSettings, event NotificationEvent) bool {
	switch event {
	case EventNewClientConnect:
		return s.NotifyOnNewClientConnect
	case EventConnect:
		return s.NotifyOnConnect
	case EventDisconnect:
		return s.NotifyOnDisconnect
	case EventMetadataMismatch:
		return s.NotifyOnMetadataMismatch
	case EventDuplicateConnectionRejected:
		// Security-critical: no per-event toggle.
		return true
	case EventRemoteRequest:
		return s.NotifyOnCrossWorldRequests
	case EventSettingsChange:
		return s.NotifyOnSettingsChange
	case EventExecuteJs:
		return s.NotifyOnExecuteJs
	case EventMacroExecute:
		return s.NotifyOnMacroExecute
	}
	return false
}

func (d *Dispatcher) keyEventEnabled(s *model.ApiKeyNotificationSettings, event NotificationEvent) bool {
	switch event {
	case EventExecuteJs:
		return s.NotifyOnExecuteJs
	case EventMacroExecute:
		return s.NotifyOnMacroExecute
	case EventRateLimit:
		return s.NotifyOnRateLimit
	case EventError:
		return s.NotifyOnError
	}
	// connect/disconnect/settings-change/metadata-mismatch are account-level only.
	return false
}

func (d *Dispatcher) worldEventEnabled(s *model.KnownClientNotificationSettings, event NotificationEvent) bool {
	switch event {
	case EventConnect:
		return s.NotifyOnConnect
	case EventDisconnect:
		return s.NotifyOnDisconnect
	case EventExecuteJs:
		return s.NotifyOnExecuteJs
	case EventMacroExecute:
		return s.NotifyOnMacroExecute
	}
	return false
}

func (d *Dispatcher) sendToDestination(discordWebhookURL, notifyEmail string, nc NotificationContext) {
	title, color := titleAndColor(nc.Event)
	if nc.Severity == "alert" {
		color = 15158332 // red
	}
	description := buildDescription(nc)

	if discordWebhookURL != "" {
		if err := sendDiscordEmbed(discordWebhookURL, title, description, color); err != nil {
			log.Warn().Err(err).Str("event", string(nc.Event)).Msg("Discord notification failed")
		}
	}

	if notifyEmail != "" && d.smtpCfg != nil && d.smtpCfg.SMTPHost != "" {
		subject := fmt.Sprintf("Foundry REST API: %s", title)
		if nc.Severity == "alert" {
			subject = "[ALERT] " + subject
		}
		body := fmt.Sprintf("%s\n\n%s\n\n--\nFoundry REST API Relay\n%s",
			title, description, d.frontendURL)
		if err := sendEmail(notifyEmail, subject, body, d.smtpCfg); err != nil {
			log.Warn().Err(err).Str("event", string(nc.Event)).Msg("Email notification failed")
		}
	}
}

func titleAndColor(event NotificationEvent) (string, int) {
	switch event {
	case EventNewClientConnect:
		return "New Foundry World Connected", 3066993 // green
	case EventConnect:
		return "Foundry Client Connected", 3066993 // green
	case EventDisconnect:
		return "Foundry Client Disconnected", 15105570 // orange
	case EventMetadataMismatch:
		return "⚠ Suspicious Connection: Metadata Mismatch", 15158332 // red
	case EventDuplicateConnectionRejected:
		return "⚠ Rejected Duplicate Connection", 15158332 // red
	case EventRemoteRequest:
		return "Cross-World Activity Summary", 3447003 // blue
	case EventSettingsChange:
		return "⚠ Foundry Module Setting Changed", 15105570 // orange
	case EventExecuteJs:
		return "execute-js Called", 3447003 // blue
	case EventMacroExecute:
		return "macro-execute Called", 3447003 // blue
	case EventRateLimit:
		return "API Key Rate-Limited", 15105570 // orange
	case EventError:
		return "API Key Error", 15158332 // red
	}
	return "Foundry REST API Event", 3447003
}

func buildDescription(nc NotificationContext) string {
	desc := ""
	if nc.WorldTitle != "" {
		desc += fmt.Sprintf("**World:** %s\n", nc.WorldTitle)
	}
	if nc.ClientID != "" {
		desc += fmt.Sprintf("**Client:** `%s`\n", nc.ClientID)
	}
	if nc.SystemID != "" {
		desc += fmt.Sprintf("**System:** %s\n", nc.SystemID)
	}
	if nc.IPAddress != "" {
		desc += fmt.Sprintf("**IP:** %s\n", nc.IPAddress)
	}
	if nc.Reason != "" {
		desc += fmt.Sprintf("**Reason:** %s\n", nc.Reason)
	}
	if nc.Description != "" {
		desc += fmt.Sprintf("\n%s", nc.Description)
	}
	if desc == "" {
		desc = "(no additional details)"
	}
	return desc
}
