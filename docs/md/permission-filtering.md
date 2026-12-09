---
title: Permission Filtering
sidebar_position: 7
---

# Permission Filtering

All API endpoints support an optional `userId` parameter. This parameter scopes the request to what a specific Foundry VTT user can see and do. When omitted, the API operates with full GM-level access.

## How It Works

Pass `userId` as a query parameter or in the request body:

```
GET /get?clientId=fvtt_3a9f1c2e4b7d8e0f&uuid=Actor.xyz&userId=playerUserId
```

The module resolves the user and checks the built-in Foundry document permission system before it returns data or does operations.

## Auto-injection via Scoped API Keys

Both `clientId` and `userId` can be bound to a scoped API key so callers never need to pass them explicitly:

- **Client scoping**: a key bound to one or more `clientIds` auto-resolves `clientId` on every request. A single-client key always targets that world. No `clientId` parameter is necessary.
- **User scoping**: a key can carry a `scopedUserId` (global, applied to every client) or per-client user IDs. When set, the relay injects `userId` into the request after `clientId` resolves. Callers send no `userId` at all.

### Event streams and a bound key

A bound key reads as its Foundry user on the event streams too:

| Stream | Bound key |
|---|---|
| `GET /rolls/subscribe`, `GET /chat/subscribe`, `GET /encounters/subscribe` | Allowed. The relay drops the rolls, whispers and hidden combatants that the bound user must not see. |
| `GET /hooks/subscribe`, `GET /actor/subscribe`, `GET /scene/subscribe` | `403`. Each carries whole documents, for which the relay has no per-user rule. Read them with an unbound key. |

The WebSocket channels (`roll-events`, `chat-events`, `combat-events`, `hooks`, `actor-events`, `scene-events`) follow the same rule. The socket is already open, thus a refused channel gets an error message in place of a status.

Use this approach for player-facing integrations. Create a key scoped to the target world and to the Foundry user ID of the player. The integration never deals with `clientId` or `userId` bookkeeping.

```bash
# Key is scoped to fvtt_3a9f1c2e4b7d8e0f and userId=playerOne: no params needed
curl "https://your-relay/get?uuid=Actor.xyz" \
  -H "x-api-key: PLAYER_SCOPED_KEY"
```

## User Resolution

The `userId` parameter (whether passed explicitly or injected by the key) accepts either:

1. **Foundry User ID** (tried first) - e.g., `userId=abc123def456`
2. **Username** (fallback, case-insensitive) - e.g., `userId=PlayerOne`

If the user is not found, the API returns an error: `"User not found: <userId>"`.

## Permission Levels

Foundry VTT has four document permission levels. The API respects these levels when the request has a `userId`:

| Level | Read Behavior | Write Behavior |
|---|---|---|
| **NONE** | Document excluded from results | Operation denied |
| **LIMITED** | Minimal data returned (name, uuid, type, img) | Operation denied |
| **OBSERVER** | Full document data returned | Operation denied |
| **OWNER** | Full document data returned | Operation allowed |

### Read Endpoints

For read operations (GET entity, search, structure, etc.):
- **Single document**: Returns full data, limited data, or a permission error, depending on the permission level of the user
- **Collections**: The API filters the documents. It removes NONE-permission documents, returns minimal data for LIMITED documents, and returns full data for OBSERVER+ documents

### Write Endpoints

For write operations (update, delete, create, give, remove, kill, etc.):
- Requires **OWNER** permission on the target document
- Returns a descriptive error if the user lacks permission

## GM-Only Operations

Some operations require the user to be a GM regardless of document permissions:

| Endpoint | Reason |
|---|---|
| `POST /execute-js` | Arbitrary JavaScript execution. The necessary role is a module setting (default: Game Master) |
| `POST /select`, `GET /selected` | Canvas token control |
| `POST /start-encounter`, `POST /end-encounter` | Combat management |
| `POST /next-turn`, `POST /next-round`, etc. | Combat navigation |
| `POST /create-folder`, `DELETE /delete-folder` | Folder management |

## File System Permissions

File system endpoints check the Foundry user permissions:

| Endpoint | Required Permission |
|---|---|
| `GET /file-system` | `FILES_BROWSE` |
| `GET /download` | `FILES_BROWSE` |
| `POST /upload` | `FILES_UPLOAD` |

## Examples

### Reading an entity as a player

```bash
# Player has OBSERVER permission on this actor: returns full data
curl "https://your-api/get?clientId=abc&uuid=Actor.xyz&userId=playerOne" \
  -H "x-api-key: YOUR_API_KEY"

# Player has LIMITED permission: returns only name, uuid, type, img
curl "https://your-api/get?clientId=abc&uuid=Actor.npc123&userId=playerOne" \
  -H "x-api-key: YOUR_API_KEY"

# Player has no permission: returns permission error
curl "https://your-api/get?clientId=abc&uuid=Actor.secret&userId=playerOne" \
  -H "x-api-key: YOUR_API_KEY"
```

### Writing as a player

```bash
# Player owns this actor: update succeeds
curl -X PUT "https://your-api/update?clientId=abc&uuid=Actor.xyz&userId=playerOne" \
  -H "x-api-key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"data": {"name": "New Name"}}'

# Player doesn't own this actor: returns permission error
curl -X PUT "https://your-api/update?clientId=abc&uuid=Actor.npc123&userId=playerOne" \
  -H "x-api-key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"data": {"name": "New Name"}}'
```

### GM-only operation with non-GM user

```bash
# Non-GM user tries to execute JavaScript: returns error
curl -X POST "https://your-api/execute-js?clientId=abc&userId=playerOne" \
  -H "x-api-key: YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"script": "return game.actors.size"}'
# Error: "User 'PlayerOne' does not have permission to execute code (requires role 4 or higher)"
```

### Backward compatibility (no userId)

```bash
# No userId: full GM-level access (same as before)
curl "https://your-api/get?clientId=abc&uuid=Actor.secret" \
  -H "x-api-key: YOUR_API_KEY"
# Returns full data regardless of permissions
```
