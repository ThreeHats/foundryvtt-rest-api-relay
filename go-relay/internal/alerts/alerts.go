// Package alerts dispatches admin-level alerts to configured destinations.
//
// PII safety: an alert message MUST NOT hold a user email or a full IP in its
// body. Use an opaque identifier, such as a user ID or a client ID.
package alerts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/mail"
	"net/smtp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/rs/zerolog/log"
)

const (
	TypeFailedAuthSpike          = "failed_auth_spike"
	TypeFlaggedConnection        = "flagged_connection"
	TypeRateLimitBurst           = "rate_limit_burst"
	TypeAdminLogin               = "admin_login"
	TypeDuplicateConnectionSpike = "duplicate_connection_spike"
	TypeMetadataMismatchSpike    = "metadata_mismatch_spike"
	TypeExecuteJsBurst           = "execute_js_burst"
	TypePasswordResetFlood       = "password_reset_flood"
	TypeInvalidTokenSpike        = "invalid_token_spike"
	TypeNewIPForToken            = "new_ip_for_token"
	TypeAccountPasswordChange    = "account_password_change"

	TypeWorldIDCrossAccount = "world_id_cross_account"
	TypeRegistrationSpike   = "registration_spike"

	TypeClientDisconnectSpike = "client_disconnect_spike"
	TypeSystemUnhealthy       = "system_unhealthy"
	TypeHeadlessSessionFlood  = "headless_session_flood"
	TypeStripePaymentFailed   = "stripe_payment_failed"
	// TypeStripeConfigFault tells that the Stripe key or the webhook endpoint
	// is wrong, thus the relay cannot keep the subscriptions current.
	TypeStripeConfigFault = "stripe_config_fault"

	TypeNewUserRegistration           = "new_user_registration"
	TypeNewSubscription               = "new_subscription"
	TypeSubscriptionCancelled         = "subscription_cancelled"
	TypeUserMonthlyLimitApproach      = "user_monthly_limit_approaching"
	TypeScopedKeyMonthlyLimitApproach = "scoped_key_monthly_limit_approaching"
)

