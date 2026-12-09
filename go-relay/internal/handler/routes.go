package handler

import (
	"net/http"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/worker"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// endpointNames returns the names the endpoint rules of a key can match: the
// concrete path, plus the chi route template that served it. POST /batch and
// the client WebSocket API have the template only, thus a rule written as
// "/tables/{tableId}" or as "/tables/abc" holds on every transport.
func endpointNames(r *http.Request) []string {
	names := []string{r.URL.Path}
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		if pattern := rctx.RoutePattern(); pattern != "" && pattern != r.URL.Path {
			names = append(names, pattern)
		}
	}
	return names
}

// Every route this function registers gets the auth middleware. All but
// /audit-log and /key (GET and DELETE) also get the usage-tracking middleware
// and the audit middleware. DELETE /key gets the audit middleware too, because
// it deletes a credential. /audit-log also has no per-minute limiter, and /key
// has one. Each group with a limit starts with the middleware that records a
// call that the limit refused.
func RegisterAPIRoutes(r chi.Router, mgr *ws.ClientManager, pending *ws.PendingRequests, cfg *config.Config, db *database.DB, sseMgr *helpers.SSEManager, headless *worker.HeadlessManager, disp *service.Dispatcher, webhookDisp *service.WebhookDispatcher, auditRecord func(*model.ApiAuditLog), authMw, usageMw func(http.Handler) http.Handler) {
	scope := appmw.RequireScope
	// The script routes and the batch share it, so that a script in a batch
	// leaves the same trace as one on its own route.
	scriptRuns := service.NewScriptRunRecorder(disp, db)
	// The streams check their key again on a timer, with the auth middleware
	// and the monthly limit of the account.
	accountLimit := 0
	if cfg != nil {
		accountLimit = cfg.MonthlyRequestLimit
	}
	sseRecheck := newSSEAuthRecheck(authMw, accountLimit)
	// The batch checks its key between two operations. A limit does not stop
	// a batch in progress, thus this check does not apply the account limit:
	// a 429 from it would hide a change of the key.
	batchRecheck := newSSEAuthRecheck(authMw, 0)

	// Readable with the account session only: a scoped key is a subject of the
	// audit, not a reader of it.
	r.Group(func(r chi.Router) {
		r.Use(authMw)
		r.Get("/audit-log", auditLogHandler(db))
	})

	// No usage count, no scope and no endpoint rules: a key must always be able
	// to read what it may do.
	r.Group(func(r chi.Router) {
		r.Use(appmw.AuditRefusedMiddleware(auditRecord))
		r.Use(authMw)
		r.Use(appmw.APIKeyRateLimiter.APIKeyMiddleware)
		r.Get("/key", keyInfoHandler())
		// A group, not r.With: the doc generator reads only a direct r.Delete call.
		r.Group(func(r chi.Router) {
			r.Use(appmw.AuditLogMiddleware(auditRecord))
			r.Delete("/key", keySelfRevokeHandler(db))
		})
	})

	r.Group(func(r chi.Router) {
		// First: the three middleware below can answer 429, and that answer
		// must leave an audit row.
		r.Use(appmw.AuditRefusedMiddleware(auditRecord))
		r.Use(authMw)
		r.Use(appmw.APIKeyRateLimiter.APIKeyMiddleware)
		r.Use(usageMw)
		// Records the denials below too.
		r.Use(appmw.AuditLogMiddleware(auditRecord))
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reqCtx := helpers.GetRequestContext(r)
				if reqCtx != nil && reqCtx.ScopedKey == nil {
					helpers.WriteError(w, http.StatusUnauthorized, "A scoped API key is required for API calls. Create one from your dashboard.")
					return
				}
				// A key needs the scope AND endpoint permission; a deny wins.
				if reqCtx != nil && reqCtx.ScopedKey != nil && !reqCtx.ScopedKey.EndpointPermitted(endpointNames(r)...) {
					helpers.WriteError(w, http.StatusForbidden, "This API key is not permitted to call "+r.URL.Path)
					return
				}
				next.ServeHTTP(w, r)
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEntityRead))
			r.Get("/get", h(mgr, pending, entityGet))
			r.Get("/tables", h(mgr, pending, tablesGet))
			r.Get("/tables/{tableId}", h(mgr, pending, tableGet))
			r.Get("/tables/{tableId}/results", h(mgr, pending, tableResultsGet))
			r.Get("/compendium", h(mgr, pending, compendiumsGet))
			r.Get("/compendium/index", h(mgr, pending, compendiumIndexGet))
			r.Get("/compendium/{pack}/{id}", h(mgr, pending, compendiumDocGet))
			r.Get("/actors/summary", h(mgr, pending, actorsSummary))
			r.Get("/ownership", h(mgr, pending, ownershipGet))
			r.Post("/filter", h(mgr, pending, documentsFilter))
			r.Get("/journals/{uuid}/pages", h(mgr, pending, journalPagesGet))
			r.Get("/journals/{uuid}/pages/{pageId}", h(mgr, pending, journalPageGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEntityWrite))
			r.Post("/create", h(mgr, pending, entityCreate))
			r.Put("/update", h(mgr, pending, entityUpdate))
			r.Delete("/delete", h(mgr, pending, entityDelete))
			r.Post("/give", h(mgr, pending, entityGive))
			r.Post("/remove", h(mgr, pending, entityRemove))
			r.Post("/add-item", h(mgr, pending, itemAdd))
			r.Post("/add-resource", h(mgr, pending, resourceAdd))
			r.Post("/decrease", h(mgr, pending, entityDecrease))
			r.Post("/increase", h(mgr, pending, entityIncrease))
			r.Post("/kill", h(mgr, pending, entityKill))
			r.Post("/tables", h(mgr, pending, tableCreate))
			r.Patch("/tables/{tableId}", h(mgr, pending, tableUpdate))
			r.Delete("/tables/{tableId}", h(mgr, pending, tableDelete))
			r.Post("/tables/{tableId}/reset", h(mgr, pending, tableReset))
			r.Put("/ownership", h(mgr, pending, ownershipSet))
			r.Delete("/ownership", h(mgr, pending, ownershipClear))
			r.Post("/journals/{uuid}/pages", h(mgr, pending, journalPageCreate))
			r.Patch("/journals/{uuid}/pages/{pageId}", h(mgr, pending, journalPageUpdate))
			r.Delete("/journals/{uuid}/pages/{pageId}", h(mgr, pending, journalPageDelete))
			r.Put("/journals/{uuid}/pages/order", h(mgr, pending, journalPagesReorder))
			r.Post("/compendium/index/rebuild", h(mgr, pending, compendiumIndexRebuild))
			r.Post("/actors/{actorId}/hp", h(mgr, pending, actorHpModify))
			r.Patch("/patch", h(mgr, pending, patchApply))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeSearch))
			r.Get("/search", h(mgr, pending, searchGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeRollRead))
			r.Get("/rolls", h(mgr, pending, rollsGet))
			r.Get("/lastroll", h(mgr, pending, lastRollGet))
			r.Get("/rolls/request/{rollRequestId}", h(mgr, pending, rollRequestStatus))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeRollExecute))
			r.Post("/roll", h(mgr, pending, rollPost))
			r.Post("/tables/{tableId}/roll", h(mgr, pending, tableRoll))
			r.Post("/rolls/request", h(mgr, pending, rollRequestCreate))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEventsSubscribe))
			r.Get("/rolls/subscribe", sseRollSubscribe(mgr, sseMgr, sseRecheck))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEncounterRead))
			r.Get("/encounters", h(mgr, pending, encountersGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEncounterManage))
			r.Post("/start-encounter", h(mgr, pending, startEncounter))
			r.Post("/next-turn", h(mgr, pending, nextTurn))
			r.Post("/next-round", h(mgr, pending, nextRound))
			r.Post("/last-turn", h(mgr, pending, lastTurn))
			r.Post("/last-round", h(mgr, pending, lastRound))
			r.Post("/end-encounter", h(mgr, pending, endEncounter))
			r.Post("/add-to-encounter", h(mgr, pending, addToEncounter))
			r.Post("/remove-from-encounter", h(mgr, pending, removeFromEncounter))
			r.Patch("/encounters/{encounterId}/combatants/{combatantId}/initiative", h(mgr, pending, initiativeUpdate))
			r.Post("/encounters/{encounterId}/combatants/{combatantId}/reroll", h(mgr, pending, initiativeReroll))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeMacroList))
			r.Get("/macros", h(mgr, pending, macrosGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeMacroExecute))
			r.Post("/macro/{uuid}/execute", helpers.CreateAPIRoute(mgr, pending, macroExecute(scriptRuns)))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeStructureRead))
			r.Get("/structure", h(mgr, pending, structureGet))
			r.Get("/contents/*", contentsDeprecated)
			r.Get("/get-folder", h(mgr, pending, getFolderRoute))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeStructureWrite))
			r.Post("/create-folder", h(mgr, pending, createFolderRoute))
			r.Delete("/delete-folder", h(mgr, pending, deleteFolderRoute))
		})

		// Utility routes that read entity data, thus the entity read scope.
		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEntityRead))
			r.Get("/selected", h(mgr, pending, selectedGet))
			r.Get("/players", h(mgr, pending, playersGet))
		})

		// POST /select changes the canvas selection, thus a write scope.
		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeCanvasWrite))
			r.Post("/select", h(mgr, pending, selectPost))
		})

		// No group scope: the handler checks the scope, the endpoint rules and
		// the parameter rules of each operation. A new route with no scope
		// group gets no scope check at all, thus give each new route a group.
		r.Post("/batch", batchHandler(mgr, pending, db, scriptRuns, batchRecheck))

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeExecuteJS))
			r.Post("/execute-js", helpers.CreateAPIRoute(mgr, pending, executeJsPost(scriptRuns)))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeUserRead))
			r.Get("/users", h(mgr, pending, usersGet))
			r.Get("/user", h(mgr, pending, userGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeUserWrite))
			r.Post("/user", h(mgr, pending, userCreate))
			r.Put("/user", h(mgr, pending, userUpdate))
			r.Delete("/user", h(mgr, pending, userDelete))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeSceneRead))
			r.Get("/scene", h(mgr, pending, sceneGet))
			r.Get("/scene/image", sceneImageHandler(mgr, pending))
			r.Get("/scene/image/raw", h(mgr, pending, sceneRawImage))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeSceneWrite))
			r.Post("/scene", h(mgr, pending, sceneCreate))
			r.Put("/scene", h(mgr, pending, sceneUpdate))
			r.Delete("/scene", h(mgr, pending, sceneDelete))
			r.Post("/switch-scene", h(mgr, pending, switchScene))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeCanvasRead))
			r.Get("/canvas/{documentType}", h(mgr, pending, canvasGet))
			r.Get("/measure-distance", h(mgr, pending, measureDistance))
			r.Get("/targets", h(mgr, pending, targetsGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeCanvasWrite))
			r.Post("/canvas/{documentType}", h(mgr, pending, canvasCreate))
			r.Put("/canvas/{documentType}", h(mgr, pending, canvasUpdate))
			r.Delete("/canvas/{documentType}", h(mgr, pending, canvasDelete))
			r.Post("/move-token", h(mgr, pending, tokenMove))
			r.Put("/targets", h(mgr, pending, targetsSet))
			r.Delete("/targets", h(mgr, pending, targetsClear))
			r.Put("/canvas/walls/{wallId}/door", h(mgr, pending, doorStateSet))
			r.Post("/canvas/ping", h(mgr, pending, canvasPing))
			r.Post("/spawn-token", h(mgr, pending, tokenSpawn))
			r.Post("/fog/reset", h(mgr, pending, fogReset))
			r.Post("/fog/reveal", h(mgr, pending, fogReveal))
			r.Post("/fog/hide", h(mgr, pending, fogHide))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeChatRead))
			r.Get("/chat", h(mgr, pending, chatGet))
			r.Get("/chat/export", h(mgr, pending, chatExport))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeChatWrite))
			r.Post("/chat", h(mgr, pending, chatSend))
			r.Delete("/chat/{messageId}", h(mgr, pending, chatDeleteMsg))
			r.Delete("/chat", h(mgr, pending, chatFlush))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEventsSubscribe))
			r.Get("/chat/subscribe", sseChatSubscribe(mgr, sseMgr, sseRecheck))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEffectsRead))
			r.Get("/effects", h(mgr, pending, effectsGet))
			r.Get("/effects/list", h(mgr, pending, statusEffectsGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEffectsWrite))
			r.Post("/effects", h(mgr, pending, effectsAdd))
			r.Delete("/effects", h(mgr, pending, effectsRemove))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeWorldInfo))
			r.Get("/world-info", h(mgr, pending, worldInfoGet))
			r.Get("/time", h(mgr, pending, timeGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEnvironmentExport))
			r.Get("/environment-export", h(mgr, pending, environmentExportGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeWorldControl))
			r.Put("/time", h(mgr, pending, timeSet))
			r.Put("/time/date", h(mgr, pending, timeSetDate))
			r.Post("/time/advance", h(mgr, pending, timeAdvance))
			r.Post("/time/advance-to", h(mgr, pending, timeAdvanceTo))
			r.Post("/pause", h(mgr, pending, gamePause))
			r.Post("/resume", h(mgr, pending, gameResume))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopePlaylistControl))
			r.Get("/playlists", h(mgr, pending, playlistsGet))
			r.Post("/playlist/play", h(mgr, pending, playlistPlay))
			r.Post("/playlist/stop", h(mgr, pending, playlistStop))
			r.Post("/playlist/next", h(mgr, pending, playlistNext))
			r.Post("/playlist/volume", h(mgr, pending, playlistVolume))
			r.Post("/play-sound", h(mgr, pending, soundPlay))
			r.Post("/stop-sound", h(mgr, pending, soundStop))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeClientsRead))
			r.Get("/clients", clientsHandler(mgr, cfg, db))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeFileRead))
			r.Get("/file-system", h(mgr, pending, fileSystemGet))
			r.Get("/download", h(mgr, pending, downloadFileGet))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeFileWrite))
			r.Post("/upload", uploadHandler(mgr, pending, cfg))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeSheetRead))
			r.Get("/sheet", sheetHandler(mgr, pending))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeSessionManage))
			r.Post("/session-handshake", sessionHandshakeHandler(db, cfg))
			r.Post("/start-session", sessionStartHandler(db, cfg, headless))
			r.Delete("/end-session", sessionEndHandler(headless))
			r.Get("/session", sessionListHandler(headless, mgr))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeEventsSubscribe))
			r.Get("/hooks/subscribe", sseEventSubscribe(mgr, sseMgr, "hooks", sseRecheck))
			r.Get("/encounters/subscribe", sseEventSubscribe(mgr, sseMgr, "combat", sseRecheck))
			r.Get("/actor/subscribe", sseEventSubscribe(mgr, sseMgr, "actor", sseRecheck))
			r.Get("/scene/subscribe", sseEventSubscribe(mgr, sseMgr, "scene", sseRecheck))
		})

		// Relay-local CRUD, no WS round trip. A webhook is a lasting outbound
		// grant, thus it needs its own scope, not the read-only subscribe scope.
		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopeWebhooksManage))
			r.Post("/webhooks", webhookCreateHandler(db, cfg, webhookDisp))
			r.Get("/webhooks", webhookListHandler(db))
			r.Patch("/webhooks/{webhookId}", webhookUpdateHandler(db, cfg, webhookDisp))
			r.Delete("/webhooks/{webhookId}", webhookDeleteHandler(db, webhookDisp))
		})

		r.Group(func(r chi.Router) {
			r.Use(scope(model.ScopePlayerInteract))
			r.Post("/players/prompt", h(mgr, pending, playerPromptCreate))
			r.Get("/players/prompt/{promptId}", h(mgr, pending, playerPromptStatus))
			r.Post("/players/show-image", h(mgr, pending, showImage))
		})

		// D&D 5e. One mount serves read and write routes, thus the scope comes
		// from the request path.
		r.Group(func(r chi.Router) {
			r.Use(appmw.RequireScopeFor(func(r *http.Request) string {
				return model.Dnd5eScopeForPath(r.URL.Path)
			}))
			r.Mount("/dnd5e", Dnd5eRouter(mgr, pending))
		})
	})
}

