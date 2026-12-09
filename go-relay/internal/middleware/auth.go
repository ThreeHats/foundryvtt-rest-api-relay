package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/counter"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
	"golang.org/x/time/rate"
)

// RequestCounts is flushed to the DB by a goroutine wired in main().
var RequestCounts = counter.New()

func keyPrefix(key string) string {
	if len(key) <= 8 {
		return key
	}
	return key[:8]
}

type authCacheEntry struct {
	user      *model.User
	scopedKey *model.ApiKey
	expiresAt time.Time
}

// authCacheMap is keyed by model.HashAPIKey, and a cached key row holds the
// prefix of the key only. Thus no plaintext key stays in memory after its
// request ends, and an eviction broadcast carries only the hash.
//
// authCacheGen counts the evictions. A lookup reads it before its database
// reads and caches its result only if no eviction ran since. Without it, a
// lookup that reads a row just before a revoke puts the old row back into the
// cache just after the revoke cleared it.
var (
	authCacheMu  sync.RWMutex
	authCacheMap = make(map[string]*authCacheEntry)
	authCacheTTL = 60 * time.Second
	authCacheGen uint64
)

// authCacheGeneration gives the eviction count for setCachedAuth.
func authCacheGeneration() uint64 {
	authCacheMu.RLock()
	defer authCacheMu.RUnlock()
	return authCacheGen
}

// Requests a scoped key has served since its cached row was read. The cache
// freezes requestsThisMonth for the whole TTL, thus without this count the
// monthly limit of a key stops one request per TTL and no more.
var (
	scopedUsageMu    sync.Mutex
	scopedUsageDelta = make(map[int64]scopedUsage)
)

type scopedUsage struct {
	count   int64
	lastAdd time.Time
}

func scopedUsageAdd(keyID int64) {
	scopedUsageAddN(keyID, 1)
}

// scopedUsageAddN counts n requests, for example the operations of a batch.
func scopedUsageAddN(keyID int64, n int64) {
	scopedUsageMu.Lock()
	u := scopedUsageDelta[keyID]
	u.count += n
	u.lastAdd = time.Now()
	scopedUsageDelta[keyID] = u
	scopedUsageMu.Unlock()
}

// scopedUsageReset runs when a fresh row comes from the database, thus the two
// counts are never added twice.
func scopedUsageReset(keyID int64) {
	scopedUsageMu.Lock()
	delete(scopedUsageDelta, keyID)
	scopedUsageMu.Unlock()
}

func scopedUsageSince(keyID int64) int64 {
	scopedUsageMu.Lock()
	defer scopedUsageMu.Unlock()
	return scopedUsageDelta[keyID].count
}

// scopedMonthlyExceeded is the one gate both the cached and the uncached branch
// call: a check in one branch only is a bypass.
func scopedMonthlyExceeded(k *model.ApiKey) bool {
	if k == nil || !k.HasMonthlyLimit() {
		return false
	}
	return int64(k.RequestsThisMonth)+scopedUsageSince(k.ID) >= k.MonthlyLimit.Int64
}

// lastUsedThrottle limits lastUsedAt writes to one per minute per row.
type lastUsedThrottle struct {
	mu   sync.Mutex
	seen map[int64]time.Time
}

var (
	keyLastUsed  = &lastUsedThrottle{seen: make(map[int64]time.Time)}
	userLastUsed = &lastUsedThrottle{seen: make(map[int64]time.Time)}
)

// due also records the new time when it returns true.
func (t *lastUsedThrottle) due(id int64) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	if last, ok := t.seen[id]; ok && now.Sub(last) < time.Minute {
		return false
	}
	t.seen[id] = now
	return true
}

// StartAuthCacheSweep removes expired entries from the auth cache, the usage
// counts and the lastUsedAt throttles. It stops when ctx ends.
func StartAuthCacheSweep(ctx context.Context) {
	go authCacheSweepLoop(ctx)
}

func authCacheSweepLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweepAuthCache(time.Now())
		}
	}
}

func sweepAuthCache(now time.Time) {
	authCacheMu.Lock()
	ttl := authCacheTTL
	for k, entry := range authCacheMap {
		if now.After(entry.expiresAt) {
			delete(authCacheMap, k)
		}
	}
	authCacheMu.Unlock()

	// A cached row uses a count only until that row expires, and a row expires
	// at most one TTL after the last add.
	scopedUsageMu.Lock()
	for id, u := range scopedUsageDelta {
		if now.Sub(u.lastAdd) > ttl {
			delete(scopedUsageDelta, id)
		}
	}
	scopedUsageMu.Unlock()

	keyLastUsed.sweep(now)
	userLastUsed.sweep(now)
}

