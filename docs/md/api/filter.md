---
tag: filter
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Filter

## POST /filter

Filter documents by system-aware criteria

Queries documents of one type (Actor or Item) with system-aware criteria. The generic name, actorType/itemType and limit criteria work on every system. The game-system adapter in the module resolves the remaining criteria (dnd5e today). On other systems the module rejects them with an unsupported-system error. scope selects where the module searches: the world, actor inventories (items), or the pre-built compendium index (see POST /compendium/index/rebuild). The compendium scope only accepts criteria that the index stores per entry. The module rejects unknown documentType or criteria keys and lists the supported set in the error. For text search across all document types, use GET /search instead.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| documentType | string | ✓ | body | Document type to filter: Actor or Item |
| clientId | string |  | query | Client ID for the Foundry world |
| scope | string |  | body | Where to search: world (default), actors (items embedded in actors; Item only), all (world plus actors; Item only), or compendium (the pre-built index) |
| criteria | object |  | body | Criteria object, e.g. \{"crMin":5\}; unknown keys are rejected. Generic keys: name, actorType/itemType. System keys (dnd5e) for actors: crMin, crMax, creatureType, size, disposition, hpMin, hpMax, acMin, acMax, abilities; for items: rarity, spellLevel, requiresAttunement, priceMax, weightMax |
| limit | number |  | body, query | Maximum number of results to return (default: 100, capped at 1000) |
| offset | number |  | body, query | Number of matching results to skip before the page starts, a non-negative integer (default: 0) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**array** - systemId, documentType, scope, the paging fields total, offset, limit, returned and truncated, and the results array of document summaries with system-specific fields (cr, rarity, ...). Actor-owned items also carry actorUuid and actorName. The compendium scope also returns builtAt, and its results carry pack

### Try It Out

<ApiTester
  method="POST"
  path="/filter"
  parameters={[{"name":"documentType","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"scope","type":"string","required":false,"source":"body"},{"name":"criteria","type":"object","required":false,"source":"body"},{"name":"limit","type":"number","required":false,"source":"body"},{"name":"offset","type":"number","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/filter';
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
      "documentType": "Actor"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/filter?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"documentType":"Actor"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/filter'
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
      "documentType": "Actor"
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
  const path = '/filter';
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
        "documentType": "Actor"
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
  🔤/filter🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"documentType":"Actor"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /filter🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/filter">

**Status:** 200

```json
{
  "systemId": "dnd5e",
  "documentType": "Actor",
  "scope": "world",
  "total": 2,
  "offset": 0,
  "limit": 100,
  "returned": 2,
  "truncated": false,
  "results": [
    {
      "id": "EXAMPLEID0000001",
      "uuid": "Actor.EXAMPLEID0000001",
      "name": "Updated Test Actor",
      "type": "character",
      "img": "systems/dnd5e/tokens/heroes/ClericDragonborn.webp",
      "cr": null,
      "creatureType": "humanoid",
      "size": "med",
      "disposition": 1,
      "hp": {
        "value": 9,
        "max": 9
      },
      "ac": 16
    },
    {
      "id": "EXAMPLEID0000002",
      "uuid": "Actor.EXAMPLEID0000002",
      "name": "test-perrin (halfling monk)",
      "type": "character",
      "img": "systems/dnd5e/tokens/heroes/MonkStaff.webp",
      "cr": null,
      "creatureType": "humanoid",
      "size": "sm",
      "disposition": 1,
      "hp": {
        "value": 0,
        "max": 9
      },
      "ac": 15
    }
  ],
  "type": "filter-documents-result",
  "requestId": "filter-documents_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


