---
sidebar_position: 99
---

# Migrating to v3 Authentication

Version 3 introduces scoped API keys and a device-flow key request system. This guide covers what changed and how to update your integration.

## What Changed

| | v2 | v3 |
|---|---|---|
| Base URL | `foundryvtt-rest-api-relay.fly.dev` | `foundryrestapi.com` |
| API key type | Single master key, full access | Scoped key with explicit permissions |
| Key distribution | Copy/paste from dashboard | Device-flow: app requests, user approves in browser |
| Header | `x-api-key: <master-key>` | `x-api-key: <scoped-key>` (same header) |

The `x-api-key` header does not change. Only the key value and the way you get it are different.

---

## The New Key Request Flow

Your app starts a device-flow request, and the user approves it in their browser. Users no longer copy a key from the dashboard by hand. This flow is similar to OAuth device authorization.

### Step 1: Create a key request

```http
POST https://foundryrestapi.com/auth/key-request
Content-Type: application/json

{
  "appName": "My App",
  "appDescription": "Brief description of what your app does",
  "appUrl": "https://your-app-website.com",
  "scopes": ["entity:read", "roll:execute", "clients:read"],
  "clientIds": ["optional-client-id-to-scope-to"]
}
```

**Response:**
```json
{
  "code": "abc12345",
  "approvalUrl": "https://foundryrestapi.com/approve/abc12345",
  "expiresIn": 600,
  "expiresAt": "2026-01-01T12:10:00Z"
}
```

- `appName` and `scopes` are required. Everything else is optional.
- `clientIds` pre-scopes the key to specific Foundry clients. Users can adjust this at approval time.
- The request expires in **10 minutes**.
- No authentication is required for this endpoint.

### Step 2: Open the approval URL

Open `approvalUrl` in the browser of the user. The relay asks the user to log in to their relay account, if they are not logged in already. The user then approves or denies the request. They can adjust the scopes and client bindings before approval.

### Step 3: Poll for the result

Poll `GET /auth/key-request/{code}/status` every 3 to 5 seconds until the status changes.

```http
GET https://foundryrestapi.com/auth/key-request/abc12345/status
```

**Possible responses:**

| Status | Meaning |
|--------|---------|
| `pending` | User did not act yet. Keep polling |
| `approved` | User approved. The response includes `apiKey` and `scopes` |
| `denied` | User denied the request |
| `expired` | Request timed out (10 min) |
| `exchanged` | Key already retrieved. Do not poll again |

**Approved response:**
```json
{
  "status": "approved",
  "apiKey": "abc123...64hexchars",
  "scopes": ["entity:read", "roll:execute", "clients:read"],
  "clientIds": ["world-abc123"]
}
```

Store the `apiKey` securely. The relay does not return it again.

### Step 4: Use the key

Pass the scoped key in the `x-api-key` header, exactly as before:

```http
GET https://foundryrestapi.com/get?clientId=world-abc123&type=Actor
x-api-key: abc123...64hexchars
```

---

## Available Scopes

Request only the scopes your app actually needs.

| Scope | What it allows |
|-------|----------------|
| `entity:read` | Read actors, items, and other entities |
| `entity:write` | Create, update, delete entities. Does not cover `User` or `Setting` documents. See the note below |
| `roll:read` | Read recent roll results |
| `roll:execute` | Execute rolls |
| `chat:read` | Read chat messages |
| `chat:write` | Send chat messages |
| `encounter:read` | Read combat encounter state |
| `encounter:manage` | Start, end, advance encounters |
| `macro:list` | List available macros |
| `macro:execute` | Execute macros |
| `macro:write` | Create, update, delete macros |
| `scene:read` | Read scene data and screenshots |
| `scene:write` | Modify scenes |
| `canvas:read` | Read canvas/token state |
| `canvas:write` | Modify canvas/tokens |
| `effects:read` | Read active effects |
| `effects:write` | Modify active effects |
| `user:read` | Read Foundry user list |
| `user:write` | Modify Foundry users |
| `file:read` | Download files from Foundry |
| `file:write` | Upload files to Foundry |
| `playlist:control` | Control playlists and sounds |
| `world:info` | Read world/system metadata |
| `world:control` | Set and advance world time, pause and resume the game |
| `clients:read` | List connected Foundry clients |
| `sheet:read` | Screenshot a character sheet (read-only) |
| `sheet:interact` | Drive a live character sheet with clicks and keystrokes |
| `events:subscribe` | Subscribe to live event streams over SSE or WebSocket |
| `webhooks:manage` | Create, change, and delete webhooks |
| `session:manage` | Manage headless browser sessions |
| `search` | Search entities |
| `structure:read` | Read folder/compendium structure |
| `structure:write` | Modify folder structure |
| `dnd5e:read` | Read D&D 5e actor details and concentration |
| `dnd5e:write` | D&D 5e endpoints that change the game |
| `player:interact` | Ask players questions, collect answers, and show images or handouts on their screens |
| `environment:export` | Export the full environment: versions, manifests, and every world setting |
| `execute-js` | Execute arbitrary JavaScript in Foundry |

