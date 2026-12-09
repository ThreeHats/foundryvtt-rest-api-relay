package ws

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/rs/zerolog/log"
)

// HeadlessAutoStarter is an interface here to avoid an import cycle with the
// worker package. The server wires the real *worker.HeadlessManager.
type HeadlessAutoStarter interface {
	// Blocks until the new client connects or the attempt times out.
	AutoStartForKnownClient(ctx context.Context, userID int64, clientID string) (string, error)
}

type rateBucket struct {
	count       int
	windowStart time.Time
}

var (
	rateBuckets        = make(map[int64]*rateBucket) // KnownClient row ID → bucket
	rateBucketsMu      sync.Mutex
	rateBucketsSweptAt time.Time
)

// pruneRateBucketsLocked is the only cleanup of this map, so a deleted
// KnownClient's bucket expires within the hour and the next sweep drops it.
// Call with rateBucketsMu held.
func pruneRateBucketsLocked(now time.Time) {
	for id, b := range rateBuckets {
		if now.Sub(b.windowStart) > time.Hour {
			delete(rateBuckets, id)
		}
	}
	rateBucketsSweptAt = now
}

// checkRemoteRequestRate counts the request when it passes, and sweeps expired
// buckets at most once every 10 minutes.
func checkRemoteRequestRate(worldID int64, limitPerHour int) bool {
	rateBucketsMu.Lock()
	defer rateBucketsMu.Unlock()

	now := time.Now()
	if now.Sub(rateBucketsSweptAt) > 10*time.Minute {
		pruneRateBucketsLocked(now)
	}

	bucket, ok := rateBuckets[worldID]
	if !ok || now.Sub(bucket.windowStart) > time.Hour {
		rateBuckets[worldID] = &rateBucket{count: 1, windowStart: now}
		return true
	}
	if bucket.count >= limitPerHour {
		return false
	}
	bucket.count++
	return true
}

// An interface, not the concrete type, to avoid an import cycle with service.
type RemoteRequestBatcherInterface interface {
	Add(userID int64, sourceTokenID int64, targetClientID, action, tokenName string, success bool)
}

type RemoteRequestConfig struct {
	Manager  *ClientManager
	Pending  *PendingRequests
	DB       *database.DB
	Headless HeadlessAutoStarter           // may be nil if headless is disabled
	Batcher  RemoteRequestBatcherInterface // it can be nil, and the handler then sends no notification
	// Nil on a single instance, or when Redis is unavailable. sourceAccount is
	// the account of the source socket. The peer compares it with the account
	// of the target socket, which only the peer can see.
	ForwardToInstance func(ctx context.Context, instanceID, sourceAccount, targetClientID, action string, payload map[string]any) (map[string]any, error)
}

// SameAccount tells if the socket that holds a client ID now belongs to
// sourceAccount. A KnownClient row does not prove that: a client ID is not
// unique to one account, thus the row and the live socket can have different
// owners. An empty account matches nothing.
func SameAccount(sourceAccount string, target *Client) bool {
	return sourceAccount != "" && target != nil && target.APIKey() == sourceAccount
}