// h wraps a route config builder into an http.HandlerFunc via CreateAPIRoute.
func h(mgr *ws.ClientManager, pending *ws.PendingRequests, builder func() helpers.APIRouteConfig) http.HandlerFunc {
	return helpers.CreateAPIRoute(mgr, pending, builder())
}

// Subscribe to real-time roll events via Server-Sent Events (SSE)
//
// Opens a persistent SSE connection that streams roll events as they occur.
// An API key bound to a Foundry user gets the rolls that this user can see in
// Foundry: public rolls, rolls whispered to the user, and the rolls of the user
// that are not blind. With a module older than 4.0.0, a roll event has no
// whisper list, thus a bound key gets the rolls of its own user only.
// @tag Roll
// @param {string} clientId [query] Client ID for the Foundry world
// @param {string} userId [query] Keep the rolls of this Foundry user ID only. Omit it to get the rolls of every user. A key bound to a Foundry user ignores this value and uses its binding
// @returns SSE event stream
func sseRollSubscribe(mgr *ws.ClientManager, sseMgr *helpers.SSEManager, recheck sseAuthRecheck) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sseSubscribeHandler(w, r, mgr, sseMgr, "roll", recheck)
	}
}

// Subscribe to real-time chat events via Server-Sent Events (SSE)
//
// Opens a persistent SSE connection that streams chat events (create, update, delete)
// as they occur in the Foundry world.
// An API key bound to a Foundry user gets the messages that user can read: a
// whisper comes through only when the bound user is a recipient, or the author
// of a message that is not blind.
// @tag Chat
// @param {string} clientId [query] Client ID for the Foundry world
// @param {string} speaker [query] Not implemented. The relay accepts this value and ignores it
// @param {number} type [query] Not implemented. The relay accepts this value and ignores it
// @param {boolean} whisperOnly [query] Only receive whispered messages
// @param {string} userId [query] Foundry user ID or username to scope permissions (omit for GM-level access)
// @returns SSE event stream
func sseChatSubscribe(mgr *ws.ClientManager, sseMgr *helpers.SSEManager, recheck sseAuthRecheck) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sseSubscribeHandler(w, r, mgr, sseMgr, "chat", recheck)
	}
}

