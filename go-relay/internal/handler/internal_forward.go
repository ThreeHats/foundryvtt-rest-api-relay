package handler

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

// The endpoint forwards any action with no per-request auth, so this shared
// secret is what keeps the public edge out.
const InternalForwardAuthHeader = "X-Internal-Auth"

// InternalForwardToken hashes ADMIN_JWT_SECRET, which every instance already
// holds and no client ever receives, so the secret needs no configuration and
// a public-edge caller cannot guess it.
func InternalForwardToken(adminJWTSecret string) string {
	sum := sha256.Sum256([]byte("internal-forward-action\x00" + adminJWTSecret))
	return hex.EncodeToString(sum[:])
}

type internalForwardBody struct {
	TargetClientID string         `json:"targetClientId"`
	Action         string         `json:"action"`
	Payload        map[string]any `json:"payload"`
	// The account of the source socket, as the sending instance knows it.
	SourceAccount string `json:"sourceAccount"`
}

// InternalForwardActionHandler serves a peer relay over the private network when
// the target client is local here. It refuses any request without a matching
// InternalForwardAuthHeader.
//
// The token is one fixed value for the life of the secret. It does not cover
// the body and it has no time stamp. That is accepted: the holder of
// ADMIN_JWT_SECRET can sign an admin session also, thus a stronger token here
// protects nothing more.
func InternalForwardActionHandler(manager *ws.ClientManager, pending *ws.PendingRequests, authToken string) http.HandlerFunc {
	// Anyone can compute the token of an empty secret.
	noSecret := authToken == "" || authToken == InternalForwardToken("")
	return func(w http.ResponseWriter, r *http.Request) {
		if noSecret || subtle.ConstantTimeCompare([]byte(r.Header.Get(InternalForwardAuthHeader)), []byte(authToken)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		writeResult := func(success bool, errMsg string, data map[string]any) {
			w.Header().Set("Content-Type", "application/json")
			out := map[string]any{"success": success}
			if errMsg != "" {
				out["error"] = errMsg
			}
			if data != nil {
				out["data"] = data
			}
			json.NewEncoder(w).Encode(out)
		}

		var body internalForwardBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeResult(false, "bad request body", nil)
			return
		}
		if body.TargetClientID == "" || body.Action == "" {
			writeResult(false, "targetClientId and action are required", nil)
			return
		}

		target := manager.GetClient(body.TargetClientID)
		if target == nil {
			writeResult(false, "target not connected on this instance", nil)
			return
		}
		// The sending instance checked a KnownClient row. Only this instance
		// can see which account holds the target socket now.
		if !ws.SameAccount(body.SourceAccount, target) {
			log.Warn().
				Str("targetClient", body.TargetClientID).
				Str("action", body.Action).
				Msg("Forwarded remote-request refused: the connected target belongs to a different account")
			writeResult(false, "target not owned by source account", nil)
			return
		}

		relayRequestID := ws.NewRequestID(body.Action)
		responseCh := make(chan *ws.WSResponse, 1)
		if !pending.Store(relayRequestID, &ws.PendingRequest{
			ResponseCh: responseCh,
			Type:       body.Action,
			ClientID:   target.ID(),
			Timestamp:  time.Now(),
			MaxAge:     90 * time.Second,
		}) {
			writeResult(false, "internal error: request ID collision", nil)
			return
		}

		msg := make(map[string]any, len(body.Payload)+2)
		for k, v := range body.Payload {
			msg[k] = v
		}
		msg["type"] = body.Action
		msg["requestId"] = relayRequestID

		if !target.Send(msg) {
			pending.Delete(relayRequestID)
			writeResult(false, "failed to send to target client", nil)
			return
		}

		select {
		case resp := <-responseCh:
			if resp == nil {
				writeResult(false, "nil response from target", nil)
				return
			}
			var result map[string]any
			if resp.RawData != nil {
				if err := json.Unmarshal(resp.RawData, &result); err != nil {
					log.Warn().Err(err).Str("action", body.Action).Msg("Forwarded remote-request: the answer of the target is not a JSON object")
					writeResult(false, "invalid response from target", nil)
					return
				}
			} else if resp.Data != nil {
				result = resp.Data
			}
			if result == nil {
				result = map[string]any{}
			}
			delete(result, "requestId")
			writeResult(true, "", result)
		case <-r.Context().Done():
			// The sending instance gave up. Nobody reads the answer.
			pending.Delete(relayRequestID)
		case <-time.After(60 * time.Second):
			pending.Delete(relayRequestID)
			writeResult(false, "request timed out", nil)
		}
	}
}