// RegisterRemoteRequestHandler installs the WS message handler for the
// `remote-request` action. This is the cross-world tunnel: a connected
// Foundry module (source) asks the relay to invoke an action on another
// Foundry module (target) of the same account. The allowedTargetClients and
// the remoteScopes of the source connection token gate the action.
//
// @ws-type    remote-request
// @ws-result  remote-response
// @ws-summary Invoke any supported action on a remote Foundry world via the relay tunnel
// @ws-description The source connection token must list the target in allowedTargetClients
// @ws-description and hold the required scope in remoteScopes. Configure these in the
// @ws-description dashboard → Connections → Edit browser.
// @ws-description The relay works on at most 100 requests of one source world at the same time.
// @ws-description It refuses each request above that limit with an error.
// @ws-note    A Foundry module connection token is mandatory. The relay refuses an API key client
// @ws-send targetClientId     {string}  required  Client ID of the target world (must be in allowedTargetClients)
// @ws-send action             {string}  required  Action to invoke on the target (e.g. create-user, entity, search)
// @ws-send payload            {object}  optional  Action payload for the target module. The relay removes the userId and the _scopes that the caller sent, then adds the granted remoteScopes of the source world as _scopes
// @ws-send autoStartIfOffline {boolean} optional  Start a headless session if the target is offline (requires autoStartOnRemoteRequest enabled for that world)
// @ws-recv success            {boolean} required  Whether the action succeeded
// @ws-recv data               {object}  optional  Response data from the target module (present on success)
// @ws-recv error              {string}  optional  Error message for an action that failed, or that the relay refused
//
// Wire format:
//
//	source → relay
//	{
//	  "type": "remote-request",
//	  "requestId": "src_1234",
//	  "targetClientId": "fvtt_target_world",
//	  "action": "create-user",
//	  "payload": { ... },
//	  "autoStartIfOffline": true
//	}
//
//	relay → source (eventually)
//	{
//	  "type": "remote-response",
//	  "requestId": "src_1234",
//	  "success": true,
//	  "data": { ... }
//	}
func RegisterRemoteRequestHandler(cfg RemoteRequestConfig) {
	if cfg.Manager == nil || cfg.Pending == nil || cfg.DB == nil {
		log.Warn().Msg("RegisterRemoteRequestHandler got an incomplete config. Skipping")
		return
	}

	cfg.Manager.OnMessageType("remote-request", func(sourceClient *Client, data map[string]any) {
		dispatchRemoteRequest(cfg, sourceClient, data)
	})

	log.Info().Msg("Registered remote-request handler")
}

// maxRemoteRequestsInFlight is the number of remote-requests of one source
// world that the relay works on at the same time. Each one holds a goroutine
// and a pending entry for up to two minutes, and the hourly limit of a world
// is off by default. The value is the same as the limit of one /ws/api
// connection.
const maxRemoteRequestsInFlight = 100

var (
	remoteInFlightMu sync.Mutex
	remoteInFlight   = make(map[string]int) // account + NUL + source client ID -> requests in flight
)

// acquireRemoteRequestSlot takes one in-flight slot of the source world. ok is
// false when the world is at maxRemoteRequestsInFlight. Call release one time
// when the request ends.
func acquireRemoteRequestSlot(source *Client) (release func(), ok bool) {
	key := source.APIKey() + "\x00" + source.ID()
	remoteInFlightMu.Lock()
	defer remoteInFlightMu.Unlock()
	if remoteInFlight[key] >= maxRemoteRequestsInFlight {
		return nil, false
	}
	remoteInFlight[key]++
	return func() {
		remoteInFlightMu.Lock()
		defer remoteInFlightMu.Unlock()
		if remoteInFlight[key] <= 1 {
			delete(remoteInFlight, key)
			return
		}
		remoteInFlight[key]--
	}, true
}

// maxRemoteFailureLogRows is the number of log rows that one source world can
// write in one minute for requests that failed. A request that the relay
// refuses ends in some milliseconds, thus the in-flight limit does not slow a
// flood of them, and each one would write a row.
const maxRemoteFailureLogRows = 60

var (
	remoteFailureLogMu sync.Mutex
	remoteFailureLog   = make(map[string]*rateBucket) // account + NUL + source client ID -> rows in this minute
)

// allowRemoteFailureLogRow counts one log row of a failed request of the
// source world. It gives false when the world is at maxRemoteFailureLogRows
// for this minute.
func allowRemoteFailureLogRow(source *Client, now time.Time) bool {
	key := source.APIKey() + "\x00" + source.ID()
	remoteFailureLogMu.Lock()
	defer remoteFailureLogMu.Unlock()
	bucket, ok := remoteFailureLog[key]
	if !ok || now.Sub(bucket.windowStart) > time.Minute {
		// The only cleanup of the map. A world that stops leaves one entry until
		// the map is large.
		if len(remoteFailureLog) > 1024 {
			for k, b := range remoteFailureLog {
				if now.Sub(b.windowStart) > time.Minute {
					delete(remoteFailureLog, k)
				}
			}
		}
		remoteFailureLog[key] = &rateBucket{count: 1, windowStart: now}
		return true
	}
	if bucket.count >= maxRemoteFailureLogRows {
		return false
	}
	bucket.count++
	return true
}

