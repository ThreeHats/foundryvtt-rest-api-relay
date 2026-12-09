package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

func clientIDParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "clientId", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Client ID for the Foundry world"}
}
func userIDParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "userId", From: []helpers.ParamSource{helpers.FromQuery, helpers.FromBody}, Type: helpers.TypeString, Description: "Foundry user ID or username to scope permissions (omit for GM-level access)"}
}
func uuidParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "uuid", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "UUID of the entity to retrieve (optional if selected=true)"}
}
func selectedParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "selected", From: []helpers.ParamSource{helpers.FromQuery, helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to get the selected entity"}
}

var bqParam = []helpers.ParamSource{helpers.FromBody, helpers.FromQuery}

// documentWriteTimeout is the wait for the module answer to a document write.
// A large document can need more than the default of CreateAPIRoute.
const documentWriteTimeout = 30 * time.Second

// The limits of the fields parameter of GET /get. The module has the same
// limits, because /batch and /ws/api send fields to it with no relay check.
const (
	maxFieldPaths   = 50
	maxFieldPathLen = 200
)

// fieldPathsError gives the error text for a fields value that is not valid,
// or "" for a valid value. A value is a comma list of dot paths. An empty
// path does not count. Only GET /get calls this function, and its fields is
// a query string. The array form goes through /batch and /ws/api, which run
// no route validator, thus the module makes the check there.
func fieldPathsError(value any) string {
	if value == nil {
		return ""
	}
	text, ok := value.(string)
	if !ok {
		return "'fields' must be a comma list of paths or an array of strings"
	}
	count := 0
	for _, path := range strings.Split(text, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		count++
		if utf8.RuneCountInString(path) > maxFieldPathLen {
			return fmt.Sprintf("A path in 'fields' can hold %d characters at most", maxFieldPathLen)
		}
	}
	if count > maxFieldPaths {
		return fmt.Sprintf("'fields' can hold %d paths at most", maxFieldPaths)
	}
	return ""
}

// Get entity details
//
// Returns the details of one entity. To get only a part of the entity, name
// the fields in the fields parameter. The response then has only those
// fields, with _id and uuid. The relay sends fields to the module, and the
// module removes the other fields after its permission check. Thus, for a
// key that is limited to a Foundry user, fields cannot show data that the
// user does not get without it. The fields parameter needs module 4.0.0. An
// older module ignores it and returns the full entity.
// @tag Entity
// @returns Entity details object containing requested information
func entityGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "entity",
		OptionalParams: []helpers.ParamDef{clientIDParam(), uuidParam(), selectedParam(),
			{Name: "actor", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Return the actor of specified entity"},
			{Name: "fields", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Comma list of the fields to return, as dot paths, for example `name,system.attributes.hp,items.name`. A path that goes through an array applies to each element: `items.name` gives the name of each item. The response keeps `_id` and `uuid` at the top level and in each array element. The module ignores a path that the entity does not have. With `selected=true`, the list applies to each entity. Limits: 50 paths, and 200 characters for each path. Needs module 4.0.0"},
			userIDParam()},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if msg := fieldPathsError(params["fields"]); msg != "" {
				return map[string]any{"error": msg}, true
			}
			return nil, false
		},
	}
}

// Create a new entity
//
// Creates a new entity in the Foundry world. To put the entity in a folder,
// send the folder ID in the folder parameter, or keep the folder field inside
// data. Each of the two takes the folder ID or the folder UUID. The folder
// parameter wins. Thus a document that you copy from GET /get keeps its folder. When the folder field inside data is not a folder of this
// world for this document type, the entity gets no folder and the response
// has a warning. With override, an entity that exists stays in its folder
// when the request names no folder. The folder field inside data needs module
// 4.0.0. An older module ignores it and puts the entity at the root.
//
// To create a macro, send the entityType Macro, for example
// `{"entityType": "Macro", "data": {"name": "Hello", "type": "script", "command": "ui.notifications.info('Hello')"}}`.
// A macro holds code, thus two conditions apply. The key must have the
// macro:write scope, and a GM must turn on "Allow Macro Creation/Editing" in
// the settings of the REST API module.
// @tag Entity
// @returns Result of the entity creation operation
func entityCreate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "create", Timeout: documentWriteTimeout,
		RequiredParams: []helpers.ParamDef{
			{Name: "entityType", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "Document type of entity to create (Scene, Actor, Item, JournalEntry, RollTable, Cards, Macro, Playlist, ext.)"},
			{Name: "data", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Required: true, Description: "Data for the new entity"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), {Name: "folder", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "ID of the folder for the new entity, for example `Xyz123AbCdEfGhIj`. This parameter wins over a `folder` field inside `data`. Without this parameter, module 4.0.0 uses the `folder` field inside `data`. With no folder in the request, the new entity has no folder. Module 4.0.0 accepts the folder ID and the folder UUID (`Folder.Xyz123AbCdEfGhIj`), in this parameter and in the `folder` field inside `data`. For module 3.4.1, give the ID, not the UUID: remove `Folder.` from a folder UUID"}, {Name: "keepId", From: bqParam, Type: helpers.TypeBoolean, Description: "If true, preserve the _id from the provided data instead of generating a new one"}, {Name: "override", From: bqParam, Type: helpers.TypeBoolean, Description: "If true and keepId is set, replace any existing entity with the same ID"}, userIDParam()},
	}
}

// Update an entity
//
// Updates an entity that exists in the Foundry world. The UUID can name an
// entry of a compendium pack, for example
// Compendium.world.my-pack.Item.Xyz123AbCdEfGhIj. The pack must not be locked:
// Foundry refuses a write to a locked pack, and the response then has the
// Foundry error. The relay does not unlock a pack.
//
// An embedded document in the data that the entity does not have is made.
// For example, a journal update with a page in `data.pages` makes that page,
// also when the `_id` is the ID of a page that was deleted before.
// @tag Entity
// @returns Result of the entity update operation
func entityUpdate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "update",
		Timeout:        documentWriteTimeout,
		RequiredParams: []helpers.ParamDef{{Name: "data", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Required: true, Description: "Object containing the fields to update"}},
		OptionalParams: []helpers.ParamDef{clientIDParam(), uuidParam(), selectedParam(), {Name: "actor", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Whether to update the actor of specified entity"}, userIDParam()},
	}
}

// Delete an entity
//
// Deletes an entity from the Foundry world. The UUID can name an entry of a
// compendium pack, for example Compendium.world.my-pack.Item.Xyz123AbCdEfGhIj.
// The pack must not be locked: Foundry refuses a write to a locked pack, and
// the response then has the Foundry error. The relay does not unlock a pack.
// @tag Entity
// @returns Result of the entity deletion operation
func entityDelete() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "delete", Timeout: documentWriteTimeout, OptionalParams: []helpers.ParamDef{clientIDParam(), uuidParam(), selectedParam(), userIDParam()}}
}

// Give an item to another entity
//
// Transfers an item from one entity to another.
// @tag Entity
// @returns Result of the give operation
func entityGive() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "give",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "fromUuid", From: []helpers.ParamSource{helpers.FromBody}, Description: "UUID of the entity giving the item"},
			{Name: "toUuid", From: []helpers.ParamSource{helpers.FromBody}, Description: "UUID of the entity receiving the item"},
			selectedParam(),
			{Name: "itemUuid", From: []helpers.ParamSource{helpers.FromBody}, Description: "UUID of the item to give"},
			{Name: "itemName", From: []helpers.ParamSource{helpers.FromBody}, Description: "Name of the item to give (alternative to itemUuid)"},
			{Name: "quantity", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Quantity of items to give"},
			userIDParam(),
		},
	}
}

// Remove an item from an entity
//
// Removes an item from the inventory of an entity.
// @tag Entity
// @returns Result of the remove operation
func entityRemove() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "remove",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "actorUuid", From: []helpers.ParamSource{helpers.FromBody}, Description: "UUID of the actor to remove the item from"},
			selectedParam(),
			{Name: "itemUuid", From: []helpers.ParamSource{helpers.FromBody}, Description: "UUID of the item to remove"},
			{Name: "itemName", From: []helpers.ParamSource{helpers.FromBody}, Description: "Name of the item to remove (alternative to itemUuid)"},
			{Name: "quantity", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Quantity of items to remove"},
			userIDParam(),
		},
	}
}

// Add an item to an actor
//
// Adds an item to the inventory of an actor. Identify the actor by UUID or
// by name. Identify the source item by UUID (world or compendium) or by name.
// A stackable item type merges onto an identical item on the actor. A unique
// type, such as a spell or a feature, always creates a new embedded item.
// When a claimed user handles the request, that user must be an owner of
// the actor.
// @tag Entity
// @returns Result of the add-item operation with the resulting item UUID and quantity
func itemAdd() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "add-item",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "actorUuid", From: bqParam, Description: "UUID of the actor to add the item to (optional if actorName provided)"},
			{Name: "actorName", From: bqParam, Description: "Name of the actor (optional if actorUuid provided)"},
			{Name: "itemUuid", From: bqParam, Description: "UUID of the source item, from the world or a compendium (optional if itemName provided)"},
			{Name: "itemName", From: bqParam, Description: "Name of the source item, matched via the search index (optional if itemUuid provided)"},
			{Name: "quantity", From: bqParam, Type: helpers.TypeNumber, Description: "Quantity to add (default: 1)"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if !params.Has("actorUuid") && !params.Has("actorName") {
				return map[string]any{"error": "'actorUuid' or 'actorName' is required"}, true
			}
			if !params.Has("itemUuid") && !params.Has("itemName") {
				return map[string]any{"error": "'itemUuid' or 'itemName' is required"}, true
			}
			return nil, false
		},
	}
}

// Add or adjust a named resource on an actor
//
// Changes a named resource pool on an actor by a signed amount. Identify the
// actor by UUID or by name. Use a negative amount to remove. Each game system
// keeps resources in a different shape, thus the game system must be supported.
// When a claimed user handles the request, that user must be an owner of
// the actor.
// @tag Entity
// @returns Result of the add-resource operation with the updated resource state
func resourceAdd() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "add-resource",
		RequiredParams: []helpers.ParamDef{
			{Name: "resourceName", From: bqParam, Type: helpers.TypeString, Required: true, Description: "Name of the resource to add or adjust"},
			{Name: "amount", From: bqParam, Type: helpers.TypeNumber, Required: true, Description: "Amount to add (positive) or remove (negative)"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "actorUuid", From: bqParam, Description: "UUID of the actor (optional if actorName provided)"},
			{Name: "actorName", From: bqParam, Description: "Name of the actor (optional if actorUuid provided)"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if !params.Has("actorUuid") && !params.Has("actorName") {
				return map[string]any{"error": "'actorUuid' or 'actorName' is required"}, true
			}
			return nil, false
		},
	}
}

// Decrease an attribute
//
// Decreases a numeric attribute of an entity by the specified amount.
// @tag Entity
// @returns Result of the decrease operation
func entityDecrease() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "decrease",
		RequiredParams: []helpers.ParamDef{
			{Name: "attribute", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "The attribute to decrease (e.g., hp.value)"},
			{Name: "amount", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Required: true, Description: "The amount to decrease by"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), uuidParam(), selectedParam(), userIDParam()},
	}
}

