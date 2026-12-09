package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestDeliveryIDStaysTheSameOnARetry: the receiver drops the repeat of a retry
// by X-Webhook-Id. Thus each attempt of one delivery has the same ID, a second
// delivery has a different one, and the signature covers the ID.
func TestDeliveryIDStaysTheSameOnARetry(t *testing.T) {
	fastBackoff(t)
	type attempt struct{ id, signature, body string }
	var mu sync.Mutex
	var attempts []attempt
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		attempts = append(attempts, attempt{r.Header.Get("X-Webhook-Id"), r.Header.Get("X-Webhook-Signature"), string(raw)})
		n := len(attempts)
		mu.Unlock()
		// The first attempt of the first delivery fails, thus the relay retries.
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	wh := &model.Webhook{ID: 1, UserID: 1, URL: srv.URL, Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	d := NewWebhookDispatcher(newFakeWebhookStore(wh), nil, nil, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	body := []byte(`{"event":"roll"}`)
	d.deliver(1, "foundry-a", "roll", body)
	d.deliver(1, "foundry-a", "roll", body)

	mu.Lock()
	defer mu.Unlock()
	if len(attempts) != 3 {
		t.Fatalf("the endpoint got %d attempts, want 3", len(attempts))
	}
	first, retry, second := attempts[0], attempts[1], attempts[2]
	if first.id == "" {
		t.Fatal("the first attempt has no X-Webhook-Id")
	}
	if retry.id != first.id {
		t.Errorf("the retry has the ID %q, want the ID of the first attempt %q", retry.id, first.id)
	}
	if second.id == "" || second.id == first.id {
		t.Errorf("the second delivery has the ID %q, want a new ID (the first was %q)", second.id, first.id)
	}
	for i, a := range attempts {
		if want := SignWebhookDelivery("s", a.id, []byte(a.body)); a.signature != want {
			t.Errorf("attempt %d: signature = %q, want %q", i+1, a.signature, want)
		}
	}
	// A signature of one delivery must not verify with the ID of a different one.
	if first.signature == SignWebhookDelivery("s", second.id, body) {
		t.Error("the signature does not change with the delivery ID")
	}
}
