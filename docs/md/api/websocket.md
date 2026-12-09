---
tag: WebSocket
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import WsTester from '@site/src/components/WsTester';
import WsMessageTester, { WsConnectionBar } from '@site/src/components/WsMessageTester';

# WebSocket API

The WebSocket API provides bidirectional communication with Foundry VTT through the relay server. It supports the same operations as the REST API, plus real-time event subscriptions.

## Connection

Connect to `/ws/api` and authenticate with the **first message** after the socket opens.

```
ws://<host>/ws/api?clientId=<clientId>
```

After the WebSocket opens, send your auth payload as the first message:

```json
{
  "type": "auth",
  "token": "YOUR_SCOPED_API_KEY"
}
```

The relay responds with `{ "type": "auth-success" }` on success, or closes the connection with code `4002` on failure.

`clientId` is auto-resolved when omitted: if your scoped key is bound to one client it is used automatically; if multiple clients are connected, you must specify which one.

## Message Format

All messages are JSON objects with a `type` field. Request messages must also include a `requestId` for correlation.

### Request

```json
{
  "type": "search",
  "requestId": "my-unique-id",
  "query": "dragon"
}
```

### Response

```json
{
  "type": "search-result",
  "requestId": "my-unique-id",
  "clientId": "abc123",
  "results": [...]
}
```

## Event Subscriptions

Subscribe to real-time events from Foundry:

```json
{
  "type": "subscribe",
  "channel": "chat-events",
  "filters": { "speaker": "GM" }
}
```

Available channels: `chat-events`, `roll-events`

To unsubscribe:

```json
{
  "type": "unsubscribe",
  "channel": "chat-events"
}
```

## Try It Out

Use the connection bar below to connect once — all message testers on this page share the same connection.

<WsConnectionBar />

---

## Entity

### `entity`

Get entity details