func (t *lastUsedThrottle) sweep(now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, last := range t.seen {
		if now.Sub(last) >= time.Minute {
			delete(t.seen, id)
		}
	}
}

func SetAuthCacheTTL(d time.Duration) {
	authCacheMu.Lock()
	authCacheTTL = d
	authCacheMu.Unlock()
}

func getCachedAuth(keyHash string) (*authCacheEntry, bool) {
	authCacheMu.RLock()
	entry, ok := authCacheMap[keyHash]
	authCacheMu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry, true
}

// setCachedAuth caches a lookup that started at eviction count gen. It does
// nothing when an eviction ran after the lookup started.
func setCachedAuth(keyHash string, user *model.User, scopedKey *model.ApiKey, gen uint64) {
	if scopedKey != nil {
		k := *scopedKey
		k.Key = keyPrefix(k.Key)
		scopedKey = &k
	}
	authCacheMu.Lock()
	defer authCacheMu.Unlock()
	if authCacheGen != gen {
		return
	}
	authCacheMap[keyHash] = &authCacheEntry{user: user, scopedKey: scopedKey, expiresAt: time.Now().Add(authCacheTTL)}
}

// The auth cache is per instance. A revoke that runs on one instance must reach
// the others, or the revoked key keeps working there for the rest of its TTL.
// The server sets the publisher at startup; without Redis it stays nil.
var (
	authInvalidateMu      sync.RWMutex
	authInvalidatePublish func(userID int64, keyHash string)
)

// SetAuthInvalidationPublisher wires the cross-instance broadcast. Call it once,
// at startup.
func SetAuthInvalidationPublisher(fn func(userID int64, keyHash string)) {
	authInvalidateMu.Lock()
	authInvalidatePublish = fn
	authInvalidateMu.Unlock()
}

func publishAuthInvalidation(userID int64, keyHash string) {
	authInvalidateMu.RLock()
	fn := authInvalidatePublish
	authInvalidateMu.RUnlock()
	if fn != nil {
		fn(userID, keyHash)
	}
}

// InvalidateCachedAuth must run after a key rotation or deletion. keyHash is
// model.HashAPIKey of the key.
func InvalidateCachedAuth(keyHash string) {
	InvalidateCachedAuthLocal(keyHash)
	publishAuthInvalidation(0, keyHash)
}

// InvalidateCachedAuthForUser scans linearly, for when the key value is unknown.
func InvalidateCachedAuthForUser(userID int64) {
	InvalidateCachedAuthForUserLocal(userID)
	publishAuthInvalidation(userID, "")
}

// InvalidateCachedAuthLocal clears this instance only. The subscriber of the
// broadcast calls it, thus one eviction cannot loop between instances.
func InvalidateCachedAuthLocal(keyHash string) {
	authCacheMu.Lock()
	authCacheGen++
	delete(authCacheMap, keyHash)
	authCacheMu.Unlock()
}

// InvalidateCachedAuthForKeyIDLocal clears the cached rows of one scoped key on
// this instance only. The key-close broadcast calls it before it closes the
// streams of the key: the auth-cache broadcast can arrive later, and a client
// that reconnects in between must not get the old row.
func InvalidateCachedAuthForKeyIDLocal(keyID int64) {
	if keyID == 0 {
		return
	}
	authCacheMu.Lock()
	authCacheGen++
	for k, entry := range authCacheMap {
		if entry.scopedKey != nil && entry.scopedKey.ID == keyID {
			delete(authCacheMap, k)
		}
	}
	authCacheMu.Unlock()
}

// InvalidateCachedAuthForUserLocal clears this instance only.
func InvalidateCachedAuthForUserLocal(userID int64) {
	authCacheMu.Lock()
	authCacheGen++
	for k, entry := range authCacheMap {
		if entry.user != nil && entry.user.ID == userID {
			delete(authCacheMap, k)
		}
	}
	authCacheMu.Unlock()
}

