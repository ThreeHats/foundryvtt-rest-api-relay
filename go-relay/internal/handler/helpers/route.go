package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

type APIRouteConfig struct {
	Type           string
	RequiredParams []ParamDef
	OptionalParams []ParamDef
	Timeout        time.Duration // Default: 10s

	ValidateParams func(params Params, r *http.Request) (map[string]any, bool)

	// Nil sends params directly.
	BuildPayload func(params Params, r *http.Request) map[string]any

	BuildPendingRequest func(params Params) *ws.PendingRequest

	// Runs in a goroutine once the WS message is away, for side effects such as a
	// notification. Nothing mutates reqCtx or params after this point.
	AfterForward func(reqCtx *RequestContext, clientID string, params Params)
}

type RequestContext struct {
	User               any // *model.User
	MasterAPIKey       string
	ScopedKey          *ScopedKeyInfo
	SubscriptionStatus string
	IsSessionAuth      bool // true when authenticated via Bearer session token

	// CreateAPIRoute fills these in once a tunneled call resolves its target and
	// action, so the upstream audit middleware can read them. Empty for a
	// relay-local route.
	AuditClientID string
	AuditAction   string
}

type ScopedKeyInfo struct {
	ID                int64
	KeyPrefix         string            // first 8 chars of the raw key, safe to log
	ScopedClientID    string            // one allowed client. Use ScopedClientIDs for more than one
	ScopedClientIDs   []string          // multi-client scoping
	ScopedUserID      string            // userId for all clients. Use ScopedUserIDs for a per-client userId
	ScopedUserIDs     map[string]string // per-client userId: clientId → userId
	Scopes            []string          // parsed scope list. nil means no scopes, thus deny all
	MonthlyLimit      int64             // 0 when MonthlyLimitSet is false
	MonthlyLimitSet   bool              // true if this key has a MonthlyLimit configured
	RequestsThisMonth int               // snapshot from auth time. The approach alerts use it
	EndpointAllowlist []string          // optional endpoint patterns. If it is not empty, only these paths pass
	EndpointDenylist  []string          // optional endpoint patterns. A match always fails
}

// EndpointPermitted: a deny wins, empty lists restrict nothing, and a master key
// never reaches here because its ScopedKey is nil.
func (s *ScopedKeyInfo) EndpointPermitted(paths ...string) bool {
	return model.EndpointPermittedAny(paths, s.EndpointAllowlist, s.EndpointDenylist)
}

// HasScope: an empty scope list means NO scopes, so every request fails.
func (s *ScopedKeyInfo) HasScope(scope string) bool {
	if len(s.Scopes) == 0 {
		return false
	}
	return slices.Contains(s.Scopes, scope)
}

// CanAccessClient prefers the plural allowlist; the singular branch is only a
// guard, since the auth middleware copies one into the other. No restriction
// means every client.
func (s *ScopedKeyInfo) CanAccessClient(clientID string) bool {
	if len(s.ScopedClientIDs) > 0 {
		return slices.Contains(s.ScopedClientIDs, clientID)
	}
	if s.ScopedClientID != "" {
		return clientID == s.ScopedClientID
	}
	return true
}

func (s *ScopedKeyInfo) HasClientRestrictions() bool {
	return len(s.ScopedClientIDs) > 0 || s.ScopedClientID != ""
}

// IsUserBound: the key runs its requests as a Foundry user, not as GM.
func (s *ScopedKeyInfo) IsUserBound() bool {
	return s.ScopedUserID != "" || len(s.ScopedUserIDs) > 0
}

// UserIDForClient returns the userId to stamp on requests to this client. An
// empty result means that the key has no user binding for this client, and the
// request runs at GM level.
//
// A per-client map wins over the single binding. A client with no entry in the
// map has no binding, as in 3.x: the key runs at GM level there, and it does
// not use the single binding. The scopes and the client list of the key still
// apply. The dashboard form does not make such a key: it asks for a user for
// each world of the key.
func (s *ScopedKeyInfo) UserIDForClient(clientID string) string {
	if s == nil {
		return ""
	}
	if len(s.ScopedUserIDs) > 0 {
		return s.ScopedUserIDs[clientID]
	}
	return s.ScopedUserID
}

