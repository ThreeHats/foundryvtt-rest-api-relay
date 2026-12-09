---
tag: compendium
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Compendium

## GET /compendium

List all compendium packs

Returns metadata for every compendium pack in the world (id, label, document type, source package, and index size).

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**array** - Array of compendium pack metadata

### Try It Out

<ApiTester
  method="GET"
  path="/compendium"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/compendium';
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
curl -X GET 'http://localhost:3010/compendium?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/compendium'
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
  const path = '/compendium';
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
  🔤/compendium🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /compendium🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/compendium">

**Status:** 200

```json
{
  "compendiums": [
    {
      "id": "dnd5e.heroes",
      "label": "Starter Heroes",
      "documentType": "Actor",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/heroes",
      "size": 12
    },
    {
      "id": "dnd5e.monsters",
      "label": "Monsters (SRD)",
      "documentType": "Actor",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/monsters",
      "size": 331
    },
    {
      "id": "dnd5e.items",
      "label": "Items (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/items",
      "size": 872
    },
    {
      "id": "dnd5e.tradegoods",
      "label": "Trade Goods (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/tradegoods",
      "size": 23
    },
    {
      "id": "dnd5e.spells",
      "label": "Spells (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/spells",
      "size": 319
    },
    {
      "id": "dnd5e.backgrounds",
      "label": "Backgrounds (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/backgrounds",
      "size": 3
    },
    {
      "id": "dnd5e.classes",
      "label": "Classes (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/classes",
      "size": 12
    },
    {
      "id": "dnd5e.subclasses",
      "label": "Subclasses (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/subclasses",
      "size": 12
    },
    {
      "id": "dnd5e.classfeatures",
      "label": "Class & Subclass Features (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/classfeatures",
      "size": 235
    },
    {
      "id": "dnd5e.races",
      "label": "Races (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/races",
      "size": 34
    },
    {
      "id": "dnd5e.monsterfeatures",
      "label": "Monster Features (SRD)",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/monsterfeatures",
      "size": 252
    },
    {
      "id": "dnd5e.rules",
      "label": "Rules (SRD)",
      "documentType": "JournalEntry",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/rules",
      "size": 20
    },
    {
      "id": "dnd5e.tables",
      "label": "Tables (SRD)",
      "documentType": "RollTable",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/tables",
      "size": 31
    },
    {
      "id": "dnd5e.content24",
      "label": "Rules",
      "documentType": "JournalEntry",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/content24",
      "size": 53
    },
    {
      "id": "dnd5e.classes24",
      "label": "Character Classes",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/classes24",
      "size": 282
    },
    {
      "id": "dnd5e.origins24",
      "label": "Character Origins",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/origins24",
      "size": 54
    },
    {
      "id": "dnd5e.feats24",
      "label": "Feats",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/feats24",
      "size": 17
    },
    {
      "id": "dnd5e.spells24",
      "label": "Spells",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/spells24",
      "size": 340
    },
    {
      "id": "dnd5e.equipment24",
      "label": "Equipment",
      "documentType": "Item",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/equipment24",
      "size": 619
    },
    {
      "id": "dnd5e.tables24",
      "label": "Roll Tables",
      "documentType": "RollTable",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/tables24",
      "size": 66
    },
    {
      "id": "dnd5e.actors24",
      "label": "Actors",
      "documentType": "Actor",
      "package": "dnd5e",
      "packageType": "system",
      "system": "dnd5e",
      "path": "systems/dnd5e/packs/actors24",
      "size": 391
    },
    {
      "id": "midi-qol.midiqol-sample-items",
      "label": "MidiQOL Sample Items",
      "documentType": "Item",
      "package": "midi-qol",
      "packageType": "module",
      "system": "dnd5e",
      "path": "modules/midi-qol/packs/sampleitems",
      "size": 78
    }
  ],
  "type": "list-compendiums-result",
  "requestId": "list-compendiums_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## GET /compendium/index

Get the compendium index

Returns the pre-computed compendium index that POST /compendium/index/rebuild built for one document type (default Actor), with optional index-side filters. Claimed users only see entries from packs they can observe. Errors if no index exists for that document type yet.

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| documentType | string |  | query | Document type of the index to read: Actor (default) or Item |
| name | string |  | query | Case-insensitive name substring filter |
| pack | string |  | query | Only entries from this pack ID |
| creatureType | string |  | query | Creature type filter (e.g. dragon, undead; dnd5e Actor index) |
| size | string |  | query | Size filter (e.g. tiny, sm, med, lg, huge, grg; dnd5e Actor index) |
| crMin | number |  | query | Minimum challenge rating (dnd5e Actor index) |
| crMax | number |  | query | Maximum challenge rating (dnd5e Actor index) |
| legendary | boolean |  | query | Only legendary (true) or non-legendary (false) creatures (dnd5e Actor index) |
| spellcasting | boolean |  | query | Only spellcasters (true) or non-spellcasters (false) (dnd5e Actor index) |
| itemType | string |  | query | Item subtype filter (e.g. weapon, spell; Item index) |
| rarity | string |  | query | Rarity filter, e.g. common, rare, veryRare, legendary (dnd5e Item index) |
| spellLevel | number |  | query | Exact spell level (dnd5e Item index) |
| requiresAttunement | boolean |  | query | Only items that require attunement (true) or do not (false) (dnd5e Item index) |
| priceMax | number |  | query | Maximum price in the item's denomination (dnd5e Item index) |
| weightMax | number |  | query | Maximum weight (dnd5e Item index) |
| limit | number |  | query | Maximum number of entries to return (default 200, capped at 1000) |
| offset | number |  | query | Number of matching entries to skip before the page starts, a non-negative integer (default: 0) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**array** - Index metadata (documentType, builtAt, systemId, systemAware), the paging fields total, offset, limit, returned and truncated, and the entries array. The default page is 200 entries

### Try It Out

<ApiTester
  method="GET"
  path="/compendium/index"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"documentType","type":"string","required":false,"source":"query"},{"name":"name","type":"string","required":false,"source":"query"},{"name":"pack","type":"string","required":false,"source":"query"},{"name":"creatureType","type":"string","required":false,"source":"query"},{"name":"size","type":"string","required":false,"source":"query"},{"name":"crMin","type":"number","required":false,"source":"query"},{"name":"crMax","type":"number","required":false,"source":"query"},{"name":"legendary","type":"boolean","required":false,"source":"query"},{"name":"spellcasting","type":"boolean","required":false,"source":"query"},{"name":"itemType","type":"string","required":false,"source":"query"},{"name":"rarity","type":"string","required":false,"source":"query"},{"name":"spellLevel","type":"number","required":false,"source":"query"},{"name":"requiresAttunement","type":"boolean","required":false,"source":"query"},{"name":"priceMax","type":"number","required":false,"source":"query"},{"name":"weightMax","type":"number","required":false,"source":"query"},{"name":"limit","type":"number","required":false,"source":"query"},{"name":"offset","type":"number","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/compendium/index';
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
curl -X GET 'http://localhost:3010/compendium/index?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/compendium/index'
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
  const path = '/compendium/index';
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
  🔤/compendium/index🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /compendium/index🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/compendium/index">

**Status:** 200

```json
{
  "documentType": "Actor",
  "builtAt": 1735689629000,
  "systemId": "dnd5e",
  "systemAware": true,
  "total": 734,
  "offset": 0,
  "limit": 200,
  "returned": 200,
  "truncated": true,
  "entries": [
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000001",
      "id": "EXAMPLEID0000001",
      "name": "Perrin (Halfling Monk)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "sm",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000002",
      "id": "EXAMPLEID0000002",
      "name": "Randal (Human Fighter)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000003",
      "id": "EXAMPLEID0000003",
      "name": "Zanna (Gnome Wizard)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "sm",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000004",
      "id": "EXAMPLEID0000004",
      "name": "Krusk (Half-Orc Paladin)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000005",
      "id": "EXAMPLEID0000005",
      "name": "Sefris (Half-Elf Warlock)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000006",
      "id": "EXAMPLEID0000006",
      "name": "Aoth (Human Druid)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000007",
      "id": "EXAMPLEID0000007",
      "name": "Riswynn (Dwarf Rogue)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000008",
      "id": "EXAMPLEID0000008",
      "name": "Quillathe (Elf Ranger)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000009",
      "id": "EXAMPLEID0000009",
      "name": "Merric (Halfling Barbarian)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "sm",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000010",
      "id": "EXAMPLEID0000010",
      "name": "Akra (Dragonborn Cleric)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000011",
      "id": "EXAMPLEID0000011",
      "name": "Morthos (Tiefling Sorcerer)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.heroes.Actor.EXAMPLEID0000012",
      "id": "EXAMPLEID0000012",
      "name": "Beiro (Half-Elf Bard)",
      "type": "character",
      "img": null,
      "pack": "dnd5e.heroes",
      "cr": null,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000013",
      "id": "EXAMPLEID0000013",
      "name": "Gargoyle",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "elemental",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000014",
      "id": "EXAMPLEID0000014",
      "name": "Spy",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000015",
      "id": "EXAMPLEID0000015",
      "name": "Bulette",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000016",
      "id": "EXAMPLEID0000016",
      "name": "Drider",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 6,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000017",
      "id": "EXAMPLEID0000017",
      "name": "Merrow",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000018",
      "id": "EXAMPLEID0000018",
      "name": "Drow",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000019",
      "id": "EXAMPLEID0000019",
      "name": "Ice Devil",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 14,
      "creatureType": "fiend",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000020",
      "id": "EXAMPLEID0000020",
      "name": "Spider",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000021",
      "id": "EXAMPLEID0000021",
      "name": "Xorn",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "elemental",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000022",
      "id": "EXAMPLEID0000022",
      "name": "Ancient Bronze Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 22,
      "creatureType": "dragon",
      "size": "grg",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000023",
      "id": "EXAMPLEID0000023",
      "name": "Octopus",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000024",
      "id": "EXAMPLEID0000024",
      "name": "Giant Crocodile",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "beast",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000025",
      "id": "EXAMPLEID0000025",
      "name": "Gelatinous Cube",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "ooze",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000026",
      "id": "EXAMPLEID0000026",
      "name": "Erinyes",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 12,
      "creatureType": "fiend",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000027",
      "id": "EXAMPLEID0000027",
      "name": "Adult White Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 13,
      "creatureType": "dragon",
      "size": "huge",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000028",
      "id": "EXAMPLEID0000028",
      "name": "Fire Giant",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 9,
      "creatureType": "giant",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000029",
      "id": "EXAMPLEID0000029",
      "name": "Deer",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000030",
      "id": "EXAMPLEID0000030",
      "name": "Plesiosaurus",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000031",
      "id": "EXAMPLEID0000031",
      "name": "Giant Vulture",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000032",
      "id": "EXAMPLEID0000032",
      "name": "Giant Wasp",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000033",
      "id": "EXAMPLEID0000033",
      "name": "Swarm of Spiders",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000034",
      "id": "EXAMPLEID0000034",
      "name": "Elk",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000035",
      "id": "EXAMPLEID0000035",
      "name": "Lizardfolk",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000036",
      "id": "EXAMPLEID0000036",
      "name": "Djinni",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 11,
      "creatureType": "elemental",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000037",
      "id": "EXAMPLEID0000037",
      "name": "Nightmare",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 3,
      "creatureType": "fiend",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000038",
      "id": "EXAMPLEID0000038",
      "name": "Half-Red Dragon Veteran",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000039",
      "id": "EXAMPLEID0000039",
      "name": "Centaur",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000040",
      "id": "EXAMPLEID0000040",
      "name": "Kobold",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "humanoid",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000041",
      "id": "EXAMPLEID0000041",
      "name": "Storm Giant",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 13,
      "creatureType": "giant",
      "size": "huge",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000042",
      "id": "EXAMPLEID0000042",
      "name": "Vrock",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 6,
      "creatureType": "fiend",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000043",
      "id": "EXAMPLEID0000043",
      "name": "Hobgoblin",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000044",
      "id": "EXAMPLEID0000044",
      "name": "Gynosphinx",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 11,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": true,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000045",
      "id": "EXAMPLEID0000045",
      "name": "Wyvern",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 6,
      "creatureType": "dragon",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000046",
      "id": "EXAMPLEID0000046",
      "name": "Violet Fungus",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "plant",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000047",
      "id": "EXAMPLEID0000047",
      "name": "Warhorse Skeleton",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "undead",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000048",
      "id": "EXAMPLEID0000048",
      "name": "Werewolf",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 3,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000049",
      "id": "EXAMPLEID0000049",
      "name": "Adult Brass Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 13,
      "creatureType": "dragon",
      "size": "huge",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000050",
      "id": "EXAMPLEID0000050",
      "name": "Young Green Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "dragon",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000051",
      "id": "EXAMPLEID0000051",
      "name": "Guardian Naga",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 10,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000052",
      "id": "EXAMPLEID0000052",
      "name": "Will-o'-Wisp",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "undead",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000053",
      "id": "EXAMPLEID0000053",
      "name": "Magmin",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "elemental",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000054",
      "id": "EXAMPLEID0000054",
      "name": "Giant Ape",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 7,
      "creatureType": "beast",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000055",
      "id": "EXAMPLEID0000055",
      "name": "Crab",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000056",
      "id": "EXAMPLEID0000056",
      "name": "Fire Elemental",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "elemental",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000057",
      "id": "EXAMPLEID0000057",
      "name": "Giant Weasel",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000058",
      "id": "EXAMPLEID0000058",
      "name": "Crocodile",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000059",
      "id": "EXAMPLEID0000059",
      "name": "Swarm of Rats",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000060",
      "id": "EXAMPLEID0000060",
      "name": "Gibbering Mouther",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "aberration",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000061",
      "id": "EXAMPLEID0000061",
      "name": "Satyr",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "fey",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000062",
      "id": "EXAMPLEID0000062",
      "name": "Giant Eagle",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000063",
      "id": "EXAMPLEID0000063",
      "name": "Hill Giant",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "giant",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000064",
      "id": "EXAMPLEID0000064",
      "name": "Bearded Devil",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 3,
      "creatureType": "fiend",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000065",
      "id": "EXAMPLEID0000065",
      "name": "Blood Hawk",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000066",
      "id": "EXAMPLEID0000066",
      "name": "Giant Crab",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000067",
      "id": "EXAMPLEID0000067",
      "name": "Panther",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000068",
      "id": "EXAMPLEID0000068",
      "name": "Bone Devil",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 9,
      "creatureType": "fiend",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000069",
      "id": "EXAMPLEID0000069",
      "name": "Cloud Giant",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 9,
      "creatureType": "giant",
      "size": "huge",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000070",
      "id": "EXAMPLEID0000070",
      "name": "Copper Dragon Wyrmling",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "dragon",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000071",
      "id": "EXAMPLEID0000071",
      "name": "Archmage",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 12,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000072",
      "id": "EXAMPLEID0000072",
      "name": "Spirit Naga",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000073",
      "id": "EXAMPLEID0000073",
      "name": "Unseen Servant",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000074",
      "id": "EXAMPLEID0000074",
      "name": "Dust Mephit",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "elemental",
      "size": "sm",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000075",
      "id": "EXAMPLEID0000075",
      "name": "Draft Horse",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000076",
      "id": "EXAMPLEID0000076",
      "name": "Frost Giant",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "giant",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000077",
      "id": "EXAMPLEID0000077",
      "name": "Acolyte",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000078",
      "id": "EXAMPLEID0000078",
      "name": "Harpy",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "monstrosity",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000079",
      "id": "EXAMPLEID0000079",
      "name": "Wererat",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000080",
      "id": "EXAMPLEID0000080",
      "name": "Thug",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000081",
      "id": "EXAMPLEID0000081",
      "name": "Knight",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 3,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000082",
      "id": "EXAMPLEID0000082",
      "name": "Black Bear",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000083",
      "id": "EXAMPLEID0000083",
      "name": "Poisonous Snake",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000084",
      "id": "EXAMPLEID0000084",
      "name": "Vampire",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 13,
      "creatureType": "undead",
      "size": "med",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000085",
      "id": "EXAMPLEID0000085",
      "name": "Guard",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000086",
      "id": "EXAMPLEID0000086",
      "name": "Eagle",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000087",
      "id": "EXAMPLEID0000087",
      "name": "Pegasus",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "celestial",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000088",
      "id": "EXAMPLEID0000088",
      "name": "Assassin",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000089",
      "id": "EXAMPLEID0000089",
      "name": "Ice Mephit",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "elemental",
      "size": "sm",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000090",
      "id": "EXAMPLEID0000090",
      "name": "Wraith",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "undead",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000091",
      "id": "EXAMPLEID0000091",
      "name": "Dire Wolf",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000092",
      "id": "EXAMPLEID0000092",
      "name": "Frog",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000093",
      "id": "EXAMPLEID0000093",
      "name": "Cockatrice",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "monstrosity",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000094",
      "id": "EXAMPLEID0000094",
      "name": "Flying Sword",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "construct",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000095",
      "id": "EXAMPLEID0000095",
      "name": "Reef Shark",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000096",
      "id": "EXAMPLEID0000096",
      "name": "Camel",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000097",
      "id": "EXAMPLEID0000097",
      "name": "Sea Horse",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000098",
      "id": "EXAMPLEID0000098",
      "name": "Tiger",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000099",
      "id": "EXAMPLEID0000099",
      "name": "Young Brass Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 6,
      "creatureType": "dragon",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000100",
      "id": "EXAMPLEID0000100",
      "name": "Unicorn",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "celestial",
      "size": "lg",
      "legendary": true,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000101",
      "id": "EXAMPLEID0000101",
      "name": "Adult Green Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 15,
      "creatureType": "dragon",
      "size": "huge",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000102",
      "id": "EXAMPLEID0000102",
      "name": "Noble",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000103",
      "id": "EXAMPLEID0000103",
      "name": "Grimlock",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000104",
      "id": "EXAMPLEID0000104",
      "name": "Giant Scorpion",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 3,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000105",
      "id": "EXAMPLEID0000105",
      "name": "Orc",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000106",
      "id": "EXAMPLEID0000106",
      "name": "Cloaker",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "aberration",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000107",
      "id": "EXAMPLEID0000107",
      "name": "Tyrannosaurus Rex",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "beast",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000108",
      "id": "EXAMPLEID0000108",
      "name": "Flesh Golem",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "construct",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000109",
      "id": "EXAMPLEID0000109",
      "name": "Giant Centipede",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000110",
      "id": "EXAMPLEID0000110",
      "name": "Lizard",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000111",
      "id": "EXAMPLEID0000111",
      "name": "Black Dragon Wyrmling",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "dragon",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000112",
      "id": "EXAMPLEID0000112",
      "name": "Azer",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "elemental",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000113",
      "id": "EXAMPLEID0000113",
      "name": "Giant Toad",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000114",
      "id": "EXAMPLEID0000114",
      "name": "Ghast",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "undead",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000115",
      "id": "EXAMPLEID0000115",
      "name": "Silver Dragon Wyrmling",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "dragon",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000116",
      "id": "EXAMPLEID0000116",
      "name": "Veteran",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 3,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000117",
      "id": "EXAMPLEID0000117",
      "name": "Wereboar",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 4,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000118",
      "id": "EXAMPLEID0000118",
      "name": "Dancing Lights (medium)",
      "type": "npc",
      "img": "",
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000119",
      "id": "EXAMPLEID0000119",
      "name": "Baboon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000120",
      "id": "EXAMPLEID0000120",
      "name": "Druid",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000121",
      "id": "EXAMPLEID0000121",
      "name": "Hydra",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "monstrosity",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000122",
      "id": "EXAMPLEID0000122",
      "name": "Ape",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000123",
      "id": "EXAMPLEID0000123",
      "name": "Swarm of Centipedes",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000124",
      "id": "EXAMPLEID0000124",
      "name": "Tarrasque",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 30,
      "creatureType": "monstrosity",
      "size": "grg",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000125",
      "id": "EXAMPLEID0000125",
      "name": "Green Dragon Wyrmling",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "dragon",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000126",
      "id": "EXAMPLEID0000126",
      "name": "Ettin",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 4,
      "creatureType": "giant",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000127",
      "id": "EXAMPLEID0000127",
      "name": "Dryad",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "fey",
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000128",
      "id": "EXAMPLEID0000128",
      "name": "Merfolk",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000129",
      "id": "EXAMPLEID0000129",
      "name": "Swarm of Quippers",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000130",
      "id": "EXAMPLEID0000130",
      "name": "Chain Devil",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "fiend",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000131",
      "id": "EXAMPLEID0000131",
      "name": "Oni",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 7,
      "creatureType": "giant",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000132",
      "id": "EXAMPLEID0000132",
      "name": "Raven",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000133",
      "id": "EXAMPLEID0000133",
      "name": "Efreeti",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 11,
      "creatureType": "elemental",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000134",
      "id": "EXAMPLEID0000134",
      "name": "Adult Black Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 14,
      "creatureType": "dragon",
      "size": "huge",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000135",
      "id": "EXAMPLEID0000135",
      "name": "Horned Devil",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 11,
      "creatureType": "fiend",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000136",
      "id": "EXAMPLEID0000136",
      "name": "Manticore",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 3,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000137",
      "id": "EXAMPLEID0000137",
      "name": "Adult Gold Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 17,
      "creatureType": "dragon",
      "size": "huge",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000138",
      "id": "EXAMPLEID0000138",
      "name": "Sprite",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "fey",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000139",
      "id": "EXAMPLEID0000139",
      "name": "Giant Shark",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 5,
      "creatureType": "beast",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000140",
      "id": "EXAMPLEID0000140",
      "name": "Jackal",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000141",
      "id": "EXAMPLEID0000141",
      "name": "Mammoth",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 6,
      "creatureType": "beast",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000142",
      "id": "EXAMPLEID0000142",
      "name": "Lamia",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 4,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000143",
      "id": "EXAMPLEID0000143",
      "name": "Zombie",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "undead",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000144",
      "id": "EXAMPLEID0000144",
      "name": "Treant",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 9,
      "creatureType": "plant",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000145",
      "id": "EXAMPLEID0000145",
      "name": "Young Bronze Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 8,
      "creatureType": "dragon",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000146",
      "id": "EXAMPLEID0000146",
      "name": "Giant Constrictor Snake",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "beast",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000147",
      "id": "EXAMPLEID0000147",
      "name": "Black Pudding",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 4,
      "creatureType": "ooze",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000148",
      "id": "EXAMPLEID0000148",
      "name": "Scout",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000149",
      "id": "EXAMPLEID0000149",
      "name": "Ghoul",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "undead",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000150",
      "id": "EXAMPLEID0000150",
      "name": "Glabrezu",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 9,
      "creatureType": "fiend",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000151",
      "id": "EXAMPLEID0000151",
      "name": "Sea Hag",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "fey",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000152",
      "id": "EXAMPLEID0000152",
      "name": "Chuul",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 4,
      "creatureType": "aberration",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000153",
      "id": "EXAMPLEID0000153",
      "name": "Death Dog",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "monstrosity",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000154",
      "id": "EXAMPLEID0000154",
      "name": "Pony",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000155",
      "id": "EXAMPLEID0000155",
      "name": "Priest",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000156",
      "id": "EXAMPLEID0000156",
      "name": "Swarm of Bats",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000157",
      "id": "EXAMPLEID0000157",
      "name": "Purple Worm",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 15,
      "creatureType": "monstrosity",
      "size": "grg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000158",
      "id": "EXAMPLEID0000158",
      "name": "Specter",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "undead",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000159",
      "id": "EXAMPLEID0000159",
      "name": "Shadow",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "undead",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000160",
      "id": "EXAMPLEID0000160",
      "name": "Young Gold Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 10,
      "creatureType": "dragon",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000161",
      "id": "EXAMPLEID0000161",
      "name": "Bugbear",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000162",
      "id": "EXAMPLEID0000162",
      "name": "Gnoll",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000163",
      "id": "EXAMPLEID0000163",
      "name": "Pit Fiend",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 20,
      "creatureType": "fiend",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000164",
      "id": "EXAMPLEID0000164",
      "name": "Ogre Zombie",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "undead",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000165",
      "id": "EXAMPLEID0000165",
      "name": "Swarm of Insects",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000166",
      "id": "EXAMPLEID0000166",
      "name": "Rhinoceros",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000167",
      "id": "EXAMPLEID0000167",
      "name": "Flying Snake",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000168",
      "id": "EXAMPLEID0000168",
      "name": "Ancient Blue Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 23,
      "creatureType": "dragon",
      "size": "grg",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000169",
      "id": "EXAMPLEID0000169",
      "name": "Stone Giant",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 7,
      "creatureType": "giant",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000170",
      "id": "EXAMPLEID0000170",
      "name": "Axe Beak",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000171",
      "id": "EXAMPLEID0000171",
      "name": "Giant Bat",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000172",
      "id": "EXAMPLEID0000172",
      "name": "Commoner",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "humanoid",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000173",
      "id": "EXAMPLEID0000173",
      "name": "Giant Boar",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000174",
      "id": "EXAMPLEID0000174",
      "name": "Warhorse",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000175",
      "id": "EXAMPLEID0000175",
      "name": "Hippogriff",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 1,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000176",
      "id": "EXAMPLEID0000176",
      "name": "Shrieker",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "plant",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000177",
      "id": "EXAMPLEID0000177",
      "name": "Arcane Sword",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": null,
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000178",
      "id": "EXAMPLEID0000178",
      "name": "Goblin",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "humanoid",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000179",
      "id": "EXAMPLEID0000179",
      "name": "Mummy Lord",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 15,
      "creatureType": "undead",
      "size": "med",
      "legendary": true,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000180",
      "id": "EXAMPLEID0000180",
      "name": "Awakened Tree",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "plant",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000181",
      "id": "EXAMPLEID0000181",
      "name": "Constrictor Snake",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000182",
      "id": "EXAMPLEID0000182",
      "name": "Dancing Lights (tiny)",
      "type": "npc",
      "img": "",
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": null,
      "size": "tiny",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000183",
      "id": "EXAMPLEID0000183",
      "name": "Steam Mephit",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "elemental",
      "size": "sm",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000184",
      "id": "EXAMPLEID0000184",
      "name": "Worg",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000185",
      "id": "EXAMPLEID0000185",
      "name": "Remorhaz",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 11,
      "creatureType": "monstrosity",
      "size": "huge",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000186",
      "id": "EXAMPLEID0000186",
      "name": "Adult Bronze Dragon",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 15,
      "creatureType": "dragon",
      "size": "huge",
      "legendary": true,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000187",
      "id": "EXAMPLEID0000187",
      "name": "Giant Owl",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.25,
      "creatureType": "beast",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000188",
      "id": "EXAMPLEID0000188",
      "name": "Mule",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000189",
      "id": "EXAMPLEID0000189",
      "name": "Succubus/Incubus",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 4,
      "creatureType": "fiend",
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000190",
      "id": "EXAMPLEID0000190",
      "name": "Rust Monster",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "monstrosity",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000191",
      "id": "EXAMPLEID0000191",
      "name": "Weasel",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000192",
      "id": "EXAMPLEID0000192",
      "name": "Ankheg",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "monstrosity",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000193",
      "id": "EXAMPLEID0000193",
      "name": "Planetar",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 16,
      "creatureType": "celestial",
      "size": "lg",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000194",
      "id": "EXAMPLEID0000194",
      "name": "Swarm of Poisonous Snakes",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 2,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000195",
      "id": "EXAMPLEID0000195",
      "name": "Avatar of Death",
      "type": "npc",
      "img": "",
      "pack": "dnd5e.monsters",
      "cr": null,
      "creatureType": "undead",
      "size": "med",
      "legendary": false,
      "spellcasting": true
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000196",
      "id": "EXAMPLEID0000196",
      "name": "Scorpion",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "tiny",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000197",
      "id": "EXAMPLEID0000197",
      "name": "Clay Golem",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 9,
      "creatureType": "construct",
      "size": "lg",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000198",
      "id": "EXAMPLEID0000198",
      "name": "Mastiff",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.125,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000199",
      "id": "EXAMPLEID0000199",
      "name": "Swarm of Wasps",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0.5,
      "creatureType": "beast",
      "size": "med",
      "legendary": false,
      "spellcasting": false
    },
    {
      "uuid": "Compendium.dnd5e.monsters.Actor.EXAMPLEID0000200",
      "id": "EXAMPLEID0000200",
      "name": "Giant Fire Beetle",
      "type": "npc",
      "img": null,
      "pack": "dnd5e.monsters",
      "cr": 0,
      "creatureType": "beast",
      "size": "sm",
      "legendary": false,
      "spellcasting": false
    }
  ],
  "type": "get-compendium-index-result",
  "requestId": "get-compendium-index_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## GET /compendium/:pack/:id

