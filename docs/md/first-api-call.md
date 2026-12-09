---
id: first-api-call
title: Your First API Call
sidebar_position: 4
---

# Your First API Call

This guide gets the list of your Foundry VTT worlds (clients).

## Prerequisites

1. **You have a relay.** Use the public relay ([Use the Hosted Relay](./hosted-relay)) or your own ([Host Your Own Relay](./installation)).
2. **Foundry VTT runs** with a world loaded, and a Gamemaster has the world open in a browser.
3. **The Foundry REST API module is installed, enabled, and paired with the relay** through the Connection menu. See [Foundry Module Setup](./foundry-module). Pairing is per browser: the connection token lives in localStorage and never reaches other Foundry users.
4. **You have a scoped API key** for HTTP calls. Create one on the **API Keys** page of the dashboard with `clients:read` scope (and any other scopes you need).

When the module connects successfully, the Foundry VTT console (F12) shows a log message. The world also appears in the **Connected Worlds** card of the dashboard.

The examples on this page use `http://localhost:3010`, the address of a relay on your machine. Replace it with the address of your relay. For the public relay, it is `https://foundryrestapi.com`. Do not use the address of Foundry: your app sends its requests to the relay.

## Finding Connected Clients

The `/clients` endpoint returns every Foundry VTT instance that your account knows. The list holds the instances that are connected now and the known instances that are offline. The `isOnline` field of each entry tells you which is which.

### Request

**Endpoint:** `GET /clients`. No body and no query parameters.

**Header:**
- `x-api-key`: Your scoped API key (with `clients:read` scope)

### Example using `curl`

Replace `YOUR_SCOPED_KEY_HERE` with the value from the API Keys page of the dashboard.

```bash
curl -X GET http://localhost:3010/clients \
  -H "x-api-key: YOUR_SCOPED_KEY_HERE"
```

### Expected Response

Each object in the `clients` array is one Foundry VTT world. An offline world omits `instanceId`. Its `lastSeen` and `connectedSince` are `0`.

```json
{
  "total": 2,
  "clients": [
      {
          "clientId": "fvtt_3a9f1c2e4b7d8e0f",
          "instanceId": "01JQKX4Y2N",
          "lastSeen": 1765376805728,
          "connectedSince": 1765376805728,
          "worldId": "rest-api",
          "worldTitle": "rest-api",
          "foundryVersion": "12.331",
          "systemId": "dnd5e",
          "systemTitle": "Dungeons & Dragons Fifth Edition",
          "systemVersion": "4.3.8",
          "customName": "v12-test",
          "isOnline": true,
          "maxUploadSizeMB": 500
      },
      {
          "clientId": "fvtt_b2e7a05c9d1f3e4a",
          "worldId": "testing",
          "worldTitle": "testing",
          "foundryVersion": "13.348",
          "systemId": "dnd5e",
          "systemTitle": "Dungeons & Dragons Fifth Edition",
          "systemVersion": "5.0.4",
          "customName": "",
          "isOnline": false,
          "lastSeen": 0,
          "connectedSince": 0,
          "maxUploadSizeMB": 250
      }
  ]
}
```

**Response Fields:**

| Field | Description |
|-------|-------------|
| `total` | Total number of clients (online and offline) |
| `clientId` | Unique client identifier used in API calls |
| `isOnline` | Whether the client is currently connected |
| `instanceId` | Relay instance handling the connection (omitted when offline) |
| `lastSeen` | Unix timestamp (ms) of last activity (`0` when offline) |
| `connectedSince` | Unix timestamp (ms) when client connected (`0` when offline) |
| `worldId` | Foundry world ID |
| `worldTitle` | Human-readable world name |
| `foundryVersion` | Foundry VTT version (e.g., "13.348") |
| `systemId` | Game system ID (e.g., "dnd5e", "pf2e") |
| `systemTitle` | Full game system name |
| `systemVersion` | Game system version |
| `customName` | Optional custom name set in module settings |

### Using the `clientId`

The `clientId` identifies which connected Foundry world to interact with. Include it as a query parameter in API calls.

**`clientId` is optional** in two cases. Omit it and the API resolves it:

1. **Only one client is online.** The API selects it, whatever the key type.
2. **Your scoped key is bound to specific clients.** The relay reads the allowed client list of the key. If one allowed client is online, the API selects it. If the key names exactly one client, every request goes to that client with no `clientId` at all.

When multiple clients are connected and the key is not client-scoped, you must specify which one to use. This call needs the `structure:read` scope, which is one of the default scopes.

```bash
# Explicit clientId
curl -X GET "http://localhost:3010/structure?clientId=fvtt_3a9f1c2e4b7d8e0f&types=Actor" \
  -H "x-api-key: YOUR_SCOPED_KEY_HERE"

# Auto-resolved (one client online, or key is bound to one client)
curl -X GET "http://localhost:3010/structure?types=Actor" \
  -H "x-api-key: YOUR_SCOPED_KEY_HERE"
```

If you omit `clientId` when more than one unfiltered client is connected, the API returns a 400 error. The error lists the connected clients, so you can choose one.

From here:

- Explore the other endpoints in the [API Reference](/api).
- Learn about [Scoped API Keys](./scoped-keys) for production-grade integrations with narrow scopes and per-key rate limits.
- Some Foundry modules must talk to OTHER Foundry worlds, not just call the HTTP API of the relay. For these, see [Building Cross-World Foundry Modules](./cross-world-modules). Modules NEVER hold HTTP API keys. They use the WS tunnel pattern instead.
- For the full credential model and threat reasoning, read [Authentication & Security Model](./authentication).
