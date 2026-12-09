package ws

import (
	"encoding/base64"
	"strings"

	"github.com/rs/zerolog/log"
)

// EventFanout runs when a chat or roll event arrives from Foundry. The server
// sets it after creating the SSEManager.
type EventFanout struct {
	OnChatEvent   func(clientID string, data map[string]any)
	OnRollData    func(clientID string, data map[string]any)
	OnHookEvent   func(clientID string, data map[string]any)
	OnCombatEvent func(clientID string, data map[string]any)
	OnActorEvent  func(clientID string, data map[string]any)
	OnSceneEvent  func(clientID string, data map[string]any)
}

// RegisterMessageHandlers routes Foundry responses back to pending requests.
// fanout may be nil when SSE is not configured yet.
func RegisterMessageHandlers(manager *ClientManager, pending *PendingRequests, fanout *EventFanout, interactiveSessions *InteractiveSessionManager) {
	for reqType := range PendingRequestTypes {
		rt := reqType // capture for closure

		if rt == "download-file" || rt == "sheet-screenshot" || rt == "scene-screenshot" {
			continue
		}

		manager.OnRawMessageType(rt+"-result", func(client *Client, data map[string]any, rawBytes []byte) {
			requestID, _ := data["requestId"].(string)
			if requestID == "" {
				return
			}

			statusCode := 200
			if _, hasError := data["error"]; hasError {
				statusCode = 400
			}

			// Raw, to avoid re-marshaling the whole response.
			pending.ResolveRaw(requestID, statusCode, rawBytes)
		})
	}

	manager.OnMessageType("download-file-result", func(client *Client, data map[string]any) {
		requestID, _ := data["requestId"].(string)
		if requestID == "" {
			return
		}

		log.Debug().Str("requestId", requestID).Msg("Received file download response")

		req, ok := pending.Load(requestID)
		if !ok {
			return
		}

		if errMsg, ok := data["error"].(string); ok && errMsg != "" {
			pending.Resolve(requestID, 400, map[string]any{
				"requestId": requestID,
				"error":     errMsg,
			})
			return
		}

		if req.WSCallback != nil || req.Format == "base64" {
			pending.Resolve(requestID, 200, data)
			return
		}

		fileDataStr, _ := data["fileData"].(string)
		if fileDataStr == "" {
			pending.Resolve(requestID, 200, data)
			return
		}

		b64 := fileDataStr
		if idx := strings.Index(b64, ","); idx >= 0 {
			b64 = b64[idx+1:]
		}

		decoded, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			pending.Resolve(requestID, 200, data)
			return
		}

		mimeType, _ := data["mimeType"].(string)
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
		fileName, _ := data["fileName"].(string)
		if fileName == "" {
			fileName, _ = data["filename"].(string)
		}

		resp := &WSResponse{
			StatusCode: 200,
			RawData:    decoded,
			Data: map[string]any{
				"_contentType":        mimeType,
				"_contentDisposition": "attachment; filename=\"" + fileName + "\"",
				"_contentLength":      len(decoded),
			},
		}
		pendReq, _ := pending.Load(requestID)
		if pendReq != nil {
			pending.Delete(requestID)
			select {
			case pendReq.ResponseCh <- resp:
			default:
			}
		}
	})

	manager.OnMessageType("sheet-screenshot-result", func(client *Client, data map[string]any) {
		requestID, _ := data["requestId"].(string)
		if requestID == "" {
			return
		}

		log.Debug().Str("requestId", requestID).Msg("Received sheet screenshot response")

		req, ok := pending.Load(requestID)
		if !ok {
			return
		}

		if errMsg, ok := data["error"].(string); ok && errMsg != "" {
			pending.Resolve(requestID, 400, map[string]any{
				"requestId": requestID,
				"error":     errMsg,
			})
			return
		}

		if req.WSCallback != nil {
			pending.Resolve(requestID, 200, data)
			return
		}

		imageDataStr, _ := data["imageData"].(string)
		if imageDataStr == "" {
			if d, ok := data["data"].(map[string]any); ok {
				imageDataStr, _ = d["imageData"].(string)
			}
		}
		if imageDataStr == "" {
			pending.Resolve(requestID, 200, data)
			return
		}

		b64 := imageDataStr
		if idx := strings.Index(b64, ","); idx >= 0 {
			b64 = b64[idx+1:]
		}

		decoded, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			pending.Resolve(requestID, 200, data)
			return
		}

		mimeType, _ := data["mimeType"].(string)
		if mimeType == "" {
			mimeType = "image/png"
		}

		resp := &WSResponse{
			StatusCode: 200,
			RawData:    decoded,
			Data: map[string]any{
				"_contentType": mimeType,
				"width":        data["width"],
				"height":       data["height"],
			},
		}
		pendReq, _ := pending.Load(requestID)
		if pendReq != nil {
			pending.Delete(requestID)
			select {
			case pendReq.ResponseCh <- resp:
			default:
			}
		}
	})

	manager.OnMessageType("chat-event", func(client *Client, data map[string]any) {
		log.Debug().Str("clientId", client.ID()).Msg("Chat event received")
		if fanout != nil && fanout.OnChatEvent != nil {
			fanout.OnChatEvent(client.ID(), data)
		}
	})

	manager.OnMessageType("roll-data", func(client *Client, data map[string]any) {
		log.Debug().Str("clientId", client.ID()).Msg("Roll data received")
		if fanout != nil && fanout.OnRollData != nil {
			fanout.OnRollData(client.ID(), data)
		}
	})

	manager.OnMessageType("scene-screenshot-result", func(client *Client, data map[string]any) {
		requestID, _ := data["requestId"].(string)
		if requestID == "" {
			return
		}

		log.Debug().Str("requestId", requestID).Msg("Received scene screenshot response")

		req, ok := pending.Load(requestID)
		if !ok {
			return
		}

		if errMsg, ok := data["error"].(string); ok && errMsg != "" {
			pending.Resolve(requestID, 400, map[string]any{
				"requestId": requestID,
				"error":     errMsg,
			})
			return
		}

		if req.WSCallback != nil {
			pending.Resolve(requestID, 200, data)
			return
		}

		imageDataStr, _ := data["imageData"].(string)
		if imageDataStr == "" {
			if d, ok := data["data"].(map[string]any); ok {
				imageDataStr, _ = d["imageData"].(string)
			}
		}
		if imageDataStr == "" {
			pending.Resolve(requestID, 200, data)
			return
		}

		b64 := imageDataStr
		if idx := strings.Index(b64, ","); idx >= 0 {
			b64 = b64[idx+1:]
		}

		decoded, err := base64.StdEncoding.DecodeString(b64)
		if err != nil {
			pending.Resolve(requestID, 200, data)
			return
		}

		mimeType, _ := data["mimeType"].(string)
		if mimeType == "" {
			mimeType = "image/png"
		}

		resp := &WSResponse{
			StatusCode: 200,
			RawData:    decoded,
			Data: map[string]any{
				"_contentType": mimeType,
				"width":        data["width"],
				"height":       data["height"],
			},
		}
		// A scene that the GM client does not show renders offscreen, with no
		// tokens, lighting or fog. The caller must be able to tell.
		if off, _ := data["offscreen"].(bool); off {
			resp.Data["offscreen"] = true
		}
		pendReq, _ := pending.Load(requestID)
		if pendReq != nil {
			pending.Delete(requestID)
			select {
			case pendReq.ResponseCh <- resp:
			default:
			}
		}
	})

	manager.OnMessageType("hook-event", func(client *Client, data map[string]any) {
		log.Debug().Str("clientId", client.ID()).Msg("Hook event received")
		if fanout != nil && fanout.OnHookEvent != nil {
			fanout.OnHookEvent(client.ID(), data)
		}
	})

	manager.OnMessageType("combat-event", func(client *Client, data map[string]any) {
		log.Debug().Str("clientId", client.ID()).Msg("Combat event received")
		if fanout != nil && fanout.OnCombatEvent != nil {
			fanout.OnCombatEvent(client.ID(), data)
		}
	})

	manager.OnMessageType("actor-event", func(client *Client, data map[string]any) {
		log.Debug().Str("clientId", client.ID()).Msg("Actor event received")
		if fanout != nil && fanout.OnActorEvent != nil {
			fanout.OnActorEvent(client.ID(), eventPayload(data))
		}
	})

	manager.OnMessageType("scene-event", func(client *Client, data map[string]any) {
		log.Debug().Str("clientId", client.ID()).Msg("Scene event received")
		if fanout != nil && fanout.OnSceneEvent != nil {
			fanout.OnSceneEvent(client.ID(), eventPayload(data))
		}
	})

	if interactiveSessions != nil {
		manager.OnMessageType("interactive-session-started", func(client *Client, data map[string]any) {
			sessionID, _ := data["sessionId"].(string)
			session := interactiveSessions.GetSession(sessionID)
			if session == nil {
				return
			}
			interactiveSessions.ActivateSession(sessionID)
			session.ConsumerConn.SendJSON(map[string]any{
				"type": "interactive-session-started", "sessionId": sessionID,
				"imageData": data["imageData"], "mimeType": data["mimeType"],
				"width": data["width"], "height": data["height"],
			})
		})

		manager.OnMessageType("interactive-frame", func(client *Client, data map[string]any) {
			sessionID, _ := data["sessionId"].(string)
			session := interactiveSessions.GetSession(sessionID)
			if session == nil {
				return
			}
			interactiveSessions.UpdateActivity(sessionID)
			session.ConsumerConn.SendJSON(map[string]any{
				"type": "interactive-frame", "sessionId": sessionID,
				"imageData": data["imageData"], "mimeType": data["mimeType"],
				"width": data["width"], "height": data["height"], "trigger": data["trigger"],
			})
		})

		manager.OnMessageType("interactive-session-error", func(client *Client, data map[string]any) {
			sessionID, _ := data["sessionId"].(string)
			session := interactiveSessions.GetSession(sessionID)
			if session == nil {
				return
			}
			session.ConsumerConn.SendJSON(map[string]any{
				"type": "interactive-session-error", "sessionId": sessionID, "error": data["error"],
			})
			if fatal, ok := data["fatal"].(bool); ok && fatal {
				interactiveSessions.EndSession(sessionID)
			}
		})

		manager.OnMessageType("interactive-session-ended", func(client *Client, data map[string]any) {
			sessionID, _ := data["sessionId"].(string)
			session := interactiveSessions.GetSession(sessionID)
			if session == nil {
				return
			}
			session.ConsumerConn.SendJSON(map[string]any{
				"type": "interactive-session-ended", "sessionId": sessionID, "reason": data["reason"],
			})
			interactiveSessions.EndSession(sessionID)
		})
	}

	log.Info().Int("count", len(PendingRequestTypes)).Msg("Registered WS message handlers")
}

// eventPayload unwraps the module's {type, data:{...}} envelope, so that
// eventType and the actor or scene id sit at the top level for the fanout.
func eventPayload(data map[string]any) map[string]any {
	if nested, ok := data["data"].(map[string]any); ok {
		return nested
	}
	return data
}
