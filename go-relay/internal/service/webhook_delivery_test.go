package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
)

// fakeWebhookStore is an in-memory model.WebhookStore for dispatcher tests.
type fakeWebhookStore struct {
	mu       sync.Mutex
	webhooks map[int64]*model.Webhook
}

func newFakeWebhookStore(whs ...*model.Webhook) *fakeWebhookStore {
	s := &fakeWebhookStore{webhooks: map[int64]*model.Webhook{}}
	for _, wh := range whs {
		s.webhooks[wh.ID] = wh
	}
	return s
}

func (s *fakeWebhookStore) Create(_ context.Context, wh *model.Webhook) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.webhooks[wh.ID] = wh
	return nil
}

func (s *fakeWebhookStore) FindByID(_ context.Context, id int64) (*model.Webhook, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	wh, ok := s.webhooks[id]
	if !ok {
		return nil, nil
	}
	cp := *wh
	return &cp, nil
}

func (s *fakeWebhookStore) FindAllByUser(_ context.Context, userID int64) ([]*model.Webhook, error) {
	return s.filter(func(wh *model.Webhook) bool { return wh.UserID == userID }), nil
}

func (s *fakeWebhookStore) FindEnabledByUser(_ context.Context, userID int64) ([]*model.Webhook, error) {
	return s.filter(func(wh *model.Webhook) bool { return wh.UserID == userID && wh.Enabled }), nil
}

func (s *fakeWebhookStore) FindAllEnabled(_ context.Context) ([]*model.Webhook, error) {
	return s.filter(func(wh *model.Webhook) bool { return wh.Enabled }), nil
}

func (s *fakeWebhookStore) filter(keep func(*model.Webhook) bool) []*model.Webhook {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []*model.Webhook
	for _, wh := range s.webhooks {
		if keep(wh) {
			cp := *wh
			out = append(out, &cp)
		}
	}
	return out
}

func (s *fakeWebhookStore) UpdateFields(_ context.Context, id int64, f model.WebhookFields) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	wh, ok := s.webhooks[id]
	if !ok {
		return nil
	}
	if f.URL != nil {
		wh.URL = *f.URL
	}
	if f.Events != nil {
		wh.Events = *f.Events
	}
	if f.Label != nil {
		wh.Label = *f.Label
	}
	if f.Enabled != nil {
		wh.Enabled = *f.Enabled
	}
	if f.ResetFailures {
		wh.ConsecutiveFailures = 0
		wh.LastError = sql.NullString{}
	}
	return nil
}

func (s *fakeWebhookStore) Delete(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.webhooks, id)
	return nil
}

func (s *fakeWebhookStore) DeleteByApiKey(_ context.Context, apiKeyID int64) (int64, error) {
	return s.deleteWhere(func(wh *model.Webhook) bool {
		return wh.ApiKeyID.Valid && wh.ApiKeyID.Int64 == apiKeyID
	}), nil
}

func (s *fakeWebhookStore) DeleteKeyBoundByUser(_ context.Context, userID int64) (int64, error) {
	return s.deleteWhere(func(wh *model.Webhook) bool {
		return wh.UserID == userID && wh.ApiKeyID.Valid
	}), nil
}

func (s *fakeWebhookStore) DeleteAllByUser(_ context.Context, userID int64) (int64, error) {
	return s.deleteWhere(func(wh *model.Webhook) bool { return wh.UserID == userID }), nil
}

func (s *fakeWebhookStore) deleteWhere(match func(*model.Webhook) bool) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var n int64
	for id, wh := range s.webhooks {
		if match(wh) {
			delete(s.webhooks, id)
			n++
		}
	}
	return n
}

// fakeKeyStore is a minimal model.ApiKeyStore for the key-liveness gate.
// Only FindByID is implemented; the embedded nil interface panics on any
// other call, which would flag an unexpected store access in tests.
type fakeKeyStore struct {
	model.ApiKeyStore
	mu   sync.Mutex
	keys map[int64]*model.ApiKey
}

func newFakeKeyStore(keys ...*model.ApiKey) *fakeKeyStore {
	s := &fakeKeyStore{keys: map[int64]*model.ApiKey{}}
	for _, k := range keys {
		s.keys[k.ID] = k
	}
	return s
}

func (s *fakeKeyStore) FindByID(_ context.Context, id int64) (*model.ApiKey, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k, ok := s.keys[id]
	if !ok {
		return nil, nil
	}
	cp := *k
	return &cp, nil
}

func (s *fakeWebhookStore) RecordSuccess(_ context.Context, id int64, status int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if wh, ok := s.webhooks[id]; ok {
		wh.ConsecutiveFailures = 0
		wh.LastStatus.Int64 = int64(status)
		wh.LastStatus.Valid = true
		wh.LastError.Valid = false
	}
	return nil
}

