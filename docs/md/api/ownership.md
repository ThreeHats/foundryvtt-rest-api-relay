---
tag: ownership
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Ownership

## GET /ownership

Get document ownership

Returns the ownership map of one world document (document.ownership). The response resolves each per-user entry to a user name and a level name, and includes the default level. Address the document with its full UUID (Actor.xyz, Item.abc, JournalEntry.def, ...). The module rejects embedded and compendium documents.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| uuid | string | ✓ | query | Full UUID of the document to read (Actor.xyz, Item.abc, JournalEntry.def, ...) |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The ownership map, default level, and per-user entries

### Try It Out

<ApiTester
  method="GET"
  path="/ownership"
  parameters={[{"name":"uuid","type":"string","required":true,"source":"query"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/ownership';
const params = {
  clientId: 'your-client-id',
  uuid: 'Actor.EXAMPLEID0000001'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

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
curl -X GET 'http://localhost:3010/ownership?clientId=your-client-id&uuid=Actor.EXAMPLEID0000001' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/ownership'
params = {
    'clientId': 'your-client-id',
    'uuid': 'Actor.EXAMPLEID0000001'
}
url = f'{base_url}{path}'

response = requests.get(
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
  const path = '/ownership';
  const params = {
    clientId: 'your-client-id',
    uuid: 'Actor.EXAMPLEID0000001'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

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
  🔤/ownership🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤uuid=Actor.EXAMPLEID0000001🔤 ➡️ uuid
  🔤?🧲clientId🧲&🧲uuid🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /ownership🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/ownership">

**Status:** 200

```json
{
  "uuid": "Actor.EXAMPLEID0000001",
  "type": "get-ownership-result",
  "id": "EXAMPLEID0000001",
  "name": "Updated Test Actor",
  "ownership": {
    "EXAMPLEID0000002": 3,
    "default": 0
  },
  "default": 0,
  "defaultName": "NONE",
  "users": [
    {
      "userId": "EXAMPLEID0000002",
      "name": "Gamemaster",
      "level": 3,
      "levelName": "OWNER"
    }
  ],
  "requestId": "get-ownership_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## PUT /ownership

Set document ownership

Sets an ownership level for a user on one or more world documents through document.update(). Give the level by name (NONE, LIMITED, OBSERVER, OWNER) or by number (0-3). Pass targetUserId "default" to change the fallback level. Address the documents with exactly one of uuid, uuids, or selector ("party" / "friendly-npcs", actors only). When a claimed user handles the request, that user must be a GM.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| targetUserId | string | ✓ | body | User ID or name to grant the level to, or "default" for the document's fallback level |
| level | string | ✓ | body | Ownership level: NONE, LIMITED, OBSERVER, OWNER or 0-3 |
| clientId | string |  | query | Client ID for the Foundry world |
| uuid | string |  | body | Full UUID of one document to update. Pass exactly one of uuid, uuids, selector |
| uuids | array |  | body | Full UUIDs of the documents to update. Pass exactly one of uuid, uuids, selector |
| selector | string |  | body | Actor selector: "party" (all character actors) or "friendly-npcs" (non-character actors with a FRIENDLY prototype token). Pass exactly one of uuid, uuids, selector |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The updated documents' ownership maps and any failures

### Try It Out

<ApiTester
  method="PUT"
  path="/ownership"
  parameters={[{"name":"targetUserId","type":"string","required":true,"source":"body"},{"name":"level","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"uuid","type":"string","required":false,"source":"body"},{"name":"uuids","type":"array","required":false,"source":"body"},{"name":"selector","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/ownership';
const params = {
  clientId: 'your-client-id'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'PUT',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
      "uuid": "Actor.EXAMPLEID0000001",
      "targetUserId": "EXAMPLEID0000002",
      "level": "OBSERVER"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X PUT 'http://localhost:3010/ownership?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"uuid":"Actor.EXAMPLEID0000001","targetUserId":"EXAMPLEID0000002","level":"OBSERVER"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/ownership'
params = {
    'clientId': 'your-client-id'
}
url = f'{base_url}{path}'

response = requests.put(
    url,
    params=params,
    headers={
        'x-api-key': 'your-api-key-here',
        'Content-Type': 'application/json'
    },
    json={
      "uuid": "Actor.EXAMPLEID0000001",
      "targetUserId": "EXAMPLEID0000002",
      "level": "OBSERVER"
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
  const path = '/ownership';
  const params = {
    clientId: 'your-client-id'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'put',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
    },
    url,
    data: {
        "uuid": "Actor.EXAMPLEID0000001",
        "targetUserId": "EXAMPLEID0000002",
        "level": "OBSERVER"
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
  🔤/ownership🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"uuid":"Actor.EXAMPLEID0000001","targetUserId":"EXAMPLEID0000002","level":"OBSERVER"}🔤 ➡️ body

  💭 Build HTTP request
  🔤PUT /ownership🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="PUT" path="/ownership">

**Status:** 200

```json
{
  "targetUserId": "EXAMPLEID0000002",
  "targetUserName": "Gamemaster",
  "level": 2,
  "levelName": "OBSERVER",
  "updated": [
    {
      "uuid": "Actor.EXAMPLEID0000001",
      "type": "Actor",
      "id": "EXAMPLEID0000001",
      "name": "Updated Test Actor",
      "ownership": {
        "EXAMPLEID0000002": 2,
        "default": 0
      },
      "default": 0,
      "defaultName": "NONE",
      "users": [
        {
          "userId": "EXAMPLEID0000002",
          "name": "Gamemaster",
          "level": 2,
          "levelName": "OBSERVER"
        }
      ]
    }
  ],
  "failed": [],
  "type": "set-ownership-result",
  "requestId": "set-ownership_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## DELETE /ownership

Clear document ownership

Removes the ownership entry for one user from one or more world documents. The user then reverts to the document default level. Omit targetUserId to remove every per-user entry. Address the documents with exactly one of uuid, uuids, or selector. To change the fallback level, use PUT /ownership with targetUserId "default". When a claimed user handles the request, that user must be a GM.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| uuid | string |  | query | Full UUID of one document to clear. Pass exactly one of uuid, uuids, selector |
| uuids | array |  | body | Full UUIDs of the documents to clear. Pass exactly one of uuid, uuids, selector |
| selector | string |  | query | Actor selector: "party" or "friendly-npcs". Pass exactly one of uuid, uuids, selector |
| targetUserId | string |  | query | User ID or name whose ownership entry is removed. Omit to remove every per-user entry. "default" is not a valid target |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The updated documents' ownership maps and any failures

### Try It Out

<ApiTester
  method="DELETE"
  path="/ownership"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"uuid","type":"string","required":false,"source":"query"},{"name":"uuids","type":"array","required":false,"source":"body"},{"name":"selector","type":"string","required":false,"source":"query"},{"name":"targetUserId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/ownership';
const params = {
  clientId: 'your-client-id',
  uuid: 'Actor.EXAMPLEID0000002',
  targetUserId: 'EXAMPLEID0000001'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'DELETE',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({})
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X DELETE 'http://localhost:3010/ownership?clientId=your-client-id&uuid=Actor.EXAMPLEID0000002&targetUserId=EXAMPLEID0000001' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/ownership'
params = {
    'clientId': 'your-client-id',
    'uuid': 'Actor.EXAMPLEID0000002',
    'targetUserId': 'EXAMPLEID0000001'
}
url = f'{base_url}{path}'

response = requests.delete(
    url,
    params=params,
    headers={
        'x-api-key': 'your-api-key-here',
        'Content-Type': 'application/json'
    },
    json={}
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
  const path = '/ownership';
  const params = {
    clientId: 'your-client-id',
    uuid: 'Actor.EXAMPLEID0000002',
    targetUserId: 'EXAMPLEID0000001'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'delete',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
    },
    url,
    data: {}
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
  🔤/ownership🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤uuid=Actor.EXAMPLEID0000002🔤 ➡️ uuid
  🔤targetUserId=EXAMPLEID0000001🔤 ➡️ targetUserId
  🔤?🧲clientId🧲&🧲uuid🧲&🧲targetUserId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{}🔤 ➡️ body

  💭 Build HTTP request
  🔤DELETE /ownership🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="DELETE" path="/ownership">

**Status:** 200

```json
{
  "targetUserId": "EXAMPLEID0000001",
  "targetUserName": "Gamemaster",
  "updated": [
    {
      "uuid": "Actor.EXAMPLEID0000002",
      "type": "Actor",
      "id": "EXAMPLEID0000002",
      "name": "Updated Test Actor",
      "ownership": {
        "default": 0
      },
      "default": 0,
      "defaultName": "NONE",
      "users": []
    }
  ],
  "failed": [],
  "type": "clear-ownership-result",
  "requestId": "clear-ownership_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