Get a document from a compendium pack

Returns one document from a compendium pack by ID or by exact name (game.packs.get(pack).getDocument(id)).

**Required scope:** `entity:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| pack | string | ✓ | params | Compendium pack collection ID (e.g. dnd5e.monsters) |
| id | string | ✓ | params | Document ID or exact name within the pack |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The full compendium document

### Try It Out

<ApiTester
  method="GET"
  path="/compendium/:pack/:id"
  parameters={[{"name":"pack","type":"string","required":true,"source":"params"},{"name":"id","type":"string","required":true,"source":"params"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/compendium/dnd5e.items/EXAMPLEID0000001';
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
curl -X GET 'http://localhost:3010/compendium/dnd5e.items/EXAMPLEID0000001?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/compendium/dnd5e.items/EXAMPLEID0000001'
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
  const path = '/compendium/dnd5e.items/EXAMPLEID0000001';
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
  🔤/compendium/dnd5e.items/EXAMPLEID0000001🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /compendium/dnd5e.items/EXAMPLEID0000001🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/compendium/:pack/:id">

**Status:** 200

```json
{
  "pack": "dnd5e.items",
  "document": {
    "uuid": "Compendium.dnd5e.items.Item.EXAMPLEID0000001",
    "id": "EXAMPLEID0000001",
    "name": "Abacus",
    "documentType": "Item",
    "img": "icons/commodities/treasure/broach-jewel-gold-blue.webp",
    "data": {
      "_id": "EXAMPLEID0000001",
      "name": "Abacus",
      "type": "loot",
      "img": "icons/commodities/treasure/broach-jewel-gold-blue.webp",
      "system": {
        "description": {
          "value": "<p>The abacus, also called a counting frame, is a calculating tool.</p>",
          "chat": ""
        },
        "source": {
          "custom": "",
          "book": "SRD 5.1",
          "page": "",
          "license": "CC-BY-4.0",
          "rules": "2014",
          "revision": 1
        },
        "quantity": 1,
        "weight": {
          "value": 2,
          "units": "lb"
        },
        "price": {
          "value": 2,
          "denomination": "gp"
        },
        "rarity": "",
        "identified": true,
        "type": {
          "value": "",
          "subtype": ""
        },
        "unidentified": {
          "description": ""
        },
        "container": null,
        "properties": [],
        "identifier": "abacus"
      },
      "effects": [],
      "folder": "EXAMPLEID0000002",
      "sort": 0,
      "ownership": {
        "default": 0
      },
      "flags": {},
      "_stats": {
        "duplicateSource": null,
        "coreVersion": "12.331",
        "systemId": "dnd5e",
        "systemVersion": "4.0.0",
        "createdTime": 1735689653000,
        "modifiedTime": 1735689606000,
        "lastModifiedBy": "EXAMPLEID0000003",
        "compendiumSource": null
      }
    }
  },
  "type": "get-compendium-document-result",
  "requestId": "get-compendium-document_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## POST /compendium/index/rebuild

Rebuild the compendium index

Iterates every compendium pack of one document type (default Actor) and extracts metadata via the systems adapter in the module. For dnd5e actors the index stores cr, creature type, size, legendary and spellcasting. For dnd5e items it stores rarity, spell level, price, weight and attunement. Other systems fall back to name/type only. The index lives in a world-scoped module setting, one sub-index per document type. Rebuilds are manual and per-type because pack contents change rarely. The stored setting has a 2 MB cap across all document types. A world over that cap gets an error with guidance to pass packs and index fewer of them. GM-level mutation: claimed users must be GMs. When the module cannot read a pack, the rebuild continues. The index then has no entry of that pack, and failedPacks in the response names the pack and the error.

**Required scope:** `entity:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| documentType | string |  | body | Document type to index: Actor (default) or Item |
| packs | array |  | body | Limit the rebuild to these pack IDs of the document type (default: all its packs) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Rebuild summary: documentType, builtAt, systemId, per-pack entry counts, failedPacks, total entries, stored size in bytes

### Try It Out

<ApiTester
  method="POST"
  path="/compendium/index/rebuild"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"documentType","type":"string","required":false,"source":"body"},{"name":"packs","type":"array","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/compendium/index/rebuild';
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
  body: JSON.stringify({})
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/compendium/index/rebuild?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/compendium/index/rebuild'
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
  const path = '/compendium/index/rebuild';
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
  🔤/compendium/index/rebuild🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /compendium/index/rebuild🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/compendium/index/rebuild">

**Status:** 200

```json
{
  "documentType": "Actor",
  "builtAt": 1735689629000,
  "systemId": "dnd5e",
  "systemAware": true,
  "packsIndexed": [
    {
      "id": "dnd5e.heroes",
      "label": "Starter Heroes",
      "entries": 12
    },
    {
      "id": "dnd5e.monsters",
      "label": "Monsters (SRD)",
      "entries": 331
    },
    {
      "id": "dnd5e.actors24",
      "label": "Actors",
      "entries": 391
    }
  ],
  "failedPacks": [],
  "entryCount": 734,
  "sizeBytes": 174853,
  "type": "rebuild-compendium-index-result",
  "requestId": "rebuild-compendium-index_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


