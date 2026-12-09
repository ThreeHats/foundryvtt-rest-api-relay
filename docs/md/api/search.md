---
tag: search
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Search

## GET /search

Search entities

Searches for entities in the Foundry world with a query string. The search covers world entities and compendiums, and uses the built-in search engine. No third-party module is necessary. The engine ranks the results by relevance in this order: exact match, prefix match, substring match, word-prefix match, and subsequence match. Three filters keep only the documents of players: hasPlayerOwner, ownerActive and assignedCharacter. They combine with AND, and the limit applies after them. A compendium entry never passes one of them. They need module 4.0.0. An older module ignores them and returns each match, with no error.

**Required scope:** `search`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| query | string |  | query | Search query string (omit to browse all entities matching filter) |
| filter | string |  | query | Filter string — simple: filter="Actor"; compound: filter="documentType:Item,subType:weapon". Supported keys: documentType, subType, folder, package, resultType |
| excludeCompendiums | boolean |  | query | Exclude compendium entries from results (default: false — compendiums are included by default) |
| limit | number |  | query | Maximum number of results to return (default: 200, max: 500) |
| minified | boolean |  | query | Return minimal fields only — uuid, id, name, img, documentType (default: false) |
| ownedByUserId | string |  | query | Filter results to only documents the specified Foundry user (ID or username) has Owner permission on |
| hasPlayerOwner | boolean |  | query | If true, keep only the documents on which a user who is not a GM has Owner permission (default: false). Needs module 4.0.0 |
| ownerActive | boolean |  | query | If true, keep only the documents on which a user who is not a GM, and who is logged in now, has Owner permission (default: false). Needs module 4.0.0 |
| assignedCharacter | boolean |  | query | If true, keep only the actors that are the assigned character of a user who is not a GM (default: false). Needs module 4.0.0 |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Search results containing matching entities

### Try It Out

<ApiTester
  method="GET"
  path="/search"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"query","type":"string","required":false,"source":"query"},{"name":"filter","type":"string","required":false,"source":"query"},{"name":"excludeCompendiums","type":"boolean","required":false,"source":"query"},{"name":"limit","type":"number","required":false,"source":"query"},{"name":"minified","type":"boolean","required":false,"source":"query"},{"name":"ownedByUserId","type":"string","required":false,"source":"query"},{"name":"hasPlayerOwner","type":"boolean","required":false,"source":"query"},{"name":"ownerActive","type":"boolean","required":false,"source":"query"},{"name":"assignedCharacter","type":"boolean","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/search';
const params = {
  clientId: 'your-client-id',
  filter: 'documentType:Actor',
  excludeCompendiums: 'true'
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
curl -X GET 'http://localhost:3010/search?clientId=your-client-id&filter=documentType%3AActor&excludeCompendiums=true' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/search'
params = {
    'clientId': 'your-client-id',
    'filter': 'documentType:Actor',
    'excludeCompendiums': 'true'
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
  const path = '/search';
  const params = {
    clientId: 'your-client-id',
    filter: 'documentType:Actor',
    excludeCompendiums: 'true'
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
  🔤/search🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤filter=documentType:Actor🔤 ➡️ filter
  🔤excludeCompendiums=true🔤 ➡️ excludeCompendiums
  🔤?🧲clientId🧲&🧲filter🧲&🧲excludeCompendiums🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /search🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/search">

**Status:** 200

```json
{
  "type": "search-result",
  "requestId": "search_1735689600000_1-0a1b2c3d",
  "filter": "documentType:Actor",
  "results": [
    {
      "documentType": "Actor",
      "folder": null,
      "id": "EXAMPLEID0000001",
      "name": "test-perrin (halfling monk)",
      "package": null,
      "packageName": null,
      "subType": "character",
      "uuid": "Actor.EXAMPLEID0000001",
      "icon": "systems/dnd5e/tokens/heroes/MonkStaff.webp",
      "journalLink": "@UUID[Actor.EXAMPLEID0000001]{test-perrin (halfling monk)}",
      "tagline": "Actors Directory",
      "formattedMatch": "test-perrin (halfling monk)",
      "resultType": "WorldEntity"
    },
    {
      "documentType": "Actor",
      "folder": null,
      "id": "EXAMPLEID0000002",
      "name": "Updated Test Actor",
      "package": null,
      "packageName": null,
      "subType": "character",
      "uuid": "Actor.EXAMPLEID0000002",
      "icon": "systems/dnd5e/tokens/heroes/ClericDragonborn.webp",
      "journalLink": "@UUID[Actor.EXAMPLEID0000002]{Updated Test Actor}",
      "tagline": "Actors Directory",
      "formattedMatch": "Updated Test Actor",
      "resultType": "WorldEntity"
    }
  ]
}
```

</VersionedExample>


