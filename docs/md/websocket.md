---
id: websocket
title: WebSocket Integration
sidebar_label: WebSocket
sidebar_position: 8
---

# WebSocket Integration

The relay supports a persistent WebSocket connection for external integrations that want real-time two-way communication with Foundry VTT. This connection gives the same operations as the REST API, plus live event subscriptions.

## Two WebSocket endpoints

| Endpoint | Audience | Auth | Purpose |
|----------|---------|------|---------|
| `/relay` | Foundry module ONLY | Connection token (auth-via-first-message) | Relay connection for the Foundry module |
| `/ws/api` | External integrations | Scoped API key | Persistent WS sessions for apps that want streaming events |

This page documents `/ws/api`. The `/relay` endpoint is internal to the Foundry module. Do not connect to it directly from your code.

## Connection (`/ws/api`)

Connect to the client API WebSocket endpoint and authenticate with the **first message** after the socket opens.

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

On success, the relay sends a `connected` message:

```json
{
  "type": "connected",
  "clientId": "fvtt_3a9f1c2e4b7d8e0f",
  "supportedTypes": ["search", "entity", "..."],
  "eventChannels": ["chat-events", "roll-events", "hooks", "combat-events", "actor-events", "scene-events"]
}
```

Wait for this message before you send a request. `supportedTypes` lists the message types that this relay accepts. On failure, the relay closes the connection with code `4002`. The relay also closes with `4002` when the token is a connection token. Use a scoped API key.

The relay resolves `clientId` automatically when you omit it. If your scoped key is bound to one client (`scopedClientId`), the relay uses that client. If the key is not bound, the relay uses the one connected client under your account. If more than one client is connected, you must name the client.

## Scopes

Each message passes the same checks as the HTTP route that does the same action:

- The key must have the scope of that route. The [API reference](/api) gives the scope of each route.
- The endpoint allow list and deny list of the key apply.
- The key must have access to the world of the connection.

A refused message gets a `<type>-result` message with an `error` field, for example `missing required scope "entity:write" for action "update"`. The connection stays open.

A subscription needs the `events:subscribe` scope. An interactive sheet session needs the `sheet:interact` scope, which is not a default scope.

## Close codes

The code `4002` has more than one cause, and only some of them mean that the key is bad. Read the close reason before you decide to connect again. For example, a world that is offline during a restart gives `4002` with the reason `No connected Foundry client found`, and the correct answer is to connect again after a delay.

| Code | Meaning | What to do |
|------|---------|------------|
| `4002`, the reason names the key or the account | The key is not valid. At connect: `Invalid API key`, or `Connection tokens are not accepted on /ws/api: use a scoped API key`. On an open connection: `API key deleted`, `API key revoked`, `API key rotated`, `Credential is no longer valid`, `Account credential changed`, `Account credentials revoked`, `Account deleted`, `Account is not able to use the relay` | Do not connect again with this key. Get a new key |
| `4002`, `API key permissions changed` or `Foundry user binding changed` | The key is valid, but its scopes, its rules or its user binding changed while the connection was open | Connect again. The new connection has the new permissions |
| `4002`, `No connected Foundry client found` or `Invalid clientId` | The key is valid, but the world is not connected to the relay | Keep the key and connect again after a delay |
| `4002`, `Multiple clients connected. Please specify clientId.` | The key has access to more than one connected world | Connect again with `clientId` |
| `4002`, the reason names the client ID | The key cannot use this world: `API key is not authorized for this client ID`, `API key is no longer authorized for this client ID`, `API key does not match the specified clientId`, `The client ID is connected for a different account` | Do not connect again with the same key and `clientId`. Use a key that has access to the world |
| `4002`, `Authentication timeout` or `Invalid auth message` | The first message was not a valid auth message, or it did not come in 10 seconds | Send the auth message immediately after the socket opens |
| `1011` | The relay could not check the key, for example because the database did not answer | Keep the key and connect again after a delay |
| `1009` | A message was larger than the size limit | Send a smaller message. Use `POST /upload` for a large file |
| `1013` | The client did not read its messages fast enough | Connect again, and read the socket without a pause |
| `4005` | The relay shuts down | Connect again after a delay |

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

## Request limits

`/ws/api` applies the limits of the HTTP API: the per-minute limit of the key (`PER_MINUTE_REQUEST_LIMIT`), the monthly limit of the key and the monthly limit of the account. A request on each transport counts toward the same numbers. Request actions count, and the start of an interactive session counts as one request. A ping, `subscribe`, `unsubscribe` and an interactive input message do not count.

A refused message gets a result with an `error`, and the connection stays open. A refused request action gets `<type>-result`. A refused start of an interactive session gets `interactive-session-error`. For the per-minute limit, the result also has `retryAfter` in seconds:

```json
{ "type": "entity-result", "requestId": "req-1", "error": "Per-minute request limit of this API key reached (300 requests each minute). Try again in 12 s.", "retryAfter": 12 }
```

When the key or the account reaches its monthly limit, the relay ends each event subscription of the session with an `unsubscribed` message that has an `error`, and it refuses a new subscription.

## Event Subscriptions

Subscribe to real-time events from Foundry:

```json
{
  "type": "subscribe",
  "channel": "chat-events",
  "filters": { "speaker": "GM" }
}
```

Available channels: `chat-events`, `roll-events`, `hooks`, `combat-events`, `actor-events`, `scene-events`. Every channel needs the `events:subscribe` scope. A key that is bound to a Foundry user gets an error message for `hooks`, `actor-events` and `scene-events`: see [Permission Filtering](./permission-filtering).

To unsubscribe:

```json
{
  "type": "unsubscribe",
  "channel": "chat-events"
}
```

## Supported Message Types

The [WebSocket API Reference](/api/websocket) has the full reference for each message: parameters, descriptions, and interactive testers.

The AsyncAPI specification is also available at `/asyncapi.json`.
