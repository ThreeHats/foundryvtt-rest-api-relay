package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/condition"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

const maxBatchOperations = 25

const batchOpTimeout = 30 * time.Second

// batchTotalBudget stops the batch before the server's 600s write timeout: the
// per-operation worst case is 25 x 30s. Remaining operations then fail locally.
// A variable so tests can shrink it.
var batchTotalBudget = 540 * time.Second

// maxBatchResultBytes is the limit for the sum of the module answers that one
// batch keeps. The batch holds each answer until it writes the response, thus
// without a limit 25 large answers stay in memory together. 32 MB is more than
// three times the 10 MB body limit of the other JSON routes, thus a batch of
// normal reads fits. A batch holds this size one time, and one more time while
// it encodes the response, thus some batches in parallel still fit in a 1 GB
// instance.
const maxBatchResultBytes = 32 << 20

// batchResultBudget is maxBatchResultBytes. A variable so tests can shrink it.
var batchResultBudget int64 = maxBatchResultBytes

type batchRequestBody struct {
	ClientID    string            `json:"clientId"`
	StopOnError bool              `json:"stopOnError"`
	Operations  []json.RawMessage `json:"operations"`
}

type batchResult struct {
	Type         string `json:"type"`
	Success      bool   `json:"success"`
	Skipped      bool   `json:"skipped,omitempty"`
	ConditionMet *bool  `json:"conditionMet,omitempty"`
	Error        string `json:"error,omitempty"`
	// Each value is the JSON of the module, not parsed: a parsed copy is some
	// times the size of its JSON.
	Data map[string]json.RawMessage `json:"data,omitempty"`
}