func (s *fakeWebhookStore) RecordFailure(_ context.Context, id int64, status int, errMsg string, disableAfter int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	wh, ok := s.webhooks[id]
	if !ok {
		return false, nil
	}
	wh.ConsecutiveFailures++
	wh.LastError.String = errMsg
	wh.LastError.Valid = true
	if wh.Enabled && wh.ConsecutiveFailures >= disableAfter {
		wh.Enabled = false
		return true, nil
	}
	return false, nil
}

// allowLoopback permits the httptest server address through urlguard.
func allowLoopback() urlguard.Allowlist {
	return urlguard.ParseAllowlist("127.0.0.1,::1,localhost")
}

// testEncryptionKey is a fixed 32-byte hex key for secret round-trips.
const testEncryptionKey = "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"

// fastBackoff shrinks the retry ladder for the duration of one test.
func fastBackoff(t *testing.T) {
	t.Helper()
	fast := func(int) time.Duration { return time.Millisecond }
	webhookBackoffOverride.Store(&fast)
	t.Cleanup(func() { webhookBackoffOverride.Store(nil) })
}

// TestDispatcherDeliversSignedEvent runs a full async delivery: publish →
// worker → signed POST → success bookkeeping.
func TestDispatcherDeliversSignedEvent(t *testing.T) {
	type received struct {
		body      []byte
		signature string
		id        string
		event     string
		contentTy string
	}
	recCh := make(chan received, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf, _ := io.ReadAll(r.Body)
		recCh <- received{
			body:      buf,
			signature: r.Header.Get("X-Webhook-Signature"),
			id:        r.Header.Get("X-Webhook-Id"),
			event:     r.Header.Get("X-Webhook-Event"),
			contentTy: r.Header.Get("Content-Type"),
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// The stored secret is AES-256-GCM ciphertext; the dispatcher must
	// decrypt it and sign with the plaintext.
	enc, err := Encrypt("hush", testEncryptionKey)
	if err != nil {
		t.Fatalf("encrypt test secret: %v", err)
	}
	wh := &model.Webhook{
		ID:        1,
		UserID:    42,
		URL:       srv.URL,
		Secret:    enc.Ciphertext,
		SecretIv:  enc.IV,
		SecretTag: enc.AuthTag,
		Enabled:   true,
	}
	wh.SetEvents([]string{model.WebhookEventRoll, model.WebhookEventConnect})
	store := newFakeWebhookStore(wh)

	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), testEncryptionKey)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	d.PublishForUser(42, "foundry-test", model.WebhookEventRoll, map[string]any{"rollTotal": 17})

	select {
	case rec := <-recCh:
		if rec.event != "roll" {
			t.Errorf("X-Webhook-Event = %q, want roll", rec.event)
		}
		if rec.contentTy != "application/json" {
			t.Errorf("Content-Type = %q", rec.contentTy)
		}
		if want := SignWebhookDelivery("hush", rec.id, rec.body); rec.signature != want {
			t.Errorf("signature mismatch: got %q want %q", rec.signature, want)
		}
		var payload map[string]any
		if err := json.Unmarshal(rec.body, &payload); err != nil {
			t.Fatalf("body is not JSON: %v", err)
		}
		if payload["event"] != "roll" || payload["clientId"] != "foundry-test" {
			t.Errorf("payload = %v", payload)
		}
		if _, ok := payload["timestamp"].(string); !ok {
			t.Errorf("payload missing timestamp: %v", payload)
		}
		data, _ := payload["data"].(map[string]any)
		if data["rollTotal"] != float64(17) {
			t.Errorf("payload data = %v", data)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("webhook delivery not received within 5s")
	}

	// Success bookkeeping resets the failure counter.
	deadline := time.Now().Add(2 * time.Second)
	for {
		got, _ := store.FindByID(context.Background(), 1)
		if got.LastStatus.Valid && got.LastStatus.Int64 == 200 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("success not recorded: %+v", got)
		}
		time.Sleep(20 * time.Millisecond)
	}

	// Events the webhook did not subscribe to are not delivered.
	d.PublishForUser(42, "foundry-test", model.WebhookEventChat, map[string]any{"content": "hi"})
	select {
	case rec := <-recCh:
		t.Fatalf("unexpected delivery for unsubscribed event: %s", rec.event)
	case <-time.After(300 * time.Millisecond):
	}
}

