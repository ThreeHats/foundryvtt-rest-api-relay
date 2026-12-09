package model

import (
	"slices"
	"strings"
)

const (
	ScopeEntityRead      = "entity:read"
	ScopeEntityWrite     = "entity:write"
	ScopeRollRead        = "roll:read"
	ScopeRollExecute     = "roll:execute"
	ScopeChatRead        = "chat:read"
	ScopeChatWrite       = "chat:write"
	ScopeEncounterRead   = "encounter:read"
	ScopeEncounterManage = "encounter:manage"
	ScopeMacroList       = "macro:list"
	ScopeMacroExecute    = "macro:execute"
	ScopeMacroWrite      = "macro:write"
	ScopeSceneRead       = "scene:read"
	ScopeSceneWrite      = "scene:write"
	ScopeCanvasRead      = "canvas:read"
	ScopeCanvasWrite     = "canvas:write"
	ScopeEffectsRead     = "effects:read"
	ScopeEffectsWrite    = "effects:write"
	ScopeUserRead        = "user:read"
	ScopeUserWrite       = "user:write"
	ScopeFileRead        = "file:read"
	ScopeFileWrite       = "file:write"
	ScopePlaylistControl = "playlist:control"
	ScopeWorldInfo       = "world:info"
	ScopeWorldControl    = "world:control"
	ScopeClientsRead     = "clients:read"
	ScopeSheetRead       = "sheet:read"
	ScopeSheetInteract   = "sheet:interact"
	ScopeEventsSubscribe = "events:subscribe"
	ScopeWebhooksManage  = "webhooks:manage"
	ScopeSessionManage   = "session:manage"
	ScopeExecuteJS       = "execute-js"
	ScopeSearch          = "search"
	ScopeStructureRead   = "structure:read"
	ScopeStructureWrite  = "structure:write"
	ScopeDnd5eRead       = "dnd5e:read"
	ScopeDnd5eWrite      = "dnd5e:write"
	ScopePlayerInteract  = "player:interact"
	// Not in DefaultScopes: returns every world setting, incl. module config.
	ScopeEnvironmentExport = "environment:export"
)

// DefaultScopes is read-only: no execute-js, no macro:execute, no write scope,
// and no scope that leaves a lasting grant behind, such as webhooks:manage.
// sheet:read is the static screenshot only; sheet:interact drives a live sheet.
var DefaultScopes = []string{
	ScopeEntityRead,
	ScopeRollRead,
	ScopeChatRead,
	ScopeEncounterRead,
	ScopeMacroList,
	ScopeSceneRead,
	ScopeCanvasRead,
	ScopeEffectsRead,
	ScopeUserRead,
	ScopeFileRead,
	ScopeWorldInfo,
	ScopeClientsRead,
	ScopeSheetRead,
	ScopeEventsSubscribe,
	ScopeSearch,
	ScopeStructureRead,
	ScopeDnd5eRead,
}

var AllScopes = []string{
	ScopeEntityRead, ScopeEntityWrite,
	ScopeRollRead, ScopeRollExecute,
	ScopeChatRead, ScopeChatWrite,
	ScopeEncounterRead, ScopeEncounterManage,
	ScopeMacroList, ScopeMacroExecute, ScopeMacroWrite,
	ScopeSceneRead, ScopeSceneWrite,
	ScopeCanvasRead, ScopeCanvasWrite,
	ScopeEffectsRead, ScopeEffectsWrite,
	ScopeUserRead, ScopeUserWrite,
	ScopeFileRead, ScopeFileWrite,
	ScopePlaylistControl,
	ScopeWorldInfo,
	ScopeWorldControl,
	ScopeClientsRead,
	ScopeSheetRead, ScopeSheetInteract,
	ScopeEventsSubscribe,
	ScopeWebhooksManage,
	ScopeSessionManage,
	ScopeExecuteJS,
	ScopeSearch,
	ScopeStructureRead, ScopeStructureWrite,
	ScopeDnd5eRead, ScopeDnd5eWrite,
	ScopePlayerInteract,
	ScopeEnvironmentExport,
}