// Increase an attribute
//
// Increases a numeric attribute of an entity by the specified amount.
// @tag Entity
// @returns Result of the increase operation
func entityIncrease() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "increase",
		RequiredParams: []helpers.ParamDef{
			{Name: "attribute", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "The attribute to increase (e.g., hp.value)"},
			{Name: "amount", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Required: true, Description: "The amount to increase by"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), uuidParam(), selectedParam(), userIDParam()},
	}
}

// Kill an entity
//
// Sets the HP of the entity to 0.
// @tag Entity
// @returns Result of the kill operation
func entityKill() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "kill", OptionalParams: []helpers.ParamDef{clientIDParam(), uuidParam(), selectedParam(), userIDParam()}}
}

// Search entities
//
// Searches for entities in the Foundry world with a query string. The search
// covers world entities and compendiums, and uses the built-in search engine.
// No third-party module is necessary. The engine ranks the results by relevance
// in this order: exact match, prefix match, substring match, word-prefix match,
// and subsequence match.
//
// Three filters keep only the documents of players: hasPlayerOwner,
// ownerActive and assignedCharacter. They combine with AND, and the limit
// applies after them. A compendium entry never passes one of them. They need
// module 4.0.0. An older module ignores them and returns each match, with no
// error.
// @tag Search
// @returns Search results containing matching entities
func searchGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "search",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "query", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Search query string (omit to browse all entities matching filter)"},
			{Name: "filter", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Filter string — simple: filter=\"Actor\"; compound: filter=\"documentType:Item,subType:weapon\". Supported keys: documentType, subType, folder, package, resultType"},
			{Name: "excludeCompendiums", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Exclude compendium entries from results (default: false — compendiums are included by default)"},
			{Name: "limit", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Maximum number of results to return (default: 200, max: 500)"},
			{Name: "minified", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Return minimal fields only — uuid, id, name, img, documentType (default: false)"},
			{Name: "ownedByUserId", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Filter results to only documents the specified Foundry user (ID or username) has Owner permission on"},
			{Name: "hasPlayerOwner", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "If true, keep only the documents on which a user who is not a GM has Owner permission (default: false). Needs module 4.0.0"},
			{Name: "ownerActive", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "If true, keep only the documents on which a user who is not a GM, and who is logged in now, has Owner permission (default: false). Needs module 4.0.0"},
			{Name: "assignedCharacter", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "If true, keep only the actors that are the assigned character of a user who is not a GM (default: false). Needs module 4.0.0"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if !params.Has("query") && !params.Has("filter") {
				return map[string]any{"error": "'query' or 'filter' is required"}, true
			}
			return nil, false
		},
	}
}

// Get recent rolls
//
// Returns a list of up to 20 recent rolls from the Foundry world.
// @tag Roll
// @returns An array of recent rolls with details
func rollsGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "rolls", OptionalParams: []helpers.ParamDef{clientIDParam(), {Name: "limit", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Optional limit on the number of rolls to return (default is 20)"}, userIDParam()}}
}

// Get the last roll
//
// Returns the most recent roll from the Foundry world.
// @tag Roll
// @returns The most recent roll with details
func lastRollGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "last-roll", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Make a roll
//
// Executes a roll with the specified formula.
// @tag Roll
// @returns Result of the roll operation
func rollPost() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "roll",
		RequiredParams: []helpers.ParamDef{
			{Name: "formula", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "The roll formula to evaluate (e.g., \"1d20 + 5\")"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "flavor", From: []helpers.ParamSource{helpers.FromBody}, Description: "Optional flavor text for the roll"},
			{Name: "createChatMessage", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to create a chat message for the roll"},
			{Name: "speaker", From: []helpers.ParamSource{helpers.FromBody}, Description: "The speaker for the roll"},
			{Name: "whisper", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Users to whisper the roll result to"},
			userIDParam(),
		},
	}
}

// Get all active encounters
//
// Returns a list of all active encounters in the Foundry world.
// @tag Encounter
// @returns An array of active encounters with details
func encountersGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "encounters", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Start a new encounter
//
// Starts a new encounter in the Foundry world.
// @tag Encounter
// @returns Details of the started encounter
func startEncounter() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "start-encounter",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "tokens", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Array of token UUIDs to include in the encounter"},
			{Name: "startWithSelected", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to start with selected tokens"},
			{Name: "startWithPlayers", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to start with players"},
			{Name: "rollNPC", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to roll for NPCs"},
			{Name: "rollAll", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to roll for all tokens"},
			{Name: "name", From: []helpers.ParamSource{helpers.FromBody}, Description: "The name of the encounter"},
			userIDParam(),
		},
	}
}

var encounterParam = helpers.ParamDef{Name: "encounter", From: bqParam, Description: "The ID of the encounter (optional, defaults to current encounter)"}

// Advance to the next turn in the encounter
//
// Moves the encounter to the next turn.
// @tag Encounter
// @returns Details of the next turn
func nextTurn() helpers.APIRouteConfig { return encSimple("next-turn") }

// Advance to the next round in the encounter
//
// Moves the encounter to the next round.
// @tag Encounter
// @returns Details of the next round
func nextRound() helpers.APIRouteConfig { return encSimple("next-round") }

// Go back to the last turn in the encounter
//
// Moves the encounter back to the last turn.
// @tag Encounter
// @returns Details of the last turn
func lastTurn() helpers.APIRouteConfig { return encSimple("last-turn") }

// Go back to the last round in the encounter
//
// Moves the encounter back to the last round.
// @tag Encounter
// @returns Details of the last round
func lastRound() helpers.APIRouteConfig { return encSimple("last-round") }

// End an encounter
//
// Ends the current encounter in the Foundry world.
// @tag Encounter
// @returns Details of the ended encounter
func endEncounter() helpers.APIRouteConfig { return encSimple("end-encounter") }

func encSimple(t string) helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: t, OptionalParams: []helpers.ParamDef{clientIDParam(), encounterParam, userIDParam()}}
}

// Add tokens to an encounter
//
// Adds selected tokens or specified UUIDs to the current encounter. When
// rollInitiative is true and the roll fails, the tokens stay in the
// encounter and the response has rollError with the cause.
// @tag Encounter
// @returns Details of the updated encounter
func addToEncounter() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "add-to-encounter", OptionalParams: []helpers.ParamDef{
		clientIDParam(), encounterParam, selectedParam(),
		{Name: "uuids", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "The UUIDs of the tokens to add"},
		{Name: "rollInitiative", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to roll initiative for the added tokens"},
		userIDParam(),
	}}
}

// Remove tokens from an encounter
//
// Removes selected tokens or specified UUIDs from the current encounter.
// @tag Encounter
// @returns Details of the updated encounter
func removeFromEncounter() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "remove-from-encounter", OptionalParams: []helpers.ParamDef{
		clientIDParam(), encounterParam, selectedParam(),
		{Name: "uuids", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "The UUIDs of the tokens to remove"},
		userIDParam(),
	}}
}

// Get all macros
//
// Returns a list of all macros in the Foundry world.
// @tag Macro
// @returns An array of macros with details
func macrosGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "macros", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Execute a macro by UUID
//
// Executes a specific macro in the Foundry world by its UUID.
// @tag Macro
// @returns Result of the macro execution
func macroExecute(scriptRuns *service.ScriptRunRecorder) helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "macro-execute",
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "UUID of the macro to execute"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "args", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Description: "Optional arguments to pass to the macro execution"},
			userIDParam(),
		},
		AfterForward: func(reqCtx *helpers.RequestContext, clientID string, params helpers.Params) {
			scriptRuns.Record(scriptRunOf("macro-execute", reqCtx, clientID, params))
		},
	}
}

// scriptRunOf describes one sent action for the script run recorder. The
// account is 0 when the request has no user, and the recorder then does
// nothing.
func scriptRunOf(action string, reqCtx *helpers.RequestContext, clientID string, params map[string]any) service.ScriptRun {
	run := service.ScriptRun{Action: action, ClientID: clientID, Params: params}
	if reqCtx == nil {
		return run
	}
	if user, ok := reqCtx.GetUser(); ok {
		run.UserID = user.ID
	}
	if reqCtx.ScopedKey != nil {
		run.ApiKeyID = reqCtx.ScopedKey.ID
	}
	return run
}

// Get the structure of the Foundry world
//
// Returns the folder and compendium structure of the specified Foundry world.
// @tag Structure
// @returns The folder and compendium structure
func structureGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "structure", OptionalParams: []helpers.ParamDef{
		clientIDParam(),
		{Name: "includeEntityData", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Whether to include full entity data or just UUIDs and names"},
		{Name: "path", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Path to read structure from (null = root)"},
		{Name: "recursive", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Whether to read down the folder tree"},
		{Name: "recursiveDepth", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Depth to recurse into folders (default 5)"},
		{Name: "types", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Types to return (Scene/Actor/Item/JournalEntry/RollTable/Cards/Macro/Playlist), can be comma-separated or JSON array"},
		userIDParam(),
	}}
}

// This route is deprecated
//
// Use /structure with the path query parameter instead.
// @tag Structure
// @returns Error message directing to use /structure endpoint
func contentsDeprecated(w http.ResponseWriter, r *http.Request) {
	helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
		"error":   "This endpoint has been deprecated.",
		"message": "Use GET /structure with the path query parameter instead.",
		"example": "/structure?path=your/path&recursive=true",
	})
}

// Get a specific folder by name
//
// @tag Structure
// @returns The folder information and its contents
func getFolderRoute() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "get-folder",
		RequiredParams: []helpers.ParamDef{{Name: "name", From: bqParam, Type: helpers.TypeString, Required: true, Description: "Name of the folder to retrieve"}},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// maxFolderNameLen is the limit of one folder name in the path parameter of
// POST /create-folder. The module has the same limit.
const maxFolderNameLen = 255

// folderPathError gives the error text for a path value that is not valid,
// or "" for a valid value. A name of spaces only is an empty name, because
// the module removes the outer spaces of each name. The module makes the
// depth check, because the depth limit is a constant of the Foundry version.
func folderPathError(path string) string {
	for _, name := range strings.Split(path, "/") {
		if strings.TrimSpace(name) == "" {
			return "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end"
		}
		if utf8.RuneCountInString(name) > maxFolderNameLen {
			return fmt.Sprintf("A folder name in 'path' can hold %d characters at most", maxFolderNameLen)
		}
	}
	return ""
}

// Create a new folder
//
// Creates one folder with name, or each folder of path. A request with no
// name and no path gets the error "'name' or 'path' is required". With path,
// for example Campaign/NPCs/Town, the module uses a folder that exists with
// the same name and type at each level, and makes each folder that is
// absent. The module compares names exactly, and the case of a letter
// counts. The module removes the spaces at the start and the end of each
// name, and a name of spaces only is an empty name.
//
// The response has the last folder of the path in data. With path, data also
// has path, and created: the IDs of the folders that this request made.
//
// The module checks the path and the depth before the first write. Foundry
// has a depth limit for folders, and a path that goes deeper gets an error
// and makes no folder. If Foundry refuses a folder after that, the folders
// that the request made stay, and the error names their IDs. Two requests
// with the same new path at the same time can make two sets of folders,
// because Foundry permits two folders with one name. The path parameter
// needs module 4.0.0.
// @tag Structure
// @returns The created folder information in data. With path: the last folder of the path, with path and created inside data
func createFolderRoute() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "create-folder",
		RequiredParams: []helpers.ParamDef{
			{Name: "folderType", From: bqParam, Type: helpers.TypeString, Required: true, Description: "Type of folder (Scene, Actor, Item, JournalEntry, RollTable, Cards, Macro, Playlist)"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "name", From: bqParam, Type: helpers.TypeString, Description: "Name of the new folder. Give `name` or `path`, not the two. A name can contain `/`"},
			{Name: "path", From: bqParam, Type: helpers.TypeString, Description: "Folder names with `/` between them, for example `Campaign/NPCs/Town`. The path starts at `parentFolderId`, or at the root. Each name has 1 to 255 characters, and a name of spaces only is an empty name. Give `name` or `path`, not the two. Needs module 4.0.0"},
			{Name: "parentFolderId", From: bqParam, Description: "ID of the parent folder (optional for root level)"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			hasName, hasPath := params.Has("name"), params.Has("path")
			switch {
			case hasName && hasPath:
				return map[string]any{"error": "Give 'name' or 'path', not the two"}, true
			case !hasName && !hasPath:
				return map[string]any{"error": "'name' or 'path' is required"}, true
			case hasPath:
				if msg := folderPathError(params.GetString("path")); msg != "" {
					return map[string]any{"error": msg}, true
				}
			}
			return nil, false
		},
	}
}

