---
tag: table
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Table

## GET /tables

List all rollable tables

Returns all RollTable documents in the Foundry world with their metadata.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**array** - Array of rollable tables with id, name, formula, and result count

### Try It Out

<ApiTester
  method="GET"
  path="/tables"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/tables';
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
curl -X GET 'http://localhost:3010/tables?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/tables'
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
  const path = '/tables';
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
  🔤/tables🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /tables🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/tables">

**Status:** 200

```json
{
  "tables": [
    {
      "id": "EXAMPLEID0000001",
      "uuid": "RollTable.EXAMPLEID0000001",
      "name": "test-rest-api-table",
      "img": "icons/svg/d20-grey.svg",
      "description": "Table created by the integration suite",
      "formula": "1d2",
      "replacement": true,
      "displayRoll": false,
      "resultsCount": 2
    }
  ],
  "type": "tables-result",
  "requestId": "tables_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## GET /tables/:tableId

Get a rollable table

Returns one RollTable by ID or by name, with its results.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| tableId | string | ✓ | params | ID or name of the rollable table |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Table details including the full results collection

### Try It Out

<ApiTester
  method="GET"
  path="/tables/:tableId"
  parameters={[{"name":"tableId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## GET /tables/:tableId/results

Get the results of a rollable table

Returns the results of a RollTable with their drawn state.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| tableId | string | ✓ | params | ID or name of the rollable table |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**array** - Array of table results

### Try It Out

<ApiTester
  method="GET"
  path="/tables/:tableId/results"
  parameters={[{"name":"tableId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## POST /tables

Create a rollable table

Creates a new RollTable document in the Foundry world. When a claimed user handles the request, that user must be a GM.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| name | string | ✓ | body | Name of the new table |
| clientId | string |  | query | Client ID for the Foundry world |
| description | string |  | body | Description of the table |
| formula | string |  | body | Dice formula used to roll on the table (e.g., "1d20") |
| replacement | boolean |  | body | Whether drawn results remain available for future draws |
| displayRoll | boolean |  | body | Whether rolls on this table are posted to chat |
| img | string |  | body | Image path for the table |
| results | array |  | body | Array of table result objects (text, weight, range, etc.) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The created table including its results

### Try It Out

<ApiTester
  method="POST"
  path="/tables"
  parameters={[{"name":"name","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"description","type":"string","required":false,"source":"body"},{"name":"formula","type":"string","required":false,"source":"body"},{"name":"replacement","type":"boolean","required":false,"source":"body"},{"name":"displayRoll","type":"boolean","required":false,"source":"body"},{"name":"img","type":"string","required":false,"source":"body"},{"name":"results","type":"array","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/tables';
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
      "name": "test-rest-api-table",
      "description": "Table created by the integration suite",
      "formula": "1d2",
      "replacement": true,
      "displayRoll": false,
      "results": [
        {
          "text": "Result One",
          "weight": 1,
          "range": [
            1,
            1
          ]
        },
        {
          "text": "Result Two",
          "weight": 1,
          "range": [
            2,
            2
          ]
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
curl -X POST 'http://localhost:3010/tables?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"name":"test-rest-api-table","description":"Table created by the integration suite","formula":"1d2","replacement":true,"displayRoll":false,"results":[{"text":"Result One","weight":1,"range":[1,1]},{"text":"Result Two","weight":1,"range":[2,2]}]}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/tables'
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
      "name": "test-rest-api-table",
      "description": "Table created by the integration suite",
      "formula": "1d2",
      "replacement": True,
      "displayRoll": False,
      "results": [
        {
          "text": "Result One",
          "weight": 1,
          "range": [
            1,
            1
          ]
        },
        {
          "text": "Result Two",
          "weight": 1,
          "range": [
            2,
            2
          ]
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
  const path = '/tables';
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
        "name": "test-rest-api-table",
        "description": "Table created by the integration suite",
        "formula": "1d2",
        "replacement": true,
        "displayRoll": false,
        "results": [
          {
            "text": "Result One",
            "weight": 1,
            "range": [
              1,
              1
            ]
          },
          {
            "text": "Result Two",
            "weight": 1,
            "range": [
              2,
              2
            ]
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
  🔤/tables🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"name":"test-rest-api-table","description":"Table created by the integration suite","formula":"1d2","replacement":true,"displayRoll":false,"results":[{"text":"Result One","weight":1,"range":[1,1]},{"text":"Result Two","weight":1,"range":[2,2]}]}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /tables🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/tables">

**Status:** 200

```json
{
  "table": {
    "id": "EXAMPLEID0000001",
    "uuid": "RollTable.EXAMPLEID0000001",
    "name": "test-rest-api-table",
    "img": "icons/svg/d20-grey.svg",
    "description": "Table created by the integration suite",
    "formula": "1d2",
    "replacement": true,
    "displayRoll": false,
    "resultsCount": 2,
    "results": [
      {
        "id": "EXAMPLEID0000002",
        "type": "text",
        "name": null,
        "text": "Result One",
        "img": null,
        "weight": 1,
        "range": [
          1,
          1
        ],
        "drawn": false,
        "documentCollection": null,
        "documentId": null,
        "documentUuid": null
      },
      {
        "id": "EXAMPLEID0000003",
        "type": "text",
        "name": null,
        "text": "Result Two",
        "img": null,
        "weight": 1,
        "range": [
          2,
          2
        ],
        "drawn": false,
        "documentCollection": null,
        "documentId": null,
        "documentUuid": null
      }
    ]
  },
  "type": "create-table-result",
  "requestId": "create-table_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## PATCH /tables/:tableId

Update a rollable table

Updates fields on an existing RollTable document. When a claimed user handles the request, that user must be a GM.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| tableId | string | ✓ | params | ID or name of the rollable table |
| data | object | ✓ | body | Object containing the table fields to update |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The updated table summary

### Try It Out

<ApiTester
  method="PATCH"
  path="/tables/:tableId"
  parameters={[{"name":"tableId","type":"string","required":true,"source":"params"},{"name":"data","type":"object","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## DELETE /tables/:tableId

Delete a rollable table

Deletes a RollTable document from the Foundry world. When a claimed user handles the request, that user must be a GM.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| tableId | string | ✓ | params | ID or name of the rollable table |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Deletion confirmation

### Try It Out

<ApiTester
  method="DELETE"
  path="/tables/:tableId"
  parameters={[{"name":"tableId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## POST /tables/:tableId/reset

Reset a rollable table

Resets the drawn state of the table. All drawn results go back to the pool (table.reset()). When a claimed user handles the request, that user must be an owner of the table.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| tableId | string | ✓ | params | ID or name of the rollable table |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Reset confirmation

### Try It Out

<ApiTester
  method="POST"
  path="/tables/:tableId/reset"
  parameters={[{"name":"tableId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## POST /tables/:tableId/roll

Roll on a table

Draws from the rollable table (table.draw()) and returns the roll total and drawn results. When a claimed user handles the request, that user must be an owner of the table.

**Required scope:** `roll:execute`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| tableId | string | ✓ | params | ID or name of the rollable table |
| clientId | string |  | query | Client ID for the Foundry world |
| displayChat | boolean |  | body | Whether to post the drawn result to chat (default: true) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Roll total and the drawn table results

### Try It Out

<ApiTester
  method="POST"
  path="/tables/:tableId/roll"
  parameters={[{"name":"tableId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"displayChat","type":"boolean","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/tables/EXAMPLEID0000001/roll';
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
      "displayChat": false
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/tables/EXAMPLEID0000001/roll?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"displayChat":false}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/tables/EXAMPLEID0000001/roll'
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
      "displayChat": False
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
  const path = '/tables/EXAMPLEID0000001/roll';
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
        "displayChat": false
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
  🔤/tables/EXAMPLEID0000001/roll🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"displayChat":false}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /tables/EXAMPLEID0000001/roll🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/tables/:tableId/roll">

**Status:** 200

```json
{
  "tableId": "EXAMPLEID0000001",
  "total": 2,
  "formula": "1d2",
  "results": [
    {
      "id": "EXAMPLEID0000002",
      "type": "text",
      "name": null,
      "text": "Result Two",
      "img": null,
      "weight": 1,
      "range": [
        2,
        2
      ],
      "drawn": false,
      "documentCollection": null,
      "documentId": null,
      "documentUuid": null
    }
  ],
  "type": "roll-table-result",
  "requestId": "roll-table_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


