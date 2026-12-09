---
tag: session
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Session

## POST /session-handshake

Create a handshake token for secure authentication

The relay opens x-foundry-url from its own host, thus the relay must be able to reach that address. For a relay in a container, localhost is the container and not the computer that runs Foundry. Use the LAN address of the Foundry host, host.docker.internal, or the service name of Foundry in the same compose file. The relay refuses a loopback address, a CGNAT address (100.64.0.0/10) and an IPv6 ULA address unless FOUNDRY_URL_ALLOWLIST permits it. The user in x-username must be a Gamemaster (role 4), because the module connects only for a Gamemaster.

**Required scope:** `session:manage`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| x-api-key | string | ✓ | header | API key header |
| x-foundry-url | string | ✓ | header | URL of the Foundry server as the relay reaches it, for example http://192.168.1.42:30000 |
| x-username | string | ✓ | header | Name of a Foundry user with the Gamemaster role |
| x-world-name | string |  | header | World name header |

### Returns

**object** - Handshake token and encryption details

### Try It Out

<ApiTester
  method="POST"
  path="/session-handshake"
  parameters={[{"name":"x-api-key","type":"string","required":true,"source":"header"},{"name":"x-foundry-url","type":"string","required":true,"source":"header"},{"name":"x-username","type":"string","required":true,"source":"header"},{"name":"x-world-name","type":"string","required":false,"source":"header"}]}
/>

---

## POST /start-session

Start a headless Foundry session

The relay opens the Foundry world in a headless Chrome browser and logs in. Only the account that made the handshake can use its token. The relay answers 408 when the session did not start, 503 when headless sessions are off or the relay could not make the connection token for the session. The Foundry user must be a Gamemaster (role 4). For a different user, the start fails, because the module does not connect.

**Required scope:** `session:manage`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| handshakeToken | string | ✓ | body | The token received from session-handshake |
| encryptedPassword | string | ✓ | body | Password encrypted with the public key |
| x-api-key | string | ✓ | header | API key header |

### Returns

**object** - Session information including sessionId and clientId

### Try It Out

