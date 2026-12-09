package alerts

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

func TestAlertDiscordErrorHoldsNoURL(t *testing.T) {
	SetURLAllowlist(urlguard.ParseAllowlist("127.0.0.1"))
	t.Cleanup(func() {
		SetURLAllowlist(urlguard.ParseAllowlistFor("", "webhook URL", "WEBHOOK_URL_ALLOWLIST"))
	})

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()

	webhookURL := "http://" + addr + "/api/webhooks/123/secret-token"
	err = sendDiscord(webhookURL, Event{Type: "test", Severity: "warning", Timestamp: time.Now()})
	if err == nil {
		t.Fatal("a request to a closed port succeeded")
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("the error holds the webhook URL: %v", err)
	}
}
