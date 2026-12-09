---
tag: webhooks
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Webhooks

## POST /webhooks

Register an outbound webhook

Registers a URL that receives signed POST callbacks. A callback goes out each time a subscribed event happens on any Foundry world that is connected under this account. The supported events are roll, chat, combat-start, combat-end, hp-change, connect, and disconnect. The response holds the HMAC secret ONE time, thus you must store it. Every delivery carries an X-Webhook-Id header, which identifies one event for one webhook. Each retry of a delivery has the same X-Webhook-Id, thus a receiver can drop a repeat. Every delivery carries an X-Webhook-Signature: sha256=&lt;hex&gt; header. That header holds the HMAC-SHA256, with this secret, of the X-Webhook-Id value, a dot, and the raw request body. Every delivery also carries an X-Webhook-Event header. A delivery retries up to 3 times with exponential backoff. After 10 failed deliveries in a row, the relay disables the webhook. The relay refuses a destination that reaches its own infrastructure: a loopback, link-local, or cloud-internal address. A private LAN address is permitted, and WEBHOOK_URL_ALLOWLIST adds more exceptions. A webhook that you create with a client-scoped key receives events only from the clients that the key can reach. Its deliveries stop when you delete, disable, or expire that key, when you narrow it to other clients, or when you remove the events:subscribe scope. This endpoint needs the webhooks:manage scope, which is not a default scope: a webhook is a lasting outbound destination, thus it is more than the read-only events:subscribe scope that the deliveries need. A key that is bound to a Foundry user cannot have this scope, and gets 403. The key must also have the events:subscribe scope. A key without it gets 400, because its webhook could never deliver. Only the creating key can list, update, or delete the webhook. Every other key on the account gets 404. A url of more than 2048 bytes or a label of more than 200 characters gets 400.

**Required scope:** `webhooks:manage`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| url | string | ✓ | body | Destination URL (http/https, not a loopback or cloud-internal address) that receives the POST callbacks. At most 2048 bytes |
| events | array | ✓ | body | Event types to subscribe to (roll, chat, combat-start, combat-end, hp-change, connect, disconnect). The relay stores a repeated event one time |
| label | string |  | body | Optional human-readable label. At most 200 characters |

### Returns

**object** - webhook object plus the signing `secret` (shown only in this response)

### Try It Out

