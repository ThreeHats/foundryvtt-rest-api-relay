package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// Get a rendered screenshot of a scene
//
// Captures the full rendered canvas of a scene as an image, with all the
// layers that are visible: tokens, lights, walls, and more. Give the scene by
// ID. If you do not, the endpoint uses the active scene.
//
// The parameters actorUuid, tokens and userId select tokens before the render.
// If you give actorUuid, the endpoint ignores tokens. If you give userId, the
// endpoint keeps only the selected tokens that the user can see. The image then
// shows the vision and fog of the selected tokens. The image keeps the full
// scene size: fog and vision hide the part that the tokens do not see. A key
// that is bound to a Foundry user always renders as that user.
//
// The GM client can show a scene other than the one you ask for. The endpoint
// then renders the scene offscreen, with the background, the foreground and the
// tiles only: no tokens, lighting, fog, walls, drawings or notes. Such a
// response has the header X-Image-Offscreen: true. For a player, a scene with
// token vision that the GM client does not show gives 400.
// @tag Scene
// @param {string} sceneId [query] Scene ID (defaults to viewed/active scene)
// @param {boolean} active [query] If true, explicitly use the player-facing active scene instead of the viewed scene
// @param {string} clientId [query] Client ID for the Foundry world
// @param {string} format [query] Image format: png or jpeg (default: png)
// @param {number} quality [query] Image quality 0-1 for JPEG (default: 0.9)
// @param {boolean} viewport [query] If true, capture exactly what the browser currently shows instead of the full scene
// @param {number} width [query] Output image width in pixels (default: scene width)
// @param {number} height [query] Output image height in pixels (default: scene height)
// @param {boolean} showGrid [query] Include grid lines in capture (default: false)
// @param {boolean} hideOverlays [query] Hide fog of war, weather, vision, and UI overlays (default: false)
// @param {string} actorUuid [query] Actor UUID (for example Actor.abc123). The endpoint selects the tokens of that actor on the scene before the render. An unlinked token matches only the UUID of its own token actor. The image then shows what those tokens see. An actor with no token on the scene gives 400. A key that is bound to a Foundry user ignores this parameter
// @param {string} tokens [query] Comma-separated token IDs, UUIDs, or names to select before the render. The capture then shows the vision and fog of those tokens. A key that is bound to a Foundry user ignores this parameter
// @param {string} userId [query] Foundry user ID or username. The endpoint selects the tokens of that user before the render. A key that is bound to a Foundry user always renders as that user
// @returns The scene screenshot as an image
func sceneImageHandler(mgr *ws.ClientManager, pending *ws.PendingRequests) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()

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

		clientID, ok := helpers.ResolveClientID(w, r, mgr, query.Get("clientId"))
		if !ok {
			return
		}
		setAudit(r, clientID, "scene-screenshot")

		// A user-bound key renders through that user's vision only. The binding
		// overrides any caller userId and drops the caller's token and actor selection:
		// otherwise a hidden or foreign token would leak GM-only fog and vision.
		tokens := query.Get("tokens")
		actorUUID := query.Get("actorUuid")
		userID, bound := helpers.ApplyUserBinding(r, clientID, query.Get("userId"))
		if bound {
			tokens = ""
			actorUUID = ""
		}

		client, ok := connectedClientOfCaller(w, r, mgr, clientID)
		if !ok {
			return
		}

		requestID := ws.NewRequestID("scene-screenshot")
		responseCh := make(chan *ws.WSResponse, 1)
		if !pending.Store(requestID, &ws.PendingRequest{ResponseCh: responseCh, Type: "scene-screenshot", ClientID: clientID, Format: format, Timestamp: time.Now()}) {
			helpers.WriteError(w, http.StatusInternalServerError, "Internal error: request ID collision")
			return
		}

		payload := map[string]any{
			"type": "scene-screenshot", "requestId": requestID,
			"format": format, "quality": quality,
			"data": map[string]any{},
		}
		if sceneId := query.Get("sceneId"); sceneId != "" {
			payload["sceneId"] = sceneId
		}
		if query.Get("active") == "true" {
			payload["active"] = true
		}
		if query.Get("viewport") == "true" {
			payload["viewport"] = true
		}
		if query.Get("showGrid") == "true" {
			payload["showGrid"] = true
		}
		if query.Get("hideOverlays") == "true" {
			payload["hideOverlays"] = true
		}
		if w := query.Get("width"); w != "" {
			if v, err := strconv.Atoi(w); err == nil {
				payload["width"] = v
			}
		}
		if h := query.Get("height"); h != "" {
			if v, err := strconv.Atoi(h); err == nil {
				payload["height"] = v
			}
		}
		if actorUUID != "" {
			payload["actorUuid"] = actorUUID
		}
		if tokens != "" {
			payload["tokens"] = tokens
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
					if off, _ := resp.Data["offscreen"].(bool); off {
						w.Header().Set("X-Image-Offscreen", "true")
					}
				}
				w.WriteHeader(http.StatusOK)
				w.Write(resp.RawData)
			} else {
				helpers.WriteJSON(w, resp.StatusCode, resp.Data)
			}
		case <-time.After(30 * time.Second):
			pending.Delete(requestID)
			helpers.WriteError(w, http.StatusRequestTimeout, "Request timed out")
		case <-r.Context().Done():
			pending.Delete(requestID)
		}
	}
}