// rotationRequiredMessage is the answer for an account with
// apiKeyRotationRequired set. The account has no key that the user can see:
// the reset in the dashboard deletes each credential of the account.
const rotationRequiredMessage = "An operator locked the credentials of this account. Log in to the dashboard and reset the credentials. The reset deletes every API key and connection token."

// SessionOnlyMiddleware accepts Bearer session tokens ONLY, never x-api-key. Use
// it on every route an external API consumer must not reach.
func SessionOnlyMiddleware(db *database.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := tryBearerAuth(r, db)
			if !ok {
				metrics.AuthFailuresTotal.WithLabelValues("invalid_session").Inc()
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid or expired session. Please log in again.")
				return
			}
			backfillAccessLog(r, user.ID, "")
			if user.Disabled {
				helpers.WriteError(w, http.StatusForbidden, "Account disabled")
				return
			}
			if !user.EmailVerified {
				helpers.WriteError(w, http.StatusForbidden, "Please verify your email address before you use the API.")
				return
			}
			if user.APIKeyRotationRequired {
				helpers.WriteError(w, http.StatusForbidden, rotationRequiredMessage)
				return
			}
			reqCtx := &helpers.RequestContext{
				User:               user,
				MasterAPIKey:       user.APIKeyHash.String,
				SubscriptionStatus: user.GetSubscriptionStatus(),
				IsSessionAuth:      true,
			}
			rCtx := context.WithValue(r.Context(), helpers.RequestContextKey, reqCtx)
			next.ServeHTTP(w, r.WithContext(rCtx))
		})
	}
}

