---
id: cross-world-modules
title: Building Cross-World Foundry Modules
sidebar_position: 9
---

# Building Cross-World Foundry Modules

This guide is for Foundry modules that interact with **other Foundry worlds**. Examples: transfers of entities, folder syncs, user creation, and economy updates.

An HTTP API key in your module settings defeats the security model of the relay in three ways:

1. The key must live somewhere in Foundry. Every Foundry-side storage mechanism **broadcasts to every connected client, including non-GM players**. This includes world settings, user flags, and document flags with restricted ownership. The key leaks the moment any player opens the browser console.
2. A single HTTP API key gives access to ALL worlds of the user at once. A theft from one Foundry world gives access to every world that the user paired.
3. The key has no per-action gating. An integration with an accidental `execute-js` scope can run arbitrary code in your world.

The relay gives you a better way: the **WS tunnel through `module.api.remoteRequest`**.

## The architectural rule

> Foundry modules never hold HTTP API credentials. They use their existing connection token (WS-only, client-scope localStorage). They ask the relay to invoke actions on other worlds through WebSocket messages. The allowed targets and the scopes of the source world bound the cross-world authority.

## How it works

1. The user pairs each of their Foundry worlds with the relay normally. Each pairing produces a `clientId` and a connection token. The connection token lives in the `localStorage` of that browser.
2. When generating the pair code in the dashboard, the user can optionally enable cross-world capabilities:
   - **Allowed target clients**: which other worlds this browser may interact with
   - **Remote scopes**: which actions this world can use (`entity:write`, `user:write`, `file:write`, etc.)

   The relay stores these two lists for the world, not for one token. Each browser that is paired to the world uses the same lists.
3. From a Foundry module, you call `module.api.remoteRequest(targetClientId, action, payload)`.
4. The relay makes sure that the cross-world settings of your world cover the action and the target. It then forwards the action to the WebSocket connection of the target world.
5. The target world processes the action with its existing handlers. This is the same code as an HTTP call. The target world then returns a response.
6. The relay routes the response back to your module as a `remote-response` message, which resolves your Promise.

The target world can be offline and have its `KnownClients.autoStartOnRemoteRequest` toggle enabled. In that case, the relay can start a headless ChromeDP session for the target immediately.

## Calling the API

```javascript
const restApi = game.modules.get("foundry-rest-api");
if (!restApi?.active) {
  ui.notifications.error("Foundry REST API module is not installed or active");
  return;
}

try {
  // Create an actor on another world
  const actorResult = await restApi.api.remoteRequest(
    "fvtt_target_world_id",
    "create",
    {
      entityType: "Actor",
      data: { name: "Alice", type: "character", /* ... */ },
    }
  );

  // Create a user with a specific password on another world
  const userResult = await restApi.api.remoteRequest(
    "fvtt_target_world_id",
    "create-user",
    {
      name: "Alice",
      role: 1, // 1 = Player, 2 = Trusted, 3 = Assistant GM, 4 = GM
      password: "secret-password",
    }
  );

  // Upload a file to another world
  const uploadResult = await restApi.api.remoteRequest(
    "fvtt_target_world_id",
    "upload-file",
    {
      path: "worlds/myworld/assets",
      filename: "portrait.png",
      fileData: "data:image/png;base64,iVBORw0KGgo...",
    }
  );

  // Get a folder structure
  const structure = await restApi.api.remoteRequest(
    "fvtt_target_world_id",
    "structure",
    { types: ["Actor", "Item"] }
  );
} catch (err) {
  ui.notifications.error(`Cross-world request failed: ${err.message}`);
}
```

## API reference

### `module.api.remoteRequest(targetClientId, action, payload?, opts?)`

**Parameters:**

