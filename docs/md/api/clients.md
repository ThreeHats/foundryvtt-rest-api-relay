---
tag: clients
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Clients

## GET /clients

Get all connected clients for the authenticated API key

Returns a list of all Foundry VTT clients that are connected under the given API key, with their connection details and world information. Each client has maxUploadSizeMB: the largest POST /upload body for that world. It is MAX_UPLOAD_SIZE_MB when the module of the world takes chunked uploads (module 4.0.0 or later), else the smaller of MAX_UPLOAD_SIZE_MB and 250. When MAX_UPLOAD_SIZE_MB is 0 (no limit), the value is 1048576 for such a module and 250 for an older one.

**Required scope:** `clients:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| x-api-key | string |  | header | API key for authentication |

### Returns

**array** - Object containing total count and array of connected client details

### Try It Out

<ApiTester
  method="GET"
  path="/clients"
  parameters={[{"name":"x-api-key","type":"string","required":false,"source":"header"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/clients';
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
curl -X GET 'http://localhost:3010/clients' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/clients'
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
  const path = '/clients';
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
  🔤/clients🔤 ➡️ path

  💭 Build HTTP request
  🔤GET /clients HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/clients">

**Status:** 200

```json
{
  "clients": [
    {
      "clientId": "your-client-id",
      "instanceId": "local",
      "lastSeen": 1735689629000,
      "connectedSince": 1735689645000,
      "worldId": "test-world",
      "worldTitle": "Test World",
      "foundryVersion": "12.343",
      "systemId": "dnd5e",
      "systemTitle": "Dungeons & Dragons Fifth Edition",
      "systemVersion": "4.4.4",
      "publicUrl": "http://example.com:30000",
      "ipAddress": "172.20.0.2:54321",
      "tokenName": "headless session 2025-01-01 00:00",
      "isOnline": true,
      "maxUploadSizeMB": 500
    },
    {
      "clientId": "your-client-id",
      "instanceId": "local",
      "lastSeen": 1735689689000,
      "connectedSince": 1735689705000,
      "worldId": "test-world",
      "worldTitle": "Test World",
      "foundryVersion": "13.351",
      "systemId": "dnd5e",
      "systemTitle": "Dungeons & Dragons Fifth Edition",
      "systemVersion": "5.3.3",
      "publicUrl": "http://example.com:30000",
      "ipAddress": "172.20.0.2:54321",
      "tokenName": "headless session 2025-01-01 00:00",
      "isOnline": true,
      "maxUploadSizeMB": 500
    },
    {
      "clientId": "your-client-id",
      "instanceId": "local",
      "lastSeen": 1735689749000,
      "connectedSince": 1735689765000,
      "worldId": "test-world",
      "worldTitle": "Test World",
      "foundryVersion": "14.371",
      "systemId": "dnd5e",
      "systemTitle": "Dungeons & Dragons Fifth Edition",
      "systemVersion": "6.0.6",
      "publicUrl": "http://example.com:30000",
      "ipAddress": "172.20.0.2:54321",
      "tokenName": "headless session 2025-01-01 00:00",
      "isOnline": true,
      "maxUploadSizeMB": 500
    }
  ],
  "total": 3
}
```

</VersionedExample>