// ActionToScopeRequired gates each WS action sent over the cross-world tunnel.
// Keys MUST match the message `type` strings the relay forwards to target
// modules. An unlisted action always fails, so add every new action here.
var ActionToScopeRequired = map[string]string{
	"get":                      ScopeEntityRead,
	"create":                   ScopeEntityWrite,
	"update":                   ScopeEntityWrite,
	"delete":                   ScopeEntityWrite,
	"give":                     ScopeEntityWrite,
	"remove":                   ScopeEntityWrite,
	"add-item":                 ScopeEntityWrite,
	"add-resource":             ScopeEntityWrite,
	"decrease":                 ScopeEntityWrite,
	"increase":                 ScopeEntityWrite,
	"kill":                     ScopeEntityWrite,
	"search":                   ScopeSearch,
	"rolls":                    ScopeRollRead,
	"last-roll":                ScopeRollRead,
	"roll":                     ScopeRollExecute,
	"chat-messages":            ScopeChatRead,
	"chat-send":                ScopeChatWrite,
	"encounters":               ScopeEncounterRead,
	"start-encounter":          ScopeEncounterManage,
	"next-turn":                ScopeEncounterManage,
	"next-round":               ScopeEncounterManage,
	"last-turn":                ScopeEncounterManage,
	"last-round":               ScopeEncounterManage,
	"end-encounter":            ScopeEncounterManage,
	"add-to-encounter":         ScopeEncounterManage,
	"remove-from-encounter":    ScopeEncounterManage,
	"macros":                   ScopeMacroList,
	"macro-execute":            ScopeMacroExecute,
	"create-macro":             ScopeMacroWrite,
	"update-macro":             ScopeMacroWrite,
	"delete-macro":             ScopeMacroWrite,
	"get-scene":                ScopeSceneRead,
	"create-scene":             ScopeSceneWrite,
	"update-scene":             ScopeSceneWrite,
	"delete-scene":             ScopeSceneWrite,
	"switch-scene":             ScopeSceneWrite,
	"get-users":                ScopeUserRead,
	"get-user":                 ScopeUserRead,
	"create-user":              ScopeUserWrite,
	"update-user":              ScopeUserWrite,
	"delete-user":              ScopeUserWrite,
	"file-system":              ScopeFileRead,
	"download-file":            ScopeFileRead,
	"upload-file":              ScopeFileWrite,
	"create-folder":            ScopeStructureWrite,
	"delete-folder":            ScopeStructureWrite,
	"structure":                ScopeStructureRead,
	"get-folder":               ScopeStructureRead,
	"sheet-screenshot":         ScopeSheetRead,
	"scene-screenshot":         ScopeSceneRead,
	"scene-raw-image":          ScopeSceneRead,
	"get-playlists":            ScopePlaylistControl,
	"playlist-play":            ScopePlaylistControl,
	"playlist-stop":            ScopePlaylistControl,
	"playlist-next":            ScopePlaylistControl,
	"playlist-volume":          ScopePlaylistControl,
	"play-sound":               ScopePlaylistControl,
	"stop-sound":               ScopePlaylistControl,
	"world-info":               ScopeWorldInfo,
	"environment-export":       ScopeEnvironmentExport,
	"server-url":               ScopeWorldInfo,
	"get-canvas-documents":     ScopeCanvasRead,
	"create-canvas-document":   ScopeCanvasWrite,
	"update-canvas-document":   ScopeCanvasWrite,
	"delete-canvas-document":   ScopeCanvasWrite,
	"move-token":               ScopeCanvasWrite,
	"execute-js":               ScopeExecuteJS,
	"tables":                   ScopeEntityRead,
	"get-table":                ScopeEntityRead,
	"get-table-results":        ScopeEntityRead,
	"roll-table":               ScopeRollExecute,
	"create-table":             ScopeEntityWrite,
	"update-table":             ScopeEntityWrite,
	"delete-table":             ScopeEntityWrite,
	"reset-table":              ScopeEntityWrite,
	"advance-time":             ScopeWorldControl,
	"set-time":                 ScopeWorldControl,
	"get-time":                 ScopeWorldInfo,
	"set-time-date":            ScopeWorldControl,
	"advance-time-to":          ScopeWorldControl,
	"pause-game":               ScopeWorldControl,
	"resume-game":              ScopeWorldControl,
	"get-targets":              ScopeCanvasRead,
	"set-targets":              ScopeCanvasWrite,
	"clear-targets":            ScopeCanvasWrite,
	"update-initiative":        ScopeEncounterManage,
	"reroll-initiative":        ScopeEncounterManage,
	"list-compendiums":         ScopeEntityRead,
	"get-compendium-document":  ScopeEntityRead,
	"get-ownership":            ScopeEntityRead,
	"set-ownership":            ScopeEntityWrite,
	"clear-ownership":          ScopeEntityWrite,
	"filter-documents":         ScopeEntityRead,
	"set-door-state":           ScopeCanvasWrite,
	"export-chat":              ScopeChatRead,
	"roll-request-create":      ScopeRollExecute,
	"roll-request-status":      ScopeRollRead,
	"rebuild-compendium-index": ScopeEntityWrite,
	"get-compendium-index":     ScopeEntityRead,
	"actor-summary":            ScopeEntityRead,
	"trigger-ping":             ScopeCanvasWrite,
	"reset-fog":                ScopeCanvasWrite,
	"fog-reveal":               ScopeCanvasWrite,
	"fog-hide":                 ScopeCanvasWrite,
	"journal-pages-get":        ScopeEntityRead,
	"journal-page-get":         ScopeEntityRead,
	"journal-page-create":      ScopeEntityWrite,
	"journal-page-update":      ScopeEntityWrite,
	"journal-page-delete":      ScopeEntityWrite,
	"journal-pages-reorder":    ScopeEntityWrite,
	"player-prompt-create":     ScopePlayerInteract,
	"player-prompt-status":     ScopePlayerInteract,
	"show-image":               ScopePlayerInteract,
	"spawn-token":              ScopeCanvasWrite,
	"modify-hp":                ScopeEntityWrite,
	"apply-patch":              ScopeEntityWrite,
	"entity":                   ScopeEntityRead,
	"contents":                 ScopeStructureRead,
	"select":                   ScopeCanvasWrite,
	"selected":                 ScopeEntityRead,
	"players":                  ScopeEntityRead,
	"measure-distance":         ScopeCanvasRead,
	"chat-delete":              ScopeChatWrite,
	"chat-flush":               ScopeChatWrite,
	"get-effects":              ScopeEffectsRead,
	"get-status-effects":       ScopeEffectsRead,
	"add-effect":               ScopeEffectsWrite,
	"remove-effect":            ScopeEffectsWrite,

	// D&D 5e surface. The two routes that only read need dnd5e:read. Every
	// other route changes the actor, thus it needs dnd5e:write.
	"get-actor-details":   ScopeDnd5eRead,
	"get-concentration":   ScopeDnd5eRead,
	"modify-item-charges": ScopeDnd5eWrite,
	"use-ability":         ScopeDnd5eWrite,
	"use-feature":         ScopeDnd5eWrite,
	"use-spell":           ScopeDnd5eWrite,
	"use-item":            ScopeDnd5eWrite,
	"short-rest":          ScopeDnd5eWrite,
	"long-rest":           ScopeDnd5eWrite,
	"skill-check":         ScopeDnd5eWrite,
	"ability-save":        ScopeDnd5eWrite,
	"ability-check":       ScopeDnd5eWrite,
	"death-save":          ScopeDnd5eWrite,
	"modify-experience":   ScopeDnd5eWrite,
	"break-concentration": ScopeDnd5eWrite,
	"concentration-save":  ScopeDnd5eWrite,
	"equip-item":          ScopeDnd5eWrite,
	"attune-item":         ScopeDnd5eWrite,
	"transfer-currency":   ScopeDnd5eWrite,
	"modify-currency":     ScopeDnd5eWrite,
	"prepare-spell":       ScopeDnd5eWrite,
}

