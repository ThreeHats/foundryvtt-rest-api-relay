---
id: webhooks
title: Outbound Webhooks
sidebar_position: 8.5
---

# Outbound Webhooks

Outbound webhooks push events from your Foundry worlds to your own HTTP endpoint. You do not need a long-lived SSE connection. Register a URL once. The relay then POSTs a signed JSON payload whenever a subscribed event occurs on **any** world under your account.

Webhooks fit integrations behind a job queue, a serverless function, or anything that cannot hold an [SSE subscription](./api/events.md) open. For low-latency streaming, use an SSE or WebSocket subscription. Only SSE has filters.

## Supported events

| Event | Fires when |
|-------|-----------|
| `roll` | Someone rolls dice in a connected world |
| `chat` | A chat message create, update or delete |
| `combat-start` | An encounter starts |
| `combat-end` | An encounter ends |
| `hp-change` | An actor update touches an `hp` attribute (the exact path changes with the system, for example `system.attributes.hp` on dnd5e) |
| `connect` | A Foundry world connects to the relay |
| `disconnect` | A Foundry world disconnects |

The relay automatically tells the Foundry module to enable the hooks your webhooks need (rolls, chat, combat, actor updates). This works even with no SSE subscriber attached.

## Managing webhooks

All four endpoints are relay-local (no Foundry round-trip). They require the `webhooks:manage` scope. That scope is not a default scope. A webhook is a lasting outbound destination. This is more than the read-only `events:subscribe` scope that the deliveries need.

The key must hold `events:subscribe` also, because a webhook delivers only while its key has that scope. A key without it gets `400` when it creates a webhook, enables a disabled webhook, or changes the events of a webhook. Such a key can still disable or delete its webhook and change the `url` and the `label`.

A webhook is bound to the key that created it. Only that key can read, change or delete the webhook. Each other key gets `404` for it. A key that is bound to a Foundry user cannot create or change a webhook, and gets `403`. A key scoped to specific clients produces a webhook that only receives events from those clients. When the creating key lapses (revoked, disabled or expired), deliveries stop within about a minute. The relay returns the signing secret once, at creation, and stores it encrypted (AES-256-GCM with `CREDENTIALS_ENCRYPTION_KEY`). `GET /webhooks` never returns it.

```bash
# Register (the response has the secret ONLY here, so store it)
curl -X POST https://relay.example.com/webhooks \
  -H "x-api-key: $API_KEY" -H "Content-Type: application/json" \
  -d '{"url": "https://myapp.example.com/hooks/foundry",
       "events": ["roll", "combat-start", "combat-end"],
       "label": "campaign-bot"}'

# List (never includes secrets)
curl -H "x-api-key: $API_KEY" https://relay.example.com/webhooks

# Update / disable
curl -X PATCH https://relay.example.com/webhooks/3 \
  -H "x-api-key: $API_KEY" -H "Content-Type: application/json" \
  -d '{"enabled": false}'

# Delete
curl -X DELETE -H "x-api-key: $API_KEY" https://relay.example.com/webhooks/3
```

A `url` is at most 2048 bytes, and a `label` is at most 200 characters. A longer value gets `400`. The relay stores an event that you repeat in `events` one time. One account keeps at most 50 webhooks.

Destination URLs must be `http`/`https`. The relay refuses an address that reaches its own infrastructure: loopback, link-local metadata, and the cloud-internal ranges. It does this check at registration and again before every delivery. By default, the relay permits a private LAN address. Thus a self-hosted relay can deliver to a service on its own network.

The delivery client validates every redirect hop again and pins DNS resolution at dial time. Thus a redirect or DNS change cannot send a delivery into a refused range. The client follows only a `307` or `308` redirect, because these keep the `POST` and its body. Each other redirect status is a failed delivery with no retry: register the final URL. To deliver to loopback, or to a host that the relay refuses for another reason, allow it with `WEBHOOK_URL_ALLOWLIST` (see [Configuration](./configuration.md)). This allowlist is separate from `FOUNDRY_URL_ALLOWLIST` on purpose. An exception for Foundry does not open webhook deliveries to the same host.

## Delivery format

Each delivery is a `POST` with:

```
Content-Type: application/json
X-Webhook-Event: roll
X-Webhook-Id: 0b7a3f52-6d0e-4c53-9a43-0f3a1c1d2e3f
X-Webhook-Signature: sha256=<hex HMAC-SHA256 of the delivery ID, a dot and the raw body>
```

`X-Webhook-Id` identifies one delivery: one event for one webhook. Each retry of that delivery has the same value. A different event, and the same event for a different webhook, has a different value.

