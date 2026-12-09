---
tag: players
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Players

## POST /players/prompt

Prompt players for a choice or free-text answer

Posts a chat card that asks the targeted players a question. The card shows option buttons (up to 6), or a free-text input when you omit options. The card is public by default. visibility=gm-only whispers it to the targets and to every GM. The connected GM client collects the answers and serves them at GET /players/prompt/:promptId. Each answer also emits a prompt-response hook over the /hooks/subscribe SSE stream. The prompt expires after timeoutSeconds if targets are missing. This endpoint is GM level, thus a claimed user must be a GM.

**Required scope:** `player:interact`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| users | array | ✓ | body | Target players (user ids or names) |
| question | string | ✓ | body | The question to ask |
| clientId | string |  | query | Client ID for the Foundry world |
| options | array |  | body | Up to 6 choice buttons; omit for a free-text prompt |
| timeoutSeconds | number |  | body | Response window in seconds (default 300; 0 = never expire) |
| visibility | string |  | body | public (default; the card and answers are visible to the table) or gm-only (whispered to the targets plus GMs) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The prompt id (id), chat message id, resolved users, and any failures

### Try It Out

<ApiTester
  method="POST"
  path="/players/prompt"
  parameters={[{"name":"users","type":"array","required":true,"source":"body"},{"name":"question","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"options","type":"array","required":false,"source":"body"},{"name":"timeoutSeconds","type":"number","required":false,"source":"body"},{"name":"visibility","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/players/prompt';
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
      "users": [
        "Gamemaster"
      ],
      "question": "Which tunnel?",
      "options": [
        "Left",
        "Right"
      ]
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/players/prompt?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"users":["Gamemaster"],"question":"Which tunnel?","options":["Left","Right"]}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/players/prompt'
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
      "users": [
        "Gamemaster"
      ],
      "question": "Which tunnel?",
      "options": [
        "Left",
        "Right"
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
  const path = '/players/prompt';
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
        "users": [
          "Gamemaster"
        ],
        "question": "Which tunnel?",
        "options": [
          "Left",
          "Right"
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
  🔤/players/prompt🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"users":["Gamemaster"],"question":"Which tunnel?","options":["Left","Right"]}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /players/prompt🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/players/prompt">

**Status:** 200

```json
{
  "id": "prompt_1735689600000_0a1b2c3d",
  "messageId": "EXAMPLEID0000001",
  "question": "Which tunnel?",
  "options": [
    "Left",
    "Right"
  ],
  "visibility": "public",
  "timeoutSeconds": 300,
  "users": [
    {
      "id": "EXAMPLEID0000002",
      "name": "Gamemaster"
    }
  ],
  "failed": [],
  "type": "player-prompt-create-result",
  "requestId": "player-prompt-create_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## GET /players/prompt/:promptId

Get player prompt status

Returns the unified interactive-card status of a prompt. The status holds a derived status (pending, answered, expired), progress counts, and one response entry for each targeted user with the answer of that user. The connected GM client keeps the prompts in memory. The module redacts gm-only answers for a claimed non-GM caller. In each response entry, respondedBy and respondedById are the name and the ID of the user who answered. A GM can answer for a target, thus this user is not always the target.

**Required scope:** `player:interact`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| promptId | string | ✓ | params | ID returned by POST /players/prompt |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The unified card status: id, kind, status, visibility, messageId, createdAt, expiresAt, requested, responded, detail, responses

### Try It Out

<ApiTester
  method="GET"
  path="/players/prompt/:promptId"
  parameters={[{"name":"promptId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/players/prompt/prompt_1735689600000_0a1b2c3d';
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
curl -X GET 'http://localhost:3010/players/prompt/prompt_1735689600000_0a1b2c3d?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/players/prompt/prompt_1735689600000_0a1b2c3d'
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
  const path = '/players/prompt/prompt_1735689600000_0a1b2c3d';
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
  🔤/players/prompt/prompt_1735689600000_0a1b2c3d🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /players/prompt/prompt_1735689600000_0a1b2c3d🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/players/prompt/:promptId">

**Status:** 200

```json
{
  "id": "prompt_1735689600000_0a1b2c3d",
  "kind": "prompt",
  "status": "pending",
  "visibility": "public",
  "messageId": "EXAMPLEID0000001",
  "createdAt": 1735689643000,
  "expiresAt": 1735689635000,
  "requested": 1,
  "responded": 0,
  "detail": {
    "question": "Which tunnel?",
    "options": [
      "Left",
      "Right"
    ]
  },
  "responses": [
    {
      "targetId": "EXAMPLEID0000002",
      "targetName": "Gamemaster",
      "responded": false,
      "respondedBy": null,
      "respondedById": null,
      "respondedAt": null,
      "value": null
    }
  ],
  "type": "player-prompt-status-result",
  "requestId": "player-prompt-status_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## POST /players/show-image

Show an image or handout to players

Shows an image on the screens of the players. You can target specific users on every supported Foundry version. The module sends the share over its own socket channel, and does not use the core share flow, because the core flow obeys a user list on v13+ only. This endpoint is GM level, thus a claimed user must be a GM.

**Required scope:** `player:interact`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| src | string | ✓ | body | Foundry-served path or URL of the image |
| clientId | string |  | query | Client ID for the Foundry world |
| title | string |  | body | Caption shown above the image |
| users | array |  | body | Target users (ids or names); omit to show all (v13+ only) |
| popout | boolean |  | body | Also render the popout on the GM's own screen (default true) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The shared src, the title, the targeted users, the users the endpoint could not resolve, and shared=true

### Try It Out

<ApiTester
  method="POST"
  path="/players/show-image"
  parameters={[{"name":"src","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"title","type":"string","required":false,"source":"body"},{"name":"users","type":"array","required":false,"source":"body"},{"name":"popout","type":"boolean","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/players/show-image';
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
      "src": "icons/svg/mystery-man.svg",
      "title": "Wanted"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/players/show-image?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"src":"icons/svg/mystery-man.svg","title":"Wanted"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/players/show-image'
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
      "src": "icons/svg/mystery-man.svg",
      "title": "Wanted"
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
  const path = '/players/show-image';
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
        "src": "icons/svg/mystery-man.svg",
        "title": "Wanted"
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
  🔤/players/show-image🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"src":"icons/svg/mystery-man.svg","title":"Wanted"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /players/show-image🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/players/show-image">

**Status:** 200

```json
{
  "src": "icons/svg/mystery-man.svg",
  "title": "Wanted",
  "users": null,
  "failed": [],
  "srcVerified": true,
  "shared": true,
  "type": "show-image-result",
  "requestId": "show-image_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


