---
id: authentication
title: Authentication & Security Model
sidebar_position: 5
---

# Authentication & Security Model

The Foundry REST API uses **three credential types**, each with a different lifetime, audience, and trust boundary.

## Summary

| If you are… | Use this credential | Sent as… |
|---|---|---|
| An external app (Discord bot, Obsidian plugin, script) | **Scoped API key** | `x-api-key: <scoped-key>` header |
| The Foundry REST API module | **Connection token** | First WebSocket message after connect |

The relay reads a scoped API key only from the `x-api-key` header. It does not read a key from the URL, because a URL goes into server logs, proxy logs and the browser history. On the client API WebSocket (`/ws/api`), send the key in the first message: `{"type":"auth","token":"<scoped-key>"}`.

## The three credentials

| Credential | What it auths | Where it lives | How to get one |
|---|---|---|---|
| **Dashboard session** | Dashboard access | Browser (managed automatically) | Email + password login |
| **Connection token** | The WebSocket relay connection of one Foundry browser | The client-scope localStorage of that Foundry browser (per-device) | 6-char pairing code from dashboard |
| **Scoped API key** | External integrations that call HTTP endpoints | The secrets store of the integration | Created in the dashboard |

---

## Account access

**Email + password** protect your account. When you log in, the dashboard mints a short-lived session token stored in your browser. You never handle it directly. All dashboard operations run under this session.

There is no "master API key" to copy, store, or protect. Your password is your account credential.

:::note Legacy master keys
Older accounts still hold one account-wide master API key. The relay refuses this key on every route. A request that sends it gets `401 Invalid API key`. `POST /auth/regenerate-key` does not return a new key. It deletes every scoped key, connection token, key-bound webhook and login session of the account, and the response counts what it deleted. Use a scoped API key for every integration.
:::

### If your password leaks

Change it immediately from the dashboard. You can also start a **full credential reset** with the **Reset Credentials** button at the bottom of the dashboard. This reset invalidates all scoped keys, connection tokens, and active sessions at once. Every Foundry browser must then pair again.

---

## Connection token

A Foundry module uses this credential to connect to the WebSocket of the relay.

**This is the only credential a Foundry module ever holds.** It is WS-only by design - it cannot authenticate HTTP API calls. It connects only to `/relay`. The client API WebSocket (`/ws/api`) refuses it with close code `4002`.

### Storage

- `clientId` and `pairedRelayUrl` live in **world settings** (shared across all GMs). These are non-secret pointers - the clientId is opaque and learning it grants no access.
- The connection token lives in a **client-scope Foundry setting** (browser localStorage, per-device), with one entry for each world. This is the only Foundry storage that does not broadcast to all connected clients. The Foundry v13 source confirms this at `client/helpers/client-settings.mjs:42-46`.

This split means: each GM pairs each world once on each device. A second GM who joins an already-paired world gets a prompt to pair their browser. That GM uses a code from the **+ Add Browser** button on the **Connections** page of the dashboard.

### Why per-browser?

Some Foundry storage mechanisms claim to hide data from non-GM players: user flags, `scope: "user"` settings, `gmOnly` schema fields, and JournalEntry ownership. Every one of them **broadcasts to every connected client**. The Foundry permission system gates the UI, not the wire data. A player can read any of those values from the browser console. Client-scope settings are the only exception.

### Pairing a browser

1. In the dashboard: **Connections** → **Generate Pairing Code** (6-char code, expires 10 minutes).
2. In Foundry: **Game Settings** → **REST API Connection** → **Enter Code**.
3. The module stores the token in this browser's localStorage. Reload Foundry and it connects.

Or click **Pair** in the connection dialog of the module. This is the recommended flow. It opens the relay dashboard, where you click **Approve Pairing**, and it completes the pairing without a manual code entry.

Each world has an **+ Add Browser** button on the **Connections** page of the dashboard. Use it to pair the browser of a second GM. The second GM enters that code in their Foundry.

### Cross-world capability (WS tunnel)

Connection tokens have two optional permissions set at pair time:

- `allowedTargetClients` - other clientIds this token may invoke `remote-request` operations against
- `remoteScopes` - scope strings the token holds for those remote operations

A Foundry module with these permissions can call `module.api.remoteRequest(targetClientId, action, payload)`. This call invokes an action on another Foundry world of the same account. The module never holds an HTTP API key.

Default: empty. A GM who pairs their browser does not get cross-world powers by accident. You must enable them explicitly when you generate the pair code.

See [Building Cross-World Foundry Modules](./cross-world-modules) for the full guide.

---

## Scoped API key

For external integrations (Discord bots, Obsidian plugins, custom scripts) that call the HTTP API of the relay. Created with a specific scope set, optional client restriction, optional monthly rate limit, and optional expiry.

Authenticated via `x-api-key: <scoped-key>` on every HTTP request.

### Requesting a key from your integration (preferred)

Integrations can request a scoped API key directly. The user reviews and approves the request in the dashboard. The relay then delivers the key to the integration automatically. This is the preferred approach: users do not need to create keys by hand and copy them into your integration.

All integrations use one flow: your app makes a request, the user approves it in the dashboard, and your app polls for the key.

#### Device flow (CLI tools, scripts, desktop apps)

Your integration does not need to receive an inbound HTTP request.

1. **Request a key** - `POST /auth/key-request` with your app info and the scopes you need:

```json
{
  "appName": "My Discord Bot",
  "appDescription": "Rolls dice and looks up characters",
  "appUrl": "https://github.com/you/my-bot",
  "scopes": ["entity:read", "roll:execute"],
  "suggestedMonthlyLimit": 1000
}
```