type Event struct {
	Type      string         `json:"type"`
	Severity  string         `json:"severity"` // "info" | "warning" | "critical"
	Message   string         `json:"message"`
	Details   map[string]any `json:"details,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
}

var globalDB *database.DB

// alertTimeout bounds one Discord delivery, redirects included.
const alertTimeout = 10 * time.Second

// An admin sets the Discord destination through the API, thus the SSRF guard
// gates it: the client refuses a redirect or a rebound DNS answer that points
// into private address space. The policy starts at public-only, and
// WEBHOOK_URL_ALLOWLIST adds exceptions at startup.
var (
	alertURLMu        sync.RWMutex
	alertURLAllowlist = urlguard.ParseAllowlistFor("", "webhook URL", "WEBHOOK_URL_ALLOWLIST")
	alertClient       = urlguard.NewSafeHTTPClient(alertURLAllowlist, alertTimeout)
)

// SetURLAllowlist must run at startup, before any alert fires.
func SetURLAllowlist(allowlist urlguard.Allowlist) {
	alertURLMu.Lock()
	defer alertURLMu.Unlock()
	alertURLAllowlist = allowlist
	alertClient = urlguard.NewSafeHTTPClient(allowlist, alertTimeout)
}

func alertURLPolicy() (urlguard.Allowlist, *http.Client) {
	alertURLMu.RLock()
	defer alertURLMu.RUnlock()
	return alertURLAllowlist, alertClient
}

type smtpCfg struct {
	Host        string
	Port        int
	User        string
	Pass        string
	From        string
	FrontendURL string
}

var globalSMTP *smtpCfg

// Init spares every callsite from threading the DB and SMTP config through.
func Init(db *database.DB, host string, port int, user, pass, from, frontendURL string) {
	globalDB = db
	globalSMTP = &smtpCfg{host, port, user, pass, from, frontendURL}
}

var recentEvents = struct {
	mu     sync.Mutex
	events []Event
	max    int
}{max: 200}

func RecentEvents() []Event {
	recentEvents.mu.Lock()
	defer recentEvents.mu.Unlock()
	out := make([]Event, len(recentEvents.events))
	copy(out, recentEvents.events)
	return out
}

type trackerEntry struct {
	mu        sync.Mutex
	count     int
	windowEnd time.Time
	lastFired time.Time
	// cooldownEnd is the time until which the entry must stay: without the
	// entry the same alert fires again in the next window.
	cooldownEnd time.Time
}

var trackerMap sync.Map // key string → *trackerEntry

// The tracker keys come from the network: a source IP, a client id, a key
// prefix. Nothing removes an entry when its subject stops, thus a sweep bounds
// the map.
const (
	// trackerIdleTTL is how long a silent entry stays.
	trackerIdleTTL = time.Hour
	// trackerSweepEvery is the normal time between sweeps.
	trackerSweepEvery = 10 * time.Minute
	// trackerMaxEntries starts an early sweep, at most one per
	// trackerSweepFloor.
	trackerMaxEntries = 20000
	trackerSweepFloor = 30 * time.Second
)

var (
	trackerCount     atomic.Int64
	trackerLastSweep atomic.Int64 // unix nanoseconds
)

// sweepTrackers drops every entry that is idle for longer than ttl. A fresh
// entry has no window end yet, thus it stays.
func sweepTrackers(now time.Time, ttl time.Duration) {
	cutoff := now.Add(-ttl)
	remaining := int64(0)
	trackerMap.Range(func(k, v any) bool {
		e := v.(*trackerEntry)
		e.mu.Lock()
		idle := !e.windowEnd.IsZero() && e.windowEnd.Before(cutoff) && e.lastFired.Before(cutoff) &&
			!now.Before(e.cooldownEnd)
		e.mu.Unlock()
		if idle {
			trackerMap.Delete(k)
			return true
		}
		remaining++
		return true
	})
	trackerCount.Store(remaining)
}

// maybeSweepTrackers runs a sweep on the normal interval, and sooner when the
// map passes its cap. The cap sweep uses no grace period, so a flood of one-shot
// keys cannot hold memory for an hour. An entry in its cooldown stays in each
// sweep: the flood must not make an alert fire again.
func maybeSweepTrackers(now time.Time) {
	last := trackerLastSweep.Load()
	elapsed := now.Sub(time.Unix(0, last))
	over := trackerCount.Load() > trackerMaxEntries
	if last != 0 && elapsed < trackerSweepEvery && !(over && elapsed >= trackerSweepFloor) {
		return
	}
	if !trackerLastSweep.CompareAndSwap(last, now.UnixNano()) {
		return // another caller is sweeping
	}
	ttl := trackerIdleTTL
	if over {
		ttl = 0
	}
	sweepTrackers(now, ttl)
}

// Track returns true when the window count reaches threshold and the cooldown
// since the last fire has passed.
func Track(key string, threshold int, window, cooldown time.Duration) bool {
	maybeSweepTrackers(time.Now())

	v, loaded := trackerMap.LoadOrStore(key, &trackerEntry{})
	if !loaded {
		trackerCount.Add(1)
	}
	e := v.(*trackerEntry)

	e.mu.Lock()
	defer e.mu.Unlock()

	now := time.Now()
	if now.After(e.windowEnd) {
		e.count = 0
		e.windowEnd = now.Add(window)
	}
	e.count++

	if e.count >= threshold && now.After(e.lastFired.Add(cooldown)) {
		e.lastFired = now
		e.cooldownEnd = now.Add(cooldown)
		return true
	}
	return false
}

// Fire is best-effort: a failure logs and does not block the caller.
func Fire(event Event) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	recentEvents.mu.Lock()
	recentEvents.events = append(recentEvents.events, event)
	if len(recentEvents.events) > recentEvents.max {
		recentEvents.events = recentEvents.events[len(recentEvents.events)-recentEvents.max:]
	}
	recentEvents.mu.Unlock()

	if globalDB == nil {
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cfg, err := globalDB.AlertConfigStore().Get(ctx)
		if err != nil {
			log.Warn().Err(err).Msg("alerts: failed to load config")
			return
		}
		subs, err := globalDB.AlertSubscriptionStore().FindByAlertType(ctx, event.Type)
		if err != nil {
			log.Warn().Err(err).Str("type", event.Type).Msg("alerts: failed to load subscriptions")
			return
		}
		for _, sub := range subs {
			dest := ""
			switch sub.Channel {
			case "discord":
				dest = cfg.DiscordWebhookURL
			case "email":
				dest = cfg.EmailDestination
			}
			if dest == "" {
				continue
			}
			ch := sub.Channel
			go dispatch(dest, ch, event)
		}
	}()
}

func TestChannel(channel, destination string) error {
	if destination == "" {
		return fmt.Errorf("no destination configured for channel %q", channel)
	}
	testEvent := Event{
		Type:      "test_alert",
		Severity:  "info",
		Message:   fmt.Sprintf("Test alert via %s", channel),
		Timestamp: time.Now(),
	}
	return dispatch(destination, channel, testEvent)
}

func dispatch(destination, channel string, event Event) error {
	switch channel {
	case "discord":
		if err := sendDiscord(destination, event); err != nil {
			log.Warn().Err(err).Str("channel", channel).Msg("alerts: discord delivery failed")
			return err
		}
	case "email":
		if globalSMTP != nil && globalSMTP.Host != "" {
			subject := fmt.Sprintf("[%s] Relay Alert: %s", strings.ToUpper(event.Severity), event.Type)
			body := buildAlertEmailBody(event)
			if err := sendAlertEmail(destination, subject, body); err != nil {
				log.Warn().Err(err).Str("channel", channel).Msg("alerts: email delivery failed")
				return err
			}
		} else {
			log.Info().Str("channel", channel).Str("type", event.Type).Msg("alerts: email delivery skipped (SMTP not configured)")
		}
	default:
		log.Warn().Str("channel", channel).Msg("alerts: unknown channel")
	}
	return nil
}

func sendDiscord(webhookURL string, event Event) error {
	embed := map[string]any{
		"title":       fmt.Sprintf("[%s] %s", event.Severity, event.Type),
		"description": event.Message,
		"timestamp":   event.Timestamp.UTC().Format(time.RFC3339),
		"color":       severityColor(event.Severity),
	}
	if len(event.Details) > 0 {
		fields := make([]map[string]any, 0, len(event.Details))
		for k, v := range event.Details {
			fields = append(fields, map[string]any{
				"name":   k,
				"value":  fmt.Sprintf("%v", v),
				"inline": true,
			})
		}
		embed["fields"] = fields
	}
	payload := map[string]any{
		"embeds": []any{embed},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	allowlist, client := alertURLPolicy()
	ctx, cancel := context.WithTimeout(context.Background(), alertTimeout)
	defer cancel()
	if err := urlguard.Validate(ctx, webhookURL, allowlist); err != nil {
		return fmt.Errorf("alert webhook URL rejected: %w", urlguard.ScrubURLError(err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return urlguard.ScrubURLError(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return urlguard.ScrubURLError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("discord returned status %d", resp.StatusCode)
	}
	return nil
}

// buildAlertEmailBody returns the HTML body of an alert email. A request can
// set the message and the details, for example a URL path. Thus every text
// value is escaped before it goes into the HTML.
func buildAlertEmailBody(event Event) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family: Arial, sans-serif; max-width: 600px; margin: 0 auto;">
  <h2 style="color: %s;">[%s] %s</h2>
  <p>%s</p>
  <p style="color: #888; font-size: 0.85em;">%s</p>`,
		severityHexColor(event.Severity),
		html.EscapeString(strings.ToUpper(event.Severity)),
		html.EscapeString(event.Type),
		html.EscapeString(event.Message),
		event.Timestamp.UTC().Format(time.RFC1123),
	))
	if len(event.Details) > 0 {
		sb.WriteString("<table style=\"border-collapse:collapse;width:100%;margin-top:1em;\">")
		for k, v := range event.Details {
			sb.WriteString(fmt.Sprintf(
				"<tr><td style=\"padding:4px 8px;border:1px solid #ddd;font-weight:bold;\">%s</td><td style=\"padding:4px 8px;border:1px solid #ddd;\">%s</td></tr>",
				html.EscapeString(k), html.EscapeString(fmt.Sprintf("%v", v)),
			))
		}
		sb.WriteString("</table>")
	}
	sb.WriteString("</body></html>")
	return sb.String()
}

func sendAlertEmail(to, subject, body string) error {
	if globalSMTP == nil {
		return fmt.Errorf("SMTP not configured")
	}
	msg := strings.Join([]string{
		fmt.Sprintf("From: %s", globalSMTP.From),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		body,
	}, "\r\n")

	addr := fmt.Sprintf("%s:%d", globalSMTP.Host, globalSMTP.Port)
	var auth smtp.Auth
	if globalSMTP.User != "" {
		auth = smtp.PlainAuth("", globalSMTP.User, globalSMTP.Pass, globalSMTP.Host)
	}
	fromAddr := extractEmailAddress(globalSMTP.From)
	return smtp.SendMail(addr, auth, fromAddr, []string{to}, []byte(msg))
}

func extractEmailAddress(from string) string {
	addr, err := mail.ParseAddress(from)
	if err != nil {
		return from
	}
	return addr.Address
}

func severityColor(severity string) int {
	switch severity {
	case "critical":
		return 0xE53935
	case "warning":
		return 0xFB8C00
	default:
		return 0x1E88E5
	}
}

func severityHexColor(severity string) string {
	switch severity {
	case "critical":
		return "#e53935"
	case "warning":
		return "#fb8c00"
	default:
		return "#1e88e5"
	}
}