// Delete a folder
//
// @tag Structure
// @returns Deletion confirmation
func deleteFolderRoute() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "delete-folder",
		RequiredParams: []helpers.ParamDef{{Name: "folderId", From: bqParam, Type: helpers.TypeString, Required: true, Description: "ID of the folder to delete"}},
		OptionalParams: []helpers.ParamDef{clientIDParam(), {Name: "deleteAll", From: bqParam, Type: helpers.TypeBoolean, Description: "Whether to delete all entities in the folder"}, userIDParam()},
	}
}

// Select token(s)
//
// Selects one or more tokens in the Foundry VTT client.
// @tag Utility
// @returns The selected token(s)
func selectPost() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "select",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "uuids", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Array of UUIDs to select"},
			{Name: "name", From: []helpers.ParamSource{helpers.FromBody}, Description: "Name of the token(s) to select"},
			{Name: "data", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Description: "Data to match for selection (e.g., \"data.attributes.hp.value\": 20)"},
			{Name: "overwrite", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to overwrite existing selection"},
			{Name: "all", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to select all tokens on the canvas"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if !params.Has("uuids") && !params.Has("name") && !params.Has("data") && !params.Has("all") {
				return map[string]any{"error": "At least one of 'uuids', 'name', 'data', or 'all' is required"}, true
			}
			return nil, false
		},
	}
}

// Get selected token(s)
//
// Returns the selected tokens in the Foundry VTT client.
// @tag Utility
// @returns The selected token(s)
func selectedGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "selected", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Get players/users
//
// Returns a list of all users in the Foundry VTT world. Use it to find valid
// userId values for permission-scoped API calls.
// @tag Utility
// @returns List of users with their IDs, names, roles, and active status
func playersGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "players", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Execute JavaScript
//
// Executes a JavaScript script in the Foundry VTT client.
// @tag Utility
// @returns The result of the executed script
func executeJsPost(scriptRuns *service.ScriptRunRecorder) helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "execute-js", Timeout: 20 * time.Second,
		OptionalParams: []helpers.ParamDef{clientIDParam(), {Name: "script", From: []helpers.ParamSource{helpers.FromBody}, Description: "JavaScript script to execute"}, userIDParam()},
		AfterForward: func(reqCtx *helpers.RequestContext, clientID string, params helpers.Params) {
			scriptRuns.Record(scriptRunOf("execute-js", reqCtx, clientID, params))
		},
	}
}

// Get scene(s)
//
// Returns one or more scenes by ID, name, active status, viewed status, or all scenes.
// @tag Scene
// @returns Scene data
func sceneGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "get-scene",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: []helpers.ParamSource{helpers.FromQuery}, Description: "ID of a specific scene to retrieve"},
			{Name: "name", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Name of the scene to retrieve"},
			{Name: "active", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Set to true to get the currently active scene"},
			{Name: "viewed", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Set to true to get the currently viewed scene"},
			{Name: "all", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Set to true to get all scenes"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if !params.Has("sceneId") && !params.Has("name") && !params.Has("active") && !params.Has("viewed") && !params.Has("all") {
				return map[string]any{"error": "At least one of 'sceneId', 'name', 'active', 'viewed', or 'all' is required"}, true
			}
			return nil, false
		},
	}
}

// Create a new scene
//
// @tag Scene
// @returns Created scene data
func sceneCreate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "create-scene",
		Timeout:        30 * time.Second,
		RequiredParams: []helpers.ParamDef{{Name: "data", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Required: true, Description: "Scene data object (name, width, height, grid, etc.)"}},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Update an existing scene
//
// @tag Scene
// @returns Updated scene data
func sceneUpdate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "update-scene", Timeout: 30 * time.Second,
		RequiredParams: []helpers.ParamDef{{Name: "data", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Required: true, Description: "Object containing the scene fields to update"}},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: bqParam, Description: "ID of the scene to update"},
			{Name: "name", From: bqParam, Description: "Name of the scene to update (alternative to sceneId)"},
			{Name: "active", From: bqParam, Type: helpers.TypeBoolean, Description: "Set to true to target the active scene"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if !params.Has("sceneId") && !params.Has("name") && !params.Has("active") {
				return map[string]any{"error": "At least one of 'sceneId', 'name', or 'active' is required"}, true
			}
			return nil, false
		},
	}
}

// Delete a scene
//
// @tag Scene
// @returns Deletion result
func sceneDelete() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "delete-scene",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: []helpers.ParamSource{helpers.FromQuery}, Description: "ID of the scene to delete"},
			{Name: "name", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Name of the scene to delete (alternative to sceneId)"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if !params.Has("sceneId") && !params.Has("name") {
				return map[string]any{"error": "At least one of 'sceneId' or 'name' is required"}, true
			}
			return nil, false
		},
	}
}

// Switch the active scene
//
// @tag Scene
// @returns Result of the scene switch
func switchScene() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "switch-scene", Timeout: 30 * time.Second,
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: bqParam, Description: "ID of the scene to activate"},
			{Name: "name", From: bqParam, Description: "Name of the scene to activate (alternative to sceneId)"},
			userIDParam(),
		},
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			if !params.Has("sceneId") && !params.Has("name") {
				return map[string]any{"error": "At least one of 'sceneId' or 'name' is required"}, true
			}
			return nil, false
		},
	}
}

var validDocTypes = map[string]string{
	"tokens": "Token", "tiles": "Tile", "drawings": "Drawing",
	"lights": "AmbientLight", "sounds": "AmbientSound", "notes": "Note",
	"templates": "MeasuredTemplate", "walls": "Wall", "regions": "Region",
}

func validateDocType(params helpers.Params, r *http.Request) (map[string]any, bool) {
	dt := params.GetString("documentType")
	if _, ok := validDocTypes[dt]; !ok {
		return map[string]any{
			"error":      "Invalid documentType. Must be one of: tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions",
			"validTypes": []string{"tokens", "tiles", "drawings", "lights", "sounds", "notes", "templates", "walls", "regions"},
		}, true
	}
	return nil, false
}
func addClassName(params helpers.Params, r *http.Request) map[string]any {
	result := make(map[string]any)
	for k, v := range params {
		if k != "clientId" && k != "type" {
			result[k] = v
		}
	}
	result["className"] = validDocTypes[params.GetString("documentType")]
	return result
}

var dtParam = helpers.ParamDef{Name: "documentType", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions)"}

// Get canvas embedded documents
//
// @tag Canvas
// @returns Array of embedded documents
func canvasGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "get-canvas-documents",
		RequiredParams: []helpers.ParamDef{dtParam},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Scene ID to query (defaults to the active scene)"},
			{Name: "documentId", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Specific document ID to retrieve"},
			userIDParam(),
		},
		ValidateParams: validateDocType,
		BuildPayload:   addClassName,
	}
}

// Create canvas embedded document(s)
//
// A Region behavior that runs code needs more than canvas:write. A behavior
// of the type executeScript needs the macro:write scope and the module
// setting "Allow Macro Creation/Editing". A behavior of the type executeMacro
// needs the macro:execute scope and the module setting "Allow Macro
// Execution".
// @tag Canvas
// @returns Created document(s)
func canvasCreate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:    "create-canvas-document",
		Timeout: 30 * time.Second,
		RequiredParams: []helpers.ParamDef{
			dtParam,
			{Name: "data", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Required: true, Description: "Document data object or array of objects to create"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: bqParam, Description: "Scene ID to create in (defaults to the active scene)"},
			userIDParam(),
		},
		ValidateParams: validateDocType,
		BuildPayload:   addClassName,
	}
}

// Update a canvas embedded document
//
// A Region behavior that runs code needs more than canvas:write. A behavior
// of the type executeScript needs the macro:write scope and the module
// setting "Allow Macro Creation/Editing". A behavior of the type executeMacro
// needs the macro:execute scope and the module setting "Allow Macro
// Execution".
// @tag Canvas
// @returns Updated document
func canvasUpdate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:    "update-canvas-document",
		Timeout: 30 * time.Second,
		RequiredParams: []helpers.ParamDef{
			dtParam,
			{Name: "documentId", From: bqParam, Type: helpers.TypeString, Required: true, Description: "ID of the document to update"},
			{Name: "data", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Required: true, Description: "Object containing the fields to update"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: bqParam, Description: "Scene ID containing the document (defaults to the active scene)"},
			userIDParam(),
		},
		ValidateParams: validateDocType,
		BuildPayload:   addClassName,
	}
}

// Delete a canvas embedded document
//
// @tag Canvas
// @returns Deletion result
func canvasDelete() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "delete-canvas-document",
		RequiredParams: []helpers.ParamDef{
			dtParam,
			{Name: "documentId", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Required: true, Description: "ID of the document to delete"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Scene ID containing the document (defaults to the active scene)"},
			userIDParam(),
		},
		ValidateParams: validateDocType,
		BuildPayload:   addClassName,
	}
}