// AuthMiddleware validates scoped API keys and session tokens. Both token kinds
// are stored only as SHA-256 hashes; no plaintext key survives its creation
// response.
func AuthMiddleware(db *database.DB, manager *ws.ClientManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Dashboard users reach some of these routes; integrations use x-api-key.
			if hasBearerHeader(r) {
				if user, ok := tryBearerAuth(r, db); ok {
					backfillAccessLog(r, user.ID, "")
					if user.Disabled {
						helpers.WriteError(w, http.StatusForbidden, "Account disabled")
						return
					}
					if !user.EmailVerified {
						helpers.WriteError(w, http.StatusForbidden, "Please verify your email address before you use the API.")
						return
					}
					if user.APIKeyRotationRequired {
						helpers.WriteError(w, http.StatusForbidden, rotationRequiredMessage)
						return
					}
					reqCtx := &helpers.RequestContext{
						User:               user,
						MasterAPIKey:       user.APIKeyHash.String,
						SubscriptionStatus: user.GetSubscriptionStatus(),
						IsSessionAuth:      true,
					}
					rCtx := context.WithValue(r.Context(), helpers.RequestContextKey, reqCtx)
					next.ServeHTTP(w, r.WithContext(rCtx))
					return
				}
				metrics.AuthFailuresTotal.WithLabelValues("invalid_session").Inc()
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid or expired session. Please log in again.")
				return
			}

			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				metrics.AuthFailuresTotal.WithLabelValues("missing_key").Inc()
				helpers.WriteError(w, http.StatusUnauthorized, "API key is required")
				return
			}
			// No real key has the placeholder form. A 3.x binary on the same
			// database can store the hash of a placeholder as the hash of a key,
			// thus the refusal comes before the cache and the lookup.
			if model.IsKeyPlaceholder(apiKey) {
				metrics.AuthFailuresTotal.WithLabelValues("bad_key").Inc()
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid API key")
				return
			}

			ctx := r.Context()
			keyHash := model.HashAPIKey(apiKey)

			if cached, ok := getCachedAuth(keyHash); ok {
				// MasterAPIKey holds the hash, an opaque account identifier, never the
				// plaintext key, which exists only in a registration response.
				matchKey := ""
				if cached.user != nil && cached.user.APIKeyHash.Valid {
					matchKey = cached.user.APIKeyHash.String
				}

				if cached.scopedKey != nil {
					// Every instance reads the same expiry, thus a local eviction is enough.
					if cached.scopedKey.IsExpired() {
						InvalidateCachedAuthLocal(keyHash)
						metrics.AuthFailuresTotal.WithLabelValues("expired").Inc()
						helpers.WriteError(w, http.StatusUnauthorized, "API key has expired")
						return
					}
					if scopedMonthlyExceeded(cached.scopedKey) {
						helpers.WriteError(w, http.StatusTooManyRequests, "Scoped key monthly request limit exceeded")
						return
					}
				}

				// A fast reject, NOT the authorization gate: a clientId can also arrive
				// in a body (POST /batch). helpers.ResolveClientID covers every source.
				clientID := r.URL.Query().Get("clientId")
				if clientID != "" && manager != nil {
					client := manager.GetClient(clientID)
					if client == nil {
						// Offline but auto-startable: let the handler try a headless start.
						uid := int64(0)
						if cached.user != nil {
							uid = cached.user.ID
						}
						if !(helpers.AutoStartFunc != nil && isAutoStartableClient(ctx, db, uid, clientID)) {
							helpers.WriteError(w, http.StatusNotFound, "Invalid client ID")
							return
						}
					} else if client.APIKey() != matchKey {
						helpers.WriteError(w, http.StatusUnauthorized, "Invalid API key for this client ID")
						return
					}
				}

				if cached.user != nil && !cached.user.EmailVerified {
					helpers.WriteError(w, http.StatusForbidden, "Please verify your email address before you use the API.")
					return
				}

				if cached.user != nil && cached.user.Disabled {
					helpers.WriteError(w, http.StatusForbidden, "Account disabled")
					return
				}

				if cached.user != nil && cached.user.APIKeyRotationRequired {
					helpers.WriteError(w, http.StatusForbidden, rotationRequiredMessage)
					return
				}

				if cached.scopedKey != nil && cached.user != nil {
					kp := keyPrefix(cached.scopedKey.Key)
					reqCtx := &helpers.RequestContext{
						User: cached.user, MasterAPIKey: matchKey,
						SubscriptionStatus: cached.user.GetSubscriptionStatus(),
						ScopedKey: &helpers.ScopedKeyInfo{
							ID:                cached.scopedKey.ID,
							KeyPrefix:         kp,
							ScopedClientID:    cached.scopedKey.ScopedClientID.String,
							ScopedClientIDs:   cached.scopedKey.GetScopedClientIDs(),
							ScopedUserID:      cached.scopedKey.ScopedUserID.String,
							ScopedUserIDs:     cached.scopedKey.GetScopedUserIDs(),
							Scopes:            cached.scopedKey.GetScopes(),
							MonthlyLimit:      cached.scopedKey.MonthlyLimitOrZero(),
							MonthlyLimitSet:   cached.scopedKey.HasMonthlyLimit(),
							RequestsThisMonth: cached.scopedKey.RequestsThisMonth,
							EndpointAllowlist: cached.scopedKey.GetEndpointAllowlist(),
							EndpointDenylist:  cached.scopedKey.GetEndpointDenylist(),
						},
					}
					backfillAccessLog(r, cached.user.ID, kp)
					rCtx := context.WithValue(r.Context(), helpers.RequestContextKey, reqCtx)
					next.ServeHTTP(w, r.WithContext(rCtx))
					return
				}
			}

			// Read before the lookup: an eviction during the lookup then stops
			// the result from going into the cache.
			gen := authCacheGeneration()
			scopedKey, err := db.ApiKeyStore().FindByKey(ctx, apiKey)
			if err != nil {
				log.Error().Err(err).Str("method", r.Method).Str("path", r.URL.Path).Msg("Auth error during scoped key lookup")
				helpers.WriteError(w, http.StatusInternalServerError, "Authentication error")
				return
			}

			if scopedKey == nil {
				metrics.AuthFailuresTotal.WithLabelValues("bad_key").Inc()
				if alerts.Track("invalid_token", 10, 5*time.Minute, 30*time.Minute) {
					alerts.Fire(alerts.Event{
						Type:     alerts.TypeInvalidTokenSpike,
						Severity: "warning",
						Message:  "10+ requests with invalid/unknown API keys in 5 minutes",
						Details:  map[string]any{"path": r.URL.Path},
					})
				}
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid API key")
				return
			}

			if !scopedKey.Enabled {
				metrics.AuthFailuresTotal.WithLabelValues("disabled").Inc()
				helpers.WriteError(w, http.StatusUnauthorized, "API key is disabled")
				return
			}

			if scopedKey.IsExpired() {
				metrics.AuthFailuresTotal.WithLabelValues("expired").Inc()
				helpers.WriteError(w, http.StatusUnauthorized, "API key has expired")
				return
			}

			parentUser, err := db.UserStore().FindByID(ctx, scopedKey.UserID)
			// A database fault is not a bad key: a 401 here ends each SSE
			// stream of the key at its next check.
			if err != nil {
				log.Error().Err(err).Str("method", r.Method).Str("path", r.URL.Path).Msg("Auth error during account lookup")
				helpers.WriteError(w, http.StatusInternalServerError, "Authentication error")
				return
			}
			if parentUser == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid API key")
				return
			}

			if !parentUser.EmailVerified {
				helpers.WriteError(w, http.StatusForbidden, "Account email not verified. Please verify your email address.")
				return
			}

			if parentUser.APIKeyRotationRequired {
				helpers.WriteError(w, http.StatusForbidden, rotationRequiredMessage)
				return
			}

			if parentUser.Disabled {
				helpers.WriteError(w, http.StatusForbidden, "Account disabled")
				return
			}

			// A fast reject, NOT the authorization gate: see helpers.ResolveClientID.
			parentIdentifier := parentUser.APIKeyHash.String
			clientID := r.URL.Query().Get("clientId")
			if clientID != "" {
				client := manager.GetClient(clientID)
				if client == nil {
					// Offline but auto-startable: let the handler try a headless start.
					if !(helpers.AutoStartFunc != nil && isAutoStartableClient(ctx, db, parentUser.ID, clientID)) {
						helpers.WriteError(w, http.StatusNotFound, "Invalid client ID")
						return
					}
				} else if client.APIKey() != parentIdentifier {
					helpers.WriteError(w, http.StatusUnauthorized, "Invalid API key for this client ID")
					return
				}
			}

			kp := keyPrefix(scopedKey.Key)
			scopedUsageReset(scopedKey.ID) // the row is fresh, thus the delta restarts
			setCachedAuth(keyHash, parentUser, scopedKey, gen)
			reqCtx := &helpers.RequestContext{
				User:               parentUser,
				MasterAPIKey:       parentIdentifier,
				SubscriptionStatus: parentUser.GetSubscriptionStatus(),
				ScopedKey: &helpers.ScopedKeyInfo{
					ID:                scopedKey.ID,
					KeyPrefix:         kp,
					ScopedClientID:    scopedKey.ScopedClientID.String,
					ScopedClientIDs:   scopedKey.GetScopedClientIDs(),
					ScopedUserID:      scopedKey.ScopedUserID.String,
					ScopedUserIDs:     scopedKey.GetScopedUserIDs(),
					Scopes:            scopedKey.GetScopes(),
					MonthlyLimit:      scopedKey.MonthlyLimitOrZero(),
					MonthlyLimitSet:   scopedKey.HasMonthlyLimit(),
					RequestsThisMonth: scopedKey.RequestsThisMonth,
					EndpointAllowlist: scopedKey.GetEndpointAllowlist(),
					EndpointDenylist:  scopedKey.GetEndpointDenylist(),
				},
			}
			backfillAccessLog(r, parentUser.ID, kp)

			if scopedMonthlyExceeded(scopedKey) {
				helpers.WriteError(w, http.StatusTooManyRequests, "Scoped key monthly request limit exceeded")
				return
			}

			rCtx := context.WithValue(r.Context(), helpers.RequestContextKey, reqCtx)
			next.ServeHTTP(w, r.WithContext(rCtx))
		})
	}
}

