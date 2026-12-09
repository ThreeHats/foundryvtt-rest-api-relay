package middleware

import (
	"context"
	"fmt"
	"net/http"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/rs/zerolog/log"
)

// UsageRefusal tells why the usage limits refuse one call.
type UsageRefusal struct {
	// Status is the HTTP status that the same refusal has on an HTTP route.
	Status  int
	Message string
	// RetryAfterSeconds is set for the per-minute limit only.
	RetryAfterSeconds int
}

// Messages of the monthly limits. Each transport sends the same text.
const (
	scopedKeyMonthlyLimitMessage = "Scoped key monthly request limit exceeded"
	accountMonthlyLimitMessage   = "Monthly API request limit reached"
)

// ClientAPIUsage is the usage gate for one request action on /ws/api. That
// transport has no middleware chain, thus this function applies the three
// limits of the chain: the per-minute limit of the key (APIKeyRateLimiter), the
// monthly limit of the key and the monthly limit of the account.
//
// It reads and writes the counters of the HTTP chain, not counters of its own.
// Thus one request counts the same on each transport, and a key cannot get a
// second allowance when it changes the transport.
//
// apiKey is the scoped key as the consumer sent it. freeTierLimit is the
// monthly limit of an account with no subscription (0 = none). The result is
// nil when the call can go on, and the call is then counted.
func ClientAPIUsage(ctx context.Context, db *database.DB, freeTierLimit int, apiKey string) *UsageRefusal {
	if rl := APIKeyRateLimiter; rl != nil && rl.burst > 0 {
		if allowed, _, _ := rl.allowInfo(apiKey); !allowed {
			retry := rl.retryAfterSeconds()
			return &UsageRefusal{
				Status: http.StatusTooManyRequests,
				Message: fmt.Sprintf("Per-minute request limit of this API key reached (%d requests each minute). Try again in %d s.",
					rl.burst, retry),
				RetryAfterSeconds: retry,
			}
		}
	}

	user, key, refusal := usageSubject(ctx, db, apiKey)
	if refusal != nil {
		return refusal
	}
	if refusal := monthlyLimitRefusal(user, key, freeTierLimit); refusal != nil {
		return refusal
	}
	recordAPIUsage(db, user.ID, key.ID, true)
	return nil
}

// ClientAPIMonthlyLimitReached gives the message of the monthly limit that the
// key or its account has reached, or "". It counts nothing. An event
// subscription on /ws/api uses it, as an SSE stream ends at these limits.
// A check that cannot run gives "": a database fault must not end a stream.
func ClientAPIMonthlyLimitReached(ctx context.Context, db *database.DB, freeTierLimit int, apiKey string) string {
	user, key, refusal := usageSubject(ctx, db, apiKey)
	if refusal != nil {
		return ""
	}
	if refusal := monthlyLimitRefusal(user, key, freeTierLimit); refusal != nil {
		return refusal.Message
	}
	return ""
}

// monthlyLimitRefusal applies the two monthly limits with the functions that
// the HTTP chain calls.
func monthlyLimitRefusal(user *model.User, key *model.ApiKey, freeTierLimit int) *UsageRefusal {
	if scopedMonthlyExceeded(key) {
		return &UsageRefusal{Status: http.StatusTooManyRequests, Message: scopedKeyMonthlyLimitMessage}
	}
	reqCtx := &helpers.RequestContext{User: user, SubscriptionStatus: user.GetSubscriptionStatus()}
	if AccountMonthlyLimitReached(reqCtx, freeTierLimit) {
		return &UsageRefusal{Status: http.StatusTooManyRequests, Message: accountMonthlyLimitMessage}
	}
	return nil
}

// usageSubject gives the account and the key row that the limits read. It uses
// the auth cache of the HTTP chain. Thus the usage count since the last read of
// the row (scopedUsageSince) is the same number for each transport, and a
// request action costs no database read while the entry is fresh.
func usageSubject(ctx context.Context, db *database.DB, apiKey string) (*model.User, *model.ApiKey, *UsageRefusal) {
	invalid := &UsageRefusal{Status: http.StatusUnauthorized, Message: "Invalid API key"}
	if apiKey == "" || model.IsKeyPlaceholder(apiKey) {
		return nil, nil, invalid
	}
	keyHash := model.HashAPIKey(apiKey)
	if cached, ok := getCachedAuth(keyHash); ok && cached.user != nil && cached.scopedKey != nil {
		if cached.scopedKey.IsExpired() {
			InvalidateCachedAuthLocal(keyHash)
			return nil, nil, invalid
		}
		return cached.user, cached.scopedKey, nil
	}
	if db == nil {
		return nil, nil, invalid
	}

	unavailable := &UsageRefusal{
		Status:  http.StatusInternalServerError,
		Message: "The relay could not check the usage limits of this API key. Try again.",
	}
	// Read before the lookup, as in AuthMiddleware: an eviction during the
	// lookup then keeps the result out of the cache.
	gen := authCacheGeneration()
	key, err := db.ApiKeyStore().FindByKey(ctx, apiKey)
	if err != nil {
		log.Error().Err(err).Msg("Usage check: scoped key lookup failed")
		return nil, nil, unavailable
	}
	if key == nil || !key.Enabled || key.IsExpired() {
		return nil, nil, invalid
	}
	user, err := db.UserStore().FindByID(ctx, key.UserID)
	if err != nil {
		log.Error().Err(err).Msg("Usage check: account lookup failed")
		return nil, nil, unavailable
	}
	if user == nil || !user.EmailVerified || user.APIKeyRotationRequired || user.Disabled {
		return nil, nil, invalid
	}
	scopedUsageReset(key.ID) // the row is fresh, thus the delta restarts
	setCachedAuth(keyHash, user, key, gen)
	return user, key, nil
}
