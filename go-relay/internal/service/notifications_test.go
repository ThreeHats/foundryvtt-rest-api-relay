package service

import (
	"net"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

// closedLoopbackAddr returns a loopback address with no listener, thus a
// request to it fails in the transport with a *url.Error.
func closedLoopbackAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return addr
}

func TestDiscordWebhookErrorHoldsNoURL(t *testing.T) {
	SetNotificationURLAllowlist(urlguard.ParseAllowlist("127.0.0.1"))
	t.Cleanup(func() {
		SetNotificationURLAllowlist(urlguard.ParseAllowlistFor("", "webhook URL", "WEBHOOK_URL_ALLOWLIST"))
	})

	webhookURL := "http://" + closedLoopbackAddr(t) + "/api/webhooks/123/secret-token"
	err := postDiscordWebhook(webhookURL, discordEmbedPayload("t", "d", 0))
	if err == nil {
		t.Fatal("a request to a closed port succeeded")
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("the error holds the webhook URL: %v", err)
	}
}
