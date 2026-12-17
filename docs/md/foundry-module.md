---
id: foundry-module
title: Foundry VTT Module Setup
sidebar_position: 3
---

# Foundry VTT Module Setup

The Foundry VTT REST API module is the counterpart to the relay server, running inside your Foundry VTT world. It connects to the relay over a WebSocket and makes your world data available through the API.

## Installation

1. Open the Foundry VTT setup screen.
2. Navigate to the **Add-on Modules** tab.
3. Click **Install Module**.
4. In the **Manifest URL** field, paste:
   ```
   https://github.com/ThreeHats/foundryvtt-rest-api/releases/latest/download/module.json
   ```
5. Click **Install**.

Once installed, enable the module within your desired world.

## First-time pairing

Each GM pairs each world one time in each browser. After you copy a world or change its folder name, pair it again. The connection token lives in the localStorage of that browser. Non-GM players never see it.

### Steps

1. **Open the Connection menu** in Foundry as a Gamemaster:
   - **Configure Settings** → **Foundry REST API** → **REST API Connection** → **Manage Connection**.
   - The dialog shows the pairing status and the relay URL.

2. **Set the relay URL** (one time, world setting):
   - For the public relay: `wss://foundryrestapi.com`. This is the default, thus you can go to step 3.
   - For a relay that you host: click **Edit URL** and enter the URL, for example `ws://localhost:3010`, `ws://192.168.1.42:3010` or `wss://your-relay-domain.example`.
   - The URL must start with `ws://` or `wss://`. The module accepts `ws://` only for a local or private address. [Connect Foundry to your relay](./installation#connect-foundry-to-your-relay) gives the rules.

3. **Pair your browser.** You have two options:

   **Option A: Pair (recommended):**
   - Click **Pair**.
   - A new tab opens the pairing page of your relay dashboard.
   - Log in if the dashboard asks, then click **Approve Pairing**.
   - Go back to Foundry. The module stores the token and asks you to reload.

   **Option B: Enter Code:**
   - Log in to the relay dashboard.
   - Open the **Connections** page and click **Generate Pairing Code**.
   - A 6-character code shows. It is not case-sensitive, and it expires in 10 minutes.
   - Go back to Foundry and click **Enter Code**. Paste the code and click **Connect**.

4. **Reload Foundry**. The module connects automatically on every subsequent load from this browser.

### Pairing additional GMs

If a second GM joins the same world, the module detects a paired world. The `clientId` is in world settings, but this browser does not have a token yet. The init wizard will:

1. Probe the `/api/clients/:id/active` endpoint of the relay to see if another GM is currently connected.
2. **If yes** (another GM holds the slot), the module shows a passive info notification and stays silent.
3. **If no** (slot is free), the module shows a **REST API - Pair** prompt. Click **Pair** to open the Connection dialog.

To pair the second browser, the account owner clicks **+ Add Browser** in the row of the world on the **Connections** page of the dashboard. The code is bound to the existing `clientId`. The second browser then pairs into the same world and does not create a new world entry.

### Per-user dismissal of the prompt

Each GM can dismiss the pairing prompt independently. A click on **Don't Ask Again** sets a per-user flag that affects only that GM. Other GMs in the same world still see the prompt.

## Configuration reference

The module settings (Game Settings → Configure Settings → Foundry REST API):

- **Custom Client Name** (world setting): Optional human-readable name for this Foundry world in the world lists of the dashboard.
- **Log Level** (world setting): Module log verbosity: Debug, Info, Warn or Error (default: Warn).
- **Ping Interval (seconds)** (world setting): WebSocket keepalive interval in seconds (default: `30`).
- **Max Reconnect Attempts** (world setting): Maximum auto-reconnect attempts after a disconnect (default: `20`).
- **Reconnect Base Delay (ms)** (world setting): Initial delay before reconnect, doubles with each attempt (default: `1000`ms).
- **Code Execution Permission Level** (world setting): Minimum Foundry user role required for `execute-js` (default: Game Master).
- **Allow Execute JavaScript** (world setting): Enable the API to run arbitrary JavaScript via `POST /execute-js`. Disabled by default.
- **Allow Macro Execution** (world setting): Enable the API to run macros via `POST /macro/{uuid}/execute`. Disabled by default.
- **Allow Macro Creation/Editing** (world setting): Enable the API to create, update, or delete macros. Disabled by default. A malicious caller could plant code for later execution, so enable this only if you trust all API key holders.
- **Notify on Execute JS** (world setting): Show an in-Foundry GM chat whisper whenever the API runs execute-js. Default on. Disable if a trusted integration calls this frequently and the notifications become noise. You control Discord and email notifications separately in the relay dashboard.
- **Notify on Macro Execute** (world setting): Show an in-Foundry GM chat whisper whenever the API runs a macro. Default on. Same rationale as above.
- **REST API Connection menu**: opens the unified pair/unpair/edit-URL dialog. GM-restricted.

These settings are **not in the regular UI**. The Connection menu manages them, or they are credentials:

- **WebSocket Relay URL** (world, hidden): managed via the Connection menu.
- **Client ID** (world, hidden): non-secret opaque ID set by the pairing flow.
- **Paired Relay URL** (world, hidden): the relay URL from the pairing.
- **World Pairings** (CLIENT scope, browser localStorage, hidden): the connection token and the relay URL of each world that this browser paired. The tokens are secret and Foundry never broadcasts them. The module sends a token only to the relay URL stored with it.
- **Connection Token** and **Token Relay URL** (CLIENT scope, hidden): the one pairing that module 4.0.0 and earlier stored. The module uses it for a world that has no entry in World Pairings.

## URL pinning

When you pair the world, the module records the relay URL it paired against. If the `wsRelayUrl` setting changes later (for example, from another module or the console), the module does not connect and shows a warning. Pair again, or restore the previous URL. This prevents a malicious script from silently redirecting your Foundry world to an attacker-controlled relay.

## Sensitive setting change notifications

The module hooks `createSetting` and `updateSetting`. It fires a chat-whisper to all active GMs whenever one of these settings changes:

- `wsRelayUrl`, `pairedRelayUrl`, `clientId`, `serverFingerprint`
- `allowExecuteJs`, `allowMacroExecute`, `allowMacroWrite`
- `codeExecutionPermission`
- `notifyOnExecuteJs`, `notifyOnMacroExecute`

The module also calls `notifyRelay()` on each change, which the relay dispatches to your configured destinations (Discord webhook or email).

## execute-js / macro-execute gating

By default the module refuses `POST /execute-js`, `POST /macro/{uuid}/execute`, and each create, update or delete of a macro. They are **disabled at the world level**. To enable them:

1. Open Game Settings → Configure Settings → Foundry REST API.
2. Toggle **Allow Execute JavaScript**, **Allow Macro Execution**, or **Allow Macro Creation/Editing**.

Two independent notification layers fire on each invocation:
- **Relay** - dispatches to your configured Discord webhook or email. The per-account, per-API-key, and per-world notification settings in the relay dashboard control this. Always fires regardless of module settings.
- **Module** - whispers active GMs in-Foundry with a script preview or macro name. Controlled by the **Notify on Execute JS** / **Notify on Macro Execute** module settings (both default on). Disable these if a trusted integration runs them frequently and the in-Foundry notifications become noise.

## Single connection per world

The relay enforces **one WebSocket connection per world at a time**. The module uses **first-come, first-serve** logic. The first full GM (role 4, not Assistant GM) whose browser connects to the relay holds the slot. Other GMs who try to connect receive close code `4004 DuplicateConnection` and wait silently - no error, no notification. When the connected GM leaves the world, Foundry fires the `userConnected` hook with `connected` set to false. Each idle full GM then tries to claim the slot.

The slot holder depends on who was already online and connected when the world loaded. No ranking or sorting applies. The slot holder can log out of Foundry while another GM is already in the world. The module of that second GM then tries to connect and becomes the new slot holder automatically.

There is no way to have two browsers from the same world simultaneously connected to the relay. Plan your workflows accordingly - the browser of only one GM holds the relay connection at a time.

## A hidden tab and a long idle time

The module runs in the browser tab of the GM who holds the connection. Thus the connection depends on what the browser does with that tab.

### What a browser does to a tab that you cannot see

A browser such as Chrome saves power on a tab that is in the background, minimized, or behind a different window:

- It slows the timers of the page. A timer runs one time each second at most. After some minutes, it can run only one time each minute.
- It stops the animation frames. The Foundry canvas then does not draw.
- It can discard the tab to save memory. The page is then gone until you open the tab again.

A computer that sleeps, or a change of network, can also break the connection while the page shows it as open.

### What the module does

- The relay sends a ping to the module each 20 seconds. The browser answers it with no page script, thus a slow timer does not close the connection.
- When the connection closes, the module connects again. The delay starts at 1 second and doubles to a maximum of 30 seconds. After 20 attempts, the module tries one time each 5 minutes. These delays use timers, thus they are longer in a hidden tab.
- The module starts a new connection only after the browser reports that the old one is closed. After a sleep or a network change, that report can come late.

### What you see

- Foundry shows `REST API: Disconnected from the relay (code <number>).` or `REST API: No connection to <relay>. Retrying.` When the module connects again, it shows `REST API: Connected to <relay>.`
- The world changes between online and offline in the dashboard, and API requests for the world fail while it is offline.
- A request that needs the canvas to draw, for example a scene image, can be slow or can end with a timeout.
- After a tab discard, the world stays offline until you open the tab again.

### What to do

- Keep the Foundry tab visible. Put it in its own window, and do not minimize that window.
- If your browser has a setting that keeps a site active (Memory Saver in Chrome, sleeping tabs in Edge), add the address of Foundry to it.
- If the world stays offline after the computer wakes up, reload the Foundry tab.
- For a world that must stay online with no person at the computer, use a [headless session](./headless-sessions). The relay then runs the browser, and it starts that browser with the background limits off.

## What if I see "REST API: Connected through another GM's browser."?

This message is expected when the world is already paired and another GM holds the relay connection slot. Only one connection per world at a time. To take over, the other GM must close their browser or unpair. Your browser can then pair and become the active connection.

## What if I see "The relay URL does not match the relay this browser paired with"?

The URL pinning check fired. The relay URL setting differs from the URL that you paired against. Either:

1. The change was intentional → open the **REST API Connection** menu and re-pair (**Pair** or **Enter Code**). Completing pairing updates the pinned URL to the current one.
2. The change was not authorized → investigate. A module or script modified your `wsRelayUrl` setting.

## Using the module API from other modules

The REST API module exposes a public API through the standard Foundry convention (`game.modules.get(id).api`). Any other module can use it after the `init` hook:

```js
const restApi = game.modules.get("foundry-rest-api");
if (!restApi?.active) return; // not installed or not enabled
```

### Available methods

#### `api.search(query, filter?)`

Searches world entities with the built-in search index of the module. Same data as the `/search` HTTP endpoint.

```js
// Search all entity types
const results = await restApi.api.search("goblin");

// Filter to a specific type
const swords = await restApi.api.search("sword", "type:Item");
```

Returns an array of matching entity objects. The index builds automatically on `ready`. A call to `search()` before the build completes starts a build automatically.


#### `api.getWebSocketManager()`

Returns the `WebSocketManager` of this browser, or `null` if this browser is not paired. Call `isConnected()` on it to see if the connection is open. Useful for registering custom message handlers or checking connection state.

```js
const wsm = restApi.api.getWebSocketManager();
if (wsm?.isConnected()) {
  wsm.onMessageType("my-custom-event", (data, ctx) => {
    console.log("Received:", data);
  });
}
```

#### `api.openConnectionDialog()`

Programmatically opens the pairing/connection dialog. Handy if your module detects that the REST API is not connected and wants to prompt the GM to pair.

```js
restApi.api.openConnectionDialog();
```

#### `api.remoteRequest(targetClientId, action, payload?, opts?)`

Invokes an action on **another Foundry world** via the WebSocket tunnel. See [Building Cross-World Foundry Modules](./cross-world-modules) for the full guide - this method requires cross-world permissions configured.

```js
const result = await restApi.api.remoteRequest(
  "fvtt_other_world",
  "get",
  { uuid: "Actor.abc123" }
);
```

## I want to write a module that interacts with OTHER Foundry worlds

See [Building Cross-World Foundry Modules](./cross-world-modules). The short version: never put an HTTP API key in your module. Use `module.api.remoteRequest(targetClientId, action, payload)` instead - it goes through the WebSocket tunnel, has per-token cross-world permissions configured, and supports headless auto-start for offline targets.