Returns the details of one entity. To get only a part of the entity, name the fields in the fields parameter. The response then has only those fields, with _id and uuid. The relay sends fields to the module, and the module removes the other fields after its permission check. Thus, for a key that is limited to a Foundry user, fields cannot show data that the user does not get without it. The fields parameter needs module 4.0.0. An older module ignores it and returns the full entity.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | no | UUID of the entity to retrieve (optional if selected=true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `actor` | boolean | no | Return the actor of specified entity |
| `fields` | string | no | Comma list of the fields to return, as dot paths, for example `name,system.attributes.hp,items.name`. A path that goes through an array applies to each element: `items.name` gives the name of each item. The response keeps `_id` and `uuid` at the top level and in each array element. The module ignores a path that the entity does not have. With `selected=true`, the list applies to each entity. Limits: 50 paths, and 200 characters for each path. Needs module 4.0.0 |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="entity" parameters={[{"name":"uuid","type":"string","required":false,"description":"UUID of the entity to retrieve (optional if selected=true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"actor","type":"boolean","required":false,"description":"Return the actor of specified entity"},{"name":"fields","type":"string","required":false,"description":"Comma list of the fields to return, as dot paths, for example `name,system.attributes.hp,items.name`. A path that goes through an array applies to each element: `items.name` gives the name of each item. The response keeps `_id` and `uuid` at the top level and in each array element. The module ignores a path that the entity does not have. With `selected=true`, the list applies to each entity. Limits: 50 paths, and 200 characters for each path. Needs module 4.0.0"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `actor-summary`

Get lightweight actor summaries

Returns a lightweight list of all world actors with uuid, name, and type. It also returns hp, ac, level, and class where the adapter of the game system supports them. Only dnd5e is implemented. Other systems return the identity fields only. You do not need search or full entity payloads. A claimed user sees only the actors that user can observe. The response holds 200 actors by default and 1000 at most. It has no offset: when truncated is true, use actorType to get a smaller list.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorType` | string | no | Only actors of this type (e.g. character, npc) |
| `limit` | number | no | Maximum number of actors to return (default 200, maximum 1000) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="actor-summary" parameters={[{"name":"actorType","type":"string","required":false,"description":"Only actors of this type (e.g. character, npc)"},{"name":"limit","type":"number","required":false,"description":"Maximum number of actors to return (default 200, maximum 1000)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `create`

Create a new entity

Creates a new entity in the Foundry world. To put the entity in a folder, send the folder ID in the folder parameter, or keep the folder field inside data. Each of the two takes the folder ID or the folder UUID. The folder parameter wins. Thus a document that you copy from GET /get keeps its folder. When the folder field inside data is not a folder of this world for this document type, the entity gets no folder and the response has a warning. With override, an entity that exists stays in its folder when the request names no folder. The folder field inside data needs module 4.0.0. An older module ignores it and puts the entity at the root. To create a macro, send the entityType Macro, for example `{"entityType": "Macro", "data": {"name": "Hello", "type": "script", "command": "ui.notifications.info('Hello')"}}`. A macro holds code, thus two conditions apply. The key must have the macro:write scope, and a GM must turn on "Allow Macro Creation/Editing" in the settings of the REST API module.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `entityType` | string | **yes** | Document type of entity to create (Scene, Actor, Item, JournalEntry, RollTable, Cards, Macro, Playlist, ext.) |
| `data` | object | **yes** | Data for the new entity |
| `folder` | string | no | ID of the folder for the new entity, for example `Xyz123AbCdEfGhIj`. This parameter wins over a `folder` field inside `data`. Without this parameter, module 4.0.0 uses the `folder` field inside `data`. With no folder in the request, the new entity has no folder. Module 4.0.0 accepts the folder ID and the folder UUID (`Folder.Xyz123AbCdEfGhIj`), in this parameter and in the `folder` field inside `data`. For module 3.4.1, give the ID, not the UUID: remove `Folder.` from a folder UUID |
| `keepId` | boolean | no | If true, preserve the _id from the provided data instead of generating a new one |
| `override` | boolean | no | If true and keepId is set, replace any existing entity with the same ID |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="create" parameters={[{"name":"entityType","type":"string","required":true,"description":"Document type of entity to create (Scene, Actor, Item, JournalEntry, RollTable, Cards, Macro, Playlist, ext.)"},{"name":"data","type":"object","required":true,"description":"Data for the new entity"},{"name":"folder","type":"string","required":false,"description":"ID of the folder for the new entity, for example `Xyz123AbCdEfGhIj`. This parameter wins over a `folder` field inside `data`. Without this parameter, module 4.0.0 uses the `folder` field inside `data`. With no folder in the request, the new entity has no folder. Module 4.0.0 accepts the folder ID and the folder UUID (`Folder.Xyz123AbCdEfGhIj`), in this parameter and in the `folder` field inside `data`. For module 3.4.1, give the ID, not the UUID: remove `Folder.` from a folder UUID"},{"name":"keepId","type":"boolean","required":false,"description":"If true, preserve the _id from the provided data instead of generating a new one"},{"name":"override","type":"boolean","required":false,"description":"If true and keepId is set, replace any existing entity with the same ID"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `update`

Update an entity

Updates an entity that exists in the Foundry world. The UUID can name an entry of a compendium pack, for example Compendium.world.my-pack.Item.Xyz123AbCdEfGhIj. The pack must not be locked: Foundry refuses a write to a locked pack, and the response then has the Foundry error. The relay does not unlock a pack. An embedded document in the data that the entity does not have is made. For example, a journal update with a page in `data.pages` makes that page, also when the `_id` is the ID of a page that was deleted before.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `data` | object | **yes** | Object containing the fields to update |
| `uuid` | string | no | UUID of the entity to retrieve (optional if selected=true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `actor` | boolean | no | Whether to update the actor of specified entity |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="update" parameters={[{"name":"data","type":"object","required":true,"description":"Object containing the fields to update"},{"name":"uuid","type":"string","required":false,"description":"UUID of the entity to retrieve (optional if selected=true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"actor","type":"boolean","required":false,"description":"Whether to update the actor of specified entity"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `delete`

Delete an entity

Deletes an entity from the Foundry world. The UUID can name an entry of a compendium pack, for example Compendium.world.my-pack.Item.Xyz123AbCdEfGhIj. The pack must not be locked: Foundry refuses a write to a locked pack, and the response then has the Foundry error. The relay does not unlock a pack.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | no | UUID of the entity to retrieve (optional if selected=true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="delete" parameters={[{"name":"uuid","type":"string","required":false,"description":"UUID of the entity to retrieve (optional if selected=true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `give`

Give an item to another entity

Transfers an item from one entity to another.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `fromUuid` | string | no | UUID of the entity giving the item |
| `toUuid` | string | no | UUID of the entity receiving the item |
| `selected` | boolean | no | Whether to get the selected entity |
| `itemUuid` | string | no | UUID of the item to give |
| `itemName` | string | no | Name of the item to give (alternative to itemUuid) |
| `quantity` | number | no | Quantity of items to give |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="give" parameters={[{"name":"fromUuid","type":"string","required":false,"description":"UUID of the entity giving the item"},{"name":"toUuid","type":"string","required":false,"description":"UUID of the entity receiving the item"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"itemUuid","type":"string","required":false,"description":"UUID of the item to give"},{"name":"itemName","type":"string","required":false,"description":"Name of the item to give (alternative to itemUuid)"},{"name":"quantity","type":"number","required":false,"description":"Quantity of items to give"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `remove`

Remove an item from an entity

Removes an item from the inventory of an entity.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | no | UUID of the actor to remove the item from |
| `selected` | boolean | no | Whether to get the selected entity |
| `itemUuid` | string | no | UUID of the item to remove |
| `itemName` | string | no | Name of the item to remove (alternative to itemUuid) |
| `quantity` | number | no | Quantity of items to remove |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="remove" parameters={[{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor to remove the item from"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"itemUuid","type":"string","required":false,"description":"UUID of the item to remove"},{"name":"itemName","type":"string","required":false,"description":"Name of the item to remove (alternative to itemUuid)"},{"name":"quantity","type":"number","required":false,"description":"Quantity of items to remove"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `add-item`

Add an item to an actor

Adds an item to the inventory of an actor. Identify the actor by UUID or by name. Identify the source item by UUID (world or compendium) or by name. A stackable item type merges onto an identical item on the actor. A unique type, such as a spell or a feature, always creates a new embedded item. When a claimed user handles the request, that user must be an owner of the actor.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | no | UUID of the actor to add the item to (optional if actorName provided) |
| `actorName` | string | no | Name of the actor (optional if actorUuid provided) |
| `itemUuid` | string | no | UUID of the source item, from the world or a compendium (optional if itemName provided) |
| `itemName` | string | no | Name of the source item, matched via the search index (optional if itemUuid provided) |
| `quantity` | number | no | Quantity to add (default: 1) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="add-item" parameters={[{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor to add the item to (optional if actorName provided)"},{"name":"actorName","type":"string","required":false,"description":"Name of the actor (optional if actorUuid provided)"},{"name":"itemUuid","type":"string","required":false,"description":"UUID of the source item, from the world or a compendium (optional if itemName provided)"},{"name":"itemName","type":"string","required":false,"description":"Name of the source item, matched via the search index (optional if itemUuid provided)"},{"name":"quantity","type":"number","required":false,"description":"Quantity to add (default: 1)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `add-resource`

Add or adjust a named resource on an actor

Changes a named resource pool on an actor by a signed amount. Identify the actor by UUID or by name. Use a negative amount to remove. Each game system keeps resources in a different shape, thus the game system must be supported. When a claimed user handles the request, that user must be an owner of the actor.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `resourceName` | string | **yes** | Name of the resource to add or adjust |
| `amount` | number | **yes** | Amount to add (positive) or remove (negative) |
| `actorUuid` | string | no | UUID of the actor (optional if actorName provided) |
| `actorName` | string | no | Name of the actor (optional if actorUuid provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="add-resource" parameters={[{"name":"resourceName","type":"string","required":true,"description":"Name of the resource to add or adjust"},{"name":"amount","type":"number","required":true,"description":"Amount to add (positive) or remove (negative)"},{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if actorName provided)"},{"name":"actorName","type":"string","required":false,"description":"Name of the actor (optional if actorUuid provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `decrease`

Decrease an attribute

Decreases a numeric attribute of an entity by the specified amount.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `attribute` | string | **yes** | The attribute to decrease (e.g., hp.value) |
| `amount` | number | **yes** | The amount to decrease by |
| `uuid` | string | no | UUID of the entity to retrieve (optional if selected=true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="decrease" parameters={[{"name":"attribute","type":"string","required":true,"description":"The attribute to decrease (e.g., hp.value)"},{"name":"amount","type":"number","required":true,"description":"The amount to decrease by"},{"name":"uuid","type":"string","required":false,"description":"UUID of the entity to retrieve (optional if selected=true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `increase`

Increase an attribute

Increases a numeric attribute of an entity by the specified amount.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `attribute` | string | **yes** | The attribute to increase (e.g., hp.value) |
| `amount` | number | **yes** | The amount to increase by |
| `uuid` | string | no | UUID of the entity to retrieve (optional if selected=true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="increase" parameters={[{"name":"attribute","type":"string","required":true,"description":"The attribute to increase (e.g., hp.value)"},{"name":"amount","type":"number","required":true,"description":"The amount to increase by"},{"name":"uuid","type":"string","required":false,"description":"UUID of the entity to retrieve (optional if selected=true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `kill`

Kill an entity

Sets the HP of the entity to 0.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | no | UUID of the entity to retrieve (optional if selected=true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="kill" parameters={[{"name":"uuid","type":"string","required":false,"description":"UUID of the entity to retrieve (optional if selected=true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `modify-hp`

Apply a system-agnostic hp delta

Changes the hit points of an actor by a signed delta, where a negative value is damage. The change goes through the system adapter of the module, thus you do not need a raw attribute path as you do for /increase and /decrease. temp=true changes temporary hp. clampToMax (true by default) caps healing at max hp. This endpoint needs GM level or actor-owner level.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorId` | string | **yes** | UUID of the actor (or a token uuid) |
| `delta` | number | **yes** | Signed hp change (negative = damage) |
| `temp` | boolean | no | Adjust temporary hp instead of current hp |
| `clampToMax` | boolean | no | Cap healing at max hp (default true) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="modify-hp" parameters={[{"name":"actorId","type":"string","required":true,"description":"UUID of the actor (or a token uuid)"},{"name":"delta","type":"number","required":true,"description":"Signed hp change (negative = damage)"},{"name":"temp","type":"boolean","required":false,"description":"Adjust temporary hp instead of current hp"},{"name":"clampToMax","type":"boolean","required":false,"description":"Cap healing at max hp (default true)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `apply-patch`

Apply a JSON Patch to a document

Applies an RFC 6902 operations array to the source of a document, then stores the top-level keys that changed. This makes small edits without a full document through PUT /update. A non-GM caller cannot patch _id or ownership. This endpoint needs GM level or document-owner level.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the document to patch |
| `operations` | array | **yes** | RFC 6902 JSON Patch operations |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="apply-patch" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the document to patch"},{"name":"operations","type":"array","required":true,"description":"RFC 6902 JSON Patch operations"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Structure

### `structure`

Get the structure of the Foundry world

Returns the folder and compendium structure of the specified Foundry world.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `includeEntityData` | boolean | no | Whether to include full entity data or just UUIDs and names |
| `path` | string | no | Path to read structure from (null = root) |
| `recursive` | boolean | no | Whether to read down the folder tree |
| `recursiveDepth` | number | no | Depth to recurse into folders (default 5) |
| `types` | string | no | Types to return (Scene/Actor/Item/JournalEntry/RollTable/Cards/Macro/Playlist), can be comma-separated or JSON array |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="structure" parameters={[{"name":"includeEntityData","type":"boolean","required":false,"description":"Whether to include full entity data or just UUIDs and names"},{"name":"path","type":"string","required":false,"description":"Path to read structure from (null = root)"},{"name":"recursive","type":"boolean","required":false,"description":"Whether to read down the folder tree"},{"name":"recursiveDepth","type":"number","required":false,"description":"Depth to recurse into folders (default 5)"},{"name":"types","type":"string","required":false,"description":"Types to return (Scene/Actor/Item/JournalEntry/RollTable/Cards/Macro/Playlist), can be comma-separated or JSON array"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `get-folder`

Get a specific folder by name

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `name` | string | **yes** | Name of the folder to retrieve |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-folder" parameters={[{"name":"name","type":"string","required":true,"description":"Name of the folder to retrieve"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `create-folder`

Create a new folder

Creates one folder with name, or each folder of path. A request with no name and no path gets the error "'name' or 'path' is required". With path, for example Campaign/NPCs/Town, the module uses a folder that exists with the same name and type at each level, and makes each folder that is absent. The module compares names exactly, and the case of a letter counts. The module removes the spaces at the start and the end of each name, and a name of spaces only is an empty name. The response has the last folder of the path in data. With path, data also has path, and created: the IDs of the folders that this request made. The module checks the path and the depth before the first write. Foundry has a depth limit for folders, and a path that goes deeper gets an error and makes no folder. If Foundry refuses a folder after that, the folders that the request made stay, and the error names their IDs. Two requests with the same new path at the same time can make two sets of folders, because Foundry permits two folders with one name. The path parameter needs module 4.0.0.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `folderType` | string | **yes** | Type of folder (Scene, Actor, Item, JournalEntry, RollTable, Cards, Macro, Playlist) |
| `name` | string | no | Name of the new folder. Give `name` or `path`, not the two. A name can contain `/` |
| `path` | string | no | Folder names with `/` between them, for example `Campaign/NPCs/Town`. The path starts at `parentFolderId`, or at the root. Each name has 1 to 255 characters, and a name of spaces only is an empty name. Give `name` or `path`, not the two. Needs module 4.0.0 |
| `parentFolderId` | string | no | ID of the parent folder (optional for root level) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="create-folder" parameters={[{"name":"folderType","type":"string","required":true,"description":"Type of folder (Scene, Actor, Item, JournalEntry, RollTable, Cards, Macro, Playlist)"},{"name":"name","type":"string","required":false,"description":"Name of the new folder. Give `name` or `path`, not the two. A name can contain `/`"},{"name":"path","type":"string","required":false,"description":"Folder names with `/` between them, for example `Campaign/NPCs/Town`. The path starts at `parentFolderId`, or at the root. Each name has 1 to 255 characters, and a name of spaces only is an empty name. Give `name` or `path`, not the two. Needs module 4.0.0"},{"name":"parentFolderId","type":"string","required":false,"description":"ID of the parent folder (optional for root level)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `delete-folder`

Delete a folder

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `folderId` | string | **yes** | ID of the folder to delete |
| `deleteAll` | boolean | no | Whether to delete all entities in the folder |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="delete-folder" parameters={[{"name":"folderId","type":"string","required":true,"description":"ID of the folder to delete"},{"name":"deleteAll","type":"boolean","required":false,"description":"Whether to delete all entities in the folder"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Search

### `search`

Search entities

Searches for entities in the Foundry world with a query string. The search covers world entities and compendiums, and uses the built-in search engine. No third-party module is necessary. The engine ranks the results by relevance in this order: exact match, prefix match, substring match, word-prefix match, and subsequence match. Three filters keep only the documents of players: hasPlayerOwner, ownerActive and assignedCharacter. They combine with AND, and the limit applies after them. A compendium entry never passes one of them. They need module 4.0.0. An older module ignores them and returns each match, with no error.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `query` | string | no | Search query string (omit to browse all entities matching filter) |
| `filter` | string | no | Filter string — simple: filter="Actor"; compound: filter="documentType:Item,subType:weapon". Supported keys: documentType, subType, folder, package, resultType |
| `excludeCompendiums` | boolean | no | Exclude compendium entries from results (default: false — compendiums are included by default) |
| `limit` | number | no | Maximum number of results to return (default: 200, max: 500) |
| `minified` | boolean | no | Return minimal fields only — uuid, id, name, img, documentType (default: false) |
| `ownedByUserId` | string | no | Filter results to only documents the specified Foundry user (ID or username) has Owner permission on |
| `hasPlayerOwner` | boolean | no | If true, keep only the documents on which a user who is not a GM has Owner permission (default: false). Needs module 4.0.0 |
| `ownerActive` | boolean | no | If true, keep only the documents on which a user who is not a GM, and who is logged in now, has Owner permission (default: false). Needs module 4.0.0 |
| `assignedCharacter` | boolean | no | If true, keep only the actors that are the assigned character of a user who is not a GM (default: false). Needs module 4.0.0 |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="search" parameters={[{"name":"query","type":"string","required":false,"description":"Search query string (omit to browse all entities matching filter)"},{"name":"filter","type":"string","required":false,"description":"Filter string — simple: filter=\"Actor\"; compound: filter=\"documentType:Item,subType:weapon\". Supported keys: documentType, subType, folder, package, resultType"},{"name":"excludeCompendiums","type":"boolean","required":false,"description":"Exclude compendium entries from results (default: false — compendiums are included by default)"},{"name":"limit","type":"number","required":false,"description":"Maximum number of results to return (default: 200, max: 500)"},{"name":"minified","type":"boolean","required":false,"description":"Return minimal fields only — uuid, id, name, img, documentType (default: false)"},{"name":"ownedByUserId","type":"string","required":false,"description":"Filter results to only documents the specified Foundry user (ID or username) has Owner permission on"},{"name":"hasPlayerOwner","type":"boolean","required":false,"description":"If true, keep only the documents on which a user who is not a GM has Owner permission (default: false). Needs module 4.0.0"},{"name":"ownerActive","type":"boolean","required":false,"description":"If true, keep only the documents on which a user who is not a GM, and who is logged in now, has Owner permission (default: false). Needs module 4.0.0"},{"name":"assignedCharacter","type":"boolean","required":false,"description":"If true, keep only the actors that are the assigned character of a user who is not a GM (default: false). Needs module 4.0.0"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Filter

### `filter-documents`

Filter documents by system-aware criteria

Queries documents of one type (Actor or Item) with system-aware criteria. The generic name, actorType/itemType and limit criteria work on every system. The game-system adapter in the module resolves the remaining criteria (dnd5e today). On other systems the module rejects them with an unsupported-system error. scope selects where the module searches: the world, actor inventories (items), or the pre-built compendium index (see POST /compendium/index/rebuild). The compendium scope only accepts criteria that the index stores per entry. The module rejects unknown documentType or criteria keys and lists the supported set in the error. For text search across all document types, use GET /search instead.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `documentType` | string | **yes** | Document type to filter: Actor or Item |
| `scope` | string | no | Where to search: world (default), actors (items embedded in actors; Item only), all (world plus actors; Item only), or compendium (the pre-built index) |
| `criteria` | object | no | Criteria object, e.g. \{"crMin":5\}; unknown keys are rejected. Generic keys: name, actorType/itemType. System keys (dnd5e) for actors: crMin, crMax, creatureType, size, disposition, hpMin, hpMax, acMin, acMax, abilities; for items: rarity, spellLevel, requiresAttunement, priceMax, weightMax |
| `limit` | number | no | Maximum number of results to return (default: 100, capped at 1000) |
| `offset` | number | no | Number of matching results to skip before the page starts, a non-negative integer (default: 0) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="filter-documents" parameters={[{"name":"documentType","type":"string","required":true,"description":"Document type to filter: Actor or Item"},{"name":"scope","type":"string","required":false,"description":"Where to search: world (default), actors (items embedded in actors; Item only), all (world plus actors; Item only), or compendium (the pre-built index)"},{"name":"criteria","type":"object","required":false,"description":"Criteria object, e.g. {\"crMin\":5}; unknown keys are rejected. Generic keys: name, actorType/itemType. System keys (dnd5e) for actors: crMin, crMax, creatureType, size, disposition, hpMin, hpMax, acMin, acMax, abilities; for items: rarity, spellLevel, requiresAttunement, priceMax, weightMax"},{"name":"limit","type":"number","required":false,"description":"Maximum number of results to return (default: 100, capped at 1000)"},{"name":"offset","type":"number","required":false,"description":"Number of matching results to skip before the page starts, a non-negative integer (default: 0)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Compendium

### `list-compendiums`

List all compendium packs

Returns metadata for every compendium pack in the world (id, label, document type, source package, and index size).

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="list-compendiums" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `get-compendium-index`

Get the compendium index

Returns the pre-computed compendium index that POST /compendium/index/rebuild built for one document type (default Actor), with optional index-side filters. Claimed users only see entries from packs they can observe. Errors if no index exists for that document type yet.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `documentType` | string | no | Document type of the index to read: Actor (default) or Item |
| `name` | string | no | Case-insensitive name substring filter |
| `pack` | string | no | Only entries from this pack ID |
| `creatureType` | string | no | Creature type filter (e.g. dragon, undead; dnd5e Actor index) |
| `size` | string | no | Size filter (e.g. tiny, sm, med, lg, huge, grg; dnd5e Actor index) |
| `crMin` | number | no | Minimum challenge rating (dnd5e Actor index) |
| `crMax` | number | no | Maximum challenge rating (dnd5e Actor index) |
| `legendary` | boolean | no | Only legendary (true) or non-legendary (false) creatures (dnd5e Actor index) |
| `spellcasting` | boolean | no | Only spellcasters (true) or non-spellcasters (false) (dnd5e Actor index) |
| `itemType` | string | no | Item subtype filter (e.g. weapon, spell; Item index) |
| `rarity` | string | no | Rarity filter, e.g. common, rare, veryRare, legendary (dnd5e Item index) |
| `spellLevel` | number | no | Exact spell level (dnd5e Item index) |
| `requiresAttunement` | boolean | no | Only items that require attunement (true) or do not (false) (dnd5e Item index) |
| `priceMax` | number | no | Maximum price in the item's denomination (dnd5e Item index) |
| `weightMax` | number | no | Maximum weight (dnd5e Item index) |
| `limit` | number | no | Maximum number of entries to return (default 200, capped at 1000) |
| `offset` | number | no | Number of matching entries to skip before the page starts, a non-negative integer (default: 0) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-compendium-index" parameters={[{"name":"documentType","type":"string","required":false,"description":"Document type of the index to read: Actor (default) or Item"},{"name":"name","type":"string","required":false,"description":"Case-insensitive name substring filter"},{"name":"pack","type":"string","required":false,"description":"Only entries from this pack ID"},{"name":"creatureType","type":"string","required":false,"description":"Creature type filter (e.g. dragon, undead; dnd5e Actor index)"},{"name":"size","type":"string","required":false,"description":"Size filter (e.g. tiny, sm, med, lg, huge, grg; dnd5e Actor index)"},{"name":"crMin","type":"number","required":false,"description":"Minimum challenge rating (dnd5e Actor index)"},{"name":"crMax","type":"number","required":false,"description":"Maximum challenge rating (dnd5e Actor index)"},{"name":"legendary","type":"boolean","required":false,"description":"Only legendary (true) or non-legendary (false) creatures (dnd5e Actor index)"},{"name":"spellcasting","type":"boolean","required":false,"description":"Only spellcasters (true) or non-spellcasters (false) (dnd5e Actor index)"},{"name":"itemType","type":"string","required":false,"description":"Item subtype filter (e.g. weapon, spell; Item index)"},{"name":"rarity","type":"string","required":false,"description":"Rarity filter, e.g. common, rare, veryRare, legendary (dnd5e Item index)"},{"name":"spellLevel","type":"number","required":false,"description":"Exact spell level (dnd5e Item index)"},{"name":"requiresAttunement","type":"boolean","required":false,"description":"Only items that require attunement (true) or do not (false) (dnd5e Item index)"},{"name":"priceMax","type":"number","required":false,"description":"Maximum price in the item's denomination (dnd5e Item index)"},{"name":"weightMax","type":"number","required":false,"description":"Maximum weight (dnd5e Item index)"},{"name":"limit","type":"number","required":false,"description":"Maximum number of entries to return (default 200, capped at 1000)"},{"name":"offset","type":"number","required":false,"description":"Number of matching entries to skip before the page starts, a non-negative integer (default: 0)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `get-compendium-document`

Get a document from a compendium pack

Returns one document from a compendium pack by ID or by exact name (game.packs.get(pack).getDocument(id)).

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `pack` | string | **yes** | Compendium pack collection ID (e.g. dnd5e.monsters) |
| `id` | string | **yes** | Document ID or exact name within the pack |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-compendium-document" parameters={[{"name":"pack","type":"string","required":true,"description":"Compendium pack collection ID (e.g. dnd5e.monsters)"},{"name":"id","type":"string","required":true,"description":"Document ID or exact name within the pack"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `rebuild-compendium-index`

Rebuild the compendium index

Iterates every compendium pack of one document type (default Actor) and extracts metadata via the systems adapter in the module. For dnd5e actors the index stores cr, creature type, size, legendary and spellcasting. For dnd5e items it stores rarity, spell level, price, weight and attunement. Other systems fall back to name/type only. The index lives in a world-scoped module setting, one sub-index per document type. Rebuilds are manual and per-type because pack contents change rarely. The stored setting has a 2 MB cap across all document types. A world over that cap gets an error with guidance to pass packs and index fewer of them. GM-level mutation: claimed users must be GMs. When the module cannot read a pack, the rebuild continues. The index then has no entry of that pack, and failedPacks in the response names the pack and the error.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `documentType` | string | no | Document type to index: Actor (default) or Item |
| `packs` | array | no | Limit the rebuild to these pack IDs of the document type (default: all its packs) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="rebuild-compendium-index" parameters={[{"name":"documentType","type":"string","required":false,"description":"Document type to index: Actor (default) or Item"},{"name":"packs","type":"array","required":false,"description":"Limit the rebuild to these pack IDs of the document type (default: all its packs)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Journal

### `journal-pages-get`

List the pages of a journal entry

Returns each page of a journal entry (id, name, type, sort, and a plain-text preview of the page body). Claimed users must be able to observe the entry.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the JournalEntry |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="journal-pages-get" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the JournalEntry"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `journal-page-get`

Get one journal page

Returns a single journal page including its full HTML body (text.content). Claimed users must be able to observe the parent entry.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the JournalEntry |
| `pageId` | string | **yes** | ID of the page within the entry |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="journal-page-get" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the JournalEntry"},{"name":"pageId","type":"string","required":true,"description":"ID of the page within the entry"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `journal-page-create`

Create a journal page

Adds a page to a journal entry. A text page takes content (HTML or Markdown). An image, pdf, or video page takes src. This endpoint needs GM level or entry-owner level.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the JournalEntry |
| `name` | string | **yes** | Page name |
| `pageType` | string | no | Page type: text (default), image, pdf, video |
| `content` | string | no | Body for a text page |
| `format` | string | no | Text page format: html (default) or markdown |
| `src` | string | no | Path or URL to the file; required for image, pdf and video pages |
| `caption` | string | no | Caption for an image page |
| `sort` | number | no | Sort order within the entry |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="journal-page-create" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the JournalEntry"},{"name":"name","type":"string","required":true,"description":"Page name"},{"name":"pageType","type":"string","required":false,"description":"Page type: text (default), image, pdf, video"},{"name":"content","type":"string","required":false,"description":"Body for a text page"},{"name":"format","type":"string","required":false,"description":"Text page format: html (default) or markdown"},{"name":"src","type":"string","required":false,"description":"Path or URL to the file; required for image, pdf and video pages"},{"name":"caption","type":"string","required":false,"description":"Caption for an image page"},{"name":"sort","type":"number","required":false,"description":"Sort order within the entry"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `journal-page-update`

Update or append to a journal page

Updates the name, the body, and the sort order of a page. mode=append adds the new content onto the end of the body. mode=replace (the default) overwrites the body. content applies to a text page and src applies to a media page. It is an error to send both. pageId accepts an id or a page name. This endpoint needs GM level or entry-owner level.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the JournalEntry |
| `pageId` | string | **yes** | ID of the page within the entry |
| `name` | string | no | New page name |
| `content` | string | no | Body to write (text pages only) |
| `src` | string | no | New file path or URL (image, pdf and video pages only) |
| `caption` | string | no | New caption for an image page |
| `sort` | number | no | New sort order within the entry |
| `mode` | string | no | replace (default) or append |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="journal-page-update" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the JournalEntry"},{"name":"pageId","type":"string","required":true,"description":"ID of the page within the entry"},{"name":"name","type":"string","required":false,"description":"New page name"},{"name":"content","type":"string","required":false,"description":"Body to write (text pages only)"},{"name":"src","type":"string","required":false,"description":"New file path or URL (image, pdf and video pages only)"},{"name":"caption","type":"string","required":false,"description":"New caption for an image page"},{"name":"sort","type":"number","required":false,"description":"New sort order within the entry"},{"name":"mode","type":"string","required":false,"description":"replace (default) or append"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `journal-page-delete`

Delete a journal page

Removes a page from a journal entry. pageId accepts an id or a page name. This endpoint needs GM level or entry-owner level.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the JournalEntry |
| `pageId` | string | **yes** | ID or name of the page within the entry |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="journal-page-delete" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the JournalEntry"},{"name":"pageId","type":"string","required":true,"description":"ID or name of the page within the entry"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `journal-pages-reorder`

Reorder journal pages

Sets the page order of a journal entry. The listed pages get ascending sort values in the order that you give. A page that you do not list keeps its relative order after the listed pages. An unknown page or a repeated page rejects the full request, thus an entry never stays half-reordered. This endpoint needs GM level or entry-owner level.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the JournalEntry |
| `pageIds` | array | **yes** | Page ids or names in the desired order |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="journal-pages-reorder" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the JournalEntry"},{"name":"pageIds","type":"array","required":true,"description":"Page ids or names in the desired order"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Table

### `tables`

List all rollable tables

Returns all RollTable documents in the Foundry world with their metadata.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="tables" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `get-table`

Get a rollable table

Returns one RollTable by ID or by name, with its results.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tableId` | string | **yes** | ID or name of the rollable table |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-table" parameters={[{"name":"tableId","type":"string","required":true,"description":"ID or name of the rollable table"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `get-table-results`

Get the results of a rollable table

Returns the results of a RollTable with their drawn state.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tableId` | string | **yes** | ID or name of the rollable table |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-table-results" parameters={[{"name":"tableId","type":"string","required":true,"description":"ID or name of the rollable table"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `create-table`

Create a rollable table

Creates a new RollTable document in the Foundry world. When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `name` | string | **yes** | Name of the new table |
| `description` | string | no | Description of the table |
| `formula` | string | no | Dice formula used to roll on the table (e.g., "1d20") |
| `replacement` | boolean | no | Whether drawn results remain available for future draws |
| `displayRoll` | boolean | no | Whether rolls on this table are posted to chat |
| `img` | string | no | Image path for the table |
| `results` | array | no | Array of table result objects (text, weight, range, etc.) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="create-table" parameters={[{"name":"name","type":"string","required":true,"description":"Name of the new table"},{"name":"description","type":"string","required":false,"description":"Description of the table"},{"name":"formula","type":"string","required":false,"description":"Dice formula used to roll on the table (e.g., \"1d20\")"},{"name":"replacement","type":"boolean","required":false,"description":"Whether drawn results remain available for future draws"},{"name":"displayRoll","type":"boolean","required":false,"description":"Whether rolls on this table are posted to chat"},{"name":"img","type":"string","required":false,"description":"Image path for the table"},{"name":"results","type":"array","required":false,"description":"Array of table result objects (text, weight, range, etc.)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `update-table`

Update a rollable table

Updates fields on an existing RollTable document. When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tableId` | string | **yes** | ID or name of the rollable table |
| `data` | object | **yes** | Object containing the table fields to update |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="update-table" parameters={[{"name":"tableId","type":"string","required":true,"description":"ID or name of the rollable table"},{"name":"data","type":"object","required":true,"description":"Object containing the table fields to update"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `delete-table`

Delete a rollable table

Deletes a RollTable document from the Foundry world. When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tableId` | string | **yes** | ID or name of the rollable table |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="delete-table" parameters={[{"name":"tableId","type":"string","required":true,"description":"ID or name of the rollable table"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `reset-table`

Reset a rollable table

Resets the drawn state of the table. All drawn results go back to the pool (table.reset()). When a claimed user handles the request, that user must be an owner of the table.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tableId` | string | **yes** | ID or name of the rollable table |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="reset-table" parameters={[{"name":"tableId","type":"string","required":true,"description":"ID or name of the rollable table"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `roll-table`

Roll on a table

Draws from the rollable table (table.draw()) and returns the roll total and drawn results. When a claimed user handles the request, that user must be an owner of the table.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tableId` | string | **yes** | ID or name of the rollable table |
| `displayChat` | boolean | no | Whether to post the drawn result to chat (default: true) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="roll-table" parameters={[{"name":"tableId","type":"string","required":true,"description":"ID or name of the rollable table"},{"name":"displayChat","type":"boolean","required":false,"description":"Whether to post the drawn result to chat (default: true)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Ownership

### `get-ownership`

Get document ownership

Returns the ownership map of one world document (document.ownership). The response resolves each per-user entry to a user name and a level name, and includes the default level. Address the document with its full UUID (Actor.xyz, Item.abc, JournalEntry.def, ...). The module rejects embedded and compendium documents.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | Full UUID of the document to read (Actor.xyz, Item.abc, JournalEntry.def, ...) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-ownership" parameters={[{"name":"uuid","type":"string","required":true,"description":"Full UUID of the document to read (Actor.xyz, Item.abc, JournalEntry.def, ...)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `set-ownership`

Set document ownership

Sets an ownership level for a user on one or more world documents through document.update(). Give the level by name (NONE, LIMITED, OBSERVER, OWNER) or by number (0-3). Pass targetUserId "default" to change the fallback level. Address the documents with exactly one of uuid, uuids, or selector ("party" / "friendly-npcs", actors only). When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `targetUserId` | string | **yes** | User ID or name to grant the level to, or "default" for the document's fallback level |
| `level` | string | **yes** | Ownership level: NONE, LIMITED, OBSERVER, OWNER or 0-3 |
| `uuid` | string | no | Full UUID of one document to update. Pass exactly one of uuid, uuids, selector |
| `uuids` | array | no | Full UUIDs of the documents to update. Pass exactly one of uuid, uuids, selector |
| `selector` | string | no | Actor selector: "party" (all character actors) or "friendly-npcs" (non-character actors with a FRIENDLY prototype token). Pass exactly one of uuid, uuids, selector |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="set-ownership" parameters={[{"name":"targetUserId","type":"string","required":true,"description":"User ID or name to grant the level to, or \"default\" for the document's fallback level"},{"name":"level","type":"string","required":true,"description":"Ownership level: NONE, LIMITED, OBSERVER, OWNER or 0-3"},{"name":"uuid","type":"string","required":false,"description":"Full UUID of one document to update. Pass exactly one of uuid, uuids, selector"},{"name":"uuids","type":"array","required":false,"description":"Full UUIDs of the documents to update. Pass exactly one of uuid, uuids, selector"},{"name":"selector","type":"string","required":false,"description":"Actor selector: \"party\" (all character actors) or \"friendly-npcs\" (non-character actors with a FRIENDLY prototype token). Pass exactly one of uuid, uuids, selector"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `clear-ownership`

Clear document ownership

Removes the ownership entry for one user from one or more world documents. The user then reverts to the document default level. Omit targetUserId to remove every per-user entry. Address the documents with exactly one of uuid, uuids, or selector. To change the fallback level, use PUT /ownership with targetUserId "default". When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | no | Full UUID of one document to clear. Pass exactly one of uuid, uuids, selector |
| `uuids` | array | no | Full UUIDs of the documents to clear. Pass exactly one of uuid, uuids, selector |
| `selector` | string | no | Actor selector: "party" or "friendly-npcs". Pass exactly one of uuid, uuids, selector |
| `targetUserId` | string | no | User ID or name whose ownership entry is removed. Omit to remove every per-user entry. "default" is not a valid target |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="clear-ownership" parameters={[{"name":"uuid","type":"string","required":false,"description":"Full UUID of one document to clear. Pass exactly one of uuid, uuids, selector"},{"name":"uuids","type":"array","required":false,"description":"Full UUIDs of the documents to clear. Pass exactly one of uuid, uuids, selector"},{"name":"selector","type":"string","required":false,"description":"Actor selector: \"party\" or \"friendly-npcs\". Pass exactly one of uuid, uuids, selector"},{"name":"targetUserId","type":"string","required":false,"description":"User ID or name whose ownership entry is removed. Omit to remove every per-user entry. \"default\" is not a valid target"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Encounter

### `encounters`

Get all active encounters

Returns a list of all active encounters in the Foundry world.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="encounters" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `start-encounter`

Start a new encounter

Starts a new encounter in the Foundry world.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `tokens` | array | no | Array of token UUIDs to include in the encounter |
| `startWithSelected` | boolean | no | Whether to start with selected tokens |
| `startWithPlayers` | boolean | no | Whether to start with players |
| `rollNPC` | boolean | no | Whether to roll for NPCs |
| `rollAll` | boolean | no | Whether to roll for all tokens |
| `name` | string | no | The name of the encounter |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="start-encounter" parameters={[{"name":"tokens","type":"array","required":false,"description":"Array of token UUIDs to include in the encounter"},{"name":"startWithSelected","type":"boolean","required":false,"description":"Whether to start with selected tokens"},{"name":"startWithPlayers","type":"boolean","required":false,"description":"Whether to start with players"},{"name":"rollNPC","type":"boolean","required":false,"description":"Whether to roll for NPCs"},{"name":"rollAll","type":"boolean","required":false,"description":"Whether to roll for all tokens"},{"name":"name","type":"string","required":false,"description":"The name of the encounter"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `next-turn`

Advance to the next turn in the encounter

Moves the encounter to the next turn.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounter` | string | no | The ID of the encounter (optional, defaults to current encounter) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="next-turn" parameters={[{"name":"encounter","type":"string","required":false,"description":"The ID of the encounter (optional, defaults to current encounter)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `next-round`

Advance to the next round in the encounter

Moves the encounter to the next round.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounter` | string | no | The ID of the encounter (optional, defaults to current encounter) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="next-round" parameters={[{"name":"encounter","type":"string","required":false,"description":"The ID of the encounter (optional, defaults to current encounter)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `last-turn`

Go back to the last turn in the encounter

Moves the encounter back to the last turn.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounter` | string | no | The ID of the encounter (optional, defaults to current encounter) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="last-turn" parameters={[{"name":"encounter","type":"string","required":false,"description":"The ID of the encounter (optional, defaults to current encounter)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `last-round`

Go back to the last round in the encounter

Moves the encounter back to the last round.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounter` | string | no | The ID of the encounter (optional, defaults to current encounter) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="last-round" parameters={[{"name":"encounter","type":"string","required":false,"description":"The ID of the encounter (optional, defaults to current encounter)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `end-encounter`

End an encounter

Ends the current encounter in the Foundry world.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounter` | string | no | The ID of the encounter (optional, defaults to current encounter) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="end-encounter" parameters={[{"name":"encounter","type":"string","required":false,"description":"The ID of the encounter (optional, defaults to current encounter)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `add-to-encounter`

Add tokens to an encounter

Adds selected tokens or specified UUIDs to the current encounter. When rollInitiative is true and the roll fails, the tokens stay in the encounter and the response has rollError with the cause.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounter` | string | no | The ID of the encounter (optional, defaults to current encounter) |
| `selected` | boolean | no | Whether to get the selected entity |
| `uuids` | array | no | The UUIDs of the tokens to add |
| `rollInitiative` | boolean | no | Whether to roll initiative for the added tokens |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="add-to-encounter" parameters={[{"name":"encounter","type":"string","required":false,"description":"The ID of the encounter (optional, defaults to current encounter)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"uuids","type":"array","required":false,"description":"The UUIDs of the tokens to add"},{"name":"rollInitiative","type":"boolean","required":false,"description":"Whether to roll initiative for the added tokens"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `remove-from-encounter`

Remove tokens from an encounter

Removes selected tokens or specified UUIDs from the current encounter.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounter` | string | no | The ID of the encounter (optional, defaults to current encounter) |
| `selected` | boolean | no | Whether to get the selected entity |
| `uuids` | array | no | The UUIDs of the tokens to remove |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="remove-from-encounter" parameters={[{"name":"encounter","type":"string","required":false,"description":"The ID of the encounter (optional, defaults to current encounter)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"uuids","type":"array","required":false,"description":"The UUIDs of the tokens to remove"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `update-initiative`

Update the initiative of a combatant

Sets an explicit initiative value on a combatant via combatant.update(). When a claimed user handles the request, that user must be an owner of the actor of the combatant.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounterId` | string | **yes** | ID of the encounter |
| `combatantId` | string | **yes** | ID of the combatant |
| `initiative` | number | **yes** | The initiative value to set |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="update-initiative" parameters={[{"name":"encounterId","type":"string","required":true,"description":"ID of the encounter"},{"name":"combatantId","type":"string","required":true,"description":"ID of the combatant"},{"name":"initiative","type":"number","required":true,"description":"The initiative value to set"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `reroll-initiative`

Reroll the initiative of a combatant

Rerolls initiative for a single combatant (combat.rollInitiative([combatantId])). When a claimed user handles the request, that user must be an owner of the actor of the combatant.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `encounterId` | string | **yes** | ID of the encounter |
| `combatantId` | string | **yes** | ID of the combatant |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="reroll-initiative" parameters={[{"name":"encounterId","type":"string","required":true,"description":"ID of the encounter"},{"name":"combatantId","type":"string","required":true,"description":"ID of the combatant"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Roll

### `rolls`

Get recent rolls

Returns a list of up to 20 recent rolls from the Foundry world.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `limit` | number | no | Optional limit on the number of rolls to return (default is 20) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="rolls" parameters={[{"name":"limit","type":"number","required":false,"description":"Optional limit on the number of rolls to return (default is 20)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `last-roll`

Get the last roll

Returns the most recent roll from the Foundry world.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="last-roll" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `roll-request-status`

Get roll request status

Returns the unified interactive-card status of a roll request. The status holds a derived status (pending, answered, expired), progress counts, and one response entry for each character with the roll value. The connected GM client keeps the requests in memory, and holds only the most recent 100. Thus the status stays available for the lifetime of the session of that client. The module redacts gm-only roll values for a claimed non-GM caller. In each response entry, respondedBy and respondedById are the name and the ID of the user who answered. A GM can answer for a character, thus this user is not always an owner of that character.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `rollRequestId` | string | **yes** | ID returned by POST /rolls/request |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="roll-request-status" parameters={[{"name":"rollRequestId","type":"string","required":true,"description":"ID returned by POST /rolls/request"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `roll`

Make a roll

Executes a roll with the specified formula.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `formula` | string | **yes** | The roll formula to evaluate (e.g., "1d20 + 5") |
| `flavor` | string | no | Optional flavor text for the roll |
| `createChatMessage` | boolean | no | Whether to create a chat message for the roll |
| `speaker` | string | no | The speaker for the roll |
| `whisper` | array | no | Users to whisper the roll result to |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="roll" parameters={[{"name":"formula","type":"string","required":true,"description":"The roll formula to evaluate (e.g., \"1d20 + 5\")"},{"name":"flavor","type":"string","required":false,"description":"Optional flavor text for the roll"},{"name":"createChatMessage","type":"boolean","required":false,"description":"Whether to create a chat message for the roll"},{"name":"speaker","type":"string","required":false,"description":"The speaker for the roll"},{"name":"whisper","type":"array","required":false,"description":"Users to whisper the roll result to"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `roll-request-create`

Request rolls from players

Posts a chat message with one roll button for each character. Each player clicks the button of that player, then the roll runs in the Foundry context of that player. The relay correlates the results back to the request. Poll them with GET /rolls/request/:rollRequestId. The results also stream over the roll SSE subscription as ordinary rolls. visibility=gm-only keeps the buttons public, but it makes the rolls private GM rolls. The request expires after timeoutSeconds if targets are missing. When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `characters` | array | **yes** | Characters to request rolls from (actor uuids, ids, or names) |
| `formula` | string | **yes** | Roll formula, evaluated with each actor's roll data (e.g. 1d20+@abilities.dex.mod) |
| `label` | string | no | Label shown on the request message (defaults to Roll plus the formula) |
| `visibility` | string | no | Result visibility: public (default) or gm-only (players roll gmroll) |
| `timeoutSeconds` | number | no | Response window in seconds (default 300; 0 = never expire) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="roll-request-create" parameters={[{"name":"characters","type":"array","required":true,"description":"Characters to request rolls from (actor uuids, ids, or names)"},{"name":"formula","type":"string","required":true,"description":"Roll formula, evaluated with each actor's roll data (e.g. 1d20+@abilities.dex.mod)"},{"name":"label","type":"string","required":false,"description":"Label shown on the request message (defaults to Roll plus the formula)"},{"name":"visibility","type":"string","required":false,"description":"Result visibility: public (default) or gm-only (players roll gmroll)"},{"name":"timeoutSeconds","type":"number","required":false,"description":"Response window in seconds (default 300; 0 = never expire)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Chat

### `chat-messages`

Get chat messages

Returns chat messages from the Foundry world. Pagination and filters are optional.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `limit` | number | no | Maximum number of messages to return (default: 10) |
| `offset` | number | no | Number of messages to skip for pagination |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |
| `chatType` | number | no | Foundry chat message type (0=OOC, 1=IC, 2=Emote, 3=Whisper, 4=Roll). Named chatType to avoid collision with WS message type field. |
| `speaker` | string | no | Filter messages by speaker name or actor ID |

<WsMessageTester messageType="chat-messages" parameters={[{"name":"limit","type":"number","required":false,"description":"Maximum number of messages to return (default: 10)"},{"name":"offset","type":"number","required":false,"description":"Number of messages to skip for pagination"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"},{"name":"chatType","type":"number","required":false,"description":"Foundry chat message type (0=OOC, 1=IC, 2=Emote, 3=Whisper, 4=Roll). Named chatType to avoid collision with WS message type field."},{"name":"speaker","type":"string","required":false,"description":"Filter messages by speaker name or actor ID"}]} />

---

### `export-chat`

Export the chat log

Returns the full chat log in one call. GET /chat is paged, but this endpoint is not. A date range can bound the log. format=json returns serialized messages. format=text returns a plain-text session log. A GM-level call (no userId) includes whispers and blind rolls. A claimed user receives only the messages that user can see.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `format` | string | no | Export format: json (default) or text |
| `from` | string | no | Only include messages at/after this time (epoch ms or ISO date) |
| `to` | string | no | Only include messages at/before this time (epoch ms or ISO date) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="export-chat" parameters={[{"name":"format","type":"string","required":false,"description":"Export format: json (default) or text"},{"name":"from","type":"string","required":false,"description":"Only include messages at/after this time (epoch ms or ISO date)"},{"name":"to","type":"string","required":false,"description":"Only include messages at/before this time (epoch ms or ISO date)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `chat-send`

Send a chat message

Creates a new chat message in the Foundry world.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `content` | string | **yes** | The message content (supports HTML) |
| `whisper` | array | no | Array of user IDs to whisper the message to |
| `speaker` | string | no | Actor ID to use as the message speaker |
| `alias` | string | no | Display name alias for the speaker |
| `chatType` | number | no | Foundry chat message type (0=OOC, 1=IC, 2=Emote, 3=Whisper, 4=Roll). Named chatType to avoid collision with WS message type field. |
| `flavor` | string | no | Flavor text displayed above the message content |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="chat-send" parameters={[{"name":"content","type":"string","required":true,"description":"The message content (supports HTML)"},{"name":"whisper","type":"array","required":false,"description":"Array of user IDs to whisper the message to"},{"name":"speaker","type":"string","required":false,"description":"Actor ID to use as the message speaker"},{"name":"alias","type":"string","required":false,"description":"Display name alias for the speaker"},{"name":"chatType","type":"number","required":false,"description":"Foundry chat message type (0=OOC, 1=IC, 2=Emote, 3=Whisper, 4=Roll). Named chatType to avoid collision with WS message type field."},{"name":"flavor","type":"string","required":false,"description":"Flavor text displayed above the message content"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `chat-delete`

Delete a specific chat message

Deletes a chat message by its ID. Only the message author or a GM can delete messages.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `messageId` | string | **yes** | ID of the chat message to delete |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="chat-delete" parameters={[{"name":"messageId","type":"string","required":true,"description":"ID of the chat message to delete"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `chat-flush`

Clear all chat messages

Removes all chat message history. Only a GM can do this.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="chat-flush" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Effects

### `get-effects`

Get all active effects on an actor or token

Returns every ActiveEffect document on the specified actor or token, disabled effects included. Each effect has a disabled field.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the actor or token to query |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-effects" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the actor or token to query"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `get-status-effects`

List all available status effects

Returns all status effects that the game system defines in its configuration. Use it to find valid statusId values for the endpoints that add and remove effects.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-status-effects" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `add-effect`

Add an active effect to an actor or token

Adds a status condition (by statusId) or a custom ActiveEffect (via effectData) to the specified actor or token.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the actor or token to add the effect to |
| `statusId` | string | no | Standard status condition ID (e.g., "poisoned", "blinded", "prone") |
| `effectData` | object | no | Custom ActiveEffect data object (name, icon, duration, changes) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="add-effect" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the actor or token to add the effect to"},{"name":"statusId","type":"string","required":false,"description":"Standard status condition ID (e.g., \"poisoned\", \"blinded\", \"prone\")"},{"name":"effectData","type":"object","required":false,"description":"Custom ActiveEffect data object (name, icon, duration, changes)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `remove-effect`

Remove an active effect from an actor or token

Removes an effect by its document ID (effectId) or by status condition identifier (statusId).

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the actor or token to remove the effect from |
| `effectId` | string | no | The ActiveEffect document ID to remove |
| `statusId` | string | no | Standard status condition ID to remove (e.g., "poisoned") |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="remove-effect" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the actor or token to remove the effect from"},{"name":"effectId","type":"string","required":false,"description":"The ActiveEffect document ID to remove"},{"name":"statusId","type":"string","required":false,"description":"Standard status condition ID to remove (e.g., \"poisoned\")"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Scene

### `get-scene`

Get scene(s)

Returns one or more scenes by ID, name, active status, viewed status, or all scenes.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `sceneId` | string | no | ID of a specific scene to retrieve |
| `name` | string | no | Name of the scene to retrieve |
| `active` | boolean | no | Set to true to get the currently active scene |
| `viewed` | boolean | no | Set to true to get the currently viewed scene |
| `all` | boolean | no | Set to true to get all scenes |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-scene" parameters={[{"name":"sceneId","type":"string","required":false,"description":"ID of a specific scene to retrieve"},{"name":"name","type":"string","required":false,"description":"Name of the scene to retrieve"},{"name":"active","type":"boolean","required":false,"description":"Set to true to get the currently active scene"},{"name":"viewed","type":"boolean","required":false,"description":"Set to true to get the currently viewed scene"},{"name":"all","type":"boolean","required":false,"description":"Set to true to get all scenes"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `scene-raw-image`

Get the raw background image of a scene

Returns the background image file of the scene. The image does not show tokens, lights, or other canvas elements. The GM browser fetches the image. When it cannot, for example because the image host sends no CORS header, the response is JSON with sceneId, sceneName, src and a warning, and no image. Download src directly in that case.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `sceneId` | string | no | Scene ID (defaults to viewed/active scene) |
| `active` | boolean | no | If true, explicitly use the player-facing active scene instead of the viewed scene |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="scene-raw-image" parameters={[{"name":"sceneId","type":"string","required":false,"description":"Scene ID (defaults to viewed/active scene)"},{"name":"active","type":"boolean","required":false,"description":"If true, explicitly use the player-facing active scene instead of the viewed scene"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `create-scene`

Create a new scene

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `data` | object | **yes** | Scene data object (name, width, height, grid, etc.) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="create-scene" parameters={[{"name":"data","type":"object","required":true,"description":"Scene data object (name, width, height, grid, etc.)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `update-scene`

Update an existing scene

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `data` | object | **yes** | Object containing the scene fields to update |
| `sceneId` | string | no | ID of the scene to update |
| `name` | string | no | Name of the scene to update (alternative to sceneId) |
| `active` | boolean | no | Set to true to target the active scene |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="update-scene" parameters={[{"name":"data","type":"object","required":true,"description":"Object containing the scene fields to update"},{"name":"sceneId","type":"string","required":false,"description":"ID of the scene to update"},{"name":"name","type":"string","required":false,"description":"Name of the scene to update (alternative to sceneId)"},{"name":"active","type":"boolean","required":false,"description":"Set to true to target the active scene"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `delete-scene`

Delete a scene

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `sceneId` | string | no | ID of the scene to delete |
| `name` | string | no | Name of the scene to delete (alternative to sceneId) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="delete-scene" parameters={[{"name":"sceneId","type":"string","required":false,"description":"ID of the scene to delete"},{"name":"name","type":"string","required":false,"description":"Name of the scene to delete (alternative to sceneId)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `switch-scene`

Switch the active scene

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `sceneId` | string | no | ID of the scene to activate |
| `name` | string | no | Name of the scene to activate (alternative to sceneId) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="switch-scene" parameters={[{"name":"sceneId","type":"string","required":false,"description":"ID of the scene to activate"},{"name":"name","type":"string","required":false,"description":"Name of the scene to activate (alternative to sceneId)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Canvas

### `get-canvas-documents`

Get canvas embedded documents

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `documentType` | string | **yes** | Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions) |
| `sceneId` | string | no | Scene ID to query (defaults to the active scene) |
| `documentId` | string | no | Specific document ID to retrieve |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-canvas-documents" parameters={[{"name":"documentType","type":"string","required":true,"description":"Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions)"},{"name":"sceneId","type":"string","required":false,"description":"Scene ID to query (defaults to the active scene)"},{"name":"documentId","type":"string","required":false,"description":"Specific document ID to retrieve"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `measure-distance`

Measure the distance between two points or tokens

Calculates the distance between two positions on the canvas. The result obeys the grid type and the measurement rules. Give each point as coordinates, or as a token UUID or a token name.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `originX` | number | no | Origin x coordinate (optional if originUuid/originName provided) |
| `originY` | number | no | Origin y coordinate |
| `targetX` | number | no | Target x coordinate (optional if targetUuid/targetName provided) |
| `targetY` | number | no | Target y coordinate |
| `originUuid` | string | no | UUID of the origin token |
| `originName` | string | no | Name of the origin token |
| `targetUuid` | string | no | UUID of the target token |
| `targetName` | string | no | Name of the target token |
| `sceneId` | string | no | Scene ID (defaults to active scene) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="measure-distance" parameters={[{"name":"originX","type":"number","required":false,"description":"Origin x coordinate (optional if originUuid/originName provided)"},{"name":"originY","type":"number","required":false,"description":"Origin y coordinate"},{"name":"targetX","type":"number","required":false,"description":"Target x coordinate (optional if targetUuid/targetName provided)"},{"name":"targetY","type":"number","required":false,"description":"Target y coordinate"},{"name":"originUuid","type":"string","required":false,"description":"UUID of the origin token"},{"name":"originName","type":"string","required":false,"description":"Name of the origin token"},{"name":"targetUuid","type":"string","required":false,"description":"UUID of the target token"},{"name":"targetName","type":"string","required":false,"description":"Name of the target token"},{"name":"sceneId","type":"string","required":false,"description":"Scene ID (defaults to active scene)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `create-canvas-document`

Create canvas embedded document(s)

A Region behavior that runs code needs more than canvas:write. A behavior of the type executeScript needs the macro:write scope and the module setting "Allow Macro Creation/Editing". A behavior of the type executeMacro needs the macro:execute scope and the module setting "Allow Macro Execution".

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `documentType` | string | **yes** | Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions) |
| `data` | object | **yes** | Document data object or array of objects to create |
| `sceneId` | string | no | Scene ID to create in (defaults to the active scene) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="create-canvas-document" parameters={[{"name":"documentType","type":"string","required":true,"description":"Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions)"},{"name":"data","type":"object","required":true,"description":"Document data object or array of objects to create"},{"name":"sceneId","type":"string","required":false,"description":"Scene ID to create in (defaults to the active scene)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `update-canvas-document`

Update a canvas embedded document

A Region behavior that runs code needs more than canvas:write. A behavior of the type executeScript needs the macro:write scope and the module setting "Allow Macro Creation/Editing". A behavior of the type executeMacro needs the macro:execute scope and the module setting "Allow Macro Execution".

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `documentType` | string | **yes** | Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions) |
| `documentId` | string | **yes** | ID of the document to update |
| `data` | object | **yes** | Object containing the fields to update |
| `sceneId` | string | no | Scene ID containing the document (defaults to the active scene) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="update-canvas-document" parameters={[{"name":"documentType","type":"string","required":true,"description":"Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions)"},{"name":"documentId","type":"string","required":true,"description":"ID of the document to update"},{"name":"data","type":"object","required":true,"description":"Object containing the fields to update"},{"name":"sceneId","type":"string","required":false,"description":"Scene ID containing the document (defaults to the active scene)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `delete-canvas-document`

Delete a canvas embedded document

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `documentType` | string | **yes** | Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions) |
| `documentId` | string | **yes** | ID of the document to delete |
| `sceneId` | string | no | Scene ID containing the document (defaults to the active scene) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="delete-canvas-document" parameters={[{"name":"documentType","type":"string","required":true,"description":"Type of canvas document (tokens, tiles, drawings, lights, sounds, notes, templates, walls, regions)"},{"name":"documentId","type":"string","required":true,"description":"ID of the document to delete"},{"name":"sceneId","type":"string","required":false,"description":"Scene ID containing the document (defaults to the active scene)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `move-token`

Move a token to specific coordinates

Moves a token on the canvas to the specified x,y position. The token can also move through waypoints with animation. Identify the token by UUID or by name.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `x` | number | **yes** | Target x coordinate |
| `y` | number | **yes** | Target y coordinate |
| `uuid` | string | no | UUID of the token to move (optional if name provided) |
| `name` | string | no | Name of the token to move (optional if uuid provided) |
| `waypoints` | array | no | Array of waypoint objects with x and y coordinates to animate through before reaching final position |
| `animate` | boolean | no | Whether to animate the movement (default: true) |
| `sceneId` | string | no | Scene ID (defaults to active scene) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="move-token" parameters={[{"name":"x","type":"number","required":true,"description":"Target x coordinate"},{"name":"y","type":"number","required":true,"description":"Target y coordinate"},{"name":"uuid","type":"string","required":false,"description":"UUID of the token to move (optional if name provided)"},{"name":"name","type":"string","required":false,"description":"Name of the token to move (optional if uuid provided)"},{"name":"waypoints","type":"array","required":false,"description":"Array of waypoint objects with x and y coordinates to animate through before reaching final position"},{"name":"animate","type":"boolean","required":false,"description":"Whether to animate the movement (default: true)"},{"name":"sceneId","type":"string","required":false,"description":"Scene ID (defaults to active scene)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `set-door-state`

Set the door state of a wall

Sets the door state of a wall through wall.update(). The caller does not need to know the internal enum: open=1, closed=0, locked=2. When a claimed user handles the request, that user must be an owner of the scene.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `wallId` | string | **yes** | ID of the wall document |
| `state` | string | **yes** | Door state: open, closed, locked (or 1, 0, 2) |
| `sceneId` | string | no | Scene containing the wall (defaults to the active scene) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="set-door-state" parameters={[{"name":"wallId","type":"string","required":true,"description":"ID of the wall document"},{"name":"state","type":"string","required":true,"description":"Door state: open, closed, locked (or 1, 0, 2)"},{"name":"sceneId","type":"string","required":false,"description":"Scene containing the wall (defaults to the active scene)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `trigger-ping`

Trigger a map ping

Makes a Foundry canvas ping at the given scene coordinates on the scene that the canvas shows. A remote assistant can use it to point at the map. pull=true pans all connected users to the ping. A claimed user must be a GM to use pull. A ping with no pull has no permission check: each claimed user can send one.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `x` | number | **yes** | Scene X coordinate of the ping |
| `y` | number | **yes** | Scene Y coordinate of the ping |
| `sceneId` | string | no | Must match the currently viewed scene when provided (pings only render on the viewed scene) |
| `pull` | boolean | no | Pan all users to the ping location (GM only) |
| `pingColor` | string | no | Ping color as a hex string (e.g. #ff6400) |
| `pingStyle` | string | no | Ping style: pulse (default), alert, arrow, chevron |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="trigger-ping" parameters={[{"name":"x","type":"number","required":true,"description":"Scene X coordinate of the ping"},{"name":"y","type":"number","required":true,"description":"Scene Y coordinate of the ping"},{"name":"sceneId","type":"string","required":false,"description":"Must match the currently viewed scene when provided (pings only render on the viewed scene)"},{"name":"pull","type":"boolean","required":false,"description":"Pan all users to the ping location (GM only)"},{"name":"pingColor","type":"string","required":false,"description":"Ping color as a hex string (e.g. #ff6400)"},{"name":"pingStyle","type":"string","required":false,"description":"Ping style: pulse (default), alert, arrow, chevron"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `spawn-token`

Spawn token(s) from an actor

Creates one or more tokens on a scene from the prototype token of an actor. The endpoint puts them at x/y, next to nearUuid, or at the center of the scene. It can also put the new tokens into the active combat and roll their initiative. That option is addToCombat, and it needs the encounter:manage scope. This endpoint is GM level, thus a claimed user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor to spawn |
| `x` | number | no | Scene X coordinate for the first token |
| `y` | number | no | Scene Y coordinate for the first token |
| `count` | number | no | How many tokens to spawn (default 1) |
| `hidden` | boolean | no | Spawn hidden (GM-only visibility) |
| `sceneId` | string | no | Target scene (default the active scene) |
| `nearUuid` | string | no | Place adjacent to this existing token instead of x/y |
| `addToCombat` | boolean | no | Add the spawned tokens to combat (requires encounter:manage) |
| `rollInitiative` | boolean | no | Roll initiative for the added combatants |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="spawn-token" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor to spawn"},{"name":"x","type":"number","required":false,"description":"Scene X coordinate for the first token"},{"name":"y","type":"number","required":false,"description":"Scene Y coordinate for the first token"},{"name":"count","type":"number","required":false,"description":"How many tokens to spawn (default 1)"},{"name":"hidden","type":"boolean","required":false,"description":"Spawn hidden (GM-only visibility)"},{"name":"sceneId","type":"string","required":false,"description":"Target scene (default the active scene)"},{"name":"nearUuid","type":"string","required":false,"description":"Place adjacent to this existing token instead of x/y"},{"name":"addToCombat","type":"boolean","required":false,"description":"Add the spawned tokens to combat (requires encounter:manage)"},{"name":"rollInitiative","type":"boolean","required":false,"description":"Roll initiative for the added combatants"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `reset-fog`

Reset fog of war

Clears fog-of-war exploration. The default covers every user on the scene that the canvas shows. sceneId can target any scene, also one that the canvas does not show. users limits the reset to specific players. Both parameters delete the FogExploration records directly, and do not go through the live canvas. This endpoint is destructive, and it is GM-only when a claimed user handles the request. To edit one region instead of the full scene, refer to POST /fog/reveal and POST /fog/hide.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `sceneId` | string | no | Scene to reset (default: the currently viewed scene). Any scene may be targeted. |
| `users` | array | no | User IDs or names whose fog to clear (default: every user). 64 entries max, and the relay removes the duplicates |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="reset-fog" parameters={[{"name":"sceneId","type":"string","required":false,"description":"Scene to reset (default: the currently viewed scene). Any scene may be targeted."},{"name":"users","type":"array","required":false,"description":"User IDs or names whose fog to clear (default: every user). 64 entries max, and the relay removes the duplicates"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Targets

### `get-targets`

Get targeted tokens

Returns the tokens in the target list of the user (game.user.targets). For a user other than the connected GM, the list comes from the copy that the GM browser keeps. That copy is empty when the user views a different scene. The response then has sceneMismatch: true, and the list is not valid.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-targets" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `set-targets`

Set targeted tokens

Releases all current targets, then targets each of the given token UUIDs.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuids` | array | **yes** | Token UUIDs to target |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="set-targets" parameters={[{"name":"uuids","type":"array","required":true,"description":"Token UUIDs to target"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `clear-targets`

Clear targeted tokens

Removes every token from the target list of the user. For a user other than the connected GM, the count comes from the copy that the GM browser keeps. When that user views a different scene, the response has sceneMismatch: true, and the count is not valid.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="clear-targets" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Time

### `get-time`

Get the current world time and date

Returns the world time in seconds. It also returns the calendar date when a timekeeping provider supplies one. The endpoint uses the first provider that is available. The order starts with Seasons & Stars, then the Simple Calendar module (date components, season, and moon phases). Then it tries Calendaria, then the built-in calendar of Foundry v13+ (game.time.calendar). If no provider is available, the response gives bare world-time seconds. The response includes the source, a display string for a human reader, and structured components (year, month, day, weekday, hour, minute, season).

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-time" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `set-time`

Set the world time

Sets the world clock to an absolute time in seconds. When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `time` | number | **yes** | Absolute world time in seconds |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="set-time" parameters={[{"name":"time","type":"number","required":true,"description":"Absolute world time in seconds"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `set-time-date`

Set the calendar date

Sets the in-world clock to an absolute date. Month and day are 1-based to match the GET /time response. Omitted components keep their current value. When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `year` | number | no | Absolute year |
| `month` | number | no | Month of year (1-based) |
| `day` | number | no | Day of month (1-based) |
| `hour` | number | no | Hour of day |
| `minute` | number | no | Minute of hour |
| `second` | number | no | Second of minute |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="set-time-date" parameters={[{"name":"year","type":"number","required":false,"description":"Absolute year"},{"name":"month","type":"number","required":false,"description":"Month of year (1-based)"},{"name":"day","type":"number","required":false,"description":"Day of month (1-based)"},{"name":"hour","type":"number","required":false,"description":"Hour of day"},{"name":"minute","type":"number","required":false,"description":"Minute of hour"},{"name":"second","type":"number","required":false,"description":"Second of minute"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `advance-time`

Advance the world time

Advances the in-world clock by a duration. Give bare seconds, or give years, months, weeks, days, hours, minutes, and seconds together. The month lengths come from the active calendar. If a timekeeping module is installed, the clock change goes through that module. A negative value moves the clock back. When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `seconds` | number | no | Number of seconds to advance (negative to rewind) |
| `minutes` | number | no | Number of minutes to advance |
| `hours` | number | no | Number of hours to advance |
| `days` | number | no | Number of days to advance |
| `weeks` | number | no | Number of weeks to advance |
| `months` | number | no | Number of months to advance (calendar-aware month lengths) |
| `years` | number | no | Number of years to advance |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="advance-time" parameters={[{"name":"seconds","type":"number","required":false,"description":"Number of seconds to advance (negative to rewind)"},{"name":"minutes","type":"number","required":false,"description":"Number of minutes to advance"},{"name":"hours","type":"number","required":false,"description":"Number of hours to advance"},{"name":"days","type":"number","required":false,"description":"Number of days to advance"},{"name":"weeks","type":"number","required":false,"description":"Number of weeks to advance"},{"name":"months","type":"number","required":false,"description":"Number of months to advance (calendar-aware month lengths)"},{"name":"years","type":"number","required":false,"description":"Number of years to advance"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `advance-time-to`

Advance to the next time of day

Computes the timestamp of the next dawn, noon, dusk, or midnight, or of an explicit hour, then moves the clock to it. If Simple Calendar is installed, dawn and dusk use its season-aware sunrise and sunset. Set advance=false to compute the target timestamp but keep the clock where it is. This endpoint supports flows such as "long rest until dawn". When a claimed user handles the request, that user must be a GM, unless advance is false.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `target` | string | no | Time of day: dawn, noon, dusk, or midnight (default: dawn) |
| `hour` | number | no | Explicit target hour (overrides target) |
| `advance` | boolean | no | Set false to compute the target without advancing (default: true) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="advance-time-to" parameters={[{"name":"target","type":"string","required":false,"description":"Time of day: dawn, noon, dusk, or midnight (default: dawn)"},{"name":"hour","type":"number","required":false,"description":"Explicit target hour (overrides target)"},{"name":"advance","type":"boolean","required":false,"description":"Set false to compute the target without advancing (default: true)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Playlist

### `get-playlists`

Get all playlists

Returns all playlists in the world with their sounds. Each playlist includes its play state, its mode, and its volume.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-playlists" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `playlist-play`

Play a playlist or specific sound

Plays a full playlist, or one sound in it. Identify the playlist by ID or by name. To play one track only, also give the sound ID or the sound name.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `playlistId` | string | no | ID of the playlist (optional if playlistName provided) |
| `playlistName` | string | no | Name of the playlist (optional if playlistId provided) |
| `soundId` | string | no | ID of a specific sound to play within the playlist |
| `soundName` | string | no | Name of a specific sound to play (optional if soundId provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="playlist-play" parameters={[{"name":"playlistId","type":"string","required":false,"description":"ID of the playlist (optional if playlistName provided)"},{"name":"playlistName","type":"string","required":false,"description":"Name of the playlist (optional if playlistId provided)"},{"name":"soundId","type":"string","required":false,"description":"ID of a specific sound to play within the playlist"},{"name":"soundName","type":"string","required":false,"description":"Name of a specific sound to play (optional if soundId provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `playlist-stop`

Stop a playlist

Stops the specified playlist.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `playlistId` | string | no | ID of the playlist (optional if playlistName provided) |
| `playlistName` | string | no | Name of the playlist (optional if playlistId provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="playlist-stop" parameters={[{"name":"playlistId","type":"string","required":false,"description":"ID of the playlist (optional if playlistName provided)"},{"name":"playlistName","type":"string","required":false,"description":"Name of the playlist (optional if playlistId provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `playlist-next`

Skip to next track in a playlist

Moves to the next sound in the specified playlist.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `playlistId` | string | no | ID of the playlist (optional if playlistName provided) |
| `playlistName` | string | no | Name of the playlist (optional if playlistId provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="playlist-next" parameters={[{"name":"playlistId","type":"string","required":false,"description":"ID of the playlist (optional if playlistName provided)"},{"name":"playlistName","type":"string","required":false,"description":"Name of the playlist (optional if playlistId provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `playlist-volume`

Set volume for a playlist or specific sound

Sets the volume of a full playlist, or of one sound in it. Give the volume as a float from 0 (silent) to 1 (full volume).

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `volume` | number | **yes** | Volume level from 0.0 (silent) to 1.0 (full volume) |
| `playlistId` | string | no | ID of the playlist (optional if playlistName provided) |
| `playlistName` | string | no | Name of the playlist (optional if playlistId provided) |
| `soundId` | string | no | ID of a specific sound to adjust volume for |
| `soundName` | string | no | Name of a specific sound to adjust volume for (optional if soundId provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="playlist-volume" parameters={[{"name":"volume","type":"number","required":true,"description":"Volume level from 0.0 (silent) to 1.0 (full volume)"},{"name":"playlistId","type":"string","required":false,"description":"ID of the playlist (optional if playlistName provided)"},{"name":"playlistName","type":"string","required":false,"description":"Name of the playlist (optional if playlistId provided)"},{"name":"soundId","type":"string","required":false,"description":"ID of a specific sound to adjust volume for"},{"name":"soundName","type":"string","required":false,"description":"Name of a specific sound to adjust volume for (optional if soundId provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `play-sound`

Play a one-shot sound effect

Plays an audio file one time by its path. Use this endpoint for sound effects, ambient sounds, or any audio that is not part of a playlist.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `src` | string | **yes** | Path to the audio file (e.g., "sounds/effect.mp3") |
| `volume` | number | no | Volume from 0.0 to 1.0 (default: 0.5) |
| `loop` | boolean | no | Whether to loop the sound (default: false) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="play-sound" parameters={[{"name":"src","type":"string","required":true,"description":"Path to the audio file (e.g., \"sounds/effect.mp3\")"},{"name":"volume","type":"number","required":false,"description":"Volume from 0.0 to 1.0 (default: 0.5)"},{"name":"loop","type":"boolean","required":false,"description":"Whether to loop the sound (default: false)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `stop-sound`

Stop a playing sound

Stops one active sound, found by its source path. If you omit src, this endpoint stops all active sounds.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `src` | string | no | Path to the audio file to stop (omit to stop all sounds) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="stop-sound" parameters={[{"name":"src","type":"string","required":false,"description":"Path to the audio file to stop (omit to stop all sounds)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Players

### `player-prompt-create`

Prompt players for a choice or free-text answer

Posts a chat card that asks the targeted players a question. The card shows option buttons (up to 6), or a free-text input when you omit options. The card is public by default. visibility=gm-only whispers it to the targets and to every GM. The connected GM client collects the answers and serves them at GET /players/prompt/:promptId. Each answer also emits a prompt-response hook over the /hooks/subscribe SSE stream. The prompt expires after timeoutSeconds if targets are missing. This endpoint is GM level, thus a claimed user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `users` | array | **yes** | Target players (user ids or names) |
| `question` | string | **yes** | The question to ask |
| `options` | array | no | Up to 6 choice buttons; omit for a free-text prompt |
| `timeoutSeconds` | number | no | Response window in seconds (default 300; 0 = never expire) |
| `visibility` | string | no | public (default; the card and answers are visible to the table) or gm-only (whispered to the targets plus GMs) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="player-prompt-create" parameters={[{"name":"users","type":"array","required":true,"description":"Target players (user ids or names)"},{"name":"question","type":"string","required":true,"description":"The question to ask"},{"name":"options","type":"array","required":false,"description":"Up to 6 choice buttons; omit for a free-text prompt"},{"name":"timeoutSeconds","type":"number","required":false,"description":"Response window in seconds (default 300; 0 = never expire)"},{"name":"visibility","type":"string","required":false,"description":"public (default; the card and answers are visible to the table) or gm-only (whispered to the targets plus GMs)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `player-prompt-status`

Get player prompt status

Returns the unified interactive-card status of a prompt. The status holds a derived status (pending, answered, expired), progress counts, and one response entry for each targeted user with the answer of that user. The connected GM client keeps the prompts in memory. The module redacts gm-only answers for a claimed non-GM caller. In each response entry, respondedBy and respondedById are the name and the ID of the user who answered. A GM can answer for a target, thus this user is not always the target.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `promptId` | string | **yes** | ID returned by POST /players/prompt |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="player-prompt-status" parameters={[{"name":"promptId","type":"string","required":true,"description":"ID returned by POST /players/prompt"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `show-image`

Show an image or handout to players

Shows an image on the screens of the players. You can target specific users on every supported Foundry version. The module sends the share over its own socket channel, and does not use the core share flow, because the core flow obeys a user list on v13+ only. This endpoint is GM level, thus a claimed user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `src` | string | **yes** | Foundry-served path or URL of the image |
| `title` | string | no | Caption shown above the image |
| `users` | array | no | Target users (ids or names); omit to show all (v13+ only) |
| `popout` | boolean | no | Also render the popout on the GM's own screen (default true) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="show-image" parameters={[{"name":"src","type":"string","required":true,"description":"Foundry-served path or URL of the image"},{"name":"title","type":"string","required":false,"description":"Caption shown above the image"},{"name":"users","type":"array","required":false,"description":"Target users (ids or names); omit to show all (v13+ only)"},{"name":"popout","type":"boolean","required":false,"description":"Also render the popout on the GM's own screen (default true)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Macro

### `macros`

Get all macros

Returns a list of all macros in the Foundry world.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="macros" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `macro-execute`

Execute a macro by UUID

Executes a specific macro in the Foundry world by its UUID.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuid` | string | **yes** | UUID of the macro to execute |
| `args` | object | no | Optional arguments to pass to the macro execution |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="macro-execute" parameters={[{"name":"uuid","type":"string","required":true,"description":"UUID of the macro to execute"},{"name":"args","type":"object","required":false,"description":"Optional arguments to pass to the macro execution"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Utility

### `selected`

Get selected token(s)

Returns the selected tokens in the Foundry VTT client.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="selected" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `players`

Get players/users

Returns a list of all users in the Foundry VTT world. Use it to find valid userId values for permission-scoped API calls.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="players" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `select`

Select token(s)

Selects one or more tokens in the Foundry VTT client.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `uuids` | array | no | Array of UUIDs to select |
| `name` | string | no | Name of the token(s) to select |
| `data` | object | no | Data to match for selection (e.g., "data.attributes.hp.value": 20) |
| `overwrite` | boolean | no | Whether to overwrite existing selection |
| `all` | boolean | no | Whether to select all tokens on the canvas |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="select" parameters={[{"name":"uuids","type":"array","required":false,"description":"Array of UUIDs to select"},{"name":"name","type":"string","required":false,"description":"Name of the token(s) to select"},{"name":"data","type":"object","required":false,"description":"Data to match for selection (e.g., \"data.attributes.hp.value\": 20)"},{"name":"overwrite","type":"boolean","required":false,"description":"Whether to overwrite existing selection"},{"name":"all","type":"boolean","required":false,"description":"Whether to select all tokens on the canvas"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `world-info`

Get full world information

Returns a single object with world name, game system, Foundry version, all modules (with active status), all users (with online status), and the active scene. An API client can use it to discover the world state.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="world-info" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `environment-export`

Export the full environment

Returns the Foundry, system, and module versions with their manifests and compatibility ranges. It also returns the core and system versions of the world, every persisted world setting, the client settings of the caller, and the user list with roles. This endpoint is GM-only. It needs the `environment:export` scope, which is not a default scope. The module replaces a setting value that looks like a secret with [redacted], and the warnings list names each such value. This is a best effort: the module knows common key names and value forms only. Thus a secret that a third-party module stores can stay in the export. On Foundry v13 and later, settings.user has the user-scope settings, one object for each user ID. It is absent when the world stores none.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="environment-export" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `pause-game`

Pause the game

Pauses the game for all connected players (game.togglePause(true, true)). When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="pause-game" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `resume-game`

Resume the game

Resumes the game for all connected players (game.togglePause(false, true)). When a claimed user handles the request, that user must be a GM.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="resume-game" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `execute-js`

Execute JavaScript

Executes a JavaScript script in the Foundry VTT client.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `script` | string | no | JavaScript script to execute |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="execute-js" parameters={[{"name":"script","type":"string","required":false,"description":"JavaScript script to execute"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## FileSystem

### `file-system`

Get file system structure

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `path` | string | no | The path to retrieve (relative to source) |
| `source` | string | no | The source directory to use (data, systems, modules, etc.) |
| `recursive` | boolean | no | Whether to recursively list all subdirectories |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="file-system" parameters={[{"name":"path","type":"string","required":false,"description":"The path to retrieve (relative to source)"},{"name":"source","type":"string","required":false,"description":"The source directory to use (data, systems, modules, etc.)"},{"name":"recursive","type":"boolean","required":false,"description":"Whether to recursively list all subdirectories"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `download-file`

Download a file from the Foundry file system

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `path` | string | no | The full path to the file to download |
| `source` | string | no | The source directory to use (data, systems, modules, etc.) |
| `format` | string | no | The format to return the file in (binary, base64) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="download-file" parameters={[{"name":"path","type":"string","required":false,"description":"The full path to the file to download"},{"name":"source","type":"string","required":false,"description":"The source directory to use (data, systems, modules, etc.)"},{"name":"format","type":"string","required":false,"description":"The format to return the file in (binary, base64)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## User

### `get-users`

List all Foundry users

Retrieves a list of all users configured in the Foundry VTT world, including their roles and online status. This is a GM-only operation.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-users" parameters={[{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `get-user`

Get a single Foundry user

Retrieves a single user by their ID or name. This is a GM-only operation.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | string | no | ID of the user to retrieve |
| `name` | string | no | Name of the user to retrieve (alternative to id) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-user" parameters={[{"name":"id","type":"string","required":false,"description":"ID of the user to retrieve"},{"name":"name","type":"string","required":false,"description":"Name of the user to retrieve (alternative to id)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `create-user`

Create a new Foundry user

Creates a new user in the Foundry VTT world with the specified name, role, and optional password. This is a GM-only operation.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `name` | string | **yes** | Username for the new user |
| `role` | number | no | User role: 0=None, 1=Player, 2=Trusted, 3=Assistant, 4=GM (default: 1) |
| `password` | string | no | Password for the new user |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="create-user" parameters={[{"name":"name","type":"string","required":true,"description":"Username for the new user"},{"name":"role","type":"number","required":false,"description":"User role: 0=None, 1=Player, 2=Trusted, 3=Assistant, 4=GM (default: 1)"},{"name":"password","type":"string","required":false,"description":"Password for the new user"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `update-user`

Update an existing Foundry user

Updates fields on an existing user. Identify the user by id or name, then pass the fields to update in the data object. Cannot demote the last GM user. This is a GM-only operation.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `data` | object | **yes** | Object containing user fields to update (name, role, password, color, avatar, character) |
| `id` | string | no | ID of the user to update |
| `name` | string | no | Name of the user to update (alternative to id) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="update-user" parameters={[{"name":"data","type":"object","required":true,"description":"Object containing user fields to update (name, role, password, color, avatar, character)"},{"name":"id","type":"string","required":false,"description":"ID of the user to update"},{"name":"name","type":"string","required":false,"description":"Name of the user to update (alternative to id)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `delete-user`

Delete a Foundry user

Permanently deletes a user from the Foundry VTT world. Cannot delete yourself or the last GM user. This is a GM-only operation.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | string | no | ID of the user to delete |
| `name` | string | no | Name of the user to delete (alternative to id) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="delete-user" parameters={[{"name":"id","type":"string","required":false,"description":"ID of the user to delete"},{"name":"name","type":"string","required":false,"description":"Name of the user to delete (alternative to id)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Dnd5e

### `get-actor-details`

Get detailed information for a specific D&D 5e actor

Returns full details about an actor: stats, inventory, spells, features, and other character information. The details array selects what comes back.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `details` | array | **yes** | Array of detail types to retrieve. The values are `resources`, `spells`, `items`, `features`, `stats`, `abilities`, `skills`, `details` and `conditions`. Example: ["stats", "spells"] |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-actor-details" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"details","type":"array","required":true,"description":"Array of detail types to retrieve. The values are `resources`, `spells`, `items`, `features`, `stats`, `abilities`, `skills`, `details` and `conditions`. Example: [\"stats\", \"spells\"]"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `modify-item-charges`

Modify the charges for a specific item owned by an actor

Increases or decreases the charges of an item in the inventory of an actor. Use it for a consumable item such as a potion, a scroll, or a charged magic item.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `amount` | number | **yes** | The amount to modify charges by (positive or negative) |
| `itemUuid` | string | no | The UUID of the specific item (optional if itemName provided) |
| `itemName` | string | no | The name of the item if UUID not provided (optional if itemUuid provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="modify-item-charges" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"amount","type":"number","required":true,"description":"The amount to modify charges by (positive or negative)"},{"name":"itemUuid","type":"string","required":false,"description":"The UUID of the specific item (optional if itemName provided)"},{"name":"itemName","type":"string","required":false,"description":"The name of the item if UUID not provided (optional if itemUuid provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `short-rest`

Take a short rest for an actor

Starts the D&D 5e short rest workflow. The workflow covers hit dice recovery, class feature resets, and HP recovery.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | no | UUID of the actor (optional if selected is true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `autoHD` | boolean | no | Automatically spend hit dice during short rest |
| `autoHDThreshold` | number | no | HP threshold below which to auto-spend hit dice (0-1 as fraction of max HP) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="short-rest" parameters={[{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if selected is true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"autoHD","type":"boolean","required":false,"description":"Automatically spend hit dice during short rest"},{"name":"autoHDThreshold","type":"number","required":false,"description":"HP threshold below which to auto-spend hit dice (0-1 as fraction of max HP)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `long-rest`

Take a long rest for an actor

Starts the D&D 5e long rest workflow. The workflow covers full HP recovery, spell slot restoration, hit dice recovery, and feature resets.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | no | UUID of the actor (optional if selected is true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `newDay` | boolean | no | Whether the long rest marks a new day (default: true) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="long-rest" parameters={[{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if selected is true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"newDay","type":"boolean","required":false,"description":"Whether the long rest marks a new day (default: true)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `skill-check`

Roll a skill check for an actor

Rolls a D&D 5e skill check with all the modifiers that apply: proficiency, expertise, Jack of All Trades, and conditional bonuses.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `skill` | string | **yes** | Skill abbreviation (e.g., "acr", "ath", "ste", "prc") |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |
| `advantage` | boolean | no | Roll with advantage |
| `disadvantage` | boolean | no | Roll with disadvantage |
| `bonus` | string | no | Extra bonus formula to add (e.g., "1d4", "+2") |
| `createChatMessage` | boolean | no | Whether to post the roll to chat (default: true) |

<WsMessageTester messageType="skill-check" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"skill","type":"string","required":true,"description":"Skill abbreviation (e.g., \"acr\", \"ath\", \"ste\", \"prc\")"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"},{"name":"advantage","type":"boolean","required":false,"description":"Roll with advantage"},{"name":"disadvantage","type":"boolean","required":false,"description":"Roll with disadvantage"},{"name":"bonus","type":"string","required":false,"description":"Extra bonus formula to add (e.g., \"1d4\", \"+2\")"},{"name":"createChatMessage","type":"boolean","required":false,"description":"Whether to post the roll to chat (default: true)"}]} />

---

### `ability-save`

Roll an ability saving throw for an actor

Rolls a D&D 5e ability saving throw with all the modifiers that apply.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `ability` | string | **yes** | Ability abbreviation (e.g., "str", "dex", "con", "int", "wis", "cha") |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |
| `advantage` | boolean | no | Roll with advantage |
| `disadvantage` | boolean | no | Roll with disadvantage |
| `bonus` | string | no | Extra bonus formula to add (e.g., "1d4", "+2") |
| `createChatMessage` | boolean | no | Whether to post the roll to chat (default: true) |

<WsMessageTester messageType="ability-save" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"ability","type":"string","required":true,"description":"Ability abbreviation (e.g., \"str\", \"dex\", \"con\", \"int\", \"wis\", \"cha\")"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"},{"name":"advantage","type":"boolean","required":false,"description":"Roll with advantage"},{"name":"disadvantage","type":"boolean","required":false,"description":"Roll with disadvantage"},{"name":"bonus","type":"string","required":false,"description":"Extra bonus formula to add (e.g., \"1d4\", \"+2\")"},{"name":"createChatMessage","type":"boolean","required":false,"description":"Whether to post the roll to chat (default: true)"}]} />

---

### `ability-check`

Roll an ability check for an actor

Rolls a D&D 5e ability check with all the modifiers that apply. This is a raw ability test, not a skill check.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `ability` | string | **yes** | Ability abbreviation (e.g., "str", "dex", "con", "int", "wis", "cha") |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |
| `advantage` | boolean | no | Roll with advantage |
| `disadvantage` | boolean | no | Roll with disadvantage |
| `bonus` | string | no | Extra bonus formula to add (e.g., "1d4", "+2") |
| `createChatMessage` | boolean | no | Whether to post the roll to chat (default: true) |

<WsMessageTester messageType="ability-check" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"ability","type":"string","required":true,"description":"Ability abbreviation (e.g., \"str\", \"dex\", \"con\", \"int\", \"wis\", \"cha\")"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"},{"name":"advantage","type":"boolean","required":false,"description":"Roll with advantage"},{"name":"disadvantage","type":"boolean","required":false,"description":"Roll with disadvantage"},{"name":"bonus","type":"string","required":false,"description":"Extra bonus formula to add (e.g., \"1d4\", \"+2\")"},{"name":"createChatMessage","type":"boolean","required":false,"description":"Whether to post the roll to chat (default: true)"}]} />

---

### `death-save`

Roll a death saving throw for an actor

Rolls a D&D 5e death saving throw. It applies the DC 10 CON save, counts the three successes and failures, heals on a natural 20, and gives a double failure on a natural 1.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `advantage` | boolean | no | Roll with advantage |
| `createChatMessage` | boolean | no | Whether to post the roll to chat (default: true) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="death-save" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"advantage","type":"boolean","required":false,"description":"Roll with advantage"},{"name":"createChatMessage","type":"boolean","required":false,"description":"Whether to post the roll to chat (default: true)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `modify-experience`

Modify the experience points for a specific actor

Adds or removes experience points from an actor.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `amount` | number | **yes** | The amount of experience to add (can be negative) |
| `actorUuid` | string | no | UUID of the actor (optional if selected is true) |
| `selected` | boolean | no | Whether to get the selected entity |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="modify-experience" parameters={[{"name":"amount","type":"number","required":true,"description":"The amount of experience to add (can be negative)"},{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if selected is true)"},{"name":"selected","type":"boolean","required":false,"description":"Whether to get the selected entity"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `get-concentration`

Check whether an actor holds concentration on a spell

Returns whether a concentration effect is active on the actor. If one is active, it also returns the spell that holds the concentration.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | no | UUID of the actor (optional if selected is true) |
| `actorName` | string | no | Name of the actor (optional if actorUuid provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="get-concentration" parameters={[{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if selected is true)"},{"name":"actorName","type":"string","required":false,"description":"Name of the actor (optional if actorUuid provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `break-concentration`

Break the concentration of an actor

Removes the concentration effect from the actor. This ends every spell that needs concentration.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | no | UUID of the actor (optional if selected is true) |
| `actorName` | string | no | Name of the actor (optional if actorUuid provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="break-concentration" parameters={[{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if selected is true)"},{"name":"actorName","type":"string","required":false,"description":"Name of the actor (optional if actorUuid provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `concentration-save`

Roll a concentration saving throw

Rolls a Constitution saving throw to keep concentration after damage. The DC is max(10, floor(damage/2)). The endpoint returns the roll result and tells whether the actor kept the concentration or lost it.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `damage` | number | **yes** | Amount of damage taken (used to calculate DC = max(10, floor(damage/2))) |
| `actorUuid` | string | no | UUID of the actor (optional if selected is true) |
| `actorName` | string | no | Name of the actor (optional if actorUuid provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |
| `advantage` | boolean | no | Roll with advantage |
| `disadvantage` | boolean | no | Roll with disadvantage |
| `bonus` | string | no | Extra bonus formula to add (e.g., "1d4", "+2") |
| `createChatMessage` | boolean | no | Whether to post the roll to chat (default: true) |

<WsMessageTester messageType="concentration-save" parameters={[{"name":"damage","type":"number","required":true,"description":"Amount of damage taken (used to calculate DC = max(10, floor(damage/2)))"},{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if selected is true)"},{"name":"actorName","type":"string","required":false,"description":"Name of the actor (optional if actorUuid provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"},{"name":"advantage","type":"boolean","required":false,"description":"Roll with advantage"},{"name":"disadvantage","type":"boolean","required":false,"description":"Roll with disadvantage"},{"name":"bonus","type":"string","required":false,"description":"Extra bonus formula to add (e.g., \"1d4\", \"+2\")"},{"name":"createChatMessage","type":"boolean","required":false,"description":"Whether to post the roll to chat (default: true)"}]} />

---

### `equip-item`

Equip or unequip an item

Changes the equipped status of an item in the inventory of an actor.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `equipped` | boolean | **yes** | Whether the item should be equipped (true) or unequipped (false) |
| `actorUuid` | string | no | UUID of the actor (optional if selected is true) |
| `actorName` | string | no | Name of the actor (optional if actorUuid provided) |
| `itemUuid` | string | no | UUID of the item (optional if itemName provided) |
| `itemName` | string | no | Name of the item (optional if itemUuid provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="equip-item" parameters={[{"name":"equipped","type":"boolean","required":true,"description":"Whether the item should be equipped (true) or unequipped (false)"},{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if selected is true)"},{"name":"actorName","type":"string","required":false,"description":"Name of the actor (optional if actorUuid provided)"},{"name":"itemUuid","type":"string","required":false,"description":"UUID of the item (optional if itemName provided)"},{"name":"itemName","type":"string","required":false,"description":"Name of the item (optional if itemUuid provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `attune-item`

Attune or unattune an item

Changes the attunement status of a magic item in the inventory of an actor.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `attuned` | boolean | **yes** | Whether the item should be attuned (true) or unattuned (false) |
| `actorUuid` | string | no | UUID of the actor (optional if selected is true) |
| `actorName` | string | no | Name of the actor (optional if actorUuid provided) |
| `itemUuid` | string | no | UUID of the item (optional if itemName provided) |
| `itemName` | string | no | Name of the item (optional if itemUuid provided) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="attune-item" parameters={[{"name":"attuned","type":"boolean","required":true,"description":"Whether the item should be attuned (true) or unattuned (false)"},{"name":"actorUuid","type":"string","required":false,"description":"UUID of the actor (optional if selected is true)"},{"name":"actorName","type":"string","required":false,"description":"Name of the actor (optional if actorUuid provided)"},{"name":"itemUuid","type":"string","required":false,"description":"UUID of the item (optional if itemName provided)"},{"name":"itemName","type":"string","required":false,"description":"Name of the item (optional if itemUuid provided)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `transfer-currency`

Transfer currency between actors

Moves currency from one actor to another. The endpoint makes sure that the source actor has enough funds before the transfer.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `currency` | object | **yes** | Currency amounts to transfer, e.g. pp, gp, ep, sp, cp denomination keys with numeric values |
| `sourceActorUuid` | string | no | UUID of the source actor (optional if sourceActorName provided) |
| `sourceActorName` | string | no | Name of the source actor |
| `targetActorUuid` | string | no | UUID of the target actor (optional if targetActorName provided) |
| `targetActorName` | string | no | Name of the target actor |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="transfer-currency" parameters={[{"name":"currency","type":"object","required":true,"description":"Currency amounts to transfer, e.g. pp, gp, ep, sp, cp denomination keys with numeric values"},{"name":"sourceActorUuid","type":"string","required":false,"description":"UUID of the source actor (optional if sourceActorName provided)"},{"name":"sourceActorName","type":"string","required":false,"description":"Name of the source actor"},{"name":"targetActorUuid","type":"string","required":false,"description":"UUID of the target actor (optional if targetActorName provided)"},{"name":"targetActorName","type":"string","required":false,"description":"Name of the target actor"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `modify-currency`

Modify currency balance for a single actor (delta-based, not a transfer between actors)

Adds currency to the wallet of an actor, or removes it. Use a negative amount to remove currency.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `currency` | string | **yes** | Currency denomination to modify (pp, gp, ep, sp, cp) |
| `amount` | number | **yes** | Amount to add (positive) or remove (negative) |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="modify-currency" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"currency","type":"string","required":true,"description":"Currency denomination to modify (pp, gp, ep, sp, cp)"},{"name":"amount","type":"number","required":true,"description":"Amount to add (positive) or remove (negative)"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `prepare-spell`

Prepare or unprepare a spell for an actor

Toggles the prepared state of a spell. This applies only to a spellcaster class that prepares spells.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `spellName` | string | **yes** | Name of the spell to prepare or unprepare |
| `prepared` | boolean | **yes** | True to prepare the spell, false to unprepare it |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="prepare-spell" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"spellName","type":"string","required":true,"description":"Name of the spell to prepare or unprepare"},{"name":"prepared","type":"boolean","required":true,"description":"True to prepare the spell, false to unprepare it"},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `use-ability`

Use an ability

Activates a specific ability for an actor, optionally targeting another entity

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `abilityUuid` | string | no | The UUID of the specific ability (optional if abilityName provided) |
| `abilityName` | string | no | The name of the ability if UUID not provided (optional if abilityUuid provided) |
| `targetUuid` | string | no | The UUID of the target for the ability (optional) |
| `targetName` | string | no | The name of the target if UUID not provided (optional) |
| `advantage` | boolean | no | Roll the ability's d20 (attack or check) with advantage |
| `disadvantage` | boolean | no | Roll the ability's d20 (attack or check) with disadvantage |
| `bonus` | string | no | Extra bonus formula added to the ability's d20 roll (e.g., "1d4", "+2") |
| `placeTemplate` | object | no | Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: \{"x": 1500, "y": 900, "direction": 270\}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document. |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="use-ability" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"abilityUuid","type":"string","required":false,"description":"The UUID of the specific ability (optional if abilityName provided)"},{"name":"abilityName","type":"string","required":false,"description":"The name of the ability if UUID not provided (optional if abilityUuid provided)"},{"name":"targetUuid","type":"string","required":false,"description":"The UUID of the target for the ability (optional)"},{"name":"targetName","type":"string","required":false,"description":"The name of the target if UUID not provided (optional)"},{"name":"advantage","type":"boolean","required":false,"description":"Roll the ability's d20 (attack or check) with advantage"},{"name":"disadvantage","type":"boolean","required":false,"description":"Roll the ability's d20 (attack or check) with disadvantage"},{"name":"bonus","type":"string","required":false,"description":"Extra bonus formula added to the ability's d20 roll (e.g., \"1d4\", \"+2\")"},{"name":"placeTemplate","type":"object","required":false,"description":"Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: {\"x\": 1500, \"y\": 900, \"direction\": 270}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document."},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `use-feature`

Use a feature

Activates a specific feature for an actor, optionally targeting another entity

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `abilityUuid` | string | no | The UUID of the specific ability (optional if abilityName provided) |
| `abilityName` | string | no | The name of the ability if UUID not provided (optional if abilityUuid provided) |
| `targetUuid` | string | no | The UUID of the target for the ability (optional) |
| `targetName` | string | no | The name of the target if UUID not provided (optional) |
| `advantage` | boolean | no | Roll the ability's d20 (attack or check) with advantage |
| `disadvantage` | boolean | no | Roll the ability's d20 (attack or check) with disadvantage |
| `bonus` | string | no | Extra bonus formula added to the ability's d20 roll (e.g., "1d4", "+2") |
| `placeTemplate` | object | no | Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: \{"x": 1500, "y": 900, "direction": 270\}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document. |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="use-feature" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"abilityUuid","type":"string","required":false,"description":"The UUID of the specific ability (optional if abilityName provided)"},{"name":"abilityName","type":"string","required":false,"description":"The name of the ability if UUID not provided (optional if abilityUuid provided)"},{"name":"targetUuid","type":"string","required":false,"description":"The UUID of the target for the ability (optional)"},{"name":"targetName","type":"string","required":false,"description":"The name of the target if UUID not provided (optional)"},{"name":"advantage","type":"boolean","required":false,"description":"Roll the ability's d20 (attack or check) with advantage"},{"name":"disadvantage","type":"boolean","required":false,"description":"Roll the ability's d20 (attack or check) with disadvantage"},{"name":"bonus","type":"string","required":false,"description":"Extra bonus formula added to the ability's d20 roll (e.g., \"1d4\", \"+2\")"},{"name":"placeTemplate","type":"object","required":false,"description":"Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: {\"x\": 1500, \"y\": 900, \"direction\": 270}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document."},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `use-spell`

Use a spell

Casts a specific spell for an actor, optionally targeting another entity

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `abilityUuid` | string | no | The UUID of the specific ability (optional if abilityName provided) |
| `abilityName` | string | no | The name of the ability if UUID not provided (optional if abilityUuid provided) |
| `targetUuid` | string | no | The UUID of the target for the ability (optional) |
| `targetName` | string | no | The name of the target if UUID not provided (optional) |
| `advantage` | boolean | no | Roll the ability's d20 (attack or check) with advantage |
| `disadvantage` | boolean | no | Roll the ability's d20 (attack or check) with disadvantage |
| `bonus` | string | no | Extra bonus formula added to the ability's d20 roll (e.g., "1d4", "+2") |
| `placeTemplate` | object | no | Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: \{"x": 1500, "y": 900, "direction": 270\}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document. |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="use-spell" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"abilityUuid","type":"string","required":false,"description":"The UUID of the specific ability (optional if abilityName provided)"},{"name":"abilityName","type":"string","required":false,"description":"The name of the ability if UUID not provided (optional if abilityUuid provided)"},{"name":"targetUuid","type":"string","required":false,"description":"The UUID of the target for the ability (optional)"},{"name":"targetName","type":"string","required":false,"description":"The name of the target if UUID not provided (optional)"},{"name":"advantage","type":"boolean","required":false,"description":"Roll the ability's d20 (attack or check) with advantage"},{"name":"disadvantage","type":"boolean","required":false,"description":"Roll the ability's d20 (attack or check) with disadvantage"},{"name":"bonus","type":"string","required":false,"description":"Extra bonus formula added to the ability's d20 roll (e.g., \"1d4\", \"+2\")"},{"name":"placeTemplate","type":"object","required":false,"description":"Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: {\"x\": 1500, \"y\": 900, \"direction\": 270}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document."},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

### `use-item`

Use an item

Uses a specific item for an actor, optionally targeting another entity

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `actorUuid` | string | **yes** | UUID of the actor |
| `abilityUuid` | string | no | The UUID of the specific ability (optional if abilityName provided) |
| `abilityName` | string | no | The name of the ability if UUID not provided (optional if abilityUuid provided) |
| `targetUuid` | string | no | The UUID of the target for the ability (optional) |
| `targetName` | string | no | The name of the target if UUID not provided (optional) |
| `advantage` | boolean | no | Roll the ability's d20 (attack or check) with advantage |
| `disadvantage` | boolean | no | Roll the ability's d20 (attack or check) with disadvantage |
| `bonus` | string | no | Extra bonus formula added to the ability's d20 roll (e.g., "1d4", "+2") |
| `placeTemplate` | object | no | Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: \{"x": 1500, "y": 900, "direction": 270\}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document. |
| `userId` | string | no | Foundry user ID or username to scope permissions (omit for GM-level access) |

<WsMessageTester messageType="use-item" parameters={[{"name":"actorUuid","type":"string","required":true,"description":"UUID of the actor"},{"name":"abilityUuid","type":"string","required":false,"description":"The UUID of the specific ability (optional if abilityName provided)"},{"name":"abilityName","type":"string","required":false,"description":"The name of the ability if UUID not provided (optional if abilityUuid provided)"},{"name":"targetUuid","type":"string","required":false,"description":"The UUID of the target for the ability (optional)"},{"name":"targetName","type":"string","required":false,"description":"The name of the target if UUID not provided (optional)"},{"name":"advantage","type":"boolean","required":false,"description":"Roll the ability's d20 (attack or check) with advantage"},{"name":"disadvantage","type":"boolean","required":false,"description":"Roll the ability's d20 (attack or check) with disadvantage"},{"name":"bonus","type":"string","required":false,"description":"Extra bonus formula added to the ability's d20 roll (e.g., \"1d4\", \"+2\")"},{"name":"placeTemplate","type":"object","required":false,"description":"Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: {\"x\": 1500, \"y\": 900, \"direction\": 270}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document."},{"name":"userId","type":"string","required":false,"description":"Foundry user ID or username to scope permissions (omit for GM-level access)"}]} />

---

## Cross-World Operations

### `remote-request`

Invoke any supported action on a remote Foundry world via the relay tunnel

:::note
A Foundry module connection token is mandatory. The relay refuses an API key client
:::

The source connection token must list the target in allowedTargetClients and hold the required scope in remoteScopes. Configure these in the dashboard → Connections → Edit browser. The relay works on at most 100 requests of one source world at the same time. It refuses each request above that limit with an error.

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `targetClientId` | string | **yes** | Client ID of the target world (must be in allowedTargetClients) |
| `action` | string | **yes** | Action to invoke on the target (e.g. create-user, entity, search) |
| `payload` | object | no | Action payload for the target module. The relay removes the userId and the _scopes that the caller sent, then adds the granted remoteScopes of the source world as _scopes |
| `autoStartIfOffline` | boolean | no | Start a headless session if the target is offline (requires autoStartOnRemoteRequest enabled for that world) |

<WsMessageTester messageType="remote-request" resultType="remote-response" parameters={[{"name":"targetClientId","type":"string","required":true,"description":"Client ID of the target world (must be in allowedTargetClients)"},{"name":"action","type":"string","required":true,"description":"Action to invoke on the target (e.g. create-user, entity, search)"},{"name":"payload","type":"object","required":false,"description":"Action payload for the target module. The relay removes the userId and the _scopes that the caller sent, then adds the granted remoteScopes of the source world as _scopes"},{"name":"autoStartIfOffline","type":"boolean","required":false,"description":"Start a headless session if the target is offline (requires autoStartOnRemoteRequest enabled for that world)"}]} />

---

## AsyncAPI Spec

The full AsyncAPI specification is available at `/asyncapi.json`.

## Code Examples

### subscribe-combat-events

Subscribe to combat events

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "channel": "combat-events",
      "type": "subscribe-combat-events",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'subscribe-combat-events-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"channel":"combat-events","type":"subscribe-combat-events","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "channel": "combat-events",
      "type": "subscribe-combat-events",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'subscribe-combat-events-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "channel": "combat-events",
  "requestId": "test_1735689600000_0a1b2c3d",
  "type": "subscribed"
}
```

### unsubscribe-combat-events

Unsubscribe from combat events

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "channel": "combat-events",
      "type": "unsubscribe-combat-events",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'unsubscribe-combat-events-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"channel":"combat-events","type":"unsubscribe-combat-events","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "channel": "combat-events",
      "type": "unsubscribe-combat-events",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'unsubscribe-combat-events-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "channel": "combat-events",
  "removed": 1,
  "requestId": "test_1735689600000_0a1b2c3d",
  "type": "unsubscribed"
}
```

### combat-event

Combat event received

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "type": "combat-event",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'combat-event-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"type":"combat-event","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "type": "combat-event",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'combat-event-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "data": {
    "combatantVisibility": true,
    "combatants": [],
    "encounterId": "EXAMPLEID0000001",
    "eventType": "start",
    "round": 0,
    "started": false,
    "turn": null
  },
  "event": "combat-start",
  "type": "combat-event"
}
```

### subscribe-hooks

Subscribe to hooks channel

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "channel": "hooks",
      "type": "subscribe-hooks",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'subscribe-hooks-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"channel":"hooks","type":"subscribe-hooks","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "channel": "hooks",
      "type": "subscribe-hooks",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'subscribe-hooks-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "channel": "hooks",
  "requestId": "test_1735689600000_0a1b2c3d",
  "type": "subscribed"
}
```

### hook-event

Hook event received

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "type": "hook-event",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'hook-event-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"type":"hook-event","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "type": "hook-event",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'hook-event-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "data": {
    "data": {
      "args": [
        {
          "_id": "EXAMPLEID0000001",
          "_stats": {
            "compendiumSource": null,
            "coreVersion": "12.343",
            "createdTime": 1735689653000,
            "duplicateSource": null,
            "lastModifiedBy": "EXAMPLEID0000002",
            "modifiedTime": 1735689606000,
            "systemId": "dnd5e",
            "systemVersion": "4.4.4"
          },
          "effects": [],
          "flags": {},
          "folder": null,
          "img": "icons/svg/mystery-man.svg",
          "items": [],
          "name": "hook-test-actor",
          "ownership": {
            "EXAMPLEID0000002": 3,
            "default": 0
          },
          "prototypeToken": {
            "actorLink": false,
            "alpha": 1,
            "appendNumber": false,
            "bar1": {
              "attribute": "attributes.hp"
            },
            "bar2": {
              "attribute": null
            },
            "detectionModes": [],
            "displayBars": 0,
            "displayName": 0,
            "disposition": -1,
            "flags": {},
            "height": 1,
            "hexagonalShape": 0,
            "light": {
              "alpha": 0.5,
              "angle": 360,
              "animation": {
                "intensity": 5,
                "reverse": false,
                "speed": 5,
                "type": null
              },
              "attenuation": 0.5,
              "bright": 0,
              "color": null,
              "coloration": 1,
              "contrast": 0,
              "darkness": {
                "max": 1,
                "min": 0
              },
              "dim": 0,
              "luminosity": 0.5,
              "negative": false,
              "priority": 0,
              "saturation": 0,
              "shadows": 0
            },
            "lockRotation": false,
            "name": "hook-test-actor",
            "occludable": {
              "radius": 0
            },
            "prependAdjective": false,
            "randomImg": false,
            "ring": {
              "colors": {
                "background": null,
                "ring": null
              },
              "effects": 1,
              "enabled": false,
              "subject": {
                "scale": 1,
                "texture": null
              }
            },
            "rotation": 0,
            "sight": {
              "angle": 360,
              "attenuation": 0.1,
              "brightness": 0,
              "color": null,
              "contrast": 0,
              "enabled": false,
              "range": 0,
              "saturation": 0,
              "visionMode": "basic"
            },
            "texture": {
              "alphaThreshold": 0.75,
              "anchorX": 0.5,
              "anchorY": 0.5,
              "fit": "contain",
              "offsetX": 0,
              "offsetY": 0,
              "rotation": 0,
              "scaleX": 1,
              "scaleY": 1,
              "src": "icons/svg/mystery-man.svg",
              "tint": "#ffffff"
            },
            "width": 1
          },
          "sort": 0,
          "system": {},
          "type": "base"
        },
        {
          "modifiedTime": 1735689666000,
          "parent": null,
          "render": true,
          "renderSheet": false
        },
        "EXAMPLEID0000002"
      ],
      "hook": "createActor"
    },
    "type": "hook-event"
  },
  "hook": "createActor",
  "type": "hook-event"
}
```

### remote-request

Remote action tunnel — refused on the API-key WS surface (unknown message type)

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "targetClientId": "fvtt_target",
      "action": "entity",
      "payload": {
        "entityType": "Actor",
        "id": "Actor.abc123"
      },
      "autoStartIfOffline": false,
      "type": "remote-request",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'remote-request-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"targetClientId":"fvtt_target","action":"entity","payload":{"entityType":"Actor","id":"Actor.abc123"},"autoStartIfOffline":False,"type":"remote-request","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "targetClientId": "fvtt_target",
      "action": "entity",
      "payload": {
        "entityType": "Actor",
        "id": "Actor.abc123"
      },
      "autoStartIfOffline": false,
      "type": "remote-request",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'remote-request-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "error": "Unknown message type: \"remote-request\"",
  "requestId": "test-rejection-1",
  "type": "error"
}
```

### search

Search for entities

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "query": "test",
      "type": "search",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'search-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"query":"test","type":"search","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "query": "test",
      "type": "search",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'search-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "clientId": "your-client-id",
  "query": "test",
  "requestId": "test_1735689600000_0a1b2c3d",
  "results": [
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-journal-pages",
      "icon": "",
      "id": "EXAMPLEID0000001",
      "journalLink": "@UUID[JournalEntry.EXAMPLEID0000001]{test-journal-pages}",
      "name": "test-journal-pages",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "",
      "tagline": "Journal Directory",
      "uuid": "JournalEntry.EXAMPLEID0000001"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-journalentry",
      "icon": "",
      "id": "EXAMPLEID0000002",
      "journalLink": "@UUID[JournalEntry.EXAMPLEID0000002]{test-journalentry}",
      "name": "test-journalentry",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "",
      "tagline": "Journal Directory",
      "uuid": "JournalEntry.EXAMPLEID0000002"
    },
    {
      "documentType": "Macro",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-macro",
      "icon": "icons/svg/dice-target.svg",
      "id": "EXAMPLEID0000003",
      "journalLink": "@UUID[Macro.EXAMPLEID0000003]{test-macro}",
      "name": "test-macro",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "script",
      "tagline": "Macros Directory",
      "uuid": "Macro.EXAMPLEID0000003"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-patch-renamed",
      "icon": "",
      "id": "EXAMPLEID0000004",
      "journalLink": "@UUID[JournalEntry.EXAMPLEID0000004]{test-patch-renamed}",
      "name": "test-patch-renamed",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "",
      "tagline": "Journal Directory",
      "uuid": "JournalEntry.EXAMPLEID0000004"
    },
    {
      "documentType": "Actor",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-perrin (halfling monk)",
      "icon": "systems/dnd5e/tokens/heroes/MonkStaff.webp",
      "id": "EXAMPLEID0000005",
      "journalLink": "@UUID[Actor.EXAMPLEID0000005]{test-perrin (halfling monk)}",
      "name": "test-perrin (halfling monk)",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "character",
      "tagline": "Actors Directory",
      "uuid": "Actor.EXAMPLEID0000005"
    },
    {
      "documentType": "Scene",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-scene-updated",
      "icon": "",
      "id": "EXAMPLEID0000006",
      "journalLink": "@UUID[Scene.EXAMPLEID0000006]{test-scene-updated}",
      "name": "test-scene-updated",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "",
      "tagline": "Scenes Directory",
      "uuid": "Scene.EXAMPLEID0000006"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-studded leather armor +3",
      "icon": "icons/equipment/chest/breastplate-rivited-red.webp",
      "id": "EXAMPLEID0000007",
      "journalLink": "@UUID[Item.EXAMPLEID0000007]{test-studded leather armor +3}",
      "name": "test-studded leather armor +3",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "equipment",
      "tagline": "Items Directory",
      "uuid": "Item.EXAMPLEID0000007"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-surface-pack-entry-locked",
      "icon": "",
      "id": "EXAMPLEID0000008",
      "journalLink": "@UUID[Compendium.world.test-surface-pack-v12.JournalEntry.EXAMPLEID0000008]{test-surface-pack-entry-locked}",
      "name": "test-surface-pack-entry-locked",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "",
      "tagline": "Journal Directory",
      "uuid": "Compendium.world.test-surface-pack-v12.JournalEntry.EXAMPLEID0000008"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-surface-pack-entry-renamed",
      "icon": "",
      "id": "EXAMPLEID0000009",
      "journalLink": "@UUID[Compendium.world.test-surface-pack-v12.JournalEntry.EXAMPLEID0000009]{test-surface-pack-entry-renamed}",
      "name": "test-surface-pack-entry-renamed",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "",
      "tagline": "Journal Directory",
      "uuid": "Compendium.world.test-surface-pack-v12.JournalEntry.EXAMPLEID0000009"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "<strong>test</strong>-surface-perm-v12-pack-entry",
      "icon": "",
      "id": "EXAMPLEID0000010",
      "journalLink": "@UUID[Compendium.world.test-surface-perm-pack-v12.JournalEntry.EXAMPLEID0000010]{test-surface-perm-v12-pack-entry}",
      "name": "test-surface-perm-v12-pack-entry",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "",
      "tagline": "Journal Directory",
      "uuid": "Compendium.world.test-surface-perm-pack-v12.JournalEntry.EXAMPLEID0000010"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "D20 <strong>Test</strong>s",
      "icon": "",
      "id": "EXAMPLEID0000011",
      "journalLink": "@UUID[Compendium.dnd5e.content24.JournalEntry.EXAMPLEID0000011]{D20 Tests}",
      "name": "D20 Tests",
      "package": "dnd5e.content24",
      "packageName": "Rules",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules",
      "uuid": "Compendium.dnd5e.content24.JournalEntry.EXAMPLEID0000011"
    },
    {
      "documentType": "Actor",
      "folder": null,
      "formattedMatch": "Updated <strong>Test</strong> Actor",
      "icon": "systems/dnd5e/tokens/heroes/ClericDragonborn.webp",
      "id": "EXAMPLEID0000012",
      "journalLink": "@UUID[Actor.EXAMPLEID0000012]{Updated Test Actor}",
      "name": "Updated Test Actor",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "character",
      "tagline": "Actors Directory",
      "uuid": "Actor.EXAMPLEID0000012"
    },
    {
      "documentType": "Actor",
      "folder": null,
      "formattedMatch": "Updated <strong>Test</strong> Actor",
      "icon": "systems/dnd5e/tokens/heroes/ClericDragonborn.webp",
      "id": "EXAMPLEID0000012",
      "journalLink": "@UUID[Scene.EXAMPLEID0000006.Token.EXAMPLEID0000013.Actor.EXAMPLEID0000012]{Updated Test Actor}",
      "name": "Updated Test Actor",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "character",
      "tagline": "Actors Directory",
      "uuid": "Scene.EXAMPLEID0000006.Token.EXAMPLEID0000013.Actor.EXAMPLEID0000012"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Adamantine Breastplate",
      "icon": "icons/equipment/chest/breastplate-collared-steel-grey.webp",
      "id": "EXAMPLEID0000014",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000014]{Adamantine Breastplate}",
      "name": "Adamantine Breastplate",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000014"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Adamantine Chain Shirt",
      "icon": "icons/equipment/chest/breastplate-scale-grey.webp",
      "id": "EXAMPLEID0000015",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000015]{Adamantine Chain Shirt}",
      "name": "Adamantine Chain Shirt",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000015"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Adamantine Splint Armor",
      "icon": "icons/equipment/chest/breastplate-layered-steel.webp",
      "id": "EXAMPLEID0000016",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000016]{Adamantine Splint Armor}",
      "name": "Adamantine Splint Armor",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000016"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Amulet of the Planes Destination",
      "icon": "icons/equipment/neck/amulet-carved-stone-purple.webp",
      "id": "EXAMPLEID0000017",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000017]{Amulet of the Planes Destination}",
      "name": "Amulet of the Planes Destination",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000017"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Animated Object Catalysts",
      "icon": "icons/commodities/treasure/stone-cracked-lightning-blue.webp",
      "id": "EXAMPLEID0000018",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000018]{Animated Object Catalysts}",
      "name": "Animated Object Catalysts",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000018"
    },
    {
      "documentType": "Actor",
      "folder": null,
      "formattedMatch": "Animated Rug of Smothering",
      "icon": "systems/dnd5e/tokens/construct/RugOfSmothering.webp",
      "id": "EXAMPLEID0000019",
      "journalLink": "@UUID[Compendium.dnd5e.actors24.Actor.EXAMPLEID0000019]{Animated Rug of Smothering}",
      "name": "Animated Rug of Smothering",
      "package": "dnd5e.actors24",
      "packageName": "Actors",
      "resultType": "CompendiumEntity",
      "subType": "npc",
      "tagline": "Actors",
      "uuid": "Compendium.dnd5e.actors24.Actor.EXAMPLEID0000019"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Belt of Fire Giant Strength",
      "icon": "icons/equipment/waist/belt-coiled-leather-steel.webp",
      "id": "EXAMPLEID0000020",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000020]{Belt of Fire Giant Strength}",
      "name": "Belt of Fire Giant Strength",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000020"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Belt of Giant Strength (frost)",
      "icon": "icons/equipment/waist/belt-buckle-gold-blue.webp",
      "id": "EXAMPLEID0000021",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000021]{Belt of Giant Strength (frost)}",
      "name": "Belt of Giant Strength (frost)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000021"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Belt of Giant Strength (stone)",
      "icon": "icons/equipment/waist/belt-armored-steel.webp",
      "id": "EXAMPLEID0000022",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000022]{Belt of Giant Strength (stone)}",
      "name": "Belt of Giant Strength (stone)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000022"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Belt of Giant Strength (storm)",
      "icon": "icons/equipment/waist/belt-thick-gemmed-gold-blue.webp",
      "id": "EXAMPLEID0000023",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000023]{Belt of Giant Strength (storm)}",
      "name": "Belt of Giant Strength (storm)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000023"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Belt of Stone Giant Strength",
      "icon": "icons/equipment/waist/belt-armored-steel.webp",
      "id": "EXAMPLEID0000024",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000024]{Belt of Stone Giant Strength}",
      "name": "Belt of Stone Giant Strength",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000024"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Blessed Strikes: Divine Strike",
      "icon": "icons/magic/holy/prayer-hands-glowing-yellow.webp",
      "id": "EXAMPLEID0000025",
      "journalLink": "@UUID[Compendium.dnd5e.classes24.Item.EXAMPLEID0000025]{Blessed Strikes: Divine Strike}",
      "name": "Blessed Strikes: Divine Strike",
      "package": "dnd5e.classes24",
      "packageName": "Character Classes",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Classes",
      "uuid": "Compendium.dnd5e.classes24.Item.EXAMPLEID0000025"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Blessed Strikes: Potent Spellcasting",
      "icon": "icons/magic/life/cross-yellow-green.webp",
      "id": "EXAMPLEID0000026",
      "journalLink": "@UUID[Compendium.dnd5e.classes24.Item.EXAMPLEID0000026]{Blessed Strikes: Potent Spellcasting}",
      "name": "Blessed Strikes: Potent Spellcasting",
      "package": "dnd5e.classes24",
      "packageName": "Character Classes",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Classes",
      "uuid": "Compendium.dnd5e.classes24.Item.EXAMPLEID0000026"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Boon of the Night Spirit",
      "icon": "icons/magic/unholy/silhouette-robe-evil-power.webp",
      "id": "EXAMPLEID0000027",
      "journalLink": "@UUID[Compendium.dnd5e.feats24.Item.EXAMPLEID0000027]{Boon of the Night Spirit}",
      "name": "Boon of the Night Spirit",
      "package": "dnd5e.feats24",
      "packageName": "Feats",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Feats",
      "uuid": "Compendium.dnd5e.feats24.Item.EXAMPLEID0000027"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Boon of Truesight",
      "icon": "icons/creatures/eyes/humanoid-single-blind.webp",
      "id": "EXAMPLEID0000028",
      "journalLink": "@UUID[Compendium.dnd5e.feats24.Item.EXAMPLEID0000028]{Boon of Truesight}",
      "name": "Boon of Truesight",
      "package": "dnd5e.feats24",
      "packageName": "Feats",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Feats",
      "uuid": "Compendium.dnd5e.feats24.Item.EXAMPLEID0000028"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Breastplate Armor of Resistance",
      "icon": "icons/equipment/chest/breastplate-collared-steel-grey.webp",
      "id": "EXAMPLEID0000029",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000029]{Breastplate Armor of Resistance}",
      "name": "Breastplate Armor of Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000029"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Candle of Invocation: Outer Plane Destination",
      "icon": "icons/sundries/lights/candle-lit-yellow.webp",
      "id": "EXAMPLEID0000030",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000030]{Candle of Invocation: Outer Plane Destination}",
      "name": "Candle of Invocation: Outer Plane Destination",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000030"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Carpenter&#39;s Tools",
      "icon": "icons/tools/hand/saw-steel-grey.webp",
      "id": "EXAMPLEID0000031",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000031]{Carpenter's Tools}",
      "name": "Carpenter's Tools",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000031"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Carpenter&#39;s Tools",
      "icon": "icons/tools/hand/saw-steel-grey.webp",
      "id": "EXAMPLEID0000032",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000032]{Carpenter's Tools}",
      "name": "Carpenter's Tools",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000032"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Cartographer&#39;s Tools",
      "icon": "icons/tools/navigation/map-chart-tan.webp",
      "id": "EXAMPLEID0000033",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000033]{Cartographer's Tools}",
      "name": "Cartographer's Tools",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000033"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Cartographer&#39;s Tools",
      "icon": "icons/tools/navigation/map-chart-tan.webp",
      "id": "EXAMPLEID0000034",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000034]{Cartographer's Tools}",
      "name": "Cartographer's Tools",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000034"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Chain Shirt Armor of Resistance",
      "icon": "icons/equipment/chest/breastplate-scale-grey.webp",
      "id": "EXAMPLEID0000035",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000035]{Chain Shirt Armor of Resistance}",
      "name": "Chain Shirt Armor of Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000035"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "Chapter 1: Beyond 1st Level",
      "icon": "",
      "id": "EXAMPLEID0000036",
      "journalLink": "@UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000036]{Chapter 1: Beyond 1st Level}",
      "name": "Chapter 1: Beyond 1st Level",
      "package": "dnd5e.rules",
      "packageName": "Rules (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules (SRD)",
      "uuid": "Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000036"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "Chapter 10: Spellcasting",
      "icon": "",
      "id": "EXAMPLEID0000037",
      "journalLink": "@UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000037]{Chapter 10: Spellcasting}",
      "name": "Chapter 10: Spellcasting",
      "package": "dnd5e.rules",
      "packageName": "Rules (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules (SRD)",
      "uuid": "Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000037"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "Chapter 4: Personality and Background",
      "icon": "",
      "id": "EXAMPLEID0000038",
      "journalLink": "@UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000038]{Chapter 4: Personality and Background}",
      "name": "Chapter 4: Personality and Background",
      "package": "dnd5e.rules",
      "packageName": "Rules (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules (SRD)",
      "uuid": "Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000038"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "Chapter 6: Customization Options",
      "icon": "",
      "id": "EXAMPLEID0000039",
      "journalLink": "@UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000039]{Chapter 6: Customization Options}",
      "name": "Chapter 6: Customization Options",
      "package": "dnd5e.rules",
      "packageName": "Rules (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules (SRD)",
      "uuid": "Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000039"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "Chapter 7: Using Ability Scores",
      "icon": "",
      "id": "EXAMPLEID0000040",
      "journalLink": "@UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000040]{Chapter 7: Using Ability Scores}",
      "name": "Chapter 7: Using Ability Scores",
      "package": "dnd5e.rules",
      "packageName": "Rules (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules (SRD)",
      "uuid": "Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000040"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Clothes, Traveler&#39;s",
      "icon": "icons/equipment/chest/shirt-collared-yellow.webp",
      "id": "EXAMPLEID0000041",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000041]{Clothes, Traveler's}",
      "name": "Clothes, Traveler's",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000041"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Create or Destroy Water",
      "icon": "icons/magic/air/wind-swirl-purple-blue.webp",
      "id": "EXAMPLEID0000042",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000042]{Create or Destroy Water}",
      "name": "Create or Destroy Water",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000042"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Create or Destroy Water",
      "icon": "icons/magic/water/water-hand.webp",
      "id": "EXAMPLEID0000043",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000043]{Create or Destroy Water}",
      "name": "Create or Destroy Water",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000043"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Create Specter",
      "icon": "icons/creatures/abilities/dragon-breath-purple.webp",
      "id": "EXAMPLEID0000044",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000044]{Create Specter}",
      "name": "Create Specter",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000044"
    },
    {
      "documentType": "Macro",
      "folder": null,
      "formattedMatch": "DAE: Clear All Actors DAE Passive Effects",
      "icon": "icons/svg/dice-target.svg",
      "id": "EXAMPLEID0000045",
      "journalLink": "@UUID[Macro.EXAMPLEID0000045]{DAE: Clear All Actors DAE Passive Effects}",
      "name": "DAE: Clear All Actors DAE Passive Effects",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "script",
      "tagline": "Macros Directory",
      "uuid": "Macro.EXAMPLEID0000045"
    },
    {
      "documentType": "Macro",
      "folder": null,
      "formattedMatch": "DAE: Create Sample DAEConditionalEffects",
      "icon": "icons/svg/dice-target.svg",
      "id": "EXAMPLEID0000046",
      "journalLink": "@UUID[Macro.EXAMPLEID0000046]{DAE: Create Sample DAEConditionalEffects}",
      "name": "DAE: Create Sample DAEConditionalEffects",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "script",
      "tagline": "Macros Directory",
      "uuid": "Macro.EXAMPLEID0000046"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Decanter of Endless Water",
      "icon": "icons/consumables/potions/potion-flask-corked-blue.webp",
      "id": "EXAMPLEID0000047",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000047]{Decanter of Endless Water}",
      "name": "Decanter of Endless Water",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000047"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Decanter of Endless Water",
      "icon": "icons/consumables/potions/potion-flask-corked-blue.webp",
      "id": "EXAMPLEID0000048",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000048]{Decanter of Endless Water}",
      "name": "Decanter of Endless Water",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000048"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Dominate Beast",
      "icon": "icons/magic/air/air-burst-spiral-large-teal-green.webp",
      "id": "EXAMPLEID0000049",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000049]{Dominate Beast}",
      "name": "Dominate Beast",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000049"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Dominate Beast",
      "icon": "icons/creatures/mammals/bull-horns-eyes-glowin-orange.webp",
      "id": "EXAMPLEID0000050",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000050]{Dominate Beast}",
      "name": "Dominate Beast",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000050"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Dominate Monster",
      "icon": "icons/magic/air/air-burst-spiral-large-pink.webp",
      "id": "EXAMPLEID0000051",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000051]{Dominate Monster}",
      "name": "Dominate Monster",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000051"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Dominate Monster",
      "icon": "icons/magic/control/hypnosis-mesmerism-watch.webp",
      "id": "EXAMPLEID0000052",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000052]{Dominate Monster}",
      "name": "Dominate Monster",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000052"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Elemental Fury: Potent Spellcasting",
      "icon": "icons/magic/nature/leaf-rune-glow-green.webp",
      "id": "EXAMPLEID0000053",
      "journalLink": "@UUID[Compendium.dnd5e.classes24.Item.EXAMPLEID0000053]{Elemental Fury: Potent Spellcasting}",
      "name": "Elemental Fury: Potent Spellcasting",
      "package": "dnd5e.classes24",
      "packageName": "Character Classes",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Classes",
      "uuid": "Compendium.dnd5e.classes24.Item.EXAMPLEID0000053"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ethereal Sight",
      "icon": "icons/magic/perception/eye-tendrils-web-purple.webp",
      "id": "EXAMPLEID0000054",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000054]{Ethereal Sight}",
      "name": "Ethereal Sight",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000054"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ethereal Stride",
      "icon": "icons/magic/lightning/orb-ball-purple.webp",
      "id": "EXAMPLEID0000055",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000055]{Ethereal Stride}",
      "name": "Ethereal Stride",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000055"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Faultless Tracker",
      "icon": "icons/creatures/mammals/wolf-howl-moon-forest-blue.webp",
      "id": "EXAMPLEID0000056",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000056]{Faultless Tracker}",
      "name": "Faultless Tracker",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000056"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Feather Token (Swan Boat)",
      "icon": "icons/commodities/materials/feather-blue-grey.webp",
      "id": "EXAMPLEID0000057",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000057]{Feather Token (Swan Boat)}",
      "name": "Feather Token (Swan Boat)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000057"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Feather Token Swan Boat",
      "icon": "icons/commodities/materials/feather-blue-grey.webp",
      "id": "EXAMPLEID0000058",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000058]{Feather Token Swan Boat}",
      "name": "Feather Token Swan Boat",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000058"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Flame Tongue Scimitar",
      "icon": "icons/weapons/swords/sword-hooked-engraved.webp",
      "id": "EXAMPLEID0000059",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000059]{Flame Tongue Scimitar}",
      "name": "Flame Tongue Scimitar",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000059"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Flame Tongue Shortsword",
      "icon": "icons/weapons/swords/sword-guard-red-jewel.webp",
      "id": "EXAMPLEID0000060",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000060]{Flame Tongue Shortsword}",
      "name": "Flame Tongue Shortsword",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000060"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Giant Ancestry",
      "icon": "icons/creatures/magical/construct-iron-stomping-yellow.webp",
      "id": "EXAMPLEID0000061",
      "journalLink": "@UUID[Compendium.dnd5e.origins24.Item.EXAMPLEID0000061]{Giant Ancestry}",
      "name": "Giant Ancestry",
      "package": "dnd5e.origins24",
      "packageName": "Character Origins",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Origins",
      "uuid": "Compendium.dnd5e.origins24.Item.EXAMPLEID0000061"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Giant Slayer Scimitar",
      "icon": "icons/weapons/swords/scimitar-broad.webp",
      "id": "EXAMPLEID0000062",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000062]{Giant Slayer Scimitar}",
      "name": "Giant Slayer Scimitar",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000062"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Giant Slayer Shortsword",
      "icon": "icons/weapons/swords/sword-guard-red.webp",
      "id": "EXAMPLEID0000063",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000063]{Giant Slayer Shortsword}",
      "name": "Giant Slayer Shortsword",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000063"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Greater Invisibility",
      "icon": "icons/magic/air/fog-gas-smoke-swirling-gray.webp",
      "id": "EXAMPLEID0000064",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000064]{Greater Invisibility}",
      "name": "Greater Invisibility",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000064"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Greater Invisibility",
      "icon": "icons/creatures/magical/spirit-undead-ghost-blue.webp",
      "id": "EXAMPLEID0000065",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000065]{Greater Invisibility}",
      "name": "Greater Invisibility",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000065"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Greater Invisibility v4",
      "icon": "icons/magic/air/fog-gas-smoke-swirling-gray.webp",
      "id": "EXAMPLEID0000066",
      "journalLink": "@UUID[Compendium.midi-qol.midiqol-sample-items.Item.EXAMPLEID0000066]{Greater Invisibility v4}",
      "name": "Greater Invisibility v4",
      "package": "midi-qol.midiqol-sample-items",
      "packageName": "MidiQOL Sample Items",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "MidiQOL Sample Items",
      "uuid": "Compendium.midi-qol.midiqol-sample-items.Item.EXAMPLEID0000066"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Greater Restoration",
      "icon": "icons/magic/life/heart-cross-strong-flame-blue.webp",
      "id": "EXAMPLEID0000067",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000067]{Greater Restoration}",
      "name": "Greater Restoration",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000067"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Greater Restoration",
      "icon": "icons/magic/life/heart-hand-gold-green-light.webp",
      "id": "EXAMPLEID0000068",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000068]{Greater Restoration}",
      "name": "Greater Restoration",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000068"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Greatsword of Life Stealing",
      "icon": "icons/weapons/swords/greatsword-crossguard-blue.webp",
      "id": "EXAMPLEID0000069",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000069]{Greatsword of Life Stealing}",
      "name": "Greatsword of Life Stealing",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000069"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Half Plate Armor of Resistance",
      "icon": "icons/equipment/chest/breastplate-cuirass-steel-grey.webp",
      "id": "EXAMPLEID0000070",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000070]{Half Plate Armor of Resistance}",
      "name": "Half Plate Armor of Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000070"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "How to Use a Monster",
      "icon": "",
      "id": "EXAMPLEID0000071",
      "journalLink": "@UUID[Compendium.dnd5e.content24.JournalEntry.EXAMPLEID0000071]{How to Use a Monster}",
      "name": "How to Use a Monster",
      "package": "dnd5e.content24",
      "packageName": "Rules",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules",
      "uuid": "Compendium.dnd5e.content24.JournalEntry.EXAMPLEID0000071"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Innate Spellcasting",
      "icon": "icons/magic/light/projectiles-star-purple.webp",
      "id": "EXAMPLEID0000072",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000072]{Innate Spellcasting}",
      "name": "Innate Spellcasting",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000072"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Investment of the Chain Master",
      "icon": "icons/magic/control/debuff-chains-orb-movement-blue.webp",
      "id": "EXAMPLEID0000073",
      "journalLink": "@UUID[Compendium.dnd5e.classes24.Item.EXAMPLEID0000073]{Investment of the Chain Master}",
      "name": "Investment of the Chain Master",
      "package": "dnd5e.classes24",
      "packageName": "Character Classes",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Classes",
      "uuid": "Compendium.dnd5e.classes24.Item.EXAMPLEID0000073"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Absorption",
      "icon": "icons/commodities/gems/gem-rough-ball-purple.webp",
      "id": "EXAMPLEID0000074",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000074]{Ioun Stone of Absorption}",
      "name": "Ioun Stone of Absorption",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000074"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Absorption",
      "icon": "icons/commodities/gems/gem-rough-ball-purple.webp",
      "id": "EXAMPLEID0000075",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000075]{Ioun Stone of Absorption}",
      "name": "Ioun Stone of Absorption",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000075"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Greater Absorption",
      "icon": "icons/commodities/stone/ore-pile-green.webp",
      "id": "EXAMPLEID0000076",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000076]{Ioun Stone of Greater Absorption}",
      "name": "Ioun Stone of Greater Absorption",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000076"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Greater Absorption",
      "icon": "icons/commodities/stone/ore-pile-green.webp",
      "id": "EXAMPLEID0000077",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000077]{Ioun Stone of Greater Absorption}",
      "name": "Ioun Stone of Greater Absorption",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000077"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Insight",
      "icon": "icons/commodities/stone/ore-pile-teal.webp",
      "id": "EXAMPLEID0000078",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000078]{Ioun Stone of Insight}",
      "name": "Ioun Stone of Insight",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000078"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Insight",
      "icon": "icons/commodities/stone/ore-pile-teal.webp",
      "id": "EXAMPLEID0000079",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000079]{Ioun Stone of Insight}",
      "name": "Ioun Stone of Insight",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000079"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Mastery",
      "icon": "icons/commodities/gems/gem-rough-cushion-green.webp",
      "id": "EXAMPLEID0000080",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000080]{Ioun Stone of Mastery}",
      "name": "Ioun Stone of Mastery",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000080"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Mastery",
      "icon": "icons/commodities/gems/gem-rough-cushion-green.webp",
      "id": "EXAMPLEID0000081",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000081]{Ioun Stone of Mastery}",
      "name": "Ioun Stone of Mastery",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000081"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Strength",
      "icon": "icons/commodities/gems/gem-rough-cushion-blue.webp",
      "id": "EXAMPLEID0000082",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000082]{Ioun Stone of Strength}",
      "name": "Ioun Stone of Strength",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000082"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Strength",
      "icon": "icons/commodities/gems/gem-rough-cushion-blue.webp",
      "id": "EXAMPLEID0000083",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000083]{Ioun Stone of Strength}",
      "name": "Ioun Stone of Strength",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000083"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Sustenance",
      "icon": "icons/commodities/stone/geode-raw-brown.webp",
      "id": "EXAMPLEID0000084",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000084]{Ioun Stone of Sustenance}",
      "name": "Ioun Stone of Sustenance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000084"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ioun Stone of Sustenance",
      "icon": "icons/commodities/stone/geode-raw-brown.webp",
      "id": "EXAMPLEID0000085",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000085]{Ioun Stone of Sustenance}",
      "name": "Ioun Stone of Sustenance",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000085"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Leather Armor of Resistance",
      "icon": "icons/equipment/chest/breastplate-scale-leather.webp",
      "id": "EXAMPLEID0000086",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000086]{Leather Armor of Resistance}",
      "name": "Leather Armor of Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000086"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Leatherworker&#39;s Tools",
      "icon": "icons/commodities/leather/leather-buckle-steel-tan.webp",
      "id": "EXAMPLEID0000087",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000087]{Leatherworker's Tools}",
      "name": "Leatherworker's Tools",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000087"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Leatherworker&#39;s Tools",
      "icon": "icons/commodities/leather/leather-buckle-steel-tan.webp",
      "id": "EXAMPLEID0000088",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000088]{Leatherworker's Tools}",
      "name": "Leatherworker's Tools",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000088"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Lessons of the First Ones",
      "icon": "icons/creatures/magical/humanoid-giant-forest-blue.webp",
      "id": "EXAMPLEID0000089",
      "journalLink": "@UUID[Compendium.dnd5e.classes24.Item.EXAMPLEID0000089]{Lessons of the First Ones}",
      "name": "Lessons of the First Ones",
      "package": "dnd5e.classes24",
      "packageName": "Character Classes",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Classes",
      "uuid": "Compendium.dnd5e.classes24.Item.EXAMPLEID0000089"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Light Sensitivity",
      "icon": "icons/magic/time/day-night-sunset-sunrise.webp",
      "id": "EXAMPLEID0000090",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000090]{Light Sensitivity}",
      "name": "Light Sensitivity",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000090"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Locate Animals or Plants",
      "icon": "icons/magic/nature/leaf-glow-triple-orange-purple.webp",
      "id": "EXAMPLEID0000091",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000091]{Locate Animals or Plants}",
      "name": "Locate Animals or Plants",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000091"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Locate Animals or Plants",
      "icon": "icons/magic/nature/leaf-juggle-humanoid-green.webp",
      "id": "EXAMPLEID0000092",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000092]{Locate Animals or Plants}",
      "name": "Locate Animals or Plants",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000092"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "Magic Item Lists",
      "icon": "",
      "id": "EXAMPLEID0000093",
      "journalLink": "@UUID[Compendium.dnd5e.content24.JournalEntry.EXAMPLEID0000093]{Magic Item Lists}",
      "name": "Magic Item Lists",
      "package": "dnd5e.content24",
      "packageName": "Rules",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules",
      "uuid": "Compendium.dnd5e.content24.JournalEntry.EXAMPLEID0000093"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Mantle of Spell Resistance",
      "icon": "icons/equipment/back/cape-layered-violet-white-swirl.webp",
      "id": "EXAMPLEID0000094",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000094]{Mantle of Spell Resistance}",
      "name": "Mantle of Spell Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000094"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Mantle of Spell Resistance",
      "icon": "icons/equipment/back/cape-layered-violet-white-swirl.webp",
      "id": "EXAMPLEID0000095",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000095]{Mantle of Spell Resistance}",
      "name": "Mantle of Spell Resistance",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000095"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Manual of Golems: Type, Time, and Cost",
      "icon": "icons/sundries/books/book-eye-purple.webp",
      "id": "EXAMPLEID0000096",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000096]{Manual of Golems: Type, Time, and Cost}",
      "name": "Manual of Golems: Type, Time, and Cost",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000096"
    },
    {
      "documentType": "Macro",
      "folder": null,
      "formattedMatch": "MidiQOL.exportTroubleShooterData",
      "icon": "icons/svg/dice-target.svg",
      "id": "EXAMPLEID0000097",
      "journalLink": "@UUID[Macro.EXAMPLEID0000097]{MidiQOL.exportTroubleShooterData}",
      "name": "MidiQOL.exportTroubleShooterData",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "script",
      "tagline": "Macros Directory",
      "uuid": "Macro.EXAMPLEID0000097"
    },
    {
      "documentType": "Macro",
      "folder": null,
      "formattedMatch": "MidiQOL.showTroubleShooter",
      "icon": "icons/svg/dice-target.svg",
      "id": "EXAMPLEID0000098",
      "journalLink": "@UUID[Macro.EXAMPLEID0000098]{MidiQOL.showTroubleShooter}",
      "name": "MidiQOL.showTroubleShooter",
      "package": null,
      "packageName": null,
      "resultType": "WorldEntity",
      "subType": "script",
      "tagline": "Macros Directory",
      "uuid": "Macro.EXAMPLEID0000098"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Mithral Breastplate",
      "icon": "icons/equipment/chest/breastplate-collared-steel-grey.webp",
      "id": "EXAMPLEID0000099",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000099]{Mithral Breastplate}",
      "name": "Mithral Breastplate",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000099"
    },
    {
      "documentType": "JournalEntry",
      "folder": null,
      "formattedMatch": "Monsters A to Z",
      "icon": "",
      "id": "EXAMPLEID0000100",
      "journalLink": "@UUID[Compendium.dnd5e.content24.JournalEntry.EXAMPLEID0000100]{Monsters A to Z}",
      "name": "Monsters A to Z",
      "package": "dnd5e.content24",
      "packageName": "Rules",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Rules",
      "uuid": "Compendium.dnd5e.content24.JournalEntry.EXAMPLEID0000100"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Nature&#39;s Sanctuary",
      "icon": "icons/magic/control/encase-creature-humanoid-hold.webp",
      "id": "EXAMPLEID0000101",
      "journalLink": "@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000101]{Nature's Sanctuary}",
      "name": "Nature's Sanctuary",
      "package": "dnd5e.classfeatures",
      "packageName": "Class & Subclass Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Class & Subclass Features (SRD)",
      "uuid": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000101"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Nature&#39;s Sanctuary",
      "icon": "icons/magic/nature/vines-thorned-curled-glow-green.webp",
      "id": "EXAMPLEID0000102",
      "journalLink": "@UUID[Compendium.dnd5e.classes24.Item.EXAMPLEID0000102]{Nature's Sanctuary}",
      "name": "Nature's Sanctuary",
      "package": "dnd5e.classes24",
      "packageName": "Character Classes",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Classes",
      "uuid": "Compendium.dnd5e.classes24.Item.EXAMPLEID0000102"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Nine Lives Stealer Scimitar",
      "icon": "icons/weapons/swords/scimitar-guard.webp",
      "id": "EXAMPLEID0000103",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000103]{Nine Lives Stealer Scimitar}",
      "name": "Nine Lives Stealer Scimitar",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000103"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Nine Lives Stealer Shortsword",
      "icon": "icons/weapons/swords/shortsword-winged.webp",
      "id": "EXAMPLEID0000104",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000104]{Nine Lives Stealer Shortsword}",
      "name": "Nine Lives Stealer Shortsword",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000104"
    },
    {
      "documentType": "Actor",
      "folder": null,
      "formattedMatch": "Otherworldly Steed",
      "icon": "",
      "id": "EXAMPLEID0000105",
      "journalLink": "@UUID[Compendium.dnd5e.actors24.Actor.EXAMPLEID0000105]{Otherworldly Steed}",
      "name": "Otherworldly Steed",
      "package": "dnd5e.actors24",
      "packageName": "Actors",
      "resultType": "CompendiumEntity",
      "subType": "npc",
      "tagline": "Actors",
      "uuid": "Compendium.dnd5e.actors24.Actor.EXAMPLEID0000105"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Plate Armor of Resistance",
      "icon": "icons/equipment/chest/breastplate-collared-steel.webp",
      "id": "EXAMPLEID0000106",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000106]{Plate Armor of Resistance}",
      "name": "Plate Armor of Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000106"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Acid Resistance",
      "icon": "icons/consumables/potions/bottle-bulb-corked-green.webp",
      "id": "EXAMPLEID0000107",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000107]{Potion of Acid Resistance}",
      "name": "Potion of Acid Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000107"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Cold Resistance",
      "icon": "icons/consumables/potions/bottle-bulb-corked-labeled-blue.webp",
      "id": "EXAMPLEID0000108",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000108]{Potion of Cold Resistance}",
      "name": "Potion of Cold Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000108"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Fire Giant Strength",
      "icon": "icons/consumables/potions/bottle-round-corked-yellow.webp",
      "id": "EXAMPLEID0000109",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000109]{Potion of Fire Giant Strength}",
      "name": "Potion of Fire Giant Strength",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000109"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Fire Resistance",
      "icon": "icons/consumables/potions/bottle-bulb-corked-glowing-red.webp",
      "id": "EXAMPLEID0000110",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000110]{Potion of Fire Resistance}",
      "name": "Potion of Fire Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000110"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Force Resistance",
      "icon": "icons/consumables/potions/bottle-bulb-corked-labeled-blue.webp",
      "id": "EXAMPLEID0000111",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000111]{Potion of Force Resistance}",
      "name": "Potion of Force Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000111"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Giant Strength (Frost)",
      "icon": "icons/consumables/potions/bottle-round-corked-blue.webp",
      "id": "EXAMPLEID0000112",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000112]{Potion of Giant Strength (Frost)}",
      "name": "Potion of Giant Strength (Frost)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000112"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Giant Strength (Stone)",
      "icon": "icons/consumables/potions/bottle-bulb-corked-green.webp",
      "id": "EXAMPLEID0000113",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000113]{Potion of Giant Strength (Stone)}",
      "name": "Potion of Giant Strength (Stone)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000113"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Giant Strength (Storm)",
      "icon": "icons/consumables/potions/bottle-bulb-corked-labeled-blue.webp",
      "id": "EXAMPLEID0000114",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000114]{Potion of Giant Strength (Storm)}",
      "name": "Potion of Giant Strength (Storm)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000114"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Lightning Resistance",
      "icon": "icons/consumables/potions/bottle-round-corked-yellow.webp",
      "id": "EXAMPLEID0000115",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000115]{Potion of Lightning Resistance}",
      "name": "Potion of Lightning Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000115"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Necrotic Resistance",
      "icon": "icons/consumables/potions/bottle-round-corked-pink.webp",
      "id": "EXAMPLEID0000116",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000116]{Potion of Necrotic Resistance}",
      "name": "Potion of Necrotic Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000116"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Poison Resistance",
      "icon": "icons/consumables/potions/bottle-bulb-corked-green.webp",
      "id": "EXAMPLEID0000117",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000117]{Potion of Poison Resistance}",
      "name": "Potion of Poison Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000117"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Psychic Resistance",
      "icon": "icons/consumables/potions/bottle-round-corked-pink.webp",
      "id": "EXAMPLEID0000118",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000118]{Potion of Psychic Resistance}",
      "name": "Potion of Psychic Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000118"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Radiant Resistance",
      "icon": "icons/consumables/potions/bottle-round-corked-yellow.webp",
      "id": "EXAMPLEID0000119",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000119]{Potion of Radiant Resistance}",
      "name": "Potion of Radiant Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000119"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Potion of Resistance",
      "icon": "icons/consumables/potions/bottle-conical-fumes-green.webp",
      "id": "EXAMPLEID0000120",
      "journalLink": "@UUID[Compendium.dnd5e.tables.RollTable.EXAMPLEID0000120]{Potion of Resistance}",
      "name": "Potion of Resistance",
      "package": "dnd5e.tables",
      "packageName": "Tables (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Tables (SRD)",
      "uuid": "Compendium.dnd5e.tables.RollTable.EXAMPLEID0000120"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Resistance",
      "icon": "icons/consumables/potions/potion-bottle-labeled-medicine-capped-red-black.webp",
      "id": "EXAMPLEID0000121",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000121]{Potion of Resistance}",
      "name": "Potion of Resistance",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000121"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Potion of Resistance Type",
      "icon": "icons/consumables/potions/potion-bottle-labeled-medicine-capped-red-black.webp",
      "id": "EXAMPLEID0000121",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000121]{Potion of Resistance Type}",
      "name": "Potion of Resistance Type",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000121"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Stone Giant Strength",
      "icon": "icons/consumables/potions/bottle-bulb-corked-green.webp",
      "id": "EXAMPLEID0000122",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000122]{Potion of Stone Giant Strength}",
      "name": "Potion of Stone Giant Strength",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000122"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potion of Thunder Resistance",
      "icon": "icons/consumables/potions/bottle-round-corked-yellow.webp",
      "id": "EXAMPLEID0000123",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000123]{Potion of Thunder Resistance}",
      "name": "Potion of Thunder Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000123"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potter&#39;s Tools",
      "icon": "icons/containers/kitchenware/vase-bottle-brown.webp",
      "id": "EXAMPLEID0000124",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000124]{Potter's Tools}",
      "name": "Potter's Tools",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000124"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Potter&#39;s Tools",
      "icon": "icons/containers/kitchenware/vase-bottle-brown.webp",
      "id": "EXAMPLEID0000125",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000125]{Potter's Tools}",
      "name": "Potter's Tools",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000125"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Private Sanctum",
      "icon": "icons/magic/defensive/shield-barrier-flaming-diamond-orange.webp",
      "id": "EXAMPLEID0000126",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000126]{Private Sanctum}",
      "name": "Private Sanctum",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000126"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Private Sanctum",
      "icon": "icons/environment/wilderness/cave-entrance-dwarven-hill.webp",
      "id": "EXAMPLEID0000127",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000127]{Private Sanctum}",
      "name": "Private Sanctum",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000127"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Quarterstaff",
      "icon": "icons/weapons/staves/staff-simple.webp",
      "id": "EXAMPLEID0000128",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000128]{Quarterstaff}",
      "name": "Quarterstaff",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000128"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Quarterstaff",
      "icon": "icons/weapons/staves/staff-simple.webp",
      "id": "EXAMPLEID0000129",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000129]{Quarterstaff}",
      "name": "Quarterstaff",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000129"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Quarterstaff +1",
      "icon": "icons/weapons/staves/staff-simple-carved.webp",
      "id": "EXAMPLEID0000130",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000130]{Quarterstaff +1}",
      "name": "Quarterstaff +1",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000130"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Quarterstaff +2",
      "icon": "icons/weapons/staves/staff-orb-feather.webp",
      "id": "EXAMPLEID0000131",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000131]{Quarterstaff +2}",
      "name": "Quarterstaff +2",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000131"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Quarterstaff +3",
      "icon": "icons/weapons/staves/staff-ornate.webp",
      "id": "EXAMPLEID0000132",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000132]{Quarterstaff +3}",
      "name": "Quarterstaff +3",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000132"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Quarterstaff of the Acrobat",
      "icon": "icons/weapons/staves/staff-simple-wrapped.webp",
      "id": "EXAMPLEID0000133",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000133]{Quarterstaff of the Acrobat}",
      "name": "Quarterstaff of the Acrobat",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000133"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Relentless Hunter",
      "icon": "icons/skills/wounds/injury-pain-body-orange.webp",
      "id": "EXAMPLEID0000134",
      "journalLink": "@UUID[Compendium.dnd5e.classes24.Item.EXAMPLEID0000134]{Relentless Hunter}",
      "name": "Relentless Hunter",
      "package": "dnd5e.classes24",
      "packageName": "Character Classes",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Classes",
      "uuid": "Compendium.dnd5e.classes24.Item.EXAMPLEID0000134"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ring of Lightning Resistance",
      "icon": "icons/equipment/finger/ring-cabochon-engraved-gold-orange.webp",
      "id": "EXAMPLEID0000135",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000135]{Ring of Lightning Resistance}",
      "name": "Ring of Lightning Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000135"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ring of Necrotic Resistance",
      "icon": "icons/equipment/finger/ring-faceted-grey.webp",
      "id": "EXAMPLEID0000136",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000136]{Ring of Necrotic Resistance}",
      "name": "Ring of Necrotic Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000136"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ring of Radiant Resistance",
      "icon": "icons/equipment/finger/ring-cabochon-thin-gold-orange.webp",
      "id": "EXAMPLEID0000137",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000137]{Ring of Radiant Resistance}",
      "name": "Ring of Radiant Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000137"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Ring of Resistance: Damage Type and Gemstone",
      "icon": "icons/equipment/finger/ring-ball-silver.webp",
      "id": "EXAMPLEID0000138",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000138]{Ring of Resistance: Damage Type and Gemstone}",
      "name": "Ring of Resistance: Damage Type and Gemstone",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000138"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Ring of Thunder Resistance",
      "icon": "icons/equipment/finger/ring-faceted-silver-orange.webp",
      "id": "EXAMPLEID0000139",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000139]{Ring of Thunder Resistance}",
      "name": "Ring of Thunder Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000139"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Scimitar of Life Stealing",
      "icon": "icons/weapons/swords/sword-hooked-worn.webp",
      "id": "EXAMPLEID0000140",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000140]{Scimitar of Life Stealing}",
      "name": "Scimitar of Life Stealing",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000140"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Secret Chest",
      "icon": "icons/magic/perception/eye-ringed-glow-angry-teal.webp",
      "id": "EXAMPLEID0000141",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000141]{Secret Chest}",
      "name": "Secret Chest",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000141"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Secret Chest",
      "icon": "icons/containers/chest/chest-simple-box-gold-brown.webp",
      "id": "EXAMPLEID0000142",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000142]{Secret Chest}",
      "name": "Secret Chest",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000142"
    },
    {
      "documentType": "Actor",
      "folder": null,
      "formattedMatch": "Secret Chest",
      "icon": "icons/containers/chest/chest-simple-box-gold-brown.webp",
      "id": "EXAMPLEID0000143",
      "journalLink": "@UUID[Compendium.dnd5e.actors24.Actor.EXAMPLEID0000143]{Secret Chest}",
      "name": "Secret Chest",
      "package": "dnd5e.actors24",
      "packageName": "Actors",
      "resultType": "CompendiumEntity",
      "subType": "npc",
      "tagline": "Actors",
      "uuid": "Compendium.dnd5e.actors24.Actor.EXAMPLEID0000143"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Sentient Magic Items Alignment",
      "icon": "icons/weapons/polearms/spear-flared-silver-pink.webp",
      "id": "EXAMPLEID0000144",
      "journalLink": "@UUID[Compendium.dnd5e.tables.RollTable.EXAMPLEID0000144]{Sentient Magic Items Alignment}",
      "name": "Sentient Magic Items Alignment",
      "package": "dnd5e.tables",
      "packageName": "Tables (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Tables (SRD)",
      "uuid": "Compendium.dnd5e.tables.RollTable.EXAMPLEID0000144"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Sentient Magic Items Communication",
      "icon": "icons/weapons/polearms/spear-flared-silver-pink.webp",
      "id": "EXAMPLEID0000145",
      "journalLink": "@UUID[Compendium.dnd5e.tables.RollTable.EXAMPLEID0000145]{Sentient Magic Items Communication}",
      "name": "Sentient Magic Items Communication",
      "package": "dnd5e.tables",
      "packageName": "Tables (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Tables (SRD)",
      "uuid": "Compendium.dnd5e.tables.RollTable.EXAMPLEID0000145"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Shortsword of Life Stealing",
      "icon": "icons/weapons/swords/sword-guard-worn.webp",
      "id": "EXAMPLEID0000146",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000146]{Shortsword of Life Stealing}",
      "name": "Shortsword of Life Stealing",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000146"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Speak with Beasts and Plants",
      "icon": "icons/commodities/currency/coin-engraved-sun-smile-copper.webp",
      "id": "EXAMPLEID0000147",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000147]{Speak with Beasts and Plants}",
      "name": "Speak with Beasts and Plants",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000147"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Sphere of Annihilation Interaction Results",
      "icon": "icons/magic/unholy/orb-glowing-purple.webp",
      "id": "EXAMPLEID0000148",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000148]{Sphere of Annihilation Interaction Results}",
      "name": "Sphere of Annihilation Interaction Results",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000148"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Splint Armor of Resistance",
      "icon": "icons/equipment/chest/breastplate-layered-steel.webp",
      "id": "EXAMPLEID0000149",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000149]{Splint Armor of Resistance}",
      "name": "Splint Armor of Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000149"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Steadfast",
      "icon": "icons/magic/defensive/illusion-evasion-echo-purple.webp",
      "id": "EXAMPLEID0000150",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000150]{Steadfast}",
      "name": "Steadfast",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000150"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Stirge Roosts",
      "icon": "icons/environment/settlement/city-night.webp",
      "id": "EXAMPLEID0000151",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000151]{Stirge Roosts}",
      "name": "Stirge Roosts",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000151"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Stone of Good Luck (Luckstone)",
      "icon": "icons/commodities/gems/gem-rough-rectangle-red.webp",
      "id": "EXAMPLEID0000152",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000152]{Stone of Good Luck (Luckstone)}",
      "name": "Stone of Good Luck (Luckstone)",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000152"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Stone of Good Luck (Luckstone)",
      "icon": "icons/commodities/gems/gem-rough-rectangle-red.webp",
      "id": "EXAMPLEID0000153",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000153]{Stone of Good Luck (Luckstone)}",
      "name": "Stone of Good Luck (Luckstone)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000153"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Studded Leather Armor of Resistance",
      "icon": "icons/equipment/chest/breastplate-rivited-red.webp",
      "id": "EXAMPLEID0000154",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000154]{Studded Leather Armor of Resistance}",
      "name": "Studded Leather Armor of Resistance",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000154"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Sunlight Sensitivity",
      "icon": "icons/magic/light/explosion-star-glow-blue-purple.webp",
      "id": "EXAMPLEID0000155",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000155]{Sunlight Sensitivity}",
      "name": "Sunlight Sensitivity",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000155"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Thieves&#39; Cant",
      "icon": "icons/sundries/documents/document-torn-diagram-tan.webp",
      "id": "EXAMPLEID0000156",
      "journalLink": "@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000156]{Thieves' Cant}",
      "name": "Thieves' Cant",
      "package": "dnd5e.classfeatures",
      "packageName": "Class & Subclass Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Class & Subclass Features (SRD)",
      "uuid": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000156"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Thieves&#39; Cant",
      "icon": "icons/sundries/documents/document-symbol-eye.webp",
      "id": "EXAMPLEID0000157",
      "journalLink": "@UUID[Compendium.dnd5e.classes24.Item.EXAMPLEID0000157]{Thieves' Cant}",
      "name": "Thieves' Cant",
      "package": "dnd5e.classes24",
      "packageName": "Character Classes",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Character Classes",
      "uuid": "Compendium.dnd5e.classes24.Item.EXAMPLEID0000157"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Thieves&#39; Tools",
      "icon": "icons/tools/hand/lockpicks-steel-grey.webp",
      "id": "EXAMPLEID0000158",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000158]{Thieves' Tools}",
      "name": "Thieves' Tools",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000158"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Thieves&#39; Tools",
      "icon": "icons/tools/hand/lockpicks-steel-grey.webp",
      "id": "EXAMPLEID0000159",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000159]{Thieves' Tools}",
      "name": "Thieves' Tools",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000159"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Thunderous Greatclub",
      "icon": "icons/weapons/clubs/club-spiked-glowing.webp",
      "id": "EXAMPLEID0000160",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000160]{Thunderous Greatclub}",
      "name": "Thunderous Greatclub",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000160"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Time Stop",
      "icon": "icons/magic/time/clock-stopwatch-white-blue.webp",
      "id": "EXAMPLEID0000161",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000161]{Time Stop}",
      "name": "Time Stop",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000161"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Time Stop",
      "icon": "icons/magic/time/hourglass-yellow-green.webp",
      "id": "EXAMPLEID0000162",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000162]{Time Stop}",
      "name": "Time Stop",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000162"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Tinker&#39;s Tools",
      "icon": "icons/commodities/cloth/thread-spindle-white-needle.webp",
      "id": "EXAMPLEID0000163",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000163]{Tinker's Tools}",
      "name": "Tinker's Tools",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000163"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Tinker&#39;s Tools",
      "icon": "icons/commodities/cloth/thread-spindle-white-needle.webp",
      "id": "EXAMPLEID0000164",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000164]{Tinker's Tools}",
      "name": "Tinker's Tools",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "tool",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000164"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Tome of Understanding",
      "icon": "icons/sundries/books/book-turquoise-moon.webp",
      "id": "EXAMPLEID0000165",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000165]{Tome of Understanding}",
      "name": "Tome of Understanding",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000165"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Tome of Understanding",
      "icon": "icons/sundries/books/book-turquoise-moon.webp",
      "id": "EXAMPLEID0000166",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000166]{Tome of Understanding}",
      "name": "Tome of Understanding",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000166"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Traveler&#39;s Clothes",
      "icon": "icons/equipment/back/cloak-brown-collared-fur-white-tied.webp",
      "id": "EXAMPLEID0000167",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000167]{Traveler's Clothes}",
      "name": "Traveler's Clothes",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "equipment",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000167"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Tree Stride",
      "icon": "icons/magic/nature/leaf-glow-maple-orange-purple.webp",
      "id": "EXAMPLEID0000168",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000168]{Tree Stride}",
      "name": "Tree Stride",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000168"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Tree Stride",
      "icon": "icons/magic/nature/tree-spirit-green.webp",
      "id": "EXAMPLEID0000169",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000169]{Tree Stride}",
      "name": "Tree Stride",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000169"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Tree Stride",
      "icon": "icons/magic/nature/tree-spirit-blue.webp",
      "id": "EXAMPLEID0000170",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000170]{Tree Stride}",
      "name": "Tree Stride",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000170"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "True Resurrection",
      "icon": "icons/magic/life/heart-cross-strong-flame-blue.webp",
      "id": "EXAMPLEID0000171",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000171]{True Resurrection}",
      "name": "True Resurrection",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000171"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "True Resurrection",
      "icon": "icons/magic/life/ankh-gold-blue.webp",
      "id": "EXAMPLEID0000172",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000172]{True Resurrection}",
      "name": "True Resurrection",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000172"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "True Strike",
      "icon": "icons/magic/fire/dagger-rune-enchant-blue-gray.webp",
      "id": "EXAMPLEID0000173",
      "journalLink": "@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000173]{True Strike}",
      "name": "True Strike",
      "package": "dnd5e.spells",
      "packageName": "Spells (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells (SRD)",
      "uuid": "Compendium.dnd5e.spells.Item.EXAMPLEID0000173"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "True Strike",
      "icon": "icons/magic/unholy/hand-weapon-glow-black-green.webp",
      "id": "EXAMPLEID0000174",
      "journalLink": "@UUID[Compendium.dnd5e.spells24.Item.EXAMPLEID0000174]{True Strike}",
      "name": "True Strike",
      "package": "dnd5e.spells24",
      "packageName": "Spells",
      "resultType": "CompendiumEntity",
      "subType": "spell",
      "tagline": "Spells",
      "uuid": "Compendium.dnd5e.spells24.Item.EXAMPLEID0000174"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Turn Resistance",
      "icon": "icons/magic/fire/flame-burning-creature-skeleton.webp",
      "id": "EXAMPLEID0000175",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000175]{Turn Resistance}",
      "name": "Turn Resistance",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000175"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Two-Person Tent",
      "icon": "icons/environment/wilderness/camp-improvised.webp",
      "id": "EXAMPLEID0000176",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000176]{Two-Person Tent}",
      "name": "Two-Person Tent",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "loot",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000176"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Vicious Quarterstaff",
      "icon": "icons/weapons/maces/mace-round-steel.webp",
      "id": "EXAMPLEID0000177",
      "journalLink": "@UUID[Compendium.dnd5e.items.Item.EXAMPLEID0000177]{Vicious Quarterstaff}",
      "name": "Vicious Quarterstaff",
      "package": "dnd5e.items",
      "packageName": "Items (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "weapon",
      "tagline": "Items (SRD)",
      "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000177"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Voice of the Chain Master",
      "icon": "icons/creatures/mammals/humanoid-cat-skulking-teal.webp",
      "id": "EXAMPLEID0000178",
      "journalLink": "@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000178]{Voice of the Chain Master}",
      "name": "Voice of the Chain Master",
      "package": "dnd5e.classfeatures",
      "packageName": "Class & Subclass Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Class & Subclass Features (SRD)",
      "uuid": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000178"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Water Susceptibility",
      "icon": "icons/magic/water/pseudopod-swirl-blue.webp",
      "id": "EXAMPLEID0000179",
      "journalLink": "@UUID[Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000179]{Water Susceptibility}",
      "name": "Water Susceptibility",
      "package": "dnd5e.monsterfeatures",
      "packageName": "Monster Features (SRD)",
      "resultType": "CompendiumEntity",
      "subType": "feat",
      "tagline": "Monster Features (SRD)",
      "uuid": "Compendium.dnd5e.monsterfeatures.Item.EXAMPLEID0000179"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Water, fresh (Pint)",
      "icon": "icons/magic/water/water-drop-swirl-blue.webp",
      "id": "EXAMPLEID0000180",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000180]{Water, fresh (Pint)}",
      "name": "Water, fresh (Pint)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000180"
    },
    {
      "documentType": "Item",
      "folder": null,
      "formattedMatch": "Water, salt (Pint)",
      "icon": "icons/sundries/survival/waterskin-leather-brown.webp",
      "id": "EXAMPLEID0000181",
      "journalLink": "@UUID[Compendium.dnd5e.equipment24.Item.EXAMPLEID0000181]{Water, salt (Pint)}",
      "name": "Water, salt (Pint)",
      "package": "dnd5e.equipment24",
      "packageName": "Equipment",
      "resultType": "CompendiumEntity",
      "subType": "consumable",
      "tagline": "Equipment",
      "uuid": "Compendium.dnd5e.equipment24.Item.EXAMPLEID0000181"
    },
    {
      "documentType": "RollTable",
      "folder": null,
      "formattedMatch": "Wraith Manifestations",
      "icon": "icons/magic/death/skull-energy-light-purple.webp",
      "id": "EXAMPLEID0000182",
      "journalLink": "@UUID[Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000182]{Wraith Manifestations}",
      "name": "Wraith Manifestations",
      "package": "dnd5e.tables24",
      "packageName": "Roll Tables",
      "resultType": "CompendiumEntity",
      "subType": "",
      "tagline": "Roll Tables",
      "uuid": "Compendium.dnd5e.tables24.RollTable.EXAMPLEID0000182"
    }
  ],
  "type": "search-result"
}
```

### chat-event

Received chat-event via WS subscription

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "type": "chat-event",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'chat-event-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"type":"chat-event","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "type": "chat-event",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'chat-event-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "data": {
    "data": {
      "data": {
        "author": {
          "id": "EXAMPLEID0000001",
          "name": "Gamemaster"
        },
        "blind": false,
        "content": "WS chat-event test",
        "flags": {
          "foundryvtt-simple-calendar": {
            "sc-timestamps": {
              "id": "default",
              "timestamp": 1735689634
            }
          }
        },
        "flavor": "",
        "id": "EXAMPLEID0000002",
        "isRoll": false,
        "rolls": [],
        "speaker": {
          "actor": null,
          "scene": null,
          "token": null
        },
        "style": 0,
        "timestamp": 1735689634000,
        "type": "base",
        "uuid": "ChatMessage.EXAMPLEID0000002",
        "whisper": []
      },
      "eventType": "create"
    },
    "type": "chat-event"
  },
  "event": "chat-create",
  "type": "chat-event"
}
```

### roll-event

Received roll-event via WS subscription

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "type": "roll-event",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'roll-event-result') {
    console.log(data);
  }
};
```

</TabItem>
<TabItem value="python" label="Python">

```python
import asyncio
import websockets
import json

async def main():
    uri = 'ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps({"type":"roll-event","requestId":"unique-id"}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import WebSocket from 'ws';

const ws = new WebSocket('ws://localhost:3010/ws/api?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify({
      "type": "roll-event",
      "requestId": "unique-id"
    }));
  }
  if (data.type === 'roll-event-result') {
    console.log(data);
  }
});
```

</TabItem>
</Tabs>

#### Response

```json
{
  "data": {
    "data": {
      "blind": false,
      "dice": [
        {
          "faces": 6,
          "results": [
            {
              "active": true,
              "result": 5
            }
          ]
        }
      ],
      "flavor": "WS roll-event test",
      "formula": "1d6",
      "id": "EXAMPLEID0000001",
      "isCritical": false,
      "isFumble": false,
      "messageId": "EXAMPLEID0000001",
      "rollMode": "public",
      "rollTotal": 5,
      "speaker": {
        "actor": null,
        "scene": null,
        "token": null
      },
      "timestamp": 1735689634000,
      "user": {
        "id": "EXAMPLEID0000002",
        "name": "Gamemaster"
      },
      "whisper": []
    },
    "type": "roll-data"
  },
  "type": "roll-event"
}
```