func (c *RequestContext) GetUser() (*model.User, bool) {
	if c == nil {
		return nil, false
	}
	u, ok := c.User.(*model.User)
	return u, ok && u != nil
}

// AutoStartFunc attempts a headless start for targetClientID, returning the new
// clientID or "". An empty target is a no-op.
var AutoStartFunc func(reqCtx *RequestContext, targetClientID string) string

// HoldClientActivity keeps the headless session of a world alive while an
// upload to it is open. It gives the release function. The server sets it when
// headless sessions are on. Use HoldActivity, which is safe when it is nil.
var HoldClientActivity func(clientID string) (release func())

// MarkClientActivity resets the inactivity timer of the headless session of a
// world. The server sets it when headless sessions are on. Use MarkActivity,
// which is safe when it is nil.
var MarkClientActivity func(clientID string)

// markActivityEvery limits MarkActivity to one call per world in this time.
// The inactivity timeout is minutes long, thus a busy event stream needs no
// reset for each event, and each reset takes the headless lock.
const markActivityEvery = time.Second

var lastMarkActivity sync.Map // clientID -> unix nanoseconds of the last call

// MarkActivity calls MarkClientActivity when it is set, at most once per
// markActivityEvery for each world.
func MarkActivity(clientID string) {
	if MarkClientActivity == nil || clientID == "" {
		return
	}
	now := time.Now().UnixNano()
	if v, ok := lastMarkActivity.Load(clientID); ok && now-v.(int64) < int64(markActivityEvery) {
		return
	}
	lastMarkActivity.Store(clientID, now)
	MarkClientActivity(clientID)
}

// HoldActivity calls HoldClientActivity, or gives a release that does nothing.
func HoldActivity(clientID string) (release func()) {
	if HoldClientActivity == nil || clientID == "" {
		return func() {}
	}
	return HoldClientActivity(clientID)
}

type contextKey string

const RequestContextKey contextKey = "requestContext"

func GetRequestContext(r *http.Request) *RequestContext {
	ctx, _ := r.Context().Value(RequestContextKey).(*RequestContext)
	return ctx
}

// pendingAgeMargin is how long a pending entry of CreateAPIRoute stays after
// the route timeout. It covers a handler that is slow to delete its entry.
const pendingAgeMargin = 5 * time.Second

