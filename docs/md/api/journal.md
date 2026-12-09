---
tag: journal
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Journal

## GET /journals/:uuid/pages

List the pages of a journal entry

Returns each page of a journal entry (id, name, type, sort, and a plain-text preview of the page body). Claimed users must be able to observe the entry.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| uuid | string | ✓ | params | UUID of the JournalEntry |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**array** - The journal uuid/name and its pages array

### Try It Out

<ApiTester
  method="GET"
  path="/journals/:uuid/pages"
  parameters={[{"name":"uuid","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/journals/JournalEntry.EXAMPLEID0000001/pages';
const params = {
  clientId: 'your-client-id'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'GET',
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
curl -X GET 'http://localhost:3010/journals/JournalEntry.EXAMPLEID0000001/pages?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/journals/JournalEntry.EXAMPLEID0000001/pages'
params = {
    'clientId': 'your-client-id'
}
url = f'{base_url}{path}'

response = requests.get(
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
  const path = '/journals/JournalEntry.EXAMPLEID0000001/pages';
  const params = {
    clientId: 'your-client-id'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'get',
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
  🔤/journals/JournalEntry.EXAMPLEID0000001/pages🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /journals/JournalEntry.EXAMPLEID0000001/pages🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/journals/:uuid/pages">

**Status:** 200

```json
{
  "uuid": "JournalEntry.EXAMPLEID0000001",
  "name": "test-journal-pages",
  "pages": [
    {
      "id": "EXAMPLEID0000002",
      "uuid": "JournalEntry.EXAMPLEID0000001.EXAMPLEID0000003.EXAMPLEID0000002",
      "name": "Seed",
      "type": "text",
      "sort": 100000,
      "src": null,
      "textPreview": "seed"
    }
  ],
  "type": "journal-pages-get-result",
  "requestId": "journal-pages-get_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## GET /journals/:uuid/pages/:pageId

Get one journal page

Returns a single journal page including its full HTML body (text.content). Claimed users must be able to observe the parent entry.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| uuid | string | ✓ | params | UUID of the JournalEntry |
| pageId | string | ✓ | params | ID of the page within the entry |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The page (id, uuid, name, type, sort, content)

### Try It Out

<ApiTester
  method="GET"
  path="/journals/:uuid/pages/:pageId"
  parameters={[{"name":"uuid","type":"string","required":true,"source":"params"},{"name":"pageId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## POST /journals/:uuid/pages

Create a journal page

Adds a page to a journal entry. A text page takes content (HTML or Markdown). An image, pdf, or video page takes src. This endpoint needs GM level or entry-owner level.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| uuid | string | ✓ | params | UUID of the JournalEntry |
| name | string | ✓ | body | Page name |
| clientId | string |  | query | Client ID for the Foundry world |
| pageType | string |  | body | Page type: text (default), image, pdf, video |
| content | string |  | body | Body for a text page |
| format | string |  | body | Text page format: html (default) or markdown |
| src | string |  | body | Path or URL to the file; required for image, pdf and video pages |
| caption | string |  | body | Caption for an image page |
| sort | number |  | body | Sort order within the entry |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The new page id and its identity, content/src and sort fields

### Try It Out

<ApiTester
  method="POST"
  path="/journals/:uuid/pages"
  parameters={[{"name":"uuid","type":"string","required":true,"source":"params"},{"name":"name","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"pageType","type":"string","required":false,"source":"body"},{"name":"content","type":"string","required":false,"source":"body"},{"name":"format","type":"string","required":false,"source":"body"},{"name":"src","type":"string","required":false,"source":"body"},{"name":"caption","type":"string","required":false,"source":"body"},{"name":"sort","type":"number","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/journals/JournalEntry.EXAMPLEID0000001/pages';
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
      "name": "Session 1 Recap",
      "content": "<p>The party <b>survived</b>.</p>"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/journals/JournalEntry.EXAMPLEID0000001/pages?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"name":"Session 1 Recap","content":"<p>The party <b>survived</b>.</p>"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/journals/JournalEntry.EXAMPLEID0000001/pages'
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
      "name": "Session 1 Recap",
      "content": "<p>The party <b>survived</b>.</p>"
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
  const path = '/journals/JournalEntry.EXAMPLEID0000001/pages';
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
        "name": "Session 1 Recap",
        "content": "<p>The party <b>survived</b>.</p>"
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
  🔤/journals/JournalEntry.EXAMPLEID0000001/pages🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"name":"Session 1 Recap","content":"<p>The party <b>survived</b>.</p>"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /journals/JournalEntry.EXAMPLEID0000001/pages🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/journals/:uuid/pages">

**Status:** 200

```json
{
  "uuid": "JournalEntry.EXAMPLEID0000001",
  "pageId": "EXAMPLEID0000002",
  "page": {
    "id": "EXAMPLEID0000002",
    "uuid": "JournalEntry.EXAMPLEID0000001.EXAMPLEID0000003.EXAMPLEID0000002",
    "name": "Session 1 Recap",
    "type": "text",
    "sort": 200000,
    "src": null,
    "content": "<p>The party <b>survived</b>.</p>",
    "format": 1,
    "caption": null
  },
  "type": "journal-page-create-result",
  "requestId": "journal-page-create_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## PATCH /journals/:uuid/pages/:pageId

Update or append to a journal page

Updates the name, the body, and the sort order of a page. mode=append adds the new content onto the end of the body. mode=replace (the default) overwrites the body. content applies to a text page and src applies to a media page. It is an error to send both. pageId accepts an id or a page name. This endpoint needs GM level or entry-owner level.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| uuid | string | ✓ | params | UUID of the JournalEntry |
| pageId | string | ✓ | params | ID of the page within the entry |
| clientId | string |  | query | Client ID for the Foundry world |
| name | string |  | body | New page name |
| content | string |  | body | Body to write (text pages only) |
| src | string |  | body | New file path or URL (image, pdf and video pages only) |
| caption | string |  | body | New caption for an image page |
| sort | number |  | body | New sort order within the entry |
| mode | string |  | body | replace (default) or append |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The updated page (id, name, type, content/src) and the mode applied

### Try It Out

<ApiTester
  method="PATCH"
  path="/journals/:uuid/pages/:pageId"
  parameters={[{"name":"uuid","type":"string","required":true,"source":"params"},{"name":"pageId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"name","type":"string","required":false,"source":"body"},{"name":"content","type":"string","required":false,"source":"body"},{"name":"src","type":"string","required":false,"source":"body"},{"name":"caption","type":"string","required":false,"source":"body"},{"name":"sort","type":"number","required":false,"source":"body"},{"name":"mode","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/journals/JournalEntry.EXAMPLEID0000001/pages/EXAMPLEID0000002';
const params = {
  clientId: 'your-client-id'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'PATCH',
  headers: {
    'x-api-key': 'your-api-key-here',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
      "content": "<p>Then they rested.</p>",
      "mode": "append"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X PATCH 'http://localhost:3010/journals/JournalEntry.EXAMPLEID0000001/pages/EXAMPLEID0000002?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"content":"<p>Then they rested.</p>","mode":"append"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/journals/JournalEntry.EXAMPLEID0000001/pages/EXAMPLEID0000002'
params = {
    'clientId': 'your-client-id'
}
url = f'{base_url}{path}'

response = requests.patch(
    url,
    params=params,
    headers={
        'x-api-key': 'your-api-key-here',
        'Content-Type': 'application/json'
    },
    json={
      "content": "<p>Then they rested.</p>",
      "mode": "append"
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
  const path = '/journals/JournalEntry.EXAMPLEID0000001/pages/EXAMPLEID0000002';
  const params = {
    clientId: 'your-client-id'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'patch',
    headers: {
      'x-api-key': 'your-api-key-here',
      'Content-Type': 'application/json'
    },
    url,
    data: {
        "content": "<p>Then they rested.</p>",
        "mode": "append"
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
  🔤/journals/JournalEntry.EXAMPLEID0000001/pages/EXAMPLEID0000002🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"content":"<p>Then they rested.</p>","mode":"append"}🔤 ➡️ body

  💭 Build HTTP request
  🔤PATCH /journals/JournalEntry.EXAMPLEID0000001/pages/EXAMPLEID0000002🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="PATCH" path="/journals/:uuid/pages/:pageId">

**Status:** 200

```json
{
  "uuid": "JournalEntry.EXAMPLEID0000001",
  "pageId": "EXAMPLEID0000002",
  "mode": "append",
  "page": {
    "id": "EXAMPLEID0000002",
    "uuid": "JournalEntry.EXAMPLEID0000001.EXAMPLEID0000003.EXAMPLEID0000002",
    "name": "Session 1 Recap",
    "type": "text",
    "sort": 200000,
    "src": null,
    "content": "<p>The party <b>survived</b>.</p><p>Then they rested.</p>",
    "format": 1,
    "caption": null
  },
  "type": "journal-page-update-result",
  "requestId": "journal-page-update_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## DELETE /journals/:uuid/pages/:pageId

Delete a journal page

Removes a page from a journal entry. pageId accepts an id or a page name. This endpoint needs GM level or entry-owner level.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| uuid | string | ✓ | params | UUID of the JournalEntry |
| pageId | string | ✓ | params | ID or name of the page within the entry |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The identity fields of the deleted page

### Try It Out

<ApiTester
  method="DELETE"
  path="/journals/:uuid/pages/:pageId"
  parameters={[{"name":"uuid","type":"string","required":true,"source":"params"},{"name":"pageId","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## PUT /journals/:uuid/pages/order

Reorder journal pages

Sets the page order of a journal entry. The listed pages get ascending sort values in the order that you give. A page that you do not list keeps its relative order after the listed pages. An unknown page or a repeated page rejects the full request, thus an entry never stays half-reordered. This endpoint needs GM level or entry-owner level.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| uuid | string | ✓ | params | UUID of the JournalEntry |
| pageIds | array | ✓ | body | Page ids or names in the desired order |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The resulting order and any pages left unchanged

### Try It Out

<ApiTester
  method="PUT"
  path="/journals/:uuid/pages/order"
  parameters={[{"name":"uuid","type":"string","required":true,"source":"params"},{"name":"pageIds","type":"array","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/journals/JournalEntry.EXAMPLEID0000003/pages/order';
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
      "pageIds": [
        "EXAMPLEID0000001",
        "EXAMPLEID0000002"
      ]
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X PUT 'http://localhost:3010/journals/JournalEntry.EXAMPLEID0000003/pages/order?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"pageIds":["EXAMPLEID0000001","EXAMPLEID0000002"]}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/journals/JournalEntry.EXAMPLEID0000003/pages/order'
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
      "pageIds": [
        "EXAMPLEID0000001",
        "EXAMPLEID0000002"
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
  const path = '/journals/JournalEntry.EXAMPLEID0000003/pages/order';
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
        "pageIds": [
          "EXAMPLEID0000001",
          "EXAMPLEID0000002"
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
  🔤/journals/JournalEntry.EXAMPLEID0000003/pages/order🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"pageIds":["EXAMPLEID0000001","EXAMPLEID0000002"]}🔤 ➡️ body

  💭 Build HTTP request
  🔤PUT /journals/JournalEntry.EXAMPLEID0000003/pages/order🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="PUT" path="/journals/:uuid/pages/order">

**Status:** 200

```json
{
  "uuid": "JournalEntry.EXAMPLEID0000003",
  "order": [
    {
      "id": "EXAMPLEID0000001",
      "name": "Renamed"
    },
    {
      "id": "EXAMPLEID0000002",
      "name": "Seed"
    }
  ],
  "unchanged": [],
  "reordered": 2,
  "type": "journal-pages-reorder-result",
  "requestId": "journal-pages-reorder_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


