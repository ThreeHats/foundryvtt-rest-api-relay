package service

// WebhookDispatcher matches account events against the registered webhooks and
// delivers signed POST callbacks asynchronously; Publish never blocks the event
// source. An event reaches a webhook only from a client inside the CURRENT
// binding of the creating key, so revoking, narrowing or de-scoping that key
// stops delivery. A webhook disables itself after WebhookDisableAfterFailures
// consecutive failures.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

const (
	webhookQueueSize    = 1024 // pending-event queue. The dispatcher drops an extra event and never blocks
	webhookEventWorkers = 2    // goroutines resolving events to deliveries
	// A retrying delivery holds a slot for about a minute: 4 attempts of up to 7s
	// plus 31s of backoff.
	webhookMaxConcurrentDeliveries = 32
	webhookAttemptTimeout          = 5 * time.Second // per-request HTTP timeout
	webhookMaxRetries              = 3               // retries after the initial attempt
	// Bounds how long a revoked or narrowed key can keep delivering.
	keyAuthorityTTL = 60 * time.Second
	hashUserTTL     = 60 * time.Second
	// Short, so a hash that is not on record yet resolves soon after it is.
	hashMissTTL = 10 * time.Second
	// The interval between two sweeps of the expired cache entries.
	webhookCacheSweepInterval = 5 * time.Minute
	// Consecutive-failure threshold for auto-disable. A full retry run counts as
	// one failure; any success resets the count.
	WebhookDisableAfterFailures = 10
)

type webhookEvent struct {
	userID     int64 // it is 0 when the code holds the account hash only
	apiKeyHash string
	clientID   string
	event      string
	data       map[string]any
	occurredAt time.Time
}

type WebhookDispatcher struct {
	store         model.WebhookStore
	users         model.UserStore
	keys          model.ApiKeyStore
	allowlist     urlguard.Allowlist
	encryptionKey string // CREDENTIALS_ENCRYPTION_KEY. It decrypts the stored secrets
	client        *http.Client

	queue      chan webhookEvent
	deliverSem chan struct{}
	wg         sync.WaitGroup
	ctx        context.Context

	// userID -> module event channels its enabled webhooks need.
	needsMu sync.RWMutex
	needs   map[int64]map[string]bool
	// needsLoaded is false until the first full load succeeds. Until then the
	// cache is incomplete, thus every needs check answers "yes".
	needsLoaded bool
	// refreshedDuringLoad lists the users that RefreshUser wrote while a full
	// load ran. The full load keeps their entries: its snapshot can be older.
	// It is nil while no full load runs.
	refreshedDuringLoad map[int64]bool
	// refreshLocks puts the RefreshUser calls of one account in sequence. Take
	// the lock of the account before needsMu.
	refreshLocks accountLocks

	hashMu    sync.Mutex
	hashUsers map[string]hashCacheEntry

	// apiKeyID -> current authority, so the per-delivery gate skips the DB.
	keyMu   sync.Mutex
	keyAuth map[int64]keyAuthorityEntry

	dropMu       sync.Mutex
	droppedSince int
	lastDropLog  time.Time

	// Runs in a fresh goroutine when a user's channel needs change, so the server
	// can resync that user's connected modules.
	OnNeedsChanged func(userID int64)

	// Runs in a fresh goroutine when a full load succeeds after a failed one.
	// Modules that connected before it got every channel, thus the server must
	// resync them.
	OnNeedsLoaded func()
}

type hashCacheEntry struct {
	userID    int64
	expiresAt time.Time
}

// keyAuthorityEntry is the cached delivery authority of one creating key, read
// at delivery time so a narrowed or de-scoped key stops delivering.
type keyAuthorityEntry struct {
	// Exists, enabled, unexpired, and still holds events:subscribe.
	live bool
	// The key's current client binding. Empty means every client on the account.
	clientIDs []string
	expiresAt time.Time
}

// accountLocks holds one lock for each account. An entry stays only while a
// caller holds its lock or waits for it, thus the map does not grow with the
// number of accounts.
type accountLocks struct {
	mu    sync.Mutex
	locks map[int64]*accountLock
}

type accountLock struct {
	mu sync.Mutex
	// users counts the callers that hold the lock or wait for it.
	users int
}

