package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

// sseQueueDepth is the number of frames held for one subscriber.
const sseQueueDepth = 64

type sseQueue struct {
	ch      chan string
	dropped atomic.Bool
}

// The handler goroutine of a connection is the only writer to its
// ResponseWriter. Thus two events cannot write at the same time, and no write
// occurs after the handler returns.
var sseQueues sync.Map // any -> *sseQueue

// registerSSEQueue gives the frame channel of a connection and the function
// that releases it. Call it before you add the connection to the manager, or
// the events between the two calls are lost.
func registerSSEQueue(conn any) (<-chan string, func()) {
	q := &sseQueue{ch: make(chan string, sseQueueDepth)}
	sseQueues.Store(conn, q)
	return q.ch, func() { sseQueues.Delete(conn) }
}

// EnqueueSSE puts one frame in the queue of a subscriber. It does not block and
// it does not write. A full queue drops the frame, thus a subscriber that does
// not read cannot hold memory for the others.
func EnqueueSSE(conn any, frame string) {
	v, ok := sseQueues.Load(conn)
	if !ok {
		return
	}
	q := v.(*sseQueue)
	select {
	case q.ch <- frame:
	default:
		if q.dropped.CompareAndSwap(false, true) {
			log.Warn().Msg("An SSE subscriber reads too slowly; its events are dropped")
		}
	}
}

// writeSSEFrame sends one queued frame. It gives false when the connection is
// broken, thus the caller must stop. An event counts as activity for a
// headless session of the world, as an API call does. A keepalive does not:
// a stream with no events lets the session time out.
//
// A stream that is closed sends no more frames. The select of a stream loop
// can take a queued frame when the close is also ready. After a world
// disconnects, a world of a different account can connect with the same
// client ID, and its event must not go to this subscriber.
func writeSSEFrame(ctx context.Context, w http.ResponseWriter, flusher http.Flusher, frame, clientID string) bool {
	if ctx.Err() != nil {
		return false
	}
	extendSSEWriteDeadline(w)
	if _, err := io.WriteString(w, frame); err != nil {
		return false
	}
	flusher.Flush()
	helpers.MarkActivity(clientID)
	return true
}

// sseKeepaliveInterval is the time between two keepalive comments on a stream
// with no events.
var sseKeepaliveInterval = 15 * time.Second

// sseWriteTimeout is the time that one write to a subscriber can take. It must
// be longer than sseKeepaliveInterval.
const sseWriteTimeout = 30 * time.Second

// extendSSEWriteDeadline moves the write deadline of the connection. The
// WriteTimeout of the server is one deadline for the full response, thus
// without this call each stream ends when that time is over. A deadline for
// each write keeps the stream open and still ends a subscriber that does not
// read. A writer with no deadline support stays as it is.
func extendSSEWriteDeadline(w http.ResponseWriter) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(sseWriteTimeout))
}

// writeSSEKeepalive sends one comment line. It gives false when the
// connection is broken.
func writeSSEKeepalive(w http.ResponseWriter, flusher http.Flusher) bool {
	extendSSEWriteDeadline(w)
	if _, err := io.WriteString(w, ": keepalive\n\n"); err != nil {
		return false
	}
	flusher.Flush()
	return true
}

// boundStreamRefused tells if a key that is bound to a Foundry user cannot open
// the stream. Refer to the comment at the second check in sseSubscribeHandler.
func boundStreamRefused(eventType string) bool {
	switch eventType {
	case "hooks", "actor", "scene":
		return true
	}
	return false
}