<ApiTester
  method="POST"
  path="/webhooks"
  parameters={[{"name":"url","type":"string","required":true,"source":"body"},{"name":"events","type":"array","required":true,"source":"body"},{"name":"label","type":"string","required":false,"source":"body"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/webhooks';
const url = `${baseUrl}${path}`;

const response = await fetch(url, {
  method: 'POST',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
      "url": "https://example.com/foundry-webhook-test",
      "events": [
        "roll",
        "connect"
      ],
      "label": "integration-test"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/webhooks' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/foundry-webhook-test","events":["roll","connect"],"label":"integration-test"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/webhooks'
url = f'{base_url}{path}'

response = requests.post(
    url,
    headers={
        'x-api-key': 'your-api-key-here',
        'Content-Type': 'application/json'
    },
    json={
      "url": "https://example.com/foundry-webhook-test",
      "events": [
        "roll",
        "connect"
      ],
      "label": "integration-test"
    }
)
data = response.json()
print(data)
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import axios from 'axios';

(async () => {
  const baseUrl = 'http://localhost:3010';
  const path = '/webhooks';
  const url = `${baseUrl}${path}`;

  const response = await axios({
    method: 'post',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
    },
    url,
    data: {
        "url": "https://example.com/foundry-webhook-test",
        "events": [
          "roll",
          "connect"
        ],
        "label": "integration-test"
      }
  });
  const data = response.data;
  console.log(data);
})();
```

</TabItem>
<TabItem value="emojicode" label="Emojicode">

```emojicode
📦 sockets 🏠

💭 Emojicode HTTP Client
💭 Compile: emojicodec example.🍇 -o example
💭 Run: ./example

🏁 🍇
  💭 Connection settings
  🔤localhost🔤 ➡️ host
  3010 ➡️ port
  🔤/webhooks🔤 ➡️ path

  💭 Request body
  🔤{"url":"https://example.com/foundry-webhook-test","events":["roll","connect"],"label":"integration-test"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /webhooks HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 105❌r❌n❌r❌n{"url":"https://example.com/foundry-webhook-test","events":["roll","connect"],"label":"integration-test"}🔤 ➡️ request

  💭 Connect and send
  🍺 🆕📞 host port❗ ➡️ socket
  🍺 💬 socket 📇 request❗❗
  
  💭 Read and print response
  🍺 👂 socket 4096❗ ➡️ data
  😀 🍺 🔡 data❗❗
  
  💭 Close socket
  🚪 socket❗
🍉
```

</TabItem>
</Tabs>

#### Response

<VersionedExample method="POST" path="/webhooks">

**Status:** 201

```json
{
  "secret": "your-secret-here",
  "webhook": {
    "consecutiveFailures": 0,
    "createdAt": "2025-01-01T00:00:43Z",
    "enabled": true,
    "events": [
      "roll",
      "connect"
    ],
    "id": 1000,
    "label": "integration-test",
    "lastDeliveryAt": null,
    "lastError": null,
    "lastStatus": null,
    "updatedAt": "2025-01-01T00:00:22Z",
    "url": "https://example.com/foundry-webhook-test"
  }
}
```

</VersionedExample>


---

## GET /webhooks

List registered webhooks

Returns the outbound webhooks of this account that the calling key may manage, including enabled state, consecutive failure count and last delivery status and error. A key sees only the webhooks it created, and only while it can still reach the clients that those webhooks are bound to. The API never returns an HMAC secret again, because it shows the secret one time at creation.

**Required scope:** `webhooks:manage`

### Returns

**array** - webhooks array plus total count

### Try It Out

<ApiTester
  method="GET"
  path="/webhooks"
  parameters={[]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/webhooks';
const url = `${baseUrl}${path}`;

const response = await fetch(url, {
  method: 'GET',
  headers: {
    'x-api-key': 'your-api-key-here'
  }
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X GET 'http://localhost:3010/webhooks' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/webhooks'
url = f'{base_url}{path}'

response = requests.get(
    url,
    headers={
        'x-api-key': 'your-api-key-here'
    }
)
data = response.json()
print(data)
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import axios from 'axios';

(async () => {
  const baseUrl = 'http://localhost:3010';
  const path = '/webhooks';
  const url = `${baseUrl}${path}`;

  const response = await axios({
    method: 'get',
    headers: {
      'x-api-key': 'your-api-key-here'
    },
    url
  });
  const data = response.data;
  console.log(data);
})();
```

</TabItem>
<TabItem value="emojicode" label="Emojicode">

```emojicode
📦 sockets 🏠

💭 Emojicode HTTP Client
💭 Compile: emojicodec example.🍇 -o example
💭 Run: ./example

🏁 🍇
  💭 Connection settings
  🔤localhost🔤 ➡️ host
  3010 ➡️ port
  🔤/webhooks🔤 ➡️ path

  💭 Build HTTP request
  🔤GET /webhooks HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

  💭 Connect and send
  🍺 🆕📞 host port❗ ➡️ socket
  🍺 💬 socket 📇 request❗❗
  
  💭 Read and print response
  🍺 👂 socket 4096❗ ➡️ data
  😀 🍺 🔡 data❗❗
  
  💭 Close socket
  🚪 socket❗
🍉
```

</TabItem>
</Tabs>

#### Response

<VersionedExample method="GET" path="/webhooks">

**Status:** 200

```json
{
  "total": 1,
  "webhooks": [
    {
      "consecutiveFailures": 0,
      "createdAt": "2025-01-01T00:00:43Z",
      "enabled": true,
      "events": [
        "roll",
        "connect"
      ],
      "id": 1000,
      "label": "integration-test",
      "lastDeliveryAt": null,
      "lastError": null,
      "lastStatus": null,
      "updatedAt": "2025-01-01T00:00:22Z",
      "url": "https://example.com/foundry-webhook-test"
    }
  ]
}
```

</VersionedExample>


---

## PATCH /webhooks/:webhookId

Update a webhook

Updates url, events, label and/or enabled state of a webhook. The URL is checked again against the SSRF policy. When you enable a webhook again, the relay resets the counter of failures in a row and clears the last error. A key can update only the webhooks it created. Any other webhook returns 404. A key that is bound to a Foundry user gets 403. A url of more than 2048 bytes or a label of more than 200 characters gets 400. A request that enables a disabled webhook or sends events needs a key with the events:subscribe scope. A key without it gets 400. Such a key can still disable the webhook and change its url and label.

**Required scope:** `webhooks:manage`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| webhookId | string | ✓ | params | Webhook ID |
| url | string |  | body | New destination URL (re-validated). At most 2048 bytes |
| events | array |  | body | Replacement event type list (non-empty). The relay stores a repeated event one time. Needs a key with the events:subscribe scope |
| label | string |  | body | New label. At most 200 characters |
| enabled | boolean |  | body | Enable or disable deliveries. To enable a disabled webhook, the key needs the events:subscribe scope |

### Returns

**object** - updated webhook object (no secret)

### Try It Out

<ApiTester
  method="PATCH"
  path="/webhooks/:webhookId"
  parameters={[{"name":"webhookId","type":"string","required":true,"source":"params"},{"name":"url","type":"string","required":false,"source":"body"},{"name":"events","type":"array","required":false,"source":"body"},{"name":"label","type":"string","required":false,"source":"body"},{"name":"enabled","type":"boolean","required":false,"source":"body"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/webhooks/1';
const url = `${baseUrl}${path}`;

const response = await fetch(url, {
  method: 'PATCH',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
      "events": [
        "combat-start",
        "combat-end"
      ],
      "label": "integration-test-updated",
      "enabled": false
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X PATCH 'http://localhost:3010/webhooks/1' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"events":["combat-start","combat-end"],"label":"integration-test-updated","enabled":false}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/webhooks/1'
url = f'{base_url}{path}'

response = requests.patch(
    url,
    headers={
        'x-api-key': 'your-api-key-here',
        'Content-Type': 'application/json'
    },
    json={
      "events": [
        "combat-start",
        "combat-end"
      ],
      "label": "integration-test-updated",
      "enabled": False
    }
)
data = response.json()
print(data)
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import axios from 'axios';

(async () => {
  const baseUrl = 'http://localhost:3010';
  const path = '/webhooks/1';
  const url = `${baseUrl}${path}`;

  const response = await axios({
    method: 'patch',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
    },
    url,
    data: {
        "events": [
          "combat-start",
          "combat-end"
        ],
        "label": "integration-test-updated",
        "enabled": false
      }
  });
  const data = response.data;
  console.log(data);
})();
```

</TabItem>
<TabItem value="emojicode" label="Emojicode">

```emojicode
📦 sockets 🏠

💭 Emojicode HTTP Client
💭 Compile: emojicodec example.🍇 -o example
💭 Run: ./example

🏁 🍇
  💭 Connection settings
  🔤localhost🔤 ➡️ host
  3010 ➡️ port
  🔤/webhooks/1🔤 ➡️ path

  💭 Request body
  🔤{"events":["combat-start","combat-end"],"label":"integration-test-updated","enabled":false}🔤 ➡️ body

  💭 Build HTTP request
  🔤PATCH /webhooks/1 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 91❌r❌n❌r❌n{"events":["combat-start","combat-end"],"label":"integration-test-updated","enabled":false}🔤 ➡️ request

  💭 Connect and send
  🍺 🆕📞 host port❗ ➡️ socket
  🍺 💬 socket 📇 request❗❗
  
  💭 Read and print response
  🍺 👂 socket 4096❗ ➡️ data
  😀 🍺 🔡 data❗❗
  
  💭 Close socket
  🚪 socket❗
🍉
```

</TabItem>
</Tabs>

#### Response

<VersionedExample method="PATCH" path="/webhooks/:webhookId">

**Status:** 200

```json
{
  "webhook": {
    "consecutiveFailures": 0,
    "createdAt": "2025-01-01T00:00:43Z",
    "enabled": false,
    "events": [
      "combat-start",
      "combat-end"
    ],
    "id": 1000,
    "label": "integration-test-updated",
    "lastDeliveryAt": null,
    "lastError": null,
    "lastStatus": null,
    "updatedAt": "2025-01-01T00:00:22Z",
    "url": "https://example.com/foundry-webhook-test"
  }
}
```

</VersionedExample>


---

## DELETE /webhooks/:webhookId

Delete a webhook

Removes a webhook registration permanently. The relay drops the deliveries that are in flight. A key can delete only the webhooks it created. Any other webhook returns 404.

**Required scope:** `webhooks:manage`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| webhookId | string | ✓ | params | Webhook ID |

### Returns

**object** - success confirmation

### Try It Out

<ApiTester
  method="DELETE"
  path="/webhooks/:webhookId"
  parameters={[{"name":"webhookId","type":"string","required":true,"source":"params"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/webhooks/1';
const url = `${baseUrl}${path}`;

const response = await fetch(url, {
  method: 'DELETE',
  headers: {
    'x-api-key': 'your-api-key-here'
  }
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X DELETE 'http://localhost:3010/webhooks/1' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/webhooks/1'
url = f'{base_url}{path}'

response = requests.delete(
    url,
    headers={
        'x-api-key': 'your-api-key-here'
    }
)
data = response.json()
print(data)
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import axios from 'axios';

(async () => {
  const baseUrl = 'http://localhost:3010';
  const path = '/webhooks/1';
  const url = `${baseUrl}${path}`;

  const response = await axios({
    method: 'delete',
    headers: {
      'x-api-key': 'your-api-key-here'
    },
    url
  });
  const data = response.data;
  console.log(data);
})();
```

</TabItem>
<TabItem value="emojicode" label="Emojicode">

```emojicode
📦 sockets 🏠

💭 Emojicode HTTP Client
💭 Compile: emojicodec example.🍇 -o example
💭 Run: ./example

🏁 🍇
  💭 Connection settings
  🔤localhost🔤 ➡️ host
  3010 ➡️ port
  🔤/webhooks/1🔤 ➡️ path

  💭 Build HTTP request
  🔤DELETE /webhooks/1 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

  💭 Connect and send
  🍺 🆕📞 host port❗ ➡️ socket
  🍺 💬 socket 📇 request❗❗
  
  💭 Read and print response
  🍺 👂 socket 4096❗ ➡️ data
  😀 🍺 🔡 data❗❗
  
  💭 Close socket
  🚪 socket❗
🍉
```

</TabItem>
</Tabs>

#### Response

<VersionedExample method="DELETE" path="/webhooks/:webhookId">

**Status:** 200

```json
{
  "message": "Webhook deleted",
  "success": true
}
```

</VersionedExample>