// dispatchRemoteRequest starts the work on one remote-request frame. It runs
// in the read loop of the source, thus it must not block. A frame above the
// in-flight limit gets a refusal and no log row: a flood must not cost a
// goroutine or a database write for each frame. A refusal under that limit
// writes a row only while allowRemoteFailureLogRow permits it.
func dispatchRemoteRequest(cfg RemoteRequestConfig, source *Client, data map[string]any) {
	release, ok := acquireRemoteRequestSlot(source)
	if !ok {
		requestID, _ := data["requestId"].(string)
		source.Send(map[string]any{
			"type":      "remote-response",
			"requestId": requestID,
			"success":   false,
			"error":     fmt.Sprintf("too many remote requests in flight (limit %d); try again shortly", maxRemoteRequestsInFlight),
		})
		return
	}
	go func() {
		defer release()
		handleRemoteRequest(cfg, source, data)
	}()
}

func handleRemoteRequest(cfg RemoteRequestConfig, source *Client, data map[string]any) {
	sourceRequestID, _ := data["requestId"].(string)
	targetClientID, _ := data["targetClientId"].(string)
	action, _ := data["action"].(string)
	payload, _ := data["payload"].(map[string]any)
	autoStart, _ := data["autoStartIfOffline"].(bool)

	respond := func(success bool, errMsg string, result map[string]any) {
		out := map[string]any{
			"type":      "remote-response",
			"requestId": sourceRequestID,
			"success":   success,
		}
		if errMsg != "" {
			out["error"] = errMsg
		}
		if result != nil {
			out["data"] = result
		}
		source.Send(out)
	}

	logEntry := &model.RemoteRequestLog{
		SourceClientID: source.ID(),
		SourceTokenID:  source.ConnectionTokenID(),
		TargetClientID: targetClientID,
		Action:         action,
	}
	if ip := source.IPAddress(); ip != "" {
		logEntry.SourceIP = sql.NullString{String: ip, Valid: true}
	}
	// Filled in after the source token is read; finishLog needs it.
	var tokenName string

	finishLog := func(success bool, errMsg string) {
		logEntry.Success = model.LooseBool(success)
		if errMsg != "" {
			logEntry.ErrorMessage = sql.NullString{String: errMsg, Valid: true}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		// Unconfigured settings default to logging on.
		if !success && !allowRemoteFailureLogRow(source, time.Now()) {
			// No row: the world wrote its rows of failed requests for this minute.
		} else if logEntry.UserID != 0 {
			settings, _ := cfg.DB.NotificationSettingsStore().FindByUser(ctx, logEntry.UserID)
			if settings == nil || settings.LogCrossWorldRequests {
				_ = cfg.DB.RemoteRequestLogStore().Create(ctx, logEntry)
			}
		} else {
			_ = cfg.DB.RemoteRequestLogStore().Create(ctx, logEntry)
		}

		if cfg.Batcher != nil && logEntry.UserID != 0 {
			cfg.Batcher.Add(logEntry.UserID, logEntry.SourceTokenID, targetClientID, action, tokenName, success)
		}
	}

	if sourceRequestID == "" || targetClientID == "" || action == "" {
		respond(false, "missing required fields: requestId, targetClientId, action", nil)
		finishLog(false, "missing required fields")
		return
	}

	sourceTokenID := source.ConnectionTokenID()
	if sourceTokenID == 0 {
		respond(false, "remote-request requires a connection-token-authenticated source", nil)
		finishLog(false, "no connection token")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	sourceToken, err := cfg.DB.ConnectionTokenStore().FindByID(ctx, sourceTokenID)
	if err != nil || sourceToken == nil {
		respond(false, "source token not found", nil)
		finishLog(false, "source token not found")
		return
	}
	logEntry.UserID = sourceToken.UserID
	tokenName = sourceToken.Name

	// The tunnel reads its whole authorization from the claimed clientId, thus
	// a token paired to one world must not act as another. An empty ClientID is
	// a headless or a pre-pairing token and stays permitted.
	if sourceToken.ClientID != "" && sourceToken.ClientID != source.ID() {
		respond(false, "connection token is not paired with this client ID", nil)
		finishLog(false, "token/clientId mismatch")
		return
	}

	// Cross-world permissions are world-level, so they live on KnownClient.
	sourceKC, kcErr := cfg.DB.KnownClientStore().FindByClientID(ctx, sourceToken.UserID, source.ID())
	if kcErr != nil || sourceKC == nil {
		respond(false, "source world not registered", nil)
		finishLog(false, "source world not found")
		return
	}

	// A world never targets itself: a wildcard "*" allow-list would otherwise
	// let CanTarget match the source's own clientId.
	if targetClientID == source.ID() {
		respond(false, "cannot send a remote request to the source world itself", nil)
		finishLog(false, "self-target rejected")
		return
	}

	if !sourceKC.CanTarget(targetClientID) {
		respond(false, fmt.Sprintf("target %q not in allowed clients for this world", targetClientID), nil)
		finishLog(false, "target not in allow list")
		return
	}

	requiredScope, known := model.ScopeForAction(action)
	if !known {
		respond(false, fmt.Sprintf("action %q is not exposed via remote-request", action), nil)
		finishLog(false, "unknown action")
		return
	}
	if !sourceKC.HasRemoteScope(requiredScope) {
		respond(false, fmt.Sprintf("scope %q not granted to source world", requiredScope), nil)
		finishLog(false, "scope not granted")
		return
	}

	// The fourth dispatcher applies the same parameter registry as HTTP,
	// POST /batch and /ws/api. Without it the resource caps and the script
	// blocklist hold on three transports out of four.
	if payload == nil {
		payload = map[string]any{}
	}
	if denied := model.ValidateActionParams(action, payload, sourceKC.GetRemoteScopes()); denied != "" {
		respond(false, denied, nil)
		finishLog(false, denied)
		return
	}
	model.NormalizeActionParams(action, payload)

	if sourceKC.RemoteRequestsPerHour > 0 {
		if !checkRemoteRequestRate(sourceKC.ID, sourceKC.RemoteRequestsPerHour) {
			respond(false, fmt.Sprintf("remote-request rate limit exceeded (%d/hour)", sourceKC.RemoteRequestsPerHour), nil)
			finishLog(false, "rate limited")
			return
		}
	}

	// The target must belong to the same account. Re-fetch the source token to
	// catch a revocation since the first read.
	freshToken, ftErr := cfg.DB.ConnectionTokenStore().FindByID(ctx, sourceTokenID)
	if ftErr != nil || freshToken == nil {
		respond(false, "source token not found or revoked", nil)
		finishLog(false, "source token revoked")
		return
	}
	known2, err := cfg.DB.KnownClientStore().FindByClientID(ctx, freshToken.UserID, targetClientID)
	if err != nil || known2 == nil {
		respond(false, "target not owned by source account", nil)
		finishLog(false, "target not owned")
		return
	}

	// The tunnel runs on the target world's GM connection, so the caller's own
	// authority markers must go: strip _scopes and userId, then stamp the source
	// world's remoteScopes. The target module enforces these exactly as it does a
	// scoped API key's _scopes (see handler/helpers/route.go, handler/batch.go).
	delete(payload, "userId")
	model.StampScopes(payload, sourceKC.GetRemoteScopes())

	target := cfg.Manager.GetClient(targetClientID)
	if target == nil {
		if remoteInstance := cfg.Manager.GetClientRemoteInstance(ctx, targetClientID); remoteInstance != "" && cfg.ForwardToInstance != nil {
			log.Info().
				Str("sourceClient", source.ID()).
				Str("targetClient", targetClientID).
				Str("remoteInstance", remoteInstance).
				Msg("Forwarding remote-request to peer instance")
			fwdCtx, fwdCancel := context.WithTimeout(context.Background(), 60*time.Second)
			result, err := cfg.ForwardToInstance(fwdCtx, remoteInstance, source.APIKey(), targetClientID, action, payload)
			fwdCancel()
			if err != nil {
				respond(false, fmt.Sprintf("cross-instance forward failed: %s", err), nil)
				finishLog(false, "cross-instance forward failed")
			} else {
				if errMsg, ok := result["error"].(string); ok && errMsg != "" {
					respond(false, errMsg, nil)
					finishLog(false, errMsg)
				} else {
					respond(true, "", result)
					finishLog(true, "")
				}
			}
			return
		}

		if !autoStart {
			respond(false, "target offline; set autoStartIfOffline:true to start a headless session", nil)
			finishLog(false, "target offline")
			return
		}
		if !bool(known2.AutoStartOnRemoteRequest) {
			respond(false, "target offline; auto-start not enabled for this clientId", nil)
			finishLog(false, "auto-start disabled")
			return
		}
		if cfg.Headless == nil {
			respond(false, "target offline; headless worker not available on this instance", nil)
			finishLog(false, "headless unavailable")
			return
		}

		log.Info().
			Str("sourceClient", source.ID()).
			Str("targetClient", targetClientID).
			Msg("Auto-starting headless for remote-request")

		startCtx, startCancel := context.WithTimeout(context.Background(), 60*time.Second)
		_, err := cfg.Headless.AutoStartForKnownClient(startCtx, sourceToken.UserID, targetClientID)
		startCancel()
		if err != nil {
			errMsg := fmt.Sprintf("auto-start failed: %s", err)
			respond(false, errMsg, nil)
			finishLog(false, errMsg)
			return
		}

		target = cfg.Manager.GetClient(targetClientID)
		if target == nil {
			respond(false, "auto-start succeeded but target still not connected", nil)
			finishLog(false, "auto-start race")
			return
		}
	}

	// The KnownClient check above reads the database. This check reads the
	// socket that gets the request.
	if !SameAccount(source.APIKey(), target) {
		log.Warn().
			Str("sourceClient", source.ID()).
			Str("targetClient", targetClientID).
			Int64("userId", sourceToken.UserID).
			Msg("Remote-request refused: the connected target belongs to a different account")
		respond(false, "target not owned by source account", nil)
		finishLog(false, "target connected for a different account")
		return
	}

	if target.NeedsNewerModule(action) {
		respond(false, ModuleTooOldMessage, nil)
		finishLog(false, "target module too old")
		return
	}

	// A fresh relay-internal requestId, so the source's id cannot collide.
	relayRequestID := NewRequestID(action)

	responseCh := make(chan *WSResponse, 1)
	if !cfg.Pending.Store(relayRequestID, &PendingRequest{
		ResponseCh: responseCh,
		Type:       action,
		ClientID:   target.ID(),
		Timestamp:  time.Now(),
		MaxAge:     90 * time.Second,
	}) {
		respond(false, "internal error: request ID collision", nil)
		finishLog(false, "request ID collision")
		return
	}

	msg := make(map[string]any, len(payload)+2)
	maps.Copy(msg, payload)
	msg["type"] = action
	msg["requestId"] = relayRequestID

	if !target.Send(msg) {
		cfg.Pending.Delete(relayRequestID)
		respond(false, "failed to send action to target", nil)
		finishLog(false, "send failed")
		return
	}

	select {
	case resp := <-responseCh:
		if resp == nil {
			respond(false, "no response from target", nil)
			finishLog(false, "no response")
			return
		}
		var result map[string]any
		if resp.RawData != nil {
			if err := json.Unmarshal(resp.RawData, &result); err != nil {
				respond(false, fmt.Sprintf("failed to parse target response: %s", err), nil)
				finishLog(false, "parse error")
				return
			}
		} else if resp.Data != nil {
			result = resp.Data
		}

		if errMsg, ok := result["error"].(string); ok && errMsg != "" {
			respond(false, errMsg, nil)
			finishLog(false, errMsg)
			return
		}

		// Strip the relay-internal requestId so the source can match its own.
		delete(result, "requestId")
		respond(true, "", result)
		finishLog(true, "")

	case <-time.After(60 * time.Second):
		cfg.Pending.Delete(relayRequestID)
		respond(false, "request timed out", nil)
		finishLog(false, "timeout")
	}
}