// CreateAPIRoute builds the standard handler: validate params, enforce the
// scoped-key policy, resolve the clientId, then round-trip to Foundry.
func CreateAPIRoute(manager *ws.ClientManager, pending *ws.PendingRequests, cfg APIRouteConfig) http.HandlerFunc {
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}

	allDefs := append(cfg.RequiredParams, cfg.OptionalParams...)

	return func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if r.Method != http.MethodGet && r.Body != nil {
			// A decode error is not reported here: a body that is not JSON
			// reads as no body, and the parameter checks below refuse it.
			json.NewDecoder(r.Body).Decode(&body)
		}

		params, err := ExtractParams(r, body, allDefs)
		if err != nil {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}

		if err := ValidateRequired(params, cfg.RequiredParams); err != nil {
			WriteError(w, http.StatusBadRequest, err.Error())
			return
		}

		if cfg.ValidateParams != nil {
			if errData, hasError := cfg.ValidateParams(params, r); hasError {
				WriteJSON(w, http.StatusBadRequest, errData)
				return
			}
		}

		reqCtx := GetRequestContext(r)
		clientID, resolved := ResolveClientID(w, r, manager, params.GetString("clientId"))
		if !resolved {
			return
		}
		params["clientId"] = clientID

		// After clientId resolution: the binding can be different for each
		// client. See UserIDForClient.
		if reqCtx != nil && reqCtx.ScopedKey != nil {
			if uid := reqCtx.ScopedKey.UserIDForClient(clientID); uid != "" {
				params["userId"] = uid
			}
		}

		// The route's own ValidateParams covered request shape; this covers the
		// checks that carry authority, and every transport applies it.
		if reqCtx != nil && reqCtx.ScopedKey != nil {
			if msg := model.ValidateActionParams(cfg.Type, params, reqCtx.ScopedKey.Scopes); msg != "" {
				WriteJSON(w, http.StatusBadRequest, map[string]any{"error": msg})
				return
			}
		}

		client := manager.GetClient(clientID)
		if client == nil {
			hasScopedKey := reqCtx != nil && reqCtx.ScopedKey != nil
			hasAutoStart := AutoStartFunc != nil
			ev := log.Warn().
				Str("clientId", clientID).
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Bool("hasScopedKey", hasScopedKey).
				Bool("hasAutoStart", hasAutoStart)
			if u, ok := reqCtx.GetUser(); ok {
				ev = ev.Int64("userId", u.ID)
			}
			ev.Msg("Client not found, checking auto-start")

			if AutoStartFunc != nil && reqCtx != nil && reqCtx.ScopedKey != nil {
				if autoID := AutoStartFunc(reqCtx, clientID); autoID != "" {
					clientID = autoID
					params["clientId"] = clientID
					client = manager.GetClient(clientID)
				} else {
					log.Warn().Str("clientId", clientID).Msg("Auto-start did not give a connected client. Refer to the auto-start log above for the cause")
				}
			} else if AutoStartFunc == nil {
				log.Warn().Str("clientId", clientID).Msg("Client offline and auto-start unavailable (headless disabled via ALLOW_HEADLESS=false)")
			} else {
				log.Warn().Str("clientId", clientID).Msg("Client offline and auto-start skipped: request is not authenticated with an API key")
			}
		}
		// Recorded even for an offline client: the attempt is still auditable.
		if reqCtx != nil {
			reqCtx.AuditClientID = clientID
			reqCtx.AuditAction = cfg.Type
		}

		if client == nil {
			WriteJSON(w, http.StatusNotFound, map[string]any{
				"error":    "Invalid client ID",
				"clientId": clientID,
				"message":  "No Foundry client connected with this ID.",
			})
			return
		}

		// ResolveClientID lets an offline client through. The client that is
		// connected now can belong to a different account: an auto-start can
		// give it, or its world can connect after that check. Thus the owner
		// check runs again on the client that gets the request.
		if reqCtx == nil || client.APIKey() != reqCtx.MasterAPIKey {
			ev := log.Warn().
				Str("clientId", clientID).
				Str("method", r.Method).
				Str("path", r.URL.Path)
			if u, ok := reqCtx.GetUser(); ok {
				ev = ev.Int64("userId", u.ID)
			}
			ev.Msg("Cross-account clientId refused: the connected client belongs to a different account")
			WriteError(w, http.StatusForbidden, "This API key is not authorized for this client ID")
			return
		}

		requestID := ws.NewRequestID(cfg.Type)

		responseCh := make(chan *ws.WSResponse, 1)
		pendingReq := &ws.PendingRequest{
			ResponseCh: responseCh,
			Type:       cfg.Type,
			ClientID:   clientID,
			Timestamp:  time.Now(),
			// The timer below ends the request. The cleanup loop must not end
			// it first, or a route timeout above the cleanup age never applies.
			MaxAge: cfg.Timeout + pendingAgeMargin,
		}
		if cfg.BuildPendingRequest != nil {
			extra := cfg.BuildPendingRequest(params)
			if extra != nil {
				pendingReq.Format = extra.Format
				pendingReq.ActiveTab = extra.ActiveTab
				pendingReq.DarkMode = extra.DarkMode
				pendingReq.InitScale = extra.InitScale
				pendingReq.UUID = extra.UUID
				pendingReq.Path = extra.Path
				pendingReq.Query = extra.Query
				pendingReq.Filter = extra.Filter
			}
		}
		// An old module gives no answer to a new action. Refuse here, or the
		// caller waits for the full timeout.
		if client.NeedsNewerModule(cfg.Type) {
			WriteError(w, http.StatusConflict, ws.ModuleTooOldMessage)
			return
		}
		if !pending.Store(requestID, pendingReq) {
			WriteError(w, http.StatusInternalServerError, "Internal error: request ID collision")
			return
		}

		payload := make(map[string]any)
		if cfg.BuildPayload != nil {
			payload = cfg.BuildPayload(params, r)
		} else {
			for k, v := range params {
				if k != "clientId" && k != "type" {
					payload[k] = v
				}
			}
		}

		model.NormalizeActionParams(cfg.Type, payload)
		payload["type"] = cfg.Type
		payload["requestId"] = requestID

		if reqCtx != nil && reqCtx.ScopedKey != nil {
			model.StampScopes(payload, reqCtx.ScopedKey.Scopes)
		}

		if _, ok := payload["data"]; !ok {
			payload["data"] = map[string]any{}
		}

		wsSendStart := time.Now()
		if !client.Send(payload) {
			pending.Delete(requestID)
			WriteError(w, http.StatusInternalServerError, "Failed to send request to Foundry client")
			return
		}

		if cfg.AfterForward != nil {
			go cfg.AfterForward(reqCtx, clientID, params)
		}

		timer := time.NewTimer(cfg.Timeout)
		defer timer.Stop()
		select {
		case resp := <-responseCh:
			wsRoundTrip := time.Since(wsSendStart)
			if wsRoundTrip > 500*time.Millisecond {
				ev := log.Warn().
					Str("type", cfg.Type).
					Str("requestId", requestID).
					Dur("roundTrip", wsRoundTrip).
					Str("clientId", clientID).
					Str("method", r.Method).
					Str("path", r.URL.Path)
				if u, ok := reqCtx.GetUser(); ok {
					ev = ev.Int64("userId", u.ID)
				}
				if reqCtx != nil && reqCtx.ScopedKey != nil {
					ev = ev.Str("keyPrefix", reqCtx.ScopedKey.KeyPrefix)
				}
				ev.Msg("Slow WS round-trip")
			}
			if resp == nil {
				metrics.WSRoundTripTimeouts.Inc()
				WriteError(w, http.StatusGatewayTimeout, "Request timed out")
				return
			}
			if resp.RawData != nil {
				if resp.Data != nil {
					if ct, ok := resp.Data["_contentType"].(string); ok {
						w.Header().Set("Content-Type", ct)
						if cd, ok := resp.Data["_contentDisposition"].(string); ok {
							w.Header().Set("Content-Disposition", cd)
						}
						if cl, ok := resp.Data["_contentLength"].(int); ok {
							w.Header().Set("Content-Length", fmt.Sprintf("%d", cl))
						}
						if width := resp.Data["width"]; width != nil {
							w.Header().Set("X-Image-Width", fmt.Sprintf("%v", width))
						}
						if height := resp.Data["height"]; height != nil {
							w.Header().Set("X-Image-Height", fmt.Sprintf("%v", height))
						}
						w.WriteHeader(resp.StatusCode)
						w.Write(resp.RawData)
					} else {
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(resp.StatusCode)
						w.Write(resp.RawData)
					}
				} else {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(resp.StatusCode)
					w.Write(resp.RawData)
				}
			} else if resp.Data != nil {
				// Foundry data goes out as it is. The route scope, not a
				// filter, limits what a caller can reach.
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(resp.StatusCode)
				json.NewEncoder(w).Encode(resp.Data)
			}
		case <-timer.C:
			pending.Delete(requestID)
			metrics.WSRoundTripTimeouts.Inc()
			WriteError(w, http.StatusRequestTimeout, "Request timed out")
		case <-r.Context().Done():
			pending.Delete(requestID)
		}
	}
}
