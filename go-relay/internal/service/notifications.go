package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/rs/zerolog/log"
)

// notifyTimeout bounds one Discord webhook request, redirects included.
const notifyTimeout = 10 * time.Second

// Discord URLs are user-supplied, so an SSRF guard gates them and the client
// refuses redirects and rebound DNS into private address space. The policy
// starts at public-only; WEBHOOK_URL_ALLOWLIST ADDS exceptions at startup, it
// never confines notifications to the hosts it names.
var (
	notifyMu        sync.RWMutex
	notifyAllowlist = urlguard.ParseAllowlistFor("", "webhook URL", "WEBHOOK_URL_ALLOWLIST")
	notifyClient    = urlguard.NewSafeHTTPClient(notifyAllowlist, notifyTimeout)
)

// SetNotificationURLAllowlist must run at startup, before any notification fires.
func SetNotificationURLAllowlist(allowlist urlguard.Allowlist) {
	notifyMu.Lock()
	defer notifyMu.Unlock()
	notifyAllowlist = allowlist
	notifyClient = urlguard.NewSafeHTTPClient(allowlist, notifyTimeout)
}

func notifyPolicy() (urlguard.Allowlist, *http.Client) {
	notifyMu.RLock()
	defer notifyMu.RUnlock()
	return notifyAllowlist, notifyClient
}

// postDiscordWebhook is the single exit for Discord notifications, so no call
// site can forget the SSRF guard.
func postDiscordWebhook(webhookURL string, payload map[string]any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal discord payload: %w", err)
	}

	allowlist, client := notifyPolicy()
	ctx, cancel := context.WithTimeout(context.Background(), notifyTimeout)
	defer cancel()
	if err := urlguard.Validate(ctx, webhookURL, allowlist); err != nil {
		return fmt.Errorf("discord webhook URL rejected: %w", urlguard.ScrubURLError(err))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("discord webhook request: %w", urlguard.ScrubURLError(err))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("discord webhook request: %w", urlguard.ScrubURLError(err))
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("discord webhook returned status %d", resp.StatusCode)
	}
	return nil
}

func discordEmbedPayload(title, description string, color int) map[string]any {
	return map[string]any{
		"embeds": []map[string]any{
			{
				"title":       title,
				"description": description,
				"color":       color,
				"timestamp":   time.Now().UTC().Format(time.RFC3339),
				"footer": map[string]string{
					"text": "Foundry REST API Relay",
				},
			},
		},
	}
}

type ClientConnectionInfo struct {
	ClientID       string
	WorldID        string
	WorldTitle     string
	SystemID       string
	FoundryVersion string
	IPAddress      string
	CustomName     string
}

type NotificationConfig struct {
	SMTPHost    string
	SMTPPort    int
	SMTPUser    string
	SMTPPass    string
	SMTPFrom    string
	FrontendURL string
}

// SendConnectionNotification blocks; call it in a goroutine.
func SendConnectionNotification(discordWebhookURL, notifyEmail string, smtpCfg *NotificationConfig, info ClientConnectionInfo) {
	if discordWebhookURL != "" {
		if err := sendDiscordNotification(discordWebhookURL, info, "connect"); err != nil {
			log.Warn().Err(err).Str("clientId", info.ClientID).Msg("Failed to send Discord connection notification")
		}
	}

	if notifyEmail != "" && smtpCfg != nil && smtpCfg.SMTPHost != "" {
		if err := sendEmailNotification(notifyEmail, smtpCfg, info, "connect"); err != nil {
			log.Warn().Err(err).Str("clientId", info.ClientID).Msg("Failed to send email connection notification")
		}
	}
}

// SendDisconnectNotification blocks; call it in a goroutine.
func SendDisconnectNotification(discordWebhookURL, notifyEmail string, smtpCfg *NotificationConfig, info ClientConnectionInfo) {
	if discordWebhookURL != "" {
		if err := sendDiscordNotification(discordWebhookURL, info, "disconnect"); err != nil {
			log.Warn().Err(err).Str("clientId", info.ClientID).Msg("Failed to send Discord disconnect notification")
		}
	}

	if notifyEmail != "" && smtpCfg != nil && smtpCfg.SMTPHost != "" {
		if err := sendEmailNotification(notifyEmail, smtpCfg, info, "disconnect"); err != nil {
			log.Warn().Err(err).Str("clientId", info.ClientID).Msg("Failed to send email disconnect notification")
		}
	}
}