// dnd5eReadPaths names the /dnd5e routes that only read. The HTTP router gates
// the whole /dnd5e mount, thus it reads the scope from the request path.
var dnd5eReadPaths = map[string]bool{
	"/dnd5e/get-actor-details": true,
	"/dnd5e/concentration":     true,
}

// Dnd5eScopeForPath gives the scope that a /dnd5e request path needs. A path
// that is not a known read route gets dnd5e:write, the safe direction.
func Dnd5eScopeForPath(path string) string {
	if dnd5eReadPaths[path] {
		return ScopeDnd5eRead
	}
	return ScopeDnd5eWrite
}

// ActionToRoutePath lets POST /batch and the client WebSocket API (neither of
// which goes through chi) apply a key's endpoint allow/denylist. Without it, a
// key denied /execute-js could still reach execute-js inside a batch.
//
// Paths are route templates. An HTTP request is checked against its template
// AND its concrete path, thus a rule written as "/tables/{tableId}" holds on
// every transport, and a rule naming one instance, such as "/tables/abc",
// applies over HTTP only: a batch or WebSocket call carries no concrete path.
//
// Every action in PendingRequestTypes needs an entry; a handler-package test
// fails on a missing entry or one naming a path no route serves.
var ActionToRoutePath = map[string]string{
	// Entity read
	"entity":                  "/get",
	"tables":                  "/tables",
	"get-table":               "/tables/{tableId}",
	"get-table-results":       "/tables/{tableId}/results",
	"list-compendiums":        "/compendium",
	"get-compendium-index":    "/compendium/index",
	"get-compendium-document": "/compendium/{pack}/{id}",
	"actor-summary":           "/actors/summary",
	"get-ownership":           "/ownership",
	"filter-documents":        "/filter",
	"journal-pages-get":       "/journals/{uuid}/pages",
	"journal-page-get":        "/journals/{uuid}/pages/{pageId}",

	// Entity write
	"create":                   "/create",
	"update":                   "/update",
	"delete":                   "/delete",
	"give":                     "/give",
	"remove":                   "/remove",
	"add-item":                 "/add-item",
	"add-resource":             "/add-resource",
	"decrease":                 "/decrease",
	"increase":                 "/increase",
	"kill":                     "/kill",
	"create-table":             "/tables",
	"update-table":             "/tables/{tableId}",
	"delete-table":             "/tables/{tableId}",
	"reset-table":              "/tables/{tableId}/reset",
	"set-ownership":            "/ownership",
	"clear-ownership":          "/ownership",
	"journal-page-create":      "/journals/{uuid}/pages",
	"journal-page-update":      "/journals/{uuid}/pages/{pageId}",
	"journal-page-delete":      "/journals/{uuid}/pages/{pageId}",
	"journal-pages-reorder":    "/journals/{uuid}/pages/order",
	"rebuild-compendium-index": "/compendium/index/rebuild",
	"modify-hp":                "/actors/{actorId}/hp",
	"apply-patch":              "/patch",

	// Search
	"search": "/search",

	// Rolls
	"rolls":               "/rolls",
	"last-roll":           "/lastroll",
	"roll-request-status": "/rolls/request/{rollRequestId}",
	"roll":                "/roll",
	"roll-table":          "/tables/{tableId}/roll",
	"roll-request-create": "/rolls/request",

	// Encounters
	"encounters":            "/encounters",
	"start-encounter":       "/start-encounter",
	"next-turn":             "/next-turn",
	"next-round":            "/next-round",
	"last-turn":             "/last-turn",
	"last-round":            "/last-round",
	"end-encounter":         "/end-encounter",
	"add-to-encounter":      "/add-to-encounter",
	"remove-from-encounter": "/remove-from-encounter",
	"update-initiative":     "/encounters/{encounterId}/combatants/{combatantId}/initiative",
	"reroll-initiative":     "/encounters/{encounterId}/combatants/{combatantId}/reroll",

	// Macros
	"macros":        "/macros",
	"macro-execute": "/macro/{uuid}/execute",

	// Structure
	"structure":     "/structure",
	"contents":      "/contents/*",
	"get-folder":    "/get-folder",
	"create-folder": "/create-folder",
	"delete-folder": "/delete-folder",

	// Utility
	"select":     "/select",
	"selected":   "/selected",
	"players":    "/players",
	"execute-js": "/execute-js",

	// Users
	"get-users":   "/users",
	"get-user":    "/user",
	"create-user": "/user",
	"update-user": "/user",
	"delete-user": "/user",

	// Scenes
	"get-scene":        "/scene",
	"scene-screenshot": "/scene/image",
	"scene-raw-image":  "/scene/image/raw",
	"create-scene":     "/scene",
	"update-scene":     "/scene",
	"delete-scene":     "/scene",
	"switch-scene":     "/switch-scene",

	// Canvas
	"get-canvas-documents":   "/canvas/{documentType}",
	"measure-distance":       "/measure-distance",
	"get-targets":            "/targets",
	"create-canvas-document": "/canvas/{documentType}",
	"update-canvas-document": "/canvas/{documentType}",
	"delete-canvas-document": "/canvas/{documentType}",
	"move-token":             "/move-token",
	"set-targets":            "/targets",
	"clear-targets":          "/targets",
	"set-door-state":         "/canvas/walls/{wallId}/door",
	"trigger-ping":           "/canvas/ping",
	"spawn-token":            "/spawn-token",
	"reset-fog":              "/fog/reset",
	"fog-reveal":             "/fog/reveal",
	"fog-hide":               "/fog/hide",

	// Chat
	"chat-messages": "/chat",
	"export-chat":   "/chat/export",
	"chat-send":     "/chat",
	"chat-delete":   "/chat/{messageId}",
	"chat-flush":    "/chat",

	// Effects
	"get-effects":        "/effects",
	"get-status-effects": "/effects/list",
	"add-effect":         "/effects",
	"remove-effect":      "/effects",

	// World info and control
	"world-info":         "/world-info",
	"get-time":           "/time",
	"environment-export": "/environment-export",
	"set-time":           "/time",
	"set-time-date":      "/time/date",
	"advance-time":       "/time/advance",
	"advance-time-to":    "/time/advance-to",
	"pause-game":         "/pause",
	"resume-game":        "/resume",

	// Playlists
	"get-playlists":   "/playlists",
	"playlist-play":   "/playlist/play",
	"playlist-stop":   "/playlist/stop",
	"playlist-next":   "/playlist/next",
	"playlist-volume": "/playlist/volume",
	"play-sound":      "/play-sound",
	"stop-sound":      "/stop-sound",

	// Files
	"file-system":   "/file-system",
	"download-file": "/download",
	"upload-file":   "/upload",

	// Sheet
	"sheet-screenshot": "/sheet",

	// Player interaction
	"player-prompt-create": "/players/prompt",
	"player-prompt-status": "/players/prompt/{promptId}",
	"show-image":           "/players/show-image",

	// D&D 5e
	"get-actor-details":   "/dnd5e/get-actor-details",
	"modify-item-charges": "/dnd5e/modify-item-charges",
	"use-ability":         "/dnd5e/use-ability",
	"use-feature":         "/dnd5e/use-feature",
	"use-spell":           "/dnd5e/use-spell",
	"use-item":            "/dnd5e/use-item",
	"short-rest":          "/dnd5e/short-rest",
	"long-rest":           "/dnd5e/long-rest",
	"skill-check":         "/dnd5e/skill-check",
	"ability-save":        "/dnd5e/ability-save",
	"ability-check":       "/dnd5e/ability-check",
	"death-save":          "/dnd5e/death-save",
	"modify-experience":   "/dnd5e/modify-experience",
	"get-concentration":   "/dnd5e/concentration",
	"break-concentration": "/dnd5e/break-concentration",
	"concentration-save":  "/dnd5e/concentration-save",
	"equip-item":          "/dnd5e/equip-item",
	"attune-item":         "/dnd5e/attune-item",
	"transfer-currency":   "/dnd5e/transfer-currency",
	"modify-currency":     "/dnd5e/modify-currency",
	"prepare-spell":       "/dnd5e/prepare-spell",
}

