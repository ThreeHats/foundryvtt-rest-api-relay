package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestDeliveryFailureDoesNotKeepTheDestinationURL: the path of a destination
// URL can hold a token, thus the stored error and the log line must not have
// it.
func TestDeliveryFailureDoesNotKeepTheDestinationURL(t *testing.T) {
	fastBackoff(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL + "/api/webhooks/123/SECRET-TOKEN"
	srv.Close() // each attempt now fails in the transport

	wh := &model.Webhook{ID: 1, UserID: 1, URL: url, Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	store := newFakeWebhookStore(wh)
	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	d.deliver(1, "foundry-a", "roll", []byte(`{}`))

	got, _ := store.FindByID(context.Background(), 1)
	if !got.LastError.Valid || got.LastError.String == "" {
		t.Fatalf("no error recorded: %+v", got)
	}
	if strings.Contains(got.LastError.String, "SECRET-TOKEN") || strings.Contains(got.LastError.String, "/api/webhooks") {
		t.Errorf("LastError holds the destination URL: %q", got.LastError.String)
	}
}