// Execute a batch of operations
//
// Accepts up to 25 operations and executes them SEQUENTIALLY over the same
// WebSocket tunnel — one message per operation, with the same action types
// as the single-call endpoints. Requires a scoped API key.
//
// An operation takes the parameter names of its single-call endpoint, with
// the exceptions below. As an example, a start-encounter operation sends its
// token UUIDs in `tokens`. A path parameter of the endpoint is a normal
// parameter of the operation: a get-table operation sends `tableId`.
//
// The relay sends the parameters of an operation to Foundry as they are. It
// does not do the conversions that the single-call endpoints do. Thus three
// rules apply to a batch only. First, create-canvas-document,
// update-canvas-document and delete-canvas-document need `className`, the
// Foundry document class: Token, Tile, Drawing, AmbientLight, AmbientSound,
// Note, MeasuredTemplate, Wall or Region. The endpoints get it from the
// `documentType` path segment. get-canvas-documents needs only
// `documentType`. Second, modify-hp takes the actor UUID in `uuid`, not in
// `actorId`. Third, each value must have its JSON type: the endpoints convert
// a string such as "5" or "true" to a number or a boolean, and a batch does
// not.
//
// A batch does not start a headless session. A batch for a world that is not
// connected gets a 404 response.
//
// Each operation passes the same three gates as its single-call endpoint:
// the scope of the key for the action, the endpoint allowlist and denylist of
// the key against the route that serves the action, and the per-action
// parameter policy. As an example, addToCombat on spawn-token needs
// encounter:manage. Only the failed operation fails, and the others continue.
// The relay refuses an action that has no route mapping, because it cannot
// check that action.
//
// A batch result holds JSON only. The relay refuses download-file,
// sheet-screenshot and scene-screenshot in a batch and does not send them to
// Foundry. Use GET /download, GET /sheet and GET /scene/image for these.
//
// NOT atomic: Foundry has no cross-document transactions, so earlier
// operations stay applied when a later one fails. Set stopOnError=true to
// skip the remaining operations after the first failure (the response
// reports them with skipped=true).
//
// Time budget: each operation gets up to 30 seconds. The whole batch gets
// 540 seconds, which fits inside the 600-second write timeout of the server.
// When the budget runs out, each remaining operation fails with a "batch
// time budget exceeded" error and does not go to Foundry.
//
// Result size: the results of one batch can hold 32 MB in total. The relay
// counts the size of each response that the module sends. An operation whose
// response does not fit in the remaining size fails with a "batch result
// budget exceeded" error, and its data is not in the batch response. Foundry
// has already run that operation: its change stays applied, and it counts as
// one API call. The failure is the same as each other failed operation: the
// operations that follow still run unless stopOnError is set, and a smaller
// response can still fit. To read a large result, use the single-call
// endpoint of the action. An operation that failed in Foundry does not get the
// budget error: it reports its own error, cut to 1024 bytes when its response
// does not fit.
//
// Disconnect: when the caller disconnects, the relay sends no more operations
// to Foundry. Foundry still runs the operation that it already received, and
// that change stays applied.
//
// Key check: the relay reads the API key again before each operation after
// the first. When the key is deleted, disabled or expired, or its permissions
// changed, the relay sends no more operations to Foundry. The response
// reports each remaining operation with skipped=true. The operations that
// Foundry already ran stay applied.
//
// Audit log: a batch writes one entry. Its action is `batch:` and then the
// action types that went to Foundry, in order and with commas between them,
// for example `batch:world-info,create`. A batch that sent no operation has
// the action `batch`.
//
// Usage metering: each operation that goes to Foundry counts as one API
// call against the monthly usage and the per-minute rate limit of the key. The batch
// request itself consumes one rate-limit token on the way in. The relay
// debits the other executed operations when the batch completes. The limits
// therefore gate the requests that follow the batch, not the batch in
// progress. The same is true for batches that run at the same time: each one
// pays only its one token until it completes.
//
// Known limitation on a multi-instance relay: the request forwarder reads
// clientId from the query string first. With no query clientId, it reads the
// first 1 MB of the body to find one. A body larger than 1 MB that names its
// clientId only in the body stays on the instance that received it. The target
// world can be connected to a different instance, and the batch then gets a
// 404 response. Send clientId as a query parameter on a large batch.
//
// Result shape: each results[i] carries ONE success flag. results[i].data
// is the response payload of the module without the transport envelope (type,
// requestId, success).
//
// Operations after the first may carry an optional `condition` object that
// gates execution on the result of the PREVIOUS operation:
// `{ "path": "paused", "op": "eq", "value": true }`. Supported operators:
// eq, ne, lt, lte, gt, gte, exists, not-exists, contains. `path` is a
// dot-separated lookup (numeric segments index arrays). Its root is the
// results[i].data object of the previous operation, exactly as the response
// reports it. Some actions nest their payload one level deeper under a
// `data` key (for example world-info), so their fields need a leading
// "data." segment: `data.paused`. A dot always divides two segments, thus a
// path cannot address a key that has a dot in its name.
//
// A false condition skips the operation (skipped=true, conditionMet=false)
// without counting it as a failure. When the previous operation failed or
// the batch skipped it, every operator except not-exists evaluates to
// false.
// @tag Utility
// @param {string} clientId [query,body] Client ID for the Foundry world
// @param {array} operations [body] Operations to execute in order: `[{ type, params, condition? }]` (you can also inline params next to type)
// @param {boolean} stopOnError [body] Skip remaining operations after the first failure (default false)
// @returns Per-operation results array plus succeeded/failed/skipped counts (conditional ops include conditionMet)
func batchHandler(manager *ws.ClientManager, pending *ws.PendingRequests, db *database.DB, scriptRuns *service.ScriptRunRecorder, recheck sseAuthRecheck) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Scoped keys only: the per-operation checks need a scope list. The route
		// group refuses each other caller first, thus this guard gives the same
		// answer as the group.
		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil || reqCtx.ScopedKey == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "A scoped API key is required for API calls. Create one from your dashboard.")
			return
		}

		var body batchRequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
			return
		}
		if len(body.Operations) == 0 {
			helpers.WriteError(w, http.StatusBadRequest, "'operations' is required (non-empty array)")
			return
		}
		if len(body.Operations) > maxBatchOperations {
			helpers.WriteError(w, http.StatusBadRequest,
				fmt.Sprintf("Too many operations: %d (max %d per batch)", len(body.Operations), maxBatchOperations))
			return
		}

		// An operation takes its parameters in the nested "params" object, inline
		// beside "type", or both. Inline keys win on conflict.
		type parsedOp struct {
			opType    string
			params    map[string]any
			condition *condition.Condition
		}
		ops := make([]parsedOp, 0, len(body.Operations))
		for i, raw := range body.Operations {
			var full map[string]any
			if err := json.Unmarshal(raw, &full); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Operation %d is not an object", i+1))
				return
			}
			opType, _ := full["type"].(string)
			if opType == "" {
				helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Operation %d requires a 'type'", i+1))
				return
			}
			params, isObject := full["params"].(map[string]any)
			if !isObject && full["params"] != nil {
				helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Operation %d: 'params' must be an object", i+1))
				return
			}

			var cond *condition.Condition
			if rawCond, present := full["condition"]; present {
				condMap, ok := rawCond.(map[string]any)
				if !ok {
					helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Operation %d: 'condition' must be an object", i+1))
					return
				}
				if i == 0 {
					helpers.WriteError(w, http.StatusBadRequest, "Operation 1 cannot have a 'condition' (there is no previous operation to evaluate it against)")
					return
				}
				cond = &condition.Condition{}
				if p, ok := condMap["path"].(string); ok {
					cond.Path = p
				}
				if o, ok := condMap["op"].(string); ok {
					cond.Op = o
				}
				if v, ok := condMap["value"]; ok {
					cond.Value = v
					cond.HasValue = true
				}
				if msg := cond.Validate(); msg != "" {
					helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Operation %d: %s", i+1, msg))
					return
				}
			}

			if params == nil {
				params = make(map[string]any)
			}
			for k, v := range full {
				if k == "type" || k == "params" || k == "condition" {
					continue
				}
				params[k] = v
			}
			ops = append(ops, parsedOp{opType: opType, params: params, condition: cond})
		}

		clientIDParam := body.ClientID
		if clientIDParam == "" {
			clientIDParam = r.URL.Query().Get("clientId")
		}
		clientID, resolved := helpers.ResolveClientID(w, r, manager, clientIDParam)
		if !resolved {
			return
		}
		// Recorded even for an offline client: the attempt is still auditable.
		reqCtx.AuditClientID = clientID
		reqCtx.AuditAction = "batch"

		client := manager.GetClient(clientID)
		if client == nil {
			helpers.WriteJSON(w, http.StatusNotFound, map[string]any{
				"error":    "Invalid client ID",
				"clientId": clientID,
				"message":  "No Foundry client connected with this ID.",
			})
			return
		}
		// As CreateAPIRoute does. ResolveClientID lets a client through that was
		// not connected at that moment. A world of a different account can
		// connect with this client ID before the read above, thus the owner
		// check runs again on the client that gets the operations.
		if client.APIKey() != reqCtx.MasterAPIKey {
			ev := log.Warn().Str("clientId", clientID).Str("keyPrefix", reqCtx.ScopedKey.KeyPrefix)
			if u, ok := reqCtx.GetUser(); ok {
				ev = ev.Int64("userId", u.ID)
			}
			ev.Msg("Cross-account clientId refused: the connected client belongs to a different account; batch refused")
			helpers.WriteError(w, http.StatusForbidden, "This API key is not authorized for this client ID")
			return
		}

		// As CreateAPIRoute does: the binding of the key for this client.
		injectedUserID := reqCtx.ScopedKey.UserIDForClient(clientID)

		scopes := reqCtx.ScopedKey.Scopes
		deadline := time.Now().Add(batchTotalBudget)

		results := make([]batchResult, len(ops))
		resultRoom := batchResultBudget
		succeeded, failed, skipped, executed := 0, 0, 0, 0
		sentTypes := make([]string, 0, len(ops))
		stopped := false
		disconnected := false
		// keyRefusal is the reason when the key no longer has the authority that
		// admitted the batch. sentSinceKeyCheck limits the check to one for each
		// operation that went to Foundry.
		keyRefusal := ""
		sentSinceKeyCheck := false
		ctx := r.Context()

		for i, op := range ops {
			results[i].Type = op.opType

			if !disconnected && ctx.Err() != nil {
				disconnected = true
			}
			// The single-call routes read the key on each request. A batch can run
			// for minutes, thus it reads the key again between operations.
			if keyRefusal == "" && sentSinceKeyCheck && recheck != nil && !disconnected {
				sentSinceKeyCheck = false
				keyRefusal = batchKeyRefusal(reqCtx, recheck, r, db)
			}
			if keyRefusal != "" {
				results[i].Skipped = true
				results[i].Error = "skipped: " + keyRefusal
				skipped++
				continue
			}
			if disconnected {
				results[i].Skipped = true
				results[i].Error = "skipped: the caller disconnected"
				skipped++
				continue
			}
			if stopped {
				results[i].Skipped = true
				results[i].Error = "skipped: an earlier operation failed and stopOnError is set"
				skipped++
				continue
			}

			// Tested against the previous operation's data, nil when that one failed or
			// was skipped. A false condition skips: no failure count, no stopOnError.
			if op.condition != nil {
				var prevData map[string]any
				if i > 0 && results[i-1].Success {
					prevData = parseResultData(results[i-1].Data)
				}
				met := op.condition.Evaluate(prevData)
				results[i].ConditionMet = &met
				if !met {
					results[i].Skipped = true
					results[i].Error = "skipped: condition not met"
					skipped++
					continue
				}
			}

			fail := func(msg string) {
				results[i].Error = msg
				failed++
				if body.StopOnError {
					stopped = true
				}
			}

			if err := validateTunnelAction(op.opType, reqCtx.ScopedKey); err != nil {
				fail(err.Error())
				continue
			}

			// The same registry CreateAPIRoute applies, so a parameter needing an extra
			// scope cannot slip through a batch.
			if msg := model.ValidateActionParams(op.opType, op.params, scopes); msg != "" {
				fail(msg)
				continue
			}

			remaining := time.Until(deadline)
			if remaining <= 0 {
				fail(fmt.Sprintf("batch time budget exceeded (%s for the whole batch): operation not sent", batchTotalBudget))
				continue
			}
			opTimeout := batchOpTimeout
			if remaining < opTimeout {
				opTimeout = remaining
			}

			executed++
			sentTypes = append(sentTypes, op.opType)
			sentSinceKeyCheck = true
			// A script in a batch must leave the trace of its single-call route:
			// the owner notification, the event log row and the burst count.
			sent := func() {
				scriptRuns.RecordAsync(scriptRunOf(op.opType, reqCtx, clientID, op.params))
			}
			data, size, err := executeTunnelActionWithTimeout(ctx, pending, client, clientID, scopes, injectedUserID, op.opType, op.params, opTimeout, resultRoom, sent)
			if err != nil {
				fail(err.Error())
				continue
			}
			resultRoom -= size
			results[i].Success = true
			results[i].Data = data
			succeeded++
		}

		// One audit row covers the batch, thus the row names each action that
		// went to Foundry, in order. Only a known action goes there, so the caller
		// cannot put free text into the row.
		if len(sentTypes) > 0 {
			reqCtx.AuditAction = "batch:" + strings.Join(sentTypes, ",")
		}

		// The middleware counted the HTTP request; count the rest of the operations.
		appmw.RecordBatchedCalls(r, db, executed-1)

		log.Info().
			Str("clientId", clientID).
			Int("operations", len(ops)).
			Int("executed", executed).
			Int("succeeded", succeeded).
			Int("failed", failed).
			Int("skipped", skipped).
			Msg("Batch executed")

		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"clientId":  clientID,
			"results":   results,
			"succeeded": succeeded,
			"failed":    failed,
			"skipped":   skipped,
			"stopped":   stopped,
		})
	}
}

