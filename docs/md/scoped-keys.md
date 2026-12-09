---
id: scoped-keys
title: Scoped API Keys
sidebar_position: 6
---

# Scoped API Keys

Scoped API keys are the credential for every HTTP integration with the relay: Discord bots, custom apps, scripts, Obsidian plugins. Each key carries a set of action scopes. It can also lock to a specific Foundry client, a Foundry user, and a monthly request limit.

## When to use scoped keys

- **Discord bots** - give the bot a key locked to one Foundry world with read-only entity scopes
- **Player apps** - create per-player keys scoped to their Foundry user ID
- **Third-party integrations** - limit access to specific endpoints and rate limits

## When NOT to use scoped keys

- **Do not put a scoped key inside a Foundry module.** Scoped keys are not for that. Foundry modules use connection tokens (WS-only, per-browser) - see [Building Cross-World Foundry Modules](./cross-world-modules) for the cross-world tunnel pattern.
- **Do not reuse the same scoped key across multiple integrations.** Each integration should have its own key. When you decommission one, revoke that key without affecting the others.
- **Do not store a scoped key in a public repo or pass it around in chat.** Treat a key like a password.

## Creating a Scoped Key

### Integration-initiated request (preferred for third-party apps)

If you build an integration for Foundry instances that belong to other people, use the key-request flow. Your integration requests a key with the scopes it needs. The user reviews and approves it in the dashboard. Your integration polls the relay and gets the key. Users never have to touch the dashboard to set up your integration.

See [Authentication & Security Model - Requesting a key from your integration](./authentication#requesting-a-key-from-your-integration-preferred) for the full flow. Your app makes a request, the user approves it, and your app polls for the key. There is no callback redirect.

### Via Dashboard

1. Log into the web dashboard
2. Click the **API Keys** tab
3. Click **+ Create Scoped Key**
4. Fill in the form (only Name is required)
5. Copy the full key when it appears - the dashboard shows it only once

## Scope Enforcement

Scoped keys enforce restrictions server-side. The caller **cannot override** scoped values.

| Scope | Behavior |
|-------|----------|
| `scopedClientId` | The relay forces every request to this client, regardless of what the caller sends |
| `scopedUserId` | The `userId` parameter is always set to this value for permission filtering |
| `monthlyLimit` | Returns 429 when the key hits this many requests in a month |
| `expiresAt` | Returns 401 after this timestamp |
| `endpointAllowlist` | When set, only the listed endpoint paths are callable (403 otherwise) |
| `endpointDenylist` | Listed endpoint paths are never callable (deny wins over allow) |

## Endpoint Permissions

Beyond scopes, a key can restrict to specific endpoints with an optional allowlist and denylist. Set `endpointAllowlist` / `endpointDenylist` on create or update, or the matching fields in the dashboard form. Entries are exact request paths (`/roll`), route templates (`/tables/{tableId}`), or prefix patterns with a trailing `*` (`/tables/*`). Rules:

- The relay rejects a path that matches any denylist entry with 403. Deny always wins.
- If the allowlist is non-empty, only matching paths pass.
- Empty/omitted lists impose no restriction (scopes still apply).
- Enforcement is *in addition to* scopes: a key must hold the scope **and** the path must pass these lists.
- An HTTP request is matched against two names: the request path (`/tables/abc123`) and the route template that serves it (`/tables/{tableId}`). A match on either name applies.
- `POST /batch` and the client WebSocket API have the route template only. Write a rule for a parameterized route as a template or as a `*` prefix, or it applies over HTTP alone.

Example: a dice-bot key with `scopes: ["roll:execute"]` and `endpointAllowlist: ["/roll"]` can roll dice and nothing else. A scope granted later by mistake changes nothing.

## clientId Auto-Resolution

When a request omits `clientId`:

1. If the key has a `scopedClientId`, the relay uses that value automatically
2. Otherwise, the API checks how many Foundry clients are connected for the account
3. If exactly one client is connected, it's used automatically
4. If zero clients → 404 error
5. If multiple clients → 400 error listing available clients

So most scoped keys do not need to specify `clientId` at all.

## Headless Sessions

A scoped key does not store Foundry login credentials. To start a headless session for an offline world, save the Foundry login on the **Credentials** page of the dashboard. Then enable auto-start for the world on the **Connections** page and assign the credential to it. A request with the key to that world then starts the session. The relay encrypts the stored password with AES-256-GCM, thus the server needs `CREDENTIALS_ENCRYPTION_KEY`.

`POST /start-session` does not read credentials from the key. It needs the `handshakeToken` and the `encryptedPassword` of the handshake flow: see the [Session API reference](/api/session).

## Rate Limits

Scoped keys have two layers of rate limiting:

1. **Account limit** - every request counts against the monthly quota of the parent account (`MONTHLY_REQUEST_LIMIT`)
2. **Per-key limits** - each key has a per-minute burst limit (`PER_MINUTE_REQUEST_LIMIT`). A key with `monthlyLimit` also has its own monthly counter, which resets with the monthly usage reset

All limits must pass for a request to succeed.

## Managing Scoped Keys

The **API Keys** page in the dashboard is where you manage scoped keys. It shows every key with usage counters, enabled state, expiry, and scopes. You can rename, toggle, or delete any key with a click.

## Cascade Behaviors

- **Full credential reset** (**Reset Credentials** button at the bottom of the dashboard): deletes all scoped keys and connection tokens. It also invalidates dashboard sessions on every device. Every Foundry browser will need to re-pair. This is a panic button. Use it only if you suspect a breach.
- **Account deletion**: deletes all scoped keys, all connection tokens, all credentials, all known clients, all logs.
- **Data export**: includes scoped key metadata (not key values, credentials, or session tokens).

## WebSocket connections

A scoped key authenticates the client API WebSocket endpoint (`/ws/api`), which an external app uses for a persistent session that streams events. It does not work on `/relay`: that endpoint is the Foundry module side and takes a connection token alone.

A Foundry module needs neither. It holds a connection token from pairing, and `module.api.remoteRequest()` is its cross-world API.

See [WebSocket API](./websocket) for the connection flow and the message reference.

## Environment Variables

`CREDENTIALS_ENCRYPTION_KEY`, `MAX_HEADLESS_SESSIONS`, `MAX_HEADLESS_SESSIONS_FLEET` and `CONNECTION_TOKEN_BIND_GRACE_MINUTES` govern stored credentials and headless sessions. [Server Configuration](./configuration) holds their defaults.