// TestAttemptDeliveryFailures covers non-2xx responses and SSRF re-checks at
// dispatch time.
func TestAttemptDeliveryFailures(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	d := NewWebhookDispatcher(newFakeWebhookStore(), nil, nil, allowLoopback(), "")
	wh := &model.Webhook{URL: srv.URL, Secret: "s"}

	status, err := d.attemptDelivery(context.Background(), wh, "s", "id-1", "roll", []byte(`{}`))
	if err == nil || status != http.StatusInternalServerError {
		t.Errorf("expected 500 failure, got status=%d err=%v", status, err)
	}

	// With no allowlist, the loopback destination is refused at dispatch time
	// even though the webhook row already exists (post-registration DNS/target
	// changes must not reach private ranges).
	dGuard := NewWebhookDispatcher(newFakeWebhookStore(), nil, nil, urlguard.ParseAllowlist(""), "")
	_, err = dGuard.attemptDelivery(context.Background(), wh, "s", "id-1", "roll", []byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "url blocked") {
		t.Errorf("expected urlguard block, got %v", err)
	}
	if _, err := url.Parse(wh.URL); err != nil {
		t.Fatalf("test URL invalid: %v", err)
	}
}

// TestWebhookRedirectToDeniedTargetFailsClosed proves a registered endpoint
// that passes the registration-time check cannot bounce the delivery into a
// denied address via an HTTP redirect: the hop is rejected and the internal
// target never receives a connection.
func TestWebhookRedirectToDeniedTargetFailsClosed(t *testing.T) {
	var internalHits int32
	internal := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&internalHits, 1)
	}))
	defer internal.Close()

	public := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// internal.URL is a loopback IP literal that stands in for
		// 169.254.169.254 / *.internal in this test.
		// 307: the dispatcher follows only a redirect that keeps the POST.
		http.Redirect(w, r, internal.URL, http.StatusTemporaryRedirect)
	}))
	defer public.Close()

	// The allowlist admits the registered endpoint by NAME only; the redirect
	// target is a loopback IP literal, which stays denied.
	d := NewWebhookDispatcher(newFakeWebhookStore(), nil, nil, urlguard.ParseAllowlist("localhost"), "")
	wh := &model.Webhook{
		URL:    strings.Replace(public.URL, "127.0.0.1", "localhost", 1),
		Secret: "s",
	}

	_, err := d.attemptDelivery(context.Background(), wh, "s", "id-1", "roll", []byte(`{}`))
	if err == nil || !strings.Contains(err.Error(), "redirect blocked") {
		t.Fatalf("expected redirect to be blocked, got %v", err)
	}
	if got := atomic.LoadInt32(&internalHits); got != 0 {
		t.Fatalf("internal endpoint received %d request(s); redirect must never connect", got)
	}
}

// TestWebhookDialRefusesDeniedAddress exercises the transport-level pin
// directly: even if a URL slipped past every earlier validation, the dialer
// itself refuses to open a socket to a denied address.
func TestWebhookDialRefusesDeniedAddress(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
	}))
	defer srv.Close()

	d := NewWebhookDispatcher(newFakeWebhookStore(), nil, nil, urlguard.ParseAllowlist(""), "")
	resp, err := d.client.Get(srv.URL) // bypasses attemptDelivery's Validate on purpose
	if err == nil {
		resp.Body.Close()
		t.Fatal("dial to a loopback address succeeded; the dialer must fail closed")
	}
	if !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("unexpected dial error: %v", err)
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("denied address received %d request(s)", got)
	}
}

func TestRetryableStatus(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 410, 422} {
		if retryableStatus(status) {
			t.Errorf("status %d must be a permanent failure", status)
		}
	}
	for _, status := range []int{0, 408, 429, 500, 502, 503} {
		if !retryableStatus(status) {
			t.Errorf("status %d must be retryable", status)
		}
	}
}

// TestDeliver4xxNoRetry proves a permanent endpoint rejection is not
// retried: one attempt, one recorded failure, no retry ladder.
func TestDeliver4xxNoRetry(t *testing.T) {
	fastBackoff(t)
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	wh := &model.Webhook{ID: 1, UserID: 1, URL: srv.URL, Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	store := newFakeWebhookStore(wh)
	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	d.deliver(1, "foundry-a", "roll", []byte(`{}`))

	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("404 delivery attempted %d times, want 1 (no retries)", got)
	}
	got, _ := store.FindByID(context.Background(), 1)
	if got.ConsecutiveFailures != 1 {
		t.Errorf("ConsecutiveFailures = %d, want 1 (4xx still counts toward auto-disable)", got.ConsecutiveFailures)
	}
	if !got.LastError.Valid || got.LastError.String == "" {
		t.Errorf("LastError not recorded: %+v", got)
	}
}