// batchKeyRefusal runs the auth of the batch request again. It gives the
// reason to stop the batch, or "" while the key holds the same authority. The
// check reads the auth cache as each request does, thus it costs one database
// read at most for each cache lifetime. Only a refusal of the credential stops
// the batch. A usage limit does not, because the limits gate the requests that
// follow a batch, and a server error does not, because a short database fault
// must not end a batch.
func batchKeyRefusal(admitted *helpers.RequestContext, recheck sseAuthRecheck, r *http.Request, db *database.DB) string {
	now, status := recheck(r)
	if now == nil {
		switch status {
		case http.StatusUnauthorized, http.StatusForbidden:
			return "the API key is no longer valid"
		case http.StatusTooManyRequests:
			return batchKeyChangeAtLimit(admitted, db)
		}
		return ""
	}
	if sseAuthorityChange(admitted, now) != "" {
		return "the permissions of the API key changed"
	}
	return ""
}

// batchKeyChangeAtLimit is the key check for a key at its monthly limit. The
// auth answers 429 for such a key and gives no key state, thus a change of
// the key would stay hidden until the batch ends. The limit itself does not
// stop the batch, so this function reads the key row and compares the
// authority. It costs one database read for each operation, and only while
// the key is at its limit.
func batchKeyChangeAtLimit(admitted *helpers.RequestContext, db *database.DB) string {
	if db == nil || admitted.ScopedKey == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	key, err := db.ApiKeyStore().FindByID(ctx, admitted.ScopedKey.ID)
	if err != nil {
		return ""
	}
	if key == nil || !key.Enabled || key.IsExpired() {
		return "the API key is no longer valid"
	}
	// The same fields, from the same getters, as the auth middleware puts in
	// the request context.
	now := &helpers.RequestContext{
		MasterAPIKey: admitted.MasterAPIKey,
		ScopedKey: &helpers.ScopedKeyInfo{
			ID:                key.ID,
			ScopedClientID:    key.ScopedClientID.String,
			ScopedClientIDs:   key.GetScopedClientIDs(),
			ScopedUserID:      key.ScopedUserID.String,
			ScopedUserIDs:     key.GetScopedUserIDs(),
			Scopes:            key.GetScopes(),
			EndpointAllowlist: key.GetEndpointAllowlist(),
			EndpointDenylist:  key.GetEndpointDenylist(),
		},
	}
	if sseAuthorityChange(admitted, now) != "" {
		return "the permissions of the API key changed"
	}
	return ""
}