func SendTestNotification(discordWebhookURL, notifyEmail string, smtpCfg *NotificationConfig) error {
	testInfo := ClientConnectionInfo{
		ClientID:   "test-connection",
		WorldTitle: "Test Notification",
		IPAddress:  "127.0.0.1",
	}

	if discordWebhookURL != "" {
		if err := sendDiscordNotification(discordWebhookURL, testInfo, "test"); err != nil {
			return fmt.Errorf("discord notification failed: %w", err)
		}
	}

	if notifyEmail != "" && smtpCfg != nil && smtpCfg.SMTPHost != "" {
		if err := sendEmailNotification(notifyEmail, smtpCfg, testInfo, "test"); err != nil {
			return fmt.Errorf("email notification failed: %w", err)
		}
	}

	return nil
}

func sendDiscordNotification(webhookURL string, info ClientConnectionInfo, eventType string) error {
	title := "New Foundry Client Connected"
	color := 3066993 // Green
	switch eventType {
	case "disconnect":
		title = "Foundry Client Disconnected"
		color = 15105570 // Orange
	case "test":
		title = "Test Notification"
		color = 3447003 // Blue
	}

	description := fmt.Sprintf("**Client ID:** `%s`", info.ClientID)

	if info.WorldTitle != "" {
		description += fmt.Sprintf("\n**World:** %s", info.WorldTitle)
	}
	if info.SystemID != "" {
		description += fmt.Sprintf("\n**System:** %s", info.SystemID)
	}
	if info.FoundryVersion != "" {
		description += fmt.Sprintf("\n**Foundry Version:** %s", info.FoundryVersion)
	}
	if info.IPAddress != "" {
		description += fmt.Sprintf("\n**IP Address:** %s", info.IPAddress)
	}
	if info.CustomName != "" {
		description += fmt.Sprintf("\n**Custom Name:** %s", info.CustomName)
	}

	return postDiscordWebhook(webhookURL, discordEmbedPayload(title, description, color))
}

func sendEmailNotification(to string, cfg *NotificationConfig, info ClientConnectionInfo, eventType string) error {
	subject := "Foundry REST API: New Client Connected"
	verb := "connected to"
	switch eventType {
	case "disconnect":
		subject = "Foundry REST API: Client Disconnected"
		verb = "disconnected from"
	case "test":
		subject = "Foundry REST API: Test Notification"
		verb = "test notification for"
	}

	worldInfo := info.ClientID
	if info.WorldTitle != "" {
		worldInfo = info.WorldTitle + " (" + info.ClientID + ")"
	}

	body := fmt.Sprintf(`A Foundry client has %s your relay.

Client: %s
IP Address: %s
Foundry Version: %s
System: %s
Time: %s

If this was not expected, log in to your dashboard to rotate the connection token.
%s
`, verb, worldInfo, info.IPAddress, info.FoundryVersion, info.SystemID,
		time.Now().UTC().Format(time.RFC3339), cfg.FrontendURL)

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		cfg.SMTPFrom, to, subject, body)

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	sender, auth := smtpSenderAndAuth(cfg)

	if err := smtp.SendMail(addr, auth, sender, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	return nil
}

// smtpSenderAndAuth gives the envelope sender and the SMTP login. SMTP_FROM
// can have a display name ("Relay <noreply@example.com>"), but MAIL FROM takes
// the address only. With no SMTP_USER there is no login: a server that offers
// no AUTH refuses a login attempt.
func smtpSenderAndAuth(cfg *NotificationConfig) (string, smtp.Auth) {
	var auth smtp.Auth
	if cfg.SMTPUser != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	}
	return extractEmailAddress(cfg.SMTPFrom), auth
}

func sendDiscordEmbed(webhookURL, title, description string, color int) error {
	return postDiscordWebhook(webhookURL, discordEmbedPayload(title, description, color))
}

func sendEmail(to, subject, body string, cfg *NotificationConfig) error {
	if cfg == nil || cfg.SMTPHost == "" {
		return fmt.Errorf("SMTP not configured")
	}

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		cfg.SMTPFrom, to, subject, body)

	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	sender, auth := smtpSenderAndAuth(cfg)

	if err := smtp.SendMail(addr, auth, sender, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	return nil
}