// lock takes the lock of one account. Call the result to release it.
func (a *accountLocks) lock(id int64) (unlock func()) {
	a.mu.Lock()
	if a.locks == nil {
		a.locks = make(map[int64]*accountLock)
	}
	l := a.locks[id]
	if l == nil {
		l = &accountLock{}
		a.locks[id] = l
	}
	l.users++
	a.mu.Unlock()

	l.mu.Lock()
	return func() {
		l.mu.Unlock()
		a.mu.Lock()
		l.users--
		if l.users == 0 {
			delete(a.locks, id)
		}
		a.mu.Unlock()
	}
}

func (a *accountLocks) size() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.locks)
}

// needsRefreshReadTimeout limits the database read of one RefreshUser call.
// The call holds the lock of its account for the read, and a request context
// has no deadline, thus without this limit one slow read holds the lock, and
// each later webhook change of the account, with no limit. Tests replace it.
var needsRefreshReadTimeout = 5 * time.Second

// NewWebhookDispatcher builds a dispatcher. Call Start before you publish.
func NewWebhookDispatcher(store model.WebhookStore, users model.UserStore, keys model.ApiKeyStore, allowlist urlguard.Allowlist, encryptionKey string) *WebhookDispatcher {
	return &WebhookDispatcher{
		store:         store,
		users:         users,
		keys:          keys,
		allowlist:     allowlist,
		encryptionKey: encryptionKey,
		client:        newWebhookHTTPClient(allowlist),
		queue:         make(chan webhookEvent, webhookQueueSize),
		deliverSem:    make(chan struct{}, webhookMaxConcurrentDeliveries),
		needs:         make(map[int64]map[string]bool),
		hashUsers:     make(map[string]hashCacheEntry),
		keyAuth:       make(map[int64]keyAuthorityEntry),
	}
}

// newWebhookHTTPClient gives the client for the deliveries. The safe client
// pins DNS and checks each redirect hop, so a destination that passed
// registration cannot bounce the POST into private address space. This client
// also follows only a 307 or 308 redirect. For each other redirect status an
// HTTP client sends the next request as a GET with no body, thus the receiver
// would get no event. The delivery then ends with the redirect response, which
// is a failure.
func newWebhookHTTPClient(allowlist urlguard.Allowlist) *http.Client {
	client := urlguard.NewSafeHTTPClient(allowlist, webhookAttemptTimeout)
	checkHop := client.CheckRedirect
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.Response != nil {
			switch req.Response.StatusCode {
			case http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
			default:
				return http.ErrUseLastResponse
			}
		}
		return checkHop(req, via)
	}
	return client
}

// Start launches the workers and warms the channel-needs cache. Workers exit
// when ctx, the application shutdown context, is cancelled. If the first load
// fails, a goroutine retries it until it succeeds or ctx ends.
func (d *WebhookDispatcher) Start(ctx context.Context) {
	d.ctx = ctx
	if !d.loadAllNeeds(ctx) {
		d.wg.Add(1)
		go d.retryLoadAllNeeds(ctx)
	}
	for i := 0; i < webhookEventWorkers; i++ {
		d.wg.Add(1)
		go d.eventWorker()
	}
	d.wg.Add(1)
	go d.sweepLoop()
}

func (d *WebhookDispatcher) sweepLoop() {
	defer d.wg.Done()
	ticker := time.NewTicker(webhookCacheSweepInterval)
	defer ticker.Stop()
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			d.sweepCaches(time.Now())
		}
	}
}

// sweepCaches removes the expired entries of the hash and key caches. A lookup
// skips an expired entry, but without the sweep it stays in the map.
func (d *WebhookDispatcher) sweepCaches(now time.Time) {
	d.hashMu.Lock()
	for h, e := range d.hashUsers {
		if !now.Before(e.expiresAt) {
			delete(d.hashUsers, h)
		}
	}
	d.hashMu.Unlock()

	d.keyMu.Lock()
	for id, e := range d.keyAuth {
		if !now.Before(e.expiresAt) {
			delete(d.keyAuth, id)
		}
	}
	d.keyMu.Unlock()
}

// Wait blocks until every worker exits. In-flight deliveries are dropped.
func (d *WebhookDispatcher) Wait() {
	d.wg.Wait()
}

