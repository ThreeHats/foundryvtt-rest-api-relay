package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// stampScopes puts the scope list of the authenticated key on a message that
// does not go through CreateAPIRoute.
func stampScopes(payload map[string]any, r *http.Request) {
	reqCtx := helpers.GetRequestContext(r)
	if reqCtx == nil || reqCtx.ScopedKey == nil {
		return
	}
	model.StampScopes(payload, reqCtx.ScopedKey.Scopes)
}

// Get actor sheet as screenshot image
//
// Captures the rendered actor sheet and returns it as a PNG or JPEG image.
// Works on both Foundry v12 and v13+.
// @tag Sheet
// @param {string} uuid [query] The UUID of the entity to screenshot
// @param {boolean} selected [query] Whether to screenshot the sheet of the selected entity
// @param {boolean} actor [query] Whether to use the actor of the selected token when selected is true
// @param {string} clientId [query] Client ID for the Foundry world
// @param {string} format [query] Image format: png or jpeg (default: png)
// @param {number} quality [query] Image quality 0-1 for JPEG (default: 0.9)
// @param {number} scale [query] Capture scale factor (default: 1)
// @param {string} userId [query] Foundry user ID or username to scope permissions (omit for GM-level access). A key that is bound to a Foundry user always reads as that user
// @returns The sheet screenshot as an image
func sheetHandler(mgr *ws.ClientManager, pending *ws.PendingRequests) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		uuid := query.Get("uuid")
		selectedStr := query.Get("selected")
		if uuid == "" && selectedStr == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Either 'uuid' or 'selected' is required")
			return
		}

		format := query.Get("format")
		if format == "" {
			format = "png"
		}
		quality := 0.9
		if q := query.Get("quality"); q != "" {
			if v, err := strconv.ParseFloat(q, 64); err == nil {
				quality = v
			}
		}
		scale := 1.0
		if s := query.Get("scale"); s != "" {
			if v, err := strconv.ParseFloat(s, 64); err == nil {
				scale = v
			}
		}

		clientID, ok := helpers.ResolveClientID(w, r, mgr, query.Get("clientId"))
		if !ok {
			return
		}
		setAudit(r, clientID, "sheet-screenshot")

		// A user-bound key reads the sheet through the permissions of that user.
		// The binding overrides the userId of the caller: the module runs a
		// request with no userId at GM level.
		userID, _ := helpers.ApplyUserBinding(r, clientID, query.Get("userId"))

		client, ok := connectedClientOfCaller(w, r, mgr, clientID)
		if !ok {
			return
		}

		requestID := ws.NewRequestID("sheet-screenshot")
		responseCh := make(chan *ws.WSResponse, 1)
		if !pending.Store(requestID, &ws.PendingRequest{ResponseCh: responseCh, Type: "sheet-screenshot", ClientID: clientID, Format: format, Timestamp: time.Now()}) {
			helpers.WriteError(w, http.StatusInternalServerError, "Internal error: request ID collision")
			return
		}

		payload := map[string]any{"type": "sheet-screenshot", "requestId": requestID, "uuid": uuid, "format": format, "quality": quality, "scale": scale, "data": map[string]any{}}
		if selectedStr != "" {
			payload["selected"] = selectedStr == "true"
		}
		if query.Get("actor") != "" {
			payload["actor"] = query.Get("actor") == "true"
		}
		if userID != "" {
			payload["userId"] = userID
		}
		stampScopes(payload, r)

		if !client.Send(payload) {
			pending.Delete(requestID)
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to send request")
			return
		}

		select {
		case resp := <-responseCh:
			if resp == nil {
				helpers.WriteError(w, http.StatusGatewayTimeout, "Request timed out")
				return
			}
			if resp.RawData != nil {
				mimeType := "image/png"
				if format == "jpeg" {
					mimeType = "image/jpeg"
				}
				w.Header().Set("Content-Type", mimeType)
				if resp.Data != nil {
					if width, ok := resp.Data["width"]; ok {
						w.Header().Set("X-Image-Width", fmt.Sprintf("%v", width))
					}
					if height, ok := resp.Data["height"]; ok {
						w.Header().Set("X-Image-Height", fmt.Sprintf("%v", height))
					}
				}
				w.WriteHeader(http.StatusOK)
				w.Write(resp.RawData)
			} else {
				helpers.WriteJSON(w, resp.StatusCode, resp.Data)
			}
		case <-time.After(20 * time.Second):
			pending.Delete(requestID)
			helpers.WriteError(w, http.StatusRequestTimeout, "Request timed out")
		case <-r.Context().Done():
			pending.Delete(requestID)
		}
	}
}