// TestDeliverRetriesRetryableStatuses proves 5xx and 429 responses burn the
// full retry ladder (4 attempts) before ONE failure is recorded.
func TestDeliverRetriesRetryableStatuses(t *testing.T) {
	fastBackoff(t)
	for _, status := range []int{http.StatusInternalServerError, http.StatusTooManyRequests} {
		var hits int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt32(&hits, 1)
			w.WriteHeader(status)
		}))

		wh := &model.Webhook{ID: 1, UserID: 1, URL: srv.URL, Secret: "s", Enabled: true}
		wh.SetEvents([]string{model.WebhookEventRoll})
		store := newFakeWebhookStore(wh)
		d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
		ctx, cancel := context.WithCancel(context.Background())
		d.Start(ctx)

		d.deliver(1, "foundry-a", "roll", []byte(`{}`))

		if got := atomic.LoadInt32(&hits); got != 4 {
			t.Errorf("status %d: attempted %d times, want 4", status, got)
		}
		got, _ := store.FindByID(context.Background(), 1)
		if got.ConsecutiveFailures != 1 {
			t.Errorf("status %d: ConsecutiveFailures = %d, want 1", status, got.ConsecutiveFailures)
		}
		cancel()
		srv.Close()
	}
}

// TestDeliverStopsForRevokedKey proves the delivery-time liveness gate: a
// webhook whose creating key is disabled or deleted makes no HTTP attempt,
// while a webhook with a live key still delivers.
func TestDeliverStopsForRevokedKey(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	newWebhook := func(id, keyID int64) *model.Webhook {
		wh := &model.Webhook{
			ID: id, UserID: 1, URL: srv.URL, Secret: "s", Enabled: true,
			ApiKeyID: sql.NullInt64{Int64: keyID, Valid: true},
		}
		wh.SetEvents([]string{model.WebhookEventRoll})
		return wh
	}
	store := newFakeWebhookStore(newWebhook(1, 10), newWebhook(2, 11), newWebhook(3, 12))
	keys := newFakeKeyStore(
		&model.ApiKey{ID: 10, Enabled: true, Scopes: model.ScopeEventsSubscribe},
		&model.ApiKey{ID: 11, Enabled: false, Scopes: model.ScopeEventsSubscribe}, // disabled
		// Key 12 does not exist (deleted).
	)
	d := NewWebhookDispatcher(store, nil, keys, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	d.deliver(2, "foundry-a", "roll", []byte(`{}`))
	d.deliver(3, "foundry-a", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Errorf("revoked/deleted key still delivered %d time(s)", got)
	}

	d.deliver(1, "foundry-a", "roll", []byte(`{}`))
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Errorf("live key delivered %d time(s), want 1", got)
	}
}

// TestClientBindingFilter proves a webhook created by a client-scoped key
// only receives events from clients inside that binding.
func TestClientBindingFilter(t *testing.T) {
	recCh := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		clientID, _ := payload["clientId"].(string)
		recCh <- clientID
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wh := &model.Webhook{ID: 1, UserID: 42, URL: srv.URL, Secret: "s", Enabled: true}
	wh.SetEvents([]string{model.WebhookEventRoll})
	wh.SetScopedClientIDs([]string{"foundry-a"})
	store := newFakeWebhookStore(wh)
	d := NewWebhookDispatcher(store, nil, nil, allowLoopback(), "")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.Start(ctx)

	// Outside the binding: no delivery.
	d.PublishForUser(42, "foundry-b", model.WebhookEventRoll, map[string]any{"n": 1})
	select {
	case got := <-recCh:
		t.Fatalf("event from unbound client %q was delivered", got)
	case <-time.After(300 * time.Millisecond):
	}

	// Inside the binding: delivered.
	d.PublishForUser(42, "foundry-a", model.WebhookEventRoll, map[string]any{"n": 2})
	select {
	case got := <-recCh:
		if got != "foundry-a" {
			t.Errorf("delivered clientId = %q, want foundry-a", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("event from bound client not delivered within 5s")
	}
}

// TestWebhookSigningSecret covers the encrypted round-trip and the legacy
// plaintext fallback.
func TestWebhookSigningSecret(t *testing.T) {
	enc, err := Encrypt("whsec_roundtrip", testEncryptionKey)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	wh := &model.Webhook{Secret: enc.Ciphertext, SecretIv: enc.IV, SecretTag: enc.AuthTag}
	got, err := WebhookSigningSecret(wh, testEncryptionKey)
	if err != nil || got != "whsec_roundtrip" {
		t.Errorf("round-trip = %q, %v", got, err)
	}

	// Legacy row from before the encryption migration: plaintext, no IV.
	legacy := &model.Webhook{Secret: "legacy-plaintext"}
	got, err = WebhookSigningSecret(legacy, testEncryptionKey)
	if err != nil || got != "legacy-plaintext" {
		t.Errorf("legacy = %q, %v", got, err)
	}

	// A wrong key must fail, not return garbage.
	wrongKey := "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff"
	if _, err := WebhookSigningSecret(wh, wrongKey); err == nil {
		t.Error("decryption with the wrong key must fail")
	}
}