// batchBinaryActions maps each action whose answer is a file or an image to
// its single-call route. The relay turns such an answer into bytes, and a batch
// result holds JSON only. The batch refuses these actions before the send, thus
// the module does not do work that the caller cannot get.
var batchBinaryActions = map[string]string{
	"download-file":    "GET /download",
	"sheet-screenshot": "GET /sheet",
	"scene-screenshot": "GET /scene/image",
}

// validateTunnelAction applies the router's three gates per operation: the
// action is known and tunnelable, the key holds its scope, and the key's
// endpoint policy permits the serving route. The HTTP path check only ever sees
// "/batch", so this is the sole place that policy can apply.
func validateTunnelAction(action string, sk *helpers.ScopedKeyInfo) error {
	requiredScope, known := model.ScopeForAction(action)
	if !known || !ws.PendingRequestTypes[action] {
		return fmt.Errorf("unknown action type: %s", action)
	}
	if route, binary := batchBinaryActions[action]; binary {
		return fmt.Errorf("action '%s' returns a file or an image, and a batch result holds JSON only. Use %s", action, route)
	}
	if sk == nil {
		return fmt.Errorf("no scoped key on the request")
	}
	if !model.HasScope(sk.Scopes, requiredScope) {
		return fmt.Errorf("missing required scope '%s' for action '%s'", requiredScope, action)
	}
	path, hasPath := model.RoutePathForAction(action)
	if !hasPath {
		// With no route mapping the endpoint policy cannot apply, so refuse.
		return fmt.Errorf("action '%s' has no endpoint mapping and cannot run in a batch", action)
	}
	if !sk.EndpointPermitted(path) {
		return fmt.Errorf("this API key is not permitted to call %s (action '%s')", path, action)
	}
	return nil
}