- `targetClientId` (string): the opaque clientId of the target Foundry world. The Connections page of the dashboard shows the clientId of each world. In the target world, `game.settings.get("foundry-rest-api", "clientId")` gives it too. A world cannot send a remote request to itself.
- `action` (string): the action to invoke on the target. See [Action reference](#action-reference) below.
- `payload` (object, optional): action-specific parameters. For most actions this is the same shape as the request body of the equivalent HTTP endpoint.
- `opts` (object, optional):
  - `autoStartIfOffline` (boolean, default `true`): if the target is offline, ask the relay to attempt a headless auto-start. The `autoStartOnRemoteRequest` setting of the target must be enabled in the dashboard.
  - `timeoutMs` (number, default `60000`): how long to wait for the response of the target before a timeout error.

**Returns:** a Promise that resolves with the response data of the target, or rejects with an `Error` that describes the failure.

**Throws** (rejection reasons):
- `target "{clientId}" not in allowed clients for this world` - the `allowedTargetClients` list of the source world does not include the target. Open the Connections page of the dashboard and edit the **Cross-world** settings of the source world.
- `scope "{scope}" not granted to source world` - the source world does not have the required scope in its `remoteScopes`. Edit the **Cross-world** settings of the source world in the dashboard.
- `action "{action}" is not exposed via remote-request` - the action is not in the `ActionToScopeRequired` map of the relay. Likely a typo in your action string.
- `target offline; set autoStartIfOffline:true to start a headless session` - the target is offline, and `autoStartIfOffline` was false.
- `target offline; auto-start not enabled for this clientId` - the target is offline, and `autoStartOnRemoteRequest` on the target is disabled.
- `target offline; headless worker not available on this instance` - `autoStartIfOffline` was true, but the relay instance does not have headless support enabled.
- `remote-request timed out after {timeoutMs}ms` - the module got no answer within `timeoutMs`.
- `request timed out` - the relay got no answer from the target.
- `too many remote requests in flight (limit 100); try again shortly` - the relay works on at most 100 remote requests of one source world at the same time. Wait for some of your calls to end, then send the call again.
- `target not owned by source account` - the target clientId is not a world of your relay account.
- `cannot send a remote request to the source world itself` - the target is the world that sent the request.

## Action reference

The relay maps each action to a required scope. The user generates a pair code with cross-world capability. They must enable the scopes for the actions that your module needs.

| Required scope | Actions | Notes |
|---|---|---|
| `entity:read` | `get`, `tables`, `get-table`, `get-table-results`, `list-compendiums`, `get-compendium-document`, `get-ownership`, `filter-documents`, `get-compendium-index`, `actor-summary`, `journal-pages-get`, `journal-page-get`, `entity`, `selected`, `players` |  |
| `entity:write` | `create`, `update`, `delete`, `give`, `remove`, `add-item`, `add-resource`, `decrease`, `increase`, `kill`, `create-table`, `update-table`, `delete-table`, `reset-table`, `set-ownership`, `clear-ownership`, `rebuild-compendium-index`, `journal-page-create`, `journal-page-update`, `journal-page-delete`, `journal-pages-reorder`, `modify-hp`, `apply-patch` |  |
| `search` | `search` |  |
| `roll:read` | `rolls`, `last-roll`, `roll-request-status` |  |
| `roll:execute` | `roll`, `roll-table`, `roll-request-create` |  |
| `chat:read` | `chat-messages`, `export-chat` |  |
| `chat:write` | `chat-send`, `chat-delete`, `chat-flush` |  |
| `encounter:read` | `encounters` |  |
| `encounter:manage` | `start-encounter`, `next-turn`, `next-round`, `last-turn`, `last-round`, `end-encounter`, `add-to-encounter`, `remove-from-encounter`, `update-initiative`, `reroll-initiative` |  |
| `macro:list` | `macros` |  |
| `macro:execute` | `macro-execute` | The target world must turn on **Allow Macro Execution** |
| `macro:write` | `create-macro`, `update-macro`, `delete-macro` | The target world must turn on **Allow Macro Creation/Editing** |
| `scene:read` | `get-scene`, `scene-screenshot`, `scene-raw-image` |  |
| `scene:write` | `create-scene`, `update-scene`, `delete-scene`, `switch-scene` |  |
| `user:read` | `get-users`, `get-user` |  |
| `user:write` | `create-user`, `update-user`, `delete-user` |  |
| `file:read` | `file-system`, `download-file` |  |
| `file:write` | `upload-file` |  |
| `structure:write` | `create-folder`, `delete-folder` |  |
| `structure:read` | `structure`, `get-folder`, `contents` |  |
| `sheet:read` | `sheet-screenshot` |  |
| `playlist:control` | `get-playlists`, `playlist-play`, `playlist-stop`, `playlist-next`, `playlist-volume`, `play-sound`, `stop-sound` |  |
| `world:info` | `world-info`, `server-url`, `get-time` |  |
| `environment:export` | `environment-export` |  |
| `canvas:read` | `get-canvas-documents`, `get-targets`, `measure-distance` |  |
| `canvas:write` | `create-canvas-document`, `update-canvas-document`, `delete-canvas-document`, `move-token`, `set-targets`, `clear-targets`, `set-door-state`, `trigger-ping`, `reset-fog`, `fog-reveal`, `fog-hide`, `spawn-token`, `select` |  |
| `execute-js` | `execute-js` | Runs any JavaScript with GM rights. The target world must turn on **Allow Execute JavaScript** |
| `world:control` | `advance-time`, `set-time`, `set-time-date`, `advance-time-to`, `pause-game`, `resume-game` |  |
| `player:interact` | `player-prompt-create`, `player-prompt-status`, `show-image` |  |
| `effects:read` | `get-effects`, `get-status-effects` |  |
| `effects:write` | `add-effect`, `remove-effect` |  |
| `dnd5e:read` | `get-actor-details`, `get-concentration` |  |
| `dnd5e:write` | `modify-item-charges`, `use-ability`, `use-feature`, `use-spell`, `use-item`, `short-rest`, `long-rest`, `skill-check`, `ability-save`, `ability-check`, `death-save`, `modify-experience`, `break-concentration`, `concentration-save`, `equip-item`, `attune-item`, `transfer-currency`, `modify-currency`, `prepare-spell` |  |

This table comes from `ActionToScopeRequired` in `go-relay/internal/model/scopes.go`. The relay refuses an action that is not in that map. If your module needs an action that is not listed, file an issue.

## Limitations

### Source world must be connected

The **module of the source world starts** every cross-world `remote-request` call. That module must be connected to the relay. If no GM is logged into the source world with the module active, the call never reaches the relay.

In practice, your module code runs in the Foundry game session of the source world. A GM is present there and the module is active. The request flows from there through the relay to the target world. The source side is always online by definition when your module code executes.

Cross-world actions can also start without a live GM in either world. For this, call the HTTP API directly from a backend system with a scoped API key. That approach does not need a connected source module.

### Target world

The **target world** does not need to have a GM online. The dashboard can enable `autoStartOnRemoteRequest` for the target client. If the relay also has headless support, it starts a headless session to handle the request. See [Why headless auto-start matters](#why-headless-auto-start-matters) below.

### One connection per world

The relay allows only one WebSocket connection per world at a time. The rule is first-come, first-serve: the first full GM (role 4, not Assistant GM) whose browser connects holds the slot. The relay rejects a second connection for the same `clientId` from another machine with close code `4004 DuplicateConnection`. So cross-world requests from World A always land on exactly one GM client in World B. There is no risk of duplicate processing.

---

## Configuring permissions

Cross-world capability is opt-in. The user sets it for the source world, at pair time or later with the **Cross-world** button of that world on the Connections page of the dashboard. The user chooses:

1. **Which target clients** the world may invoke `remote-request` against (multi-select from their other paired worlds)
2. **Which scopes** the world holds for those operations (checkbox grid)

Example: a user builds a character transfer flow between World A and World B. They pair their World A browser with `allowedTargetClients = ["fvtt_world_b"]` and `remoteScopes = ["entity:read", "entity:write", "user:read", "user:write", "file:write", "structure:read", "structure:write"]`.

## Why headless auto-start matters

Take this transfer use case: a GM in World A wants to send an actor to World B. No GM is logged into World B at that moment. Without auto-start, the transfer fails.

With auto-start enabled on the Known Client row of World B, the relay does these steps:

1. Receive the `remote-request` from the module of World A
2. Detect that World B is offline
3. Look up the stored Foundry credentials of the user for World B
4. Spawn a ChromeDP headless session, log into World B as the configured user
5. If Foundry sits on the setup/world-list screen, launch the world. Use the optional **World** field of the credential (a world title or id) if set. If it is not set, use the world that this Known Client last connected as
6. Wait for the headless module to connect to the relay
7. Forward the action to the now-connected headless module
8. Return the response to the module of World A
9. Stop the headless session after a configurable idle timeout

This is fully relay-managed. The source module does not need to know how to start headless sessions or manage credentials.

> Set the **World** field on a stored credential (Foundry Credentials page) when its Foundry server hosts more than one world. Auto-start then launches the right one. Leave it blank to let the relay reuse the world that the connection last ran under.

## Security implications

A connection token with cross-world capability is more sensitive than a normal one. Its blast radius is still bounded:

- **What it can do**: invoke the explicitly-granted scopes against the explicitly-granted target clients. Nothing else.
- **What it cannot do**: work as an HTTP API key, modify other tokens, or regenerate the relay key. It also cannot reach clients outside its `allowedTargetClients` list.
- **Where it lives**: the same place as a normal connection token - client-scope localStorage in the browser the user paired. Players cannot read it.
- **If it leaks**: revoke the specific connection token from the dashboard. The broadcast-disconnect machinery of the relay propagates the revocation across all relay instances. It also closes any session that uses that token immediately.
- **Audit trail**: `RemoteRequestLogs` records every cross-world `remote-request` (`GET /auth/remote-request-logs` from the dashboard) with source token, target client, action, source IP, and outcome.
