---
tag: dnd5e
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Dnd5e

## GET /dnd5e/get-actor-details

Get detailed information for a specific D&D 5e actor

Returns full details about an actor: stats, inventory, spells, features, and other character information. The details array selects what comes back.

**Required scope:** `dnd5e:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| details | array | ✓ | body, query | Array of detail types to retrieve. The values are `resources`, `spells`, `items`, `features`, `stats`, `abilities`, `skills`, `details` and `conditions`. Example: ["stats", "spells"] |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Actor details object containing requested information

### Try It Out

<ApiTester
  method="GET"
  path="/dnd5e/get-actor-details"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"details","type":"array","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/get-actor-details';
const params = {
  clientId: 'your-client-id',
  actorUuid: 'Actor.EXAMPLEID0000001',
  details: '["resources","items","features","spells"]'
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
curl -X GET 'http://localhost:3010/dnd5e/get-actor-details?clientId=your-client-id&actorUuid=Actor.EXAMPLEID0000001&details=%5B%22resources%22%2C%22items%22%2C%22features%22%2C%22spells%22%5D' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/get-actor-details'
params = {
    'clientId': 'your-client-id',
    'actorUuid': 'Actor.EXAMPLEID0000001',
    'details': '["resources","items","features","spells"]'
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
  const path = '/dnd5e/get-actor-details';
  const params = {
    clientId: 'your-client-id',
    actorUuid: 'Actor.EXAMPLEID0000001',
    details: '["resources","items","features","spells"]'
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
  🔤/dnd5e/get-actor-details🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤actorUuid=Actor.EXAMPLEID0000001🔤 ➡️ actorUuid
  🔤details=["resources","items","features","spells"]🔤 ➡️ details
  🔤?🧲clientId🧲&🧲actorUuid🧲&🧲details🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /dnd5e/get-actor-details🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/dnd5e/get-actor-details">

**Status:** 200

```json
{
  "type": "get-actor-details-result",
  "requestId": "get-actor-details_1735689600000_1-0a1b2c3d",
  "data": {
    "uuid": "Actor.EXAMPLEID0000001",
    "resources": {
      "primary": {
        "value": null,
        "max": null,
        "sr": false,
        "lr": false,
        "label": ""
      },
      "secondary": {
        "value": null,
        "max": null,
        "sr": false,
        "lr": false,
        "label": ""
      },
      "tertiary": {
        "value": null,
        "max": null,
        "sr": false,
        "lr": false,
        "label": ""
      }
    },
    "spells": [
      {
        "_id": "EXAMPLEID0000002",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000127",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/air/air-burst-spiral-teal-green.webp",
        "name": "Detect Poison and Disease",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>For the duration, you can sense the presence and location of poisons, poisonous creatures, and diseases within 30 feet of you. You also identify the kind of poison, poisonous creature, or disease in each case.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "10"
          },
          "identifier": "detect-poison-and-disease",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": "A yew leaf"
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "material",
            "concentration"
          ],
          "range": {
            "units": "self"
          },
          "school": "div",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false
            },
            "template": {
              "contiguous": false,
              "size": "30",
              "type": "radius",
              "units": "ft"
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000005",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000128",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/fire/projectile-fireball-smoke-large-blue.webp",
        "name": "Guiding Bolt",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "ammunition": "",
              "attack": {
                "ability": "",
                "bonus": "",
                "critical": {
                  "threshold": null
                },
                "flat": false,
                "type": {
                  "classification": "spell",
                  "value": "ranged"
                }
              },
              "attackMode": "oneHanded",
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "bonus": ""
                },
                "includeBase": true,
                "parts": [
                  {
                    "bonus": "",
                    "custom": {
                      "enabled": false,
                      "formula": ""
                    },
                    "denomination": 6,
                    "number": 4,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": 1
                    },
                    "types": [
                      "radiant"
                    ]
                  }
                ]
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "otherActivityUuid": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "attack",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>A flash of light streaks toward a creature of your choice within range. Make a ranged spell attack against the target. On a hit, the target takes 4d6 radiant damage, and the next attack roll made against this target before the end of your next turn has advantage, thanks to the mystical dim light glittering on the target until then.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the damage increases by 1d6 for each slot level above 1st.</p>"
          },
          "duration": {
            "units": "round",
            "value": "1"
          },
          "identifier": "guiding-bolt",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": true
          },
          "properties": [
            "vocal",
            "somatic"
          ],
          "range": {
            "units": "ft",
            "value": "120"
          },
          "school": "evo",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000006",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000129",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [
          {
            "_id": "EXAMPLEID0000007",
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "changes": [
              {
                "key": "system.bonuses.abilities.save",
                "mode": 2,
                "priority": null,
                "value": "1d4"
              },
              {
                "key": "system.bonuses.mwak.attack",
                "mode": 2,
                "priority": null,
                "value": "1d4"
              },
              {
                "key": "system.bonuses.msak.attack",
                "mode": 2,
                "priority": null,
                "value": "1d4"
              },
              {
                "key": "system.bonuses.rsak.attack",
                "mode": 2,
                "priority": null,
                "value": "1d4"
              },
              {
                "key": "system.bonuses.rwak.attack",
                "mode": 2,
                "priority": null,
                "value": "1d4"
              }
            ],
            "description": "",
            "disabled": true,
            "duration": {
              "combat": null,
              "rounds": 10,
              "seconds": 60,
              "startRound": null,
              "startTime": null,
              "startTurn": null,
              "turns": null
            },
            "flags": {},
            "img": "icons/magic/control/buff-flight-wings-blue.webp",
            "name": "Bless",
            "origin": "Item.EXAMPLEID0000130",
            "sort": 0,
            "statuses": [],
            "system": {},
            "tint": "#ffffff",
            "transfer": false,
            "type": "base"
          }
        ],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/control/buff-flight-wings-blue.webp",
        "name": "Bless",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "ability": "",
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [
                {
                  "_id": "EXAMPLEID0000007"
                }
              ],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "1d4",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>You bless up to three creatures of your choice within range. Whenever a target makes an attack roll or a saving throw before the spell ends, the target can roll 1d4 and add the number rolled to the attack roll or saving throw.</p>\n<p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, you can target one additional creature for each slot level above 1st.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "1"
          },
          "identifier": "bless",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": "A sprinkling of holy water"
          },
          "preparation": {
            "mode": "always",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "material",
            "concentration"
          ],
          "range": {
            "special": "",
            "units": "ft",
            "value": "30"
          },
          "school": "enc",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "3",
              "special": "",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "type": "",
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000008",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000131",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [
          {
            "_id": "EXAMPLEID0000009",
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "changes": [
              {
                "key": "system.bonuses.abilities.save",
                "mode": 2,
                "priority": null,
                "value": "-1d4"
              },
              {
                "key": "system.bonuses.mwak.attack",
                "mode": 2,
                "priority": null,
                "value": "-1d4"
              },
              {
                "key": "system.bonuses.msak.attack",
                "mode": 2,
                "priority": null,
                "value": "-1d4"
              },
              {
                "key": "system.bonuses.rsak.attack",
                "mode": 2,
                "priority": null,
                "value": "-1d4"
              },
              {
                "key": "system.bonuses.rwak.attack",
                "mode": 2,
                "priority": null,
                "value": "-1d4"
              }
            ],
            "description": "<p>Whenever the target makes an attack roll or a saving throw before the spell ends, the target must roll a d4 and subtract the number rolled from the attack roll or saving throw.</p>",
            "disabled": true,
            "duration": {
              "combat": null,
              "rounds": 10,
              "seconds": 60,
              "startRound": null,
              "startTime": null,
              "startTurn": null,
              "turns": null
            },
            "flags": {},
            "img": "icons/magic/unholy/strike-beam-blood-red-purple.webp",
            "name": "Bane",
            "origin": "Item.EXAMPLEID0000132",
            "sort": 0,
            "statuses": [],
            "system": {},
            "tint": "#ffffff",
            "transfer": false,
            "type": "base"
          }
        ],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/unholy/strike-beam-blood-red-purple.webp",
        "name": "Bane",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "allow": false
                },
                "onSave": "half",
                "parts": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [
                {
                  "_id": "EXAMPLEID0000009",
                  "onSave": false
                }
              ],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "save": {
                "ability": [
                  "cha"
                ],
                "dc": {
                  "calculation": "spellcasting",
                  "formula": ""
                }
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "save",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>Up to three creatures of your choice that you can see within range must make Charisma saving throws. Whenever a target that fails this saving throw makes an attack roll or a saving throw before the spell ends, the target must roll a d4 and subtract the number rolled from the attack roll or saving throw.</p>\n<p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, you can target one additional creature for each slot level above 1st.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "1"
          },
          "identifier": "bane",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": "A drop of blood"
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "material",
            "concentration"
          ],
          "range": {
            "units": "ft",
            "value": "30"
          },
          "school": "enc",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "3",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000010",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000133",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/light/explosion-star-small-teal.webp",
        "name": "Purify Food and Drink",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>All nonmagical food and drink within a 5-foot-radius sphere centered on a point of your choice within range is purified and rendered free of poison and disease.</p>"
          },
          "duration": {
            "units": "inst",
            "value": ""
          },
          "identifier": "purify-food-and-drink",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "ritual"
          ],
          "range": {
            "units": "ft",
            "value": "10"
          },
          "school": "trs",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false
            },
            "template": {
              "contiguous": false,
              "size": "5",
              "type": "sphere",
              "units": "ft"
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000011",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000134",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000012",
        "img": "icons/magic/fire/explosion-fireball-small-purple-orange.webp",
        "name": "Thaumaturgy",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>You create one of the following magical effects within range:</p>\n<ul>\n<li>Your voice booms up to three times as loud as normal for 1 minute.</li>\n<li>You cause flames to flicker, brighten, dim, or change color for 1 minute.</li>\n<li>You cause harmless tremors in the ground for 1 minute.</li>\n<li>You create a sound that originates from a point of your choice within range.</li>\n<li>You cause an unlocked door or window to fly open or slam shut.</li>\n<li>You alter the appearance of your eyes for 1 minute.</li>\n</ul>\n<p>If you cast this spell multiple times, you can have up to three of its 1-minute effects active at a time, and you can dismiss such an effect as an action.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "1"
          },
          "identifier": "thaumaturgy",
          "level": 0,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal"
          ],
          "range": {
            "units": "ft",
            "value": "30"
          },
          "school": "trs",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000013",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000135",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/air/air-burst-spiral-blue-gray.webp",
        "name": "Detect Evil and Good",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>For the duration, you know if there is an aberration, celestial, elemental, fey, fiend, or undead within 30 feet of you, as well as where the creature is located. Similarly, you know if there is a place or object within 30 feet of you that has been magically consecrated or desecrated.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "10"
          },
          "identifier": "detect-evil-and-good",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "concentration"
          ],
          "range": {
            "units": "self"
          },
          "school": "div",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false
            },
            "template": {
              "contiguous": false,
              "size": "30",
              "type": "radius",
              "units": "ft"
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000014",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000136",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000012",
        "img": "icons/magic/control/buff-flight-wings-blue.webp",
        "name": "Guidance",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "1d4",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>You touch one willing creature. Once before the spell ends, the target can roll a d4 and add the number rolled to one ability check of its choice. It can roll the die before or after making the ability check. The spell then ends.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "1"
          },
          "identifier": "guidance",
          "level": 0,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "concentration"
          ],
          "range": {
            "units": "touch"
          },
          "school": "div",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000015",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000137",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/air/wind-swirl-purple-blue.webp",
        "name": "Create or Destroy Water",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>You either create or destroy water.</p><p><strong>Create Water.</strong> You create up to 10 gallons of clean water within range in an open container. Alternatively, the water falls as rain in a 30-foot cube within range.</p><p><strong>Destroy Water.</strong> You destroy up to 10 gallons of water in an open container within range. Alternatively, you destroy fog in a 30-foot cube within range.</p><p><strong>Higher Levels. </strong>When you cast this spell using a spell slot of 2nd level or higher, you create or destroy 10 additional gallons of water, or the size of the cube increases by 5 feet, for each slot level above 1st.</p>"
          },
          "duration": {
            "units": "inst",
            "value": ""
          },
          "identifier": "create-or-destroy-water",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": "A drop of water if creating water or a few grains of sand if destroying it."
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "material"
          ],
          "range": {
            "units": "ft",
            "value": "30"
          },
          "school": "trs",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false
            },
            "template": {
              "contiguous": false,
              "size": "30",
              "type": "cube",
              "units": "ft"
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000016",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000138",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/fire/explosion-fireball-small-purple.webp",
        "name": "Command",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "allow": false
                },
                "onSave": "half",
                "parts": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "save": {
                "ability": [
                  "wis"
                ],
                "dc": {
                  "calculation": "spellcasting",
                  "formula": ""
                }
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "save",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>You speak a one-word command to a creature you can see within range. The target must succeed on a Wisdom saving throw or follow the command on its next turn. The spell has no effect if the target is undead, if it doesn't understand your language, or if your command is directly harmful to it.</p><p>Some typical commands and their effects follow. You might issue a command other than one described here. If you do so, the DM determines how the target behaves. If the target can't follow your command, the spell ends.</p><p><strong>Approach.</strong> The target moves toward you by the shortest and most direct route, ending its turn if it moves within 5 feet of you.</p><p><strong>Drop.</strong> The target drops whatever it is holding and then ends its turn.</p><p><strong>Flee.</strong> The target spends its turn moving away from you by the fastest available means.</p><p><strong>Grovel.</strong> The target falls prone and then ends its turn.</p><p><strong>Halt.</strong> The target doesn't move and takes no actions. A flying creature stays aloft, provided that it is able to do so. If it must move to stay aloft, it flies the minimum distance needed to remain in the air.</p><p><strong>Higher Levels. </strong>When you cast this spell using a spell slot of 2nd level or higher, you can affect one additional creature for each slot level above 1st. The creatures must be within 30 feet of each other when you target them.</p>"
          },
          "duration": {
            "units": "round",
            "value": "1"
          },
          "identifier": "command",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal"
          ],
          "range": {
            "units": "ft",
            "value": "60"
          },
          "school": "enc",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000017",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000139",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/light/explosion-star-blue.webp",
        "name": "Detect Magic",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>For the duration, you sense the presence of magic within 30 feet of you. If you sense magic in this way, you can use your action to see a faint aura around any visible creature or object in the area that bears magic, and you learn its school of magic, if any.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "10"
          },
          "identifier": "detect-magic",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": true
          },
          "properties": [
            "vocal",
            "somatic",
            "ritual",
            "concentration"
          ],
          "range": {
            "units": "self"
          },
          "school": "div",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false
            },
            "template": {
              "contiguous": false,
              "size": "30",
              "type": "radius",
              "units": "ft"
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000018",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000140",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
        "name": "Sanctuary",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "bonus",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "allow": false
                },
                "onSave": "half",
                "parts": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "save": {
                "ability": [
                  "wis"
                ],
                "dc": {
                  "calculation": "spellcasting",
                  "formula": ""
                }
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "save",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>You ward a creature within range against attack. Until the spell ends, any creature who targets the warded creature with an attack or a harmful spell must first make a Wisdom saving throw. On a failed save, the creature must choose a new target or lose the attack or spell. This spell doesn't protect the warded creature from area effects, such as the explosion of a Fireball.</p><p>If the warded creature makes an attack or casts a spell that affects an enemy creature, this spell ends.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "1"
          },
          "identifier": "sanctuary",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": "A small silver mirror"
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "material"
          ],
          "range": {
            "units": "ft",
            "value": "30"
          },
          "school": "abj",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000019",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000141",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [
          {
            "_id": "EXAMPLEID0000020",
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "changes": [
              {
                "key": "system.attributes.ac.bonus",
                "mode": 2,
                "priority": null,
                "value": "2"
              }
            ],
            "description": "<p>The target gains it a +2 bonus to AC for the duration.</p>",
            "disabled": true,
            "duration": {
              "combat": null,
              "rounds": null,
              "seconds": 600,
              "startRound": null,
              "startTime": null,
              "startTurn": null,
              "turns": null
            },
            "flags": {},
            "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
            "name": "Shield of Faith",
            "origin": "Compendium.dnd5e.spells.Item.EXAMPLEID0000141",
            "sort": 0,
            "statuses": [],
            "system": {},
            "tint": "#ffffff",
            "transfer": false,
            "type": "base"
          }
        ],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
        "name": "Shield of Faith",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "bonus",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [
                {
                  "_id": "EXAMPLEID0000020"
                }
              ],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>A shimmering field appears and surrounds a creature of your choice within range, granting it a +2 bonus to AC for the duration.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "10"
          },
          "identifier": "shield-of-faith",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": "A small parchment with a bit of holy text written on it."
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "material",
            "concentration"
          ],
          "range": {
            "units": "ft",
            "value": "60"
          },
          "school": "abj",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000021",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000142",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/unholy/strike-beam-blood-red-teal.webp",
        "name": "Inflict Wounds",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "ammunition": "",
              "attack": {
                "ability": "",
                "bonus": "",
                "critical": {
                  "threshold": null
                },
                "flat": false,
                "type": {
                  "classification": "spell",
                  "value": "melee"
                }
              },
              "attackMode": "oneHanded",
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "bonus": ""
                },
                "includeBase": true,
                "parts": [
                  {
                    "bonus": "",
                    "custom": {
                      "enabled": false,
                      "formula": ""
                    },
                    "denomination": 10,
                    "number": 3,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": 1
                    },
                    "types": [
                      "necrotic"
                    ]
                  }
                ]
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "otherActivityUuid": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "attack",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>Make a melee spell Attack against a creature you can reach. On a hit, the target takes 3d10 necrotic damage.</p><p><strong>At Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the damage increases by 1d10 for each slot level above 1st.</p>"
          },
          "duration": {
            "units": "inst",
            "value": ""
          },
          "identifier": "inflict-wounds",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic"
          ],
          "range": {
            "units": "touch"
          },
          "school": "nec",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000022",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000143",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000012",
        "img": "icons/magic/light/beam-rays-orange.webp",
        "name": "Sacred Flame",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "allow": false
                },
                "onSave": "none",
                "parts": [
                  {
                    "bonus": "",
                    "custom": {
                      "enabled": false,
                      "formula": ""
                    },
                    "denomination": 8,
                    "number": 1,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": 1
                    },
                    "types": [
                      "radiant"
                    ]
                  }
                ]
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "save": {
                "ability": [
                  "dex"
                ],
                "dc": {
                  "calculation": "spellcasting",
                  "formula": ""
                }
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "save",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>Flame-like radiance descends on a creature that you can see within range. The target must succeed on a Dexterity saving throw or take 1d8 radiant damage. The target gains no benefit from cover for this saving throw.</p><p>The spell's damage increases by 1d8 when you reach 5th level (2d8), 11th level (3d8), and 17th level (4d8).</p>"
          },
          "duration": {
            "units": "inst",
            "value": ""
          },
          "identifier": "sacred-flame",
          "level": 0,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic"
          ],
          "range": {
            "units": "ft",
            "value": "60"
          },
          "school": "evo",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000023",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000144",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/life/heart-cross-green.webp",
        "name": "Healing Word",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "ability": "",
          "activation": {
            "condition": "",
            "type": "bonus",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "healing": {
                "bonus": "@mod",
                "custom": {
                  "enabled": false,
                  "formula": ""
                },
                "denomination": 4,
                "number": 1,
                "scaling": {
                  "formula": "",
                  "mode": "whole",
                  "number": 1
                },
                "types": [
                  "healing"
                ]
              },
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "heal",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>A creature of your choice that you can see within range regains hit points equal to 1d4 + your spellcasting ability modifier. This spell has no effect on undead or constructs.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the healing increases by 1d4 for each slot level above 1st.</p>"
          },
          "duration": {
            "units": "inst",
            "value": ""
          },
          "identifier": "healing-word",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "always",
            "prepared": false
          },
          "properties": [
            "vocal"
          ],
          "range": {
            "special": "",
            "units": "ft",
            "value": "60"
          },
          "school": "evo",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "special": "",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "type": "",
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000024",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000145",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/life/heart-cross-green.webp",
        "name": "Cure Wounds",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "healing": {
                "bonus": "@mod",
                "custom": {
                  "enabled": false,
                  "formula": ""
                },
                "denomination": 8,
                "number": 1,
                "scaling": {
                  "formula": "",
                  "mode": "whole",
                  "number": 1
                },
                "types": [
                  "healing"
                ]
              },
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "heal",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>A creature you touch regains a number of hit points equal to 1d8 + your spellcasting ability modifier. This spell has no effect on undead or constructs.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the healing increases by 1d8 for each slot level above 1st.</p>"
          },
          "duration": {
            "units": "inst",
            "value": ""
          },
          "identifier": "cure-wounds",
          "level": 1,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": ""
          },
          "preparation": {
            "mode": "prepared",
            "prepared": true
          },
          "properties": [
            "vocal",
            "somatic"
          ],
          "range": {
            "units": "touch"
          },
          "school": "evo",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "_id": "EXAMPLEID0000025",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000146",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000003",
        "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
        "name": "Protection from Evil and Good",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>Until the spell ends, one willing creature you touch is protected against certain types of creatures: aberrations, celestials, elementals, fey, fiends, and undead.</p><p>The protection grants several benefits. Creatures of those types have disadvantage on attack rolls against the target. The target also can't be charmed, frightened, or possessed by them. If the target is already charmed, frightened, or possessed by such a creature, the target has advantage on any new saving throw against the relevant effect.</p>"
          },
          "duration": {
            "units": "minute",
            "value": "10"
          },
          "identifier": "protection-from-evil-and-good",
          "level": 1,
          "materials": {
            "consumed": true,
            "cost": 0,
            "supply": 0,
            "value": "Holy water or powdered silver and iron, which the spell consumes"
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "material",
            "concentration"
          ],
          "range": {
            "units": "touch"
          },
          "school": "abj",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "sourceClass": "cleric",
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "spell"
      },
      {
        "effects": [
          {
            "_id": "EXAMPLEID0000026",
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "changes": [],
            "description": "",
            "disabled": true,
            "duration": {
              "combat": null,
              "rounds": null,
              "seconds": 3600,
              "startRound": null,
              "startTime": null,
              "startTurn": null,
              "turns": null
            },
            "flags": {},
            "img": "icons/magic/control/energy-stream-link-large-teal.webp",
            "name": "Polymorph",
            "origin": "Compendium.dnd5e.spells.Item.EXAMPLEID0000147",
            "sort": 0,
            "statuses": [
              "transformed"
            ],
            "system": {},
            "tint": "#ffffff",
            "transfer": false,
            "type": "base"
          }
        ],
        "img": "icons/magic/control/energy-stream-link-large-teal.webp",
        "name": "test-polymorph",
        "system": {
          "activation": {
            "condition": "",
            "type": "action",
            "value": 1
          },
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "override": false,
                "type": "action",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "allow": false
                },
                "onSave": "half",
                "parts": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "units": "inst"
              },
              "effectConditionText": "",
              "effects": [
                {
                  "_id": "EXAMPLEID0000026",
                  "onSave": false
                }
              ],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "units": "self"
              },
              "save": {
                "ability": [
                  "wis"
                ],
                "dc": {
                  "calculation": "spellcasting",
                  "formula": ""
                }
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "units": "ft"
                }
              },
              "type": "save",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "description": {
            "chat": "",
            "value": "<p>This spell transforms a creature that you can see within range into a new form. An unwilling creature must make a Wisdom saving throw to avoid the effect. The spell has no effect on a Shapechanger or a creature with 0 Hit Points.</p><p>The transformation lasts for the Duration, or until the target drops to 0 Hit Points or dies. The new form can be any beast whose Challenge rating is equal to or less than the target's (or the target's level, if it doesn't have a challenge rating). The target's game statistics, including mental Ability Scores, are replaced by the Statistics of the chosen beast. It retains its Alignment and personality.</p><p>The target assumes the Hit Points of its new form. When it reverts to its normal form, the creature returns to the number of hit points it had before it transformed. If it reverts as a result of dropping to 0 hit points, any excess damage carries over to its normal form. As long as the excess damage doesn't reduce the creature's normal form to 0 hit points, it isn't knocked Unconscious.</p><p>The creature is limited in the Actions it can perform by the Nature of its new form, and it can't speak, cast Spells, or take any other action that requires hands or speech.</p><p>The target's gear melds into the new form. The creature can't activate, use, wield, or otherwise benefit from any of its Equipment.</p>"
          },
          "duration": {
            "units": "hour",
            "value": "1"
          },
          "identifier": "polymorph",
          "level": 4,
          "materials": {
            "consumed": false,
            "cost": 0,
            "supply": 0,
            "value": "A caterpillar cocoon"
          },
          "preparation": {
            "mode": "prepared",
            "prepared": false
          },
          "properties": [
            "vocal",
            "somatic",
            "material",
            "concentration"
          ],
          "range": {
            "units": "ft",
            "value": "60"
          },
          "school": "trs",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "target": {
            "affects": {
              "choice": false,
              "count": "1",
              "type": "creature"
            },
            "template": {
              "contiguous": false,
              "units": ""
            }
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          },
          "sourceClass": "cleric"
        },
        "type": "spell",
        "folder": null,
        "sort": 0,
        "ownership": {
          "EXAMPLEID0000027": 3,
          "default": 0
        },
        "flags": {},
        "_stats": {
          "compendiumSource": null,
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": 1735690733000,
          "modifiedTime": 1735690686000,
          "lastModifiedBy": "EXAMPLEID0000027"
        },
        "_id": "EXAMPLEID0000028"
      }
    ],
    "spellSlots": {
      "spell1": {
        "value": 2,
        "max": 2
      }
    },
    "items": [
      {
        "_id": "EXAMPLEID0000029",
        "_stats": {
          "compendiumSource": null,
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": null,
        "img": "icons/commodities/treasure/broach-jewel-gold-blue.webp",
        "name": "Holy Symbol",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "container": null,
          "description": {
            "chat": "",
            "value": "<p>This talisman serves as a spellcasting focus, helping the practitioner to channel arcane, primal, or divine energies.</p><p><strong>Spellcasting Focus. </strong>An arcane focus is a special item designed to channel the power of arcane spells. A sorcerer, warlock, or wizard can use such an item as a spellcasting focus, using it in place of any material component which does not list a cost.</p>"
          },
          "identified": true,
          "identifier": "holy-symbol",
          "price": {
            "denomination": "gp",
            "value": 20
          },
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": ""
          },
          "unidentified": {
            "description": ""
          },
          "weight": {
            "units": "lb",
            "value": 3
          }
        },
        "type": "loot"
      },
      {
        "_id": "EXAMPLEID0000030",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000148",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000031",
        "img": "icons/sundries/lights/torch-black.webp",
        "name": "Tinderbox",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "container": "EXAMPLEID0000032",
          "description": {
            "chat": "",
            "value": "<p>This small container holds flint, fire steel, and tinder (usually dry cloth soaked in light oil) used to kindle a fire. Using it to light a torch - or anything else with abundant, exposed fuel - takes an action. Lighting any other fire takes 1 minute.</p>\n<p> </p>"
          },
          "identified": true,
          "identifier": "tinderbox",
          "price": {
            "denomination": "sp",
            "value": 5
          },
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": ""
          },
          "unidentified": {
            "description": ""
          },
          "weight": {
            "units": "lb",
            "value": 1
          }
        },
        "type": "loot"
      },
      {
        "_id": "EXAMPLEID0000033",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000149",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000031",
        "img": "icons/sundries/survival/wetskin-leather-purple.webp",
        "name": "Waterskin",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "action",
                "value": 1
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": [
                  {
                    "scaling": {
                      "formula": "",
                      "mode": ""
                    },
                    "target": "",
                    "type": "itemUses",
                    "value": "1"
                  }
                ]
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "inst",
                "value": ""
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "touch"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "",
                  "special": "",
                  "type": ""
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "",
                  "type": "",
                  "units": "",
                  "width": ""
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "attuned": false,
          "attunement": "",
          "container": "EXAMPLEID0000034",
          "damage": {
            "base": {
              "custom": {
                "enabled": false
              },
              "denomination": null,
              "number": null,
              "scaling": {
                "number": 1
              },
              "types": []
            },
            "replace": false
          },
          "description": {
            "chat": "",
            "value": "<p>A leather hide sewn into an enclosed skin which can contain up to 4 pints of liquid. It weighs 5 pounds when full; a pint of water is approximately 1 pound.</p>"
          },
          "equipped": false,
          "identified": true,
          "identifier": "waterskin",
          "magicalBonus": null,
          "price": {
            "denomination": "sp",
            "value": 2
          },
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "food"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "autoDestroy": false,
            "max": "4",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 5
          }
        },
        "type": "consumable"
      },
      {
        "_id": "EXAMPLEID0000035",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000150",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000031",
        "img": "icons/sundries/lights/torch-black.webp",
        "name": "Torch",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "action",
                "value": 1
              },
              "ammunition": "",
              "attack": {
                "ability": "str",
                "bonus": "",
                "critical": {
                  "threshold": null
                },
                "flat": false,
                "type": {
                  "classification": "weapon",
                  "value": "melee"
                }
              },
              "attackMode": "oneHanded",
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": [
                  {
                    "scaling": {
                      "formula": "",
                      "mode": ""
                    },
                    "target": "",
                    "type": "itemUses",
                    "value": "1"
                  }
                ]
              },
              "damage": {
                "critical": {
                  "bonus": ""
                },
                "includeBase": true,
                "parts": [
                  {
                    "bonus": "",
                    "custom": {
                      "enabled": true,
                      "formula": "1"
                    },
                    "denomination": null,
                    "number": null,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": null
                    },
                    "types": [
                      "fire"
                    ]
                  }
                ]
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "hour",
                "value": "1"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "otherActivityUuid": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "self"
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "",
                  "special": "",
                  "type": ""
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "40",
                  "type": "radius",
                  "units": "ft",
                  "width": ""
                }
              },
              "type": "attack",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "attuned": false,
          "attunement": "",
          "container": "EXAMPLEID0000032",
          "damage": {
            "base": {
              "bonus": "",
              "custom": {
                "enabled": true,
                "formula": "1"
              },
              "denomination": null,
              "number": null,
              "scaling": {
                "formula": "",
                "mode": "",
                "number": null
              },
              "types": [
                "fire"
              ]
            },
            "replace": false
          },
          "description": {
            "chat": "",
            "value": "<p>A torch burns for 1 hour, providing bright light in a 20-foot radius and dim light for an additional 20 feet. If you make a melee attack with a burning torch and hit, it deals 1 fire damage.</p>"
          },
          "equipped": false,
          "identified": true,
          "identifier": "torch",
          "magicalBonus": null,
          "price": {
            "denomination": "cp",
            "value": 1
          },
          "properties": [],
          "quantity": 10,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "trinket"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "autoDestroy": false,
            "max": "1",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 1
          }
        },
        "type": "consumable"
      },
      {
        "_id": "EXAMPLEID0000036",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000151",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000037",
        "img": "icons/consumables/grains/breadsticks-crackers-wrapped-ration-brown.webp",
        "name": "Stick of Incense",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "container": null,
          "description": {
            "chat": "",
            "value": "<p>When blocks of incense cannot be used or a cheaper alternative is required, people often use these to perfume the air, whether for pleasurable or religious purposes.</p>"
          },
          "identified": true,
          "identifier": "stick-of-incense",
          "price": {
            "denomination": "sp",
            "value": 2
          },
          "properties": [],
          "quantity": 5,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": ""
          },
          "unidentified": {
            "description": ""
          },
          "weight": {
            "units": "lb",
            "value": 0
          }
        },
        "type": "loot"
      },
      {
        "_id": "EXAMPLEID0000038",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000152",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000039",
        "img": "icons/equipment/chest/shirt-collared-brown.webp",
        "name": "Common Clothes",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "inst",
                "value": ""
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "",
                  "special": "",
                  "type": ""
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "",
                  "type": "",
                  "units": "",
                  "width": ""
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "armor": {
            "dex": null,
            "magicalBonus": null,
            "value": null
          },
          "attuned": false,
          "attunement": "",
          "container": null,
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>Clothes worn by most commoners.</p>"
          },
          "equipped": false,
          "hp": {
            "conditions": "",
            "dt": null,
            "max": 0,
            "value": 0
          },
          "identified": true,
          "identifier": "common-clothes",
          "price": {
            "denomination": "sp",
            "value": 5
          },
          "proficient": null,
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "speed": {
            "conditions": "",
            "value": null
          },
          "strength": null,
          "type": {
            "baseItem": "",
            "value": "clothing"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 3
          }
        },
        "type": "equipment"
      },
      {
        "_id": "EXAMPLEID0000040",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000153",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000031",
        "img": "icons/consumables/grains/bread-loaf-boule-rustic-brown.webp",
        "name": "Rations",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "action",
                "value": 1
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": [
                  {
                    "scaling": {
                      "formula": "",
                      "mode": ""
                    },
                    "target": "",
                    "type": "itemUses",
                    "value": "1"
                  }
                ]
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "inst",
                "value": ""
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "touch"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "special": "",
                  "type": "creature"
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "",
                  "type": "",
                  "units": "",
                  "width": ""
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "attuned": false,
          "attunement": "",
          "container": "EXAMPLEID0000041",
          "damage": {
            "base": {
              "custom": {
                "enabled": false
              },
              "denomination": null,
              "number": null,
              "scaling": {
                "number": 1
              },
              "types": []
            },
            "replace": false
          },
          "description": {
            "chat": "",
            "value": "<p>Rations consist of dry foods suitable for extended travel, including jerky, dried fruit, hardtack, and nuts.</p>"
          },
          "equipped": false,
          "identified": true,
          "identifier": "rations",
          "magicalBonus": null,
          "price": {
            "denomination": "sp",
            "value": 5
          },
          "properties": [],
          "quantity": 10,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "food"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "autoDestroy": true,
            "max": "1",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 2
          }
        },
        "type": "consumable"
      },
      {
        "_id": "EXAMPLEID0000042",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000154",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000037",
        "img": "icons/sundries/survival/bedroll-grey.webp",
        "name": "Bedroll",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "container": null,
          "description": {
            "chat": "",
            "value": "<p>Roll of cloth used by traveller to sleep in.</p>"
          },
          "identified": true,
          "identifier": "bedroll",
          "price": {
            "denomination": "gp",
            "value": 1
          },
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": ""
          },
          "unidentified": {
            "description": ""
          },
          "weight": {
            "units": "lb",
            "value": 7
          }
        },
        "type": "loot"
      },
      {
        "_id": "EXAMPLEID0000043",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000155",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {
          "dnd5e": {
            "riders": {
              "activity": [],
              "effect": []
            }
          }
        },
        "folder": "EXAMPLEID0000044",
        "img": "icons/sundries/survival/rope-wrapped-brown.webp",
        "name": "Hempen Rope (50 ft.)",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "action",
                "value": 1
              },
              "check": {
                "ability": "str",
                "associated": [],
                "dc": {
                  "calculation": "",
                  "formula": "17"
                }
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": [
                  {
                    "scaling": {},
                    "target": "",
                    "type": "itemUses",
                    "value": "1"
                  }
                ]
              },
              "damage": {
                "onSave": "half",
                "parts": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "inst",
                "value": ""
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "name": "Burst",
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "self"
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "",
                  "special": "",
                  "type": ""
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "",
                  "type": "",
                  "units": "",
                  "width": ""
                }
              },
              "type": "check",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            }
          },
          "attuned": false,
          "attunement": "",
          "container": null,
          "damage": {
            "base": {
              "custom": {
                "enabled": false
              },
              "denomination": null,
              "number": null,
              "scaling": {
                "number": 1
              },
              "types": []
            },
            "replace": false
          },
          "description": {
            "chat": "",
            "value": "<p>Rope, whether made of hemp or silk, has 2 hit points and can be burst with a DC 17 Strength check.</p>"
          },
          "equipped": false,
          "identified": true,
          "identifier": "hempen-rope-50-ft",
          "magicalBonus": null,
          "price": {
            "denomination": "gp",
            "value": 1
          },
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "trinket"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "autoDestroy": false,
            "max": "1",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 10
          }
        },
        "type": "consumable"
      },
      {
        "_id": "EXAMPLEID0000045",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000156",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000046",
        "img": "icons/weapons/ammunition/arrow-broadhead-white.webp",
        "name": "Crossbow Bolt",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {},
          "attuned": false,
          "attunement": "",
          "container": null,
          "damage": {
            "base": {
              "bonus": "",
              "custom": {
                "enabled": false,
                "formula": ""
              },
              "denomination": 0,
              "number": null,
              "scaling": {
                "formula": "",
                "mode": "",
                "number": null
              },
              "types": []
            },
            "replace": false
          },
          "description": {
            "chat": "",
            "value": "<p>This ammunition is used for all varieties of crossbow and is typically a short metal shaft with a narrow piercing tip.</p>"
          },
          "equipped": false,
          "identified": true,
          "identifier": "crossbow-bolt",
          "magicalBonus": null,
          "price": {
            "denomination": "cp",
            "value": 2
          },
          "properties": [],
          "quantity": 20,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "crossbowBolt",
            "value": "ammo"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "autoDestroy": false,
            "max": "",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 0.075
          }
        },
        "type": "consumable"
      },
      {
        "_id": "EXAMPLEID0000047",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000157",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000037",
        "img": "icons/tools/cooking/fork-steel-tan.webp",
        "name": "Mess Kit",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "container": null,
          "description": {
            "chat": "",
            "value": "<p>This tin box contains a cup and simple cutlery. The box clamps together, and one side can be used as a cooking pan and the other as a plate or shallow bowl.</p>"
          },
          "identified": true,
          "identifier": "mess-kit",
          "price": {
            "denomination": "sp",
            "value": 2
          },
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": ""
          },
          "unidentified": {
            "description": ""
          },
          "weight": {
            "units": "lb",
            "value": 1
          }
        },
        "type": "loot"
      },
      {
        "_id": "EXAMPLEID0000048",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000158",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000049",
        "img": "icons/equipment/chest/breastplate-banded-steel.webp",
        "name": "Scale Mail",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {},
          "armor": {
            "dex": 2,
            "magicalBonus": null,
            "value": 14
          },
          "attuned": false,
          "attunement": "",
          "container": null,
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>This armor consists of a coat and leggings (and perhaps a separate skirt) of leather covered with overlapping pieces of metal, much like the scales of a fish. The suit includes gauntlets.</p>"
          },
          "equipped": true,
          "hp": {
            "conditions": "",
            "dt": null,
            "max": 0,
            "value": 0
          },
          "identified": true,
          "identifier": "scale-mail",
          "price": {
            "denomination": "gp",
            "value": 50
          },
          "proficient": null,
          "properties": [
            "stealthDisadvantage"
          ],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "speed": {
            "conditions": "",
            "value": null
          },
          "strength": null,
          "type": {
            "baseItem": "scalemail",
            "value": "medium"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 45
          }
        },
        "type": "equipment"
      },
      {
        "_id": "EXAMPLEID0000050",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000159",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000051",
        "img": "icons/weapons/crossbows/crossbow-simple-brown.webp",
        "name": "Light Crossbow",
        "ownership": {
          "default": 0
        },
        "sort": 300000,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "action",
                "value": 1
              },
              "ammunition": "",
              "attack": {
                "ability": "",
                "bonus": "",
                "critical": {
                  "threshold": null
                },
                "flat": false,
                "type": {
                  "classification": "weapon",
                  "value": "ranged"
                }
              },
              "attackMode": "oneHanded",
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "bonus": ""
                },
                "includeBase": true,
                "parts": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "inst",
                "value": ""
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "otherActivityUuid": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "ft",
                "value": "80"
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "",
                  "special": "",
                  "type": ""
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "",
                  "type": "",
                  "units": "",
                  "width": ""
                }
              },
              "type": "attack",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "ammunition": {
            "type": "crossbowBolt"
          },
          "armor": {
            "value": 10
          },
          "attuned": false,
          "attunement": "",
          "container": null,
          "cover": null,
          "crewed": false,
          "damage": {
            "base": {
              "bonus": "",
              "custom": {
                "enabled": false,
                "formula": ""
              },
              "denomination": 8,
              "number": 1,
              "scaling": {
                "formula": "",
                "mode": "",
                "number": null
              },
              "types": [
                "piercing"
              ]
            },
            "versatile": {
              "bonus": "",
              "custom": {
                "enabled": false,
                "formula": ""
              },
              "denomination": null,
              "number": null,
              "scaling": {
                "formula": "",
                "mode": "",
                "number": null
              },
              "types": []
            }
          },
          "description": {
            "chat": "",
            "value": "<p>A small crossbow with a wooden haft and a tense cord which is capable of firing a single bolt which can puncture even heavy armor at close range.</p>"
          },
          "equipped": true,
          "hp": {
            "conditions": "",
            "dt": null,
            "max": 0,
            "value": 0
          },
          "identified": true,
          "identifier": "light-crossbow",
          "magicalBonus": null,
          "mastery": "",
          "price": {
            "denomination": "gp",
            "value": 25
          },
          "proficient": null,
          "properties": [
            "amm",
            "lod",
            "two"
          ],
          "quantity": 1,
          "range": {
            "long": 320,
            "reach": null,
            "units": "ft",
            "value": 80
          },
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "baseItem": "lightcrossbow",
            "value": "simpleR"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 5
          }
        },
        "type": "weapon"
      },
      {
        "_id": "EXAMPLEID0000052",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000160",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000039",
        "img": "icons/equipment/back/mantle-collared-black.webp",
        "name": "Vestments",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "",
                "value": null
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "inst",
                "value": ""
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "self"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "",
                  "special": "",
                  "type": ""
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "",
                  "type": "",
                  "units": "",
                  "width": ""
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "armor": {
            "dex": null,
            "magicalBonus": null,
            "value": null
          },
          "attuned": false,
          "attunement": "",
          "container": null,
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>Simple or ostentacious wear, often used by priests and other religious figures for use in rituals and ceremonies.</p>"
          },
          "equipped": false,
          "hp": {
            "conditions": "",
            "dt": null,
            "max": 0,
            "value": 0
          },
          "identified": true,
          "identifier": "vestments",
          "price": {
            "denomination": "gp",
            "value": 1
          },
          "proficient": null,
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "speed": {
            "conditions": "",
            "value": null
          },
          "strength": null,
          "type": {
            "baseItem": "",
            "value": "clothing"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 4
          }
        },
        "type": "equipment"
      },
      {
        "_id": "EXAMPLEID0000053",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000161",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000037",
        "img": "icons/sundries/books/book-purple-cross.webp",
        "name": "Prayer Book",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "container": null,
          "description": {
            "chat": "",
            "value": "<p>A book containing prayers and incantations dedicated to a specific power for the faithful to follow.</p>"
          },
          "identified": true,
          "identifier": "prayer-book",
          "price": {
            "denomination": "gp",
            "value": 25
          },
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": ""
          },
          "unidentified": {
            "description": ""
          },
          "weight": {
            "units": "lb",
            "value": 5
          }
        },
        "type": "loot"
      },
      {
        "_id": "EXAMPLEID0000054",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000162",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000049",
        "img": "icons/equipment/shield/round-wooden-boss-steel-brown.webp",
        "name": "Shield",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {},
          "armor": {
            "dex": null,
            "magicalBonus": null,
            "value": 2
          },
          "attuned": false,
          "attunement": "",
          "container": null,
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>A shield is made from wood or metal and is carried in one hand. Wielding a shield increases your Armor Class by 2. You can benefit from only one shield at a time.</p>"
          },
          "equipped": true,
          "hp": {
            "conditions": "",
            "dt": null,
            "max": 0,
            "value": 0
          },
          "identified": true,
          "identifier": "shield",
          "price": {
            "denomination": "gp",
            "value": 10
          },
          "proficient": null,
          "properties": [],
          "quantity": 1,
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "speed": {
            "conditions": "",
            "value": null
          },
          "strength": null,
          "type": {
            "baseItem": "shield",
            "value": "shield"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 6
          }
        },
        "type": "equipment"
      },
      {
        "_id": "EXAMPLEID0000055",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000163",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000051",
        "img": "icons/weapons/maces/mace-flanged-steel.webp",
        "name": "Mace",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "action",
                "value": 1
              },
              "ammunition": "",
              "attack": {
                "ability": "",
                "bonus": "",
                "critical": {
                  "threshold": null
                },
                "flat": false,
                "type": {
                  "classification": "weapon",
                  "value": "melee"
                }
              },
              "attackMode": "oneHanded",
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": []
              },
              "damage": {
                "critical": {
                  "bonus": ""
                },
                "includeBase": true,
                "parts": []
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "inst",
                "value": ""
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "otherActivityUuid": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "ft",
                "value": "5"
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "",
                  "special": "",
                  "type": ""
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "",
                  "type": "",
                  "units": "",
                  "width": ""
                }
              },
              "type": "attack",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "ammunition": {},
          "armor": {
            "value": 10
          },
          "attuned": false,
          "attunement": "",
          "container": null,
          "cover": null,
          "crewed": false,
          "damage": {
            "base": {
              "bonus": "",
              "custom": {
                "enabled": false,
                "formula": ""
              },
              "denomination": 6,
              "number": 1,
              "scaling": {
                "formula": "",
                "mode": "",
                "number": null
              },
              "types": [
                "bludgeoning"
              ]
            },
            "versatile": {
              "bonus": "",
              "custom": {
                "enabled": false,
                "formula": ""
              },
              "denomination": null,
              "number": null,
              "scaling": {
                "formula": "",
                "mode": "",
                "number": null
              },
              "types": []
            }
          },
          "description": {
            "chat": "",
            "value": "<p>A heavy metal head mounted to the end of a sturdy haft meant to deliver powerful, crushing blows capable of shattering armor and bone alike.</p>"
          },
          "equipped": true,
          "hp": {
            "conditions": "",
            "dt": null,
            "max": 0,
            "value": 0
          },
          "identified": true,
          "identifier": "mace",
          "magicalBonus": null,
          "price": {
            "denomination": "gp",
            "value": 5
          },
          "proficient": null,
          "properties": [],
          "quantity": 1,
          "range": {
            "long": null,
            "reach": null,
            "units": "ft",
            "value": null
          },
          "rarity": "",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "baseItem": "mace",
            "value": "simpleM"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 4
          }
        },
        "type": "weapon"
      },
      {
        "effects": [],
        "img": "icons/consumables/potions/bottle-bulb-corked-labeled-blue.webp",
        "name": "test-potion of storm giant strength",
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "action",
                "value": 1
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": [
                  {
                    "scaling": {
                      "formula": "",
                      "mode": ""
                    },
                    "target": "",
                    "type": "itemUses",
                    "value": "1"
                  }
                ]
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "hour",
                "value": "1"
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "none",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "touch"
              },
              "roll": {
                "formula": "",
                "name": "",
                "prompt": false,
                "visible": false
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "special": "",
                  "type": "creature"
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "",
                  "type": "",
                  "units": "",
                  "width": ""
                }
              },
              "type": "utility",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "attuned": false,
          "attunement": "",
          "container": null,
          "damage": {
            "base": {
              "custom": {
                "enabled": false
              },
              "denomination": null,
              "number": null,
              "scaling": {
                "number": 1
              },
              "types": []
            },
            "replace": false
          },
          "description": {
            "chat": "",
            "value": "<p><em>This potion's transparent liquid has floating in it a sliver of fingernail from a giant of the appropriate type.</em></p>\n<p>When you drink this potion, your Strength score changes to 29 for 1 hour.  The potion has no effect on you if your Strength is equal to or greater than that score.</p>\n<p> </p>"
          },
          "equipped": false,
          "identified": true,
          "identifier": "potion-of-storm-giant-strength",
          "magicalBonus": null,
          "price": {
            "denomination": "gp",
            "value": 2000
          },
          "properties": [
            "mgc"
          ],
          "quantity": 1,
          "rarity": "legendary",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "potion"
          },
          "unidentified": {
            "description": ""
          },
          "uses": {
            "autoDestroy": true,
            "max": "1",
            "recovery": [],
            "spent": 0
          },
          "weight": {
            "units": "lb",
            "value": 0.1
          }
        },
        "type": "consumable",
        "folder": null,
        "sort": 0,
        "ownership": {
          "EXAMPLEID0000027": 3,
          "default": 0
        },
        "flags": {},
        "_stats": {
          "compendiumSource": null,
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": 1735690673000,
          "modifiedTime": 1735690626000,
          "lastModifiedBy": "EXAMPLEID0000027"
        },
        "_id": "EXAMPLEID0000056"
      }
    ],
    "features": [
      {
        "_id": "EXAMPLEID0000057",
        "_stats": {
          "compendiumSource": null,
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": null,
        "img": "icons/sundries/documents/document-torn-diagram-tan.webp",
        "name": "Priest",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "advancement": [],
          "description": {
            "chat": "",
            "value": "<ul><li><strong>Skill Proficiencies:</strong> Insight, Religion</li><li><strong>Languages:</strong> Two of your choice</li><li><strong>Equipment:</strong> A holy symbol, 5 sticks of incense, prayer book, vestments, a set of common clothes, and a pouch containing 15 gp.</li></ul>"
          },
          "identifier": "priest",
          "source": {
            "book": "",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "startingEquipment": []
        },
        "type": "background"
      },
      {
        "_id": "EXAMPLEID0000058",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.races.Item.EXAMPLEID0000061",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {
          "dnd5e": {
            "advancementOrigin": "EXAMPLEID0000059.EXAMPLEID0000060",
            "riders": {
              "activity": [],
              "effect": []
            },
            "sourceId": "Compendium.dnd5e.races.Item.EXAMPLEID0000061"
          }
        },
        "folder": "EXAMPLEID0000062",
        "img": "icons/magic/water/projectile-icecicle.webp",
        "name": "Breath Weapon - White",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {
            "EXAMPLEID0000004": {
              "_id": "EXAMPLEID0000004",
              "activation": {
                "condition": "",
                "override": false,
                "type": "action",
                "value": 1
              },
              "consumption": {
                "scaling": {
                  "allowed": false,
                  "max": ""
                },
                "spellSlot": true,
                "targets": [
                  {
                    "scaling": {
                      "formula": "",
                      "mode": ""
                    },
                    "target": "",
                    "type": "itemUses",
                    "value": "1"
                  }
                ]
              },
              "damage": {
                "critical": {
                  "allow": false
                },
                "onSave": "half",
                "parts": [
                  {
                    "bonus": "",
                    "custom": {
                      "enabled": true,
                      "formula": "@scale.dragonborn.breath-weapon"
                    },
                    "denomination": null,
                    "number": null,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": null
                    },
                    "types": [
                      "cold"
                    ]
                  }
                ]
              },
              "description": {
                "chatFlavor": ""
              },
              "duration": {
                "concentration": false,
                "override": false,
                "special": "",
                "units": "inst",
                "value": ""
              },
              "effectConditionText": "",
              "effects": [],
              "ignoreTraits": {
                "ida": false,
                "idi": false,
                "idr": false,
                "idv": false
              },
              "isOverTimeFlag": false,
              "macroData": {
                "command": "",
                "name": ""
              },
              "midiProperties": {
                "autoTargetAction": "default",
                "autoTargetType": "any",
                "automationOnly": false,
                "chooseEffects": false,
                "confirmTargets": "default",
                "displayActivityName": false,
                "forceDialog": false,
                "identifier": "",
                "ignoreFullCover": false,
                "ignoreTraits": [],
                "otherActivityCompatible": true,
                "rollMode": "default",
                "toggleEffect": false,
                "triggeredActivityConditionText": "",
                "triggeredActivityId": "none",
                "triggeredActivityRollAs": "self",
                "triggeredActivityTargets": "targets"
              },
              "otherActivityId": "",
              "overTimeProperties": {
                "postRemoveConditionText": "",
                "preRemoveConditionText": "",
                "saveRemoves": true
              },
              "range": {
                "override": false,
                "special": "",
                "units": "self"
              },
              "save": {
                "ability": [
                  "con"
                ],
                "dc": {
                  "calculation": "con",
                  "formula": ""
                }
              },
              "sort": 0,
              "target": {
                "affects": {
                  "choice": false,
                  "count": "",
                  "special": "",
                  "type": ""
                },
                "override": false,
                "prompt": true,
                "template": {
                  "contiguous": false,
                  "count": "",
                  "height": "",
                  "size": "15",
                  "type": "cone",
                  "units": "ft",
                  "width": ""
                }
              },
              "type": "save",
              "useConditionReason": "",
              "useConditionText": "",
              "uses": {
                "recovery": [],
                "spent": 0
              }
            }
          },
          "advancement": [],
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>You can use your action to exhale destructive energy. Your draconic ancestry determines the size, shape, and damage type of the exhalation.</p><p>When you use your breath weapon, each creature in the area of the exhalation must make a Constitution saving throw, the type of which is determined by your draconic ancestry. The DC for this saving throw equals 8 + your Constitution modifier + your proficiency bonus. A creature takes 2d6 cold damage on a failed save, and half as much damage on a successful one. The damage increases to 3d6 at 6th level, 4d6 at 11th level, and 5d6 at 16th level.</p><p>After you use your breath weapon, you can't use it again until you complete a short or long rest.</p>"
          },
          "enchant": {},
          "identifier": "breath-weapon-white",
          "prerequisites": {
            "level": null,
            "repeatable": false
          },
          "properties": [],
          "requirements": "White Dragonborn",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "race"
          },
          "uses": {
            "max": "1",
            "recovery": [
              {
                "period": "sr",
                "type": "recoverAll"
              }
            ],
            "spent": 0
          }
        },
        "type": "feat"
      },
      {
        "_id": "EXAMPLEID0000063",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.classes.Item.EXAMPLEID0000164",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000064",
        "img": "icons/magic/life/ankh-gold-blue.webp",
        "name": "Cleric",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "advancement": [
            {
              "_id": "EXAMPLEID0000065",
              "configuration": {},
              "icon": "systems/dnd5e/icons/svg/hit-points.svg",
              "title": "Hit Points",
              "type": "HitPoints",
              "value": {
                "1": "max"
              }
            },
            {
              "_id": "EXAMPLEID0000066",
              "configuration": {
                "allowReplacements": false,
                "choices": [],
                "grants": [
                  "armor:lgt",
                  "armor:med",
                  "armor:shl"
                ],
                "mode": "default"
              },
              "level": 1,
              "title": "",
              "type": "Trait",
              "value": {
                "chosen": [
                  "armor:lgt",
                  "armor:med",
                  "armor:shl"
                ]
              }
            },
            {
              "_id": "EXAMPLEID0000067",
              "classRestriction": "primary",
              "configuration": {
                "allowReplacements": false,
                "choices": [],
                "grants": [
                  "weapon:sim"
                ],
                "mode": "default"
              },
              "level": 1,
              "title": "",
              "type": "Trait",
              "value": {
                "chosen": [
                  "weapon:sim"
                ]
              }
            },
            {
              "_id": "EXAMPLEID0000068",
              "classRestriction": "primary",
              "configuration": {
                "allowReplacements": false,
                "choices": [],
                "grants": [
                  "saves:wis",
                  "saves:cha"
                ],
                "mode": "default"
              },
              "level": 1,
              "title": "",
              "type": "Trait",
              "value": {
                "chosen": [
                  "saves:wis",
                  "saves:cha"
                ]
              }
            },
            {
              "_id": "EXAMPLEID0000069",
              "classRestriction": "primary",
              "configuration": {
                "allowReplacements": false,
                "choices": [
                  {
                    "count": 2,
                    "pool": [
                      "skills:his",
                      "skills:ins",
                      "skills:med",
                      "skills:per",
                      "skills:rel"
                    ]
                  }
                ],
                "grants": [],
                "mode": "default"
              },
              "level": 1,
              "title": "",
              "type": "Trait",
              "value": {
                "chosen": [
                  "skills:his",
                  "skills:med"
                ]
              }
            },
            {
              "_id": "EXAMPLEID0000070",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000071"
                  },
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000072"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 1,
              "title": "Features",
              "type": "ItemGrant",
              "value": {
                "added": {
                  "EXAMPLEID0000107": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000071",
                  "EXAMPLEID0000109": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000072"
                }
              }
            },
            {
              "_id": "EXAMPLEID0000073",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000074"
                  },
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000075"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 2,
              "title": "Features",
              "type": "ItemGrant",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000076",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000077"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 5,
              "title": "Features",
              "type": "ItemGrant",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000078",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000079"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 10,
              "title": "Features",
              "type": "ItemGrant",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000080",
              "configuration": {
                "distance": {
                  "units": ""
                },
                "identifier": "channel-divinity",
                "scale": {
                  "2": {
                    "value": 1
                  },
                  "6": {
                    "value": 2
                  },
                  "18": {
                    "value": 3
                  }
                },
                "type": "number"
              },
              "title": "Channel Divinity Uses",
              "type": "ScaleValue",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000081",
              "configuration": {
                "distance": {
                  "units": ""
                },
                "identifier": "destroy-undead",
                "scale": {
                  "5": {
                    "value": 0.5
                  },
                  "8": {
                    "value": 1
                  },
                  "11": {
                    "value": 2
                  },
                  "14": {
                    "value": 3
                  },
                  "17": {
                    "value": 4
                  }
                },
                "type": "cr"
              },
              "title": "Destroy Undead CR",
              "type": "ScaleValue",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000082",
              "configuration": {
                "distance": {
                  "units": ""
                },
                "identifier": "cantrips-known",
                "scale": {
                  "1": {
                    "value": 3
                  },
                  "4": {
                    "value": 4
                  },
                  "10": {
                    "value": 5
                  }
                },
                "type": "number"
              },
              "title": "Cantrips Known",
              "type": "ScaleValue",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000083",
              "configuration": {
                "cap": 2,
                "fixed": {
                  "cha": 0,
                  "con": 0,
                  "dex": 0,
                  "int": 0,
                  "str": 0,
                  "wis": 0
                },
                "locked": [],
                "points": 2
              },
              "level": 4,
              "title": "Ability Score Improvement",
              "type": "AbilityScoreImprovement",
              "value": {
                "type": "asi"
              }
            },
            {
              "_id": "EXAMPLEID0000084",
              "configuration": {
                "cap": 2,
                "fixed": {
                  "cha": 0,
                  "con": 0,
                  "dex": 0,
                  "int": 0,
                  "str": 0,
                  "wis": 0
                },
                "locked": [],
                "points": 2
              },
              "level": 8,
              "title": "Ability Score Improvement",
              "type": "AbilityScoreImprovement",
              "value": {
                "type": "asi"
              }
            },
            {
              "_id": "EXAMPLEID0000085",
              "configuration": {
                "cap": 2,
                "fixed": {
                  "cha": 0,
                  "con": 0,
                  "dex": 0,
                  "int": 0,
                  "str": 0,
                  "wis": 0
                },
                "locked": [],
                "points": 2
              },
              "level": 12,
              "title": "Ability Score Improvement",
              "type": "AbilityScoreImprovement",
              "value": {
                "type": "asi"
              }
            },
            {
              "_id": "EXAMPLEID0000086",
              "configuration": {
                "cap": 2,
                "fixed": {
                  "cha": 0,
                  "con": 0,
                  "dex": 0,
                  "int": 0,
                  "str": 0,
                  "wis": 0
                },
                "locked": [],
                "points": 2
              },
              "level": 16,
              "title": "Ability Score Improvement",
              "type": "AbilityScoreImprovement",
              "value": {
                "type": "asi"
              }
            },
            {
              "_id": "EXAMPLEID0000087",
              "configuration": {
                "cap": 2,
                "fixed": {
                  "cha": 0,
                  "con": 0,
                  "dex": 0,
                  "int": 0,
                  "str": 0,
                  "wis": 0
                },
                "locked": [],
                "points": 2
              },
              "level": 19,
              "title": "",
              "type": "AbilityScoreImprovement",
              "value": {
                "type": "asi"
              }
            },
            {
              "_id": "EXAMPLEID0000088",
              "configuration": {},
              "level": 1,
              "title": "Divine Domain",
              "type": "Subclass",
              "value": {
                "document": null,
                "uuid": null
              }
            }
          ],
          "description": {
            "chat": "",
            "value": "<p>As a cleric, you gain the following class features.</p><h3>Hit Points</h3><p><strong>Hit Dice:</strong> 1d8 per cleric level<br /><strong>Hit Points at 1st Level:</strong> 8 + your Constitution modifier<br /><strong>Hit Points at Higher Levels:</strong> 1d8 (or 5) + your Constitution modifier per cleric level after 1st</p><h3>Proficiencies</h3><p><strong>Armor:</strong> Light armor, medium armor, shields<br /><strong>Weapons:</strong> Simple weapons<br /><strong>Tools:</strong> None<br /><strong>Saving Throws:</strong> Wisdom, Charisma<br /><strong>Skills:</strong> Choose two from History, Insight, Medicine, Persuasion, and Religion</p><h1>Cleric Advancement</h1><table><thead><tr><td>Level</td><td>Proficiency Bonus</td><td>Features</td></tr></thead><tbody><tr><td>1st</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000071]{Spellcasting} , @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000072]{Divine Domain}</td></tr><tr><td>2nd</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000074]{Channel Divinity (1/rest)}, Divine Domain feature</td></tr><tr><td>3rd</td><td>+2</td><td>2nd Level Spell Slot</td></tr><tr><td>4th</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000165]{Ability Score Improvement}</td></tr><tr><td>5th</td><td>+3</td><td>3rd Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000077]{Destroy Undead (CR 1/2)}</td></tr><tr><td>6th</td><td>+3</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000074]{Channel Divinity (2/rest)}, Divine Domain feature</td></tr><tr><td>7th</td><td>+3</td><td>4th Level Spell Slot</td></tr><tr><td>8th</td><td>+3</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000165]{ASI}, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000077]{Destroy Undead (CR 1)}, Divine Domain feature</td></tr><tr><td>9th</td><td>+4</td><td>5th Level Spell Slot</td></tr><tr><td>10th</td><td>+4</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000079]{Divine Intervention}</td></tr><tr><td>11th</td><td>+4</td><td>6th Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000077]{Destroy Undead (CR 2)}</td></tr><tr><td>12th</td><td>+4</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000165]{Ability Score Improvement}</td></tr><tr><td>13th</td><td>+5</td><td>7th Level Spell Slot</td></tr><tr><td>14th</td><td>+5</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000077]{Destroy Undead (CR 3)}</td></tr><tr><td>15th</td><td>+5</td><td>8th Level Spell Slot</td></tr><tr><td>16th</td><td>+5</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000165]{Ability Score Improvement}</td></tr><tr><td>17th</td><td>+6</td><td>9th Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000077]{Destroy Undead (CR 4)}, Divine Domain feature</td></tr><tr><td>18th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000074]{Channel Divinity (3/rest)}</td></tr><tr><td>19th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000165]{Ability Score Improvement}</td></tr><tr><td>20th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000079]{Divine Intervention (Automatic Success)}</td></tr></tbody></table><h1>Divine Domains</h1><p>@UUID[Compendium.dnd5e.subclasses.Item.EXAMPLEID0000166]{Life Domain}</p>"
          },
          "hd": {
            "additional": "",
            "denomination": "d8",
            "spent": 0
          },
          "identifier": "cleric",
          "levels": 1,
          "primaryAbility": {
            "all": true,
            "value": []
          },
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "spellcasting": {
            "ability": "wis",
            "preparation": {
              "formula": "@abilities.wis.mod + @classes.cleric.levels"
            },
            "progression": "full"
          },
          "startingEquipment": [
            {
              "_id": "EXAMPLEID0000089",
              "group": "",
              "requiresProficiency": false,
              "sort": 100000,
              "type": "OR"
            },
            {
              "_id": "EXAMPLEID0000090",
              "count": null,
              "group": "EXAMPLEID0000089",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000163",
              "requiresProficiency": false,
              "sort": 600000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000091",
              "count": null,
              "group": "EXAMPLEID0000089",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000167",
              "requiresProficiency": true,
              "sort": 700000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000092",
              "group": "",
              "requiresProficiency": false,
              "sort": 200000,
              "type": "OR"
            },
            {
              "_id": "EXAMPLEID0000093",
              "count": null,
              "group": "EXAMPLEID0000092",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000158",
              "requiresProficiency": false,
              "sort": 800000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000094",
              "count": null,
              "group": "EXAMPLEID0000092",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000168",
              "requiresProficiency": false,
              "sort": 900000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000095",
              "count": null,
              "group": "EXAMPLEID0000092",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000169",
              "requiresProficiency": true,
              "sort": 1000000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000096",
              "group": "",
              "requiresProficiency": false,
              "sort": 300000,
              "type": "OR"
            },
            {
              "_id": "EXAMPLEID0000097",
              "group": "EXAMPLEID0000096",
              "requiresProficiency": false,
              "sort": 1100000,
              "type": "AND"
            },
            {
              "_id": "EXAMPLEID0000098",
              "count": null,
              "group": "EXAMPLEID0000097",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000159",
              "requiresProficiency": false,
              "sort": 1200000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000099",
              "count": 20,
              "group": "EXAMPLEID0000097",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000156",
              "requiresProficiency": false,
              "sort": 1300000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000100",
              "count": null,
              "group": "EXAMPLEID0000096",
              "key": "sim",
              "requiresProficiency": false,
              "sort": 1400000,
              "type": "weapon"
            },
            {
              "_id": "EXAMPLEID0000101",
              "group": "",
              "requiresProficiency": false,
              "sort": 400000,
              "type": "OR"
            },
            {
              "_id": "EXAMPLEID0000102",
              "count": null,
              "group": "EXAMPLEID0000101",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000170",
              "requiresProficiency": false,
              "sort": 1500000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000103",
              "count": null,
              "group": "EXAMPLEID0000101",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000032",
              "requiresProficiency": false,
              "sort": 1600000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000104",
              "group": "",
              "requiresProficiency": false,
              "sort": 500000,
              "type": "AND"
            },
            {
              "_id": "EXAMPLEID0000105",
              "count": null,
              "group": "EXAMPLEID0000104",
              "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000162",
              "requiresProficiency": false,
              "sort": 1700000,
              "type": "linked"
            },
            {
              "_id": "EXAMPLEID0000106",
              "count": null,
              "group": "EXAMPLEID0000104",
              "key": "holy",
              "requiresProficiency": false,
              "sort": 1800000,
              "type": "focus"
            }
          ],
          "wealth": "5d4 * 10"
        },
        "type": "class"
      },
      {
        "_id": "EXAMPLEID0000107",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000171",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {
          "dnd5e": {
            "advancementOrigin": "EXAMPLEID0000063.EXAMPLEID0000070",
            "riders": {
              "activity": [],
              "effect": []
            },
            "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000071"
          }
        },
        "folder": "EXAMPLEID0000108",
        "img": "icons/magic/life/ankh-gold-blue.webp",
        "name": "Spellcasting",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {},
          "advancement": [],
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>As a conduit for divine power, you can cast cleric spells.</p>\n<h5>Cantrips</h5>\n<p>At 1st level, you know three cantrips of your choice from the cleric spell list. You learn additional cleric cantrips of your choice at higher levels, as shown in the Cantrips Known column of the Cleric table.</p>\n<h5>Preparing and Casting Spells</h5>\n<p>The Cleric table shows how many spell slots you have to cast your spells of 1st level and higher. To cast one of these spells, you must expend a slot of the spell's level or higher. You regain all expended spell slots when you finish a long rest.</p>\n<p>You prepare the list of cleric spells that are available for you to cast, choosing from the cleric spell list. When you do so, choose a number of cleric spells equal to your Wisdom modifier + your cleric level (minimum of one spell). The spells must be of a level for which you have spell slots.</p>\n<p>For example, if you are a 3rd-level cleric, you have four 1st-level and two 2nd-level spell slots. With a Wisdom of 16, your list of prepared spells can include six spells of 1st or 2nd level, in any combination. If you prepare the 1st-level spell cure wounds, you can cast it using a 1st-level or 2nd-level slot. Casting the spell doesn't remove it from your list of prepared spells.</p>\n<p>You can change your list of prepared spells when you finish a long rest. Preparing a new list of cleric spells requires time spent in prayer and meditation: at least 1 minute per spell level for each spell on your list.</p>\n<h5>Spellcasting Ability</h5>\n<p>Wisdom is your spellcasting ability for your cleric spells. The power of your spells comes from your devotion to your deity. You use your Wisdom whenever a cleric spell refers to your spellcasting ability. In addition, you use your Wisdom modifier when setting the saving throw DC for a cleric spell you cast and when making an attack roll with one.</p>\n<p><strong>Spell save DC</strong>= 8 + your proficiency bonus + your Wisdom modifier</p>\n<p><strong>Spell attack modifier</strong> = your proficiency bonus + your Wisdom modifier</p>\n<h5>Ritual Casting</h5>\n<p>You can cast a cleric spell as a ritual if that spell has the ritual tag and you have the spell prepared.</p>\n<h5>Spellcasting Focus</h5>\n<p>You can use a holy symbol (see @UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000172.JournalEntryPage.EXAMPLEID0000173]{Adventuring Gear}) as a spellcasting focus for your cleric spells.</p>"
          },
          "enchant": {},
          "identifier": "spellcasting",
          "prerequisites": {
            "level": null,
            "repeatable": false
          },
          "properties": [],
          "requirements": "Cleric 1",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "class"
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "feat"
      },
      {
        "_id": "EXAMPLEID0000109",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000072",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {
          "dnd5e": {
            "advancementOrigin": "EXAMPLEID0000063.EXAMPLEID0000070",
            "riders": {
              "activity": [],
              "effect": []
            },
            "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000072"
          }
        },
        "folder": "EXAMPLEID0000108",
        "img": "icons/magic/nature/tree-spirit-blue.webp",
        "name": "Divine Domain",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {},
          "advancement": [],
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>Choose one domain related to your deity, such as Life. Your choice grants you domain spells and other features when you choose it at 1st level. It also grants you additional ways to use Channel Divinity when you gain that feature at 2nd level, and additional benefits at 6th, 8th, and 17th levels.</p>\n<h5>Domain Spells</h5>\n<p>Each domain has a list of spells—its domain spells—that you gain at the cleric levels noted in the domain description. Once you gain a domain spell, you always have it prepared, and it doesn't count against the number of spells you can prepare each day.</p>\n<p>If you have a domain spell that doesn't appear on the cleric spell list, the spell is nonetheless a cleric spell for you.</p>"
          },
          "enchant": {},
          "identifier": "divine-domain",
          "prerequisites": {
            "level": null,
            "repeatable": false
          },
          "properties": [],
          "requirements": "Cleric 1",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "class"
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "feat"
      },
      {
        "_id": "EXAMPLEID0000110",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.subclasses.Item.EXAMPLEID0000166",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {},
        "folder": "EXAMPLEID0000064",
        "img": "icons/magic/life/cross-yellow-green.webp",
        "name": "Life Domain",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "advancement": [
            {
              "_id": "EXAMPLEID0000111",
              "configuration": {
                "allowReplacements": false,
                "choices": [],
                "grants": [
                  "armor:hvy"
                ],
                "mode": "default"
              },
              "level": 1,
              "title": "",
              "type": "Trait",
              "value": {
                "chosen": [
                  "armor:hvy"
                ]
              }
            },
            {
              "_id": "EXAMPLEID0000112",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000113"
                  },
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000114"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 1,
              "title": "Features",
              "type": "ItemGrant",
              "value": {
                "added": {
                  "EXAMPLEID0000124": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000113",
                  "EXAMPLEID0000126": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000114"
                }
              }
            },
            {
              "_id": "EXAMPLEID0000115",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000116"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 2,
              "title": "Features",
              "type": "ItemGrant",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000117",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000118"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 6,
              "title": "Features",
              "type": "ItemGrant",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000119",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000120"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 8,
              "title": "Features",
              "type": "ItemGrant",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000121",
              "configuration": {
                "items": [
                  {
                    "optional": false,
                    "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000122"
                  }
                ],
                "optional": false,
                "spell": {
                  "ability": [],
                  "preparation": "",
                  "uses": {
                    "max": "",
                    "per": "",
                    "requireSlot": false
                  }
                }
              },
              "level": 17,
              "title": "Features",
              "type": "ItemGrant",
              "value": {}
            },
            {
              "_id": "EXAMPLEID0000123",
              "configuration": {
                "distance": {
                  "units": ""
                },
                "identifier": "divine-strike",
                "scale": {
                  "8": {
                    "faces": 8,
                    "modifiers": [],
                    "number": 1
                  },
                  "14": {
                    "faces": 8,
                    "modifiers": [],
                    "number": 2
                  }
                },
                "type": "dice"
              },
              "title": "Divine Strike Damage",
              "type": "ScaleValue",
              "value": {}
            }
          ],
          "classIdentifier": "cleric",
          "description": {
            "chat": "",
            "value": "<p>The Life domain focuses on the vibrant positive energy—one of the fundamental forces of the universe—that sustains all life. The gods of life promote vitality and health through healing the sick and wounded, caring for those in need, and driving away the forces of death and undeath. Almost any non-­evil deity can claim influence over this domain, particularly agricultural deities (such as Chauntea, Arawai, and Demeter), sun gods (such as Lathander, Pelor, and Re-­Horakhty), gods of healing or endurance (such as Ilmater, Mishakal, Apollo, and Diancecht), and gods of home and community (such as Hestia, Hathor, and Boldrei).</p><table><caption>Life Domain Spells</caption><thead><tr><td>Cleric Level</td><td>Spells</td></tr></thead><tbody><tr><td>1st</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000129]{Bless}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000145]{Cure Wounds}</td></tr><tr><td>3rd</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000174]{Lesser Restoration}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000175]{Spiritual Weapon}</td></tr><tr><td>5th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000176]{Beacon of Hope}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000177]{Revivify}</td></tr><tr><td>7th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000178]{Death Ward}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000179]{Guardian of Faith}</td></tr><tr><td>9th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000180]{Mass Cure Wounds}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000181]{Raise Dead}</td></tr></tbody></table>"
          },
          "identifier": "life-domain",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "spellcasting": {
            "ability": "",
            "preparation": {
              "formula": ""
            },
            "progression": "none"
          }
        },
        "type": "subclass"
      },
      {
        "_id": "EXAMPLEID0000124",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000113",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {
          "dnd5e": {
            "advancementOrigin": "EXAMPLEID0000110.EXAMPLEID0000112",
            "riders": {
              "activity": [],
              "effect": []
            },
            "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000113"
          }
        },
        "folder": "EXAMPLEID0000125",
        "img": "icons/equipment/chest/breastplate-layered-steel.webp",
        "name": "Bonus Proficiency",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {},
          "advancement": [],
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>When you choose this domain at 1st level, you gain proficiency with heavy armor.</p>"
          },
          "enchant": {},
          "identifier": "bonus-proficiency",
          "prerequisites": {
            "level": null,
            "repeatable": false
          },
          "properties": [],
          "requirements": "Life Domain 1",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "class"
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "feat"
      },
      {
        "_id": "EXAMPLEID0000126",
        "_stats": {
          "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000114",
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": null,
          "modifiedTime": null,
          "lastModifiedBy": null
        },
        "effects": [],
        "flags": {
          "dnd5e": {
            "advancementOrigin": "EXAMPLEID0000110.EXAMPLEID0000112",
            "riders": {
              "activity": [],
              "effect": []
            },
            "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000114"
          }
        },
        "folder": "EXAMPLEID0000125",
        "img": "icons/magic/light/hand-sparks-smoke-teal.webp",
        "name": "Disciple of Life",
        "ownership": {
          "default": 0
        },
        "sort": 0,
        "system": {
          "activities": {},
          "advancement": [],
          "cover": null,
          "crewed": false,
          "description": {
            "chat": "",
            "value": "<p>Starting at 1st level, your healing spells are more effective.</p><p>Whenever you use a spell of 1st level or higher to restore hit points to a creature, the creature regains additional hit points equal to 2 + the spell's level.</p>"
          },
          "enchant": {},
          "identifier": "disciple-of-life",
          "prerequisites": {
            "level": null,
            "repeatable": false
          },
          "properties": [],
          "requirements": "Life Domain 1",
          "source": {
            "book": "SRD 5.1",
            "custom": "",
            "license": "CC-BY-4.0",
            "page": "",
            "revision": 1,
            "rules": "2014"
          },
          "type": {
            "subtype": "",
            "value": "class"
          },
          "uses": {
            "max": "",
            "recovery": [],
            "spent": 0
          }
        },
        "type": "feat"
      }
    ]
  }
}
```

</VersionedExample>


---

## POST /dnd5e/modify-item-charges

Modify the charges for a specific item owned by an actor

Increases or decreases the charges of an item in the inventory of an actor. Use it for a consumable item such as a potion, a scroll, or a charged magic item.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| amount | number | ✓ | body, query | The amount to modify charges by (positive or negative) |
| clientId | string |  | query | Client ID for the Foundry world |
| itemUuid | string |  | body, query | The UUID of the specific item (optional if itemName provided) |
| itemName | string |  | body, query | The name of the item if UUID not provided (optional if itemUuid provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the charge modification operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/modify-item-charges"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"amount","type":"number","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"itemUuid","type":"string","required":false,"source":"body"},{"name":"itemName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/modify-item-charges';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "itemName": "Waterskin",
      "amount": -1
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/modify-item-charges?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","itemName":"Waterskin","amount":-1}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/modify-item-charges'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "itemName": "Waterskin",
      "amount": -1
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
  const path = '/dnd5e/modify-item-charges';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "itemName": "Waterskin",
        "amount": -1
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
  🔤/dnd5e/modify-item-charges🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","itemName":"Waterskin","amount":-1}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/modify-item-charges🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/modify-item-charges">

**Status:** 200

```json
{
  "type": "modify-item-charges-result",
  "requestId": "modify-item-charges_1735689600000_1-0a1b2c3d",
  "data": {
    "itemUuid": "Actor.EXAMPLEID0000001.Item.EXAMPLEID0000002",
    "oldCharges": 4,
    "newCharges": 3
  }
}
```

</VersionedExample>


---

## POST /dnd5e/short-rest

Take a short rest for an actor

Starts the D&D 5e short rest workflow. The workflow covers hit dice recovery, class feature resets, and HP recovery.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| actorUuid | string |  | body, query | UUID of the actor (optional if selected is true) |
| selected | boolean |  | query, body | Whether to get the selected entity |
| autoHD | boolean |  | body, query | Automatically spend hit dice during short rest |
| autoHDThreshold | number |  | body, query | HP threshold below which to auto-spend hit dice (0-1 as fraction of max HP) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the short rest operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/short-rest"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"body"},{"name":"selected","type":"boolean","required":false,"source":"query"},{"name":"autoHD","type":"boolean","required":false,"source":"body"},{"name":"autoHDThreshold","type":"number","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/short-rest';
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
      "actorUuid": "Actor.EXAMPLEID0000001"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/short-rest?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/short-rest'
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
      "actorUuid": "Actor.EXAMPLEID0000001"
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
  const path = '/dnd5e/short-rest';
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
        "actorUuid": "Actor.EXAMPLEID0000001"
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
  🔤/dnd5e/short-rest🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/short-rest🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/short-rest">

**Status:** 200

```json
{
  "type": "short-rest-result",
  "requestId": "short-rest_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "result": {
      "type": "short",
      "deltas": {
        "hitPoints": 0,
        "hitDice": 0
      },
      "updateData": {
        "system.spells.pact.value": 0,
        "_id": "EXAMPLEID0000001"
      },
      "updateItems": [
        {
          "_id": "EXAMPLEID0000002",
          "system": {
            "uses": {
              "spent": 0
            }
          }
        }
      ],
      "newDay": false,
      "rolls": [],
      "clone": {
        "effects": [
          {
            "name": "Dead",
            "img": "systems/dnd5e/icons/svg/statuses/dead.svg",
            "_id": "EXAMPLEID0000003",
            "statuses": [
              "dead"
            ],
            "type": "base",
            "system": {},
            "changes": [],
            "disabled": false,
            "duration": {
              "startTime": 1735689607,
              "seconds": null,
              "combat": null,
              "rounds": null,
              "turns": null,
              "startRound": null,
              "startTurn": null
            },
            "description": "",
            "origin": null,
            "tint": "#ffffff",
            "transfer": false,
            "sort": 0,
            "flags": {
              "core": {
                "overlay": true
              },
              "dae": {
                "specialDuration": []
              }
            },
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735689653000,
              "modifiedTime": 1735689606000,
              "lastModifiedBy": "EXAMPLEID0000004"
            }
          },
          {
            "_id": "EXAMPLEID0000005",
            "name": "Bloodied",
            "img": "systems/dnd5e/icons/svg/statuses/bloodied.svg",
            "statuses": [
              "bloodied"
            ],
            "type": "base",
            "system": {},
            "changes": [],
            "disabled": false,
            "duration": {
              "startTime": 1735689667,
              "seconds": null,
              "combat": null,
              "rounds": null,
              "turns": null,
              "startRound": null,
              "startTurn": null
            },
            "description": "",
            "origin": null,
            "tint": "#ffffff",
            "transfer": false,
            "sort": 0,
            "flags": {
              "dae": {
                "specialDuration": []
              }
            },
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735689713000,
              "modifiedTime": 1735689666000,
              "lastModifiedBy": "EXAMPLEID0000004"
            }
          }
        ],
        "img": "systems/dnd5e/tokens/heroes/ClericDragonborn.webp",
        "items": [
          {
            "_id": "EXAMPLEID0000006",
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": null,
            "img": "icons/commodities/treasure/broach-jewel-gold-blue.webp",
            "name": "Holy Symbol",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>This talisman serves as a spellcasting focus, helping the practitioner to channel arcane, primal, or divine energies.</p><p><strong>Spellcasting Focus. </strong>An arcane focus is a special item designed to channel the power of arcane spells. A sorcerer, warlock, or wizard can use such an item as a spellcasting focus, using it in place of any material component which does not list a cost.</p>"
              },
              "identified": true,
              "identifier": "holy-symbol",
              "price": {
                "denomination": "gp",
                "value": 20
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 3
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000007",
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": null,
            "img": "icons/sundries/documents/document-torn-diagram-tan.webp",
            "name": "Priest",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "advancement": [],
              "description": {
                "chat": "",
                "value": "<ul><li><strong>Skill Proficiencies:</strong> Insight, Religion</li><li><strong>Languages:</strong> Two of your choice</li><li><strong>Equipment:</strong> A holy symbol, 5 sticks of incense, prayer book, vestments, a set of common clothes, and a pouch containing 15 gp.</li></ul>"
              },
              "identifier": "priest",
              "source": {
                "book": "",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "startingEquipment": []
            },
            "type": "background"
          },
          {
            "_id": "EXAMPLEID0000008",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.races.Item.EXAMPLEID0000150",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000009",
            "img": "icons/creatures/eyes/lizard-single-slit-green.webp",
            "name": "Dragonborn",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "advancement": [
                {
                  "_id": "EXAMPLEID0000010",
                  "configuration": {
                    "allowDrops": false,
                    "choices": {
                      "0": {
                        "count": 1,
                        "replacement": false
                      }
                    },
                    "pool": [
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000011"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000012"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000013"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000014"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000015"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000016"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000017"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000018"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000019"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000020"
                      }
                    ],
                    "restriction": {
                      "level": "",
                      "subtype": "",
                      "type": "race"
                    },
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    },
                    "type": "feat"
                  },
                  "hint": "You have draconic ancestry. Choose one type of dragon from the list. Your breath weapon and damage resistance are determined by the dragon type.",
                  "title": "Draconic Ancestry",
                  "type": "ItemChoice",
                  "value": {
                    "added": {
                      "0": {
                        "EXAMPLEID0000002": "Compendium.dnd5e.races.Item.EXAMPLEID0000020"
                      }
                    },
                    "replaced": {}
                  }
                },
                {
                  "_id": "EXAMPLEID0000021",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 1,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 2,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 0
                  },
                  "level": 0,
                  "title": "",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "assignments": {
                      "cha": 1,
                      "str": 2
                    },
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000022",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "breath-weapon",
                    "scale": {
                      "0": {
                        "faces": 6,
                        "modifiers": [],
                        "number": 2
                      },
                      "6": {
                        "faces": 6,
                        "modifiers": [],
                        "number": 3
                      },
                      "11": {
                        "faces": 6,
                        "modifiers": [],
                        "number": 4
                      },
                      "16": {
                        "faces": 6,
                        "modifiers": [],
                        "number": 5
                      }
                    },
                    "type": "dice"
                  },
                  "title": "Breath Weapon",
                  "type": "ScaleValue",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000023",
                  "configuration": {
                    "sizes": [
                      "med"
                    ]
                  },
                  "hint": "Dragonborn are taller and heavier than humans, standing well over 6 feet tall and averaging almost 250 pounds. Your size is Medium.",
                  "level": 1,
                  "title": "",
                  "type": "Size",
                  "value": {
                    "size": "med"
                  }
                },
                {
                  "_id": "EXAMPLEID0000024",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "languages:standard:common",
                      "languages:standard:draconic"
                    ],
                    "mode": "default"
                  },
                  "level": 0,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "languages:standard:common",
                      "languages:standard:draconic"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000025",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [
                      {
                        "count": 1,
                        "pool": [
                          "dr:acid",
                          "dr:cold",
                          "dr:fire",
                          "dr:lightning",
                          "dr:poison"
                        ]
                      }
                    ],
                    "grants": [],
                    "mode": "default"
                  },
                  "hint": "You have resistance to the damage type associated with your draconic ancestry.",
                  "level": 0,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "dr:cold"
                    ]
                  }
                }
              ],
              "description": {
                "chat": "",
                "value": "<p>Your draconic heritage manifests in a variety of traits you share with other dragonborn.</p><p><em><strong>Ability Score Increase.</strong></em> Your Strength score increases by 2, and your Charisma score increases by 1.</p><p><em><strong>Age.</strong></em> Young dragonborn grow quickly. They walk hours after hatching, attain the size and development of a 10-­year-­old human child by the age of 3, and reach adulthood by 15. They live to be around 80.</p><p><em><strong>Alignment.</strong></em> Dragonborn tend to extremes, making a conscious choice for one side or the other in the cosmic war between good and evil. Most dragonborn are good, but those who side with evil can be terrible villains.</p><p><em><strong>Size.</strong></em> Dragonborn are taller and heavier than humans, standing well over 6 feet tall and averaging almost 250 pounds. Your size is Medium.</p><p><em><strong>Speed.</strong></em> Your base walking speed is 30 feet.</p><table><caption>Draconic Ancestry</caption><thead><tr><td>Dragon</td><td>Damage Type</td><td>Breath Weapon</td></tr></thead><tbody><tr><td>Black</td><td>Acid</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Blue</td><td>Lightning</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Brass</td><td>Fire</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Bronze</td><td>Lightning</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Copper</td><td>Acid</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Gold</td><td>Fire</td><td>15 ft. cone (Dex. save)</td></tr><tr><td>Green</td><td>Poison</td><td>15 ft. cone (Con. save)</td></tr><tr><td>Red</td><td>Fire</td><td>15 ft. cone (Dex. save)</td></tr><tr><td>Silver</td><td>Cold</td><td>15 ft. cone (Con. save)</td></tr><tr><td>White</td><td>Cold</td><td>15 ft. cone (Con. save)</td></tr></tbody></table><p><em><strong>Draconic Ancestry.</strong></em> You have draconic ancestry. Choose one type of dragon from the Draconic Ancestry table. Your breath weapon and damage resistance are determined by the dragon type, as shown in the table.</p><p><em><strong>Breath Weapon.</strong></em> You can use your action to exhale destructive energy. Your draconic ancestry determines the size, shape, and damage type of the exhalation.</p><p>When you use your breath weapon, each creature in the area of the exhalation must make a saving throw, the type of which is determined by your draconic ancestry. The DC for this saving throw equals 8 + your Constitution modifier + your proficiency bonus. A creature takes 2d6 damage on a failed save, and half as much damage on a successful one. The damage increases to 3d6 at 6th level, 4d6 at 11th level, and 5d6 at 16th level.</p><p>After you use your breath weapon, you can't use it again until you complete a short or long rest.</p><p><em><strong>Damage Resistance.</strong></em> You have resistance to the damage type associated with your draconic ancestry.</p><p><em><strong>Languages.</strong></em> You can speak, read, and write Common and Draconic. Draconic is thought to be one of the oldest languages and is often used in the study of magic. The language sounds harsh to most other creatures and includes numerous hard consonants and sibilants.</p>"
              },
              "identifier": "dragonborn",
              "movement": {
                "burrow": null,
                "climb": null,
                "fly": null,
                "hover": false,
                "swim": null,
                "units": "ft",
                "walk": 30
              },
              "senses": {
                "blindsight": null,
                "darkvision": null,
                "special": "",
                "tremorsense": null,
                "truesight": null,
                "units": "ft"
              },
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "custom": "",
                "subtype": "Dragonborn",
                "value": "humanoid"
              }
            },
            "type": "race"
          },
          {
            "_id": "EXAMPLEID0000002",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.races.Item.EXAMPLEID0000020",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": 1735689786000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000008.EXAMPLEID0000010",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.races.Item.EXAMPLEID0000020",
                "last": {
                  "EXAMPLEID0000027": {
                    "damageType": {
                      "0": "cold"
                    }
                  }
                }
              }
            },
            "folder": "EXAMPLEID0000026",
            "img": "icons/magic/water/projectile-icecicle.webp",
            "name": "Breath Weapon - White",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": true,
                          "formula": "@scale.dragonborn.breath-weapon"
                        },
                        "denomination": null,
                        "number": null,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": null
                        },
                        "types": [
                          "cold"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "con"
                    ],
                    "dc": {
                      "calculation": "con",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "15",
                      "type": "cone",
                      "units": "ft",
                      "width": ""
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>You can use your action to exhale destructive energy. Your draconic ancestry determines the size, shape, and damage type of the exhalation.</p><p>When you use your breath weapon, each creature in the area of the exhalation must make a Constitution saving throw, the type of which is determined by your draconic ancestry. The DC for this saving throw equals 8 + your Constitution modifier + your proficiency bonus. A creature takes 2d6 cold damage on a failed save, and half as much damage on a successful one. The damage increases to 3d6 at 6th level, 4d6 at 11th level, and 5d6 at 16th level.</p><p>After you use your breath weapon, you can't use it again until you complete a short or long rest.</p>"
              },
              "enchant": {},
              "identifier": "breath-weapon-white",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "White Dragonborn",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "race"
              },
              "uses": {
                "max": "1",
                "recovery": [
                  {
                    "period": "sr",
                    "type": "recoverAll"
                  }
                ],
                "spent": 1
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000028",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classes.Item.EXAMPLEID0000151",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000029",
            "img": "icons/magic/life/ankh-gold-blue.webp",
            "name": "Cleric",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "advancement": [
                {
                  "_id": "EXAMPLEID0000030",
                  "configuration": {},
                  "icon": "systems/dnd5e/icons/svg/hit-points.svg",
                  "title": "Hit Points",
                  "type": "HitPoints",
                  "value": {
                    "1": "max"
                  }
                },
                {
                  "_id": "EXAMPLEID0000031",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "armor:lgt",
                      "armor:med",
                      "armor:shl"
                    ],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "armor:lgt",
                      "armor:med",
                      "armor:shl"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000032",
                  "classRestriction": "primary",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "weapon:sim"
                    ],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "weapon:sim"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000033",
                  "classRestriction": "primary",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "saves:wis",
                      "saves:cha"
                    ],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "saves:wis",
                      "saves:cha"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000034",
                  "classRestriction": "primary",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [
                      {
                        "count": 2,
                        "pool": [
                          "skills:his",
                          "skills:ins",
                          "skills:med",
                          "skills:per",
                          "skills:rel"
                        ]
                      }
                    ],
                    "grants": [],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "skills:his",
                      "skills:med"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000035",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000036"
                      },
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000037"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 1,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {
                    "added": {
                      "EXAMPLEID0000072": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000036",
                      "EXAMPLEID0000074": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000037"
                    }
                  }
                },
                {
                  "_id": "EXAMPLEID0000038",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000039"
                      },
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000040"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 2,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000041",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000042"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 5,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000043",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000044"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 10,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000045",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "channel-divinity",
                    "scale": {
                      "2": {
                        "value": 1
                      },
                      "6": {
                        "value": 2
                      },
                      "18": {
                        "value": 3
                      }
                    },
                    "type": "number"
                  },
                  "title": "Channel Divinity Uses",
                  "type": "ScaleValue",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000046",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "destroy-undead",
                    "scale": {
                      "5": {
                        "value": 0.5
                      },
                      "8": {
                        "value": 1
                      },
                      "11": {
                        "value": 2
                      },
                      "14": {
                        "value": 3
                      },
                      "17": {
                        "value": 4
                      }
                    },
                    "type": "cr"
                  },
                  "title": "Destroy Undead CR",
                  "type": "ScaleValue",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000047",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "cantrips-known",
                    "scale": {
                      "1": {
                        "value": 3
                      },
                      "4": {
                        "value": 4
                      },
                      "10": {
                        "value": 5
                      }
                    },
                    "type": "number"
                  },
                  "title": "Cantrips Known",
                  "type": "ScaleValue",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000048",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 4,
                  "title": "Ability Score Improvement",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000049",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 8,
                  "title": "Ability Score Improvement",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000050",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 12,
                  "title": "Ability Score Improvement",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000051",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 16,
                  "title": "Ability Score Improvement",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000052",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 19,
                  "title": "",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000053",
                  "configuration": {},
                  "level": 1,
                  "title": "Divine Domain",
                  "type": "Subclass",
                  "value": {
                    "document": null,
                    "uuid": null
                  }
                }
              ],
              "description": {
                "chat": "",
                "value": "<p>As a cleric, you gain the following class features.</p><h3>Hit Points</h3><p><strong>Hit Dice:</strong> 1d8 per cleric level<br /><strong>Hit Points at 1st Level:</strong> 8 + your Constitution modifier<br /><strong>Hit Points at Higher Levels:</strong> 1d8 (or 5) + your Constitution modifier per cleric level after 1st</p><h3>Proficiencies</h3><p><strong>Armor:</strong> Light armor, medium armor, shields<br /><strong>Weapons:</strong> Simple weapons<br /><strong>Tools:</strong> None<br /><strong>Saving Throws:</strong> Wisdom, Charisma<br /><strong>Skills:</strong> Choose two from History, Insight, Medicine, Persuasion, and Religion</p><h1>Cleric Advancement</h1><table><thead><tr><td>Level</td><td>Proficiency Bonus</td><td>Features</td></tr></thead><tbody><tr><td>1st</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000036]{Spellcasting} , @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000037]{Divine Domain}</td></tr><tr><td>2nd</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000039]{Channel Divinity (1/rest)}, Divine Domain feature</td></tr><tr><td>3rd</td><td>+2</td><td>2nd Level Spell Slot</td></tr><tr><td>4th</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{Ability Score Improvement}</td></tr><tr><td>5th</td><td>+3</td><td>3rd Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 1/2)}</td></tr><tr><td>6th</td><td>+3</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000039]{Channel Divinity (2/rest)}, Divine Domain feature</td></tr><tr><td>7th</td><td>+3</td><td>4th Level Spell Slot</td></tr><tr><td>8th</td><td>+3</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{ASI}, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 1)}, Divine Domain feature</td></tr><tr><td>9th</td><td>+4</td><td>5th Level Spell Slot</td></tr><tr><td>10th</td><td>+4</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000044]{Divine Intervention}</td></tr><tr><td>11th</td><td>+4</td><td>6th Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 2)}</td></tr><tr><td>12th</td><td>+4</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{Ability Score Improvement}</td></tr><tr><td>13th</td><td>+5</td><td>7th Level Spell Slot</td></tr><tr><td>14th</td><td>+5</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 3)}</td></tr><tr><td>15th</td><td>+5</td><td>8th Level Spell Slot</td></tr><tr><td>16th</td><td>+5</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{Ability Score Improvement}</td></tr><tr><td>17th</td><td>+6</td><td>9th Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 4)}, Divine Domain feature</td></tr><tr><td>18th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000039]{Channel Divinity (3/rest)}</td></tr><tr><td>19th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{Ability Score Improvement}</td></tr><tr><td>20th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000044]{Divine Intervention (Automatic Success)}</td></tr></tbody></table><h1>Divine Domains</h1><p>@UUID[Compendium.dnd5e.subclasses.Item.EXAMPLEID0000153]{Life Domain}</p>"
              },
              "hd": {
                "additional": "",
                "denomination": "d8",
                "spent": 0
              },
              "identifier": "cleric",
              "levels": 1,
              "primaryAbility": {
                "all": true,
                "value": []
              },
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "spellcasting": {
                "ability": "wis",
                "preparation": {
                  "formula": "@abilities.wis.mod + @classes.cleric.levels"
                },
                "progression": "full"
              },
              "startingEquipment": [
                {
                  "_id": "EXAMPLEID0000054",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 100000,
                  "type": "OR"
                },
                {
                  "_id": "EXAMPLEID0000055",
                  "count": null,
                  "group": "EXAMPLEID0000054",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000154",
                  "requiresProficiency": false,
                  "sort": 600000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000056",
                  "count": null,
                  "group": "EXAMPLEID0000054",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000155",
                  "requiresProficiency": true,
                  "sort": 700000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000057",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 200000,
                  "type": "OR"
                },
                {
                  "_id": "EXAMPLEID0000058",
                  "count": null,
                  "group": "EXAMPLEID0000057",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000156",
                  "requiresProficiency": false,
                  "sort": 800000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000059",
                  "count": null,
                  "group": "EXAMPLEID0000057",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000157",
                  "requiresProficiency": false,
                  "sort": 900000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000060",
                  "count": null,
                  "group": "EXAMPLEID0000057",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000158",
                  "requiresProficiency": true,
                  "sort": 1000000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000061",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 300000,
                  "type": "OR"
                },
                {
                  "_id": "EXAMPLEID0000062",
                  "group": "EXAMPLEID0000061",
                  "requiresProficiency": false,
                  "sort": 1100000,
                  "type": "AND"
                },
                {
                  "_id": "EXAMPLEID0000063",
                  "count": null,
                  "group": "EXAMPLEID0000062",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000159",
                  "requiresProficiency": false,
                  "sort": 1200000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000064",
                  "count": 20,
                  "group": "EXAMPLEID0000062",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000160",
                  "requiresProficiency": false,
                  "sort": 1300000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000065",
                  "count": null,
                  "group": "EXAMPLEID0000061",
                  "key": "sim",
                  "requiresProficiency": false,
                  "sort": 1400000,
                  "type": "weapon"
                },
                {
                  "_id": "EXAMPLEID0000066",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 400000,
                  "type": "OR"
                },
                {
                  "_id": "EXAMPLEID0000067",
                  "count": null,
                  "group": "EXAMPLEID0000066",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000161",
                  "requiresProficiency": false,
                  "sort": 1500000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000068",
                  "count": null,
                  "group": "EXAMPLEID0000066",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000094",
                  "requiresProficiency": false,
                  "sort": 1600000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000069",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 500000,
                  "type": "AND"
                },
                {
                  "_id": "EXAMPLEID0000070",
                  "count": null,
                  "group": "EXAMPLEID0000069",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000162",
                  "requiresProficiency": false,
                  "sort": 1700000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000071",
                  "count": null,
                  "group": "EXAMPLEID0000069",
                  "key": "holy",
                  "requiresProficiency": false,
                  "sort": 1800000,
                  "type": "focus"
                }
              ],
              "wealth": "5d4 * 10"
            },
            "type": "class"
          },
          {
            "_id": "EXAMPLEID0000072",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000163",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000028.EXAMPLEID0000035",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000036"
              }
            },
            "folder": "EXAMPLEID0000073",
            "img": "icons/magic/life/ankh-gold-blue.webp",
            "name": "Spellcasting",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>As a conduit for divine power, you can cast cleric spells.</p>\n<h5>Cantrips</h5>\n<p>At 1st level, you know three cantrips of your choice from the cleric spell list. You learn additional cleric cantrips of your choice at higher levels, as shown in the Cantrips Known column of the Cleric table.</p>\n<h5>Preparing and Casting Spells</h5>\n<p>The Cleric table shows how many spell slots you have to cast your spells of 1st level and higher. To cast one of these spells, you must expend a slot of the spell's level or higher. You regain all expended spell slots when you finish a long rest.</p>\n<p>You prepare the list of cleric spells that are available for you to cast, choosing from the cleric spell list. When you do so, choose a number of cleric spells equal to your Wisdom modifier + your cleric level (minimum of one spell). The spells must be of a level for which you have spell slots.</p>\n<p>For example, if you are a 3rd-level cleric, you have four 1st-level and two 2nd-level spell slots. With a Wisdom of 16, your list of prepared spells can include six spells of 1st or 2nd level, in any combination. If you prepare the 1st-level spell cure wounds, you can cast it using a 1st-level or 2nd-level slot. Casting the spell doesn't remove it from your list of prepared spells.</p>\n<p>You can change your list of prepared spells when you finish a long rest. Preparing a new list of cleric spells requires time spent in prayer and meditation: at least 1 minute per spell level for each spell on your list.</p>\n<h5>Spellcasting Ability</h5>\n<p>Wisdom is your spellcasting ability for your cleric spells. The power of your spells comes from your devotion to your deity. You use your Wisdom whenever a cleric spell refers to your spellcasting ability. In addition, you use your Wisdom modifier when setting the saving throw DC for a cleric spell you cast and when making an attack roll with one.</p>\n<p><strong>Spell save DC</strong>= 8 + your proficiency bonus + your Wisdom modifier</p>\n<p><strong>Spell attack modifier</strong> = your proficiency bonus + your Wisdom modifier</p>\n<h5>Ritual Casting</h5>\n<p>You can cast a cleric spell as a ritual if that spell has the ritual tag and you have the spell prepared.</p>\n<h5>Spellcasting Focus</h5>\n<p>You can use a holy symbol (see @UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000164.JournalEntryPage.EXAMPLEID0000165]{Adventuring Gear}) as a spellcasting focus for your cleric spells.</p>"
              },
              "enchant": {},
              "identifier": "spellcasting",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "Cleric 1",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "class"
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000074",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000037",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000028.EXAMPLEID0000035",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000037"
              }
            },
            "folder": "EXAMPLEID0000073",
            "img": "icons/magic/nature/tree-spirit-blue.webp",
            "name": "Divine Domain",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>Choose one domain related to your deity, such as Life. Your choice grants you domain spells and other features when you choose it at 1st level. It also grants you additional ways to use Channel Divinity when you gain that feature at 2nd level, and additional benefits at 6th, 8th, and 17th levels.</p>\n<h5>Domain Spells</h5>\n<p>Each domain has a list of spells—its domain spells—that you gain at the cleric levels noted in the domain description. Once you gain a domain spell, you always have it prepared, and it doesn't count against the number of spells you can prepare each day.</p>\n<p>If you have a domain spell that doesn't appear on the cleric spell list, the spell is nonetheless a cleric spell for you.</p>"
              },
              "enchant": {},
              "identifier": "divine-domain",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "Cleric 1",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "class"
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000075",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.subclasses.Item.EXAMPLEID0000153",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000029",
            "img": "icons/magic/life/cross-yellow-green.webp",
            "name": "Life Domain",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "advancement": [
                {
                  "_id": "EXAMPLEID0000076",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "armor:hvy"
                    ],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "armor:hvy"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000077",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000078"
                      },
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000079"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 1,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {
                    "added": {
                      "EXAMPLEID0000089": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000078",
                      "EXAMPLEID0000091": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000079"
                    }
                  }
                },
                {
                  "_id": "EXAMPLEID0000080",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000081"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 2,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000082",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000083"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 6,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000084",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000085"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 8,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000086",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000087"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 17,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000088",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "divine-strike",
                    "scale": {
                      "8": {
                        "faces": 8,
                        "modifiers": [],
                        "number": 1
                      },
                      "14": {
                        "faces": 8,
                        "modifiers": [],
                        "number": 2
                      }
                    },
                    "type": "dice"
                  },
                  "title": "Divine Strike Damage",
                  "type": "ScaleValue",
                  "value": {}
                }
              ],
              "classIdentifier": "cleric",
              "description": {
                "chat": "",
                "value": "<p>The Life domain focuses on the vibrant positive energy—one of the fundamental forces of the universe—that sustains all life. The gods of life promote vitality and health through healing the sick and wounded, caring for those in need, and driving away the forces of death and undeath. Almost any non-­evil deity can claim influence over this domain, particularly agricultural deities (such as Chauntea, Arawai, and Demeter), sun gods (such as Lathander, Pelor, and Re-­Horakhty), gods of healing or endurance (such as Ilmater, Mishakal, Apollo, and Diancecht), and gods of home and community (such as Hestia, Hathor, and Boldrei).</p><table><caption>Life Domain Spells</caption><thead><tr><td>Cleric Level</td><td>Spells</td></tr></thead><tbody><tr><td>1st</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000166]{Bless}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000167]{Cure Wounds}</td></tr><tr><td>3rd</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000168]{Lesser Restoration}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000169]{Spiritual Weapon}</td></tr><tr><td>5th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000170]{Beacon of Hope}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000171]{Revivify}</td></tr><tr><td>7th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000172]{Death Ward}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000173]{Guardian of Faith}</td></tr><tr><td>9th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000174]{Mass Cure Wounds}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000175]{Raise Dead}</td></tr></tbody></table>"
              },
              "identifier": "life-domain",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "spellcasting": {
                "ability": "",
                "preparation": {
                  "formula": ""
                },
                "progression": "none"
              }
            },
            "type": "subclass"
          },
          {
            "_id": "EXAMPLEID0000089",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000078",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000075.EXAMPLEID0000077",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000078"
              }
            },
            "folder": "EXAMPLEID0000090",
            "img": "icons/equipment/chest/breastplate-layered-steel.webp",
            "name": "Bonus Proficiency",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>When you choose this domain at 1st level, you gain proficiency with heavy armor.</p>"
              },
              "enchant": {},
              "identifier": "bonus-proficiency",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "Life Domain 1",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "class"
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000091",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000079",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000075.EXAMPLEID0000077",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000079"
              }
            },
            "folder": "EXAMPLEID0000090",
            "img": "icons/magic/light/hand-sparks-smoke-teal.webp",
            "name": "Disciple of Life",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>Starting at 1st level, your healing spells are more effective.</p><p>Whenever you use a spell of 1st level or higher to restore hit points to a creature, the creature regains additional hit points equal to 2 + the spell's level.</p>"
              },
              "enchant": {},
              "identifier": "disciple-of-life",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "Life Domain 1",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "class"
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000092",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000176",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000093",
            "img": "icons/sundries/lights/torch-black.webp",
            "name": "Tinderbox",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": "EXAMPLEID0000094",
              "description": {
                "chat": "",
                "value": "<p>This small container holds flint, fire steel, and tinder (usually dry cloth soaked in light oil) used to kindle a fire. Using it to light a torch - or anything else with abundant, exposed fuel - takes an action. Lighting any other fire takes 1 minute.</p>\n<p> </p>"
              },
              "identified": true,
              "identifier": "tinderbox",
              "price": {
                "denomination": "sp",
                "value": 5
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000095",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000177",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": 1735690266000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000093",
            "img": "icons/sundries/survival/wetskin-leather-purple.webp",
            "name": "Waterskin",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "touch"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": "EXAMPLEID0000096",
              "damage": {
                "base": {
                  "custom": {
                    "enabled": false
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "number": 1
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>A leather hide sewn into an enclosed skin which can contain up to 4 pints of liquid. It weighs 5 pounds when full; a pint of water is approximately 1 pound.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "waterskin",
              "magicalBonus": null,
              "price": {
                "denomination": "sp",
                "value": 2
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "food"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": false,
                "max": "4",
                "recovery": [],
                "spent": 1
              },
              "weight": {
                "units": "lb",
                "value": 5
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000097",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000178",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000093",
            "img": "icons/sundries/lights/torch-black.webp",
            "name": "Torch",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "str",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "weapon",
                      "value": "melee"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": true,
                          "formula": "1"
                        },
                        "denomination": null,
                        "number": null,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": null
                        },
                        "types": [
                          "fire"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "hour",
                    "value": "1"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "40",
                      "type": "radius",
                      "units": "ft",
                      "width": ""
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": "EXAMPLEID0000094",
              "damage": {
                "base": {
                  "bonus": "",
                  "custom": {
                    "enabled": true,
                    "formula": "1"
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": [
                    "fire"
                  ]
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>A torch burns for 1 hour, providing bright light in a 20-foot radius and dim light for an additional 20 feet. If you make a melee attack with a burning torch and hit, it deals 1 fire damage.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "torch",
              "magicalBonus": null,
              "price": {
                "denomination": "cp",
                "value": 1
              },
              "properties": [],
              "quantity": 10,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "trinket"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": false,
                "max": "1",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000098",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000179",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000099",
            "img": "icons/consumables/grains/breadsticks-crackers-wrapped-ration-brown.webp",
            "name": "Stick of Incense",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>When blocks of incense cannot be used or a cheaper alternative is required, people often use these to perfume the air, whether for pleasurable or religious purposes.</p>"
              },
              "identified": true,
              "identifier": "stick-of-incense",
              "price": {
                "denomination": "sp",
                "value": 2
              },
              "properties": [],
              "quantity": 5,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 0
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000100",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000180",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000101",
            "img": "icons/containers/ammunition/arrows-quiver-simple-brown.webp",
            "name": "Quiver",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "attuned": false,
              "attunement": "",
              "capacity": {
                "count": null,
                "volume": {
                  "units": "cubicFoot",
                  "value": null
                },
                "weight": {
                  "units": "lb",
                  "value": 1
                }
              },
              "container": null,
              "currency": {
                "cp": 0,
                "ep": 0,
                "gp": 0,
                "pp": 0,
                "sp": 0
              },
              "description": {
                "chat": "",
                "value": "<p>A quiver can hold up to 20 arrows.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "quiver",
              "price": {
                "denomination": "gp",
                "value": 1
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "container"
          },
          {
            "_id": "EXAMPLEID0000102",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000181",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000103",
            "img": "icons/equipment/chest/shirt-collared-brown.webp",
            "name": "Common Clothes",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "armor": {
                "dex": null,
                "magicalBonus": null,
                "value": null
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>Clothes worn by most commoners.</p>"
              },
              "equipped": false,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "common-clothes",
              "price": {
                "denomination": "sp",
                "value": 5
              },
              "proficient": null,
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "speed": {
                "conditions": "",
                "value": null
              },
              "strength": null,
              "type": {
                "baseItem": "",
                "value": "clothing"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 3
              }
            },
            "type": "equipment"
          },
          {
            "_id": "EXAMPLEID0000104",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000182",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000093",
            "img": "icons/consumables/grains/bread-loaf-boule-rustic-brown.webp",
            "name": "Rations",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "touch"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "1",
                      "special": "",
                      "type": "creature"
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": "EXAMPLEID0000105",
              "damage": {
                "base": {
                  "custom": {
                    "enabled": false
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "number": 1
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>Rations consist of dry foods suitable for extended travel, including jerky, dried fruit, hardtack, and nuts.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "rations",
              "magicalBonus": null,
              "price": {
                "denomination": "sp",
                "value": 5
              },
              "properties": [],
              "quantity": 10,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "food"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": true,
                "max": "1",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 2
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000106",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000183",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000101",
            "img": "icons/containers/bags/pouch-rounded-leather-gold-tan.webp",
            "name": "Pouch",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "attuned": false,
              "attunement": "",
              "capacity": {
                "count": null,
                "volume": {
                  "units": "cubicFoot",
                  "value": null
                },
                "weight": {
                  "units": "lb",
                  "value": 6
                }
              },
              "container": null,
              "currency": {
                "cp": 0,
                "ep": 0,
                "gp": 0,
                "pp": 0,
                "sp": 0
              },
              "description": {
                "chat": "",
                "value": "<p>A cloth or leather pouch can hold up to 20 sling bullets or 50 blowgun needles, among other things. A compartmentalized pouch for holding spell components is called a component pouch. A pouch can hold up to ⅕ cubic foot or 6 pounds of gear.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "pouch",
              "price": {
                "denomination": "sp",
                "value": 5
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "container"
          },
          {
            "_id": "EXAMPLEID0000107",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000184",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000099",
            "img": "icons/sundries/survival/bedroll-grey.webp",
            "name": "Bedroll",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>Roll of cloth used by traveller to sleep in.</p>"
              },
              "identified": true,
              "identifier": "bedroll",
              "price": {
                "denomination": "gp",
                "value": 1
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 7
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000108",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000185",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000101",
            "img": "icons/containers/bags/pack-leather-white-tan.webp",
            "name": "Backpack",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "attuned": false,
              "attunement": "",
              "capacity": {
                "count": null,
                "volume": {
                  "units": "cubicFoot",
                  "value": null
                },
                "weight": {
                  "units": "lb",
                  "value": 30
                }
              },
              "container": null,
              "currency": {
                "cp": 0,
                "ep": 0,
                "gp": 0,
                "pp": 0,
                "sp": 0
              },
              "description": {
                "chat": "",
                "value": "<p>A backpack can hold one cubic foot or 30 pounds of gear. You can also strap items, such as a bedroll or a coil of rope, to the outside of a backpack.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "backpack",
              "price": {
                "denomination": "gp",
                "value": 2
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 5
              }
            },
            "type": "container"
          },
          {
            "_id": "EXAMPLEID0000109",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000186",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "riders": {
                  "activity": [],
                  "effect": []
                }
              }
            },
            "folder": "EXAMPLEID0000110",
            "img": "icons/sundries/survival/rope-wrapped-brown.webp",
            "name": "Hempen Rope (50 ft.)",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "check": {
                    "ability": "str",
                    "associated": [],
                    "dc": {
                      "calculation": "",
                      "formula": "17"
                    }
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {},
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "damage": {
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "name": "Burst",
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "check",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "max": "",
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "damage": {
                "base": {
                  "custom": {
                    "enabled": false
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "number": 1
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>Rope, whether made of hemp or silk, has 2 hit points and can be burst with a DC 17 Strength check.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "hempen-rope-50-ft",
              "magicalBonus": null,
              "price": {
                "denomination": "gp",
                "value": 1
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "trinket"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": false,
                "max": "1",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 10
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000111",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000160",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": 1735690866000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000112",
            "img": "icons/weapons/ammunition/arrow-broadhead-white.webp",
            "name": "Crossbow Bolt",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "attuned": false,
              "attunement": "",
              "container": null,
              "damage": {
                "base": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": 0,
                  "number": null,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>This ammunition is used for all varieties of crossbow and is typically a short metal shaft with a narrow piercing tip.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "crossbow-bolt",
              "magicalBonus": null,
              "price": {
                "denomination": "cp",
                "value": 2
              },
              "properties": [],
              "quantity": 19,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "crossbowBolt",
                "value": "ammo"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": false,
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 0.075
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000113",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000187",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000099",
            "img": "icons/tools/cooking/fork-steel-tan.webp",
            "name": "Mess Kit",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>This tin box contains a cup and simple cutlery. The box clamps together, and one side can be used as a cooking pan and the other as a plate or shallow bowl.</p>"
              },
              "identified": true,
              "identifier": "mess-kit",
              "price": {
                "denomination": "sp",
                "value": 2
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000114",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000156",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000115",
            "img": "icons/equipment/chest/breastplate-banded-steel.webp",
            "name": "Scale Mail",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "armor": {
                "dex": 2,
                "magicalBonus": null,
                "value": 14
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>This armor consists of a coat and leggings (and perhaps a separate skirt) of leather covered with overlapping pieces of metal, much like the scales of a fish. The suit includes gauntlets.</p>"
              },
              "equipped": true,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "scale-mail",
              "price": {
                "denomination": "gp",
                "value": 50
              },
              "proficient": null,
              "properties": [
                "stealthDisadvantage"
              ],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "speed": {
                "conditions": "",
                "value": null
              },
              "strength": null,
              "type": {
                "baseItem": "scalemail",
                "value": "medium"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 45
              }
            },
            "type": "equipment"
          },
          {
            "_id": "EXAMPLEID0000116",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000159",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": 1735691046000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "last": {
                  "EXAMPLEID0000027": {
                    "ammunition": "EXAMPLEID0000111",
                    "attackMode": "twoHanded",
                    "damageType": {
                      "0": "piercing"
                    }
                  }
                }
              }
            },
            "folder": "EXAMPLEID0000117",
            "img": "icons/weapons/crossbows/crossbow-simple-brown.webp",
            "name": "Light Crossbow",
            "ownership": {
              "default": 0
            },
            "sort": 300000,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "weapon",
                      "value": "ranged"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "ft",
                    "value": "80"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "ammunition": {
                "type": "crossbowBolt"
              },
              "armor": {
                "value": 10
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "damage": {
                "base": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": 8,
                  "number": 1,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": [
                    "piercing"
                  ]
                },
                "versatile": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": []
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A small crossbow with a wooden haft and a tense cord which is capable of firing a single bolt which can puncture even heavy armor at close range.</p>"
              },
              "equipped": true,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "light-crossbow",
              "magicalBonus": null,
              "mastery": "",
              "price": {
                "denomination": "gp",
                "value": 25
              },
              "proficient": null,
              "properties": [
                "amm",
                "lod",
                "two"
              ],
              "quantity": 1,
              "range": {
                "long": 320,
                "reach": null,
                "units": "ft",
                "value": 80
              },
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "baseItem": "lightcrossbow",
                "value": "simpleR"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 5
              }
            },
            "type": "weapon"
          },
          {
            "_id": "EXAMPLEID0000118",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000188",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000103",
            "img": "icons/equipment/back/mantle-collared-black.webp",
            "name": "Vestments",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "armor": {
                "dex": null,
                "magicalBonus": null,
                "value": null
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>Simple or ostentacious wear, often used by priests and other religious figures for use in rituals and ceremonies.</p>"
              },
              "equipped": false,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "vestments",
              "price": {
                "denomination": "gp",
                "value": 1
              },
              "proficient": null,
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "speed": {
                "conditions": "",
                "value": null
              },
              "strength": null,
              "type": {
                "baseItem": "",
                "value": "clothing"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 4
              }
            },
            "type": "equipment"
          },
          {
            "_id": "EXAMPLEID0000119",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000189",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000099",
            "img": "icons/sundries/books/book-purple-cross.webp",
            "name": "Prayer Book",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>A book containing prayers and incantations dedicated to a specific power for the faithful to follow.</p>"
              },
              "identified": true,
              "identifier": "prayer-book",
              "price": {
                "denomination": "gp",
                "value": 25
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 5
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000120",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000162",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000115",
            "img": "icons/equipment/shield/round-wooden-boss-steel-brown.webp",
            "name": "Shield",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "armor": {
                "dex": null,
                "magicalBonus": null,
                "value": 2
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>A shield is made from wood or metal and is carried in one hand. Wielding a shield increases your Armor Class by 2. You can benefit from only one shield at a time.</p>"
              },
              "equipped": true,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "shield",
              "price": {
                "denomination": "gp",
                "value": 10
              },
              "proficient": null,
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "speed": {
                "conditions": "",
                "value": null
              },
              "strength": null,
              "type": {
                "baseItem": "shield",
                "value": "shield"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 6
              }
            },
            "type": "equipment"
          },
          {
            "_id": "EXAMPLEID0000121",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000190",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/air/air-burst-spiral-teal-green.webp",
            "name": "Detect Poison and Disease",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>For the duration, you can sense the presence and location of poisons, poisonous creatures, and diseases within 30 feet of you. You also identify the kind of poison, poisonous creature, or disease in each case.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "detect-poison-and-disease",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A yew leaf"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "self"
              },
              "school": "div",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "30",
                  "type": "radius",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000123",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000191",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/fire/projectile-fireball-smoke-large-blue.webp",
            "name": "Guiding Bolt",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "spell",
                      "value": "ranged"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": false,
                          "formula": ""
                        },
                        "denomination": 6,
                        "number": 4,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": 1
                        },
                        "types": [
                          "radiant"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A flash of light streaks toward a creature of your choice within range. Make a ranged spell attack against the target. On a hit, the target takes 4d6 radiant damage, and the next attack roll made against this target before the end of your next turn has advantage, thanks to the mystical dim light glittering on the target until then.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the damage increases by 1d6 for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "round",
                "value": "1"
              },
              "identifier": "guiding-bolt",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": true
              },
              "properties": [
                "vocal",
                "somatic"
              ],
              "range": {
                "units": "ft",
                "value": "120"
              },
              "school": "evo",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000124",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000166",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [
              {
                "_id": "EXAMPLEID0000125",
                "_stats": {
                  "compendiumSource": null,
                  "duplicateSource": null,
                  "coreVersion": "12.343",
                  "systemId": "dnd5e",
                  "systemVersion": "4.4.4",
                  "createdTime": null,
                  "modifiedTime": null,
                  "lastModifiedBy": null
                },
                "changes": [
                  {
                    "key": "system.bonuses.abilities.save",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  },
                  {
                    "key": "system.bonuses.mwak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  },
                  {
                    "key": "system.bonuses.msak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  },
                  {
                    "key": "system.bonuses.rsak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  },
                  {
                    "key": "system.bonuses.rwak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  }
                ],
                "description": "",
                "disabled": true,
                "duration": {
                  "combat": null,
                  "rounds": 10,
                  "seconds": 60,
                  "startRound": null,
                  "startTime": null,
                  "startTurn": null,
                  "turns": null
                },
                "flags": {},
                "img": "icons/magic/control/buff-flight-wings-blue.webp",
                "name": "Bless",
                "origin": "Item.EXAMPLEID0000192",
                "sort": 0,
                "statuses": [],
                "system": {},
                "tint": "#ffffff",
                "transfer": false,
                "type": "base"
              }
            ],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/control/buff-flight-wings-blue.webp",
            "name": "Bless",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "ability": "",
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [
                    {
                      "_id": "EXAMPLEID0000125"
                    }
                  ],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "1d4",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You bless up to three creatures of your choice within range. Whenever a target makes an attack roll or a saving throw before the spell ends, the target can roll 1d4 and add the number rolled to the attack roll or saving throw.</p>\n<p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, you can target one additional creature for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "bless",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A sprinkling of holy water"
              },
              "preparation": {
                "mode": "always",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "special": "",
                "units": "ft",
                "value": "30"
              },
              "school": "enc",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "3",
                  "special": "",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "type": "",
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000126",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000193",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [
              {
                "_id": "EXAMPLEID0000127",
                "_stats": {
                  "compendiumSource": null,
                  "duplicateSource": null,
                  "coreVersion": "12.343",
                  "systemId": "dnd5e",
                  "systemVersion": "4.4.4",
                  "createdTime": null,
                  "modifiedTime": null,
                  "lastModifiedBy": null
                },
                "changes": [
                  {
                    "key": "system.bonuses.abilities.save",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  },
                  {
                    "key": "system.bonuses.mwak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  },
                  {
                    "key": "system.bonuses.msak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  },
                  {
                    "key": "system.bonuses.rsak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  },
                  {
                    "key": "system.bonuses.rwak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  }
                ],
                "description": "<p>Whenever the target makes an attack roll or a saving throw before the spell ends, the target must roll a d4 and subtract the number rolled from the attack roll or saving throw.</p>",
                "disabled": true,
                "duration": {
                  "combat": null,
                  "rounds": 10,
                  "seconds": 60,
                  "startRound": null,
                  "startTime": null,
                  "startTurn": null,
                  "turns": null
                },
                "flags": {},
                "img": "icons/magic/unholy/strike-beam-blood-red-purple.webp",
                "name": "Bane",
                "origin": "Item.EXAMPLEID0000194",
                "sort": 0,
                "statuses": [],
                "system": {},
                "tint": "#ffffff",
                "transfer": false,
                "type": "base"
              }
            ],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/unholy/strike-beam-blood-red-purple.webp",
            "name": "Bane",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [
                    {
                      "_id": "EXAMPLEID0000127",
                      "onSave": false
                    }
                  ],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "cha"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>Up to three creatures of your choice that you can see within range must make Charisma saving throws. Whenever a target that fails this saving throw makes an attack roll or a saving throw before the spell ends, the target must roll a d4 and subtract the number rolled from the attack roll or saving throw.</p>\n<p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, you can target one additional creature for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "bane",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A drop of blood"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "ft",
                "value": "30"
              },
              "school": "enc",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "3",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000128",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000195",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/light/explosion-star-small-teal.webp",
            "name": "Purify Food and Drink",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>All nonmagical food and drink within a 5-foot-radius sphere centered on a point of your choice within range is purified and rendered free of poison and disease.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "purify-food-and-drink",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "ritual"
              ],
              "range": {
                "units": "ft",
                "value": "10"
              },
              "school": "trs",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "5",
                  "type": "sphere",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000129",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000196",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000130",
            "img": "icons/magic/fire/explosion-fireball-small-purple-orange.webp",
            "name": "Thaumaturgy",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You create one of the following magical effects within range:</p>\n<ul>\n<li>Your voice booms up to three times as loud as normal for 1 minute.</li>\n<li>You cause flames to flicker, brighten, dim, or change color for 1 minute.</li>\n<li>You cause harmless tremors in the ground for 1 minute.</li>\n<li>You create a sound that originates from a point of your choice within range.</li>\n<li>You cause an unlocked door or window to fly open or slam shut.</li>\n<li>You alter the appearance of your eyes for 1 minute.</li>\n</ul>\n<p>If you cast this spell multiple times, you can have up to three of its 1-minute effects active at a time, and you can dismiss such an effect as an action.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "thaumaturgy",
              "level": 0,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal"
              ],
              "range": {
                "units": "ft",
                "value": "30"
              },
              "school": "trs",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000131",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000197",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/air/air-burst-spiral-blue-gray.webp",
            "name": "Detect Evil and Good",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>For the duration, you know if there is an aberration, celestial, elemental, fey, fiend, or undead within 30 feet of you, as well as where the creature is located. Similarly, you know if there is a place or object within 30 feet of you that has been magically consecrated or desecrated.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "detect-evil-and-good",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "concentration"
              ],
              "range": {
                "units": "self"
              },
              "school": "div",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "30",
                  "type": "radius",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000132",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000198",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000130",
            "img": "icons/magic/control/buff-flight-wings-blue.webp",
            "name": "Guidance",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "1d4",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You touch one willing creature. Once before the spell ends, the target can roll a d4 and add the number rolled to one ability check of its choice. It can roll the die before or after making the ability check. The spell then ends.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "guidance",
              "level": 0,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "concentration"
              ],
              "range": {
                "units": "touch"
              },
              "school": "div",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000133",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000199",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/air/wind-swirl-purple-blue.webp",
            "name": "Create or Destroy Water",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You either create or destroy water.</p><p><strong>Create Water.</strong> You create up to 10 gallons of clean water within range in an open container. Alternatively, the water falls as rain in a 30-foot cube within range.</p><p><strong>Destroy Water.</strong> You destroy up to 10 gallons of water in an open container within range. Alternatively, you destroy fog in a 30-foot cube within range.</p><p><strong>Higher Levels. </strong>When you cast this spell using a spell slot of 2nd level or higher, you create or destroy 10 additional gallons of water, or the size of the cube increases by 5 feet, for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "create-or-destroy-water",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A drop of water if creating water or a few grains of sand if destroying it."
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material"
              ],
              "range": {
                "units": "ft",
                "value": "30"
              },
              "school": "trs",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "30",
                  "type": "cube",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000134",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000200",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/fire/explosion-fireball-small-purple.webp",
            "name": "Command",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "wis"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You speak a one-word command to a creature you can see within range. The target must succeed on a Wisdom saving throw or follow the command on its next turn. The spell has no effect if the target is undead, if it doesn't understand your language, or if your command is directly harmful to it.</p><p>Some typical commands and their effects follow. You might issue a command other than one described here. If you do so, the DM determines how the target behaves. If the target can't follow your command, the spell ends.</p><p><strong>Approach.</strong> The target moves toward you by the shortest and most direct route, ending its turn if it moves within 5 feet of you.</p><p><strong>Drop.</strong> The target drops whatever it is holding and then ends its turn.</p><p><strong>Flee.</strong> The target spends its turn moving away from you by the fastest available means.</p><p><strong>Grovel.</strong> The target falls prone and then ends its turn.</p><p><strong>Halt.</strong> The target doesn't move and takes no actions. A flying creature stays aloft, provided that it is able to do so. If it must move to stay aloft, it flies the minimum distance needed to remain in the air.</p><p><strong>Higher Levels. </strong>When you cast this spell using a spell slot of 2nd level or higher, you can affect one additional creature for each slot level above 1st. The creatures must be within 30 feet of each other when you target them.</p>"
              },
              "duration": {
                "units": "round",
                "value": "1"
              },
              "identifier": "command",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal"
              ],
              "range": {
                "units": "ft",
                "value": "60"
              },
              "school": "enc",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000135",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000201",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/light/explosion-star-blue.webp",
            "name": "Detect Magic",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>For the duration, you sense the presence of magic within 30 feet of you. If you sense magic in this way, you can use your action to see a faint aura around any visible creature or object in the area that bears magic, and you learn its school of magic, if any.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "detect-magic",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": true
              },
              "properties": [
                "vocal",
                "somatic",
                "ritual",
                "concentration"
              ],
              "range": {
                "units": "self"
              },
              "school": "div",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "30",
                  "type": "radius",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000136",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000202",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
            "name": "Sanctuary",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "bonus",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "wis"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You ward a creature within range against attack. Until the spell ends, any creature who targets the warded creature with an attack or a harmful spell must first make a Wisdom saving throw. On a failed save, the creature must choose a new target or lose the attack or spell. This spell doesn't protect the warded creature from area effects, such as the explosion of a Fireball.</p><p>If the warded creature makes an attack or casts a spell that affects an enemy creature, this spell ends.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "sanctuary",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A small silver mirror"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material"
              ],
              "range": {
                "units": "ft",
                "value": "30"
              },
              "school": "abj",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000137",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000203",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [
              {
                "_id": "EXAMPLEID0000138",
                "_stats": {
                  "compendiumSource": null,
                  "duplicateSource": null,
                  "coreVersion": "12.343",
                  "systemId": "dnd5e",
                  "systemVersion": "4.4.4",
                  "createdTime": null,
                  "modifiedTime": null,
                  "lastModifiedBy": null
                },
                "changes": [
                  {
                    "key": "system.attributes.ac.bonus",
                    "mode": 2,
                    "priority": null,
                    "value": "2"
                  }
                ],
                "description": "<p>The target gains it a +2 bonus to AC for the duration.</p>",
                "disabled": true,
                "duration": {
                  "combat": null,
                  "rounds": null,
                  "seconds": 600,
                  "startRound": null,
                  "startTime": null,
                  "startTurn": null,
                  "turns": null
                },
                "flags": {},
                "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
                "name": "Shield of Faith",
                "origin": "Compendium.dnd5e.spells.Item.EXAMPLEID0000203",
                "sort": 0,
                "statuses": [],
                "system": {},
                "tint": "#ffffff",
                "transfer": false,
                "type": "base"
              }
            ],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
            "name": "Shield of Faith",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "bonus",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [
                    {
                      "_id": "EXAMPLEID0000138"
                    }
                  ],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A shimmering field appears and surrounds a creature of your choice within range, granting it a +2 bonus to AC for the duration.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "shield-of-faith",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A small parchment with a bit of holy text written on it."
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "ft",
                "value": "60"
              },
              "school": "abj",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000139",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000204",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/unholy/strike-beam-blood-red-teal.webp",
            "name": "Inflict Wounds",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "spell",
                      "value": "melee"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": false,
                          "formula": ""
                        },
                        "denomination": 10,
                        "number": 3,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": 1
                        },
                        "types": [
                          "necrotic"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>Make a melee spell Attack against a creature you can reach. On a hit, the target takes 3d10 necrotic damage.</p><p><strong>At Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the damage increases by 1d10 for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "inflict-wounds",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic"
              ],
              "range": {
                "units": "touch"
              },
              "school": "nec",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000140",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000205",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000130",
            "img": "icons/magic/light/beam-rays-orange.webp",
            "name": "Sacred Flame",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "none",
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": false,
                          "formula": ""
                        },
                        "denomination": 8,
                        "number": 1,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": 1
                        },
                        "types": [
                          "radiant"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "dex"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>Flame-like radiance descends on a creature that you can see within range. The target must succeed on a Dexterity saving throw or take 1d8 radiant damage. The target gains no benefit from cover for this saving throw.</p><p>The spell's damage increases by 1d8 when you reach 5th level (2d8), 11th level (3d8), and 17th level (4d8).</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "sacred-flame",
              "level": 0,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic"
              ],
              "range": {
                "units": "ft",
                "value": "60"
              },
              "school": "evo",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000141",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000206",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/life/heart-cross-green.webp",
            "name": "Healing Word",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "ability": "",
              "activation": {
                "condition": "",
                "type": "bonus",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "healing": {
                    "bonus": "@mod",
                    "custom": {
                      "enabled": false,
                      "formula": ""
                    },
                    "denomination": 4,
                    "number": 1,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": 1
                    },
                    "types": [
                      "healing"
                    ]
                  },
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "heal",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A creature of your choice that you can see within range regains hit points equal to 1d4 + your spellcasting ability modifier. This spell has no effect on undead or constructs.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the healing increases by 1d4 for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "healing-word",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "always",
                "prepared": false
              },
              "properties": [
                "vocal"
              ],
              "range": {
                "special": "",
                "units": "ft",
                "value": "60"
              },
              "school": "evo",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "special": "",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "type": "",
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000142",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000167",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/life/heart-cross-green.webp",
            "name": "Cure Wounds",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "healing": {
                    "bonus": "@mod",
                    "custom": {
                      "enabled": false,
                      "formula": ""
                    },
                    "denomination": 8,
                    "number": 1,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": 1
                    },
                    "types": [
                      "healing"
                    ]
                  },
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "heal",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A creature you touch regains a number of hit points equal to 1d8 + your spellcasting ability modifier. This spell has no effect on undead or constructs.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the healing increases by 1d8 for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "cure-wounds",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": true
              },
              "properties": [
                "vocal",
                "somatic"
              ],
              "range": {
                "units": "touch"
              },
              "school": "evo",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000143",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000207",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
            "name": "Protection from Evil and Good",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>Until the spell ends, one willing creature you touch is protected against certain types of creatures: aberrations, celestials, elementals, fey, fiends, and undead.</p><p>The protection grants several benefits. Creatures of those types have disadvantage on attack rolls against the target. The target also can't be charmed, frightened, or possessed by them. If the target is already charmed, frightened, or possessed by such a creature, the target has advantage on any new saving throw against the relevant effect.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "protection-from-evil-and-good",
              "level": 1,
              "materials": {
                "consumed": true,
                "cost": 0,
                "supply": 0,
                "value": "Holy water or powdered silver and iron, which the spell consumes"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "touch"
              },
              "school": "abj",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000144",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000154",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000117",
            "img": "icons/weapons/maces/mace-flanged-steel.webp",
            "name": "Mace",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "weapon",
                      "value": "melee"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "ft",
                    "value": "5"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "ammunition": {},
              "armor": {
                "value": 10
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "damage": {
                "base": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": 6,
                  "number": 1,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": [
                    "bludgeoning"
                  ]
                },
                "versatile": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": []
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A heavy metal head mounted to the end of a sturdy haft meant to deliver powerful, crushing blows capable of shattering armor and bone alike.</p>"
              },
              "equipped": true,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "mace",
              "magicalBonus": null,
              "price": {
                "denomination": "gp",
                "value": 5
              },
              "proficient": null,
              "properties": [],
              "quantity": 1,
              "range": {
                "long": null,
                "reach": null,
                "units": "ft",
                "value": null
              },
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "baseItem": "mace",
                "value": "simpleM"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 4
              }
            },
            "type": "weapon"
          },
          {
            "effects": [
              {
                "_id": "EXAMPLEID0000145",
                "_stats": {
                  "compendiumSource": null,
                  "duplicateSource": null,
                  "coreVersion": "12.343",
                  "systemId": "dnd5e",
                  "systemVersion": "4.4.4",
                  "createdTime": null,
                  "modifiedTime": null,
                  "lastModifiedBy": null
                },
                "changes": [],
                "description": "",
                "disabled": true,
                "duration": {
                  "combat": null,
                  "rounds": null,
                  "seconds": 3600,
                  "startRound": null,
                  "startTime": null,
                  "startTurn": null,
                  "turns": null
                },
                "flags": {},
                "img": "icons/magic/control/energy-stream-link-large-teal.webp",
                "name": "Polymorph",
                "origin": "Compendium.dnd5e.spells.Item.EXAMPLEID0000208",
                "sort": 0,
                "statuses": [
                  "transformed"
                ],
                "system": {},
                "tint": "#ffffff",
                "transfer": false,
                "type": "base"
              }
            ],
            "img": "icons/magic/control/energy-stream-link-large-teal.webp",
            "name": "test-polymorph",
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [
                    {
                      "_id": "EXAMPLEID0000145",
                      "onSave": false
                    }
                  ],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "wis"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>This spell transforms a creature that you can see within range into a new form. An unwilling creature must make a Wisdom saving throw to avoid the effect. The spell has no effect on a Shapechanger or a creature with 0 Hit Points.</p><p>The transformation lasts for the Duration, or until the target drops to 0 Hit Points or dies. The new form can be any beast whose Challenge rating is equal to or less than the target's (or the target's level, if it doesn't have a challenge rating). The target's game statistics, including mental Ability Scores, are replaced by the Statistics of the chosen beast. It retains its Alignment and personality.</p><p>The target assumes the Hit Points of its new form. When it reverts to its normal form, the creature returns to the number of hit points it had before it transformed. If it reverts as a result of dropping to 0 hit points, any excess damage carries over to its normal form. As long as the excess damage doesn't reduce the creature's normal form to 0 hit points, it isn't knocked Unconscious.</p><p>The creature is limited in the Actions it can perform by the Nature of its new form, and it can't speak, cast Spells, or take any other action that requires hands or speech.</p><p>The target's gear melds into the new form. The creature can't activate, use, wield, or otherwise benefit from any of its Equipment.</p>"
              },
              "duration": {
                "units": "hour",
                "value": "1"
              },
              "identifier": "polymorph",
              "level": 4,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A caterpillar cocoon"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "ft",
                "value": "60"
              },
              "school": "trs",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "sourceClass": "cleric"
            },
            "type": "spell",
            "folder": null,
            "sort": 0,
            "ownership": {
              "EXAMPLEID0000004": 3,
              "default": 0
            },
            "flags": {},
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735692473000,
              "modifiedTime": 1735692426000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "_id": "EXAMPLEID0000146"
          },
          {
            "effects": [],
            "img": "icons/consumables/potions/bottle-bulb-corked-labeled-blue.webp",
            "name": "test-potion of storm giant strength",
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "hour",
                    "value": "1"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "touch"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "1",
                      "special": "",
                      "type": "creature"
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "damage": {
                "base": {
                  "custom": {
                    "enabled": false
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "number": 1
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p><em>This potion's transparent liquid has floating in it a sliver of fingernail from a giant of the appropriate type.</em></p>\n<p>When you drink this potion, your Strength score changes to 29 for 1 hour.  The potion has no effect on you if your Strength is equal to or greater than that score.</p>\n<p> </p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "potion-of-storm-giant-strength",
              "magicalBonus": null,
              "price": {
                "denomination": "gp",
                "value": 2000
              },
              "properties": [
                "mgc"
              ],
              "quantity": 1,
              "rarity": "legendary",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "potion"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": true,
                "max": "1",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 0.1
              }
            },
            "type": "consumable",
            "folder": null,
            "sort": 0,
            "ownership": {
              "EXAMPLEID0000004": 3,
              "default": 0
            },
            "flags": {},
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735692533000,
              "modifiedTime": 1735692486000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "_id": "EXAMPLEID0000147"
          },
          {
            "name": "test-check-probe",
            "system": {
              "activities": {
                "EXAMPLEID0000148": {
                  "_id": "EXAMPLEID0000148",
                  "check": {
                    "ability": "dex",
                    "associated": [],
                    "dc": {}
                  },
                  "type": "check",
                  "sort": 0,
                  "activation": {
                    "type": "action",
                    "value": null,
                    "override": false
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {},
                  "duration": {
                    "units": "inst",
                    "concentration": false,
                    "override": false
                  },
                  "effects": [],
                  "range": {
                    "units": "self",
                    "override": false
                  },
                  "target": {
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    },
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true
                  },
                  "uses": {
                    "spent": 0,
                    "recovery": []
                  },
                  "useConditionText": "",
                  "useConditionReason": "",
                  "effectConditionText": "",
                  "macroData": {
                    "name": "",
                    "command": ""
                  },
                  "ignoreTraits": {
                    "idi": false,
                    "idr": false,
                    "idv": false,
                    "ida": false
                  },
                  "midiProperties": {
                    "ignoreTraits": [],
                    "triggeredActivityId": "none",
                    "triggeredActivityConditionText": "",
                    "triggeredActivityTargets": "targets",
                    "triggeredActivityRollAs": "self",
                    "forceDialog": false,
                    "confirmTargets": "default",
                    "autoTargetType": "any",
                    "autoTargetAction": "default",
                    "automationOnly": false,
                    "otherActivityCompatible": true,
                    "identifier": "",
                    "displayActivityName": false,
                    "rollMode": "default",
                    "chooseEffects": false,
                    "toggleEffect": false,
                    "ignoreFullCover": false
                  },
                  "isOverTimeFlag": false,
                  "overTimeProperties": {
                    "saveRemoves": true,
                    "preRemoveConditionText": "",
                    "postRemoveConditionText": ""
                  },
                  "otherActivityId": "none",
                  "damage": {
                    "onSave": "half",
                    "parts": []
                  }
                }
              },
              "uses": {
                "spent": 0,
                "recovery": []
              },
              "description": {
                "value": "",
                "chat": ""
              },
              "identifier": "test-check-probe",
              "source": {
                "revision": 1,
                "rules": "2024"
              },
              "advancement": [],
              "cover": null,
              "crewed": false,
              "enchant": {},
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "",
              "type": {
                "value": "",
                "subtype": ""
              }
            },
            "type": "feat",
            "folder": null,
            "img": "systems/dnd5e/icons/svg/items/feature.svg",
            "effects": [],
            "sort": 0,
            "ownership": {
              "EXAMPLEID0000004": 3,
              "default": 0
            },
            "flags": {},
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735692593000,
              "modifiedTime": 1735692546000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "_id": "EXAMPLEID0000149"
          }
        ],
        "name": "Updated Test Actor",
        "prototypeToken": {
          "actorLink": true,
          "alpha": 1,
          "appendNumber": false,
          "bar1": {
            "attribute": "attributes.hp"
          },
          "bar2": {
            "attribute": "attributes.ac.value"
          },
          "detectionModes": [],
          "displayBars": 40,
          "displayName": 30,
          "disposition": 1,
          "flags": {},
          "height": 1,
          "hexagonalShape": 0,
          "light": {
            "alpha": 1,
            "angle": 360,
            "animation": {
              "intensity": 5,
              "reverse": false,
              "speed": 5,
              "type": null
            },
            "attenuation": 0.5,
            "bright": 0,
            "color": null,
            "coloration": 1,
            "contrast": 0,
            "darkness": {
              "max": 1,
              "min": 0
            },
            "dim": 0,
            "luminosity": 0.5,
            "negative": false,
            "priority": 0,
            "saturation": 0,
            "shadows": 0
          },
          "lockRotation": false,
          "name": "Akra",
          "occludable": {
            "radius": 0
          },
          "prependAdjective": false,
          "randomImg": false,
          "ring": {
            "colors": {
              "background": null,
              "ring": null
            },
            "effects": 0,
            "enabled": false,
            "subject": {
              "scale": 1,
              "texture": null
            }
          },
          "rotation": 0,
          "sight": {
            "angle": 360,
            "attenuation": 0.1,
            "brightness": 0,
            "color": null,
            "contrast": 0,
            "enabled": true,
            "range": 5,
            "saturation": 0,
            "visionMode": "basic"
          },
          "texture": {
            "alphaThreshold": 0.75,
            "anchorX": 0.5,
            "anchorY": 0.5,
            "fit": "contain",
            "offsetX": 0,
            "offsetY": 0,
            "rotation": 0,
            "scaleX": 1,
            "scaleY": 1,
            "src": "systems/dnd5e/tokens/heroes/ClericDragonborn.webp",
            "tint": "#ffffff"
          },
          "width": 1
        },
        "system": {
          "abilities": {
            "cha": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 1,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 9
            },
            "con": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 0,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 13
            },
            "dex": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 0,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 10
            },
            "int": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 0,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 8
            },
            "str": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 0,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 16
            },
            "wis": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 1,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 15
            }
          },
          "attributes": {
            "ac": {
              "calc": "default",
              "flat": null,
              "formula": ""
            },
            "attunement": {
              "max": 3
            },
            "concentration": {
              "ability": "",
              "bonuses": {
                "save": ""
              },
              "limit": 1,
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              }
            },
            "death": {
              "bonuses": {
                "save": ""
              },
              "failure": 1,
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "success": 0
            },
            "exhaustion": 0,
            "hp": {
              "bonuses": {
                "level": "",
                "overall": ""
              },
              "max": 9,
              "temp": 0,
              "tempmax": null,
              "value": 0
            },
            "init": {
              "ability": "",
              "bonus": "0",
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              }
            },
            "inspiration": false,
            "loyalty": {
              "value": null
            },
            "movement": {
              "burrow": 0,
              "climb": 0,
              "fly": 0,
              "hover": false,
              "swim": 0,
              "units": "ft",
              "walk": 30
            },
            "senses": {
              "blindsight": 0,
              "darkvision": 0,
              "special": "",
              "tremorsense": 0,
              "truesight": 0,
              "units": "ft"
            },
            "spellcasting": "wis"
          },
          "bastion": {
            "description": "",
            "name": ""
          },
          "bonuses": {
            "abilities": {
              "check": "",
              "save": "",
              "skill": ""
            },
            "msak": {
              "attack": "",
              "damage": ""
            },
            "mwak": {
              "attack": "",
              "damage": ""
            },
            "rsak": {
              "attack": "",
              "damage": ""
            },
            "rwak": {
              "attack": "",
              "damage": ""
            },
            "spell": {
              "dc": ""
            }
          },
          "currency": {
            "cp": 0,
            "ep": 0,
            "gp": 15,
            "pp": 0,
            "sp": 0
          },
          "details": {
            "age": "",
            "alignment": "Lawful Good",
            "appearance": "",
            "background": "EXAMPLEID0000007",
            "biography": {
              "public": "",
              "value": "<p>A devout follower of her deity and of her society's customs, Akra feels somewhat out of place adventuring in foreign lands. But she feels bound to do everything in her power to bring peace to the region.</p><p>\n        <em>\n          Token artwork by\n          <a href=\"https://www.forgotten-adventures.net/\" target=\"_blank\" rel=\"noopener\">Forgotten Adventures</a>.\n        </em>\n      </p>"
            },
            "bond": "",
            "eyes": "",
            "faith": "",
            "flaw": "",
            "gender": "",
            "hair": "",
            "height": "",
            "ideal": "",
            "originalClass": "EXAMPLEID0000028",
            "race": "EXAMPLEID0000008",
            "skin": "",
            "trait": "",
            "weight": "",
            "xp": {
              "value": 0
            }
          },
          "favorites": [
            {
              "id": ".Item.EXAMPLEID0000002",
              "sort": 800000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000124",
              "sort": 900000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000141",
              "sort": 1000000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000142",
              "sort": 1100000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000135",
              "sort": 1200000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000123",
              "sort": 1300000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000132",
              "sort": 850000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000140",
              "sort": 875000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000129",
              "sort": 887500,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000116",
              "sort": 1450000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000111",
              "sort": 1500000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000144",
              "sort": 1400000,
              "type": "item"
            }
          ],
          "resources": {
            "primary": {
              "label": "",
              "lr": false,
              "max": null,
              "sr": false,
              "value": null
            },
            "secondary": {
              "label": "",
              "lr": false,
              "max": null,
              "sr": false,
              "value": null
            },
            "tertiary": {
              "label": "",
              "lr": false,
              "max": null,
              "sr": false,
              "value": null
            }
          },
          "skills": {
            "acr": {
              "ability": "dex",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "ani": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "arc": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "ath": {
              "ability": "str",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "dec": {
              "ability": "cha",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "his": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "ins": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "inv": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "itm": {
              "ability": "cha",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "med": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "nat": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "per": {
              "ability": "cha",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "prc": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "prf": {
              "ability": "cha",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "rel": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "slt": {
              "ability": "dex",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "ste": {
              "ability": "dex",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "sur": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            }
          },
          "spells": {
            "pact": {
              "override": null,
              "value": 0
            },
            "spell0": {
              "override": null,
              "value": 0
            },
            "spell1": {
              "override": null,
              "value": 2
            },
            "spell2": {
              "override": null,
              "value": 0
            },
            "spell3": {
              "override": null,
              "value": 0
            },
            "spell4": {
              "override": null,
              "value": 0
            },
            "spell5": {
              "override": null,
              "value": 0
            },
            "spell6": {
              "override": null,
              "value": 0
            },
            "spell7": {
              "override": null,
              "value": 0
            },
            "spell8": {
              "override": null,
              "value": 0
            },
            "spell9": {
              "override": null,
              "value": 0
            }
          },
          "tools": {},
          "traits": {
            "armorProf": {
              "custom": "",
              "value": [
                "lgt",
                "med",
                "shl",
                "hvy"
              ]
            },
            "ci": {
              "custom": "",
              "value": []
            },
            "di": {
              "bypasses": [],
              "custom": "",
              "value": []
            },
            "dm": {
              "amount": {},
              "bypasses": []
            },
            "dr": {
              "bypasses": [],
              "custom": "",
              "value": [
                "cold"
              ]
            },
            "dv": {
              "bypasses": [],
              "custom": "",
              "value": []
            },
            "languages": {
              "communication": {},
              "custom": "",
              "value": [
                "giant",
                "halfling",
                "common",
                "draconic"
              ]
            },
            "size": "med",
            "weaponProf": {
              "custom": "",
              "mastery": {
                "bonus": [],
                "value": []
              },
              "value": [
                "sim"
              ]
            }
          }
        },
        "type": "character",
        "folder": null,
        "sort": 0,
        "ownership": {
          "default": 0
        },
        "flags": {},
        "_stats": {
          "compendiumSource": null,
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": 1735689653000,
          "modifiedTime": 1735689606000,
          "lastModifiedBy": "EXAMPLEID0000004"
        },
        "_id": null
      },
      "dhd": 0,
      "dhp": 0,
      "longRest": false
    }
  }
}
```

</VersionedExample>


---

## POST /dnd5e/long-rest

Take a long rest for an actor

Starts the D&D 5e long rest workflow. The workflow covers full HP recovery, spell slot restoration, hit dice recovery, and feature resets.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| actorUuid | string |  | body, query | UUID of the actor (optional if selected is true) |
| selected | boolean |  | query, body | Whether to get the selected entity |
| newDay | boolean |  | body, query | Whether the long rest marks a new day (default: true) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the long rest operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/long-rest"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"body"},{"name":"selected","type":"boolean","required":false,"source":"query"},{"name":"newDay","type":"boolean","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/long-rest';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "newDay": true
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/long-rest?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","newDay":true}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/long-rest'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "newDay": True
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
  const path = '/dnd5e/long-rest';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "newDay": true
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
  🔤/dnd5e/long-rest🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","newDay":true}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/long-rest🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/long-rest">

**Status:** 200

```json
{
  "type": "long-rest-result",
  "requestId": "long-rest_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "result": {
      "type": "long",
      "deltas": {
        "hitPoints": 9,
        "hitDice": 0
      },
      "updateData": {
        "system.attributes.hp.value": 9,
        "system.spells.pact.value": 0,
        "system.spells.spell1.value": 2,
        "system.spells.spell2.value": 0,
        "system.spells.spell3.value": 0,
        "system.spells.spell4.value": 0,
        "system.spells.spell5.value": 0,
        "system.spells.spell6.value": 0,
        "system.spells.spell7.value": 0,
        "system.spells.spell8.value": 0,
        "system.spells.spell9.value": 0,
        "_id": "EXAMPLEID0000001"
      },
      "updateItems": [
        {
          "_id": "EXAMPLEID0000002",
          "system": {
            "uses": {
              "spent": 0
            }
          }
        }
      ],
      "newDay": true,
      "rolls": [],
      "clone": {
        "effects": [
          {
            "name": "Dead",
            "img": "systems/dnd5e/icons/svg/statuses/dead.svg",
            "_id": "EXAMPLEID0000003",
            "statuses": [
              "dead"
            ],
            "type": "base",
            "system": {},
            "changes": [],
            "disabled": false,
            "duration": {
              "startTime": 1735689607,
              "seconds": null,
              "combat": null,
              "rounds": null,
              "turns": null,
              "startRound": null,
              "startTurn": null
            },
            "description": "",
            "origin": null,
            "tint": "#ffffff",
            "transfer": false,
            "sort": 0,
            "flags": {
              "core": {
                "overlay": true
              },
              "dae": {
                "specialDuration": []
              }
            },
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735689653000,
              "modifiedTime": 1735689606000,
              "lastModifiedBy": "EXAMPLEID0000004"
            }
          },
          {
            "_id": "EXAMPLEID0000005",
            "name": "Bloodied",
            "img": "systems/dnd5e/icons/svg/statuses/bloodied.svg",
            "statuses": [
              "bloodied"
            ],
            "type": "base",
            "system": {},
            "changes": [],
            "disabled": false,
            "duration": {
              "startTime": 1735689667,
              "seconds": null,
              "combat": null,
              "rounds": null,
              "turns": null,
              "startRound": null,
              "startTurn": null
            },
            "description": "",
            "origin": null,
            "tint": "#ffffff",
            "transfer": false,
            "sort": 0,
            "flags": {
              "dae": {
                "specialDuration": []
              }
            },
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735689713000,
              "modifiedTime": 1735689666000,
              "lastModifiedBy": "EXAMPLEID0000004"
            }
          }
        ],
        "img": "systems/dnd5e/tokens/heroes/ClericDragonborn.webp",
        "items": [
          {
            "_id": "EXAMPLEID0000006",
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": null,
            "img": "icons/commodities/treasure/broach-jewel-gold-blue.webp",
            "name": "Holy Symbol",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>This talisman serves as a spellcasting focus, helping the practitioner to channel arcane, primal, or divine energies.</p><p><strong>Spellcasting Focus. </strong>An arcane focus is a special item designed to channel the power of arcane spells. A sorcerer, warlock, or wizard can use such an item as a spellcasting focus, using it in place of any material component which does not list a cost.</p>"
              },
              "identified": true,
              "identifier": "holy-symbol",
              "price": {
                "denomination": "gp",
                "value": 20
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 3
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000007",
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": null,
            "img": "icons/sundries/documents/document-torn-diagram-tan.webp",
            "name": "Priest",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "advancement": [],
              "description": {
                "chat": "",
                "value": "<ul><li><strong>Skill Proficiencies:</strong> Insight, Religion</li><li><strong>Languages:</strong> Two of your choice</li><li><strong>Equipment:</strong> A holy symbol, 5 sticks of incense, prayer book, vestments, a set of common clothes, and a pouch containing 15 gp.</li></ul>"
              },
              "identifier": "priest",
              "source": {
                "book": "",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "startingEquipment": []
            },
            "type": "background"
          },
          {
            "_id": "EXAMPLEID0000008",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.races.Item.EXAMPLEID0000150",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000009",
            "img": "icons/creatures/eyes/lizard-single-slit-green.webp",
            "name": "Dragonborn",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "advancement": [
                {
                  "_id": "EXAMPLEID0000010",
                  "configuration": {
                    "allowDrops": false,
                    "choices": {
                      "0": {
                        "count": 1,
                        "replacement": false
                      }
                    },
                    "pool": [
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000011"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000012"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000013"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000014"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000015"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000016"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000017"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000018"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000019"
                      },
                      {
                        "uuid": "Compendium.dnd5e.races.EXAMPLEID0000020"
                      }
                    ],
                    "restriction": {
                      "level": "",
                      "subtype": "",
                      "type": "race"
                    },
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    },
                    "type": "feat"
                  },
                  "hint": "You have draconic ancestry. Choose one type of dragon from the list. Your breath weapon and damage resistance are determined by the dragon type.",
                  "title": "Draconic Ancestry",
                  "type": "ItemChoice",
                  "value": {
                    "added": {
                      "0": {
                        "EXAMPLEID0000002": "Compendium.dnd5e.races.Item.EXAMPLEID0000020"
                      }
                    },
                    "replaced": {}
                  }
                },
                {
                  "_id": "EXAMPLEID0000021",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 1,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 2,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 0
                  },
                  "level": 0,
                  "title": "",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "assignments": {
                      "cha": 1,
                      "str": 2
                    },
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000022",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "breath-weapon",
                    "scale": {
                      "0": {
                        "faces": 6,
                        "modifiers": [],
                        "number": 2
                      },
                      "6": {
                        "faces": 6,
                        "modifiers": [],
                        "number": 3
                      },
                      "11": {
                        "faces": 6,
                        "modifiers": [],
                        "number": 4
                      },
                      "16": {
                        "faces": 6,
                        "modifiers": [],
                        "number": 5
                      }
                    },
                    "type": "dice"
                  },
                  "title": "Breath Weapon",
                  "type": "ScaleValue",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000023",
                  "configuration": {
                    "sizes": [
                      "med"
                    ]
                  },
                  "hint": "Dragonborn are taller and heavier than humans, standing well over 6 feet tall and averaging almost 250 pounds. Your size is Medium.",
                  "level": 1,
                  "title": "",
                  "type": "Size",
                  "value": {
                    "size": "med"
                  }
                },
                {
                  "_id": "EXAMPLEID0000024",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "languages:standard:common",
                      "languages:standard:draconic"
                    ],
                    "mode": "default"
                  },
                  "level": 0,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "languages:standard:common",
                      "languages:standard:draconic"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000025",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [
                      {
                        "count": 1,
                        "pool": [
                          "dr:acid",
                          "dr:cold",
                          "dr:fire",
                          "dr:lightning",
                          "dr:poison"
                        ]
                      }
                    ],
                    "grants": [],
                    "mode": "default"
                  },
                  "hint": "You have resistance to the damage type associated with your draconic ancestry.",
                  "level": 0,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "dr:cold"
                    ]
                  }
                }
              ],
              "description": {
                "chat": "",
                "value": "<p>Your draconic heritage manifests in a variety of traits you share with other dragonborn.</p><p><em><strong>Ability Score Increase.</strong></em> Your Strength score increases by 2, and your Charisma score increases by 1.</p><p><em><strong>Age.</strong></em> Young dragonborn grow quickly. They walk hours after hatching, attain the size and development of a 10-­year-­old human child by the age of 3, and reach adulthood by 15. They live to be around 80.</p><p><em><strong>Alignment.</strong></em> Dragonborn tend to extremes, making a conscious choice for one side or the other in the cosmic war between good and evil. Most dragonborn are good, but those who side with evil can be terrible villains.</p><p><em><strong>Size.</strong></em> Dragonborn are taller and heavier than humans, standing well over 6 feet tall and averaging almost 250 pounds. Your size is Medium.</p><p><em><strong>Speed.</strong></em> Your base walking speed is 30 feet.</p><table><caption>Draconic Ancestry</caption><thead><tr><td>Dragon</td><td>Damage Type</td><td>Breath Weapon</td></tr></thead><tbody><tr><td>Black</td><td>Acid</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Blue</td><td>Lightning</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Brass</td><td>Fire</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Bronze</td><td>Lightning</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Copper</td><td>Acid</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Gold</td><td>Fire</td><td>15 ft. cone (Dex. save)</td></tr><tr><td>Green</td><td>Poison</td><td>15 ft. cone (Con. save)</td></tr><tr><td>Red</td><td>Fire</td><td>15 ft. cone (Dex. save)</td></tr><tr><td>Silver</td><td>Cold</td><td>15 ft. cone (Con. save)</td></tr><tr><td>White</td><td>Cold</td><td>15 ft. cone (Con. save)</td></tr></tbody></table><p><em><strong>Draconic Ancestry.</strong></em> You have draconic ancestry. Choose one type of dragon from the Draconic Ancestry table. Your breath weapon and damage resistance are determined by the dragon type, as shown in the table.</p><p><em><strong>Breath Weapon.</strong></em> You can use your action to exhale destructive energy. Your draconic ancestry determines the size, shape, and damage type of the exhalation.</p><p>When you use your breath weapon, each creature in the area of the exhalation must make a saving throw, the type of which is determined by your draconic ancestry. The DC for this saving throw equals 8 + your Constitution modifier + your proficiency bonus. A creature takes 2d6 damage on a failed save, and half as much damage on a successful one. The damage increases to 3d6 at 6th level, 4d6 at 11th level, and 5d6 at 16th level.</p><p>After you use your breath weapon, you can't use it again until you complete a short or long rest.</p><p><em><strong>Damage Resistance.</strong></em> You have resistance to the damage type associated with your draconic ancestry.</p><p><em><strong>Languages.</strong></em> You can speak, read, and write Common and Draconic. Draconic is thought to be one of the oldest languages and is often used in the study of magic. The language sounds harsh to most other creatures and includes numerous hard consonants and sibilants.</p>"
              },
              "identifier": "dragonborn",
              "movement": {
                "burrow": null,
                "climb": null,
                "fly": null,
                "hover": false,
                "swim": null,
                "units": "ft",
                "walk": 30
              },
              "senses": {
                "blindsight": null,
                "darkvision": null,
                "special": "",
                "tremorsense": null,
                "truesight": null,
                "units": "ft"
              },
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "custom": "",
                "subtype": "Dragonborn",
                "value": "humanoid"
              }
            },
            "type": "race"
          },
          {
            "_id": "EXAMPLEID0000002",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.races.Item.EXAMPLEID0000020",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": 1735689786000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000008.EXAMPLEID0000010",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.races.Item.EXAMPLEID0000020",
                "last": {
                  "EXAMPLEID0000027": {
                    "damageType": {
                      "0": "cold"
                    }
                  }
                }
              }
            },
            "folder": "EXAMPLEID0000026",
            "img": "icons/magic/water/projectile-icecicle.webp",
            "name": "Breath Weapon - White",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": true,
                          "formula": "@scale.dragonborn.breath-weapon"
                        },
                        "denomination": null,
                        "number": null,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": null
                        },
                        "types": [
                          "cold"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "con"
                    ],
                    "dc": {
                      "calculation": "con",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "15",
                      "type": "cone",
                      "units": "ft",
                      "width": ""
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>You can use your action to exhale destructive energy. Your draconic ancestry determines the size, shape, and damage type of the exhalation.</p><p>When you use your breath weapon, each creature in the area of the exhalation must make a Constitution saving throw, the type of which is determined by your draconic ancestry. The DC for this saving throw equals 8 + your Constitution modifier + your proficiency bonus. A creature takes 2d6 cold damage on a failed save, and half as much damage on a successful one. The damage increases to 3d6 at 6th level, 4d6 at 11th level, and 5d6 at 16th level.</p><p>After you use your breath weapon, you can't use it again until you complete a short or long rest.</p>"
              },
              "enchant": {},
              "identifier": "breath-weapon-white",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "White Dragonborn",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "race"
              },
              "uses": {
                "max": "1",
                "recovery": [
                  {
                    "period": "sr",
                    "type": "recoverAll"
                  }
                ],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000028",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classes.Item.EXAMPLEID0000151",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000029",
            "img": "icons/magic/life/ankh-gold-blue.webp",
            "name": "Cleric",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "advancement": [
                {
                  "_id": "EXAMPLEID0000030",
                  "configuration": {},
                  "icon": "systems/dnd5e/icons/svg/hit-points.svg",
                  "title": "Hit Points",
                  "type": "HitPoints",
                  "value": {
                    "1": "max"
                  }
                },
                {
                  "_id": "EXAMPLEID0000031",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "armor:lgt",
                      "armor:med",
                      "armor:shl"
                    ],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "armor:lgt",
                      "armor:med",
                      "armor:shl"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000032",
                  "classRestriction": "primary",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "weapon:sim"
                    ],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "weapon:sim"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000033",
                  "classRestriction": "primary",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "saves:wis",
                      "saves:cha"
                    ],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "saves:wis",
                      "saves:cha"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000034",
                  "classRestriction": "primary",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [
                      {
                        "count": 2,
                        "pool": [
                          "skills:his",
                          "skills:ins",
                          "skills:med",
                          "skills:per",
                          "skills:rel"
                        ]
                      }
                    ],
                    "grants": [],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "skills:his",
                      "skills:med"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000035",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000036"
                      },
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000037"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 1,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {
                    "added": {
                      "EXAMPLEID0000072": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000036",
                      "EXAMPLEID0000074": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000037"
                    }
                  }
                },
                {
                  "_id": "EXAMPLEID0000038",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000039"
                      },
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000040"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 2,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000041",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000042"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 5,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000043",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000044"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 10,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000045",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "channel-divinity",
                    "scale": {
                      "2": {
                        "value": 1
                      },
                      "6": {
                        "value": 2
                      },
                      "18": {
                        "value": 3
                      }
                    },
                    "type": "number"
                  },
                  "title": "Channel Divinity Uses",
                  "type": "ScaleValue",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000046",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "destroy-undead",
                    "scale": {
                      "5": {
                        "value": 0.5
                      },
                      "8": {
                        "value": 1
                      },
                      "11": {
                        "value": 2
                      },
                      "14": {
                        "value": 3
                      },
                      "17": {
                        "value": 4
                      }
                    },
                    "type": "cr"
                  },
                  "title": "Destroy Undead CR",
                  "type": "ScaleValue",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000047",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "cantrips-known",
                    "scale": {
                      "1": {
                        "value": 3
                      },
                      "4": {
                        "value": 4
                      },
                      "10": {
                        "value": 5
                      }
                    },
                    "type": "number"
                  },
                  "title": "Cantrips Known",
                  "type": "ScaleValue",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000048",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 4,
                  "title": "Ability Score Improvement",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000049",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 8,
                  "title": "Ability Score Improvement",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000050",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 12,
                  "title": "Ability Score Improvement",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000051",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 16,
                  "title": "Ability Score Improvement",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000052",
                  "configuration": {
                    "cap": 2,
                    "fixed": {
                      "cha": 0,
                      "con": 0,
                      "dex": 0,
                      "int": 0,
                      "str": 0,
                      "wis": 0
                    },
                    "locked": [],
                    "points": 2
                  },
                  "level": 19,
                  "title": "",
                  "type": "AbilityScoreImprovement",
                  "value": {
                    "type": "asi"
                  }
                },
                {
                  "_id": "EXAMPLEID0000053",
                  "configuration": {},
                  "level": 1,
                  "title": "Divine Domain",
                  "type": "Subclass",
                  "value": {
                    "document": null,
                    "uuid": null
                  }
                }
              ],
              "description": {
                "chat": "",
                "value": "<p>As a cleric, you gain the following class features.</p><h3>Hit Points</h3><p><strong>Hit Dice:</strong> 1d8 per cleric level<br /><strong>Hit Points at 1st Level:</strong> 8 + your Constitution modifier<br /><strong>Hit Points at Higher Levels:</strong> 1d8 (or 5) + your Constitution modifier per cleric level after 1st</p><h3>Proficiencies</h3><p><strong>Armor:</strong> Light armor, medium armor, shields<br /><strong>Weapons:</strong> Simple weapons<br /><strong>Tools:</strong> None<br /><strong>Saving Throws:</strong> Wisdom, Charisma<br /><strong>Skills:</strong> Choose two from History, Insight, Medicine, Persuasion, and Religion</p><h1>Cleric Advancement</h1><table><thead><tr><td>Level</td><td>Proficiency Bonus</td><td>Features</td></tr></thead><tbody><tr><td>1st</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000036]{Spellcasting} , @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000037]{Divine Domain}</td></tr><tr><td>2nd</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000039]{Channel Divinity (1/rest)}, Divine Domain feature</td></tr><tr><td>3rd</td><td>+2</td><td>2nd Level Spell Slot</td></tr><tr><td>4th</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{Ability Score Improvement}</td></tr><tr><td>5th</td><td>+3</td><td>3rd Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 1/2)}</td></tr><tr><td>6th</td><td>+3</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000039]{Channel Divinity (2/rest)}, Divine Domain feature</td></tr><tr><td>7th</td><td>+3</td><td>4th Level Spell Slot</td></tr><tr><td>8th</td><td>+3</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{ASI}, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 1)}, Divine Domain feature</td></tr><tr><td>9th</td><td>+4</td><td>5th Level Spell Slot</td></tr><tr><td>10th</td><td>+4</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000044]{Divine Intervention}</td></tr><tr><td>11th</td><td>+4</td><td>6th Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 2)}</td></tr><tr><td>12th</td><td>+4</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{Ability Score Improvement}</td></tr><tr><td>13th</td><td>+5</td><td>7th Level Spell Slot</td></tr><tr><td>14th</td><td>+5</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 3)}</td></tr><tr><td>15th</td><td>+5</td><td>8th Level Spell Slot</td></tr><tr><td>16th</td><td>+5</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{Ability Score Improvement}</td></tr><tr><td>17th</td><td>+6</td><td>9th Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000042]{Destroy Undead (CR 4)}, Divine Domain feature</td></tr><tr><td>18th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000039]{Channel Divinity (3/rest)}</td></tr><tr><td>19th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000152]{Ability Score Improvement}</td></tr><tr><td>20th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000044]{Divine Intervention (Automatic Success)}</td></tr></tbody></table><h1>Divine Domains</h1><p>@UUID[Compendium.dnd5e.subclasses.Item.EXAMPLEID0000153]{Life Domain}</p>"
              },
              "hd": {
                "additional": "",
                "denomination": "d8",
                "spent": 0
              },
              "identifier": "cleric",
              "levels": 1,
              "primaryAbility": {
                "all": true,
                "value": []
              },
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "spellcasting": {
                "ability": "wis",
                "preparation": {
                  "formula": "@abilities.wis.mod + @classes.cleric.levels"
                },
                "progression": "full"
              },
              "startingEquipment": [
                {
                  "_id": "EXAMPLEID0000054",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 100000,
                  "type": "OR"
                },
                {
                  "_id": "EXAMPLEID0000055",
                  "count": null,
                  "group": "EXAMPLEID0000054",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000154",
                  "requiresProficiency": false,
                  "sort": 600000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000056",
                  "count": null,
                  "group": "EXAMPLEID0000054",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000155",
                  "requiresProficiency": true,
                  "sort": 700000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000057",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 200000,
                  "type": "OR"
                },
                {
                  "_id": "EXAMPLEID0000058",
                  "count": null,
                  "group": "EXAMPLEID0000057",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000156",
                  "requiresProficiency": false,
                  "sort": 800000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000059",
                  "count": null,
                  "group": "EXAMPLEID0000057",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000157",
                  "requiresProficiency": false,
                  "sort": 900000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000060",
                  "count": null,
                  "group": "EXAMPLEID0000057",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000158",
                  "requiresProficiency": true,
                  "sort": 1000000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000061",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 300000,
                  "type": "OR"
                },
                {
                  "_id": "EXAMPLEID0000062",
                  "group": "EXAMPLEID0000061",
                  "requiresProficiency": false,
                  "sort": 1100000,
                  "type": "AND"
                },
                {
                  "_id": "EXAMPLEID0000063",
                  "count": null,
                  "group": "EXAMPLEID0000062",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000159",
                  "requiresProficiency": false,
                  "sort": 1200000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000064",
                  "count": 20,
                  "group": "EXAMPLEID0000062",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000160",
                  "requiresProficiency": false,
                  "sort": 1300000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000065",
                  "count": null,
                  "group": "EXAMPLEID0000061",
                  "key": "sim",
                  "requiresProficiency": false,
                  "sort": 1400000,
                  "type": "weapon"
                },
                {
                  "_id": "EXAMPLEID0000066",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 400000,
                  "type": "OR"
                },
                {
                  "_id": "EXAMPLEID0000067",
                  "count": null,
                  "group": "EXAMPLEID0000066",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000161",
                  "requiresProficiency": false,
                  "sort": 1500000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000068",
                  "count": null,
                  "group": "EXAMPLEID0000066",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000094",
                  "requiresProficiency": false,
                  "sort": 1600000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000069",
                  "group": "",
                  "requiresProficiency": false,
                  "sort": 500000,
                  "type": "AND"
                },
                {
                  "_id": "EXAMPLEID0000070",
                  "count": null,
                  "group": "EXAMPLEID0000069",
                  "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000162",
                  "requiresProficiency": false,
                  "sort": 1700000,
                  "type": "linked"
                },
                {
                  "_id": "EXAMPLEID0000071",
                  "count": null,
                  "group": "EXAMPLEID0000069",
                  "key": "holy",
                  "requiresProficiency": false,
                  "sort": 1800000,
                  "type": "focus"
                }
              ],
              "wealth": "5d4 * 10"
            },
            "type": "class"
          },
          {
            "_id": "EXAMPLEID0000072",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000163",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000028.EXAMPLEID0000035",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000036"
              }
            },
            "folder": "EXAMPLEID0000073",
            "img": "icons/magic/life/ankh-gold-blue.webp",
            "name": "Spellcasting",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>As a conduit for divine power, you can cast cleric spells.</p>\n<h5>Cantrips</h5>\n<p>At 1st level, you know three cantrips of your choice from the cleric spell list. You learn additional cleric cantrips of your choice at higher levels, as shown in the Cantrips Known column of the Cleric table.</p>\n<h5>Preparing and Casting Spells</h5>\n<p>The Cleric table shows how many spell slots you have to cast your spells of 1st level and higher. To cast one of these spells, you must expend a slot of the spell's level or higher. You regain all expended spell slots when you finish a long rest.</p>\n<p>You prepare the list of cleric spells that are available for you to cast, choosing from the cleric spell list. When you do so, choose a number of cleric spells equal to your Wisdom modifier + your cleric level (minimum of one spell). The spells must be of a level for which you have spell slots.</p>\n<p>For example, if you are a 3rd-level cleric, you have four 1st-level and two 2nd-level spell slots. With a Wisdom of 16, your list of prepared spells can include six spells of 1st or 2nd level, in any combination. If you prepare the 1st-level spell cure wounds, you can cast it using a 1st-level or 2nd-level slot. Casting the spell doesn't remove it from your list of prepared spells.</p>\n<p>You can change your list of prepared spells when you finish a long rest. Preparing a new list of cleric spells requires time spent in prayer and meditation: at least 1 minute per spell level for each spell on your list.</p>\n<h5>Spellcasting Ability</h5>\n<p>Wisdom is your spellcasting ability for your cleric spells. The power of your spells comes from your devotion to your deity. You use your Wisdom whenever a cleric spell refers to your spellcasting ability. In addition, you use your Wisdom modifier when setting the saving throw DC for a cleric spell you cast and when making an attack roll with one.</p>\n<p><strong>Spell save DC</strong>= 8 + your proficiency bonus + your Wisdom modifier</p>\n<p><strong>Spell attack modifier</strong> = your proficiency bonus + your Wisdom modifier</p>\n<h5>Ritual Casting</h5>\n<p>You can cast a cleric spell as a ritual if that spell has the ritual tag and you have the spell prepared.</p>\n<h5>Spellcasting Focus</h5>\n<p>You can use a holy symbol (see @UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000164.JournalEntryPage.EXAMPLEID0000165]{Adventuring Gear}) as a spellcasting focus for your cleric spells.</p>"
              },
              "enchant": {},
              "identifier": "spellcasting",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "Cleric 1",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "class"
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000074",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000037",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000028.EXAMPLEID0000035",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000037"
              }
            },
            "folder": "EXAMPLEID0000073",
            "img": "icons/magic/nature/tree-spirit-blue.webp",
            "name": "Divine Domain",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>Choose one domain related to your deity, such as Life. Your choice grants you domain spells and other features when you choose it at 1st level. It also grants you additional ways to use Channel Divinity when you gain that feature at 2nd level, and additional benefits at 6th, 8th, and 17th levels.</p>\n<h5>Domain Spells</h5>\n<p>Each domain has a list of spells—its domain spells—that you gain at the cleric levels noted in the domain description. Once you gain a domain spell, you always have it prepared, and it doesn't count against the number of spells you can prepare each day.</p>\n<p>If you have a domain spell that doesn't appear on the cleric spell list, the spell is nonetheless a cleric spell for you.</p>"
              },
              "enchant": {},
              "identifier": "divine-domain",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "Cleric 1",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "class"
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000075",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.subclasses.Item.EXAMPLEID0000153",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000029",
            "img": "icons/magic/life/cross-yellow-green.webp",
            "name": "Life Domain",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "advancement": [
                {
                  "_id": "EXAMPLEID0000076",
                  "configuration": {
                    "allowReplacements": false,
                    "choices": [],
                    "grants": [
                      "armor:hvy"
                    ],
                    "mode": "default"
                  },
                  "level": 1,
                  "title": "",
                  "type": "Trait",
                  "value": {
                    "chosen": [
                      "armor:hvy"
                    ]
                  }
                },
                {
                  "_id": "EXAMPLEID0000077",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000078"
                      },
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000079"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 1,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {
                    "added": {
                      "EXAMPLEID0000089": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000078",
                      "EXAMPLEID0000091": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000079"
                    }
                  }
                },
                {
                  "_id": "EXAMPLEID0000080",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000081"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 2,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000082",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000083"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 6,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000084",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000085"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 8,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000086",
                  "configuration": {
                    "items": [
                      {
                        "optional": false,
                        "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000087"
                      }
                    ],
                    "optional": false,
                    "spell": {
                      "ability": [],
                      "preparation": "",
                      "uses": {
                        "max": "",
                        "per": "",
                        "requireSlot": false
                      }
                    }
                  },
                  "level": 17,
                  "title": "Features",
                  "type": "ItemGrant",
                  "value": {}
                },
                {
                  "_id": "EXAMPLEID0000088",
                  "configuration": {
                    "distance": {
                      "units": ""
                    },
                    "identifier": "divine-strike",
                    "scale": {
                      "8": {
                        "faces": 8,
                        "modifiers": [],
                        "number": 1
                      },
                      "14": {
                        "faces": 8,
                        "modifiers": [],
                        "number": 2
                      }
                    },
                    "type": "dice"
                  },
                  "title": "Divine Strike Damage",
                  "type": "ScaleValue",
                  "value": {}
                }
              ],
              "classIdentifier": "cleric",
              "description": {
                "chat": "",
                "value": "<p>The Life domain focuses on the vibrant positive energy—one of the fundamental forces of the universe—that sustains all life. The gods of life promote vitality and health through healing the sick and wounded, caring for those in need, and driving away the forces of death and undeath. Almost any non-­evil deity can claim influence over this domain, particularly agricultural deities (such as Chauntea, Arawai, and Demeter), sun gods (such as Lathander, Pelor, and Re-­Horakhty), gods of healing or endurance (such as Ilmater, Mishakal, Apollo, and Diancecht), and gods of home and community (such as Hestia, Hathor, and Boldrei).</p><table><caption>Life Domain Spells</caption><thead><tr><td>Cleric Level</td><td>Spells</td></tr></thead><tbody><tr><td>1st</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000166]{Bless}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000167]{Cure Wounds}</td></tr><tr><td>3rd</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000168]{Lesser Restoration}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000169]{Spiritual Weapon}</td></tr><tr><td>5th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000170]{Beacon of Hope}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000171]{Revivify}</td></tr><tr><td>7th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000172]{Death Ward}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000173]{Guardian of Faith}</td></tr><tr><td>9th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000174]{Mass Cure Wounds}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000175]{Raise Dead}</td></tr></tbody></table>"
              },
              "identifier": "life-domain",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "spellcasting": {
                "ability": "",
                "preparation": {
                  "formula": ""
                },
                "progression": "none"
              }
            },
            "type": "subclass"
          },
          {
            "_id": "EXAMPLEID0000089",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000078",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000075.EXAMPLEID0000077",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000078"
              }
            },
            "folder": "EXAMPLEID0000090",
            "img": "icons/equipment/chest/breastplate-layered-steel.webp",
            "name": "Bonus Proficiency",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>When you choose this domain at 1st level, you gain proficiency with heavy armor.</p>"
              },
              "enchant": {},
              "identifier": "bonus-proficiency",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "Life Domain 1",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "class"
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000091",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000079",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "advancementOrigin": "EXAMPLEID0000075.EXAMPLEID0000077",
                "riders": {
                  "activity": [],
                  "effect": []
                },
                "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000079"
              }
            },
            "folder": "EXAMPLEID0000090",
            "img": "icons/magic/light/hand-sparks-smoke-teal.webp",
            "name": "Disciple of Life",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "advancement": [],
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>Starting at 1st level, your healing spells are more effective.</p><p>Whenever you use a spell of 1st level or higher to restore hit points to a creature, the creature regains additional hit points equal to 2 + the spell's level.</p>"
              },
              "enchant": {},
              "identifier": "disciple-of-life",
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "Life Domain 1",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "class"
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "feat"
          },
          {
            "_id": "EXAMPLEID0000092",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000176",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000093",
            "img": "icons/sundries/lights/torch-black.webp",
            "name": "Tinderbox",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": "EXAMPLEID0000094",
              "description": {
                "chat": "",
                "value": "<p>This small container holds flint, fire steel, and tinder (usually dry cloth soaked in light oil) used to kindle a fire. Using it to light a torch - or anything else with abundant, exposed fuel - takes an action. Lighting any other fire takes 1 minute.</p>\n<p> </p>"
              },
              "identified": true,
              "identifier": "tinderbox",
              "price": {
                "denomination": "sp",
                "value": 5
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000095",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000177",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": 1735690266000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000093",
            "img": "icons/sundries/survival/wetskin-leather-purple.webp",
            "name": "Waterskin",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "touch"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": "EXAMPLEID0000096",
              "damage": {
                "base": {
                  "custom": {
                    "enabled": false
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "number": 1
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>A leather hide sewn into an enclosed skin which can contain up to 4 pints of liquid. It weighs 5 pounds when full; a pint of water is approximately 1 pound.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "waterskin",
              "magicalBonus": null,
              "price": {
                "denomination": "sp",
                "value": 2
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "food"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": false,
                "max": "4",
                "recovery": [],
                "spent": 1
              },
              "weight": {
                "units": "lb",
                "value": 5
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000097",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000178",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000093",
            "img": "icons/sundries/lights/torch-black.webp",
            "name": "Torch",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "str",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "weapon",
                      "value": "melee"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": true,
                          "formula": "1"
                        },
                        "denomination": null,
                        "number": null,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": null
                        },
                        "types": [
                          "fire"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "hour",
                    "value": "1"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "40",
                      "type": "radius",
                      "units": "ft",
                      "width": ""
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": "EXAMPLEID0000094",
              "damage": {
                "base": {
                  "bonus": "",
                  "custom": {
                    "enabled": true,
                    "formula": "1"
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": [
                    "fire"
                  ]
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>A torch burns for 1 hour, providing bright light in a 20-foot radius and dim light for an additional 20 feet. If you make a melee attack with a burning torch and hit, it deals 1 fire damage.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "torch",
              "magicalBonus": null,
              "price": {
                "denomination": "cp",
                "value": 1
              },
              "properties": [],
              "quantity": 10,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "trinket"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": false,
                "max": "1",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000098",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000179",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000099",
            "img": "icons/consumables/grains/breadsticks-crackers-wrapped-ration-brown.webp",
            "name": "Stick of Incense",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>When blocks of incense cannot be used or a cheaper alternative is required, people often use these to perfume the air, whether for pleasurable or religious purposes.</p>"
              },
              "identified": true,
              "identifier": "stick-of-incense",
              "price": {
                "denomination": "sp",
                "value": 2
              },
              "properties": [],
              "quantity": 5,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 0
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000100",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000180",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000101",
            "img": "icons/containers/ammunition/arrows-quiver-simple-brown.webp",
            "name": "Quiver",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "attuned": false,
              "attunement": "",
              "capacity": {
                "count": null,
                "volume": {
                  "units": "cubicFoot",
                  "value": null
                },
                "weight": {
                  "units": "lb",
                  "value": 1
                }
              },
              "container": null,
              "currency": {
                "cp": 0,
                "ep": 0,
                "gp": 0,
                "pp": 0,
                "sp": 0
              },
              "description": {
                "chat": "",
                "value": "<p>A quiver can hold up to 20 arrows.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "quiver",
              "price": {
                "denomination": "gp",
                "value": 1
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "container"
          },
          {
            "_id": "EXAMPLEID0000102",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000181",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000103",
            "img": "icons/equipment/chest/shirt-collared-brown.webp",
            "name": "Common Clothes",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "armor": {
                "dex": null,
                "magicalBonus": null,
                "value": null
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>Clothes worn by most commoners.</p>"
              },
              "equipped": false,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "common-clothes",
              "price": {
                "denomination": "sp",
                "value": 5
              },
              "proficient": null,
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "speed": {
                "conditions": "",
                "value": null
              },
              "strength": null,
              "type": {
                "baseItem": "",
                "value": "clothing"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 3
              }
            },
            "type": "equipment"
          },
          {
            "_id": "EXAMPLEID0000104",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000182",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000093",
            "img": "icons/consumables/grains/bread-loaf-boule-rustic-brown.webp",
            "name": "Rations",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "touch"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "1",
                      "special": "",
                      "type": "creature"
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": "EXAMPLEID0000105",
              "damage": {
                "base": {
                  "custom": {
                    "enabled": false
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "number": 1
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>Rations consist of dry foods suitable for extended travel, including jerky, dried fruit, hardtack, and nuts.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "rations",
              "magicalBonus": null,
              "price": {
                "denomination": "sp",
                "value": 5
              },
              "properties": [],
              "quantity": 10,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "food"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": true,
                "max": "1",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 2
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000106",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000183",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000101",
            "img": "icons/containers/bags/pouch-rounded-leather-gold-tan.webp",
            "name": "Pouch",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "attuned": false,
              "attunement": "",
              "capacity": {
                "count": null,
                "volume": {
                  "units": "cubicFoot",
                  "value": null
                },
                "weight": {
                  "units": "lb",
                  "value": 6
                }
              },
              "container": null,
              "currency": {
                "cp": 0,
                "ep": 0,
                "gp": 0,
                "pp": 0,
                "sp": 0
              },
              "description": {
                "chat": "",
                "value": "<p>A cloth or leather pouch can hold up to 20 sling bullets or 50 blowgun needles, among other things. A compartmentalized pouch for holding spell components is called a component pouch. A pouch can hold up to ⅕ cubic foot or 6 pounds of gear.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "pouch",
              "price": {
                "denomination": "sp",
                "value": 5
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "container"
          },
          {
            "_id": "EXAMPLEID0000107",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000184",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000099",
            "img": "icons/sundries/survival/bedroll-grey.webp",
            "name": "Bedroll",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>Roll of cloth used by traveller to sleep in.</p>"
              },
              "identified": true,
              "identifier": "bedroll",
              "price": {
                "denomination": "gp",
                "value": 1
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 7
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000108",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000185",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000101",
            "img": "icons/containers/bags/pack-leather-white-tan.webp",
            "name": "Backpack",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "attuned": false,
              "attunement": "",
              "capacity": {
                "count": null,
                "volume": {
                  "units": "cubicFoot",
                  "value": null
                },
                "weight": {
                  "units": "lb",
                  "value": 30
                }
              },
              "container": null,
              "currency": {
                "cp": 0,
                "ep": 0,
                "gp": 0,
                "pp": 0,
                "sp": 0
              },
              "description": {
                "chat": "",
                "value": "<p>A backpack can hold one cubic foot or 30 pounds of gear. You can also strap items, such as a bedroll or a coil of rope, to the outside of a backpack.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "backpack",
              "price": {
                "denomination": "gp",
                "value": 2
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 5
              }
            },
            "type": "container"
          },
          {
            "_id": "EXAMPLEID0000109",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000186",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "riders": {
                  "activity": [],
                  "effect": []
                }
              }
            },
            "folder": "EXAMPLEID0000110",
            "img": "icons/sundries/survival/rope-wrapped-brown.webp",
            "name": "Hempen Rope (50 ft.)",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "check": {
                    "ability": "str",
                    "associated": [],
                    "dc": {
                      "calculation": "",
                      "formula": "17"
                    }
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {},
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "damage": {
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "name": "Burst",
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "check",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "max": "",
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "damage": {
                "base": {
                  "custom": {
                    "enabled": false
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "number": 1
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>Rope, whether made of hemp or silk, has 2 hit points and can be burst with a DC 17 Strength check.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "hempen-rope-50-ft",
              "magicalBonus": null,
              "price": {
                "denomination": "gp",
                "value": 1
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "trinket"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": false,
                "max": "1",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 10
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000111",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000160",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": 1735690866000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000112",
            "img": "icons/weapons/ammunition/arrow-broadhead-white.webp",
            "name": "Crossbow Bolt",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "attuned": false,
              "attunement": "",
              "container": null,
              "damage": {
                "base": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": 0,
                  "number": null,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p>This ammunition is used for all varieties of crossbow and is typically a short metal shaft with a narrow piercing tip.</p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "crossbow-bolt",
              "magicalBonus": null,
              "price": {
                "denomination": "cp",
                "value": 2
              },
              "properties": [],
              "quantity": 19,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "crossbowBolt",
                "value": "ammo"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": false,
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 0.075
              }
            },
            "type": "consumable"
          },
          {
            "_id": "EXAMPLEID0000113",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000187",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000099",
            "img": "icons/tools/cooking/fork-steel-tan.webp",
            "name": "Mess Kit",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>This tin box contains a cup and simple cutlery. The box clamps together, and one side can be used as a cooking pan and the other as a plate or shallow bowl.</p>"
              },
              "identified": true,
              "identifier": "mess-kit",
              "price": {
                "denomination": "sp",
                "value": 2
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 1
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000114",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000156",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000115",
            "img": "icons/equipment/chest/breastplate-banded-steel.webp",
            "name": "Scale Mail",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "armor": {
                "dex": 2,
                "magicalBonus": null,
                "value": 14
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>This armor consists of a coat and leggings (and perhaps a separate skirt) of leather covered with overlapping pieces of metal, much like the scales of a fish. The suit includes gauntlets.</p>"
              },
              "equipped": true,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "scale-mail",
              "price": {
                "denomination": "gp",
                "value": 50
              },
              "proficient": null,
              "properties": [
                "stealthDisadvantage"
              ],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "speed": {
                "conditions": "",
                "value": null
              },
              "strength": null,
              "type": {
                "baseItem": "scalemail",
                "value": "medium"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 45
              }
            },
            "type": "equipment"
          },
          {
            "_id": "EXAMPLEID0000116",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000159",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": 1735691046000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "effects": [],
            "flags": {
              "dnd5e": {
                "last": {
                  "EXAMPLEID0000027": {
                    "ammunition": "EXAMPLEID0000111",
                    "attackMode": "twoHanded",
                    "damageType": {
                      "0": "piercing"
                    }
                  }
                }
              }
            },
            "folder": "EXAMPLEID0000117",
            "img": "icons/weapons/crossbows/crossbow-simple-brown.webp",
            "name": "Light Crossbow",
            "ownership": {
              "default": 0
            },
            "sort": 300000,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "weapon",
                      "value": "ranged"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "ft",
                    "value": "80"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "ammunition": {
                "type": "crossbowBolt"
              },
              "armor": {
                "value": 10
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "damage": {
                "base": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": 8,
                  "number": 1,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": [
                    "piercing"
                  ]
                },
                "versatile": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": []
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A small crossbow with a wooden haft and a tense cord which is capable of firing a single bolt which can puncture even heavy armor at close range.</p>"
              },
              "equipped": true,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "light-crossbow",
              "magicalBonus": null,
              "mastery": "",
              "price": {
                "denomination": "gp",
                "value": 25
              },
              "proficient": null,
              "properties": [
                "amm",
                "lod",
                "two"
              ],
              "quantity": 1,
              "range": {
                "long": 320,
                "reach": null,
                "units": "ft",
                "value": 80
              },
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "baseItem": "lightcrossbow",
                "value": "simpleR"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 5
              }
            },
            "type": "weapon"
          },
          {
            "_id": "EXAMPLEID0000118",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000188",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000103",
            "img": "icons/equipment/back/mantle-collared-black.webp",
            "name": "Vestments",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "armor": {
                "dex": null,
                "magicalBonus": null,
                "value": null
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>Simple or ostentacious wear, often used by priests and other religious figures for use in rituals and ceremonies.</p>"
              },
              "equipped": false,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "vestments",
              "price": {
                "denomination": "gp",
                "value": 1
              },
              "proficient": null,
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "speed": {
                "conditions": "",
                "value": null
              },
              "strength": null,
              "type": {
                "baseItem": "",
                "value": "clothing"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 4
              }
            },
            "type": "equipment"
          },
          {
            "_id": "EXAMPLEID0000119",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000189",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000099",
            "img": "icons/sundries/books/book-purple-cross.webp",
            "name": "Prayer Book",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "container": null,
              "description": {
                "chat": "",
                "value": "<p>A book containing prayers and incantations dedicated to a specific power for the faithful to follow.</p>"
              },
              "identified": true,
              "identifier": "prayer-book",
              "price": {
                "denomination": "gp",
                "value": 25
              },
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": ""
              },
              "unidentified": {
                "description": ""
              },
              "weight": {
                "units": "lb",
                "value": 5
              }
            },
            "type": "loot"
          },
          {
            "_id": "EXAMPLEID0000120",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000162",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000115",
            "img": "icons/equipment/shield/round-wooden-boss-steel-brown.webp",
            "name": "Shield",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {},
              "armor": {
                "dex": null,
                "magicalBonus": null,
                "value": 2
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "description": {
                "chat": "",
                "value": "<p>A shield is made from wood or metal and is carried in one hand. Wielding a shield increases your Armor Class by 2. You can benefit from only one shield at a time.</p>"
              },
              "equipped": true,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "shield",
              "price": {
                "denomination": "gp",
                "value": 10
              },
              "proficient": null,
              "properties": [],
              "quantity": 1,
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "speed": {
                "conditions": "",
                "value": null
              },
              "strength": null,
              "type": {
                "baseItem": "shield",
                "value": "shield"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 6
              }
            },
            "type": "equipment"
          },
          {
            "_id": "EXAMPLEID0000121",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000190",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/air/air-burst-spiral-teal-green.webp",
            "name": "Detect Poison and Disease",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>For the duration, you can sense the presence and location of poisons, poisonous creatures, and diseases within 30 feet of you. You also identify the kind of poison, poisonous creature, or disease in each case.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "detect-poison-and-disease",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A yew leaf"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "self"
              },
              "school": "div",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "30",
                  "type": "radius",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000123",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000191",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/fire/projectile-fireball-smoke-large-blue.webp",
            "name": "Guiding Bolt",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "spell",
                      "value": "ranged"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": false,
                          "formula": ""
                        },
                        "denomination": 6,
                        "number": 4,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": 1
                        },
                        "types": [
                          "radiant"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A flash of light streaks toward a creature of your choice within range. Make a ranged spell attack against the target. On a hit, the target takes 4d6 radiant damage, and the next attack roll made against this target before the end of your next turn has advantage, thanks to the mystical dim light glittering on the target until then.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the damage increases by 1d6 for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "round",
                "value": "1"
              },
              "identifier": "guiding-bolt",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": true
              },
              "properties": [
                "vocal",
                "somatic"
              ],
              "range": {
                "units": "ft",
                "value": "120"
              },
              "school": "evo",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000124",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000166",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [
              {
                "_id": "EXAMPLEID0000125",
                "_stats": {
                  "compendiumSource": null,
                  "duplicateSource": null,
                  "coreVersion": "12.343",
                  "systemId": "dnd5e",
                  "systemVersion": "4.4.4",
                  "createdTime": null,
                  "modifiedTime": null,
                  "lastModifiedBy": null
                },
                "changes": [
                  {
                    "key": "system.bonuses.abilities.save",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  },
                  {
                    "key": "system.bonuses.mwak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  },
                  {
                    "key": "system.bonuses.msak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  },
                  {
                    "key": "system.bonuses.rsak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  },
                  {
                    "key": "system.bonuses.rwak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "1d4"
                  }
                ],
                "description": "",
                "disabled": true,
                "duration": {
                  "combat": null,
                  "rounds": 10,
                  "seconds": 60,
                  "startRound": null,
                  "startTime": null,
                  "startTurn": null,
                  "turns": null
                },
                "flags": {},
                "img": "icons/magic/control/buff-flight-wings-blue.webp",
                "name": "Bless",
                "origin": "Item.EXAMPLEID0000192",
                "sort": 0,
                "statuses": [],
                "system": {},
                "tint": "#ffffff",
                "transfer": false,
                "type": "base"
              }
            ],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/control/buff-flight-wings-blue.webp",
            "name": "Bless",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "ability": "",
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [
                    {
                      "_id": "EXAMPLEID0000125"
                    }
                  ],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "1d4",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You bless up to three creatures of your choice within range. Whenever a target makes an attack roll or a saving throw before the spell ends, the target can roll 1d4 and add the number rolled to the attack roll or saving throw.</p>\n<p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, you can target one additional creature for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "bless",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A sprinkling of holy water"
              },
              "preparation": {
                "mode": "always",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "special": "",
                "units": "ft",
                "value": "30"
              },
              "school": "enc",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "3",
                  "special": "",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "type": "",
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000126",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000193",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [
              {
                "_id": "EXAMPLEID0000127",
                "_stats": {
                  "compendiumSource": null,
                  "duplicateSource": null,
                  "coreVersion": "12.343",
                  "systemId": "dnd5e",
                  "systemVersion": "4.4.4",
                  "createdTime": null,
                  "modifiedTime": null,
                  "lastModifiedBy": null
                },
                "changes": [
                  {
                    "key": "system.bonuses.abilities.save",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  },
                  {
                    "key": "system.bonuses.mwak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  },
                  {
                    "key": "system.bonuses.msak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  },
                  {
                    "key": "system.bonuses.rsak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  },
                  {
                    "key": "system.bonuses.rwak.attack",
                    "mode": 2,
                    "priority": null,
                    "value": "-1d4"
                  }
                ],
                "description": "<p>Whenever the target makes an attack roll or a saving throw before the spell ends, the target must roll a d4 and subtract the number rolled from the attack roll or saving throw.</p>",
                "disabled": true,
                "duration": {
                  "combat": null,
                  "rounds": 10,
                  "seconds": 60,
                  "startRound": null,
                  "startTime": null,
                  "startTurn": null,
                  "turns": null
                },
                "flags": {},
                "img": "icons/magic/unholy/strike-beam-blood-red-purple.webp",
                "name": "Bane",
                "origin": "Item.EXAMPLEID0000194",
                "sort": 0,
                "statuses": [],
                "system": {},
                "tint": "#ffffff",
                "transfer": false,
                "type": "base"
              }
            ],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/unholy/strike-beam-blood-red-purple.webp",
            "name": "Bane",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [
                    {
                      "_id": "EXAMPLEID0000127",
                      "onSave": false
                    }
                  ],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "cha"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>Up to three creatures of your choice that you can see within range must make Charisma saving throws. Whenever a target that fails this saving throw makes an attack roll or a saving throw before the spell ends, the target must roll a d4 and subtract the number rolled from the attack roll or saving throw.</p>\n<p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, you can target one additional creature for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "bane",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A drop of blood"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "ft",
                "value": "30"
              },
              "school": "enc",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "3",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000128",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000195",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/light/explosion-star-small-teal.webp",
            "name": "Purify Food and Drink",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>All nonmagical food and drink within a 5-foot-radius sphere centered on a point of your choice within range is purified and rendered free of poison and disease.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "purify-food-and-drink",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "ritual"
              ],
              "range": {
                "units": "ft",
                "value": "10"
              },
              "school": "trs",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "5",
                  "type": "sphere",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000129",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000196",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000130",
            "img": "icons/magic/fire/explosion-fireball-small-purple-orange.webp",
            "name": "Thaumaturgy",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You create one of the following magical effects within range:</p>\n<ul>\n<li>Your voice booms up to three times as loud as normal for 1 minute.</li>\n<li>You cause flames to flicker, brighten, dim, or change color for 1 minute.</li>\n<li>You cause harmless tremors in the ground for 1 minute.</li>\n<li>You create a sound that originates from a point of your choice within range.</li>\n<li>You cause an unlocked door or window to fly open or slam shut.</li>\n<li>You alter the appearance of your eyes for 1 minute.</li>\n</ul>\n<p>If you cast this spell multiple times, you can have up to three of its 1-minute effects active at a time, and you can dismiss such an effect as an action.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "thaumaturgy",
              "level": 0,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal"
              ],
              "range": {
                "units": "ft",
                "value": "30"
              },
              "school": "trs",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000131",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000197",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/air/air-burst-spiral-blue-gray.webp",
            "name": "Detect Evil and Good",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>For the duration, you know if there is an aberration, celestial, elemental, fey, fiend, or undead within 30 feet of you, as well as where the creature is located. Similarly, you know if there is a place or object within 30 feet of you that has been magically consecrated or desecrated.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "detect-evil-and-good",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "concentration"
              ],
              "range": {
                "units": "self"
              },
              "school": "div",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "30",
                  "type": "radius",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000132",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000198",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000130",
            "img": "icons/magic/control/buff-flight-wings-blue.webp",
            "name": "Guidance",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "1d4",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You touch one willing creature. Once before the spell ends, the target can roll a d4 and add the number rolled to one ability check of its choice. It can roll the die before or after making the ability check. The spell then ends.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "guidance",
              "level": 0,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "concentration"
              ],
              "range": {
                "units": "touch"
              },
              "school": "div",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000133",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000199",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/air/wind-swirl-purple-blue.webp",
            "name": "Create or Destroy Water",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You either create or destroy water.</p><p><strong>Create Water.</strong> You create up to 10 gallons of clean water within range in an open container. Alternatively, the water falls as rain in a 30-foot cube within range.</p><p><strong>Destroy Water.</strong> You destroy up to 10 gallons of water in an open container within range. Alternatively, you destroy fog in a 30-foot cube within range.</p><p><strong>Higher Levels. </strong>When you cast this spell using a spell slot of 2nd level or higher, you create or destroy 10 additional gallons of water, or the size of the cube increases by 5 feet, for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "create-or-destroy-water",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A drop of water if creating water or a few grains of sand if destroying it."
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material"
              ],
              "range": {
                "units": "ft",
                "value": "30"
              },
              "school": "trs",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "30",
                  "type": "cube",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000134",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000200",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/fire/explosion-fireball-small-purple.webp",
            "name": "Command",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "wis"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You speak a one-word command to a creature you can see within range. The target must succeed on a Wisdom saving throw or follow the command on its next turn. The spell has no effect if the target is undead, if it doesn't understand your language, or if your command is directly harmful to it.</p><p>Some typical commands and their effects follow. You might issue a command other than one described here. If you do so, the DM determines how the target behaves. If the target can't follow your command, the spell ends.</p><p><strong>Approach.</strong> The target moves toward you by the shortest and most direct route, ending its turn if it moves within 5 feet of you.</p><p><strong>Drop.</strong> The target drops whatever it is holding and then ends its turn.</p><p><strong>Flee.</strong> The target spends its turn moving away from you by the fastest available means.</p><p><strong>Grovel.</strong> The target falls prone and then ends its turn.</p><p><strong>Halt.</strong> The target doesn't move and takes no actions. A flying creature stays aloft, provided that it is able to do so. If it must move to stay aloft, it flies the minimum distance needed to remain in the air.</p><p><strong>Higher Levels. </strong>When you cast this spell using a spell slot of 2nd level or higher, you can affect one additional creature for each slot level above 1st. The creatures must be within 30 feet of each other when you target them.</p>"
              },
              "duration": {
                "units": "round",
                "value": "1"
              },
              "identifier": "command",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal"
              ],
              "range": {
                "units": "ft",
                "value": "60"
              },
              "school": "enc",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000135",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000201",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/light/explosion-star-blue.webp",
            "name": "Detect Magic",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>For the duration, you sense the presence of magic within 30 feet of you. If you sense magic in this way, you can use your action to see a faint aura around any visible creature or object in the area that bears magic, and you learn its school of magic, if any.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "detect-magic",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": true
              },
              "properties": [
                "vocal",
                "somatic",
                "ritual",
                "concentration"
              ],
              "range": {
                "units": "self"
              },
              "school": "div",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false
                },
                "template": {
                  "contiguous": false,
                  "size": "30",
                  "type": "radius",
                  "units": "ft"
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000136",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000202",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
            "name": "Sanctuary",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "bonus",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "wis"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>You ward a creature within range against attack. Until the spell ends, any creature who targets the warded creature with an attack or a harmful spell must first make a Wisdom saving throw. On a failed save, the creature must choose a new target or lose the attack or spell. This spell doesn't protect the warded creature from area effects, such as the explosion of a Fireball.</p><p>If the warded creature makes an attack or casts a spell that affects an enemy creature, this spell ends.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "1"
              },
              "identifier": "sanctuary",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A small silver mirror"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material"
              ],
              "range": {
                "units": "ft",
                "value": "30"
              },
              "school": "abj",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000137",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000203",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [
              {
                "_id": "EXAMPLEID0000138",
                "_stats": {
                  "compendiumSource": null,
                  "duplicateSource": null,
                  "coreVersion": "12.343",
                  "systemId": "dnd5e",
                  "systemVersion": "4.4.4",
                  "createdTime": null,
                  "modifiedTime": null,
                  "lastModifiedBy": null
                },
                "changes": [
                  {
                    "key": "system.attributes.ac.bonus",
                    "mode": 2,
                    "priority": null,
                    "value": "2"
                  }
                ],
                "description": "<p>The target gains it a +2 bonus to AC for the duration.</p>",
                "disabled": true,
                "duration": {
                  "combat": null,
                  "rounds": null,
                  "seconds": 600,
                  "startRound": null,
                  "startTime": null,
                  "startTurn": null,
                  "turns": null
                },
                "flags": {},
                "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
                "name": "Shield of Faith",
                "origin": "Compendium.dnd5e.spells.Item.EXAMPLEID0000203",
                "sort": 0,
                "statuses": [],
                "system": {},
                "tint": "#ffffff",
                "transfer": false,
                "type": "base"
              }
            ],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
            "name": "Shield of Faith",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "bonus",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [
                    {
                      "_id": "EXAMPLEID0000138"
                    }
                  ],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A shimmering field appears and surrounds a creature of your choice within range, granting it a +2 bonus to AC for the duration.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "shield-of-faith",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A small parchment with a bit of holy text written on it."
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "ft",
                "value": "60"
              },
              "school": "abj",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000139",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000204",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/unholy/strike-beam-blood-red-teal.webp",
            "name": "Inflict Wounds",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "spell",
                      "value": "melee"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": false,
                          "formula": ""
                        },
                        "denomination": 10,
                        "number": 3,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": 1
                        },
                        "types": [
                          "necrotic"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>Make a melee spell Attack against a creature you can reach. On a hit, the target takes 3d10 necrotic damage.</p><p><strong>At Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the damage increases by 1d10 for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "inflict-wounds",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic"
              ],
              "range": {
                "units": "touch"
              },
              "school": "nec",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000140",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000205",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000130",
            "img": "icons/magic/light/beam-rays-orange.webp",
            "name": "Sacred Flame",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "none",
                    "parts": [
                      {
                        "bonus": "",
                        "custom": {
                          "enabled": false,
                          "formula": ""
                        },
                        "denomination": 8,
                        "number": 1,
                        "scaling": {
                          "formula": "",
                          "mode": "whole",
                          "number": 1
                        },
                        "types": [
                          "radiant"
                        ]
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "dex"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>Flame-like radiance descends on a creature that you can see within range. The target must succeed on a Dexterity saving throw or take 1d8 radiant damage. The target gains no benefit from cover for this saving throw.</p><p>The spell's damage increases by 1d8 when you reach 5th level (2d8), 11th level (3d8), and 17th level (4d8).</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "sacred-flame",
              "level": 0,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic"
              ],
              "range": {
                "units": "ft",
                "value": "60"
              },
              "school": "evo",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000141",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000206",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/life/heart-cross-green.webp",
            "name": "Healing Word",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "ability": "",
              "activation": {
                "condition": "",
                "type": "bonus",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "healing": {
                    "bonus": "@mod",
                    "custom": {
                      "enabled": false,
                      "formula": ""
                    },
                    "denomination": 4,
                    "number": 1,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": 1
                    },
                    "types": [
                      "healing"
                    ]
                  },
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "heal",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A creature of your choice that you can see within range regains hit points equal to 1d4 + your spellcasting ability modifier. This spell has no effect on undead or constructs.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the healing increases by 1d4 for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "healing-word",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "always",
                "prepared": false
              },
              "properties": [
                "vocal"
              ],
              "range": {
                "special": "",
                "units": "ft",
                "value": "60"
              },
              "school": "evo",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "special": "",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "type": "",
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000142",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000167",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/life/heart-cross-green.webp",
            "name": "Cure Wounds",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "healing": {
                    "bonus": "@mod",
                    "custom": {
                      "enabled": false,
                      "formula": ""
                    },
                    "denomination": 8,
                    "number": 1,
                    "scaling": {
                      "formula": "",
                      "mode": "whole",
                      "number": 1
                    },
                    "types": [
                      "healing"
                    ]
                  },
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "heal",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A creature you touch regains a number of hit points equal to 1d8 + your spellcasting ability modifier. This spell has no effect on undead or constructs.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the healing increases by 1d8 for each slot level above 1st.</p>"
              },
              "duration": {
                "units": "inst",
                "value": ""
              },
              "identifier": "cure-wounds",
              "level": 1,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": ""
              },
              "preparation": {
                "mode": "prepared",
                "prepared": true
              },
              "properties": [
                "vocal",
                "somatic"
              ],
              "range": {
                "units": "touch"
              },
              "school": "evo",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000143",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000207",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000122",
            "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
            "name": "Protection from Evil and Good",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>Until the spell ends, one willing creature you touch is protected against certain types of creatures: aberrations, celestials, elementals, fey, fiends, and undead.</p><p>The protection grants several benefits. Creatures of those types have disadvantage on attack rolls against the target. The target also can't be charmed, frightened, or possessed by them. If the target is already charmed, frightened, or possessed by such a creature, the target has advantage on any new saving throw against the relevant effect.</p>"
              },
              "duration": {
                "units": "minute",
                "value": "10"
              },
              "identifier": "protection-from-evil-and-good",
              "level": 1,
              "materials": {
                "consumed": true,
                "cost": 0,
                "supply": 0,
                "value": "Holy water or powdered silver and iron, which the spell consumes"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "touch"
              },
              "school": "abj",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "sourceClass": "cleric",
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              }
            },
            "type": "spell"
          },
          {
            "_id": "EXAMPLEID0000144",
            "_stats": {
              "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000154",
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": null,
              "modifiedTime": null,
              "lastModifiedBy": null
            },
            "effects": [],
            "flags": {},
            "folder": "EXAMPLEID0000117",
            "img": "icons/weapons/maces/mace-flanged-steel.webp",
            "name": "Mace",
            "ownership": {
              "default": 0
            },
            "sort": 0,
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "ammunition": "",
                  "attack": {
                    "ability": "",
                    "bonus": "",
                    "critical": {
                      "threshold": null
                    },
                    "flat": false,
                    "type": {
                      "classification": "weapon",
                      "value": "melee"
                    }
                  },
                  "attackMode": "oneHanded",
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "bonus": ""
                    },
                    "includeBase": true,
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "inst",
                    "value": ""
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "otherActivityUuid": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "ft",
                    "value": "5"
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "",
                      "special": "",
                      "type": ""
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "attack",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "ammunition": {},
              "armor": {
                "value": 10
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "cover": null,
              "crewed": false,
              "damage": {
                "base": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": 6,
                  "number": 1,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": [
                    "bludgeoning"
                  ]
                },
                "versatile": {
                  "bonus": "",
                  "custom": {
                    "enabled": false,
                    "formula": ""
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "formula": "",
                    "mode": "",
                    "number": null
                  },
                  "types": []
                }
              },
              "description": {
                "chat": "",
                "value": "<p>A heavy metal head mounted to the end of a sturdy haft meant to deliver powerful, crushing blows capable of shattering armor and bone alike.</p>"
              },
              "equipped": true,
              "hp": {
                "conditions": "",
                "dt": null,
                "max": 0,
                "value": 0
              },
              "identified": true,
              "identifier": "mace",
              "magicalBonus": null,
              "price": {
                "denomination": "gp",
                "value": 5
              },
              "proficient": null,
              "properties": [],
              "quantity": 1,
              "range": {
                "long": null,
                "reach": null,
                "units": "ft",
                "value": null
              },
              "rarity": "",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "baseItem": "mace",
                "value": "simpleM"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 4
              }
            },
            "type": "weapon"
          },
          {
            "effects": [
              {
                "_id": "EXAMPLEID0000145",
                "_stats": {
                  "compendiumSource": null,
                  "duplicateSource": null,
                  "coreVersion": "12.343",
                  "systemId": "dnd5e",
                  "systemVersion": "4.4.4",
                  "createdTime": null,
                  "modifiedTime": null,
                  "lastModifiedBy": null
                },
                "changes": [],
                "description": "",
                "disabled": true,
                "duration": {
                  "combat": null,
                  "rounds": null,
                  "seconds": 3600,
                  "startRound": null,
                  "startTime": null,
                  "startTurn": null,
                  "turns": null
                },
                "flags": {},
                "img": "icons/magic/control/energy-stream-link-large-teal.webp",
                "name": "Polymorph",
                "origin": "Compendium.dnd5e.spells.Item.EXAMPLEID0000208",
                "sort": 0,
                "statuses": [
                  "transformed"
                ],
                "system": {},
                "tint": "#ffffff",
                "transfer": false,
                "type": "base"
              }
            ],
            "img": "icons/magic/control/energy-stream-link-large-teal.webp",
            "name": "test-polymorph",
            "system": {
              "activation": {
                "condition": "",
                "type": "action",
                "value": 1
              },
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "override": false,
                    "type": "action",
                    "value": null
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "damage": {
                    "critical": {
                      "allow": false
                    },
                    "onSave": "half",
                    "parts": []
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "units": "inst"
                  },
                  "effectConditionText": "",
                  "effects": [
                    {
                      "_id": "EXAMPLEID0000145",
                      "onSave": false
                    }
                  ],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "units": "self"
                  },
                  "save": {
                    "ability": [
                      "wis"
                    ],
                    "dc": {
                      "calculation": "spellcasting",
                      "formula": ""
                    }
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    }
                  },
                  "type": "save",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "description": {
                "chat": "",
                "value": "<p>This spell transforms a creature that you can see within range into a new form. An unwilling creature must make a Wisdom saving throw to avoid the effect. The spell has no effect on a Shapechanger or a creature with 0 Hit Points.</p><p>The transformation lasts for the Duration, or until the target drops to 0 Hit Points or dies. The new form can be any beast whose Challenge rating is equal to or less than the target's (or the target's level, if it doesn't have a challenge rating). The target's game statistics, including mental Ability Scores, are replaced by the Statistics of the chosen beast. It retains its Alignment and personality.</p><p>The target assumes the Hit Points of its new form. When it reverts to its normal form, the creature returns to the number of hit points it had before it transformed. If it reverts as a result of dropping to 0 hit points, any excess damage carries over to its normal form. As long as the excess damage doesn't reduce the creature's normal form to 0 hit points, it isn't knocked Unconscious.</p><p>The creature is limited in the Actions it can perform by the Nature of its new form, and it can't speak, cast Spells, or take any other action that requires hands or speech.</p><p>The target's gear melds into the new form. The creature can't activate, use, wield, or otherwise benefit from any of its Equipment.</p>"
              },
              "duration": {
                "units": "hour",
                "value": "1"
              },
              "identifier": "polymorph",
              "level": 4,
              "materials": {
                "consumed": false,
                "cost": 0,
                "supply": 0,
                "value": "A caterpillar cocoon"
              },
              "preparation": {
                "mode": "prepared",
                "prepared": false
              },
              "properties": [
                "vocal",
                "somatic",
                "material",
                "concentration"
              ],
              "range": {
                "units": "ft",
                "value": "60"
              },
              "school": "trs",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "target": {
                "affects": {
                  "choice": false,
                  "count": "1",
                  "type": "creature"
                },
                "template": {
                  "contiguous": false,
                  "units": ""
                }
              },
              "uses": {
                "max": "",
                "recovery": [],
                "spent": 0
              },
              "sourceClass": "cleric"
            },
            "type": "spell",
            "folder": null,
            "sort": 0,
            "ownership": {
              "EXAMPLEID0000004": 3,
              "default": 0
            },
            "flags": {},
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735692473000,
              "modifiedTime": 1735692426000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "_id": "EXAMPLEID0000146"
          },
          {
            "effects": [],
            "img": "icons/consumables/potions/bottle-bulb-corked-labeled-blue.webp",
            "name": "test-potion of storm giant strength",
            "system": {
              "activities": {
                "EXAMPLEID0000027": {
                  "_id": "EXAMPLEID0000027",
                  "activation": {
                    "condition": "",
                    "override": false,
                    "type": "action",
                    "value": 1
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false,
                      "max": ""
                    },
                    "spellSlot": true,
                    "targets": [
                      {
                        "scaling": {
                          "formula": "",
                          "mode": ""
                        },
                        "target": "",
                        "type": "itemUses",
                        "value": "1"
                      }
                    ]
                  },
                  "description": {
                    "chatFlavor": ""
                  },
                  "duration": {
                    "concentration": false,
                    "override": false,
                    "special": "",
                    "units": "hour",
                    "value": "1"
                  },
                  "effectConditionText": "",
                  "effects": [],
                  "ignoreTraits": {
                    "ida": false,
                    "idi": false,
                    "idr": false,
                    "idv": false
                  },
                  "isOverTimeFlag": false,
                  "macroData": {
                    "command": "",
                    "name": ""
                  },
                  "midiProperties": {
                    "autoTargetAction": "default",
                    "autoTargetType": "any",
                    "automationOnly": false,
                    "chooseEffects": false,
                    "confirmTargets": "default",
                    "displayActivityName": false,
                    "forceDialog": false,
                    "identifier": "",
                    "ignoreFullCover": false,
                    "ignoreTraits": [],
                    "otherActivityCompatible": true,
                    "rollMode": "default",
                    "toggleEffect": false,
                    "triggeredActivityConditionText": "",
                    "triggeredActivityId": "none",
                    "triggeredActivityRollAs": "self",
                    "triggeredActivityTargets": "targets"
                  },
                  "otherActivityId": "none",
                  "overTimeProperties": {
                    "postRemoveConditionText": "",
                    "preRemoveConditionText": "",
                    "saveRemoves": true
                  },
                  "range": {
                    "override": false,
                    "special": "",
                    "units": "touch"
                  },
                  "roll": {
                    "formula": "",
                    "name": "",
                    "prompt": false,
                    "visible": false
                  },
                  "sort": 0,
                  "target": {
                    "affects": {
                      "choice": false,
                      "count": "1",
                      "special": "",
                      "type": "creature"
                    },
                    "override": false,
                    "prompt": true,
                    "template": {
                      "contiguous": false,
                      "count": "",
                      "height": "",
                      "size": "",
                      "type": "",
                      "units": "",
                      "width": ""
                    }
                  },
                  "type": "utility",
                  "useConditionReason": "",
                  "useConditionText": "",
                  "uses": {
                    "recovery": [],
                    "spent": 0
                  }
                }
              },
              "attuned": false,
              "attunement": "",
              "container": null,
              "damage": {
                "base": {
                  "custom": {
                    "enabled": false
                  },
                  "denomination": null,
                  "number": null,
                  "scaling": {
                    "number": 1
                  },
                  "types": []
                },
                "replace": false
              },
              "description": {
                "chat": "",
                "value": "<p><em>This potion's transparent liquid has floating in it a sliver of fingernail from a giant of the appropriate type.</em></p>\n<p>When you drink this potion, your Strength score changes to 29 for 1 hour.  The potion has no effect on you if your Strength is equal to or greater than that score.</p>\n<p> </p>"
              },
              "equipped": false,
              "identified": true,
              "identifier": "potion-of-storm-giant-strength",
              "magicalBonus": null,
              "price": {
                "denomination": "gp",
                "value": 2000
              },
              "properties": [
                "mgc"
              ],
              "quantity": 1,
              "rarity": "legendary",
              "source": {
                "book": "SRD 5.1",
                "custom": "",
                "license": "CC-BY-4.0",
                "page": "",
                "revision": 1,
                "rules": "2014"
              },
              "type": {
                "subtype": "",
                "value": "potion"
              },
              "unidentified": {
                "description": ""
              },
              "uses": {
                "autoDestroy": true,
                "max": "1",
                "recovery": [],
                "spent": 0
              },
              "weight": {
                "units": "lb",
                "value": 0.1
              }
            },
            "type": "consumable",
            "folder": null,
            "sort": 0,
            "ownership": {
              "EXAMPLEID0000004": 3,
              "default": 0
            },
            "flags": {},
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735692533000,
              "modifiedTime": 1735692486000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "_id": "EXAMPLEID0000147"
          },
          {
            "name": "test-check-probe",
            "system": {
              "activities": {
                "EXAMPLEID0000148": {
                  "_id": "EXAMPLEID0000148",
                  "check": {
                    "ability": "dex",
                    "associated": [],
                    "dc": {}
                  },
                  "type": "check",
                  "sort": 0,
                  "activation": {
                    "type": "action",
                    "value": null,
                    "override": false
                  },
                  "consumption": {
                    "scaling": {
                      "allowed": false
                    },
                    "spellSlot": true,
                    "targets": []
                  },
                  "description": {},
                  "duration": {
                    "units": "inst",
                    "concentration": false,
                    "override": false
                  },
                  "effects": [],
                  "range": {
                    "units": "self",
                    "override": false
                  },
                  "target": {
                    "template": {
                      "contiguous": false,
                      "units": "ft"
                    },
                    "affects": {
                      "choice": false
                    },
                    "override": false,
                    "prompt": true
                  },
                  "uses": {
                    "spent": 0,
                    "recovery": []
                  },
                  "useConditionText": "",
                  "useConditionReason": "",
                  "effectConditionText": "",
                  "macroData": {
                    "name": "",
                    "command": ""
                  },
                  "ignoreTraits": {
                    "idi": false,
                    "idr": false,
                    "idv": false,
                    "ida": false
                  },
                  "midiProperties": {
                    "ignoreTraits": [],
                    "triggeredActivityId": "none",
                    "triggeredActivityConditionText": "",
                    "triggeredActivityTargets": "targets",
                    "triggeredActivityRollAs": "self",
                    "forceDialog": false,
                    "confirmTargets": "default",
                    "autoTargetType": "any",
                    "autoTargetAction": "default",
                    "automationOnly": false,
                    "otherActivityCompatible": true,
                    "identifier": "",
                    "displayActivityName": false,
                    "rollMode": "default",
                    "chooseEffects": false,
                    "toggleEffect": false,
                    "ignoreFullCover": false
                  },
                  "isOverTimeFlag": false,
                  "overTimeProperties": {
                    "saveRemoves": true,
                    "preRemoveConditionText": "",
                    "postRemoveConditionText": ""
                  },
                  "otherActivityId": "none",
                  "damage": {
                    "onSave": "half",
                    "parts": []
                  }
                }
              },
              "uses": {
                "spent": 0,
                "recovery": []
              },
              "description": {
                "value": "",
                "chat": ""
              },
              "identifier": "test-check-probe",
              "source": {
                "revision": 1,
                "rules": "2024"
              },
              "advancement": [],
              "cover": null,
              "crewed": false,
              "enchant": {},
              "prerequisites": {
                "level": null,
                "repeatable": false
              },
              "properties": [],
              "requirements": "",
              "type": {
                "value": "",
                "subtype": ""
              }
            },
            "type": "feat",
            "folder": null,
            "img": "systems/dnd5e/icons/svg/items/feature.svg",
            "effects": [],
            "sort": 0,
            "ownership": {
              "EXAMPLEID0000004": 3,
              "default": 0
            },
            "flags": {},
            "_stats": {
              "compendiumSource": null,
              "duplicateSource": null,
              "coreVersion": "12.343",
              "systemId": "dnd5e",
              "systemVersion": "4.4.4",
              "createdTime": 1735692593000,
              "modifiedTime": 1735692546000,
              "lastModifiedBy": "EXAMPLEID0000004"
            },
            "_id": "EXAMPLEID0000149"
          }
        ],
        "name": "Updated Test Actor",
        "prototypeToken": {
          "actorLink": true,
          "alpha": 1,
          "appendNumber": false,
          "bar1": {
            "attribute": "attributes.hp"
          },
          "bar2": {
            "attribute": "attributes.ac.value"
          },
          "detectionModes": [],
          "displayBars": 40,
          "displayName": 30,
          "disposition": 1,
          "flags": {},
          "height": 1,
          "hexagonalShape": 0,
          "light": {
            "alpha": 1,
            "angle": 360,
            "animation": {
              "intensity": 5,
              "reverse": false,
              "speed": 5,
              "type": null
            },
            "attenuation": 0.5,
            "bright": 0,
            "color": null,
            "coloration": 1,
            "contrast": 0,
            "darkness": {
              "max": 1,
              "min": 0
            },
            "dim": 0,
            "luminosity": 0.5,
            "negative": false,
            "priority": 0,
            "saturation": 0,
            "shadows": 0
          },
          "lockRotation": false,
          "name": "Akra",
          "occludable": {
            "radius": 0
          },
          "prependAdjective": false,
          "randomImg": false,
          "ring": {
            "colors": {
              "background": null,
              "ring": null
            },
            "effects": 0,
            "enabled": false,
            "subject": {
              "scale": 1,
              "texture": null
            }
          },
          "rotation": 0,
          "sight": {
            "angle": 360,
            "attenuation": 0.1,
            "brightness": 0,
            "color": null,
            "contrast": 0,
            "enabled": true,
            "range": 5,
            "saturation": 0,
            "visionMode": "basic"
          },
          "texture": {
            "alphaThreshold": 0.75,
            "anchorX": 0.5,
            "anchorY": 0.5,
            "fit": "contain",
            "offsetX": 0,
            "offsetY": 0,
            "rotation": 0,
            "scaleX": 1,
            "scaleY": 1,
            "src": "systems/dnd5e/tokens/heroes/ClericDragonborn.webp",
            "tint": "#ffffff"
          },
          "width": 1
        },
        "system": {
          "abilities": {
            "cha": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 1,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 9
            },
            "con": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 0,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 13
            },
            "dex": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 0,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 10
            },
            "int": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 0,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 8
            },
            "str": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 0,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 16
            },
            "wis": {
              "bonuses": {
                "check": "",
                "save": ""
              },
              "check": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "max": 20,
              "proficient": 1,
              "save": {
                "roll": {
                  "max": null,
                  "min": null,
                  "mode": 0
                }
              },
              "value": 15
            }
          },
          "attributes": {
            "ac": {
              "calc": "default",
              "flat": null,
              "formula": ""
            },
            "attunement": {
              "max": 3
            },
            "concentration": {
              "ability": "",
              "bonuses": {
                "save": ""
              },
              "limit": 1,
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              }
            },
            "death": {
              "bonuses": {
                "save": ""
              },
              "failure": 1,
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "success": 0
            },
            "exhaustion": 0,
            "hp": {
              "bonuses": {
                "level": "",
                "overall": ""
              },
              "max": 9,
              "temp": 0,
              "tempmax": null,
              "value": 0
            },
            "init": {
              "ability": "",
              "bonus": "0",
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              }
            },
            "inspiration": false,
            "loyalty": {
              "value": null
            },
            "movement": {
              "burrow": 0,
              "climb": 0,
              "fly": 0,
              "hover": false,
              "swim": 0,
              "units": "ft",
              "walk": 30
            },
            "senses": {
              "blindsight": 0,
              "darkvision": 0,
              "special": "",
              "tremorsense": 0,
              "truesight": 0,
              "units": "ft"
            },
            "spellcasting": "wis"
          },
          "bastion": {
            "description": "",
            "name": ""
          },
          "bonuses": {
            "abilities": {
              "check": "",
              "save": "",
              "skill": ""
            },
            "msak": {
              "attack": "",
              "damage": ""
            },
            "mwak": {
              "attack": "",
              "damage": ""
            },
            "rsak": {
              "attack": "",
              "damage": ""
            },
            "rwak": {
              "attack": "",
              "damage": ""
            },
            "spell": {
              "dc": ""
            }
          },
          "currency": {
            "cp": 0,
            "ep": 0,
            "gp": 15,
            "pp": 0,
            "sp": 0
          },
          "details": {
            "age": "",
            "alignment": "Lawful Good",
            "appearance": "",
            "background": "EXAMPLEID0000007",
            "biography": {
              "public": "",
              "value": "<p>A devout follower of her deity and of her society's customs, Akra feels somewhat out of place adventuring in foreign lands. But she feels bound to do everything in her power to bring peace to the region.</p><p>\n        <em>\n          Token artwork by\n          <a href=\"https://www.forgotten-adventures.net/\" target=\"_blank\" rel=\"noopener\">Forgotten Adventures</a>.\n        </em>\n      </p>"
            },
            "bond": "",
            "eyes": "",
            "faith": "",
            "flaw": "",
            "gender": "",
            "hair": "",
            "height": "",
            "ideal": "",
            "originalClass": "EXAMPLEID0000028",
            "race": "EXAMPLEID0000008",
            "skin": "",
            "trait": "",
            "weight": "",
            "xp": {
              "value": 0
            }
          },
          "favorites": [
            {
              "id": ".Item.EXAMPLEID0000002",
              "sort": 800000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000124",
              "sort": 900000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000141",
              "sort": 1000000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000142",
              "sort": 1100000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000135",
              "sort": 1200000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000123",
              "sort": 1300000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000132",
              "sort": 850000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000140",
              "sort": 875000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000129",
              "sort": 887500,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000116",
              "sort": 1450000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000111",
              "sort": 1500000,
              "type": "item"
            },
            {
              "id": ".Item.EXAMPLEID0000144",
              "sort": 1400000,
              "type": "item"
            }
          ],
          "resources": {
            "primary": {
              "label": "",
              "lr": false,
              "max": null,
              "sr": false,
              "value": null
            },
            "secondary": {
              "label": "",
              "lr": false,
              "max": null,
              "sr": false,
              "value": null
            },
            "tertiary": {
              "label": "",
              "lr": false,
              "max": null,
              "sr": false,
              "value": null
            }
          },
          "skills": {
            "acr": {
              "ability": "dex",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "ani": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "arc": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "ath": {
              "ability": "str",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "dec": {
              "ability": "cha",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "his": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "ins": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "inv": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "itm": {
              "ability": "cha",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "med": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "nat": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "per": {
              "ability": "cha",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "prc": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "prf": {
              "ability": "cha",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "rel": {
              "ability": "int",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 1
            },
            "slt": {
              "ability": "dex",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "ste": {
              "ability": "dex",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            },
            "sur": {
              "ability": "wis",
              "bonuses": {
                "check": "",
                "passive": ""
              },
              "roll": {
                "max": null,
                "min": null,
                "mode": 0
              },
              "value": 0
            }
          },
          "spells": {
            "pact": {
              "override": null,
              "value": 0
            },
            "spell0": {
              "override": null,
              "value": 0
            },
            "spell1": {
              "override": null,
              "value": 2
            },
            "spell2": {
              "override": null,
              "value": 0
            },
            "spell3": {
              "override": null,
              "value": 0
            },
            "spell4": {
              "override": null,
              "value": 0
            },
            "spell5": {
              "override": null,
              "value": 0
            },
            "spell6": {
              "override": null,
              "value": 0
            },
            "spell7": {
              "override": null,
              "value": 0
            },
            "spell8": {
              "override": null,
              "value": 0
            },
            "spell9": {
              "override": null,
              "value": 0
            }
          },
          "tools": {},
          "traits": {
            "armorProf": {
              "custom": "",
              "value": [
                "lgt",
                "med",
                "shl",
                "hvy"
              ]
            },
            "ci": {
              "custom": "",
              "value": []
            },
            "di": {
              "bypasses": [],
              "custom": "",
              "value": []
            },
            "dm": {
              "amount": {},
              "bypasses": []
            },
            "dr": {
              "bypasses": [],
              "custom": "",
              "value": [
                "cold"
              ]
            },
            "dv": {
              "bypasses": [],
              "custom": "",
              "value": []
            },
            "languages": {
              "communication": {},
              "custom": "",
              "value": [
                "giant",
                "halfling",
                "common",
                "draconic"
              ]
            },
            "size": "med",
            "weaponProf": {
              "custom": "",
              "mastery": {
                "bonus": [],
                "value": []
              },
              "value": [
                "sim"
              ]
            }
          }
        },
        "type": "character",
        "folder": null,
        "sort": 0,
        "ownership": {
          "default": 0
        },
        "flags": {},
        "_stats": {
          "compendiumSource": null,
          "duplicateSource": null,
          "coreVersion": "12.343",
          "systemId": "dnd5e",
          "systemVersion": "4.4.4",
          "createdTime": 1735689653000,
          "modifiedTime": 1735689606000,
          "lastModifiedBy": "EXAMPLEID0000004"
        },
        "_id": null
      },
      "dhp": 9,
      "dhd": 0,
      "longRest": true
    }
  }
}
```

</VersionedExample>


---

## POST /dnd5e/skill-check

Roll a skill check for an actor

Rolls a D&D 5e skill check with all the modifiers that apply: proficiency, expertise, Jack of All Trades, and conditional bonuses.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| skill | string | ✓ | body, query | Skill abbreviation (e.g., "acr", "ath", "ste", "prc") |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |
| advantage | boolean |  | body, query | Roll with advantage |
| disadvantage | boolean |  | body, query | Roll with disadvantage |
| bonus | string |  | body, query | Extra bonus formula to add (e.g., "1d4", "+2") |
| createChatMessage | boolean |  | body, query | Whether to post the roll to chat (default: true) |

### Returns

**object** - Result of the skill check roll

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/skill-check"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"skill","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"disadvantage","type":"boolean","required":false,"source":"body"},{"name":"bonus","type":"string","required":false,"source":"body"},{"name":"createChatMessage","type":"boolean","required":false,"source":"body"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/skill-check';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "skill": "prc"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/skill-check?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","skill":"prc"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/skill-check'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "skill": "prc"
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
  const path = '/dnd5e/skill-check';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "skill": "prc"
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
  🔤/dnd5e/skill-check🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","skill":"prc"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/skill-check🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/skill-check">

**Status:** 200

```json
{
  "type": "skill-check-result",
  "requestId": "skill-check_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "skill": "prc",
    "total": 7,
    "formula": "1d20 + 2 + 2",
    "isCritical": false,
    "isFumble": false,
    "dice": [
      {
        "faces": 20,
        "results": [
          {
            "result": 3,
            "active": true
          }
        ]
      }
    ],
    "result": "3 + 2 + 2"
  }
}
```

</VersionedExample>


---

## POST /dnd5e/ability-save

Roll an ability saving throw for an actor

Rolls a D&D 5e ability saving throw with all the modifiers that apply.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| ability | string | ✓ | body, query | Ability abbreviation (e.g., "str", "dex", "con", "int", "wis", "cha") |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |
| advantage | boolean |  | body, query | Roll with advantage |
| disadvantage | boolean |  | body, query | Roll with disadvantage |
| bonus | string |  | body, query | Extra bonus formula to add (e.g., "1d4", "+2") |
| createChatMessage | boolean |  | body, query | Whether to post the roll to chat (default: true) |

### Returns

**object** - Result of the saving throw roll

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/ability-save"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"ability","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"disadvantage","type":"boolean","required":false,"source":"body"},{"name":"bonus","type":"string","required":false,"source":"body"},{"name":"createChatMessage","type":"boolean","required":false,"source":"body"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/ability-save';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "ability": "dex"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/ability-save?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","ability":"dex"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/ability-save'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "ability": "dex"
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
  const path = '/dnd5e/ability-save';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "ability": "dex"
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
  🔤/dnd5e/ability-save🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","ability":"dex"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/ability-save🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/ability-save">

**Status:** 200

```json
{
  "type": "ability-save-result",
  "requestId": "ability-save_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "ability": "dex",
    "total": 15,
    "formula": "1d20 + 0 + 0",
    "isCritical": false,
    "isFumble": false,
    "dice": [
      {
        "faces": 20,
        "results": [
          {
            "result": 15,
            "active": true
          }
        ]
      }
    ],
    "result": "15 + 0 + 0"
  }
}
```

</VersionedExample>


---

## POST /dnd5e/ability-check

Roll an ability check for an actor

Rolls a D&D 5e ability check with all the modifiers that apply. This is a raw ability test, not a skill check.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| ability | string | ✓ | body, query | Ability abbreviation (e.g., "str", "dex", "con", "int", "wis", "cha") |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |
| advantage | boolean |  | body, query | Roll with advantage |
| disadvantage | boolean |  | body, query | Roll with disadvantage |
| bonus | string |  | body, query | Extra bonus formula to add (e.g., "1d4", "+2") |
| createChatMessage | boolean |  | body, query | Whether to post the roll to chat (default: true) |

### Returns

**object** - Result of the ability check roll

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/ability-check"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"ability","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"disadvantage","type":"boolean","required":false,"source":"body"},{"name":"bonus","type":"string","required":false,"source":"body"},{"name":"createChatMessage","type":"boolean","required":false,"source":"body"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/ability-check';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "ability": "str"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/ability-check?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","ability":"str"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/ability-check'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "ability": "str"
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
  const path = '/dnd5e/ability-check';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "ability": "str"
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
  🔤/dnd5e/ability-check🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","ability":"str"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/ability-check🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/ability-check">

**Status:** 200

```json
{
  "type": "ability-check-result",
  "requestId": "ability-check_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "ability": "str",
    "total": 17,
    "formula": "1d20 + 3",
    "isCritical": false,
    "isFumble": false,
    "dice": [
      {
        "faces": 20,
        "results": [
          {
            "result": 14,
            "active": true
          }
        ]
      }
    ],
    "result": "14 + 3"
  }
}
```

</VersionedExample>


---

## POST /dnd5e/death-save

Roll a death saving throw for an actor

Rolls a D&D 5e death saving throw. It applies the DC 10 CON save, counts the three successes and failures, heals on a natural 20, and gives a double failure on a natural 1.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| clientId | string |  | query | Client ID for the Foundry world |
| advantage | boolean |  | body, query | Roll with advantage |
| createChatMessage | boolean |  | body, query | Whether to post the roll to chat (default: true) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the death saving throw

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/death-save"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"createChatMessage","type":"boolean","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/death-save';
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
      "actorUuid": "Actor.EXAMPLEID0000001"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/death-save?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/death-save'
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
      "actorUuid": "Actor.EXAMPLEID0000001"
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
  const path = '/dnd5e/death-save';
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
        "actorUuid": "Actor.EXAMPLEID0000001"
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
  🔤/dnd5e/death-save🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/death-save🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/death-save">

**Status:** 200

```json
{
  "type": "death-save-result",
  "requestId": "death-save_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "total": 5,
    "formula": "1d20",
    "isCritical": false,
    "isFumble": false,
    "dice": [
      {
        "faces": 20,
        "results": [
          {
            "result": 5,
            "active": true
          }
        ]
      }
    ],
    "result": "5",
    "deathSaves": {
      "success": 0,
      "failure": 1
    }
  }
}
```

</VersionedExample>


---

## POST /dnd5e/modify-experience

Modify the experience points for a specific actor

Adds or removes experience points from an actor.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| amount | number | ✓ | body, query | The amount of experience to add (can be negative) |
| clientId | string |  | query | Client ID for the Foundry world |
| actorUuid | string |  | body, query | UUID of the actor (optional if selected is true) |
| selected | boolean |  | query, body | Whether to get the selected entity |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the experience modification operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/modify-experience"
  parameters={[{"name":"amount","type":"number","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"body"},{"name":"selected","type":"boolean","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/modify-experience';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "amount": 100
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/modify-experience?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","amount":100}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/modify-experience'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "amount": 100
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
  const path = '/dnd5e/modify-experience';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "amount": 100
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
  🔤/dnd5e/modify-experience🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","amount":100}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/modify-experience🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/modify-experience">

**Status:** 200

```json
{
  "type": "modify-experience-result",
  "requestId": "modify-experience_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "oldXp": 0,
    "newXp": 100
  }
}
```

</VersionedExample>


---

## GET /dnd5e/concentration

Check whether an actor holds concentration on a spell

Returns whether a concentration effect is active on the actor. If one is active, it also returns the spell that holds the concentration.

**Required scope:** `dnd5e:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| actorUuid | string |  | body, query | UUID of the actor (optional if selected is true) |
| actorName | string |  | body, query | Name of the actor (optional if actorUuid provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Concentration status with effect details and spell name

### Try It Out

<ApiTester
  method="GET"
  path="/dnd5e/concentration"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"body"},{"name":"actorName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/concentration';
const params = {
  clientId: 'your-client-id',
  actorUuid: 'Actor.EXAMPLEID0000001'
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
curl -X GET 'http://localhost:3010/dnd5e/concentration?clientId=your-client-id&actorUuid=Actor.EXAMPLEID0000001' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/concentration'
params = {
    'clientId': 'your-client-id',
    'actorUuid': 'Actor.EXAMPLEID0000001'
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
  const path = '/dnd5e/concentration';
  const params = {
    clientId: 'your-client-id',
    actorUuid: 'Actor.EXAMPLEID0000001'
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
  🔤/dnd5e/concentration🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤actorUuid=Actor.EXAMPLEID0000001🔤 ➡️ actorUuid
  🔤?🧲clientId🧲&🧲actorUuid🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /dnd5e/concentration🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/dnd5e/concentration">

**Status:** 200

```json
{
  "type": "get-concentration-result",
  "requestId": "get-concentration_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "isConcentrating": false,
    "effect": null,
    "spell": null
  }
}
```

</VersionedExample>


---

## POST /dnd5e/break-concentration

Break the concentration of an actor

Removes the concentration effect from the actor. This ends every spell that needs concentration.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| actorUuid | string |  | body, query | UUID of the actor (optional if selected is true) |
| actorName | string |  | body, query | Name of the actor (optional if actorUuid provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Confirmation that the concentration is broken

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/break-concentration"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"body"},{"name":"actorName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/break-concentration';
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
      "actorUuid": "Actor.EXAMPLEID0000001"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/break-concentration?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/break-concentration'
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
      "actorUuid": "Actor.EXAMPLEID0000001"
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
  const path = '/dnd5e/break-concentration';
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
        "actorUuid": "Actor.EXAMPLEID0000001"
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
  🔤/dnd5e/break-concentration🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/break-concentration🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/break-concentration">

**Status:** 200

```json
{
  "type": "break-concentration-result",
  "requestId": "break-concentration_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "broken": true,
    "removedEffectId": "EXAMPLEID0000002"
  }
}
```

</VersionedExample>


---

## POST /dnd5e/concentration-save

Roll a concentration saving throw

Rolls a Constitution saving throw to keep concentration after damage. The DC is max(10, floor(damage/2)). The endpoint returns the roll result and tells whether the actor kept the concentration or lost it.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| damage | number | ✓ | body, query | Amount of damage taken (used to calculate DC = max(10, floor(damage/2))) |
| clientId | string |  | query | Client ID for the Foundry world |
| actorUuid | string |  | body, query | UUID of the actor (optional if selected is true) |
| actorName | string |  | body, query | Name of the actor (optional if actorUuid provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |
| advantage | boolean |  | body, query | Roll with advantage |
| disadvantage | boolean |  | body, query | Roll with disadvantage |
| bonus | string |  | body, query | Extra bonus formula to add (e.g., "1d4", "+2") |
| createChatMessage | boolean |  | body, query | Whether to post the roll to chat (default: true) |

### Returns

**object** - Roll result and concentration maintained status

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/concentration-save"
  parameters={[{"name":"damage","type":"number","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"body"},{"name":"actorName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"disadvantage","type":"boolean","required":false,"source":"body"},{"name":"bonus","type":"string","required":false,"source":"body"},{"name":"createChatMessage","type":"boolean","required":false,"source":"body"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/concentration-save';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "damage": 15
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/concentration-save?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","damage":15}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/concentration-save'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "damage": 15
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
  const path = '/dnd5e/concentration-save';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "damage": 15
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
  🔤/dnd5e/concentration-save🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","damage":15}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/concentration-save🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/concentration-save">

**Status:** 200

```json
{
  "type": "concentration-save-result",
  "requestId": "concentration-save_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "dc": 10,
    "total": 6,
    "formula": "1d20 + 1",
    "isCritical": false,
    "isFumble": false,
    "dice": [
      {
        "faces": 20,
        "results": [
          {
            "result": 5,
            "active": true
          }
        ]
      }
    ],
    "result": "5 + 1",
    "maintained": false
  }
}
```

</VersionedExample>


---

## POST /dnd5e/equip-item

Equip or unequip an item

Changes the equipped status of an item in the inventory of an actor.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| equipped | boolean | ✓ | body, query | Whether the item should be equipped (true) or unequipped (false) |
| clientId | string |  | query | Client ID for the Foundry world |
| actorUuid | string |  | body, query | UUID of the actor (optional if selected is true) |
| actorName | string |  | body, query | Name of the actor (optional if actorUuid provided) |
| itemUuid | string |  | body, query | UUID of the item (optional if itemName provided) |
| itemName | string |  | body, query | Name of the item (optional if itemUuid provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Updated equipment status

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/equip-item"
  parameters={[{"name":"equipped","type":"boolean","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"body"},{"name":"actorName","type":"string","required":false,"source":"body"},{"name":"itemUuid","type":"string","required":false,"source":"body"},{"name":"itemName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/equip-item';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "itemName": "Common Clothes",
      "equipped": true
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/equip-item?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","itemName":"Common Clothes","equipped":true}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/equip-item'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "itemName": "Common Clothes",
      "equipped": True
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
  const path = '/dnd5e/equip-item';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "itemName": "Common Clothes",
        "equipped": true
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
  🔤/dnd5e/equip-item🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","itemName":"Common Clothes","equipped":true}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/equip-item🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/equip-item">

**Status:** 200

```json
{
  "type": "equip-item-result",
  "requestId": "equip-item_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "itemUuid": "Actor.EXAMPLEID0000001.Item.EXAMPLEID0000002",
    "itemName": "Common Clothes",
    "equipped": true
  }
}
```

</VersionedExample>


---

## POST /dnd5e/attune-item

Attune or unattune an item

Changes the attunement status of a magic item in the inventory of an actor.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| attuned | boolean | ✓ | body, query | Whether the item should be attuned (true) or unattuned (false) |
| clientId | string |  | query | Client ID for the Foundry world |
| actorUuid | string |  | body, query | UUID of the actor (optional if selected is true) |
| actorName | string |  | body, query | Name of the actor (optional if actorUuid provided) |
| itemUuid | string |  | body, query | UUID of the item (optional if itemName provided) |
| itemName | string |  | body, query | Name of the item (optional if itemUuid provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Updated attunement status

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/attune-item"
  parameters={[{"name":"attuned","type":"boolean","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"body"},{"name":"actorName","type":"string","required":false,"source":"body"},{"name":"itemUuid","type":"string","required":false,"source":"body"},{"name":"itemName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/attune-item';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "itemName": "Common Clothes",
      "attuned": true
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/attune-item?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","itemName":"Common Clothes","attuned":true}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/attune-item'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "itemName": "Common Clothes",
      "attuned": True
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
  const path = '/dnd5e/attune-item';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "itemName": "Common Clothes",
        "attuned": true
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
  🔤/dnd5e/attune-item🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","itemName":"Common Clothes","attuned":true}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/attune-item🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/attune-item">

**Status:** 200

```json
{
  "type": "attune-item-result",
  "requestId": "attune-item_1735689600000_1-0a1b2c3d",
  "data": {
    "actorUuid": "Actor.EXAMPLEID0000001",
    "itemUuid": "Actor.EXAMPLEID0000001.Item.EXAMPLEID0000002",
    "itemName": "Common Clothes",
    "attuned": true
  }
}
```

</VersionedExample>


---

## POST /dnd5e/transfer-currency

Transfer currency between actors

Moves currency from one actor to another. The endpoint makes sure that the source actor has enough funds before the transfer.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| currency | object | ✓ | body, query | Currency amounts to transfer, e.g. pp, gp, ep, sp, cp denomination keys with numeric values |
| clientId | string |  | query | Client ID for the Foundry world |
| sourceActorUuid | string |  | body, query | UUID of the source actor (optional if sourceActorName provided) |
| sourceActorName | string |  | body, query | Name of the source actor |
| targetActorUuid | string |  | body, query | UUID of the target actor (optional if targetActorName provided) |
| targetActorName | string |  | body, query | Name of the target actor |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Transfer result with updated balances

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/transfer-currency"
  parameters={[{"name":"currency","type":"object","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"sourceActorUuid","type":"string","required":false,"source":"body"},{"name":"sourceActorName","type":"string","required":false,"source":"body"},{"name":"targetActorUuid","type":"string","required":false,"source":"body"},{"name":"targetActorName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/transfer-currency';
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
      "sourceActorUuid": "Actor.EXAMPLEID0000001",
      "targetActorUuid": "Actor.EXAMPLEID0000002",
      "currency": {
        "gp": 1
      }
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/transfer-currency?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"sourceActorUuid":"Actor.EXAMPLEID0000001","targetActorUuid":"Actor.EXAMPLEID0000002","currency":{"gp":1}}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/transfer-currency'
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
      "sourceActorUuid": "Actor.EXAMPLEID0000001",
      "targetActorUuid": "Actor.EXAMPLEID0000002",
      "currency": {
        "gp": 1
      }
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
  const path = '/dnd5e/transfer-currency';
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
        "sourceActorUuid": "Actor.EXAMPLEID0000001",
        "targetActorUuid": "Actor.EXAMPLEID0000002",
        "currency": {
          "gp": 1
        }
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
  🔤/dnd5e/transfer-currency🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"sourceActorUuid":"Actor.EXAMPLEID0000001","targetActorUuid":"Actor.EXAMPLEID0000002","currency":{"gp":1}}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/transfer-currency🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/transfer-currency">

**Status:** 200

```json
{
  "type": "transfer-currency-result",
  "requestId": "transfer-currency_1735689600000_1-0a1b2c3d",
  "data": {
    "sourceActorUuid": "Actor.EXAMPLEID0000001",
    "targetActorUuid": "Actor.EXAMPLEID0000002",
    "transferred": {
      "gp": 1
    },
    "sourceBalance": {
      "pp": 0,
      "gp": 114,
      "ep": 0,
      "sp": 0,
      "cp": 0
    },
    "targetBalance": {
      "pp": 0,
      "gp": 16,
      "ep": 0,
      "sp": 0,
      "cp": 0
    }
  }
}
```

</VersionedExample>


---

## POST /dnd5e/modify-currency

Modify currency balance for a single actor (delta-based, not a transfer between actors)

Adds currency to the wallet of an actor, or removes it. Use a negative amount to remove currency.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| currency | string | ✓ | body, query | Currency denomination to modify (pp, gp, ep, sp, cp) |
| amount | number | ✓ | body, query | Amount to add (positive) or remove (negative) |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the currency modification

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/modify-currency"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"currency","type":"string","required":true,"source":"body"},{"name":"amount","type":"number","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## POST /dnd5e/prepare-spell

Prepare or unprepare a spell for an actor

Toggles the prepared state of a spell. This applies only to a spellcaster class that prepares spells.

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| spellName | string | ✓ | body, query | Name of the spell to prepare or unprepare |
| prepared | boolean | ✓ | body, query | True to prepare the spell, false to unprepare it |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the prepare spell operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/prepare-spell"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"spellName","type":"string","required":true,"source":"body"},{"name":"prepared","type":"boolean","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

---

## POST /dnd5e/use-ability

Use an ability

Activates a specific ability for an actor, optionally targeting another entity

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| clientId | string |  | query | Client ID for the Foundry world |
| abilityUuid | string |  | body, query | The UUID of the specific ability (optional if abilityName provided) |
| abilityName | string |  | body, query | The name of the ability if UUID not provided (optional if abilityUuid provided) |
| targetUuid | string |  | body, query | The UUID of the target for the ability (optional) |
| targetName | string |  | body, query | The name of the target if UUID not provided (optional) |
| advantage | boolean |  | body, query | Roll the ability's d20 (attack or check) with advantage |
| disadvantage | boolean |  | body, query | Roll the ability's d20 (attack or check) with disadvantage |
| bonus | string |  | body, query | Extra bonus formula added to the ability's d20 roll (e.g., "1d4", "+2") |
| placeTemplate | object |  | body, query | Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: \{"x": 1500, "y": 900, "direction": 270\}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document. |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the use ability operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/use-ability"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"abilityUuid","type":"string","required":false,"source":"body"},{"name":"abilityName","type":"string","required":false,"source":"body"},{"name":"targetUuid","type":"string","required":false,"source":"body"},{"name":"targetName","type":"string","required":false,"source":"body"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"disadvantage","type":"boolean","required":false,"source":"body"},{"name":"bonus","type":"string","required":false,"source":"body"},{"name":"placeTemplate","type":"object","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/use-ability';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "abilityName": "Holy Symbol"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/use-ability?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","abilityName":"Holy Symbol"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/use-ability'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "abilityName": "Holy Symbol"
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
  const path = '/dnd5e/use-ability';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "abilityName": "Holy Symbol"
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
  🔤/dnd5e/use-ability🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","abilityName":"Holy Symbol"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/use-ability🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/use-ability">

**Status:** 200

```json
{
  "type": "use-ability-result",
  "requestId": "use-ability_1735689600000_1-0a1b2c3d",
  "data": {
    "uuid": "Actor.EXAMPLEID0000001",
    "ability": "Holy Symbol"
  }
}
```

</VersionedExample>


---

## POST /dnd5e/use-feature

Use a feature

Activates a specific feature for an actor, optionally targeting another entity

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| clientId | string |  | query | Client ID for the Foundry world |
| abilityUuid | string |  | body, query | The UUID of the specific ability (optional if abilityName provided) |
| abilityName | string |  | body, query | The name of the ability if UUID not provided (optional if abilityUuid provided) |
| targetUuid | string |  | body, query | The UUID of the target for the ability (optional) |
| targetName | string |  | body, query | The name of the target if UUID not provided (optional) |
| advantage | boolean |  | body, query | Roll the ability's d20 (attack or check) with advantage |
| disadvantage | boolean |  | body, query | Roll the ability's d20 (attack or check) with disadvantage |
| bonus | string |  | body, query | Extra bonus formula added to the ability's d20 roll (e.g., "1d4", "+2") |
| placeTemplate | object |  | body, query | Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: \{"x": 1500, "y": 900, "direction": 270\}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document. |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the use feature operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/use-feature"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"abilityUuid","type":"string","required":false,"source":"body"},{"name":"abilityName","type":"string","required":false,"source":"body"},{"name":"targetUuid","type":"string","required":false,"source":"body"},{"name":"targetName","type":"string","required":false,"source":"body"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"disadvantage","type":"boolean","required":false,"source":"body"},{"name":"bonus","type":"string","required":false,"source":"body"},{"name":"placeTemplate","type":"object","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/use-feature';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "abilityName": "Breath Weapon - White"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/use-feature?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","abilityName":"Breath Weapon - White"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/use-feature'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "abilityName": "Breath Weapon - White"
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
  const path = '/dnd5e/use-feature';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "abilityName": "Breath Weapon - White"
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
  🔤/dnd5e/use-feature🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","abilityName":"Breath Weapon - White"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/use-feature🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/use-feature">

**Status:** 200

```json
{
  "type": "use-feature-result",
  "requestId": "use-feature_1735689600000_1-0a1b2c3d",
  "data": {
    "uuid": "Actor.EXAMPLEID0000001",
    "ability": "Breath Weapon - White"
  }
}
```

</VersionedExample>


---

## POST /dnd5e/use-spell

Use a spell

Casts a specific spell for an actor, optionally targeting another entity

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| clientId | string |  | query | Client ID for the Foundry world |
| abilityUuid | string |  | body, query | The UUID of the specific ability (optional if abilityName provided) |
| abilityName | string |  | body, query | The name of the ability if UUID not provided (optional if abilityUuid provided) |
| targetUuid | string |  | body, query | The UUID of the target for the ability (optional) |
| targetName | string |  | body, query | The name of the target if UUID not provided (optional) |
| advantage | boolean |  | body, query | Roll the ability's d20 (attack or check) with advantage |
| disadvantage | boolean |  | body, query | Roll the ability's d20 (attack or check) with disadvantage |
| bonus | string |  | body, query | Extra bonus formula added to the ability's d20 roll (e.g., "1d4", "+2") |
| placeTemplate | object |  | body, query | Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: \{"x": 1500, "y": 900, "direction": 270\}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document. |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the use spell operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/use-spell"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"abilityUuid","type":"string","required":false,"source":"body"},{"name":"abilityName","type":"string","required":false,"source":"body"},{"name":"targetUuid","type":"string","required":false,"source":"body"},{"name":"targetName","type":"string","required":false,"source":"body"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"disadvantage","type":"boolean","required":false,"source":"body"},{"name":"bonus","type":"string","required":false,"source":"body"},{"name":"placeTemplate","type":"object","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/use-spell';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "abilityName": "test-polymorph"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/use-spell?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","abilityName":"test-polymorph"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/use-spell'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "abilityName": "test-polymorph"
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
  const path = '/dnd5e/use-spell';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "abilityName": "test-polymorph"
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
  🔤/dnd5e/use-spell🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","abilityName":"test-polymorph"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/use-spell🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/use-spell">

**Status:** 200

```json
{
  "type": "use-spell-result",
  "requestId": "use-spell_1735689600000_1-0a1b2c3d",
  "data": {
    "uuid": "Actor.EXAMPLEID0000001",
    "ability": "test-polymorph"
  }
}
```

</VersionedExample>


---

## POST /dnd5e/use-item

Use an item

Uses a specific item for an actor, optionally targeting another entity

**Required scope:** `dnd5e:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| actorUuid | string | ✓ | body, query | UUID of the actor |
| clientId | string |  | query | Client ID for the Foundry world |
| abilityUuid | string |  | body, query | The UUID of the specific ability (optional if abilityName provided) |
| abilityName | string |  | body, query | The name of the ability if UUID not provided (optional if abilityUuid provided) |
| targetUuid | string |  | body, query | The UUID of the target for the ability (optional) |
| targetName | string |  | body, query | The name of the target if UUID not provided (optional) |
| advantage | boolean |  | body, query | Roll the ability's d20 (attack or check) with advantage |
| disadvantage | boolean |  | body, query | Roll the ability's d20 (attack or check) with disadvantage |
| bonus | string |  | body, query | Extra bonus formula added to the ability's d20 roll (e.g., "1d4", "+2") |
| placeTemplate | object |  | body, query | Puts the measured template of the ability on the active scene. Give x and y as scene pixel coordinates. The optional direction, angle, distance, width, elevation and hidden fields replace the values D&D 5e calculates. Example: \{"x": 1500, "y": 900, "direction": 270\}. The response then holds a templates array with the uuid and id of each template. Omit this parameter to place no template. This parameter also needs the canvas:write scope, because a measured template is a canvas document. |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Result of the use item operation

### Try It Out

<ApiTester
  method="POST"
  path="/dnd5e/use-item"
  parameters={[{"name":"actorUuid","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"abilityUuid","type":"string","required":false,"source":"body"},{"name":"abilityName","type":"string","required":false,"source":"body"},{"name":"targetUuid","type":"string","required":false,"source":"body"},{"name":"targetName","type":"string","required":false,"source":"body"},{"name":"advantage","type":"boolean","required":false,"source":"body"},{"name":"disadvantage","type":"boolean","required":false,"source":"body"},{"name":"bonus","type":"string","required":false,"source":"body"},{"name":"placeTemplate","type":"object","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/dnd5e/use-item';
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "abilityName": "Waterskin"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/dnd5e/use-item?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"actorUuid":"Actor.EXAMPLEID0000001","abilityName":"Waterskin"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/dnd5e/use-item'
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
      "actorUuid": "Actor.EXAMPLEID0000001",
      "abilityName": "Waterskin"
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
  const path = '/dnd5e/use-item';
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
        "actorUuid": "Actor.EXAMPLEID0000001",
        "abilityName": "Waterskin"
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
  🔤/dnd5e/use-item🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"actorUuid":"Actor.EXAMPLEID0000001","abilityName":"Waterskin"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /dnd5e/use-item🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/dnd5e/use-item">

**Status:** 200

```json
{
  "type": "use-item-result",
  "requestId": "use-item_1735689600000_1-0a1b2c3d",
  "data": {
    "uuid": "Actor.EXAMPLEID0000001",
    "ability": "Waterskin"
  }
}
```

</VersionedExample>