// RoutePathForAction: an action with no path cannot be checked against a key's
// endpoint allow/denylist, so the caller MUST refuse it.
func RoutePathForAction(action string) (string, bool) {
	path, ok := ActionToRoutePath[action]
	return path, ok
}

// ScopeForAction: an unknown action MUST be refused, never let through.
func ScopeForAction(action string) (string, bool) {
	scope, ok := ActionToScopeRequired[action]
	return scope, ok
}

var validScopes map[string]bool

func init() {
	validScopes = make(map[string]bool, len(AllScopes))
	for _, s := range AllScopes {
		validScopes[s] = true
	}
}

// LegacyScopeAliases maps a scope name the relay no longer publishes to the
// scopes that replace it. An input boundary accepts an alias and stores the
// replacements, thus an integration written against the old name keeps exactly
// the reach it had. The startup migration reads the same map, so the rename has
// one definition. An alias is NOT in AllScopes: it stays out of the published
// catalog and out of the dashboard scope picker.
var LegacyScopeAliases = map[string][]string{
	"dnd5e": {ScopeDnd5eRead, ScopeDnd5eWrite},
}

// IsValidScope reports membership of the catalog. It refuses a legacy alias:
// only ValidateScopes, the input gate, accepts one.
func IsValidScope(scope string) bool {
	return validScopes[scope]
}

