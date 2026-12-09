package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestDeliverDoesNotFollowARedirectThatDropsTheBody: for 301, 302 and 303 an
// HTTP client sends the next request as a GET with no body. The receiver would
// get no event, and a 200 answer to that GET would count as a delivery.
func TestDeliverDoesNotFollowARedirectThatDropsTheBody(t *testing.T) {
	fastBackoff(t)
	for _, status := range []int{http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther} {
		var targetHits, firstHits int32
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&targetHits, 1)
		}))
		first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&firstHits, 1)
			http.Redirect(w, r, target.URL, status)
		}))

		wh := &model.Webhook{ID: 1, UserID: 1, URL: first.URL, Secret: "s", Enabled: true}
		wh.SetEvents([]string{model.WebhookEventRoll})
		store := newFakeWebhookStore(wh)
		d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
		ctx, cancel := context.WithCancel(context.Background())
		d.Start(ctx)

		d.deliver(1, "foundry-a", "roll", []byte(`{"event":"roll"}`))
		cancel()
		first.Close()
		target.Close()

		if got := atomic.LoadInt32(&targetHits); got != 0 {
			t.Errorf("status %d: the redirect target got %d request(s), want 0", status, got)
		}
		if got := atomic.LoadInt32(&firstHits); got != 1 {
			t.Errorf("status %d: the endpoint got %d request(s), want 1 (a redirect is permanent)", status, got)
		}
		got, _ := store.FindByID(context.Background(), 1)
		if got.ConsecutiveFailures != 1 {
			t.Errorf("status %d: ConsecutiveFailures = %d, want 1", status, got.ConsecutiveFailures)
		}
		if !strings.Contains(got.LastError.String, "redirect") {
			t.Errorf("status %d: LastError = %q, want the redirect as the cause", status, got.LastError.String)
		}
	}
}

// TestDeliverFollowsARedirectThatKeepsTheBody: 307 and 308 keep the method and
// the body, thus the receiver behind them gets the signed event.
func TestDeliverFollowsARedirectThatKeepsTheBody(t *testing.T) {
	fastBackoff(t)
	body := []byte(`{"event":"roll"}`)
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		var mu sync.Mutex
		var method, gotBody, signature, id string
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			mu.Lock()
			method, gotBody, signature, id = r.Method, string(raw), r.Header.Get("X-Webhook-Signature"), r.Header.Get("X-Webhook-Id")
			mu.Unlock()
		}))
		first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL, status)
		}))

		wh := &model.Webhook{ID: 1, UserID: 1, URL: first.URL, Secret: "s", Enabled: true}
		wh.SetEvents([]string{model.WebhookEventRoll})
		store := newFakeWebhookStore(wh)
		d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
		ctx, cancel := context.WithCancel(context.Background())
		d.Start(ctx)

		d.deliver(1, "foundry-a", "roll", body)
		cancel()
		first.Close()
		target.Close()

		mu.Lock()
		if method != http.MethodPost || gotBody != string(body) || signature != SignWebhookDelivery("s", id, body) {
			t.Errorf("status %d: the target got method=%q body=%q signature=%q", status, method, gotBody, signature)
		}
		mu.Unlock()
		if got, _ := store.FindByID(context.Background(), 1); got.ConsecutiveFailures != 0 {
			t.Errorf("status %d: ConsecutiveFailures = %d, want 0", status, got.ConsecutiveFailures)
		}
	}
}