```json
{
  "event": "roll",
  "timestamp": "2025-01-01T00:00:00Z",
  "clientId": "foundry-abc123",
  "data": {
    "id": "Xk2pQ9...",
    "messageId": "Xk2pQ9...",
    "user": { "id": "...", "name": "Gamemaster" },
    "rollMode": "public",
    "whisper": [],
    "blind": false,
    "flavor": "Attack Roll",
    "formula": "1d20+5",
    "rollTotal": 23,
    "isCritical": false,
    "isFumble": false
  }
}
```

`event`, `timestamp`, `clientId` and `data` are in every delivery. The fields of the event are directly in `data`, for every event type. `data` has no second `type` or `data` level, which the SSE stream has for a roll and for a chat message.

| Event | Fields of `data` |
|-------|------------------|
| `roll` | `id`, `messageId`, `user` (`id`, `name`), `rollMode`, `whisper`, `blind`, `speaker`, `flavor`, `rollTotal`, `formula`, `isCritical`, `isFumble`, `dice`, `timestamp` |
| `chat` | `eventType` (`create`, `update` or `delete`) and the fields of the message: `id`, `uuid`, `content`, `speaker`, `timestamp`, `whisper`, `blind`, `type`, `author` (`id`, `name`), `flavor`, `isRoll`, `rolls`, `flags`. A `delete` has `eventType` and `id` only |
| `combat-start` | `eventType` (`start`), `encounterId`, `round`, `turn`, `started`, `combatants` |
| `combat-end` | `eventType` (`end`), `encounterId`, `round` |
| `hp-change` | `eventType` (`update`), `actorUuid`, `changes` (the changed fields, as Foundry gives them) |
| `connect` | `worldId`, `worldTitle`, `systemId`, `foundryVersion` |
| `disconnect` | `worldId`, `worldTitle`, `systemId` |

Each entry of `combatants` has `id`, `name`, `initiative`, `defeated`, `uuid`, `actorUuid`, `tokenUuid`, `hidden`, `owners`, `hp` and `playerOwned`. The list is in initiative order, and `turn` is an index into it. A webhook gets the GM view: it includes hidden combatants and whispered messages.

### Verifying signatures

The signed text is the value of `X-Webhook-Id`, then a dot (`.`), then the **raw request body**. Compute the HMAC-SHA256 of that text with the secret from creation. Compare it to the header in constant time:

```js
const crypto = require("crypto");

// rawBody is the body as bytes or as the string that arrived, before a JSON parse.
function verify(rawBody, idHeader, signatureHeader, secret) {
  if (typeof idHeader !== "string" || typeof signatureHeader !== "string") return false;
  const expected =
    "sha256=" +
    crypto.createHmac("sha256", secret).update(idHeader).update(".").update(rawBody).digest("hex");
  const a = Buffer.from(expected);
  const b = Buffer.from(signatureHeader);
  // timingSafeEqual throws when the two lengths differ.
  return a.length === b.length && crypto.timingSafeEqual(a, b);
}
```

Reject any delivery whose signature does not match. Without this check, anyone who finds your endpoint URL can POST fake payloads.

### Dropping a repeated delivery

A retry can bring an event that your endpoint already handled. To handle each event one time, verify the signature first. Then store the `X-Webhook-Id` of each delivery that you handled, and answer `2xx` with no more work when the value comes again. The signature covers the ID, thus a delivery with a changed ID does not pass the check. Keep the stored values for a minimum of one hour. The retries of one delivery end in less than two minutes.

## Retries and auto-disable

- Your endpoint must answer with a **2xx** status within **5 seconds**.
- The relay retries network errors, timeouts and 5xx responses up to 3 times with exponential backoff (1s, 5s, 25s). Retries are asynchronous. The relay runs at most 32 deliveries at one time, thus many slow endpoints can delay other deliveries.
- Deliveries are not ordered. A retry can deliver the same event more than one time, for example when your endpoint did the work but answered too late. Each retry has the `X-Webhook-Id` of the first attempt, thus you can drop the repeat.
- The relay does not retry a 3xx response or other 4xx responses (except 408 and 429). The endpoint rejected the request, so the same payload cannot succeed. The attempt still counts as a failure.
- A delivery that exhausts its retries counts as **one** consecutive failure. A successful delivery resets the counter.
- After **10 consecutive failures**, the relay disables the webhook (`enabled: false`, with the last error stored). When your endpoint is healthy, enable it again with `PATCH /webhooks/{webhookId} {"enabled": true}`. This resets the counter.
- `GET /webhooks` shows `consecutiveFailures`, `lastStatus`, `lastError` and `lastDeliveryAt` for monitoring.

## Multiple relay instances

On a multi-instance deployment with Redis, a webhook change on one instance is broadcast to the others. Every instance then tells its connected Foundry worlds which event channels the account webhooks need. Events keep flowing whichever instance holds the world connection.

See the [Webhooks API reference](./api/webhooks.md) for full parameter details.