// AccountMonthlyLimitReached reports whether the account of the request is at
// its free-tier monthly limit. A freeTierLimit of 0 means no limit. A stream
// calls it too, because a stream does not pass TrackAPIUsage again.
func AccountMonthlyLimitReached(reqCtx *helpers.RequestContext, freeTierLimit int) bool {
	if reqCtx == nil || freeTierLimit <= 0 || reqCtx.SubscriptionStatus == "active" {
		return false
	}
	user, ok := reqCtx.User.(*model.User)
	return ok && user != nil && user.RequestsThisMonth >= freeTierLimit
}

func TrackAPIUsage(freeTierLimit int, db *database.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			if reqCtx == nil {
				next.ServeHTTP(w, r)
				return
			}

			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				next.ServeHTTP(w, r)
				return
			}

			// Both limits apply: the limit of the account, and a smaller one that
			// the account can set on a key. The headers show the limit that has
			// less left, thus the one that refuses the next call.
			limit, remaining, hasLimit := int64(0), int64(0), false
			if freeTierLimit > 0 && reqCtx.SubscriptionStatus != "active" {
				limit, remaining, hasLimit = int64(freeTierLimit), int64(freeTierLimit-user.RequestsThisMonth), true
			}
			if reqCtx.ScopedKey != nil && reqCtx.ScopedKey.MonthlyLimitSet {
				used := int64(reqCtx.ScopedKey.RequestsThisMonth) + scopedUsageSince(reqCtx.ScopedKey.ID)
				if keyLeft := reqCtx.ScopedKey.MonthlyLimit - used; !hasLimit || keyLeft < remaining {
					limit, remaining, hasLimit = reqCtx.ScopedKey.MonthlyLimit, keyLeft, true
				}
			}
			if hasLimit {
				if remaining < 0 {
					remaining = 0
				}
				w.Header().Set("X-RateLimit-Monthly-Limit", strconv.FormatInt(limit, 10))
				w.Header().Set("X-RateLimit-Monthly-Remaining", strconv.FormatInt(remaining, 10))
			}

			// A freeTierLimit of 0 means unlimited.
			if freeTierLimit > 0 && reqCtx.SubscriptionStatus != "active" {
				monthlyThreshold := int(float64(freeTierLimit) * 0.8)
				if monthlyThreshold > 0 && user.RequestsThisMonth >= monthlyThreshold {
					if alerts.Track("monthly:"+fmt.Sprintf("%d", user.ID), 1, 24*time.Hour, 24*time.Hour) {
						alerts.Fire(alerts.Event{
							Type:     alerts.TypeUserMonthlyLimitApproach,
							Severity: "info",
							Message:  "Free-tier user approaching 80% of monthly request limit",
							Details:  map[string]any{"userId": user.ID, "requestsThisMonth": user.RequestsThisMonth, "monthlyLimit": freeTierLimit},
						})
					}
				}
			}

			if reqCtx.ScopedKey != nil && reqCtx.ScopedKey.MonthlyLimitSet {
				threshold := int(float64(reqCtx.ScopedKey.MonthlyLimit) * 0.8)
				if threshold > 0 && reqCtx.ScopedKey.RequestsThisMonth >= threshold {
					if alerts.Track("scoped_monthly:"+fmt.Sprintf("%d", reqCtx.ScopedKey.ID), 1, 24*time.Hour, 24*time.Hour) {
						alerts.Fire(alerts.Event{
							Type:     alerts.TypeScopedKeyMonthlyLimitApproach,
							Severity: "info",
							Message:  "Scoped API key approaching 80% of monthly request limit",
							Details:  map[string]any{"userId": user.ID, "scopedKeyId": reqCtx.ScopedKey.ID, "keyPrefix": reqCtx.ScopedKey.KeyPrefix, "requestsThisMonth": reqCtx.ScopedKey.RequestsThisMonth, "monthlyLimit": reqCtx.ScopedKey.MonthlyLimit},
						})
					}
				}
			}

			if AccountMonthlyLimitReached(reqCtx, freeTierLimit) {
				helpers.WriteJSON(w, http.StatusTooManyRequests, map[string]any{
					"error":      "Monthly API request limit reached",
					"limit":      freeTierLimit,
					"message":    "Please upgrade to a paid subscription for unlimited monthly API access",
					"upgradeUrl": "/api/subscriptions/create-checkout-session",
				})
				return
			}

			if reqCtx.ScopedKey != nil {
				recordAPIUsage(db, user.ID, reqCtx.ScopedKey.ID, true)
			} else {
				recordAPIUsage(db, user.ID, 0, false)
			}

			next.ServeHTTP(w, r)
		})
	}
}