// executeTunnelActionWithTimeout returns the module's payload with the transport
// envelope (relay requestId, "<type>-result" marker, transport success flag)
// stripped, and the size of the answer. A module-reported error comes back as
// an error. An answer larger than resultRoom is an error too, and the function
// does not keep it: it reads only whether the module reported a failure. sent runs when the module has the request, as
// AfterForward does on an HTTP route.
func executeTunnelActionWithTimeout(
	ctx context.Context,
	pending *ws.PendingRequests,
	client *ws.Client,
	clientID string,
	scopes []string,
	injectedUserID string,
	opType string,
	params map[string]any,
	timeout time.Duration,
	resultRoom int64,
	sent func(),
) (map[string]json.RawMessage, int64, error) {
	if client.NeedsNewerModule(opType) {
		return nil, 0, errors.New(ws.ModuleTooOldMessage)
	}
	requestID := ws.NewRequestID(opType)

	responseCh := make(chan *ws.WSResponse, 1)
	if !pending.Store(requestID, &ws.PendingRequest{
		ResponseCh: responseCh,
		Type:       opType,
		ClientID:   clientID,
		Timestamp:  time.Now(),
		MaxAge:     timeout + 10*time.Second,
	}) {
		return nil, 0, fmt.Errorf("internal error: request ID collision")
	}

	payload := make(map[string]any, len(params)+4)
	maps.Copy(payload, params)
	model.NormalizeActionParams(opType, payload)
	payload["type"] = opType
	payload["requestId"] = requestID
	if injectedUserID != "" {
		payload["userId"] = injectedUserID
	}
	// /batch requires a scoped key, thus _scopes is always set.
	model.StampScopes(payload, scopes)
	if _, ok := payload["data"]; !ok {
		payload["data"] = map[string]any{}
	}

	if !client.Send(payload) {
		pending.Delete(requestID)
		return nil, 0, fmt.Errorf("failed to send request to Foundry client")
	}
	sent()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		pending.Delete(requestID)
		return nil, 0, fmt.Errorf("the caller disconnected")
	case resp := <-responseCh:
		if resp == nil {
			return nil, 0, fmt.Errorf("request timed out")
		}
		raw := resp.RawData
		if raw != nil {
			if resp.Data != nil {
				if _, isBinary := resp.Data["_contentType"]; isBinary {
					return nil, 0, fmt.Errorf("binary responses are not supported in batch operations")
				}
			}
		} else if resp.Data != nil {
			// An answer that the relay made itself, for example a timeout. The
			// encode gives it a size and the same path as a module answer.
			encoded, err := json.Marshal(resp.Data)
			if err != nil {
				return nil, 0, fmt.Errorf("failed to parse response: %s", err)
			}
			raw = encoded
		}
		size := int64(len(raw))
		if size > resultRoom {
			// The batch does not keep this answer. An operation that failed in
			// Foundry still reports that failure, because the budget error
			// tells the caller that Foundry ran the operation. Only the two
			// failure fields are read, and the error text is cut, thus the
			// batch keeps a short text and not the answer.
			var failure struct {
				Error   json.RawMessage `json:"error"`
				Success json.RawMessage `json:"success"`
			}
			if raw != nil && json.Unmarshal(raw, &failure) == nil {
				if errMsg := rawJSONString(failure.Error); errMsg != "" {
					return nil, 0, fmt.Errorf("%s", cutOversizeError(errMsg))
				}
				if ok, isBool := rawJSONBool(failure.Success); isBool && !ok {
					return nil, 0, fmt.Errorf("operation reported failure")
				}
			}
			return nil, 0, fmt.Errorf(
				"batch result budget exceeded (%d MB for the results of the whole batch): the response of this operation is %d bytes and %d bytes remain",
				maxBatchResultBytes>>20, size, max(resultRoom, 0))
		}
		// Only the top level is parsed. Each value stays as the JSON of the
		// module.
		var result map[string]json.RawMessage
		if raw != nil {
			if err := json.Unmarshal(raw, &result); err != nil {
				return nil, 0, fmt.Errorf("failed to parse response: %s", err)
			}
		}
		if result == nil {
			result = map[string]json.RawMessage{}
		}
		if errMsg := rawJSONString(result["error"]); errMsg != "" {
			return nil, 0, fmt.Errorf("%s", errMsg)
		}
		successVal, successIsBool := rawJSONBool(result["success"])
		if successIsBool && !successVal {
			return nil, 0, fmt.Errorf("operation reported failure")
		}
		delete(result, "requestId")
		if rawJSONString(result["type"]) == opType+"-result" {
			delete(result, "type")
		}
		if successIsBool {
			delete(result, "success")
		}
		return result, size, nil
	case <-timer.C:
		pending.Delete(requestID)
		return nil, 0, fmt.Errorf("request timed out")
	}
}

