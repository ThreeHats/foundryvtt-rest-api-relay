package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestDeliverCountsNoFailureWhenTheRelayStops: the relay stops during the last
// attempt. The run did not complete, thus the endpoint must not get a failure
// toward its auto-disable.
func TestDeliverCountsNoFailureWhenTheRelayStops(t *testing.T) {
	fastBackoff(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1+webhookMaxRetries {
			cancel()
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	wh := &model.Webhook{ID: 1, UserID: 1, URL: srv.URL, Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	store := newFakeWebhookStore(wh)
	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
	d.Start(ctx)

	d.deliver(1, "foundry-a", "roll", []byte(`{}`))

	got, _ := store.FindByID(context.Background(), 1)
	if got.ConsecutiveFailures != 0 || got.LastError.Valid {
		t.Errorf("the stop of the relay counted as a failure of the endpoint: failures=%d lastError=%q",
			got.ConsecutiveFailures, got.LastError.String)
	}
}

// TestTruncateErrorKeepsValidUTF8: a cut in the middle of a character gives a
// string that Postgres refuses, and the failure is then not recorded.
func TestTruncateErrorKeepsValidUTF8(t *testing.T) {
	long := strings.Repeat("a", 499) + strings.Repeat("é", 10)
	got := truncateError(long)
	if !utf8.ValidString(got) {
		t.Errorf("the cut text is not valid UTF-8: %q", got[490:])
	}
	if len(got) > 500 {
		t.Errorf("len = %d, want 500 at most", len(got))
	}
	if short := "endpoint returned status 500"; truncateError(short) != short {
		t.Errorf("a short text changed: %q", truncateError(short))
	}
}