// Get chat messages
//
// Returns chat messages from the Foundry world. Pagination and filters are optional.
// @tag Chat
// @returns Paginated list of chat messages
func chatGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "chat-messages", OptionalParams: []helpers.ParamDef{
		clientIDParam(),
		{Name: "limit", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Maximum number of messages to return (default: 10)"},
		{Name: "offset", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Number of messages to skip for pagination"},
		userIDParam(),
		{Name: "chatType", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Foundry chat message type (0=OOC, 1=IC, 2=Emote, 3=Whisper, 4=Roll). Named chatType to avoid collision with WS message type field."},
		{Name: "speaker", From: []helpers.ParamSource{helpers.FromQuery}, Description: "Filter messages by speaker name or actor ID"},
	}}
}

// Send a chat message
//
// Creates a new chat message in the Foundry world.
// @tag Chat
// @returns The created chat message
func chatSend() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "chat-send",
		RequiredParams: []helpers.ParamDef{
			{Name: "content", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "The message content (supports HTML)"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "whisper", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Array of user IDs to whisper the message to"},
			{Name: "speaker", From: []helpers.ParamSource{helpers.FromBody}, Description: "Actor ID to use as the message speaker"},
			{Name: "alias", From: []helpers.ParamSource{helpers.FromBody}, Description: "Display name alias for the speaker"},
			{Name: "chatType", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Foundry chat message type (0=OOC, 1=IC, 2=Emote, 3=Whisper, 4=Roll). Named chatType to avoid collision with WS message type field."},
			{Name: "flavor", From: []helpers.ParamSource{helpers.FromBody}, Description: "Flavor text displayed above the message content"},
			userIDParam(),
		},
	}
}

// Delete a specific chat message
//
// Deletes a chat message by its ID. Only the message author or a GM can delete messages.
// @tag Chat
// @returns Success confirmation
func chatDeleteMsg() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "chat-delete",
		RequiredParams: []helpers.ParamDef{{Name: "messageId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID of the chat message to delete"}},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Clear all chat messages
//
// Removes all chat message history. Only a GM can do this.
// @tag Chat
// @returns Success confirmation
func chatFlush() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "chat-flush", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Move a token to specific coordinates
//
// Moves a token on the canvas to the specified x,y position. The token can
// also move through waypoints with animation. Identify the token by UUID or
// by name.
// @tag Canvas
// @returns Result of the token movement including new position
func tokenMove() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "move-token",
		RequiredParams: []helpers.ParamDef{
			{Name: "x", From: bqParam, Type: helpers.TypeNumber, Required: true, Description: "Target x coordinate"},
			{Name: "y", From: bqParam, Type: helpers.TypeNumber, Required: true, Description: "Target y coordinate"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "uuid", From: bqParam, Type: helpers.TypeString, Description: "UUID of the token to move (optional if name provided)"},
			{Name: "name", From: bqParam, Type: helpers.TypeString, Description: "Name of the token to move (optional if uuid provided)"},
			{Name: "waypoints", From: bqParam, Type: helpers.TypeArray, Description: "Array of waypoint objects with x and y coordinates to animate through before reaching final position"},
			{Name: "animate", From: bqParam, Type: helpers.TypeBoolean, Description: "Whether to animate the movement (default: true)"},
			{Name: "sceneId", From: bqParam, Type: helpers.TypeString, Description: "Scene ID (defaults to active scene)"},
			userIDParam(),
		},
	}
}

// Measure the distance between two points or tokens
//
// Calculates the distance between two positions on the canvas. The result
// obeys the grid type and the measurement rules. Give each point as
// coordinates, or as a token UUID or a token name.
// @tag Canvas
// @returns Distance measurement including units and grid spaces
func measureDistance() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "measure-distance",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "originX", From: bqParam, Type: helpers.TypeNumber, Description: "Origin x coordinate (optional if originUuid/originName provided)"},
			{Name: "originY", From: bqParam, Type: helpers.TypeNumber, Description: "Origin y coordinate"},
			{Name: "targetX", From: bqParam, Type: helpers.TypeNumber, Description: "Target x coordinate (optional if targetUuid/targetName provided)"},
			{Name: "targetY", From: bqParam, Type: helpers.TypeNumber, Description: "Target y coordinate"},
			{Name: "originUuid", From: bqParam, Type: helpers.TypeString, Description: "UUID of the origin token"},
			{Name: "originName", From: bqParam, Type: helpers.TypeString, Description: "Name of the origin token"},
			{Name: "targetUuid", From: bqParam, Type: helpers.TypeString, Description: "UUID of the target token"},
			{Name: "targetName", From: bqParam, Type: helpers.TypeString, Description: "Name of the target token"},
			{Name: "sceneId", From: bqParam, Type: helpers.TypeString, Description: "Scene ID (defaults to active scene)"},
			userIDParam(),
		},
	}
}

// Get the raw background image of a scene
//
// Returns the background image file of the scene. The image does not show
// tokens, lights, or other canvas elements. The GM browser fetches the image.
// When it cannot, for example because the image host sends no CORS header,
// the response is JSON with sceneId, sceneName, src and a warning, and no
// image. Download src directly in that case.
// @tag Scene
// @returns The raw scene background image
func sceneRawImage() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:    "scene-raw-image",
		Timeout: 30 * time.Second,
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: bqParam, Type: helpers.TypeString, Description: "Scene ID (defaults to viewed/active scene)"},
			{Name: "active", From: bqParam, Type: helpers.TypeBoolean, Description: "If true, explicitly use the player-facing active scene instead of the viewed scene"},
			userIDParam(),
		},
	}
}

// Get full world information
//
// Returns a single object with world name, game system, Foundry version,
// all modules (with active status), all users (with online status), and
// the active scene. An API client can use it to discover the world state.
// @tag Utility
// @returns World information object
func worldInfoGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "world-info",
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Export the full environment
//
// Returns the Foundry, system, and module versions with their manifests and
// compatibility ranges. It also returns the core and system versions of the
// world, every persisted world setting, the client settings of the caller, and
// the user list with roles. This endpoint is GM-only. It needs the
// `environment:export` scope, which is not a default scope.
//
// The module replaces a setting value that looks like a secret with
// [redacted], and the warnings list names each such value. This is a best
// effort: the module knows common key names and value forms only. Thus a
// secret that a third-party module stores can stay in the export. On Foundry
// v13 and later, settings.user has the user-scope settings, one object for
// each user ID. It is absent when the world stores none.
// @tag Utility
// @returns Environment export object
func environmentExportGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "environment-export",
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// List all available status effects
//
// Returns all status effects that the game system defines in its
// configuration. Use it to find valid statusId values for the endpoints that
// add and remove effects.
// @tag Effects
// @returns Array of available status effects with id, name, and icon
func statusEffectsGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "get-status-effects",
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Get all active effects on an actor or token
//
// Returns every ActiveEffect document on the specified actor or token,
// disabled effects included. Each effect has a disabled field.
// @tag Effects
// @returns Array of active effects
func effectsGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "get-effects",
		RequiredParams: []helpers.ParamDef{{Name: "uuid", From: bqParam, Type: helpers.TypeString, Required: true, Description: "UUID of the actor or token to query"}},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Add an active effect to an actor or token
//
// Adds a status condition (by statusId) or a custom ActiveEffect
// (via effectData) to the specified actor or token.
// @tag Effects
// @returns Result of the add operation
func effectsAdd() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "add-effect",
		RequiredParams: []helpers.ParamDef{{Name: "uuid", From: bqParam, Type: helpers.TypeString, Required: true, Description: "UUID of the actor or token to add the effect to"}},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "statusId", From: bqParam, Description: "Standard status condition ID (e.g., \"poisoned\", \"blinded\", \"prone\")"},
			{Name: "effectData", From: bqParam, Type: helpers.TypeObject, Description: "Custom ActiveEffect data object (name, icon, duration, changes)"},
			userIDParam(),
		},
	}
}

// Remove an active effect from an actor or token
//
// Removes an effect by its document ID (effectId) or by status condition
// identifier (statusId).
// @tag Effects
// @returns Result of the remove operation
func effectsRemove() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "remove-effect",
		RequiredParams: []helpers.ParamDef{{Name: "uuid", From: bqParam, Type: helpers.TypeString, Required: true, Description: "UUID of the actor or token to remove the effect from"}},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "effectId", From: bqParam, Description: "The ActiveEffect document ID to remove"},
			{Name: "statusId", From: bqParam, Description: "Standard status condition ID to remove (e.g., \"poisoned\")"},
			userIDParam(),
		},
	}
}

// Get file system structure
//
// @tag FileSystem
// @returns File system structure with files and directories
func fileSystemGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "file-system", Timeout: 15 * time.Second, OptionalParams: []helpers.ParamDef{
		clientIDParam(),
		{Name: "path", From: []helpers.ParamSource{helpers.FromQuery}, Description: "The path to retrieve (relative to source)"},
		{Name: "source", From: []helpers.ParamSource{helpers.FromQuery}, Description: "The source directory to use (data, systems, modules, etc.)"},
		{Name: "recursive", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Whether to recursively list all subdirectories"},
		userIDParam(),
	}}
}

// Download a file from the Foundry file system
//
// @tag FileSystem
// @returns File contents in the requested format
func downloadFileGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "download-file", Timeout: 45 * time.Second,
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "path", From: []helpers.ParamSource{helpers.FromQuery}, Description: "The full path to the file to download"},
			{Name: "source", From: []helpers.ParamSource{helpers.FromQuery}, Description: "The source directory to use (data, systems, modules, etc.)"},
			{Name: "format", From: []helpers.ParamSource{helpers.FromQuery}, Description: "The format to return the file in (binary, base64)"},
			userIDParam(),
		},
		BuildPendingRequest: func(params helpers.Params) *ws.PendingRequest {
			return &ws.PendingRequest{Format: params.GetString("format")}
		},
	}
}

func tableIDParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "tableId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID or name of the rollable table"}
}

// List all rollable tables
//
// Returns all RollTable documents in the Foundry world with their metadata.
// @tag Table
// @returns Array of rollable tables with id, name, formula, and result count
func tablesGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "tables", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Get a rollable table
//
// Returns one RollTable by ID or by name, with its results.
// @tag Table
// @returns Table details including the full results collection
func tableGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "get-table",
		RequiredParams: []helpers.ParamDef{tableIDParam()},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Roll on a table
//
// Draws from the rollable table (table.draw()) and returns the roll total and drawn results.
// When a claimed user handles the request, that user must be an owner of
// the table.
// @tag Table
// @returns Roll total and the drawn table results
func tableRoll() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "roll-table",
		RequiredParams: []helpers.ParamDef{tableIDParam()},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "displayChat", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether to post the drawn result to chat (default: true)"},
			userIDParam(),
		},
	}
}