<ApiTester
  method="POST"
  path="/start-session"
  parameters={[{"name":"handshakeToken","type":"string","required":true,"source":"body"},{"name":"encryptedPassword","type":"string","required":true,"source":"body"},{"name":"x-api-key","type":"string","required":true,"source":"header"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
// Step 1: Get handshake credentials
const baseUrl = 'http://localhost:3010';
const apiKey = 'your-api-key';

const handshakeResponse = await fetch(`${baseUrl}/session-handshake`, {
  method: 'POST',
  headers: {
    'x-api-key': apiKey,
    'x-foundry-url': 'http://localhost:30000',
    'x-world-name': 'my-world',
    'x-username': 'Gamemaster'
  }
});
const { token, publicKey, nonce } = await handshakeResponse.json();

// Step 2: Encrypt password using Web Crypto API (RSA-OAEP with SHA-256)
const password = 'your-password';
const payload = JSON.stringify({ password, nonce });

// Import the public key
const pemContents = publicKey
  .replace('-----BEGIN PUBLIC KEY-----', '')
  .replace('-----END PUBLIC KEY-----', '')
  .replace(/\n/g, '');
const binaryKey = Uint8Array.from(atob(pemContents), c => c.charCodeAt(0));

const cryptoKey = await crypto.subtle.importKey(
  'spki',
  binaryKey,
  { name: 'RSA-OAEP', hash: 'SHA-256' },
  false,
  ['encrypt']
);

// Encrypt the payload
const encrypted = await crypto.subtle.encrypt(
  { name: 'RSA-OAEP' },
  cryptoKey,
  new TextEncoder().encode(payload)
);
const encryptedPassword = btoa(String.fromCharCode(...new Uint8Array(encrypted)));

// Step 3: Start the session
const sessionResponse = await fetch(`${baseUrl}/start-session`, {
  method: 'POST',
  headers: {
    'x-api-key': apiKey,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({ handshakeToken: token, encryptedPassword })
});
const { sessionId, clientId } = await sessionResponse.json();
console.log('Session started:', { sessionId, clientId });
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
# Session creation requires encryption - use the JavaScript, Python, or TypeScript examples.
# 
# The flow is:
# 1. POST /session-handshake to get token, publicKey, nonce
# 2. Encrypt JSON payload { password, nonce } with RSA-OAEP using publicKey
# 3. POST /start-session with { handshakeToken, encryptedPassword }
#
# Example handshake request:
curl -X POST 'http://localhost:3010/session-handshake' \
  -H "x-api-key: your-api-key" \
  -H "x-foundry-url: http://localhost:30000" \
  -H "x-world-name: my-world" \
  -H "x-username: Gamemaster"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests
from cryptography.hazmat.primitives import serialization, hashes
from cryptography.hazmat.primitives.asymmetric import padding
import base64
import json

base_url = 'http://localhost:3010'
api_key = 'your-api-key'

# Step 1: Get handshake credentials
handshake_response = requests.post(
    f'{base_url}/session-handshake',
    headers={
        'x-api-key': api_key,
        'x-foundry-url': 'http://localhost:30000',
        'x-world-name': 'my-world',
        'x-username': 'Gamemaster'
    }
)
handshake_data = handshake_response.json()
token = handshake_data['token']
public_key_pem = handshake_data['publicKey']
nonce = handshake_data['nonce']

# Step 2: Encrypt password using RSA-OAEP with SHA-256
password = 'your-password'
payload = json.dumps({'password': password, 'nonce': nonce})

public_key = serialization.load_pem_public_key(public_key_pem.encode())
encrypted = public_key.encrypt(
    payload.encode(),
    padding.OAEP(
        mgf=padding.MGF1(algorithm=hashes.SHA256()),
        algorithm=hashes.SHA256(),
        label=None
    )
)
encrypted_password = base64.b64encode(encrypted).decode()

# Step 3: Start the session
session_response = requests.post(
    f'{base_url}/start-session',
    headers={'x-api-key': api_key},
    json={'handshakeToken': token, 'encryptedPassword': encrypted_password}
)
session_data = session_response.json()
print('Session started:', session_data)
```

</TabItem>
<TabItem value="typescript" label="TypeScript">

```typescript
import crypto from 'crypto';

// Step 1: Get handshake credentials
const baseUrl = 'http://localhost:3010';
const apiKey = 'your-api-key';

const handshakeResponse = await fetch(`${baseUrl}/session-handshake`, {
  method: 'POST',
  headers: {
    'x-api-key': apiKey,
    'x-foundry-url': 'http://localhost:30000',
    'x-world-name': 'my-world',
    'x-username': 'Gamemaster'
  }
});
const { token, publicKey, nonce } = await handshakeResponse.json();

// Step 2: Encrypt password using Node.js crypto (RSA-OAEP with SHA-256)
const password = 'your-password';
const payload = JSON.stringify({ password, nonce });
const encryptedPassword = crypto.publicEncrypt(
  { key: publicKey, padding: crypto.constants.RSA_PKCS1_OAEP_PADDING, oaepHash: 'sha256' },
  Buffer.from(payload, 'utf8')
).toString('base64');

// Step 3: Start the session
const sessionResponse = await fetch(`${baseUrl}/start-session`, {
  method: 'POST',
  headers: {
    'x-api-key': apiKey,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({ handshakeToken: token, encryptedPassword })
});
const { sessionId, clientId } = await sessionResponse.json();
console.log('Session started:', { sessionId, clientId });
```

</TabItem>
<TabItem value="emojicode" label="Emojicode">

```emojicode
Just don't 😂
```

</TabItem>
</Tabs>

#### Response

<VersionedExample method="POST" path="/start-session">

**Status:** 200

```json
{
  "clientId": "your-client-id",
  "sessionId": "00000000-0000-4000-8000-000000000000",
  "success": true
}
```

</VersionedExample>


---

## DELETE /end-session

Stop a headless Foundry session

Only the account that started the session can stop it. An unknown session and a session of another account both give 404.

**Required scope:** `session:manage`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| sessionId | string | ✓ | query | The ID of the session to end |
| x-api-key | string | ✓ | header | API key header |

### Returns

**object** - Status of the operation

### Try It Out

<ApiTester
  method="DELETE"
  path="/end-session"
  parameters={[{"name":"sessionId","type":"string","required":true,"source":"query"},{"name":"x-api-key","type":"string","required":true,"source":"header"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/end-session';
const params = {
  sessionId: '00000000-0000-4000-8000-000000000000'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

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
curl -X DELETE 'http://localhost:3010/end-session?sessionId=00000000-0000-4000-8000-000000000000' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/end-session'
params = {
    'sessionId': '00000000-0000-4000-8000-000000000000'
}
url = f'{base_url}{path}'

response = requests.delete(
    url,
    params=params,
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
  const path = '/end-session';
  const params = {
    sessionId: '00000000-0000-4000-8000-000000000000'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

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
  🔤/end-session🔤 ➡️ path

  💭 Query parameters
  🔤sessionId=00000000-0000-4000-8000-000000000000🔤 ➡️ sessionId
  🔤?🧲sessionId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤DELETE /end-session🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="DELETE" path="/end-session">

**Status:** 200

```json
{
  "message": "Session ended",
  "status": "ok"
}
```

</VersionedExample>


---

## GET /session

Get all active headless Foundry sessions

**Required scope:** `session:manage`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| x-api-key | string | ✓ | header | API key header |

### Returns

**object** - List of active sessions for the current API key

### Try It Out

<ApiTester
  method="GET"
  path="/session"
  parameters={[{"name":"x-api-key","type":"string","required":true,"source":"header"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/session';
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
curl -X GET 'http://localhost:3010/session' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/session'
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
  const path = '/session';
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
  🔤/session🔤 ➡️ path

  💭 Build HTTP request
  🔤GET /session HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/session">

**Status:** 200

```json
{
  "activeSessions": [
    {
      "clientId": "your-client-id",
      "foundryUrl": "http://example.com:30000",
      "foundryVersion": "12.343",
      "lastActivity": 1735689625000,
      "sessionId": "00000000-0000-4000-8000-000000000000",
      "startedAt": 1735689620000,
      "systemId": "dnd5e",
      "systemTitle": "Dungeons & Dragons Fifth Edition",
      "systemVersion": "4.4.4",
      "username": "Gamemaster",
      "worldId": "test-world",
      "worldName": "test-world",
      "worldTitle": "Test World"
    }
  ]
}
```

</VersionedExample>