// Subscribe to real-time events via Server-Sent Events (SSE)
//
// Opens a persistent SSE connection for the specified event type.
// Supported event types: hooks (all Foundry hooks), combat, actor, scene.
// The hooks, actor and scene streams carry unfiltered document data, thus an API
// key bound to a Foundry user gets 403 on them. Use an unbound key.
// The combat stream stays open to a bound key. The relay filters it: a hidden
// combatant comes through only when the bound user owns it. This is the rule
// that GET /encounters applies, thus the stream and that route agree.
// The relay needs the visibility data that the Foundry module sends with each
// combat event. A module that is too old to send it gets one error event, and
// no combat events, on a bound key.
// @tag Events
// @param {string} clientId [query] Client ID for the Foundry world
// @param {string} hooks [query] Comma-separated hook names to filter (hooks type only)
// @param {string} encounterId [query] Filter by encounter ID (combat type only)
// @param {string} actorUuid [query] Actor UUID to subscribe to. It applies to the actor type only, and it is optional. Omit it to receive the events of every actor on this client
// @param {string} sceneId [query] Scene ID to filter (scene type only)
// @returns SSE event stream
func sseEventSubscribe(mgr *ws.ClientManager, sseMgr *helpers.SSEManager, eventType string, recheck sseAuthRecheck) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sseSubscribeHandler(w, r, mgr, sseMgr, eventType, recheck)
	}
}