// Create a rollable table
//
// Creates a new RollTable document in the Foundry world.
// When a claimed user handles the request, that user must be a GM.
// @tag Table
// @returns The created table including its results
func tableCreate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "create-table",
		RequiredParams: []helpers.ParamDef{
			{Name: "name", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "Name of the new table"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "description", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Description of the table"},
			{Name: "formula", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Dice formula used to roll on the table (e.g., \"1d20\")"},
			{Name: "replacement", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether drawn results remain available for future draws"},
			{Name: "displayRoll", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Whether rolls on this table are posted to chat"},
			{Name: "img", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Image path for the table"},
			{Name: "results", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Array of table result objects (text, weight, range, etc.)"},
			userIDParam(),
		},
	}
}

// Update a rollable table
//
// Updates fields on an existing RollTable document.
// When a claimed user handles the request, that user must be a GM.
// @tag Table
// @returns The updated table summary
func tableUpdate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "update-table",
		RequiredParams: []helpers.ParamDef{
			tableIDParam(),
			{Name: "data", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Required: true, Description: "Object containing the table fields to update"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Delete a rollable table
//
// Deletes a RollTable document from the Foundry world.
// When a claimed user handles the request, that user must be a GM.
// @tag Table
// @returns Deletion confirmation
func tableDelete() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "delete-table",
		RequiredParams: []helpers.ParamDef{tableIDParam()},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Get the results of a rollable table
//
// Returns the results of a RollTable with their drawn state.
// @tag Table
// @returns Array of table results
func tableResultsGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "get-table-results",
		RequiredParams: []helpers.ParamDef{tableIDParam()},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Reset a rollable table
//
// Resets the drawn state of the table. All drawn results go back to the pool (table.reset()).
// When a claimed user handles the request, that user must be an owner of
// the table.
// @tag Table
// @returns Reset confirmation
func tableReset() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "reset-table",
		RequiredParams: []helpers.ParamDef{tableIDParam()},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Get the current world time and date
//
// Returns the world time in seconds. It also returns the calendar date when a
// timekeeping provider supplies one. The endpoint uses the first provider that
// is available. The order starts with Seasons & Stars, then the Simple Calendar
// module (date components, season, and moon phases). Then it tries Calendaria,
// then the built-in calendar of Foundry v13+ (game.time.calendar). If no
// provider is available, the response gives bare world-time seconds. The
// response includes the source, a display string for a human reader, and
// structured components (year, month, day, weekday, hour, minute, season).
// @tag Time
// @returns The world time in seconds, with date/time components and calendar structure when a calendar is available
func timeGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "get-time",
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Set the world time
//
// Sets the world clock to an absolute time in seconds.
// When a claimed user handles the request, that user must be a GM.
// @tag Time
// @returns The new world time
func timeSet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "set-time",
		RequiredParams: []helpers.ParamDef{
			{Name: "time", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Required: true, Description: "Absolute world time in seconds"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Set the calendar date
//
// Sets the in-world clock to an absolute date. Month and day are 1-based to
// match the GET /time response. Omitted components keep their current value.
// When a claimed user handles the request, that user must be a GM.
// @tag Time
// @returns The new date/time components
func timeSetDate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "set-time-date",
		OptionalParams: []helpers.ParamDef{
			{Name: "year", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Absolute year"},
			{Name: "month", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Month of year (1-based)"},
			{Name: "day", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Day of month (1-based)"},
			{Name: "hour", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Hour of day"},
			{Name: "minute", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Minute of hour"},
			{Name: "second", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Second of minute"},
			clientIDParam(), userIDParam(),
		},
	}
}

// Advance the world time
//
// Advances the in-world clock by a duration. Give bare seconds, or give
// years, months, weeks, days, hours, minutes, and seconds together. The
// month lengths come from the active calendar. If a timekeeping module is
// installed, the clock change goes through that module. A negative value moves
// the clock back.
// When a claimed user handles the request, that user must be a GM.
// @tag Time
// @returns The number of seconds advanced and the new date/time
func timeAdvance() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "advance-time",
		OptionalParams: []helpers.ParamDef{
			{Name: "seconds", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Number of seconds to advance (negative to rewind)"},
			{Name: "minutes", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Number of minutes to advance"},
			{Name: "hours", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Number of hours to advance"},
			{Name: "days", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Number of days to advance"},
			{Name: "weeks", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Number of weeks to advance"},
			{Name: "months", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Number of months to advance (calendar-aware month lengths)"},
			{Name: "years", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Number of years to advance"},
			clientIDParam(), userIDParam(),
		},
	}
}

// Advance to the next time of day
//
// Computes the timestamp of the next dawn, noon, dusk, or midnight, or of an
// explicit hour, then moves the clock to it. If Simple Calendar is installed,
// dawn and dusk use its season-aware sunrise and sunset. Set advance=false to
// compute the target timestamp but keep the clock where it is. This endpoint
// supports flows such as "long rest until dawn".
// When a claimed user handles the request, that user must be a GM, unless
// advance is false.
// @tag Time
// @returns The computed target world time and the seconds advanced
func timeAdvanceTo() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "advance-time-to",
		OptionalParams: []helpers.ParamDef{
			{Name: "target", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Time of day: dawn, noon, dusk, or midnight (default: dawn)"},
			{Name: "hour", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Explicit target hour (overrides target)"},
			{Name: "advance", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Set false to compute the target without advancing (default: true)"},
			clientIDParam(), userIDParam(),
		},
	}
}

// List all compendium packs
//
// Returns metadata for every compendium pack in the world (id, label,
// document type, source package, and index size).
// @tag Compendium
// @returns Array of compendium pack metadata
func compendiumsGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "list-compendiums", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Get a document from a compendium pack
//
// Returns one document from a compendium pack by ID or by exact name
// (game.packs.get(pack).getDocument(id)).
// @tag Compendium
// @returns The full compendium document
func compendiumDocGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "get-compendium-document",
		RequiredParams: []helpers.ParamDef{
			{Name: "pack", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "Compendium pack collection ID (e.g. dnd5e.monsters)"},
			{Name: "id", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "Document ID or exact name within the pack"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Pause the game
//
// Pauses the game for all connected players (game.togglePause(true, true)).
// When a claimed user handles the request, that user must be a GM.
// @tag Utility
// @returns The new pause state
func gamePause() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "pause-game", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Resume the game
//
// Resumes the game for all connected players (game.togglePause(false, true)).
// When a claimed user handles the request, that user must be a GM.
// @tag Utility
// @returns The new pause state
func gameResume() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "resume-game", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

func encounterIDPathParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "encounterId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID of the encounter"}
}
func combatantIDPathParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "combatantId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID of the combatant"}
}

// Update the initiative of a combatant
//
// Sets an explicit initiative value on a combatant via combatant.update().
// When a claimed user handles the request, that user must be an owner of
// the actor of the combatant.
// @tag Encounter
// @returns The combatant with its new initiative value
func initiativeUpdate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "update-initiative",
		RequiredParams: []helpers.ParamDef{
			encounterIDPathParam(), combatantIDPathParam(),
			{Name: "initiative", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Required: true, Description: "The initiative value to set"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Reroll the initiative of a combatant
//
// Rerolls initiative for a single combatant (combat.rollInitiative([combatantId])).
// When a claimed user handles the request, that user must be an owner of
// the actor of the combatant.
// @tag Encounter
// @returns The combatant with its rerolled initiative value
func initiativeReroll() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:           "reroll-initiative",
		RequiredParams: []helpers.ParamDef{encounterIDPathParam(), combatantIDPathParam()},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Get targeted tokens
//
// Returns the tokens in the target list of the user (game.user.targets). For
// a user other than the connected GM, the list comes from the copy that the
// GM browser keeps. That copy is empty when the user views a different scene.
// The response then has sceneMismatch: true, and the list is not valid.
// @tag Targets
// @returns Array of targeted tokens with token and actor identifiers
func targetsGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "get-targets", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Set targeted tokens
//
// Releases all current targets, then targets each of the given token UUIDs.
// @tag Targets
// @returns The targeted UUIDs, any failures, and the resulting target set
func targetsSet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "set-targets",
		RequiredParams: []helpers.ParamDef{
			{Name: "uuids", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Required: true, Description: "Token UUIDs to target"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Clear targeted tokens
//
// Removes every token from the target list of the user. For a user other
// than the connected GM, the count comes from the copy that the GM browser
// keeps. When that user views a different scene, the response has
// sceneMismatch: true, and the count is not valid.
// @tag Targets
// @returns The number of targets cleared
func targetsClear() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{Type: "clear-targets", OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()}}
}

// Get document ownership
//
// Returns the ownership map of one world document (document.ownership). The
// response resolves each per-user entry to a user name and a level name, and
// includes the default level. Address the document with its full UUID
// (Actor.xyz, Item.abc, JournalEntry.def, ...). The module rejects embedded
// and compendium documents.
// @tag Ownership
// @returns The ownership map, default level, and per-user entries
func ownershipGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "get-ownership",
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Required: true, Description: "Full UUID of the document to read (Actor.xyz, Item.abc, JournalEntry.def, ...)"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Set document ownership
//
// Sets an ownership level for a user on one or more world documents through
// document.update(). Give the level by name (NONE, LIMITED, OBSERVER, OWNER)
// or by number (0-3). Pass targetUserId "default" to change the fallback
// level. Address the documents with exactly one of uuid, uuids, or selector
// ("party" / "friendly-npcs", actors only).
// When a claimed user handles the request, that user must be a GM.
// @tag Ownership
// @returns The updated documents' ownership maps and any failures
func ownershipSet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "set-ownership",
		RequiredParams: []helpers.ParamDef{
			{Name: "targetUserId", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "User ID or name to grant the level to, or \"default\" for the document's fallback level"},
			// No Type: level is passed through untouched so both names ("OWNER") and numbers (3) are accepted
			{Name: "level", From: []helpers.ParamSource{helpers.FromBody}, Required: true, Description: "Ownership level: NONE, LIMITED, OBSERVER, OWNER or 0-3"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Full UUID of one document to update. Pass exactly one of uuid, uuids, selector"},
			{Name: "uuids", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Full UUIDs of the documents to update. Pass exactly one of uuid, uuids, selector"},
			{Name: "selector", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Actor selector: \"party\" (all character actors) or \"friendly-npcs\" (non-character actors with a FRIENDLY prototype token). Pass exactly one of uuid, uuids, selector"},
			userIDParam(),
		},
	}
}

// Clear document ownership
//
// Removes the ownership entry for one user from one or more world documents.
// The user then reverts to the document default level. Omit targetUserId to
// remove every per-user entry. Address the documents with exactly one of
// uuid, uuids, or selector. To change the fallback level, use PUT /ownership
// with targetUserId "default".
// When a claimed user handles the request, that user must be a GM.
// @tag Ownership
// @returns The updated documents' ownership maps and any failures
func ownershipClear() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "clear-ownership",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Full UUID of one document to clear. Pass exactly one of uuid, uuids, selector"},
			{Name: "uuids", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Full UUIDs of the documents to clear. Pass exactly one of uuid, uuids, selector"},
			{Name: "selector", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Actor selector: \"party\" or \"friendly-npcs\". Pass exactly one of uuid, uuids, selector"},
			{Name: "targetUserId", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "User ID or name whose ownership entry is removed. Omit to remove every per-user entry. \"default\" is not a valid target"},
			userIDParam(),
		},
	}
}

func filterLimitParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "limit", From: bqParam, Type: helpers.TypeNumber, Description: "Maximum number of results to return (default: 100, capped at 1000)"}
}

func filterOffsetParam() helpers.ParamDef {
	return helpers.ParamDef{Name: "offset", From: bqParam, Type: helpers.TypeNumber, Description: "Number of matching results to skip before the page starts, a non-negative integer (default: 0)"}
}

// Filter documents by system-aware criteria
//
// Queries documents of one type (Actor or Item) with system-aware criteria.
// The generic name, actorType/itemType and limit criteria work on every
// system. The game-system adapter in the module resolves the remaining
// criteria (dnd5e today). On other systems the module rejects them with an
// unsupported-system error. scope selects where the module searches: the
// world, actor inventories (items), or the pre-built compendium index (see
// POST /compendium/index/rebuild). The compendium scope only accepts
// criteria that the index stores per entry. The module rejects unknown
// documentType or criteria keys and lists the supported set in the error.
// For text search across all document types, use GET /search instead.
// @tag Filter
// @returns systemId, documentType, scope, the paging fields total, offset, limit, returned and truncated, and the results array of document summaries with system-specific fields (cr, rarity, ...). Actor-owned items also carry actorUuid and actorName. The compendium scope also returns builtAt, and its results carry pack
func documentsFilter() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "filter-documents",
		RequiredParams: []helpers.ParamDef{
			{Name: "documentType", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "Document type to filter: Actor or Item"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "scope", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Where to search: world (default), actors (items embedded in actors; Item only), all (world plus actors; Item only), or compendium (the pre-built index)"},
			{Name: "criteria", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Description: "Criteria object, e.g. {\"crMin\":5}; unknown keys are rejected. Generic keys: name, actorType/itemType. System keys (dnd5e) for actors: crMin, crMax, creatureType, size, disposition, hpMin, hpMax, acMin, acMax, abilities; for items: rarity, spellLevel, requiresAttunement, priceMax, weightMax"},
			filterLimitParam(),
			filterOffsetParam(),
			userIDParam(),
		},
	}
}

// Set the door state of a wall
//
// Sets the door state of a wall through wall.update(). The caller does not
// need to know the internal enum: open=1, closed=0, locked=2.
// When a claimed user handles the request, that user must be an owner of
// the scene.
// @tag Canvas
// @returns The wall id and its new door state
func doorStateSet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "set-door-state",
		RequiredParams: []helpers.ParamDef{
			{Name: "wallId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID of the wall document"},
			// No Type: state accepts names (open/closed/locked) and numbers (0-2)
			{Name: "state", From: []helpers.ParamSource{helpers.FromBody}, Required: true, Description: "Door state: open, closed, locked (or 1, 0, 2)"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: bqParam, Type: helpers.TypeString, Description: "Scene containing the wall (defaults to the active scene)"},
			userIDParam(),
		},
	}
}

// Trigger a map ping
//
// Makes a Foundry canvas ping at the given scene coordinates on the scene
// that the canvas shows. A remote assistant can use it to point at the map.
// pull=true pans all connected users to the ping. A claimed user must be a
// GM to use pull. A ping with no pull has no permission check: each claimed
// user can send one.
// @tag Canvas
// @returns x, y, sceneId, and a flag that tells whether the ping pulled the users
func canvasPing() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "trigger-ping",
		RequiredParams: []helpers.ParamDef{
			{Name: "x", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Required: true, Description: "Scene X coordinate of the ping"},
			{Name: "y", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Required: true, Description: "Scene Y coordinate of the ping"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Must match the currently viewed scene when provided (pings only render on the viewed scene)"},
			{Name: "pull", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Pan all users to the ping location (GM only)"},
			{Name: "pingColor", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Ping color as a hex string (e.g. #ff6400)"},
			{Name: "pingStyle", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Ping style: pulse (default), alert, arrow, chevron"},
			userIDParam(),
		},
	}
}

// Reset fog of war
//
// Clears fog-of-war exploration. The default covers every user on the scene
// that the canvas shows. sceneId can target any scene, also one that the
// canvas does not show. users limits the reset to specific players. Both
// parameters delete the FogExploration records directly, and do not go
// through the live canvas. This endpoint is destructive, and it is GM-only
// when a claimed user handles the request. To edit one region instead of the
// full scene, refer to POST /fog/reveal and POST /fog/hide.
// @tag Canvas
// @returns The scene, the users that the endpoint cleared, the users it could not resolve, and reset=true
func fogReset() helpers.APIRouteConfig {
	// The users cap lives in the action-param registry, which every transport
	// applies. See model.MaxFogUsers.
	return helpers.APIRouteConfig{
		Type: "reset-fog",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Scene to reset (default: the currently viewed scene). Any scene may be targeted."},
			{Name: "users", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "User IDs or names whose fog to clear (default: every user). 64 entries max, and the relay removes the duplicates"},
			userIDParam(),
		},
	}
}

func fogNumber(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

// fogRegionConfig builds the shared route config for fog-reveal and fog-hide.
// Both endpoints take the same params. They differ only in the paint color
// the module uses on the stored fog image (white = explored, black = not).
func fogRegionConfig(actionType string) helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:    actionType,
		Timeout: 30 * time.Second, // one image decode + encode per user
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "sceneId", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Scene to edit (default: the currently viewed scene). Any scene may be targeted."},
			{Name: "users", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "User IDs or names whose fog to edit (default: every user). 64 entries max, and the relay removes the duplicates"},
			{Name: "polygon", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Region as 3 or more scene-coordinate points: [{x, y}, ...]. Give polygon or circle, not both."},
			{Name: "circle", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeObject, Description: "Region as a circle in scene coordinates: {x, y, radius}. Give polygon or circle, not both."},
			userIDParam(),
		},
		// The users cap comes from the action-param registry; this covers the
		// region shape only.
		ValidateParams: func(params helpers.Params, r *http.Request) (map[string]any, bool) {
			hasPolygon := params.Has("polygon")
			hasCircle := params.Has("circle")
			if hasPolygon && hasCircle {
				return map[string]any{"error": "Give one region only: 'polygon' or 'circle', not both"}, true
			}
			if !hasPolygon && !hasCircle {
				return map[string]any{"error": "A region is required: give 'polygon' or 'circle'"}, true
			}
			if hasPolygon {
				points, _ := params["polygon"].([]any)
				if len(points) < 3 {
					return map[string]any{"error": "'polygon' must contain 3 or more points"}, true
				}
				for _, p := range points {
					point, ok := p.(map[string]any)
					if !ok {
						return map[string]any{"error": "Each polygon point must be an object with numeric 'x' and 'y'"}, true
					}
					if _, ok := fogNumber(point["x"]); !ok {
						return map[string]any{"error": "Each polygon point must contain a numeric 'x'"}, true
					}
					if _, ok := fogNumber(point["y"]); !ok {
						return map[string]any{"error": "Each polygon point must contain a numeric 'y'"}, true
					}
				}
			}
			if hasCircle {
				circle, _ := params["circle"].(map[string]any)
				if _, ok := fogNumber(circle["x"]); !ok {
					return map[string]any{"error": "'circle' must contain a numeric 'x'"}, true
				}
				if _, ok := fogNumber(circle["y"]); !ok {
					return map[string]any{"error": "'circle' must contain a numeric 'y'"}, true
				}
				if radius, ok := fogNumber(circle["radius"]); !ok || radius <= 0 {
					return map[string]any{"error": "'circle' must contain a 'radius' more than 0"}, true
				}
			}
			return nil, false
		},
	}
}

// Reveal a fog region
//
// Paints one region of the stored fog-of-war image as explored, by default
// for every user on the currently viewed scene. Give exactly one region:
// polygon (3 or more scene-coordinate points) or circle ({x, y, radius}).
// A user without stored exploration gets a new FogExploration record.
// Clients that view the scene reload their fog automatically. GM-only when
// a claimed user handles the request.
// Note: on Foundry v14 in SHARED fog mode, the server merges the player
// records, so a reveal for one user shows for all players.
// @tag Canvas
// @returns The scene, action=reveal, usersUpdated, usersCreated, and any failures
func fogReveal() helpers.APIRouteConfig {
	return fogRegionConfig("fog-reveal")
}

// Hide a fog region
//
// Paints one region of the stored fog-of-war image as unexplored — the
// reverse of POST /fog/reveal. Only users with stored exploration change.
// Give exactly one region: polygon or circle. GM-only when a claimed user
// handles the request.
// CAUTION: A token with live vision of the region explores it again
// immediately. Hide only areas that no token can see.
// @tag Canvas
// @returns The scene, action=hide, usersUpdated, and any failures
func fogHide() helpers.APIRouteConfig {
	return fogRegionConfig("fog-hide")
}

// Export the chat log
//
// Returns the full chat log in one call. GET /chat is paged, but this
// endpoint is not. A date range can bound the log. format=json returns
// serialized messages. format=text returns a plain-text session log. A
// GM-level call (no userId) includes whispers and blind rolls. A claimed user
// receives only the messages that user can see.
// @tag Chat
// @returns The exported chat log (messages array for json, content string for text)
func chatExport() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "export-chat",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "format", From: bqParam, Type: helpers.TypeString, Description: "Export format: json (default) or text"},
			{Name: "from", From: bqParam, Type: helpers.TypeString, Description: "Only include messages at/after this time (epoch ms or ISO date)"},
			{Name: "to", From: bqParam, Type: helpers.TypeString, Description: "Only include messages at/before this time (epoch ms or ISO date)"},
			userIDParam(),
		},
	}
}

// Request rolls from players
//
// Posts a chat message with one roll button for each character. Each player
// clicks the button of that player, then the roll runs in the Foundry context
// of that player. The relay correlates the results back to the request. Poll
// them with GET /rolls/request/:rollRequestId. The results also stream over
// the roll SSE subscription as ordinary rolls. visibility=gm-only keeps the
// buttons public, but it makes the rolls private GM rolls. The request expires
// after timeoutSeconds if targets are missing.
// When a claimed user handles the request, that user must be a GM.
// @tag Roll
// @returns The roll request id (id), chat message id, resolved characters, and any failures
func rollRequestCreate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "roll-request-create",
		RequiredParams: []helpers.ParamDef{
			{Name: "characters", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Required: true, Description: "Characters to request rolls from (actor uuids, ids, or names)"},
			{Name: "formula", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "Roll formula, evaluated with each actor's roll data (e.g. 1d20+@abilities.dex.mod)"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "label", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Label shown on the request message (defaults to Roll plus the formula)"},
			{Name: "visibility", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Result visibility: public (default) or gm-only (players roll gmroll)"},
			{Name: "timeoutSeconds", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Response window in seconds (default 300; 0 = never expire)"},
			userIDParam(),
		},
	}
}

// Get roll request status
//
// Returns the unified interactive-card status of a roll request. The status
// holds a derived status (pending, answered, expired), progress counts, and
// one response entry for each character with the roll value. The connected GM
// client keeps the requests in memory, and holds only the most recent 100.
// Thus the status stays available for the lifetime of the session of that
// client. The module redacts gm-only roll values for a claimed non-GM caller.
// In each response entry, respondedBy and respondedById are the name and the
// ID of the user who answered. A GM can answer for a character, thus this
// user is not always an owner of that character.
// @tag Roll
// @returns The unified card status: id, kind, status, visibility, messageId, createdAt, expiresAt, requested, responded, detail, responses
func rollRequestStatus() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "roll-request-status",
		RequiredParams: []helpers.ParamDef{
			{Name: "rollRequestId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID returned by POST /rolls/request"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Rebuild the compendium index
//
// Iterates every compendium pack of one document type (default Actor) and
// extracts metadata via the systems adapter in the module. For dnd5e actors
// the index stores cr, creature type, size, legendary and spellcasting. For
// dnd5e items it stores rarity, spell level, price, weight and attunement.
// Other systems fall back to name/type only. The index lives in a
// world-scoped module setting, one sub-index per document type. Rebuilds
// are manual and per-type because pack contents change rarely. The stored
// setting has a 2 MB cap across all document types. A world over that cap
// gets an error with guidance to pass packs and index fewer of them.
// GM-level mutation: claimed users must be GMs. When the module cannot read
// a pack, the rebuild continues. The index then has no entry of that pack,
// and failedPacks in the response names the pack and the error.
// @tag Compendium
// @returns Rebuild summary: documentType, builtAt, systemId, per-pack entry counts, failedPacks, total entries, stored size in bytes
func compendiumIndexRebuild() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type:    "rebuild-compendium-index",
		Timeout: 60 * time.Second, // large compendium installs take a while to index
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "documentType", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Document type to index: Actor (default) or Item"},
			{Name: "packs", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Limit the rebuild to these pack IDs of the document type (default: all its packs)"},
			userIDParam(),
		},
	}
}

// Get the compendium index
//
// Returns the pre-computed compendium index that POST
// /compendium/index/rebuild built for one document type (default Actor),
// with optional index-side filters. Claimed users only see entries from
// packs they can observe. Errors if no index exists for that document type
// yet.
// @tag Compendium
// @returns Index metadata (documentType, builtAt, systemId, systemAware), the paging fields total, offset, limit, returned and truncated, and the entries array. The default page is 200 entries
func compendiumIndexGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "get-compendium-index",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "documentType", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Document type of the index to read: Actor (default) or Item"},
			{Name: "name", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Case-insensitive name substring filter"},
			{Name: "pack", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Only entries from this pack ID"},
			{Name: "creatureType", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Creature type filter (e.g. dragon, undead; dnd5e Actor index)"},
			{Name: "size", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Size filter (e.g. tiny, sm, med, lg, huge, grg; dnd5e Actor index)"},
			{Name: "crMin", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Minimum challenge rating (dnd5e Actor index)"},
			{Name: "crMax", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Maximum challenge rating (dnd5e Actor index)"},
			{Name: "legendary", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Only legendary (true) or non-legendary (false) creatures (dnd5e Actor index)"},
			{Name: "spellcasting", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Only spellcasters (true) or non-spellcasters (false) (dnd5e Actor index)"},
			{Name: "itemType", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Item subtype filter (e.g. weapon, spell; Item index)"},
			{Name: "rarity", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Rarity filter, e.g. common, rare, veryRare, legendary (dnd5e Item index)"},
			{Name: "spellLevel", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Exact spell level (dnd5e Item index)"},
			{Name: "requiresAttunement", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeBoolean, Description: "Only items that require attunement (true) or do not (false) (dnd5e Item index)"},
			{Name: "priceMax", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Maximum price in the item's denomination (dnd5e Item index)"},
			{Name: "weightMax", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Maximum weight (dnd5e Item index)"},
			{Name: "limit", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Maximum number of entries to return (default 200, capped at 1000)"},
			{Name: "offset", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Number of matching entries to skip before the page starts, a non-negative integer (default: 0)"},
			userIDParam(),
		},
	}
}

// Get lightweight actor summaries
//
// Returns a lightweight list of all world actors with uuid, name, and type.
// It also returns hp, ac, level, and class where the adapter of the game
// system supports them. Only dnd5e is implemented. Other systems return the
// identity fields only. You do not need search or full entity payloads. A
// claimed user sees only the actors that user can observe. The response
// holds 200 actors by default and 1000 at most. It has no offset: when
// truncated is true, use actorType to get a smaller list.
// @tag Entity
// @returns systemId, systemAware flag, total/count/limit/truncated, and the summary entries
func actorsSummary() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "actor-summary",
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "actorType", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeString, Description: "Only actors of this type (e.g. character, npc)"},
			{Name: "limit", From: []helpers.ParamSource{helpers.FromQuery}, Type: helpers.TypeNumber, Description: "Maximum number of actors to return (default 200, maximum 1000)"},
			userIDParam(),
		},
	}
}

// List the pages of a journal entry
//
// Returns each page of a journal entry (id, name, type, sort, and a plain-text
// preview of the page body). Claimed users must be able to observe the entry.
// @tag Journal
// @returns The journal uuid/name and its pages array
func journalPagesGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "journal-pages-get",
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "UUID of the JournalEntry"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Get one journal page
//
// Returns a single journal page including its full HTML body (text.content).
// Claimed users must be able to observe the parent entry.
// @tag Journal
// @returns The page (id, uuid, name, type, sort, content)
func journalPageGet() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "journal-page-get",
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "UUID of the JournalEntry"},
			{Name: "pageId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID of the page within the entry"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Create a journal page
//
// Adds a page to a journal entry. A text page takes content (HTML or
// Markdown). An image, pdf, or video page takes src. This endpoint needs
// GM level or entry-owner level.
// @tag Journal
// @returns The new page id and its identity, content/src and sort fields
func journalPageCreate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "journal-page-create", Timeout: documentWriteTimeout,
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "UUID of the JournalEntry"},
			{Name: "name", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "Page name"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "pageType", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Page type: text (default), image, pdf, video"},
			{Name: "content", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Body for a text page"},
			{Name: "format", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Text page format: html (default) or markdown"},
			{Name: "src", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Path or URL to the file; required for image, pdf and video pages"},
			{Name: "caption", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Caption for an image page"},
			{Name: "sort", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Sort order within the entry"},
			userIDParam(),
		},
	}
}

// Update or append to a journal page
//
// Updates the name, the body, and the sort order of a page. mode=append adds
// the new content onto the end of the body. mode=replace (the default)
// overwrites the body. content applies to a text page and src applies to a
// media page. It is an error to send both. pageId accepts an id or a page
// name. This endpoint needs GM level or entry-owner level.
// @tag Journal
// @returns The updated page (id, name, type, content/src) and the mode applied
func journalPageUpdate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "journal-page-update", Timeout: documentWriteTimeout,
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "UUID of the JournalEntry"},
			{Name: "pageId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID of the page within the entry"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "name", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "New page name"},
			{Name: "content", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Body to write (text pages only)"},
			{Name: "src", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "New file path or URL (image, pdf and video pages only)"},
			{Name: "caption", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "New caption for an image page"},
			{Name: "sort", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "New sort order within the entry"},
			{Name: "mode", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "replace (default) or append"},
			userIDParam(),
		},
	}
}

// Delete a journal page
//
// Removes a page from a journal entry. pageId accepts an id or a page name.
// This endpoint needs GM level or entry-owner level.
// @tag Journal
// @returns The identity fields of the deleted page
func journalPageDelete() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "journal-page-delete", Timeout: documentWriteTimeout,
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "UUID of the JournalEntry"},
			{Name: "pageId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID or name of the page within the entry"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Reorder journal pages
//
// Sets the page order of a journal entry. The listed pages get ascending sort
// values in the order that you give. A page that you do not list keeps its
// relative order after the listed pages. An unknown page or a repeated page
// rejects the full request, thus an entry never stays half-reordered. This
// endpoint needs GM level or entry-owner level.
// @tag Journal
// @returns The resulting order and any pages left unchanged
func journalPagesReorder() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "journal-pages-reorder", Timeout: documentWriteTimeout,
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "UUID of the JournalEntry"},
			{Name: "pageIds", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Required: true, Description: "Page ids or names in the desired order"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Prompt players for a choice or free-text answer
//
// Posts a chat card that asks the targeted players a question. The card shows
// option buttons (up to 6), or a free-text input when you omit options. The
// card is public by default. visibility=gm-only whispers it to the targets and
// to every GM. The connected GM client collects the answers and serves them at
// GET /players/prompt/:promptId. Each answer also emits a prompt-response hook
// over the /hooks/subscribe SSE stream. The prompt expires after
// timeoutSeconds if targets are missing. This endpoint is GM level, thus a
// claimed user must be a GM.
// @tag Players
// @returns The prompt id (id), chat message id, resolved users, and any failures
func playerPromptCreate() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "player-prompt-create",
		RequiredParams: []helpers.ParamDef{
			{Name: "users", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Required: true, Description: "Target players (user ids or names)"},
			{Name: "question", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "The question to ask"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "options", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Up to 6 choice buttons; omit for a free-text prompt"},
			{Name: "timeoutSeconds", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Response window in seconds (default 300; 0 = never expire)"},
			{Name: "visibility", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "public (default; the card and answers are visible to the table) or gm-only (whispered to the targets plus GMs)"},
			userIDParam(),
		},
	}
}

// Get player prompt status
//
// Returns the unified interactive-card status of a prompt. The status holds a
// derived status (pending, answered, expired), progress counts, and one
// response entry for each targeted user with the answer of that user. The
// connected GM client keeps the prompts in memory. The module redacts gm-only
// answers for a claimed non-GM caller.
// In each response entry, respondedBy and respondedById are the name and the
// ID of the user who answered. A GM can answer for a target, thus this user
// is not always the target.
// @tag Players
// @returns The unified card status: id, kind, status, visibility, messageId, createdAt, expiresAt, requested, responded, detail, responses
func playerPromptStatus() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "player-prompt-status",
		RequiredParams: []helpers.ParamDef{
			{Name: "promptId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "ID returned by POST /players/prompt"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Show an image or handout to players
//
// Shows an image on the screens of the players. You can target specific users
// on every supported Foundry version. The module sends the share over its own
// socket channel, and does not use the core share flow, because the core flow
// obeys a user list on v13+ only. This endpoint is GM level, thus a claimed
// user must be a GM.
// @tag Players
// @returns The shared src, the title, the targeted users, the users the endpoint could not resolve, and shared=true
func showImage() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "show-image",
		RequiredParams: []helpers.ParamDef{
			{Name: "src", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "Foundry-served path or URL of the image"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "title", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Caption shown above the image"},
			{Name: "users", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Description: "Target users (ids or names); omit to show all (v13+ only)"},
			{Name: "popout", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Also render the popout on the GM's own screen (default true)"},
			userIDParam(),
		},
	}
}

// Spawn token(s) from an actor
//
// Creates one or more tokens on a scene from the prototype token of an actor.
// The endpoint puts them at x/y, next to nearUuid, or at the center of the
// scene. It can also put the new tokens into the active combat and roll their
// initiative. That option is addToCombat, and it needs the encounter:manage
// scope. This endpoint is GM level, thus a claimed user must be a GM.
// @tag Canvas
// @returns The created token uuids, scene id, count, and combat id when added
func tokenSpawn() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "spawn-token",
		RequiredParams: []helpers.ParamDef{
			{Name: "actorUuid", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "UUID of the actor to spawn"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "x", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Scene X coordinate for the first token"},
			{Name: "y", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "Scene Y coordinate for the first token"},
			{Name: "count", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Description: "How many tokens to spawn (default 1)"},
			{Name: "hidden", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Spawn hidden (GM-only visibility)"},
			{Name: "sceneId", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Target scene (default the active scene)"},
			{Name: "nearUuid", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Description: "Place adjacent to this existing token instead of x/y"},
			{Name: "addToCombat", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Add the spawned tokens to combat (requires encounter:manage)"},
			{Name: "rollInitiative", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Roll initiative for the added combatants"},
			userIDParam(),
		},
	}
}

// Apply a system-agnostic hp delta
//
// Changes the hit points of an actor by a signed delta, where a negative
// value is damage. The change goes through the system adapter of the module,
// thus you do not need a raw attribute path as you do for /increase and
// /decrease. temp=true changes temporary hp. clampToMax (true by default) caps
// healing at max hp. This endpoint needs GM level or actor-owner level.
// @tag Entity
// @returns The hp of the actor after the change (value, max, temp)
func actorHpModify() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "modify-hp",
		RequiredParams: []helpers.ParamDef{
			{Name: "actorId", From: []helpers.ParamSource{helpers.FromParams}, Type: helpers.TypeString, Required: true, Description: "UUID of the actor (or a token uuid)"},
			{Name: "delta", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeNumber, Required: true, Description: "Signed hp change (negative = damage)"},
		},
		OptionalParams: []helpers.ParamDef{
			clientIDParam(),
			{Name: "temp", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Adjust temporary hp instead of current hp"},
			{Name: "clampToMax", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeBoolean, Description: "Cap healing at max hp (default true)"},
			userIDParam(),
		},
		// The module wants `uuid`; the route param is `actorId` so this path shares
		// the ownership routes' prefix, and chi allows one wildcard name per segment.
		BuildPayload: func(params helpers.Params, r *http.Request) map[string]any {
			payload := map[string]any{"uuid": params.GetString("actorId")}
			for _, k := range []string{"delta", "temp", "clampToMax", "userId"} {
				if params.Has(k) {
					payload[k] = params[k]
				}
			}
			return payload
		},
	}
}

// Apply a JSON Patch to a document
//
// Applies an RFC 6902 operations array to the source of a document, then
// stores the top-level keys that changed. This makes small edits without a
// full document through PUT /update. A non-GM caller cannot patch _id or
// ownership. This endpoint needs GM level or document-owner level.
// @tag Entity
// @returns The uuid, number of operations applied, and the patched document
func patchApply() helpers.APIRouteConfig {
	return helpers.APIRouteConfig{
		Type: "apply-patch", Timeout: documentWriteTimeout,
		RequiredParams: []helpers.ParamDef{
			{Name: "uuid", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeString, Required: true, Description: "UUID of the document to patch"},
			{Name: "operations", From: []helpers.ParamSource{helpers.FromBody}, Type: helpers.TypeArray, Required: true, Description: "RFC 6902 JSON Patch operations"},
		},
		OptionalParams: []helpers.ParamDef{clientIDParam(), userIDParam()},
	}
}

// Get all connected clients for the authenticated API key
//
// Returns a list of all Foundry VTT clients that are connected under the
// given API key, with their connection details and world information.
// Each client has maxUploadSizeMB: the largest POST /upload body for that world.
// It is MAX_UPLOAD_SIZE_MB when the module of the world takes chunked uploads
// (module 4.0.0 or later), else the smaller of MAX_UPLOAD_SIZE_MB and 250.
// When MAX_UPLOAD_SIZE_MB is 0 (no limit), the value is 1048576 for such a module and 250 for an older one.
// @tag Clients
// @param {string} x-api-key [header] API key for authentication
// @returns Object containing total count and array of connected client details
func clientsHandler(mgr *ws.ClientManager, cfg *config.Config, db *database.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		liveClients := mgr.GetConnectedClientInfos(reqCtx.MasterAPIKey)
		liveMap := make(map[string]ws.ClientInfo, len(liveClients))
		for _, c := range liveClients {
			liveMap[c.ID] = c
		}

		type clientResponse struct {
			ws.ClientInfo
			IsOnline        bool `json:"isOnline"`
			MaxUploadSizeMB int  `json:"maxUploadSizeMB"`
		}

		maxMB := cfg.ReportedMaxUploadSizeMB()
		oneMessageMB := min(maxMB, oneMessageUploadLimit>>20)

		var results []clientResponse

		for _, c := range liveClients {
			limit := oneMessageMB
			if mgr.ClientHasFeatureAnywhere(r.Context(), c.ID, ws.FeatureUploadChunk) {
				limit = maxMB
			}
			results = append(results, clientResponse{ClientInfo: c, IsOnline: true, MaxUploadSizeMB: limit})
		}

		if user, ok := reqCtx.User.(*model.User); ok && user != nil {
			known, err := db.KnownClientStore().FindAllByUser(r.Context(), user.ID)
			if err == nil {
				for _, kc := range known {
					if _, online := liveMap[kc.ClientID]; !online {
						isOnline := mgr.IsClientOnlineAnywhere(r.Context(), kc.ClientID)
						limit := oneMessageMB
						if isOnline && mgr.ClientHasFeatureAnywhere(r.Context(), kc.ClientID, ws.FeatureUploadChunk) {
							limit = maxMB
						}
						results = append(results, clientResponse{
							ClientInfo: ws.ClientInfo{
								ID:             kc.ClientID,
								WorldID:        kc.WorldID.String,
								WorldTitle:     kc.WorldTitle.String,
								FoundryVersion: kc.FoundryVersion.String,
								SystemID:       kc.SystemID.String,
								SystemTitle:    kc.SystemTitle.String,
								SystemVersion:  kc.SystemVersion.String,
								CustomName:     kc.CustomName.String,
							},
							IsOnline:        isOnline,
							MaxUploadSizeMB: limit,
						})
					}
				}
			}
		}

		// Applies to single- and multi-client keys alike: a multi-world key must not
		// list the account's other worlds.
		if reqCtx.ScopedKey != nil && reqCtx.ScopedKey.HasClientRestrictions() {
			var filtered []clientResponse
			for _, c := range results {
				if reqCtx.ScopedKey.CanAccessClient(c.ID) {
					filtered = append(filtered, c)
				}
			}
			results = filtered
		}

		if results == nil {
			results = []clientResponse{}
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{"total": len(results), "clients": results})
	}
}

type keyUserBinding struct {
	UserID    *string           `json:"userId"`
	PerClient map[string]string `json:"perClient"`
}

type keyInfoResponse struct {
	Kind              string          `json:"kind"`
	KeyPrefix         string          `json:"keyPrefix"`
	Scopes            []string        `json:"scopes"`
	ClientIDs         []string        `json:"clientIds"`
	UserBinding       *keyUserBinding `json:"userBinding"`
	MonthlyLimit      *int64          `json:"monthlyLimit"`
	RequestsThisMonth int             `json:"requestsThisMonth"`
	EndpointAllowlist []string        `json:"endpointAllowlist"`
	EndpointDenylist  []string        `json:"endpointDenylist"`
}

// Get the scopes and limits of the calling API key
//
// Returns the scopes, clients, user binding and limits of the key in the
// x-api-key header. Use it at start to compare the scopes of the key with the
// scopes that you need. After a 403 for a missing scope, call it again. Only a
// scoped API key can call it. The call does not count toward the monthly
// request limit, and the endpoint lists of the key do not apply to it. The
// per-minute limit applies. The response never
// holds the key. The kind is always "scoped". The scopes are an empty array
// when the key has no scopes. The clientIds are null when the key can use
// every client of the account. The userBinding is null when the key runs at GM
// level. Else its userId holds one Foundry user ID for every client, or its
// perClient object maps each client ID to a user ID, and the key cannot use a
// client that is not in perClient. The monthlyLimit is null when the key has
// no limit of its own. The requestsThisMonth count can be some seconds behind
// the real count.
// @tag Auth
// @param {string} x-api-key [header] Scoped API key for authentication
// @returns Object with kind, keyPrefix, scopes, clientIds, userBinding, monthlyLimit, requestsThisMonth, endpointAllowlist and endpointDenylist
func keyInfoHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil || reqCtx.ScopedKey == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "A scoped API key is required for API calls. Create one from your dashboard.")
			return
		}
		key := reqCtx.ScopedKey

		resp := keyInfoResponse{
			Kind:              "scoped",
			KeyPrefix:         key.KeyPrefix,
			Scopes:            nonNilStrings(key.Scopes),
			RequestsThisMonth: key.RequestsThisMonth,
			EndpointAllowlist: nonNilStrings(key.EndpointAllowlist),
			EndpointDenylist:  nonNilStrings(key.EndpointDenylist),
		}
		if len(key.ScopedClientIDs) > 0 {
			resp.ClientIDs = key.ScopedClientIDs
		} else if key.ScopedClientID != "" {
			resp.ClientIDs = []string{key.ScopedClientID}
		}
		if len(key.ScopedUserIDs) > 0 {
			resp.UserBinding = &keyUserBinding{PerClient: key.ScopedUserIDs}
		} else if key.ScopedUserID != "" {
			userID := key.ScopedUserID
			resp.UserBinding = &keyUserBinding{UserID: &userID}
		}
		if key.MonthlyLimitSet {
			limit := key.MonthlyLimit
			resp.MonthlyLimit = &limit
		}
		helpers.WriteJSON(w, http.StatusOK, resp)
	}
}

// Delete the calling API key
//
// Deletes the scoped key in the x-api-key header. An app that gets a new key,
// for example after a new pairing, calls it with the old key to revoke that
// key. A key can delete only itself. The relay closes the WebSocket
// connections and the event streams that the key opened, and deletes its
// webhooks. The call does not count toward the monthly request limit, and the
// endpoint lists of the key do not apply to it. The per-minute limit applies.
// The audit log gets an entry for the call. After the call, the key gets 401.
// @tag Auth
// @param {string} x-api-key [header] Scoped API key for authentication
// @returns Object with success and message
func keySelfRevokeHandler(db *database.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil || reqCtx.ScopedKey == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "A scoped API key is required for API calls. Create one from your dashboard.")
			return
		}
		ctx := r.Context()
		keyID := reqCtx.ScopedKey.ID
		key, err := db.ApiKeyStore().FindByID(ctx, keyID)
		if err != nil || key == nil {
			helpers.WriteError(w, http.StatusNotFound, "API key not found")
			return
		}
		if err := db.ApiKeyStore().Delete(ctx, keyID); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete API key")
			return
		}

		// The same clean-up as a delete from the dashboard. The key row is gone,
		// thus the clean-up must complete also when the caller closed the
		// connection: no key can delete these webhooks later.
		cleanUpDeletedKey(ctx, db, key.UserID, keyID, "API key deleted")
		log.Info().Int64("keyId", keyID).Int64("userId", key.UserID).Msg("API key revoked itself")
		helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "message": "API key deleted"})
	}
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