// Publish enqueues an event by apiKeyHash. Non-blocking.
func (d *WebhookDispatcher) Publish(clientID, apiKeyHash, event string, data map[string]any) {
	if apiKeyHash == "" {
		return
	}
	d.enqueue(webhookEvent{apiKeyHash: apiKeyHash, clientID: clientID, event: event, data: data, occurredAt: time.Now()})
}

func (d *WebhookDispatcher) PublishForUser(userID int64, clientID, event string, data map[string]any) {
	if userID == 0 {
		return
	}
	d.enqueue(webhookEvent{userID: userID, clientID: clientID, event: event, data: data, occurredAt: time.Now()})
}

func (d *WebhookDispatcher) enqueue(ev webhookEvent) {
	// Drop an event nobody subscribed to before paying for hash resolution.
	if ev.userID != 0 && !d.userSubscribesToEvent(ev.userID, ev.event) {
		return
	}
	select {
	case d.queue <- ev:
	default:
		d.noteDroppedEvent(ev)
	}
}

// noteDroppedEvent logs at most once per 10s: an overloaded queue would
// otherwise emit a line per dropped event.
func (d *WebhookDispatcher) noteDroppedEvent(ev webhookEvent) {
	d.dropMu.Lock()
	d.droppedSince++
	dropped := d.droppedSince
	shouldLog := time.Since(d.lastDropLog) >= 10*time.Second
	if shouldLog {
		d.lastDropLog = time.Now()
		d.droppedSince = 0
	}
	d.dropMu.Unlock()
	if shouldLog {
		log.Warn().Int("dropped", dropped).Str("event", ev.event).Str("clientId", ev.clientID).
			Msg("Webhook queue full; dropping events")
	}
}

// userSubscribesToEvent answers "yes" before the first full load. The event
// then goes to processEvent, which reads the user's webhooks from the database
// and matches each one. Thus no event is dropped while the cache is empty.
func (d *WebhookDispatcher) userSubscribesToEvent(userID int64, event string) bool {
	d.needsMu.RLock()
	defer d.needsMu.RUnlock()
	if !d.needsLoaded {
		return true
	}
	set, ok := d.needs[userID]
	if !ok {
		return false
	}
	return set["event:"+event]
}

func (d *WebhookDispatcher) eventWorker() {
	defer d.wg.Done()
	for {
		select {
		case <-d.ctx.Done():
			return
		case ev := <-d.queue:
			d.processEvent(ev)
		}
	}
}

func (d *WebhookDispatcher) processEvent(ev webhookEvent) {
	ctx, cancel := context.WithTimeout(d.ctx, 10*time.Second)
	defer cancel()

	userID := ev.userID
	if userID == 0 {
		userID = d.resolveUserID(ctx, ev.apiKeyHash)
		if userID == 0 || !d.userSubscribesToEvent(userID, ev.event) {
			return
		}
	}

	webhooks, err := d.store.FindEnabledByUser(ctx, userID)
	if err != nil {
		log.Warn().Err(err).Int64("userId", userID).Msg("Webhook lookup failed")
		return
	}

	var body []byte
	for _, wh := range webhooks {
		if !wh.MatchesEvent(ev.event) {
			continue
		}
		if !wh.MatchesClient(ev.clientID) {
			continue
		}
		if body == nil {
			body, err = json.Marshal(map[string]any{
				"event":     ev.event,
				"timestamp": ev.occurredAt.UTC().Format(time.RFC3339),
				"clientId":  ev.clientID,
				"data":      ev.data,
			})
			if err != nil {
				log.Warn().Err(err).Str("event", ev.event).Msg("Webhook payload marshal failed")
				return
			}
		}
		wh := wh
		select {
		case d.deliverSem <- struct{}{}:
		case <-d.ctx.Done():
			return
		}
		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			defer func() { <-d.deliverSem }()
			d.deliver(wh.ID, ev.clientID, ev.event, body)
		}()
	}
}

func (d *WebhookDispatcher) resolveUserID(ctx context.Context, apiKeyHash string) int64 {
	d.hashMu.Lock()
	if e, ok := d.hashUsers[apiKeyHash]; ok && time.Now().Before(e.expiresAt) {
		d.hashMu.Unlock()
		return e.userID
	}
	d.hashMu.Unlock()

	user, err := d.users.FindByAPIKeyHash(ctx, apiKeyHash)
	if err != nil {
		return 0
	}
	entry := hashCacheEntry{expiresAt: time.Now().Add(hashMissTTL)}
	if user != nil {
		entry = hashCacheEntry{userID: user.ID, expiresAt: time.Now().Add(hashUserTTL)}
	}
	d.hashMu.Lock()
	d.hashUsers[apiKeyHash] = entry
	d.hashMu.Unlock()
	return entry.userID
}