// recheck runs the auth of the stream again on a timer. nil turns the check off.
func sseSubscribeHandler(w http.ResponseWriter, r *http.Request, mgr *ws.ClientManager, sseMgr *helpers.SSEManager, eventType string, recheck sseAuthRecheck) {
	// As in the REST handlers: an out-of-scope clientId gets 403, so a key scoped
	// to one world cannot stream another's events.
	clientID, ok := helpers.ResolveClientID(w, r, mgr, r.URL.Query().Get("clientId"))
	if !ok {
		return
	}

	// Cancellable so CloseForClientID can end these streams when the module
	// disconnects, sending the client to whichever instance it reaches next.
	// The registration comes before the auto-start: a request that waits for a
	// headless launch must also end at shutdown and when its key is revoked.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	var keyID int64
	if rc := helpers.GetRequestContext(r); rc != nil && rc.ScopedKey != nil {
		keyID = rc.ScopedKey.ID
	}
	unregister := sseMgr.RegisterSSECancel(clientID, keyID, cancel)
	defer func() { unregister() }()
	r = r.WithContext(ctx)

	// A stream that a user-bound key cannot open is refused here. After the
	// auto-start, the key would start a headless session and then get 403.
	if _, bound := helpers.ApplyUserBinding(r, clientID, ""); bound && boundStreamRefused(eventType) {
		helpers.WriteError(w, http.StatusForbidden, ws.BoundStreamRefusal)
		return
	}

	client := mgr.GetClient(clientID)
	if client == nil {
		// Same auto-start hook the REST helper uses; AutoStartForKnownClient checks
		// ownership and the per-world toggle downstream.
		reqCtx := helpers.GetRequestContext(r)
		if helpers.AutoStartFunc != nil && reqCtx != nil && reqCtx.ScopedKey != nil {
			requested := clientID
			started := make(chan string, 1)
			go func() { started <- helpers.AutoStartFunc(reqCtx, requested) }()
			select {
			case autoID := <-started:
				if autoID != "" {
					if autoID != clientID {
						unregister()
						unregister = sseMgr.RegisterSSECancel(autoID, keyID, cancel)
					}
					clientID = autoID
					client = mgr.GetClient(clientID)
				}
			case <-ctx.Done():
				helpers.WriteError(w, http.StatusServiceUnavailable, "The stream was closed before the world connected")
				return
			}
		}
	}
	if client == nil {
		helpers.WriteError(w, http.StatusNotFound, "Invalid client ID")
		return
	}

	// The requesting key must own this client, or it could stream another user's
	// events. A request with no account fails closed, as in CreateAPIRoute.
	reqCtx := helpers.GetRequestContext(r)
	if reqCtx == nil || client.APIKey() != reqCtx.MasterAPIKey {
		helpers.WriteError(w, http.StatusForbidden, "Access denied")
		return
	}

	// A key bound to a Foundry user reads as that user on every other path, thus
	// the event streams must apply the same rule. The module sends the GM view of
	// each event, so the relay does the filter here.
	//
	// Combat is filterable: each combatant of the event carries a hidden flag and
	// an owner list, thus the fan-out drops what the bound user must not see.
	// Hooks, actor and scene stay refused. They carry full document payloads with
	// no per-user rule the relay can apply.
	boundUserID, bound := helpers.ApplyUserBinding(r, clientID, r.URL.Query().Get("userId"))
	// The auto-start can give a different client ID, and the binding can change
	// with the client. Thus the check runs again here.
	if bound && boundStreamRefused(eventType) {
		helpers.WriteError(w, http.StatusForbidden, ws.BoundStreamRefusal)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		helpers.WriteError(w, http.StatusInternalServerError, "Streaming not supported")
		return
	}

	// The HTTP routes read the key on each request. A stream reads it once, thus
	// it reads it again on a timer.
	if recheck != nil {
		if before := helpers.GetRequestContext(r); before != nil {
			go sseRevalidateLoop(ctx, cancel, r, before, recheck, clientID)
		}
	}

	// The auto-start can use a large part of the server WriteTimeout before the
	// first write.
	extendSSEWriteDeadline(w)
	w.Header().Set("Content-Type", "text/event-stream")
	// nginx holds the stream in a buffer by default. This header turns that off
	// for this answer, thus a default nginx delivers each event at once.
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch eventType {
	case "hooks":
		hookFilters := []string{}
		if hf := r.URL.Query().Get("hooks"); hf != "" {
			for _, h := range strings.Split(hf, ",") {
				h = strings.TrimSpace(h)
				if h != "" {
					hookFilters = append(hookFilters, h)
				}
			}
		}

		conn := &helpers.GenericSSEConnection{
			ClientID: clientID, HookFilters: hookFilters,
		}
		frames, release := registerSSEQueue(conn)
		defer release()

		if !sseMgr.AddGenericSSE(conn) {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", mustJSON(map[string]string{"error": "Too many SSE connections"}))
			flusher.Flush()
			return
		}

		log.Info().Str("clientId", clientID).Int("filters", len(hookFilters)).Msg("Hooks SSE connection opened")
		fmt.Fprintf(w, "event: connected\ndata: %s\n\n", mustJSON(map[string]string{"clientId": clientID}))
		flusher.Flush()

		ticker := time.NewTicker(sseKeepaliveInterval)
		defer ticker.Stop()
		for {
			select {
			case frame := <-frames:
				if !writeSSEFrame(ctx, w, flusher, frame, clientID) {
					sseMgr.RemoveGenericSSE(conn)
					return
				}
			case <-ticker.C:
				if !writeSSEKeepalive(w, flusher) {
					cancel()
				}
			case <-r.Context().Done():
				sseMgr.RemoveGenericSSE(conn)
				log.Info().Str("clientId", clientID).Msg("Hooks SSE connection closed")
				return
			}
		}

	case "combat":
		encounterId := r.URL.Query().Get("encounterId")
		conn := &helpers.CombatSSEConnection{
			ClientID: clientID, EncounterID: encounterId,
		}
		// The fan-out rule for a bound key. It is the binding, never a userId the
		// caller sends.
		if bound {
			conn.BoundUserID = boundUserID
		}
		frames, release := registerSSEQueue(conn)
		defer release()

		if !sseMgr.AddCombatSSE(conn) {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", mustJSON(map[string]string{"error": "Too many SSE connections"}))
			flusher.Flush()
			return
		}

		log.Info().Str("clientId", clientID).Msg("Combat SSE connection opened")
		fmt.Fprintf(w, "event: connected\ndata: %s\n\n", mustJSON(map[string]string{"clientId": clientID}))
		flusher.Flush()

		ticker := time.NewTicker(sseKeepaliveInterval)
		defer ticker.Stop()
		for {
			select {
			case frame := <-frames:
				if !writeSSEFrame(ctx, w, flusher, frame, clientID) {
					sseMgr.RemoveCombatSSE(conn)
					return
				}
			case <-ticker.C:
				if !writeSSEKeepalive(w, flusher) {
					cancel()
				}
			case <-r.Context().Done():
				sseMgr.RemoveCombatSSE(conn)
				log.Info().Str("clientId", clientID).Msg("Combat SSE connection closed")
				return
			}
		}

	case "actor":
		actorUuid := r.URL.Query().Get("actorUuid")
		// Empty actorUuid subscribes to every actor event for this client.
		conn := &helpers.ActorSSEConnection{
			ClientID: clientID, ActorUUID: actorUuid,
		}
		frames, release := registerSSEQueue(conn)
		defer release()

		if !sseMgr.AddActorSSE(conn) {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", mustJSON(map[string]string{"error": "Too many SSE connections"}))
			flusher.Flush()
			return
		}

		log.Info().Str("clientId", clientID).Str("actorUuid", actorUuid).Msg("Actor SSE connection opened")
		fmt.Fprintf(w, "event: connected\ndata: %s\n\n", mustJSON(map[string]string{"clientId": clientID, "actorUuid": actorUuid}))
		flusher.Flush()

		ticker := time.NewTicker(sseKeepaliveInterval)
		defer ticker.Stop()
		for {
			select {
			case frame := <-frames:
				if !writeSSEFrame(ctx, w, flusher, frame, clientID) {
					sseMgr.RemoveActorSSE(conn)
					return
				}
			case <-ticker.C:
				if !writeSSEKeepalive(w, flusher) {
					cancel()
				}
			case <-r.Context().Done():
				sseMgr.RemoveActorSSE(conn)
				log.Info().Str("clientId", clientID).Msg("Actor SSE connection closed")
				return
			}
		}

	case "scene":
		sceneId := r.URL.Query().Get("sceneId")
		conn := &helpers.SceneSSEConnection{
			ClientID: clientID, SceneID: sceneId,
		}
		frames, release := registerSSEQueue(conn)
		defer release()

		if !sseMgr.AddSceneSSE(conn) {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", mustJSON(map[string]string{"error": "Too many SSE connections"}))
			flusher.Flush()
			return
		}

		log.Info().Str("clientId", clientID).Msg("Scene SSE connection opened")
		fmt.Fprintf(w, "event: connected\ndata: %s\n\n", mustJSON(map[string]string{"clientId": clientID}))
		flusher.Flush()

		ticker := time.NewTicker(sseKeepaliveInterval)
		defer ticker.Stop()
		for {
			select {
			case frame := <-frames:
				if !writeSSEFrame(ctx, w, flusher, frame, clientID) {
					sseMgr.RemoveSceneSSE(conn)
					return
				}
			case <-ticker.C:
				if !writeSSEKeepalive(w, flusher) {
					cancel()
				}
			case <-r.Context().Done():
				sseMgr.RemoveSceneSSE(conn)
				log.Info().Str("clientId", clientID).Msg("Scene SSE connection closed")
				return
			}
		}

	case "roll":
		filters := helpers.RollSSEFilters{}
		if bound {
			filters.BoundUserID = boundUserID
		} else {
			filters.UserID = boundUserID
		}

		conn := &helpers.RollSSEConnection{
			ClientID: clientID, Filters: filters,
		}
		frames, release := registerSSEQueue(conn)
		defer release()

		if !sseMgr.AddRollSSE(conn) {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", mustJSON(map[string]string{"error": "Too many SSE connections"}))
			flusher.Flush()
			return
		}

		log.Info().Str("clientId", clientID).Msg("Roll SSE connection opened")
		fmt.Fprintf(w, "event: connected\ndata: %s\n\n", mustJSON(map[string]string{"clientId": clientID}))
		flusher.Flush()

		ticker := time.NewTicker(sseKeepaliveInterval)
		defer ticker.Stop()
		for {
			select {
			case frame := <-frames:
				if !writeSSEFrame(ctx, w, flusher, frame, clientID) {
					sseMgr.RemoveRollSSE(conn)
					return
				}
			case <-ticker.C:
				if !writeSSEKeepalive(w, flusher) {
					cancel()
				}
			case <-r.Context().Done():
				sseMgr.RemoveRollSSE(conn)
				log.Info().Str("clientId", clientID).Msg("Roll SSE connection closed")
				return
			}
		}

	case "chat":
		filters := helpers.SSEFilters{}
		if s := r.URL.Query().Get("speaker"); s != "" {
			filters.Speaker = s
		}
		if t := r.URL.Query().Get("type"); t != "" {
			if v, err := strconv.Atoi(t); err == nil {
				filters.Type = &v
			}
		}
		if r.URL.Query().Get("whisperOnly") == "true" {
			filters.WhisperOnly = true
		}
		if uid := r.URL.Query().Get("userId"); uid != "" {
			filters.UserID = uid
		}
		// The whisper rule of the fan-out uses this. It is the binding, never the
		// userId of the caller.
		if bound {
			filters.BoundUserID = boundUserID
		}

		conn := &helpers.SSEConnection{
			ClientID: clientID, Filters: filters,
		}
		frames, release := registerSSEQueue(conn)
		defer release()

		if !sseMgr.AddChatSSE(conn) {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", mustJSON(map[string]string{"error": "Too many SSE connections"}))
			flusher.Flush()
			return
		}

		log.Info().Str("clientId", clientID).Msg("Chat SSE connection opened")
		fmt.Fprintf(w, "event: connected\ndata: %s\n\n", mustJSON(map[string]string{"clientId": clientID}))
		flusher.Flush()

		ticker := time.NewTicker(sseKeepaliveInterval)
		defer ticker.Stop()
		for {
			select {
			case frame := <-frames:
				if !writeSSEFrame(ctx, w, flusher, frame, clientID) {
					sseMgr.RemoveChatSSE(conn)
					return
				}
			case <-ticker.C:
				if !writeSSEKeepalive(w, flusher) {
					cancel()
				}
			case <-r.Context().Done():
				sseMgr.RemoveChatSSE(conn)
				log.Info().Str("clientId", clientID).Msg("Chat SSE connection closed")
				return
			}
		}
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