Response:
```json
{
  "code": "a1b2c3d4",
  "approvalUrl": "https://foundryrestapi.com/approve/a1b2c3d4",
  "expiresIn": 600,
  "expiresAt": "2024-01-01T12:10:00Z"
}
```

To ask for specific worlds, add `clientIds` with the client IDs of those worlds. The user can then remove a world, but cannot add one. When you send no `clientIds`, the approval page offers "All worlds", which is on at the start: the key then reaches every world of the account, also a world that the user pairs later. The user can clear the option and select worlds. The `clientIds` field of the result shows the worlds of the key. An empty list means every world.

2. **Direct the user** to the `approvalUrl` (print it, open it in a browser, etc.). They log in to the dashboard, review the requested scopes, and approve.

3. **Poll for the result** - `GET /auth/key-request/:code/status` every few seconds until status changes:

| `status` | Meaning |
|---|---|
| `pending` | User did not act yet - keep polling |
| `approved` | Approved - response includes `apiKey`, `scopes`, `clientIds` |
| `denied` | User denied the request |
| `expired` | 10-minute window passed without action |
| `exchanged` | Key already retrieved (poll returned `approved` once, then became `exchanged`) |

4. **Store the key** from the `approved` response. The relay returns the key exactly once - the status becomes `exchanged` immediately after.

#### Web apps

A web app uses the same flow. Open the `approvalUrl` in a new tab or a popup, and poll `GET /auth/key-request/:code/status` from your page or your server until the status is `approved`.

The relay does not send the user back to your app after the approval. `POST /auth/key-request` accepts a `callbackUrl`, and the approval page shows it to the user, but the dashboard does not redirect to it. Thus your app does not get the code that `POST /auth/key-request/exchange` needs. Do not build on the redirect: poll the status route.

### Creating a key manually (dashboard)

1. Log in to the dashboard.
2. Go to **API Keys** → **+ Create Scoped Key**.
3. Pick the scopes the integration needs (start narrow: `entity:read`, `roll:read`, etc.).
4. Optionally bind to specific Foundry clients and set a monthly limit.
5. Save the key - the dashboard shows the value once. Copy it into the secrets store of your integration.

Revoke a scoped key at any time from the dashboard. Each integration should have its own key.

---

## Making authenticated requests

Include the `x-api-key` header with your **scoped API key**:

```bash
curl -X GET http://localhost:3010/structure \
  -H "x-api-key: YOUR_SCOPED_KEY_HERE"
```

On HTTP, the relay reads the key from the `x-api-key` header only. It does not read a key from the URL or from the request body. On the `/ws/api` WebSocket, send the key in the first message after the socket opens: `{"type": "auth", "token": "YOUR_SCOPED_KEY_HERE"}`. See [WebSocket Integration](./websocket).

---

## Unauthenticated endpoints

A small number of endpoints require no authentication:

- `GET /api/health` - health check
- `GET /api/status` - version and configuration info
- `GET /api/clients/:clientId/active` - public and rate-limited. Returns only `{ active: bool }`. The init wizard of the Foundry module uses it.
- `POST /auth/register` - account creation
- `POST /auth/login` - dashboard login
- `POST /auth/pair` - exchange a pairing code for a connection token (rate-limited)
- `POST /auth/forgot-password` and friends

All data-handling endpoints (`/get`, `/create`, `/upload`, etc.) require `x-api-key`.

---

## The architectural rule

> **Foundry modules never hold HTTP API credentials. The only credential a Foundry module ever stores is its own connection token (WS-only, client-scope localStorage). A module expresses everything it needs from the relay as a WebSocket message - including operations on other Foundry worlds. Per-token allowed-targets and per-token scopes bound the cross-world authority.**

---

## Defense in depth

Beyond the credential model, the relay applies these defenses:

- **SHA-256 hashing of all secrets at rest** - session tokens, scoped API keys, connection tokens, password reset tokens. A database leak exposes no usable credential.
- **Force reset flag** - the admin panel can flag an account. The relay blocks all scoped keys and sessions until the user logs in and completes a credential reset. The flag clears automatically on successful reset.
- **Connection notifications** - every WebSocket connect, disconnect, metadata-mismatch, and rejected duplicate-connection event fires through the unified notification dispatcher (Discord webhook + email).
- **Per-token IP allowlist** - you can restrict connection tokens to specific IPs or CIDRs. Set this per browser pairing on the **Connections** page of the dashboard. The field is comma-separated and accepts individual IPs and CIDR ranges. Leave it blank for no restriction.
- **Scope enforcement** - scope strings gate scoped API keys per endpoint. The same vocabulary gates cross-world `remote-request` operations.
- **Audit trails** - `ConnectionLogs` records every connection attempt with metadata fingerprint validation. `RemoteRequestLogs` records every cross-world action.
- **Cross-instance revocation** - token revocation propagates over Redis pub/sub so all relay instances enforce immediately.

---

## Security warnings

- **Use a strong, unique password.** Your password is your account credential. Protect it like any other sensitive login.
- **For testing the API**, create a "personal-test" scoped key with the scopes you need, use it, then delete it.
- **Foundry modules NEVER hold HTTP API credentials**. A module that asks you to paste an API key into its settings is a security smell. It must use a connection token through the cross-world tunnel instead.
- **If you suspect an account compromise**, change your password, then run the credential reset described under [If your password leaks](#if-your-password-leaks).
- **Run behind HTTPS in production**. Use `wss://` for the WebSocket relay URL. A `ws://` URL to a non-localhost host sends the connection token unencrypted, and the Foundry module shows a warning.