// deliver POSTs one event to one webhook, retrying with backoff and re-checking
// the creating key's authority on every attempt. A whole run counts as one failure, as does
// a permanent 4xx; at the threshold the webhook is disabled.
func (d *WebhookDispatcher) deliver(webhookID int64, clientID, event string, body []byte) {
	var lastErr string
	var lastStatus int
	// One ID for the run: each retry sends it again, thus the receiver can drop
	// an event that it already handled.
	deliveryID := uuid.NewString()

	for attempt := 1; attempt <= 1+webhookMaxRetries; attempt++ {
		ctx, cancel := context.WithTimeout(d.ctx, webhookAttemptTimeout+2*time.Second)
		wh, err := d.store.FindByID(ctx, webhookID)
		if err != nil || wh == nil || !wh.Enabled {
			cancel()
			return // deleted or disabled mid-flight, stop quietly
		}
		if !d.creatingKeyAuthorizes(ctx, wh, clientID) {
			cancel()
			return // the creating key does not cover this event now, stop
		}
		secret, secretErr := WebhookSigningSecret(wh, d.encryptionKey)
		if secretErr != nil {
			cancel()
			// A misconfiguration such as a rotated encryption key. Recording it as a
			// failure surfaces the cause and auto-disables a hopeless webhook.
			lastErr = "cannot decrypt stored webhook secret: " + secretErr.Error()
			lastStatus = 0
			break
		}

		status, attemptErr := d.attemptDelivery(ctx, wh, secret, deliveryID, event, body)
		cancel()

		if attemptErr == nil {
			recCtx, recCancel := context.WithTimeout(context.Background(), 5*time.Second)
			if err := d.store.RecordSuccess(recCtx, webhookID, status); err != nil {
				log.Warn().Err(err).Int64("webhookId", webhookID).Msg("Webhook success bookkeeping failed")
			}
			recCancel()
			return
		}

		// The transport error holds the full URL, and its path can be a token.
		lastErr = urlguard.ScrubURLError(attemptErr).Error()
		lastStatus = status
		if !retryableStatus(status) {
			break // permanent endpoint error, retries cannot succeed
		}
		if attempt <= webhookMaxRetries {
			select {
			case <-time.After(webhookBackoff(attempt)):
			case <-d.ctx.Done():
				return
			}
		}
	}

	// The relay stops: the run did not complete, thus it is not a failure of
	// the endpoint.
	if d.ctx.Err() != nil {
		return
	}
	recCtx, recCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer recCancel()
	disabled, err := d.store.RecordFailure(recCtx, webhookID, lastStatus, truncateError(lastErr), WebhookDisableAfterFailures)
	if err != nil {
		log.Warn().Err(err).Int64("webhookId", webhookID).Msg("Webhook failure bookkeeping failed")
		return
	}
	log.Warn().Int64("webhookId", webhookID).Str("event", event).Str("error", lastErr).
		Bool("autoDisabled", disabled).Msg("Webhook delivery failed after retries")
	if disabled {
		// The disabled webhook may have been the last needing its channel.
		if wh, whErr := d.store.FindByID(recCtx, webhookID); whErr == nil && wh != nil {
			d.ReloadUser(recCtx, wh.UserID)
		}
	}
}