:::note The old `dnd5e` scope
Release 4.0.0 replaced the `dnd5e` scope with `dnd5e:read` and `dnd5e:write`. The relay still accepts the old name. See [Migrating to 4.0.0](./migration-v4#keys-and-scopes).
:::

:::note Privileged documents
`entity:write` does not cover every document type. A `User` document write also needs `user:write`, and a `Setting` document write also needs `world:control`. To write either type, a key bound to a Foundry user must also be a GM, whatever scopes it holds.

These two types carry privilege, not game data. A `User` write can change a role. A `Setting` write can change the safety controls of the module, such as **Allow Execute JavaScript**. If an existing integration writes world settings or user records with only `entity:write`, add the second scope to its key.
:::

:::caution
`execute-js` grants full arbitrary code execution inside Foundry. Only request it if absolutely necessary. Make sure users understand what they approve.
:::

:::caution
`environment:export` returns every persisted world setting, including third-party module configuration. It is not in the default scope set. Request it only if you need to reproduce the environment.
:::

---

## Example Implementation (Python)

This mirrors the pattern used in the Foundry REST API MIDI Integration.

```python
import requests
import time
import webbrowser

RELAY_URL = "https://foundryrestapi.com"
APP_NAME = "My App"
APP_SCOPES = ["entity:read", "roll:execute", "clients:read"]

def request_api_key():
    # Step 1: Create key request
    resp = requests.post(f"{RELAY_URL}/auth/key-request", json={
        "appName": APP_NAME,
        "appDescription": "Reads entities and executes rolls",
        "scopes": APP_SCOPES,
    })
    resp.raise_for_status()
    data = resp.json()

    code = data["code"]
    approval_url = data["approvalUrl"]
    expires_in = data.get("expiresIn", 600)

    # Step 2: Open browser
    print(f"Opening browser for approval (code: {code})")
    webbrowser.open(approval_url)

    # Step 3: Poll for result
    start = time.time()
    while time.time() - start < expires_in:
        time.sleep(3)
        status_resp = requests.get(f"{RELAY_URL}/auth/key-request/{code}/status")
        status_data = status_resp.json()
        status = status_data.get("status")

        if status == "approved":
            api_key = status_data["apiKey"]
            print(f"Approved! Scopes: {status_data['scopes']}")
            return api_key
        elif status == "denied":
            raise Exception("Key request was denied by the user")
        elif status in ("expired", "exchanged"):
            raise Exception(f"Key request ended with status: {status}")
        # status == "pending" → keep polling

    raise Exception("Key request timed out")
```

---

## Web Apps

A web app uses the flow above. Open the `approvalUrl` in a new tab or a popup, and poll `GET /auth/key-request/{code}/status` until the status is `approved`.

The relay does not redirect the user to a `callbackUrl` after the approval. The request accepts the field, but the dashboard does not use it, thus your app does not get an exchange code. Poll the status route.

---

## Self-Hosted Relays

Everything above applies equally to self-hosted relays. Replace `foundryrestapi.com` with the URL of your relay. Users approve requests against their own account on that relay.