// maxOversizeErrorBytes is the length that the batch keeps of the error text
// of an answer that does not fit in the result budget.
const maxOversizeErrorBytes = 1024

// cutOversizeError cuts s to maxOversizeErrorBytes, at a character boundary.
func cutOversizeError(s string) string {
	if len(s) <= maxOversizeErrorBytes {
		return s
	}
	return strings.ToValidUTF8(s[:maxOversizeErrorBytes], "") + "…"
}

// rawJSONString gives the string that raw holds, or "" when raw is not a JSON
// string.
func rawJSONString(raw json.RawMessage) string {
	if len(raw) == 0 || raw[0] != '"' {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return ""
	}
	return s
}

// rawJSONBool gives the boolean that raw holds. ok is false when raw is not a
// JSON boolean.
func rawJSONBool(raw json.RawMessage) (value, ok bool) {
	switch string(raw) {
	case "true":
		return true, true
	case "false":
		return false, true
	}
	return false, false
}

// parseResultData gives the kept data of an operation as parsed values, for a
// condition. The batch keeps the data unparsed, thus only an operation that a
// condition reads pays for the parse.
func parseResultData(data map[string]json.RawMessage) map[string]any {
	parsed := make(map[string]any, len(data))
	for k, raw := range data {
		var v any
		if err := json.Unmarshal(raw, &v); err == nil {
			parsed[k] = v
		}
	}
	return parsed
}