// attemptDelivery sends one signed POST. Status 0 means the request never
// completed; a 2xx returns nil.
func (d *WebhookDispatcher) attemptDelivery(ctx context.Context, wh *model.Webhook, secret, deliveryID, event string, body []byte) (int, error) {
	// Re-resolve and re-check at dispatch time, not only at registration.
	if err := urlguard.Validate(ctx, wh.URL, d.allowlist); err != nil {
		return 0, fmt.Errorf("url blocked: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, wh.URL, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Event", event)
	req.Header.Set("X-Webhook-Id", deliveryID)
	req.Header.Set("X-Webhook-Signature", SignWebhookDelivery(secret, deliveryID, body))

	resp, err := d.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	if resp.StatusCode >= 300 && resp.StatusCode <= 399 {
		return resp.StatusCode, fmt.Errorf("endpoint redirected with status %d; register the final URL", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return resp.StatusCode, fmt.Errorf("endpoint returned status %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

// SignWebhookDelivery returns "sha256=" + hex(HMAC-SHA256(secret, id + "." +
// body)). The delivery ID is in the signed text, thus a receiver that drops a
// repeated X-Webhook-Id can trust that header: a third party that replays a
// body cannot give it a new ID.
func SignWebhookDelivery(secret, deliveryID string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(deliveryID))
	mac.Write([]byte("."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// WebhookRetryBackoff returns the delay before retry n (1-based): 1s, 5s, 25s.
func WebhookRetryBackoff(retry int) time.Duration {
	d := time.Second
	for i := 1; i < retry; i++ {
		d *= 5
	}
	return d
}

// webhookBackoffOverride replaces the retry delays in a test. A delivery of
// an earlier test can read it while the next test writes it, thus it is
// atomic.
var webhookBackoffOverride atomic.Pointer[func(int) time.Duration]

func webhookBackoff(attempt int) time.Duration {
	if override := webhookBackoffOverride.Load(); override != nil {
		return (*override)(attempt)
	}
	return WebhookRetryBackoff(attempt)
}

// retryableStatus: 0 (never completed) and 5xx retry. A 4xx means the endpoint
// refused the payload itself, so a retry cannot help (except 408 and 429). A
// 3xx is a redirect that the client does not follow, and the same redirect
// comes back on each attempt.
func retryableStatus(status int) bool {
	if status >= 300 && status <= 399 {
		return false
	}
	if status >= 400 && status <= 499 {
		return status == http.StatusRequestTimeout || status == http.StatusTooManyRequests
	}
	return true
}

// WebhookSigningSecret decrypts the row's secret, or returns it as-is for a
// legacy plaintext row from before the encryption migration.
func WebhookSigningSecret(wh *model.Webhook, encryptionKeyEnv string) (string, error) {
	if wh.SecretIv == "" {
		return wh.Secret, nil
	}
	return Decrypt(wh.Secret, wh.SecretIv, wh.SecretTag, encryptionKeyEnv)
}

// creatingKeyAuthorizes reads the key's CURRENT state, not the copy taken at
// registration, so narrowing it, removing events:subscribe, or binding it to a
// Foundry user stops delivery within about a minute. A legacy master-key
// webhook has no ApiKeyID and passes here, but the migrations disable those
// rows and no route can enable them again. A client-restricted key refuses an
// event with no client of record, because there is nothing to match.
func (d *WebhookDispatcher) creatingKeyAuthorizes(ctx context.Context, wh *model.Webhook, clientID string) bool {
	if !wh.ApiKeyID.Valid {
		return true
	}
	auth, ok := d.keyAuthority(ctx, wh.ApiKeyID.Int64)
	if !ok || !auth.live {
		return false
	}
	if len(auth.clientIDs) == 0 {
		return true
	}
	return clientID != "" && slices.Contains(auth.clientIDs, clientID)
}

// keyAuthority returns the cached authority, refreshing a stale entry. A failed
// lookup returns ok=false and caches NOTHING: a brief database fault must not
// silence a good key for the whole TTL. "The key is gone" is a real answer and
// is cached. resolveUserID follows the same policy.
func (d *WebhookDispatcher) keyAuthority(ctx context.Context, id int64) (keyAuthorityEntry, bool) {
	now := time.Now()
	d.keyMu.Lock()
	if e, ok := d.keyAuth[id]; ok && now.Before(e.expiresAt) {
		d.keyMu.Unlock()
		return e, true
	}
	d.keyMu.Unlock()

	if d.keys == nil {
		return keyAuthorityEntry{}, false
	}
	key, err := d.keys.FindByID(ctx, id)
	if err != nil {
		log.Warn().Err(err).Int64("apiKeyId", id).
			Msg("Webhook creating-key lookup failed; delivery skipped, key state not cached")
		return keyAuthorityEntry{}, false
	}
	entry := keyAuthorityEntry{expiresAt: now.Add(keyAuthorityTTL)}
	if key != nil {
		entry.live = key.Enabled && !key.IsExpired() && !key.IsUserBound() &&
			slices.Contains(key.GetScopes(), model.ScopeEventsSubscribe)
		entry.clientIDs = key.GetScopedClientIDs()
	}
	d.keyMu.Lock()
	d.keyAuth[id] = entry
	d.keyMu.Unlock()
	return entry, true
}

// truncateError cuts s to 500 bytes. A cut in the middle of a character gives
// invalid UTF-8, which Postgres refuses, thus the part of a character goes
// also.
func truncateError(s string) string {
	const max = 500
	if len(s) > max {
		return strings.ToValidUTF8(s[:max], "")
	}
	return s
}

// WebhookEventChannel maps an event type to the module channel the relay needs
// enabled to observe it. connect and disconnect are relay-local.
func WebhookEventChannel(event string) string {
	switch event {
	case model.WebhookEventRoll:
		return "roll-events"
	case model.WebhookEventChat:
		return "chat-events"
	case model.WebhookEventCombatStart, model.WebhookEventCombatEnd:
		return "combat-events"
	case model.WebhookEventHPChange:
		return "actor-events"
	}
	return ""
}

// needsSetFor returns the needed module channels plus the raw subscribed events
// as "event:<name>", which the enqueue fast path reads.
func needsSetFor(webhooks []*model.Webhook) map[string]bool {
	set := map[string]bool{}
	for _, wh := range webhooks {
		for _, ev := range wh.GetEvents() {
			set["event:"+ev] = true
			if ch := WebhookEventChannel(ev); ch != "" {
				set[ch] = true
			}
		}
	}
	return set
}

// The delays between two attempts of the full needs load. Tests replace them.
var (
	needsLoadRetryMin = time.Second
	needsLoadRetryMax = time.Minute
)

// retryLoadAllNeeds repeats loadAllNeeds with a doubling delay until a load
// succeeds or ctx ends.
func (d *WebhookDispatcher) retryLoadAllNeeds(ctx context.Context) {
	defer d.wg.Done()
	delay := needsLoadRetryMin
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		if d.loadAllNeeds(ctx) {
			if d.OnNeedsLoaded != nil {
				go d.OnNeedsLoaded()
			}
			return
		}
		delay = min(delay*2, needsLoadRetryMax)
	}
}

// loadAllNeeds replaces the needs cache with the data of every enabled webhook.
// It returns false if the database read fails.
func (d *WebhookDispatcher) loadAllNeeds(ctx context.Context) bool {
	loadCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	d.needsMu.Lock()
	d.refreshedDuringLoad = map[int64]bool{}
	d.needsMu.Unlock()
	webhooks, err := d.store.FindAllEnabled(loadCtx)
	if err != nil {
		d.needsMu.Lock()
		d.refreshedDuringLoad = nil
		d.needsMu.Unlock()
		log.Warn().Err(err).Msg("Webhook dispatcher: failed to load enabled webhooks; retrying")
		return false
	}
	byUser := map[int64][]*model.Webhook{}
	for _, wh := range webhooks {
		byUser[wh.UserID] = append(byUser[wh.UserID], wh)
	}
	d.needsMu.Lock()
	fresh := make(map[int64]map[string]bool, len(byUser))
	for uid, whs := range byUser {
		fresh[uid] = needsSetFor(whs)
	}
	for uid := range d.refreshedDuringLoad {
		if set, ok := d.needs[uid]; ok {
			fresh[uid] = set
		} else {
			delete(fresh, uid)
		}
	}
	d.needs = fresh
	d.refreshedDuringLoad = nil
	d.needsLoaded = true
	d.needsMu.Unlock()
	if len(webhooks) > 0 {
		log.Info().Int("webhooks", len(webhooks)).Int("users", len(byUser)).Msg("Webhook dispatcher: loaded enabled webhooks")
	}
	return true
}

// RefreshUser reloads one user's cache WITHOUT firing OnNeedsChanged. The
// cross-instance subscriber resyncs its own clients; a callback here would
// rebroadcast the change forever.
func (d *WebhookDispatcher) RefreshUser(ctx context.Context, userID int64) {
	// Held across the read and the write. Without it, a call that read the
	// rows first can write last, and its older set then replaces a newer one.
	// The lock is for one account, thus a slow read does not hold the webhook
	// changes of the other accounts.
	unlock := d.refreshLocks.lock(userID)
	defer unlock()
	readCtx, cancel := context.WithTimeout(ctx, needsRefreshReadTimeout)
	webhooks, err := d.store.FindEnabledByUser(readCtx, userID)
	cancel()
	if err != nil {
		log.Warn().Err(err).Int64("userId", userID).Msg("Webhook dispatcher: reload failed")
		return
	}
	set := needsSetFor(webhooks)
	d.needsMu.Lock()
	if len(set) == 0 {
		delete(d.needs, userID)
	} else {
		d.needs[userID] = set
	}
	if d.refreshedDuringLoad != nil {
		d.refreshedDuringLoad[userID] = true
	}
	d.needsMu.Unlock()
}

// ReloadUser refreshes one user's cache and fires OnNeedsChanged. Call it after
// any webhook CRUD.
func (d *WebhookDispatcher) ReloadUser(ctx context.Context, userID int64) {
	d.RefreshUser(ctx, userID)
	if d.OnNeedsChanged != nil {
		go d.OnNeedsChanged(userID)
	}
}

// NeedsChannel reports whether the user's enabled webhooks need a module
// channel. Before the first full load it answers "yes". An extra channel costs
// only traffic, but a missing channel loses events.
func (d *WebhookDispatcher) NeedsChannel(userID int64, channel string) bool {
	d.needsMu.RLock()
	defer d.needsMu.RUnlock()
	if !d.needsLoaded {
		return true
	}
	set, ok := d.needs[userID]
	return ok && set[channel]
}

// ChannelNeededForHash is NeedsChannel keyed by apiKeyHash.
func (d *WebhookDispatcher) ChannelNeededForHash(apiKeyHash, channel string) bool {
	if apiKeyHash == "" {
		return false
	}
	d.needsMu.RLock()
	any := !d.needsLoaded
	for _, set := range d.needs {
		if set[channel] {
			any = true
			break
		}
	}
	d.needsMu.RUnlock()
	if !any {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	userID := d.resolveUserID(ctx, apiKeyHash)
	if userID == 0 {
		return false
	}
	return d.NeedsChannel(userID, channel)
}

// CombatWebhookEvent unwraps the module's {type:"combat-event", data:{...}} the
// same way the SSE fan-out does. Only start and end produce an event.
func CombatWebhookEvent(data map[string]any) (string, map[string]any, bool) {
	payload := data
	if nested, ok := data["data"].(map[string]any); ok {
		payload = nested
	}
	switch payload["eventType"] {
	case "start":
		return model.WebhookEventCombatStart, payload, true
	case "end":
		return model.WebhookEventCombatEnd, payload, true
	}
	return "", nil, false
}

// hpAttributePaths mirrors the list the module's HP routes use
// (foundryvtt-rest-api src/ts/network/routers/entity.ts). Keep the two in sync.
var hpAttributePaths = []string{
	"system.attributes.hp", // dnd5e, a5e (module adapter default)
	"system.health",
	"system.hp",
	"data.attributes.hp", // pre-v10 data shape
}

// HPChangeWebhookEvent reports whether an actor-event payload is an "update"
// touching a known HP attribute path.
func HPChangeWebhookEvent(data map[string]any) (map[string]any, bool) {
	if data["eventType"] != "update" {
		return nil, false
	}
	changes, ok := data["changes"].(map[string]any)
	if !ok {
		return nil, false
	}
	for _, path := range hpAttributePaths {
		if changesTouchPath(changes, strings.Split(path, ".")) {
			return data, true
		}
	}
	return nil, false
}

// changesTouchPath handles Foundry's mixed diff nesting: one map key can cover
// several dot-joined segments, so {"system":{"attributes.hp.value":3}} and
// {"system.attributes.hp":{...}} both touch system.attributes.hp.
func changesTouchPath(m map[string]any, want []string) bool {
	for k, v := range m {
		segs := strings.Split(k, ".")
		if len(segs) >= len(want) {
			if slices.Equal(segs[:len(want)], want) {
				return true
			}
			continue
		}
		if slices.Equal(segs, want[:len(segs)]) {
			if child, ok := v.(map[string]any); ok && changesTouchPath(child, want[len(segs):]) {
				return true
			}
		}
	}
	return false
}
