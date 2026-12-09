---
tag: utility
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Utility

## GET /selected

Get selected token(s)

Returns the selected tokens in the Foundry VTT client.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The selected token(s)

### Try It Out

<ApiTester
  method="GET"
  path="/selected"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/selected';
const params = {
  clientId: 'your-client-id'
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
curl -X GET 'http://localhost:3010/selected?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/selected'
params = {
    'clientId': 'your-client-id'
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
  const path = '/selected';
  const params = {
    clientId: 'your-client-id'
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
  🔤/selected🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /selected🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/selected">

**Status:** 200

```json
{
  "type": "selected-result",
  "requestId": "selected_1735689600000_1-0a1b2c3d",
  "success": true,
  "selected": [
    {
      "tokenUuid": "Scene.EXAMPLEID0000001.Token.EXAMPLEID0000002",
      "actorUuid": "Scene.EXAMPLEID0000001.Token.EXAMPLEID0000002.Actor.EXAMPLEID0000003"
    }
  ]
}
```

</VersionedExample>


---

## GET /players

Get players/users

Returns a list of all users in the Foundry VTT world. Use it to find valid userId values for permission-scoped API calls.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - List of users with their IDs, names, roles, and active status

### Try It Out

<ApiTester
  method="GET"
  path="/players"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/players';
const params = {
  clientId: 'your-client-id'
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
curl -X GET 'http://localhost:3010/players?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/players'
params = {
    'clientId': 'your-client-id'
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
  const path = '/players';
  const params = {
    clientId: 'your-client-id'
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
  🔤/players🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /players🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/players">

**Status:** 200

```json
{
  "type": "players-result",
  "requestId": "players_1735689600000_1-0a1b2c3d",
  "users": [
    {
      "id": "EXAMPLEID0000001",
      "name": "Gamemaster",
      "role": 4,
      "isGM": true,
      "active": true,
      "color": "#3f51b5",
      "avatar": "icons/svg/mystery-man.svg"
    }
  ]
}
```

</VersionedExample>


---

## POST /select

Select token(s)

Selects one or more tokens in the Foundry VTT client.

**Required scope:** `canvas:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| uuids | array |  | body | Array of UUIDs to select |
| name | string |  | body | Name of the token(s) to select |
| data | object |  | body | Data to match for selection (e.g., "data.attributes.hp.value": 20) |
| overwrite | boolean |  | body | Whether to overwrite existing selection |
| all | boolean |  | body | Whether to select all tokens on the canvas |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The selected token(s)

### Try It Out

<ApiTester
  method="POST"
  path="/select"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"uuids","type":"array","required":false,"source":"body"},{"name":"name","type":"string","required":false,"source":"body"},{"name":"data","type":"object","required":false,"source":"body"},{"name":"overwrite","type":"boolean","required":false,"source":"body"},{"name":"all","type":"boolean","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/select';
const params = {
  clientId: 'your-client-id'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'POST',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
      "all": true,
      "overwrite": true
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/select?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"all":true,"overwrite":true}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/select'
params = {
    'clientId': 'your-client-id'
}
url = f'{base_url}{path}'

response = requests.post(
    url,
    params=params,
    headers={
        'x-api-key': 'your-api-key-here'
    },
    json={
      "all": True,
      "overwrite": True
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
  const path = '/select';
  const params = {
    clientId: 'your-client-id'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'post',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
    },
    url,
    data: {
        "all": true,
        "overwrite": true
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
  🔤/select🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"all":true,"overwrite":true}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /select🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/select">

**Status:** 200

```json
{
  "type": "select-result",
  "requestId": "select_1735689600000_1-0a1b2c3d",
  "success": true,
  "count": 1,
  "message": "1 entities selected",
  "selected": [
    "Scene.EXAMPLEID0000001.Token.EXAMPLEID0000002"
  ]
}
```

</VersionedExample>


---

## GET /world-info

Get full world information

Returns a single object with world name, game system, Foundry version, all modules (with active status), all users (with online status), and the active scene. An API client can use it to discover the world state.

**Required scope:** `world:info`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - World information object

### Try It Out

<ApiTester
  method="GET"
  path="/world-info"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/world-info';
const params = {
  clientId: 'your-client-id'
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
curl -X GET 'http://localhost:3010/world-info?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/world-info'
params = {
    'clientId': 'your-client-id'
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
  const path = '/world-info';
  const params = {
    clientId: 'your-client-id'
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
  🔤/world-info🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /world-info🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/world-info">

**Status:** 200

```json
{
  "type": "world-info-result",
  "requestId": "world-info_1735689600000_1-0a1b2c3d",
  "data": {
    "world": {
      "id": "test-world",
      "title": "Test World"
    },
    "paused": false,
    "system": {
      "id": "dnd5e",
      "title": "Dungeons & Dragons Fifth Edition",
      "version": "4.4.4"
    },
    "foundryVersion": "12.343",
    "modules": [
      {
        "id": "dae",
        "title": "Dynamic effects using Active Effects (DAE)",
        "version": "12.0.29",
        "active": true
      },
      {
        "id": "foundry-rest-api",
        "title": "Foundry REST API",
        "version": "0.0.0-dev",
        "active": true
      },
      {
        "id": "foundryvtt-simple-calendar",
        "title": "Simple Calendar",
        "version": "2.4.18",
        "active": true
      },
      {
        "id": "lib-wrapper",
        "title": "libWrapper",
        "version": "1.13.5.1",
        "active": true
      },
      {
        "id": "midi-qol",
        "title": "Midi QOL",
        "version": "12.4.55",
        "active": true
      },
      {
        "id": "socketlib",
        "title": "socketlib",
        "version": "v1.1.4",
        "active": true
      }
    ],
    "users": [
      {
        "id": "EXAMPLEID0000001",
        "name": "Gamemaster",
        "role": 4,
        "isGM": true,
        "active": true,
        "color": "#3f51b5",
        "avatar": "icons/svg/mystery-man.svg"
      }
    ],
    "activeScene": {
      "id": "EXAMPLEID0000002",
      "name": "test-scene-updated"
    }
  }
}
```

</VersionedExample>


---

## GET /environment-export

Export the full environment

Returns the Foundry, system, and module versions with their manifests and compatibility ranges. It also returns the core and system versions of the world, every persisted world setting, the client settings of the caller, and the user list with roles. This endpoint is GM-only. It needs the `environment:export` scope, which is not a default scope. The module replaces a setting value that looks like a secret with [redacted], and the warnings list names each such value. This is a best effort: the module knows common key names and value forms only. Thus a secret that a third-party module stores can stay in the export. On Foundry v13 and later, settings.user has the user-scope settings, one object for each user ID. It is absent when the world stores none.

**Required scope:** `environment:export`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Environment export object

### Try It Out

<ApiTester
  method="GET"
  path="/environment-export"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/environment-export';
const params = {
  clientId: 'your-client-id'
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
curl -X GET 'http://localhost:3010/environment-export?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/environment-export'
params = {
    'clientId': 'your-client-id'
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
  const path = '/environment-export';
  const params = {
    clientId: 'your-client-id'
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
  🔤/environment-export🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /environment-export🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/environment-export">

**Status:** 200

```json
{
  "data": {
    "foundry": {
      "version": "12.343",
      "generation": 12
    },
    "system": {
      "id": "dnd5e",
      "version": "4.4.4",
      "manifest": "https://raw.githubusercontent.com/foundryvtt/dnd5e/master/system.json",
      "compatibility": {
        "minimum": "12.331",
        "verified": "13",
        "maximum": null
      }
    },
    "modules": [
      {
        "id": "dae",
        "title": "Dynamic effects using Active Effects (DAE)",
        "version": "12.0.29",
        "active": true,
        "manifest": "https://example.com/tposney/dae/raw/dndv4/package/module.json",
        "compatibility": {
          "minimum": "12.0",
          "verified": "12.331",
          "maximum": "13.999"
        }
      },
      {
        "id": "foundry-rest-api",
        "title": "Foundry REST API",
        "version": "0.0.0-dev",
        "active": true,
        "manifest": null,
        "compatibility": {
          "minimum": "12",
          "verified": "14",
          "maximum": null
        }
      },
      {
        "id": "foundryvtt-simple-calendar",
        "title": "Simple Calendar",
        "version": "2.4.18",
        "active": true,
        "manifest": "https://github.com/vigoren/foundryvtt-simple-calendar/releases/latest/download/module.json",
        "compatibility": {
          "minimum": "10",
          "verified": "12",
          "maximum": null
        }
      },
      {
        "id": "lib-wrapper",
        "title": "libWrapper",
        "version": "1.13.5.1",
        "active": true,
        "manifest": "https://github.com/ruipin/fvtt-lib-wrapper/releases/latest/download/module.json",
        "compatibility": {
          "minimum": "0.6.5",
          "verified": "14",
          "maximum": null
        }
      },
      {
        "id": "midi-qol",
        "title": "Midi QOL",
        "version": "12.4.55",
        "active": true,
        "manifest": "https://example.com/tposney/midi-qol/raw/v12dnd4/package/module.json",
        "compatibility": {
          "minimum": "12.331",
          "verified": "12.331",
          "maximum": "12.999"
        }
      },
      {
        "id": "socketlib",
        "title": "socketlib",
        "version": "v1.1.4",
        "active": true,
        "manifest": "https://github.com/farling42/foundryvtt-socketlib/releases/latest/download/module.json",
        "compatibility": {
          "minimum": "11",
          "verified": "14",
          "maximum": null
        }
      }
    ],
    "world": {
      "id": "test-world",
      "title": "Test World",
      "coreVersion": "12.343",
      "systemVersion": "4.4.4"
    },
    "settings": {
      "world": {
        "core.compendiumConfiguration": {
          "dnd5e.actors24": {
            "folder": "EXAMPLEID0000001"
          },
          "dnd5e.backgrounds": {
            "folder": "EXAMPLEID0000002"
          },
          "dnd5e.classes": {
            "folder": "EXAMPLEID0000002"
          },
          "dnd5e.classes24": {
            "folder": "EXAMPLEID0000001"
          },
          "dnd5e.classfeatures": {
            "folder": "EXAMPLEID0000002"
          },
          "dnd5e.content24": {
            "folder": "EXAMPLEID0000001"
          },
          "dnd5e.equipment24": {
            "folder": "EXAMPLEID0000001"
          },
          "dnd5e.feats24": {
            "folder": "EXAMPLEID0000001"
          },
          "dnd5e.heroes": {
            "folder": "EXAMPLEID0000003"
          },
          "dnd5e.items": {
            "folder": "EXAMPLEID0000004"
          },
          "dnd5e.monsterfeatures": {
            "folder": "EXAMPLEID0000005"
          },
          "dnd5e.monsters": {
            "folder": "EXAMPLEID0000005"
          },
          "dnd5e.origins24": {
            "folder": "EXAMPLEID0000001"
          },
          "dnd5e.races": {
            "folder": "EXAMPLEID0000002"
          },
          "dnd5e.rules": {
            "folder": "EXAMPLEID0000003"
          },
          "dnd5e.spells": {
            "folder": "EXAMPLEID0000004"
          },
          "dnd5e.spells24": {
            "folder": "EXAMPLEID0000001"
          },
          "dnd5e.subclasses": {
            "folder": "EXAMPLEID0000002"
          },
          "dnd5e.tables": {
            "folder": "EXAMPLEID0000003"
          },
          "dnd5e.tables24": {
            "folder": "EXAMPLEID0000001"
          },
          "dnd5e.tradegoods": {
            "folder": "EXAMPLEID0000004"
          }
        },
        "core.moduleConfiguration": {
          "foundry-rest-api": true,
          "foundryvtt-simple-calendar": true,
          "lib-wrapper": true,
          "socketlib": true,
          "dae": true,
          "midi-qol": true
        },
        "core.nue.shownTips": true,
        "core.permissions": {
          "ACTOR_CREATE": [
            3,
            4
          ],
          "BROADCAST_AUDIO": [
            2,
            3,
            4
          ],
          "BROADCAST_VIDEO": [
            2,
            3,
            4
          ],
          "CARDS_CREATE": [
            3,
            4
          ],
          "DRAWING_CREATE": [
            2,
            3,
            4
          ],
          "ITEM_CREATE": [
            3,
            4
          ],
          "FILES_BROWSE": [
            2,
            3,
            4
          ],
          "FILES_UPLOAD": [
            3,
            4
          ],
          "JOURNAL_CREATE": [
            2,
            3,
            4
          ],
          "MACRO_SCRIPT": [
            1,
            2,
            3,
            4
          ],
          "MANUAL_ROLLS": [
            2,
            3,
            4
          ],
          "MESSAGE_WHISPER": [
            1,
            2,
            3,
            4
          ],
          "NOTE_CREATE": [
            2,
            3,
            4
          ],
          "PING_CANVAS": [
            1,
            2,
            3,
            4
          ],
          "PLAYLIST_CREATE": [
            3,
            4
          ],
          "SETTINGS_MODIFY": [
            3,
            4
          ],
          "SHOW_CURSOR": [
            1,
            2,
            3,
            4
          ],
          "SHOW_RULER": [
            1,
            2,
            3,
            4
          ],
          "TEMPLATE_CREATE": [
            1,
            2,
            3,
            4
          ],
          "TOKEN_CREATE": [
            3,
            4
          ],
          "TOKEN_DELETE": [
            3,
            4
          ],
          "TOKEN_CONFIGURE": [
            2,
            3,
            4
          ],
          "WALL_DOORS": [
            1,
            2,
            3,
            4
          ]
        },
        "core.time": 1735689608,
        "dnd5e.systemMigrationVersion": "4.4.4",
        "foundry-rest-api.allowExecuteJs": true,
        "foundry-rest-api.allowMacroExecute": true,
        "foundry-rest-api.allowMacroWrite": true,
        "foundry-rest-api.clientId": "your-client-id",
        "foundry-rest-api.codeExecutionPermission": 4,
        "foundry-rest-api.pairedRelayUrl": "ws://relay:3010",
        "foundry-rest-api.wsRelayUrl": "ws://relay:3010",
        "midi-qol.ConfigSettings": {
          "addChatDamageButtons": "none",
          "addDead": "none",
          "addFakeDice": false,
          "addWounded": 0,
          "addWoundedStyle": "none",
          "activityNamePrefix": true,
          "activationAutomation": "chat",
          "midiWoundedCondition": "none",
          "midiDeadCondition": "none",
          "midiUnconsciousCondition": "none",
          "allowUseMacro": false,
          "allowActorUseMacro": false,
          "attackPerTarget": false,
          "autoApplyDamage": "none",
          "playerDamageCard": "none",
          "playerCardDamageDifferent": false,
          "hidePlayerDamageCard": true,
          "autoCEEffects": "none",
          "autoCheckHit": "all",
          "autoCheckSaves": "whisper",
          "autoFastForward": "all",
          "autoItemEffects": "off",
          "autoRemoveSummonedCreature": false,
          "autoRemoveTemplate": true,
          "autoRemoveInstantaneousTemplate": false,
          "autoRollAttack": true,
          "autoRollDamage": "always",
          "autoCompleteWorkflow": false,
          "saveDROrder": "SaveDRdr",
          "autoTarget": "none",
          "averageDamage": "none",
          "checkSaveText": false,
          "checkTwoHanded": false,
          "chooseAmmunition": true,
          "collapsibleTargets": true,
          "concentrationAutomation": false,
          "confirmAmmunition": false,
          "gmConfirmAmmunition": false,
          "consumeResource": "none",
          "convenientEffectsReaction": "Reaction",
          "criticalSound": "sounds/dice.wav",
          "customSoundsPlaylist": "none",
          "damageImmunities": "none",
          "damageImmunityMultiplier": 0,
          "damageResistanceMultiplier": 0.5,
          "damageVulnerabilityMultiplier": 2,
          "defaultSaveMultiplier": 0.5,
          "diceSound": "sounds/dice.wav",
          "displayHitResultNumeric": true,
          "displaySaveAdvantage": true,
          "displaySaveDC": true,
          "doConcentrationCheck": "chat",
          "griddedGridless": false,
          "gridlessFudge": 0,
          "doReactions": "all",
          "effectActivation": false,
          "enableDDBGL": false,
          "enforceReactions": "none",
          "enforceBonusActions": "none",
          "enforceSingleWeaponTarget": false,
          "fixStickyKeys": true,
          "fumbleSound": "sounds/dice.wav",
          "ghostRolls": false,
          "gmAutoAttack": true,
          "gmAutoDamage": "always",
          "gmAutoFastForwardAttack": true,
          "gmAutoFastForwardDamage": true,
          "gmConsumeResource": "none",
          "gmDoReactions": "all",
          "gmHide3dDice": false,
          "gmLateTargeting": "none",
          "gmRemoveButtons": "all",
          "gmAttackDamageCards": false,
          "hideRollDetails": "none",
          "ignoreSpellReactionRestriction": false,
          "itemRollStartWorkflow": false,
          "itemUseSound": "",
          "keepRollStats": false,
          "keyMapping": {
            "DND5E.Advantage": "altKey",
            "DND5E.Critical": "altKey",
            "DND5E.Disadvantage": "ctrlKey",
            "DND5E.Versatile": "shiftKey"
          },
          "mergeCardCondensed": false,
          "mergeCardMulti": false,
          "mergeCardMultiDamage": false,
          "midiFieldsTab": true,
          "midiPropertiesTabRole": 1,
          "confirmAttackDamage": "none",
          "highlightSuccess": false,
          "highLightCriticalAttackOnly": false,
          "markPlayerDefeated": false,
          "markNonPlayerDefeated": false,
          "optionalRulesEnabled": true,
          "paranoidGM": false,
          "playerRollSaves": "none",
          "playerSaveTimeout": 0,
          "playerStatsOnly": false,
          "potionUseSound": "",
          "quickSettings": true,
          "rangeTarget": "none",
          "useTemplateRangedTargeting": false,
          "reactionTimeout": 10,
          "recordAOO": "none",
          "removeButtons": "all",
          "removeConcentration": true,
          "removeConcentrationEffects": "effects",
          "playerRequireAmmunition": false,
          "gmRequireAmmunition": false,
          "requireMagical": "off",
          "requiresTargets": "none",
          "rollNPCLinkedSaves": "auto",
          "rollNPCSaves": "auto",
          "rollChecksBlind": [],
          "rollSavesBlind": [],
          "rollSkillsBlind": [],
          "saveStatsEvery": 20,
          "showDSN": true,
          "showFastForward": false,
          "showItemDetails": "all",
          "showReactionAttackRoll": "all",
          "showReactionChatMessage": false,
          "singleConcentrationRoll": true,
          "skillAbilityCheckAdvantage": true,
          "spellHitSound": "",
          "spellUseSound": "",
          "spellUseSoundRanged": "",
          "tempHPDamageConcentrationCheck": false,
          "concentrationIncapacitatedConditionCheck": false,
          "toggleOptionalRules": false,
          "useCustomSounds": true,
          "usePlayerPortrait": false,
          "useTokenNames": false,
          "undoChatColor": "Delete",
          "undoWorkflow": false,
          "useDamageDetail": false,
          "weaponHitSound": "",
          "weaponUseSound": "",
          "weaponUseSoundRanged": "",
          "rollAlternate": "off",
          "optionalRules": {
            "actionSpecialDurationImmediate": false,
            "activeDefence": false,
            "activeDefenceShow": "selfroll",
            "challengeModeArmor": "none",
            "challengeModeArmorScale": false,
            "checkFlanking": "off",
            "checkRange": "longFail",
            "coverCalculation": "none",
            "displayBonusRolls": true,
            "criticalNat20": false,
            "criticalSaves": false,
            "distanceIncludesHeight": false,
            "incapacitated": "nothing",
            "invisAdvantage": "RAW",
            "hiddenAdvantage": "none",
            "maxDRValue": false,
            "DRAllPerDamageDetail": true,
            "nearbyAllyRanged": 0,
            "nearbyFoe": 5,
            "optionalCritRule": -1,
            "removeHiddenInvis": true,
            "wallsBlockRange": "none",
            "mergeCardMulti": false,
            "mergeCardMultiDamage": false,
            "autoRerollInitiative": false,
            "invisVision": false,
            "vitalityResource": ""
          },
          "itemTypeList": [
            "base",
            "weapon",
            "equipment",
            "consumable",
            "tool",
            "loot",
            "race",
            "background",
            "class",
            "subclass",
            "spell",
            "feat",
            "container",
            "backpack",
            "facility"
          ]
        },
        "midi-qol.CriticalDamageGM": "default",
        "midi-qol.MidiSoundSettings-backup": {}
      },
      "client": {
        "core.chatBubbles": true,
        "core.chatBubblesPan": true,
        "core.collectionSearchModes": {},
        "core.collectionSortingModes": {
          "dnd5e.actors24": "m",
          "dnd5e.spells": "m",
          "dnd5e.spells24": "m"
        },
        "core.colorScheme": "",
        "core.combatTheme": "none",
        "core.defaultDrawingConfig": {},
        "core.diceConfiguration": {},
        "core.favoritePaths": {
          "data-/": {
            "source": "data",
            "path": "/",
            "label": "root"
          }
        },
        "core.fontSize": 5,
        "core.fpsMeter": false,
        "core.globalAmbientVolume": 0.5,
        "core.globalInterfaceVolume": 0.5,
        "core.globalPlaylistVolume": 0.5,
        "core.hotbarLock": false,
        "core.keybindings": {},
        "core.language": "en",
        "core.leftClickRelease": false,
        "core.lightAnimation": true,
        "core.maxFPS": 60,
        "core.mipmap": true,
        "core.noCanvas": false,
        "core.notesDisplayToggle": false,
        "core.performanceMode": 2,
        "core.photosensitiveMode": false,
        "core.pixelRatioResolutionScaling": true,
        "core.playlist.playingLocation": "top",
        "core.rollMode": "publicroll",
        "core.rtcClientSettings": {
          "videoSrc": "default",
          "audioSrc": "default",
          "audioSink": "default",
          "dockPosition": "left",
          "hidePlayerList": false,
          "hideDock": false,
          "muteAll": false,
          "disableVideo": false,
          "borderColors": false,
          "dockWidth": 240,
          "nameplates": 1,
          "voice": {
            "mode": "ptt",
            "pttName": "`",
            "pttDelay": 100,
            "activityThreshold": -45
          },
          "users": {}
        },
        "core.showToolclips": true,
        "core.tourProgress": {
          "core": {
            "welcome": 0
          }
        },
        "core.visionAnimation": true,
        "dae.showInline": false,
        "dnd5e.autoCollapseChatTrays": "older",
        "dnd5e.autoCollapseItemCards": false,
        "dnd5e.controlHints": true,
        "dnd5e.defaultSkills": [],
        "dnd5e.theme": "",
        "dnd5e.transformationSettings": null,
        "foundry-rest-api.connectionToken": "[redacted]",
        "foundry-rest-api.tokenRelayUrl": "ws://relay:3010",
        "foundryvtt-simple-calendar.always-show-note-list": false,
        "foundryvtt-simple-calendar.app-compact-position": {},
        "foundryvtt-simple-calendar.app-position": {},
        "foundryvtt-simple-calendar.compact-view-scale": 100,
        "foundryvtt-simple-calendar.note-list-open-direction": "sc-right",
        "foundryvtt-simple-calendar.note-reminder-notification": "whisper",
        "foundryvtt-simple-calendar.open-compact": false,
        "foundryvtt-simple-calendar.open-on-load": true,
        "foundryvtt-simple-calendar.persistent-open": false,
        "foundryvtt-simple-calendar.remember-compact-position": false,
        "foundryvtt-simple-calendar.remember-position": true,
        "foundryvtt-simple-calendar.test-world.theme": "",
        "foundryvtt-simple-calendar.theme": "dark",
        "lib-wrapper.log-verbosity": 400,
        "midi-qol.AutoRemoveTargets": "dead",
        "midi-qol.EnableWorkflow": true,
        "midi-qol.ForceHideRoll": true,
        "midi-qol.LateTargeting": "none",
        "midi-qol.TargetConfirmation": {
          "enabled": false,
          "always": false,
          "noneTargeted": false,
          "hasAttack": false,
          "hasCreatureTarget": false,
          "targetSelf": false,
          "hasAoE": false,
          "hasRangedAoE": false,
          "longRange": false,
          "inCover": false,
          "mixedDisposition": false,
          "gridPosition": {
            "x": 0,
            "y": 0
          }
        },
        "midi-qol.instanceId": "EXAMPLEID0000006",
        "midi-qol.last-run-version": "12.4.55"
      }
    },
    "users": [
      {
        "id": "EXAMPLEID0000007",
        "name": "Gamemaster",
        "role": 4,
        "active": true,
        "isGM": true
      }
    ],
    "warnings": [
      "Module foundry-rest-api has no resolvable manifest. It cannot be reinstalled from this export.",
      "Module foundry-rest-api reports version \"0.0.0-dev\", which cannot be pinned. This module is probably installed from source, not from a release.",
      "The export redacted 1 client setting value(s): foundry-rest-api.connectionToken"
    ]
  },
  "type": "environment-export-result",
  "requestId": "environment-export_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## POST /pause

Pause the game

Pauses the game for all connected players (game.togglePause(true, true)). When a claimed user handles the request, that user must be a GM.

**Required scope:** `world:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The new pause state

### Try It Out

<ApiTester
  method="POST"
  path="/pause"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/pause';
const params = {
  clientId: 'your-client-id'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'POST',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  }
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/pause?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/pause'
params = {
    'clientId': 'your-client-id'
}
url = f'{base_url}{path}'

response = requests.post(
    url,
    params=params,
    headers={
        'x-api-key': 'your-api-key-here',
        'Content-Type': 'application/json'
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
  const path = '/pause';
  const params = {
    clientId: 'your-client-id'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'post',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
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
  🔤/pause🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤POST /pause🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="POST" path="/pause">

**Status:** 200

```json
{
  "type": "pause-game-result",
  "requestId": "pause-game_1735689600000_1-0a1b2c3d",
  "paused": true
}
```

</VersionedExample>


---

## POST /resume

Resume the game

Resumes the game for all connected players (game.togglePause(false, true)). When a claimed user handles the request, that user must be a GM.

**Required scope:** `world:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The new pause state

### Try It Out

<ApiTester
  method="POST"
  path="/resume"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/resume';
const params = {
  clientId: 'your-client-id'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'POST',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  }
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/resume?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/resume'
params = {
    'clientId': 'your-client-id'
}
url = f'{base_url}{path}'

response = requests.post(
    url,
    params=params,
    headers={
        'x-api-key': 'your-api-key-here',
        'Content-Type': 'application/json'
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
  const path = '/resume';
  const params = {
    clientId: 'your-client-id'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'post',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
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
  🔤/resume🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤POST /resume🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="POST" path="/resume">

**Status:** 200

```json
{
  "type": "resume-game-result",
  "requestId": "resume-game_1735689600000_1-0a1b2c3d",
  "paused": false
}
```

</VersionedExample>


---

## POST /execute-js

Execute JavaScript

Executes a JavaScript script in the Foundry VTT client.

**Required scope:** `execute-js`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| script | string |  | body | JavaScript script to execute |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The result of the executed script

### Try It Out

<ApiTester
  method="POST"
  path="/execute-js"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"script","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/execute-js';
const params = {
  clientId: 'your-client-id'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'POST',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
      "script": "const wsRelayUrl=game.settings.get(\"foundry-rest-api\", \"wsRelayUrl\");return wsRelayUrl;"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/execute-js?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"script":"const wsRelayUrl=game.settings.get(\"foundry-rest-api\", \"wsRelayUrl\");return wsRelayUrl;"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/execute-js'
params = {
    'clientId': 'your-client-id'
}
url = f'{base_url}{path}'

response = requests.post(
    url,
    params=params,
    headers={
        'x-api-key': 'your-api-key-here'
    },
    json={
      "script": "const wsRelayUrl=game.settings.get(\"foundry-rest-api\", \"wsRelayUrl\");return wsRelayUrl;"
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
  const path = '/execute-js';
  const params = {
    clientId: 'your-client-id'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'post',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
    },
    url,
    data: {
        "script": "const wsRelayUrl=game.settings.get(\"foundry-rest-api\", \"wsRelayUrl\");return wsRelayUrl;"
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
  🔤/execute-js🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"script":"const wsRelayUrl=game.settings.get(\"foundry-rest-api\", \"wsRelayUrl\");return wsRelayUrl;"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /execute-js🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/execute-js">

**Status:** 200

```json
{
  "type": "execute-js-result",
  "requestId": "execute-js_1735689600000_1-0a1b2c3d",
  "success": true,
  "result": "ws://relay:3010"
}
```

</VersionedExample>


---

## GET /audit-log

Get the API audit log

Returns the API calls that the relay recorded for this account, newest first. Each entry holds the timestamp, the key id and prefix, the targeted Foundry client, the method, the path, the tunneled WS action, the HTTP status, and the latency. The relay records the calls asynchronously and as well as it can, and the table has a row cap that prunes the oldest entries. Thus this log is an operational audit trail, and not a billing-grade ledger. The log also holds a row for each request action on the WebSocket client API, with the method `WS` and the path `/ws/api`. A call that a usage limit refuses has the status 429. For these calls the log holds at most one entry for each key in one minute, thus an entry shows that the key was refused in that minute, and not the number of refused calls. A call with no valid key gets no entry. GET /key gets no entry, and DELETE /key gets one. To read it, use the dashboard session of the account: send it as a Bearer token in the Authorization header. An x-api-key gets 403, because a scoped key is a subject of the audit and not a reader of it.

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| Authorization | string | ✓ | header | Bearer dashboard session token |
| since | string |  | query | Only entries at/after this RFC3339 timestamp |
| until | string |  | query | Only entries at/before this RFC3339 timestamp |
| clientId | string |  | query | Only entries targeting this Foundry client |
| path | string |  | query | Exact request path, or a prefix pattern with a trailing * (e.g. /tables*) |
| status | number |  | query | Only entries with this HTTP status code |
| limit | number |  | query | Page size (default 50, max 200) |
| offset | number |  | query | Pagination offset |

### Returns

**array** - entries array plus total/limit/offset for pagination

### Try It Out

<ApiTester
  method="GET"
  path="/audit-log"
  parameters={[{"name":"Authorization","type":"string","required":true,"source":"header"},{"name":"since","type":"string","required":false,"source":"query"},{"name":"until","type":"string","required":false,"source":"query"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"path","type":"string","required":false,"source":"query"},{"name":"status","type":"number","required":false,"source":"query"},{"name":"limit","type":"number","required":false,"source":"query"},{"name":"offset","type":"number","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/audit-log';
const params = {
  path: '/world-info',
  status: '200',
  clientId: 'your-client-id',
  limit: '5',
  since: '2025-01-01T00:00:00.000Z'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'GET',
  headers: {
    'Authorization': 'Bearer your-api-key-here'
  }
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X GET 'http://localhost:3010/audit-log?path=%2Fworld-info&status=200&clientId=your-client-id&limit=5&since=2025-01-01T00%3A00%3A00.000Z' \
  -H "Authorization: Bearer your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/audit-log'
params = {
    'path': '/world-info',
    'status': '200',
    'clientId': 'your-client-id',
    'limit': '5',
    'since': '2025-01-01T00:00:00.000Z'
}
url = f'{base_url}{path}'

response = requests.get(
    url,
    params=params,
    headers={
        'Authorization': 'Bearer your-api-key-here'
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
  const path = '/audit-log';
  const params = {
    path: '/world-info',
    status: '200',
    clientId: 'your-client-id',
    limit: '5',
    since: '2025-01-01T00:00:00.000Z'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'get',
    headers: {
      'Authorization': 'Bearer your-api-key-here'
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
  🔤/audit-log🔤 ➡️ path

  💭 Query parameters
  🔤path=/world-info🔤 ➡️ path
  🔤status=200🔤 ➡️ status
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤limit=5🔤 ➡️ limit
  🔤since=2025-01-01T00:00:00.000Z🔤 ➡️ since
  🔤?🧲path🧲&🧲status🧲&🧲clientId🧲&🧲limit🧲&🧲since🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /audit-log🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nAuthorization: Bearer your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/audit-log">

**Status:** 200

```json
{
  "entries": [
    {
      "action": "world-info",
      "clientId": "your-client-id",
      "createdAt": "2025-01-01T00:04:43Z",
      "id": 1004,
      "keyId": 1004,
      "keyPrefix": "a1b2c3d4",
      "latencyMs": 1500,
      "method": "GET",
      "path": "/world-info",
      "status": 200
    },
    {
      "action": "world-info",
      "clientId": "your-client-id",
      "createdAt": "2025-01-01T00:03:43Z",
      "id": 1003,
      "keyId": 1003,
      "keyPrefix": "a1b2c3d4",
      "latencyMs": 1500,
      "method": "GET",
      "path": "/world-info",
      "status": 200
    },
    {
      "action": "world-info",
      "clientId": "your-client-id",
      "createdAt": "2025-01-01T00:02:43Z",
      "id": 1002,
      "keyId": 1002,
      "keyPrefix": "a1b2c3d4",
      "latencyMs": 1500,
      "method": "GET",
      "path": "/world-info",
      "status": 200
    },
    {
      "action": "world-info",
      "clientId": "your-client-id",
      "createdAt": "2025-01-01T00:01:43Z",
      "id": 1001,
      "keyId": 1001,
      "keyPrefix": "a1b2c3d4",
      "latencyMs": 1500,
      "method": "GET",
      "path": "/world-info",
      "status": 200
    },
    {
      "action": "world-info",
      "clientId": "your-client-id",
      "createdAt": "2025-01-01T00:00:43Z",
      "id": 1000,
      "keyId": 1000,
      "keyPrefix": "a1b2c3d4",
      "latencyMs": 1500,
      "method": "GET",
      "path": "/world-info",
      "status": 200
    }
  ],
  "limit": 5,
  "offset": 0,
  "total": 5
}
```

</VersionedExample>


---

## POST /batch

Execute a batch of operations

Accepts up to 25 operations and executes them SEQUENTIALLY over the same WebSocket tunnel — one message per operation, with the same action types as the single-call endpoints. Requires a scoped API key. An operation takes the parameter names of its single-call endpoint, with the exceptions below. As an example, a start-encounter operation sends its token UUIDs in `tokens`. A path parameter of the endpoint is a normal parameter of the operation: a get-table operation sends `tableId`. The relay sends the parameters of an operation to Foundry as they are. It does not do the conversions that the single-call endpoints do. Thus three rules apply to a batch only. First, create-canvas-document, update-canvas-document and delete-canvas-document need `className`, the Foundry document class: Token, Tile, Drawing, AmbientLight, AmbientSound, Note, MeasuredTemplate, Wall or Region. The endpoints get it from the `documentType` path segment. get-canvas-documents needs only `documentType`. Second, modify-hp takes the actor UUID in `uuid`, not in `actorId`. Third, each value must have its JSON type: the endpoints convert a string such as "5" or "true" to a number or a boolean, and a batch does not. A batch does not start a headless session. A batch for a world that is not connected gets a 404 response. Each operation passes the same three gates as its single-call endpoint: the scope of the key for the action, the endpoint allowlist and denylist of the key against the route that serves the action, and the per-action parameter policy. As an example, addToCombat on spawn-token needs encounter:manage. Only the failed operation fails, and the others continue. The relay refuses an action that has no route mapping, because it cannot check that action. A batch result holds JSON only. The relay refuses download-file, sheet-screenshot and scene-screenshot in a batch and does not send them to Foundry. Use GET /download, GET /sheet and GET /scene/image for these. NOT atomic: Foundry has no cross-document transactions, so earlier operations stay applied when a later one fails. Set stopOnError=true to skip the remaining operations after the first failure (the response reports them with skipped=true). Time budget: each operation gets up to 30 seconds. The whole batch gets 540 seconds, which fits inside the 600-second write timeout of the server. When the budget runs out, each remaining operation fails with a "batch time budget exceeded" error and does not go to Foundry. Result size: the results of one batch can hold 32 MB in total. The relay counts the size of each response that the module sends. An operation whose response does not fit in the remaining size fails with a "batch result budget exceeded" error, and its data is not in the batch response. Foundry has already run that operation: its change stays applied, and it counts as one API call. The failure is the same as each other failed operation: the operations that follow still run unless stopOnError is set, and a smaller response can still fit. To read a large result, use the single-call endpoint of the action. An operation that failed in Foundry does not get the budget error: it reports its own error, cut to 1024 bytes when its response does not fit. Disconnect: when the caller disconnects, the relay sends no more operations to Foundry. Foundry still runs the operation that it already received, and that change stays applied. Key check: the relay reads the API key again before each operation after the first. When the key is deleted, disabled or expired, or its permissions changed, the relay sends no more operations to Foundry. The response reports each remaining operation with skipped=true. The operations that Foundry already ran stay applied. Audit log: a batch writes one entry. Its action is `batch:` and then the action types that went to Foundry, in order and with commas between them, for example `batch:world-info,create`. A batch that sent no operation has the action `batch`. Usage metering: each operation that goes to Foundry counts as one API call against the monthly usage and the per-minute rate limit of the key. The batch request itself consumes one rate-limit token on the way in. The relay debits the other executed operations when the batch completes. The limits therefore gate the requests that follow the batch, not the batch in progress. The same is true for batches that run at the same time: each one pays only its one token until it completes. Known limitation on a multi-instance relay: the request forwarder reads clientId from the query string first. With no query clientId, it reads the first 1 MB of the body to find one. A body larger than 1 MB that names its clientId only in the body stays on the instance that received it. The target world can be connected to a different instance, and the batch then gets a 404 response. Send clientId as a query parameter on a large batch. Result shape: each results[i] carries ONE success flag. results[i].data is the response payload of the module without the transport envelope (type, requestId, success). Operations after the first may carry an optional `condition` object that gates execution on the result of the PREVIOUS operation: `{ "path": "paused", "op": "eq", "value": true }`. Supported operators: eq, ne, lt, lte, gt, gte, exists, not-exists, contains. `path` is a dot-separated lookup (numeric segments index arrays). Its root is the results[i].data object of the previous operation, exactly as the response reports it. Some actions nest their payload one level deeper under a `data` key (for example world-info), so their fields need a leading "data." segment: `data.paused`. A dot always divides two segments, thus a path cannot address a key that has a dot in its name. A false condition skips the operation (skipped=true, conditionMet=false) without counting it as a failure. When the previous operation failed or the batch skipped it, every operator except not-exists evaluates to false.

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query, body | Client ID for the Foundry world |
| operations | array |  | body | Operations to execute in order: `[{ type, params, condition? }]` (you can also inline params next to type) |
| stopOnError | boolean |  | body | Skip remaining operations after the first failure (default false) |

### Returns

**array** - Per-operation results array plus succeeded/failed/skipped counts (conditional ops include conditionMet)

### Try It Out

<ApiTester
  method="POST"
  path="/batch"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"operations","type":"array","required":false,"source":"body"},{"name":"stopOnError","type":"boolean","required":false,"source":"body"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/batch';
const params = {
  clientId: 'your-client-id'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'POST',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
      "operations": [
        {
          "type": "world-info"
        },
        {
          "type": "get-table",
          "params": {
            "tableId": "batch-test-definitely-missing"
          }
        },
        {
          "type": "not-a-real-action"
        },
        {
          "type": "rolls",
          "params": {
            "limit": 3
          }
        }
      ]
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/batch?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"operations":[{"type":"world-info"},{"type":"get-table","params":{"tableId":"batch-test-definitely-missing"}},{"type":"not-a-real-action"},{"type":"rolls","params":{"limit":3}}]}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/batch'
params = {
    'clientId': 'your-client-id'
}
url = f'{base_url}{path}'

response = requests.post(
    url,
    params=params,
    headers={
        'x-api-key': 'your-api-key-here',
        'Content-Type': 'application/json'
    },
    json={
      "operations": [
        {
          "type": "world-info"
        },
        {
          "type": "get-table",
          "params": {
            "tableId": "batch-test-definitely-missing"
          }
        },
        {
          "type": "not-a-real-action"
        },
        {
          "type": "rolls",
          "params": {
            "limit": 3
          }
        }
      ]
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
  const path = '/batch';
  const params = {
    clientId: 'your-client-id'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'post',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
    },
    url,
    data: {
        "operations": [
          {
            "type": "world-info"
          },
          {
            "type": "get-table",
            "params": {
              "tableId": "batch-test-definitely-missing"
            }
          },
          {
            "type": "not-a-real-action"
          },
          {
            "type": "rolls",
            "params": {
              "limit": 3
            }
          }
        ]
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
  🔤/batch🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"operations":[{"type":"world-info"},{"type":"get-table","params":{"tableId":"batch-test-definitely-missing"}},{"type":"not-a-real-action"},{"type":"rolls","params":{"limit":3}}]}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /batch🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/batch">

**Status:** 200

```json
{
  "clientId": "your-client-id",
  "failed": 2,
  "results": [
    {
      "type": "world-info",
      "success": true,
      "data": {
        "data": {
          "world": {
            "id": "test-world",
            "title": "Test World"
          },
          "paused": false,
          "system": {
            "id": "dnd5e",
            "title": "Dungeons & Dragons Fifth Edition",
            "version": "4.4.4"
          },
          "foundryVersion": "12.343",
          "modules": [
            {
              "id": "dae",
              "title": "Dynamic effects using Active Effects (DAE)",
              "version": "12.0.29",
              "active": true
            },
            {
              "id": "foundry-rest-api",
              "title": "Foundry REST API",
              "version": "0.0.0-dev",
              "active": true
            },
            {
              "id": "foundryvtt-simple-calendar",
              "title": "Simple Calendar",
              "version": "2.4.18",
              "active": true
            },
            {
              "id": "lib-wrapper",
              "title": "libWrapper",
              "version": "1.13.5.1",
              "active": true
            },
            {
              "id": "midi-qol",
              "title": "Midi QOL",
              "version": "12.4.55",
              "active": true
            },
            {
              "id": "socketlib",
              "title": "socketlib",
              "version": "v1.1.4",
              "active": true
            }
          ],
          "users": [
            {
              "id": "EXAMPLEID0000001",
              "name": "Gamemaster",
              "role": 4,
              "isGM": true,
              "active": true,
              "color": "#3f51b5",
              "avatar": "icons/svg/mystery-man.svg"
            }
          ],
          "activeScene": {
            "id": "EXAMPLEID0000002",
            "name": "test-scene-updated"
          }
        }
      }
    },
    {
      "type": "get-table",
      "success": false,
      "error": "Table not found: batch-test-definitely-missing"
    },
    {
      "type": "not-a-real-action",
      "success": false,
      "error": "unknown action type: not-a-real-action"
    },
    {
      "type": "rolls",
      "success": true,
      "data": {
        "data": [
          {
            "id": "EXAMPLEID0000003",
            "messageId": "EXAMPLEID0000003",
            "user": null,
            "rollMode": "gm",
            "whisper": [
              "EXAMPLEID0000004"
            ],
            "blind": false,
            "speaker": {},
            "flavor": "visibility whisper v12",
            "rollTotal": 8,
            "formula": "1d8",
            "isCritical": false,
            "isFumble": false,
            "dice": [
              {
                "faces": 8,
                "results": [
                  {
                    "result": 8,
                    "active": true
                  }
                ]
              }
            ],
            "timestamp": 1735689754000
          },
          {
            "id": "EXAMPLEID0000005",
            "messageId": "EXAMPLEID0000005",
            "user": null,
            "rollMode": "public",
            "whisper": [],
            "blind": false,
            "speaker": {},
            "flavor": "visibility end v12",
            "rollTotal": 3,
            "formula": "1d6",
            "isCritical": false,
            "isFumble": false,
            "dice": [
              {
                "faces": 6,
                "results": [
                  {
                    "result": 3,
                    "active": true
                  }
                ]
              }
            ],
            "timestamp": 1735689694000
          },
          {
            "id": "EXAMPLEID0000006",
            "messageId": "EXAMPLEID0000006",
            "user": {
              "id": "EXAMPLEID0000007",
              "name": "rest-api-roll-reader"
            },
            "rollMode": "blind",
            "whisper": [
              "EXAMPLEID0000001"
            ],
            "blind": true,
            "speaker": {
              "scene": null,
              "actor": null,
              "token": null
            },
            "flavor": "visibility blind v12",
            "rollTotal": 3,
            "formula": "1d4",
            "isCritical": false,
            "isFumble": false,
            "dice": [
              {
                "faces": 4,
                "results": [
                  {
                    "result": 3,
                    "active": true
                  }
                ]
              }
            ],
            "timestamp": 1735689634000
          }
        ]
      }
    }
  ],
  "skipped": 0,
  "stopped": false,
  "succeeded": 2
}
```

</VersionedExample>