// recordAPIUsage counts one API call for the account and, when hasKey is set,
// for the scoped key keyID. Each transport calls it, thus a call adds to the
// same counters whether it comes over HTTP or over /ws/api.
func recordAPIUsage(db *database.DB, userID, keyID int64, hasKey bool) {
	RequestCounts.Add(userID)

	if !hasKey {
		return
	}
	scopedUsageAdd(keyID)

	if db == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = db.ApiKeyStore().IncrementMonthlyRequests(ctx, keyID)
	}()
	if keyLastUsed.due(keyID) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = db.ApiKeyStore().UpdateLastUsed(ctx, keyID)
		}()
	}
	if userLastUsed.due(userID) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = db.UserStore().UpdateLastUsed(ctx, userID)
		}()
	}
}

// backfillAccessLog fills the MetricsMiddleware holder with the authenticated
// user ID and key prefix.
func backfillAccessLog(r *http.Request, userID int64, kp string) {
	if f := GetAccessLogFields(r); f != nil {
		f.UserID = userID
		f.KeyPrefix = kp
	}
}

func hasBearerHeader(r *http.Request) bool {
	h := r.Header.Get("Authorization")
	return len(h) > len("Bearer ") && h[:len("Bearer ")] == "Bearer "
}

// isAutoStartableClient lets the auth middleware pass an offline client through
// instead of 404ing, so the handler can attempt the headless start.
func isAutoStartableClient(ctx context.Context, db *database.DB, userID int64, clientID string) bool {
	if db == nil || userID == 0 || clientID == "" {
		return false
	}
	known, err := db.KnownClientStore().FindByClientID(ctx, userID, clientID)
	if err != nil || known == nil {
		return false
	}
	return bool(known.AutoStartOnRemoteRequest)
}