// IsAcceptedScope reports what an input boundary may take: a catalog scope or a
// legacy alias.
func IsAcceptedScope(scope string) bool {
	if validScopes[scope] {
		return true
	}
	_, alias := LegacyScopeAliases[scope]
	return alias
}

// NormalizeScopes replaces every legacy alias with the scopes it stands for and
// removes duplicates, keeping the order of first use. An unknown scope stays in
// place, so ValidateScopes still refuses it.
func NormalizeScopes(scopes []string) []string {
	if len(scopes) == 0 {
		return nil
	}
	out := make([]string, 0, len(scopes))
	seen := make(map[string]bool, len(scopes))
	add := func(scope string) {
		if seen[scope] {
			return
		}
		seen[scope] = true
		out = append(out, scope)
	}
	for _, scope := range scopes {
		if replacements, ok := LegacyScopeAliases[scope]; ok {
			for _, replacement := range replacements {
				add(replacement)
			}
			continue
		}
		add(scope)
	}
	return out
}

// ValidateAndNormalizeScopes is the one call an input boundary makes. It
// returns the list to store and the first refused scope, or "". Validation and
// normalization stay together, thus no boundary can store a legacy alias.
func ValidateAndNormalizeScopes(scopes []string) ([]string, string) {
	if invalid := ValidateScopes(scopes); invalid != "" {
		return nil, invalid
	}
	return NormalizeScopes(scopes), ""
}

func HasScope(scopes []string, required string) bool {
	return slices.Contains(scopes, required)
}

func ParseScopes(csv string) []string {
	csv = strings.TrimSpace(csv)
	if csv == "" {
		return nil
	}
	parts := strings.Split(csv, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func ScopesString(scopes []string) string {
	return strings.Join(scopes, ",")
}

// EmptyScopeName is what ValidateScopes reports for an empty scope name. A bare
// "" is the answer that means "every scope is valid", thus an empty name needs
// a name of its own or it passes the gate.
const EmptyScopeName = `""`

// ValidateScopes is the input gate: it returns the first scope that is neither
// a catalog scope nor a legacy alias, or "".
func ValidateScopes(scopes []string) string {
	for _, s := range scopes {
		if s == "" {
			return EmptyScopeName
		}
		if !IsAcceptedScope(s) {
			return s
		}
	}
	return ""
}

func DefaultScopesString() string {
	return ScopesString(DefaultScopes)
}