// tryBearerAuth returns (nil, false) for an invalid or expired token. Call
// hasBearerHeader first to tell that apart from no token at all.
func tryBearerAuth(r *http.Request, db *database.DB) (*model.User, bool) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return nil, false
	}
	const prefix = "Bearer "
	if len(header) <= len(prefix) || header[:len(prefix)] != prefix {
		return nil, false
	}
	rawToken := header[len(prefix):]
	if rawToken == "" {
		return nil, false
	}

	hash := model.HashSessionToken(rawToken)
	ctx := r.Context()
	session, err := db.SessionStore().FindByTokenHash(ctx, hash)
	if err != nil || session == nil {
		return nil, false
	}

	user, err := db.UserStore().FindByID(ctx, session.UserID)
	if err != nil || user == nil {
		_ = db.SessionStore().Delete(ctx, session.ID)
		return nil, false
	}

	go func() {
		_ = db.SessionStore().UpdateLastUsed(context.Background(), session.ID)
	}()

	return user, true
}

// debitRateTokens charges batched work against the per-minute limit. The bucket
// may go negative, delaying later requests; a debit above the burst clamps.
func (rl *RateLimiter) debitRateTokens(key string, n int) {
	if rl == nil || rl.burst <= 0 || key == "" || n <= 0 {
		return
	}
	if n > rl.burst {
		n = rl.burst
	}
	rl.mu.Lock()
	ks, ok := rl.keys[key]
	if !ok {
		ks = &keyState{lim: rate.NewLimiter(rl.r, rl.burst)}
		rl.keys[key] = ks
	}
	ks.lastSeen = time.Now()
	ks.lim.ReserveN(time.Now(), n)
	rl.mu.Unlock()
}

// RecordBatchedCalls charges n further calls to the account monthly counter, the
// scoped-key counter and the rate-limit bucket. POST /batch passes
// operations - 1, because TrackAPIUsage already counted the HTTP request. The
// debit lands after the batch, so limits gate later requests rather than
// stopping one in progress. The endpoint docs state this boundary.
func RecordBatchedCalls(r *http.Request, db *database.DB, n int) {
	if n <= 0 {
		return
	}
	reqCtx := helpers.GetRequestContext(r)
	if reqCtx == nil {
		return
	}
	if user, ok := reqCtx.User.(*model.User); ok && user != nil {
		for range n {
			RequestCounts.Add(user.ID)
		}
	}
	if reqCtx.ScopedKey != nil {
		// The cached row of the key does not see the database count, thus the
		// monthly limit reads this count until the row expires.
		scopedUsageAddN(reqCtx.ScopedKey.ID, int64(n))
	}
	if reqCtx.ScopedKey != nil && db != nil {
		go func(id int64, n int) {
			// A fresh context: the batch spent its own budget, and a short deadline
			// here would under-bill the account.
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := db.ApiKeyStore().IncrementMonthlyRequestsBy(ctx, id, n); err != nil {
				log.Warn().Err(err).Int64("apiKeyId", id).Int("count", n).
					Msg("Failed to record batched calls against the scoped key")
			}
		}(reqCtx.ScopedKey.ID, n)
	}
	APIKeyRateLimiter.debitRateTokens(r.Header.Get("X-API-Key"), n)
}
