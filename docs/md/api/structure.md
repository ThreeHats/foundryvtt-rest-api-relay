---
tag: structure
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Structure

## GET /structure

Get the structure of the Foundry world

Returns the folder and compendium structure of the specified Foundry world.

**Required scope:** `structure:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| includeEntityData | boolean |  | query | Whether to include full entity data or just UUIDs and names |
| path | string |  | query | Path to read structure from (null = root) |
| recursive | boolean |  | query | Whether to read down the folder tree |
| recursiveDepth | number |  | query | Depth to recurse into folders (default 5) |
| types | string |  | query | Types to return (Scene/Actor/Item/JournalEntry/RollTable/Cards/Macro/Playlist), can be comma-separated or JSON array |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The folder and compendium structure

### Try It Out

<ApiTester
  method="GET"
  path="/structure"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"includeEntityData","type":"boolean","required":false,"source":"query"},{"name":"path","type":"string","required":false,"source":"query"},{"name":"recursive","type":"boolean","required":false,"source":"query"},{"name":"recursiveDepth","type":"number","required":false,"source":"query"},{"name":"types","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/structure';
const params = {
  clientId: 'your-client-id',
  includeEntityData: 'true',
  recursive: 'true',
  types: 'Scene'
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
curl -X GET 'http://localhost:3010/structure?clientId=your-client-id&includeEntityData=true&recursive=true&types=Scene' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/structure'
params = {
    'clientId': 'your-client-id',
    'includeEntityData': 'true',
    'recursive': 'true',
    'types': 'Scene'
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
  const path = '/structure';
  const params = {
    clientId: 'your-client-id',
    includeEntityData: 'true',
    recursive: 'true',
    types: 'Scene'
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
  🔤/structure🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤includeEntityData=true🔤 ➡️ includeEntityData
  🔤recursive=true🔤 ➡️ recursive
  🔤types=Scene🔤 ➡️ types
  🔤?🧲clientId🧲&🧲includeEntityData🧲&🧲recursive🧲&🧲types🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /structure🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/structure">

**Status:** 200

```json
{
  "type": "structure-result",
  "requestId": "structure_1735689600000_1-0a1b2c3d",
  "data": {
    "folders": {
      "test-folder": {
        "id": "EXAMPLEID0000001",
        "uuid": "Folder.EXAMPLEID0000001",
        "type": "Scene"
      }
    },
    "entities": {
      "scenes": [
        {
          "_id": "EXAMPLEID0000002",
          "name": "Foundry Virtual Tabletop",
          "active": false,
          "navigation": true,
          "navOrder": 0,
          "navName": "",
          "background": {
            "src": "nue/defaultscene/fvtt-background.webp",
            "anchorX": 0,
            "anchorY": 0,
            "offsetX": 0,
            "offsetY": 0,
            "fit": "fill",
            "scaleX": 1,
            "scaleY": 1,
            "rotation": 0,
            "tint": "#ffffff",
            "alphaThreshold": 0
          },
          "foreground": null,
          "foregroundElevation": 4,
          "thumb": "nue/defaultscene/thumb.webp",
          "width": 3840,
          "height": 1920,
          "padding": 0,
          "initial": {
            "x": null,
            "y": null,
            "scale": null
          },
          "backgroundColor": "#25070d",
          "grid": {
            "type": 0,
            "size": 100,
            "style": "solidLines",
            "thickness": 1,
            "color": "#3f51b5",
            "alpha": 0.2,
            "distance": 1,
            "units": ""
          },
          "tokenVision": false,
          "fog": {
            "exploration": false,
            "reset": 1735689607000,
            "overlay": null,
            "colors": {
              "explored": null,
              "unexplored": null
            }
          },
          "environment": {
            "darknessLevel": 0,
            "darknessLock": false,
            "globalLight": {
              "enabled": false,
              "alpha": 0.5,
              "bright": false,
              "color": null,
              "coloration": 1,
              "luminosity": 0,
              "saturation": 0,
              "contrast": 0,
              "shadows": 0,
              "darkness": {
                "min": 0,
                "max": 1
              }
            },
            "cycle": true,
            "base": {
              "hue": 0,
              "intensity": 0,
              "luminosity": 0,
              "saturation": 0,
              "shadows": 0
            },
            "dark": {
              "hue": 0.7138888888888889,
              "intensity": 0,
              "luminosity": -0.25,
              "saturation": 0,
              "shadows": 0
            }
          },
          "drawings": [],
          "tokens": [],
          "lights": [
            {
              "_id": "EXAMPLEID0000003",
              "x": 656,
              "y": 1473,
              "elevation": 0,
              "rotation": 0,
              "walls": true,
              "vision": false,
              "config": {
                "negative": false,
                "priority": 0,
                "alpha": 0.5,
                "angle": 360,
                "bright": 4.27,
                "color": "#3f51b5",
                "coloration": 1,
                "dim": 8.54,
                "attenuation": 0.5,
                "luminosity": 0,
                "saturation": 0,
                "contrast": 0,
                "shadows": 0,
                "animation": {
                  "type": "fog",
                  "speed": 2,
                  "intensity": 5,
                  "reverse": false
                },
                "darkness": {
                  "min": 0,
                  "max": 1
                }
              },
              "hidden": false,
              "flags": {}
            },
            {
              "_id": "EXAMPLEID0000004",
              "x": 1826,
              "y": 1891,
              "elevation": 0,
              "rotation": 0,
              "walls": true,
              "vision": false,
              "config": {
                "negative": false,
                "priority": 0,
                "alpha": 0.5,
                "angle": 360,
                "bright": 4.27,
                "color": "#3f51b5",
                "coloration": 1,
                "dim": 8.54,
                "attenuation": 0.5,
                "luminosity": 0,
                "saturation": 0,
                "contrast": 0,
                "shadows": 0,
                "animation": {
                  "type": "fog",
                  "speed": 2,
                  "intensity": 5,
                  "reverse": false
                },
                "darkness": {
                  "min": 0,
                  "max": 1
                }
              },
              "hidden": false,
              "flags": {}
            },
            {
              "_id": "EXAMPLEID0000005",
              "x": 3057,
              "y": 1439,
              "elevation": 0,
              "rotation": 0,
              "walls": true,
              "vision": false,
              "config": {
                "negative": false,
                "priority": 0,
                "alpha": 0.5,
                "angle": 360,
                "bright": 4.27,
                "color": "#3f51b5",
                "coloration": 1,
                "dim": 8.54,
                "attenuation": 0.5,
                "luminosity": 0,
                "saturation": 0,
                "contrast": 0,
                "shadows": 0,
                "animation": {
                  "type": "fog",
                  "speed": 2,
                  "intensity": 5,
                  "reverse": false
                },
                "darkness": {
                  "min": 0,
                  "max": 1
                }
              },
              "hidden": false,
              "flags": {}
            },
            {
              "_id": "EXAMPLEID0000006",
              "x": 2824,
              "y": 772,
              "elevation": 0,
              "rotation": 0,
              "walls": true,
              "vision": false,
              "config": {
                "negative": false,
                "priority": 0,
                "alpha": 0.5,
                "angle": 360,
                "bright": 0.26,
                "color": "#3f51b5",
                "coloration": 1,
                "dim": 0.53,
                "attenuation": 0.5,
                "luminosity": 0.5,
                "saturation": 0,
                "contrast": 0,
                "shadows": 0,
                "animation": {
                  "type": "torch",
                  "speed": 5,
                  "intensity": 5,
                  "reverse": false
                },
                "darkness": {
                  "min": 0,
                  "max": 1
                }
              },
              "hidden": false,
              "flags": {}
            },
            {
              "_id": "EXAMPLEID0000007",
              "x": 2822,
              "y": 777,
              "elevation": 0,
              "rotation": 179,
              "walls": true,
              "vision": false,
              "config": {
                "negative": false,
                "priority": 0,
                "alpha": 0.65,
                "angle": 30,
                "bright": 5,
                "color": "#3f51b5",
                "coloration": 1,
                "dim": 5,
                "attenuation": 0.7,
                "luminosity": 0.3,
                "saturation": 0,
                "contrast": 0,
                "shadows": 0,
                "animation": {
                  "type": "sunburst",
                  "speed": 1,
                  "intensity": 7,
                  "reverse": false
                },
                "darkness": {
                  "min": 0,
                  "max": 1
                }
              },
              "hidden": false,
              "flags": {}
            }
          ],
          "notes": [],
          "sounds": [],
          "regions": [],
          "templates": [],
          "tiles": [
            {
              "_id": "EXAMPLEID0000008",
              "texture": {
                "src": "nue/defaultscene/fvtt-logo.webp",
                "anchorX": 0.5,
                "anchorY": 0.5,
                "offsetX": 0,
                "offsetY": 0,
                "fit": "fill",
                "scaleX": 1,
                "scaleY": 1,
                "rotation": 0,
                "tint": "#ffffff",
                "alphaThreshold": 0.75
              },
              "width": 800,
              "height": 800,
              "x": 1520,
              "y": 480,
              "elevation": 0,
              "sort": 100,
              "rotation": 0,
              "alpha": 1,
              "hidden": false,
              "locked": false,
              "restrictions": {
                "light": false,
                "weather": false
              },
              "occlusion": {
                "mode": 1,
                "alpha": 0
              },
              "video": {
                "loop": true,
                "autoplay": true,
                "volume": 0
              },
              "flags": {}
            }
          ],
          "walls": [],
          "playlist": null,
          "playlistSound": null,
          "journal": null,
          "journalEntryPage": null,
          "weather": "",
          "folder": null,
          "sort": 0,
          "ownership": {
            "EXAMPLEID0000009": 3,
            "default": 0
          },
          "flags": {},
          "_stats": {
            "coreVersion": "12.343",
            "systemId": "dnd5e",
            "systemVersion": "4.4.4",
            "createdTime": 1735689653000,
            "modifiedTime": 1735689606000,
            "lastModifiedBy": "EXAMPLEID0000009",
            "compendiumSource": null,
            "duplicateSource": null
          }
        },
        {
          "_id": "EXAMPLEID0000010",
          "name": "test-scene-updated",
          "active": true,
          "navigation": true,
          "navOrder": 0,
          "navName": "",
          "background": {
            "src": null,
            "anchorX": 0,
            "anchorY": 0,
            "offsetX": 0,
            "offsetY": 0,
            "fit": "fill",
            "scaleX": 1,
            "scaleY": 1,
            "rotation": 0,
            "tint": "#ffffff",
            "alphaThreshold": 0
          },
          "foreground": null,
          "foregroundElevation": 20,
          "thumb": null,
          "width": 1000,
          "height": 1000,
          "padding": 0.25,
          "initial": {
            "x": null,
            "y": null,
            "scale": 0.5
          },
          "backgroundColor": "#999999",
          "grid": {
            "type": 1,
            "size": 100,
            "style": "solidLines",
            "thickness": 1,
            "color": "#3f51b5",
            "alpha": 0.2,
            "distance": 5,
            "units": "ft"
          },
          "tokenVision": true,
          "fog": {
            "exploration": true,
            "overlay": null,
            "colors": {
              "explored": null,
              "unexplored": null
            }
          },
          "environment": {
            "darknessLevel": 0,
            "darknessLock": false,
            "globalLight": {
              "enabled": false,
              "alpha": 0.5,
              "bright": false,
              "color": null,
              "coloration": 1,
              "luminosity": 0,
              "saturation": 0,
              "contrast": 0,
              "shadows": 0,
              "darkness": {
                "min": 0,
                "max": 1
              }
            },
            "cycle": true,
            "base": {
              "hue": 0,
              "intensity": 0,
              "luminosity": 0,
              "saturation": 0,
              "shadows": 0
            },
            "dark": {
              "hue": 0.7138888888888889,
              "intensity": 0,
              "luminosity": -0.25,
              "saturation": 0,
              "shadows": 0
            }
          },
          "drawings": [],
          "tokens": [
            {
              "_id": "EXAMPLEID0000011",
              "name": "Updated Test Actor",
              "displayName": 0,
              "actorId": "EXAMPLEID0000012",
              "actorLink": false,
              "delta": {
                "_id": "EXAMPLEID0000013",
                "type": "character",
                "system": {},
                "items": [
                  {
                    "_id": "EXAMPLEID0000014",
                    "name": "Holy Symbol",
                    "type": "loot",
                    "img": "icons/commodities/treasure/broach-jewel-gold-blue.webp",
                    "system": {
                      "description": {
                        "value": "<p>This talisman serves as a spellcasting focus, helping the practitioner to channel arcane, primal, or divine energies.</p><p><strong>Spellcasting Focus. </strong>An arcane focus is a special item designed to channel the power of arcane spells. A sorcerer, warlock, or wizard can use such an item as a spellcasting focus, using it in place of any material component which does not list a cost.</p>",
                        "chat": ""
                      },
                      "identifier": "holy-symbol",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 3,
                        "units": "lb"
                      },
                      "price": {
                        "value": 20,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "properties": [],
                      "type": {
                        "value": "",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": null,
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000015",
                    "name": "Priest",
                    "type": "background",
                    "img": "icons/sundries/documents/document-torn-diagram-tan.webp",
                    "system": {
                      "description": {
                        "value": "<ul><li><strong>Skill Proficiencies:</strong> Insight, Religion</li><li><strong>Languages:</strong> Two of your choice</li><li><strong>Equipment:</strong> A holy symbol, 5 sticks of incense, prayer book, vestments, a set of common clothes, and a pouch containing 15 gp.</li></ul>",
                        "chat": ""
                      },
                      "identifier": "priest",
                      "source": {
                        "book": "",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "startingEquipment": [],
                      "advancement": []
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": null,
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000016",
                    "name": "Dragonborn",
                    "type": "race",
                    "img": "icons/creatures/eyes/lizard-single-slit-green.webp",
                    "system": {
                      "description": {
                        "value": "<p>Your draconic heritage manifests in a variety of traits you share with other dragonborn.</p><p><em><strong>Ability Score Increase.</strong></em> Your Strength score increases by 2, and your Charisma score increases by 1.</p><p><em><strong>Age.</strong></em> Young dragonborn grow quickly. They walk hours after hatching, attain the size and development of a 10-­year-­old human child by the age of 3, and reach adulthood by 15. They live to be around 80.</p><p><em><strong>Alignment.</strong></em> Dragonborn tend to extremes, making a conscious choice for one side or the other in the cosmic war between good and evil. Most dragonborn are good, but those who side with evil can be terrible villains.</p><p><em><strong>Size.</strong></em> Dragonborn are taller and heavier than humans, standing well over 6 feet tall and averaging almost 250 pounds. Your size is Medium.</p><p><em><strong>Speed.</strong></em> Your base walking speed is 30 feet.</p><table><caption>Draconic Ancestry</caption><thead><tr><td>Dragon</td><td>Damage Type</td><td>Breath Weapon</td></tr></thead><tbody><tr><td>Black</td><td>Acid</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Blue</td><td>Lightning</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Brass</td><td>Fire</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Bronze</td><td>Lightning</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Copper</td><td>Acid</td><td>5 by 30 ft. line (Dex. save)</td></tr><tr><td>Gold</td><td>Fire</td><td>15 ft. cone (Dex. save)</td></tr><tr><td>Green</td><td>Poison</td><td>15 ft. cone (Con. save)</td></tr><tr><td>Red</td><td>Fire</td><td>15 ft. cone (Dex. save)</td></tr><tr><td>Silver</td><td>Cold</td><td>15 ft. cone (Con. save)</td></tr><tr><td>White</td><td>Cold</td><td>15 ft. cone (Con. save)</td></tr></tbody></table><p><em><strong>Draconic Ancestry.</strong></em> You have draconic ancestry. Choose one type of dragon from the Draconic Ancestry table. Your breath weapon and damage resistance are determined by the dragon type, as shown in the table.</p><p><em><strong>Breath Weapon.</strong></em> You can use your action to exhale destructive energy. Your draconic ancestry determines the size, shape, and damage type of the exhalation.</p><p>When you use your breath weapon, each creature in the area of the exhalation must make a saving throw, the type of which is determined by your draconic ancestry. The DC for this saving throw equals 8 + your Constitution modifier + your proficiency bonus. A creature takes 2d6 damage on a failed save, and half as much damage on a successful one. The damage increases to 3d6 at 6th level, 4d6 at 11th level, and 5d6 at 16th level.</p><p>After you use your breath weapon, you can't use it again until you complete a short or long rest.</p><p><em><strong>Damage Resistance.</strong></em> You have resistance to the damage type associated with your draconic ancestry.</p><p><em><strong>Languages.</strong></em> You can speak, read, and write Common and Draconic. Draconic is thought to be one of the oldest languages and is often used in the study of magic. The language sounds harsh to most other creatures and includes numerous hard consonants and sibilants.</p>",
                        "chat": ""
                      },
                      "identifier": "dragonborn",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "advancement": [
                        {
                          "_id": "EXAMPLEID0000017",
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
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000018"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000019"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000020"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000021"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000022"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000023"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000024"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000025"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000026"
                              },
                              {
                                "uuid": "Compendium.dnd5e.races.EXAMPLEID0000027"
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
                                "EXAMPLEID0000033": "Compendium.dnd5e.races.Item.EXAMPLEID0000027"
                              }
                            },
                            "replaced": {}
                          }
                        },
                        {
                          "_id": "EXAMPLEID0000028",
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
                          "_id": "EXAMPLEID0000029",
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
                          "_id": "EXAMPLEID0000030",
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
                          "_id": "EXAMPLEID0000031",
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
                          "_id": "EXAMPLEID0000032",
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
                      "movement": {
                        "burrow": null,
                        "climb": null,
                        "fly": null,
                        "swim": null,
                        "walk": 30,
                        "units": "ft",
                        "hover": false
                      },
                      "senses": {
                        "darkvision": null,
                        "blindsight": null,
                        "tremorsense": null,
                        "truesight": null,
                        "units": "ft",
                        "special": ""
                      },
                      "type": {
                        "value": "humanoid",
                        "subtype": "Dragonborn",
                        "custom": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.races.Item.EXAMPLEID0000139",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000033",
                    "name": "Breath Weapon - White",
                    "type": "feat",
                    "img": "icons/magic/water/projectile-icecicle.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": 1,
                        "recovery": [
                          {
                            "period": "sr",
                            "type": "recoverAll"
                          }
                        ]
                      },
                      "description": {
                        "value": "<p>You can use your action to exhale destructive energy. Your draconic ancestry determines the size, shape, and damage type of the exhalation.</p><p>When you use your breath weapon, each creature in the area of the exhalation must make a Constitution saving throw, the type of which is determined by your draconic ancestry. The DC for this saving throw equals 8 + your Constitution modifier + your proficiency bonus. A creature takes 2d6 cold damage on a failed save, and half as much damage on a successful one. The damage increases to 3d6 at 6th level, 4d6 at 11th level, and 5d6 at 16th level.</p><p>After you use your breath weapon, you can't use it again until you complete a short or long rest.</p>",
                        "chat": ""
                      },
                      "identifier": "breath-weapon-white",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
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
                      "requirements": "White Dragonborn",
                      "type": {
                        "value": "race",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "dnd5e": {
                        "advancementOrigin": "EXAMPLEID0000016.EXAMPLEID0000017",
                        "riders": {
                          "activity": [],
                          "effect": []
                        },
                        "sourceId": "Compendium.dnd5e.races.Item.EXAMPLEID0000027"
                      },
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.races.Item.EXAMPLEID0000027",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000035",
                    "name": "Cleric",
                    "type": "class",
                    "img": "icons/magic/life/ankh-gold-blue.webp",
                    "system": {
                      "description": {
                        "value": "<p>As a cleric, you gain the following class features.</p><h3>Hit Points</h3><p><strong>Hit Dice:</strong> 1d8 per cleric level<br /><strong>Hit Points at 1st Level:</strong> 8 + your Constitution modifier<br /><strong>Hit Points at Higher Levels:</strong> 1d8 (or 5) + your Constitution modifier per cleric level after 1st</p><h3>Proficiencies</h3><p><strong>Armor:</strong> Light armor, medium armor, shields<br /><strong>Weapons:</strong> Simple weapons<br /><strong>Tools:</strong> None<br /><strong>Saving Throws:</strong> Wisdom, Charisma<br /><strong>Skills:</strong> Choose two from History, Insight, Medicine, Persuasion, and Religion</p><h1>Cleric Advancement</h1><table><thead><tr><td>Level</td><td>Proficiency Bonus</td><td>Features</td></tr></thead><tbody><tr><td>1st</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000060]{Spellcasting} , @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000061]{Divine Domain}</td></tr><tr><td>2nd</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000063]{Channel Divinity (1/rest)}, Divine Domain feature</td></tr><tr><td>3rd</td><td>+2</td><td>2nd Level Spell Slot</td></tr><tr><td>4th</td><td>+2</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000140]{Ability Score Improvement}</td></tr><tr><td>5th</td><td>+3</td><td>3rd Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000066]{Destroy Undead (CR 1/2)}</td></tr><tr><td>6th</td><td>+3</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000063]{Channel Divinity (2/rest)}, Divine Domain feature</td></tr><tr><td>7th</td><td>+3</td><td>4th Level Spell Slot</td></tr><tr><td>8th</td><td>+3</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000140]{ASI}, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000066]{Destroy Undead (CR 1)}, Divine Domain feature</td></tr><tr><td>9th</td><td>+4</td><td>5th Level Spell Slot</td></tr><tr><td>10th</td><td>+4</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000068]{Divine Intervention}</td></tr><tr><td>11th</td><td>+4</td><td>6th Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000066]{Destroy Undead (CR 2)}</td></tr><tr><td>12th</td><td>+4</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000140]{Ability Score Improvement}</td></tr><tr><td>13th</td><td>+5</td><td>7th Level Spell Slot</td></tr><tr><td>14th</td><td>+5</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000066]{Destroy Undead (CR 3)}</td></tr><tr><td>15th</td><td>+5</td><td>8th Level Spell Slot</td></tr><tr><td>16th</td><td>+5</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000140]{Ability Score Improvement}</td></tr><tr><td>17th</td><td>+6</td><td>9th Level Spell Slot, @UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000066]{Destroy Undead (CR 4)}, Divine Domain feature</td></tr><tr><td>18th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000063]{Channel Divinity (3/rest)}</td></tr><tr><td>19th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000140]{Ability Score Improvement}</td></tr><tr><td>20th</td><td>+6</td><td>@UUID[Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000068]{Divine Intervention (Automatic Success)}</td></tr></tbody></table><h1>Divine Domains</h1><p>@UUID[Compendium.dnd5e.subclasses.Item.EXAMPLEID0000141]{Life Domain}</p>",
                        "chat": ""
                      },
                      "identifier": "cleric",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "startingEquipment": [
                        {
                          "_id": "EXAMPLEID0000036",
                          "group": "",
                          "sort": 100000,
                          "type": "OR",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000037",
                          "group": "EXAMPLEID0000036",
                          "sort": 600000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000142",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000038",
                          "group": "EXAMPLEID0000036",
                          "sort": 700000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000143",
                          "requiresProficiency": true
                        },
                        {
                          "_id": "EXAMPLEID0000039",
                          "group": "",
                          "sort": 200000,
                          "type": "OR",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000040",
                          "group": "EXAMPLEID0000039",
                          "sort": 800000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000144",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000041",
                          "group": "EXAMPLEID0000039",
                          "sort": 900000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000145",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000042",
                          "group": "EXAMPLEID0000039",
                          "sort": 1000000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000146",
                          "requiresProficiency": true
                        },
                        {
                          "_id": "EXAMPLEID0000043",
                          "group": "",
                          "sort": 300000,
                          "type": "OR",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000044",
                          "group": "EXAMPLEID0000043",
                          "sort": 1100000,
                          "type": "AND",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000045",
                          "group": "EXAMPLEID0000044",
                          "sort": 1200000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000147",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000046",
                          "group": "EXAMPLEID0000044",
                          "sort": 1300000,
                          "type": "linked",
                          "count": 20,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000148",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000047",
                          "group": "EXAMPLEID0000043",
                          "sort": 1400000,
                          "type": "weapon",
                          "count": null,
                          "key": "sim",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000048",
                          "group": "",
                          "sort": 400000,
                          "type": "OR",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000049",
                          "group": "EXAMPLEID0000048",
                          "sort": 1500000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000149",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000050",
                          "group": "EXAMPLEID0000048",
                          "sort": 1600000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000097",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000051",
                          "group": "",
                          "sort": 500000,
                          "type": "AND",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000052",
                          "group": "EXAMPLEID0000051",
                          "sort": 1700000,
                          "type": "linked",
                          "count": null,
                          "key": "Compendium.dnd5e.items.Item.EXAMPLEID0000150",
                          "requiresProficiency": false
                        },
                        {
                          "_id": "EXAMPLEID0000053",
                          "group": "EXAMPLEID0000051",
                          "sort": 1800000,
                          "type": "focus",
                          "count": null,
                          "key": "holy",
                          "requiresProficiency": false
                        }
                      ],
                      "wealth": "5d4 * 10",
                      "levels": 1,
                      "primaryAbility": {
                        "value": [],
                        "all": true
                      },
                      "hd": {
                        "additional": 0,
                        "denomination": "d8",
                        "spent": 0
                      },
                      "advancement": [
                        {
                          "_id": "EXAMPLEID0000054",
                          "configuration": {},
                          "icon": "systems/dnd5e/icons/svg/hit-points.svg",
                          "title": "Hit Points",
                          "type": "HitPoints",
                          "value": {
                            "1": "max"
                          }
                        },
                        {
                          "_id": "EXAMPLEID0000055",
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
                          "_id": "EXAMPLEID0000056",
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
                          "_id": "EXAMPLEID0000057",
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
                          "_id": "EXAMPLEID0000058",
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
                          "_id": "EXAMPLEID0000059",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000060"
                              },
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000061"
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
                              "EXAMPLEID0000078": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000060",
                              "EXAMPLEID0000079": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000061"
                            }
                          }
                        },
                        {
                          "_id": "EXAMPLEID0000062",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000063"
                              },
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000064"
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
                          "_id": "EXAMPLEID0000065",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000066"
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
                          "_id": "EXAMPLEID0000067",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000068"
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
                          "_id": "EXAMPLEID0000069",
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
                          "_id": "EXAMPLEID0000070",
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
                          "_id": "EXAMPLEID0000071",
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
                          "_id": "EXAMPLEID0000072",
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
                          "_id": "EXAMPLEID0000073",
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
                          "_id": "EXAMPLEID0000074",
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
                          "_id": "EXAMPLEID0000075",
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
                          "_id": "EXAMPLEID0000076",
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
                          "_id": "EXAMPLEID0000077",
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
                      "spellcasting": {
                        "progression": "full",
                        "ability": "wis",
                        "preparation": {
                          "formula": "@abilities.wis.mod + @classes.cleric.levels"
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.classes.Item.EXAMPLEID0000151",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000078",
                    "name": "Spellcasting",
                    "type": "feat",
                    "img": "icons/magic/life/ankh-gold-blue.webp",
                    "system": {
                      "activities": [],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>As a conduit for divine power, you can cast cleric spells.</p>\n<h5>Cantrips</h5>\n<p>At 1st level, you know three cantrips of your choice from the cleric spell list. You learn additional cleric cantrips of your choice at higher levels, as shown in the Cantrips Known column of the Cleric table.</p>\n<h5>Preparing and Casting Spells</h5>\n<p>The Cleric table shows how many spell slots you have to cast your spells of 1st level and higher. To cast one of these spells, you must expend a slot of the spell's level or higher. You regain all expended spell slots when you finish a long rest.</p>\n<p>You prepare the list of cleric spells that are available for you to cast, choosing from the cleric spell list. When you do so, choose a number of cleric spells equal to your Wisdom modifier + your cleric level (minimum of one spell). The spells must be of a level for which you have spell slots.</p>\n<p>For example, if you are a 3rd-level cleric, you have four 1st-level and two 2nd-level spell slots. With a Wisdom of 16, your list of prepared spells can include six spells of 1st or 2nd level, in any combination. If you prepare the 1st-level spell cure wounds, you can cast it using a 1st-level or 2nd-level slot. Casting the spell doesn't remove it from your list of prepared spells.</p>\n<p>You can change your list of prepared spells when you finish a long rest. Preparing a new list of cleric spells requires time spent in prayer and meditation: at least 1 minute per spell level for each spell on your list.</p>\n<h5>Spellcasting Ability</h5>\n<p>Wisdom is your spellcasting ability for your cleric spells. The power of your spells comes from your devotion to your deity. You use your Wisdom whenever a cleric spell refers to your spellcasting ability. In addition, you use your Wisdom modifier when setting the saving throw DC for a cleric spell you cast and when making an attack roll with one.</p>\n<p><strong>Spell save DC</strong>= 8 + your proficiency bonus + your Wisdom modifier</p>\n<p><strong>Spell attack modifier</strong> = your proficiency bonus + your Wisdom modifier</p>\n<h5>Ritual Casting</h5>\n<p>You can cast a cleric spell as a ritual if that spell has the ritual tag and you have the spell prepared.</p>\n<h5>Spellcasting Focus</h5>\n<p>You can use a holy symbol (see @UUID[Compendium.dnd5e.rules.JournalEntry.EXAMPLEID0000152.JournalEntryPage.EXAMPLEID0000153]{Adventuring Gear}) as a spellcasting focus for your cleric spells.</p>",
                        "chat": ""
                      },
                      "identifier": "spellcasting",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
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
                      "requirements": "Cleric 1",
                      "type": {
                        "value": "class",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "dnd5e": {
                        "advancementOrigin": "EXAMPLEID0000035.EXAMPLEID0000059",
                        "riders": {
                          "activity": [],
                          "effect": []
                        },
                        "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000060"
                      },
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000154",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000079",
                    "name": "Divine Domain",
                    "type": "feat",
                    "img": "icons/magic/nature/tree-spirit-blue.webp",
                    "system": {
                      "activities": [],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>Choose one domain related to your deity, such as Life. Your choice grants you domain spells and other features when you choose it at 1st level. It also grants you additional ways to use Channel Divinity when you gain that feature at 2nd level, and additional benefits at 6th, 8th, and 17th levels.</p>\n<h5>Domain Spells</h5>\n<p>Each domain has a list of spells—its domain spells—that you gain at the cleric levels noted in the domain description. Once you gain a domain spell, you always have it prepared, and it doesn't count against the number of spells you can prepare each day.</p>\n<p>If you have a domain spell that doesn't appear on the cleric spell list, the spell is nonetheless a cleric spell for you.</p>",
                        "chat": ""
                      },
                      "identifier": "divine-domain",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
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
                      "requirements": "Cleric 1",
                      "type": {
                        "value": "class",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "dnd5e": {
                        "advancementOrigin": "EXAMPLEID0000035.EXAMPLEID0000059",
                        "riders": {
                          "activity": [],
                          "effect": []
                        },
                        "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000061"
                      },
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000061",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000080",
                    "name": "Life Domain",
                    "type": "subclass",
                    "img": "icons/magic/life/cross-yellow-green.webp",
                    "system": {
                      "description": {
                        "value": "<p>The Life domain focuses on the vibrant positive energy—one of the fundamental forces of the universe—that sustains all life. The gods of life promote vitality and health through healing the sick and wounded, caring for those in need, and driving away the forces of death and undeath. Almost any non-­evil deity can claim influence over this domain, particularly agricultural deities (such as Chauntea, Arawai, and Demeter), sun gods (such as Lathander, Pelor, and Re-­Horakhty), gods of healing or endurance (such as Ilmater, Mishakal, Apollo, and Diancecht), and gods of home and community (such as Hestia, Hathor, and Boldrei).</p><table><caption>Life Domain Spells</caption><thead><tr><td>Cleric Level</td><td>Spells</td></tr></thead><tbody><tr><td>1st</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000155]{Bless}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000156]{Cure Wounds}</td></tr><tr><td>3rd</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000157]{Lesser Restoration}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000158]{Spiritual Weapon}</td></tr><tr><td>5th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000159]{Beacon of Hope}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000160]{Revivify}</td></tr><tr><td>7th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000161]{Death Ward}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000162]{Guardian of Faith}</td></tr><tr><td>9th</td><td>@UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000163]{Mass Cure Wounds}, @UUID[Compendium.dnd5e.spells.Item.EXAMPLEID0000164]{Raise Dead}</td></tr></tbody></table>",
                        "chat": ""
                      },
                      "identifier": "life-domain",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "advancement": [
                        {
                          "_id": "EXAMPLEID0000081",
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
                          "_id": "EXAMPLEID0000082",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000083"
                              },
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000084"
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
                              "EXAMPLEID0000094": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000083",
                              "EXAMPLEID0000095": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000084"
                            }
                          }
                        },
                        {
                          "_id": "EXAMPLEID0000085",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000086"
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
                          "_id": "EXAMPLEID0000087",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000088"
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
                          "_id": "EXAMPLEID0000089",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000090"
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
                          "_id": "EXAMPLEID0000091",
                          "configuration": {
                            "items": [
                              {
                                "optional": false,
                                "uuid": "Compendium.dnd5e.classfeatures.EXAMPLEID0000092"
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
                          "_id": "EXAMPLEID0000093",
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
                      "spellcasting": {
                        "progression": "none",
                        "ability": "",
                        "preparation": {
                          "formula": ""
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.subclasses.Item.EXAMPLEID0000141",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000094",
                    "name": "Bonus Proficiency",
                    "type": "feat",
                    "img": "icons/equipment/chest/breastplate-layered-steel.webp",
                    "system": {
                      "activities": [],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>When you choose this domain at 1st level, you gain proficiency with heavy armor.</p>",
                        "chat": ""
                      },
                      "identifier": "bonus-proficiency",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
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
                      "requirements": "Life Domain 1",
                      "type": {
                        "value": "class",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "dnd5e": {
                        "advancementOrigin": "EXAMPLEID0000080.EXAMPLEID0000082",
                        "riders": {
                          "activity": [],
                          "effect": []
                        },
                        "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000083"
                      },
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000083",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000095",
                    "name": "Disciple of Life",
                    "type": "feat",
                    "img": "icons/magic/light/hand-sparks-smoke-teal.webp",
                    "system": {
                      "activities": [],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>Starting at 1st level, your healing spells are more effective.</p><p>Whenever you use a spell of 1st level or higher to restore hit points to a creature, the creature regains additional hit points equal to 2 + the spell's level.</p>",
                        "chat": ""
                      },
                      "identifier": "disciple-of-life",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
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
                      "requirements": "Life Domain 1",
                      "type": {
                        "value": "class",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "dnd5e": {
                        "advancementOrigin": "EXAMPLEID0000080.EXAMPLEID0000082",
                        "riders": {
                          "activity": [],
                          "effect": []
                        },
                        "sourceId": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000084"
                      },
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.classfeatures.Item.EXAMPLEID0000084",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000096",
                    "name": "Tinderbox",
                    "type": "loot",
                    "img": "icons/sundries/lights/torch-black.webp",
                    "system": {
                      "description": {
                        "value": "<p>This small container holds flint, fire steel, and tinder (usually dry cloth soaked in light oil) used to kindle a fire. Using it to light a torch - or anything else with abundant, exposed fuel - takes an action. Lighting any other fire takes 1 minute.</p>\n<p> </p>",
                        "chat": ""
                      },
                      "identifier": "tinderbox",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": "EXAMPLEID0000097",
                      "quantity": 1,
                      "weight": {
                        "value": 1,
                        "units": "lb"
                      },
                      "price": {
                        "value": 5,
                        "denomination": "sp"
                      },
                      "rarity": "",
                      "properties": [],
                      "type": {
                        "value": "",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000165",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000098",
                    "name": "Waterskin",
                    "type": "consumable",
                    "img": "icons/sundries/survival/wetskin-leather-purple.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": 4,
                        "recovery": [],
                        "autoDestroy": false
                      },
                      "description": {
                        "value": "<p>A leather hide sewn into an enclosed skin which can contain up to 4 pints of liquid. It weighs 5 pounds when full; a pint of water is approximately 1 pound.</p>",
                        "chat": ""
                      },
                      "identifier": "waterskin",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": "EXAMPLEID0000099",
                      "quantity": 1,
                      "weight": {
                        "value": 5,
                        "units": "lb"
                      },
                      "price": {
                        "value": 2,
                        "denomination": "sp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "damage": {
                        "base": {
                          "number": null,
                          "denomination": null,
                          "types": [],
                          "custom": {
                            "enabled": false
                          },
                          "scaling": {
                            "number": 1
                          }
                        },
                        "replace": false
                      },
                      "magicalBonus": null,
                      "properties": [],
                      "type": {
                        "value": "food",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000166",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000100",
                    "name": "Torch",
                    "type": "consumable",
                    "img": "icons/sundries/lights/torch-black.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": 1,
                        "recovery": [],
                        "autoDestroy": false
                      },
                      "description": {
                        "value": "<p>A torch burns for 1 hour, providing bright light in a 20-foot radius and dim light for an additional 20 feet. If you make a melee attack with a burning torch and hit, it deals 1 fire damage.</p>",
                        "chat": ""
                      },
                      "identifier": "torch",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": "EXAMPLEID0000097",
                      "quantity": 10,
                      "weight": {
                        "value": 1,
                        "units": "lb"
                      },
                      "price": {
                        "value": 1,
                        "denomination": "cp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "damage": {
                        "base": {
                          "number": null,
                          "denomination": null,
                          "bonus": "",
                          "types": [
                            "fire"
                          ],
                          "custom": {
                            "enabled": true,
                            "formula": "1"
                          },
                          "scaling": {
                            "mode": "",
                            "number": null,
                            "formula": ""
                          }
                        },
                        "replace": false
                      },
                      "magicalBonus": null,
                      "properties": [],
                      "type": {
                        "value": "trinket",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000167",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000101",
                    "name": "Stick of Incense",
                    "type": "loot",
                    "img": "icons/consumables/grains/breadsticks-crackers-wrapped-ration-brown.webp",
                    "system": {
                      "description": {
                        "value": "<p>When blocks of incense cannot be used or a cheaper alternative is required, people often use these to perfume the air, whether for pleasurable or religious purposes.</p>",
                        "chat": ""
                      },
                      "identifier": "stick-of-incense",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 5,
                      "weight": {
                        "value": 0,
                        "units": "lb"
                      },
                      "price": {
                        "value": 2,
                        "denomination": "sp"
                      },
                      "rarity": "",
                      "properties": [],
                      "type": {
                        "value": "",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000168",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000102",
                    "name": "Quiver",
                    "type": "container",
                    "img": "icons/containers/ammunition/arrows-quiver-simple-brown.webp",
                    "system": {
                      "description": {
                        "value": "<p>A quiver can hold up to 20 arrows.</p>",
                        "chat": ""
                      },
                      "identifier": "quiver",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 1,
                        "units": "lb"
                      },
                      "price": {
                        "value": 1,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "currency": {
                        "pp": 0,
                        "gp": 0,
                        "ep": 0,
                        "sp": 0,
                        "cp": 0
                      },
                      "capacity": {
                        "count": null,
                        "volume": {
                          "value": null,
                          "units": "cubicFoot"
                        },
                        "weight": {
                          "value": 1,
                          "units": "lb"
                        }
                      },
                      "properties": []
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000169",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000103",
                    "name": "Common Clothes",
                    "type": "equipment",
                    "img": "icons/equipment/chest/shirt-collared-brown.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>Clothes worn by most commoners.</p>",
                        "chat": ""
                      },
                      "identifier": "common-clothes",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 3,
                        "units": "lb"
                      },
                      "price": {
                        "value": 5,
                        "denomination": "sp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "cover": null,
                      "crewed": false,
                      "hp": {
                        "conditions": "",
                        "dt": null,
                        "max": 0,
                        "value": 0
                      },
                      "speed": {
                        "conditions": "",
                        "value": null
                      },
                      "armor": {
                        "value": 0,
                        "magicalBonus": null,
                        "dex": null
                      },
                      "proficient": null,
                      "properties": [],
                      "strength": null,
                      "type": {
                        "value": "clothing",
                        "baseItem": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000170",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000104",
                    "name": "Rations",
                    "type": "consumable",
                    "img": "icons/consumables/grains/bread-loaf-boule-rustic-brown.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": 1,
                        "recovery": [],
                        "autoDestroy": true
                      },
                      "description": {
                        "value": "<p>Rations consist of dry foods suitable for extended travel, including jerky, dried fruit, hardtack, and nuts.</p>",
                        "chat": ""
                      },
                      "identifier": "rations",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": "EXAMPLEID0000105",
                      "quantity": 10,
                      "weight": {
                        "value": 2,
                        "units": "lb"
                      },
                      "price": {
                        "value": 5,
                        "denomination": "sp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "damage": {
                        "base": {
                          "number": null,
                          "denomination": null,
                          "types": [],
                          "custom": {
                            "enabled": false
                          },
                          "scaling": {
                            "number": 1
                          }
                        },
                        "replace": false
                      },
                      "magicalBonus": null,
                      "properties": [],
                      "type": {
                        "value": "food",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000171",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000106",
                    "name": "Pouch",
                    "type": "container",
                    "img": "icons/containers/bags/pouch-rounded-leather-gold-tan.webp",
                    "system": {
                      "description": {
                        "value": "<p>A cloth or leather pouch can hold up to 20 sling bullets or 50 blowgun needles, among other things. A compartmentalized pouch for holding spell components is called a component pouch. A pouch can hold up to ⅕ cubic foot or 6 pounds of gear.</p>",
                        "chat": ""
                      },
                      "identifier": "pouch",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 1,
                        "units": "lb"
                      },
                      "price": {
                        "value": 5,
                        "denomination": "sp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "currency": {
                        "pp": 0,
                        "gp": 0,
                        "ep": 0,
                        "sp": 0,
                        "cp": 0
                      },
                      "capacity": {
                        "count": null,
                        "volume": {
                          "value": null,
                          "units": "cubicFoot"
                        },
                        "weight": {
                          "value": 6,
                          "units": "lb"
                        }
                      },
                      "properties": []
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000172",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000107",
                    "name": "Bedroll",
                    "type": "loot",
                    "img": "icons/sundries/survival/bedroll-grey.webp",
                    "system": {
                      "description": {
                        "value": "<p>Roll of cloth used by traveller to sleep in.</p>",
                        "chat": ""
                      },
                      "identifier": "bedroll",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 7,
                        "units": "lb"
                      },
                      "price": {
                        "value": 1,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "properties": [],
                      "type": {
                        "value": "",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000173",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000108",
                    "name": "Backpack",
                    "type": "container",
                    "img": "icons/containers/bags/pack-leather-white-tan.webp",
                    "system": {
                      "description": {
                        "value": "<p>A backpack can hold one cubic foot or 30 pounds of gear. You can also strap items, such as a bedroll or a coil of rope, to the outside of a backpack.</p>",
                        "chat": ""
                      },
                      "identifier": "backpack",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 5,
                        "units": "lb"
                      },
                      "price": {
                        "value": 2,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "currency": {
                        "pp": 0,
                        "gp": 0,
                        "ep": 0,
                        "sp": 0,
                        "cp": 0
                      },
                      "capacity": {
                        "count": null,
                        "volume": {
                          "value": null,
                          "units": "cubicFoot"
                        },
                        "weight": {
                          "value": 30,
                          "units": "lb"
                        }
                      },
                      "properties": []
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000174",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000109",
                    "name": "Hempen Rope (50 ft.)",
                    "type": "consumable",
                    "img": "icons/sundries/survival/rope-wrapped-brown.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": 1,
                        "recovery": [],
                        "autoDestroy": false
                      },
                      "description": {
                        "value": "<p>Rope, whether made of hemp or silk, has 2 hit points and can be burst with a DC 17 Strength check.</p>",
                        "chat": ""
                      },
                      "identifier": "hempen-rope-50-ft",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 10,
                        "units": "lb"
                      },
                      "price": {
                        "value": 1,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "damage": {
                        "base": {
                          "number": null,
                          "denomination": null,
                          "types": [],
                          "custom": {
                            "enabled": false
                          },
                          "scaling": {
                            "number": 1
                          }
                        },
                        "replace": false
                      },
                      "magicalBonus": null,
                      "properties": [],
                      "type": {
                        "value": "trinket",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "dnd5e": {
                        "riders": {
                          "activity": [],
                          "effect": []
                        }
                      },
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000175",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000110",
                    "name": "Crossbow Bolt",
                    "type": "consumable",
                    "img": "icons/weapons/ammunition/arrow-broadhead-white.webp",
                    "system": {
                      "activities": [],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": [],
                        "autoDestroy": false
                      },
                      "description": {
                        "value": "<p>This ammunition is used for all varieties of crossbow and is typically a short metal shaft with a narrow piercing tip.</p>",
                        "chat": ""
                      },
                      "identifier": "crossbow-bolt",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 20,
                      "weight": {
                        "value": 0.075,
                        "units": "lb"
                      },
                      "price": {
                        "value": 2,
                        "denomination": "cp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "damage": {
                        "base": {
                          "number": null,
                          "denomination": 0,
                          "bonus": "",
                          "types": [],
                          "custom": {
                            "enabled": false,
                            "formula": ""
                          },
                          "scaling": {
                            "mode": "",
                            "number": null,
                            "formula": ""
                          }
                        },
                        "replace": false
                      },
                      "magicalBonus": null,
                      "properties": [],
                      "type": {
                        "value": "ammo",
                        "subtype": "crossbowBolt"
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000148",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000111",
                    "name": "Mess Kit",
                    "type": "loot",
                    "img": "icons/tools/cooking/fork-steel-tan.webp",
                    "system": {
                      "description": {
                        "value": "<p>This tin box contains a cup and simple cutlery. The box clamps together, and one side can be used as a cooking pan and the other as a plate or shallow bowl.</p>",
                        "chat": ""
                      },
                      "identifier": "mess-kit",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 1,
                        "units": "lb"
                      },
                      "price": {
                        "value": 2,
                        "denomination": "sp"
                      },
                      "rarity": "",
                      "properties": [],
                      "type": {
                        "value": "",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000176",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000112",
                    "name": "Scale Mail",
                    "type": "equipment",
                    "img": "icons/equipment/chest/breastplate-banded-steel.webp",
                    "system": {
                      "activities": [],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>This armor consists of a coat and leggings (and perhaps a separate skirt) of leather covered with overlapping pieces of metal, much like the scales of a fish. The suit includes gauntlets.</p>",
                        "chat": ""
                      },
                      "identifier": "scale-mail",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 45,
                        "units": "lb"
                      },
                      "price": {
                        "value": 50,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": true,
                      "cover": null,
                      "crewed": false,
                      "hp": {
                        "conditions": "",
                        "dt": null,
                        "max": 0,
                        "value": 0
                      },
                      "speed": {
                        "conditions": "",
                        "value": null
                      },
                      "armor": {
                        "value": 14,
                        "magicalBonus": null,
                        "dex": 2
                      },
                      "proficient": null,
                      "properties": [
                        "stealthDisadvantage"
                      ],
                      "strength": null,
                      "type": {
                        "value": "medium",
                        "baseItem": "scalemail"
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000144",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000113",
                    "name": "Light Crossbow",
                    "type": "weapon",
                    "img": "icons/weapons/crossbows/crossbow-simple-brown.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>A small crossbow with a wooden haft and a tense cord which is capable of firing a single bolt which can puncture even heavy armor at close range.</p>",
                        "chat": ""
                      },
                      "identifier": "light-crossbow",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 5,
                        "units": "lb"
                      },
                      "price": {
                        "value": 25,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": true,
                      "cover": null,
                      "crewed": false,
                      "hp": {
                        "conditions": "",
                        "dt": null,
                        "max": 0,
                        "value": 0
                      },
                      "ammunition": {
                        "type": "crossbowBolt"
                      },
                      "armor": {
                        "value": 10
                      },
                      "damage": {
                        "base": {
                          "number": 1,
                          "denomination": 8,
                          "bonus": "",
                          "types": [
                            "piercing"
                          ],
                          "custom": {
                            "enabled": false,
                            "formula": ""
                          },
                          "scaling": {
                            "mode": "",
                            "number": null,
                            "formula": ""
                          }
                        },
                        "versatile": {
                          "number": null,
                          "denomination": null,
                          "bonus": "",
                          "types": [],
                          "custom": {
                            "enabled": false,
                            "formula": ""
                          },
                          "scaling": {
                            "mode": "",
                            "number": null,
                            "formula": ""
                          }
                        }
                      },
                      "magicalBonus": null,
                      "mastery": "",
                      "properties": [
                        "amm",
                        "lod",
                        "two"
                      ],
                      "proficient": null,
                      "range": {
                        "value": 80,
                        "long": 320,
                        "reach": null,
                        "units": "ft"
                      },
                      "type": {
                        "value": "simpleR",
                        "baseItem": "lightcrossbow"
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 300000,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000147",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000114",
                    "name": "Vestments",
                    "type": "equipment",
                    "img": "icons/equipment/back/mantle-collared-black.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>Simple or ostentacious wear, often used by priests and other religious figures for use in rituals and ceremonies.</p>",
                        "chat": ""
                      },
                      "identifier": "vestments",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 4,
                        "units": "lb"
                      },
                      "price": {
                        "value": 1,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": false,
                      "cover": null,
                      "crewed": false,
                      "hp": {
                        "conditions": "",
                        "dt": null,
                        "max": 0,
                        "value": 0
                      },
                      "speed": {
                        "conditions": "",
                        "value": null
                      },
                      "armor": {
                        "value": 0,
                        "magicalBonus": null,
                        "dex": null
                      },
                      "proficient": null,
                      "properties": [],
                      "strength": null,
                      "type": {
                        "value": "clothing",
                        "baseItem": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000177",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000115",
                    "name": "Prayer Book",
                    "type": "loot",
                    "img": "icons/sundries/books/book-purple-cross.webp",
                    "system": {
                      "description": {
                        "value": "<p>A book containing prayers and incantations dedicated to a specific power for the faithful to follow.</p>",
                        "chat": ""
                      },
                      "identifier": "prayer-book",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 5,
                        "units": "lb"
                      },
                      "price": {
                        "value": 25,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "properties": [],
                      "type": {
                        "value": "",
                        "subtype": ""
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000178",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000116",
                    "name": "Shield",
                    "type": "equipment",
                    "img": "icons/equipment/shield/round-wooden-boss-steel-brown.webp",
                    "system": {
                      "activities": [],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>A shield is made from wood or metal and is carried in one hand. Wielding a shield increases your Armor Class by 2. You can benefit from only one shield at a time.</p>",
                        "chat": ""
                      },
                      "identifier": "shield",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 6,
                        "units": "lb"
                      },
                      "price": {
                        "value": 10,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": true,
                      "cover": null,
                      "crewed": false,
                      "hp": {
                        "conditions": "",
                        "dt": null,
                        "max": 0,
                        "value": 0
                      },
                      "speed": {
                        "conditions": "",
                        "value": null
                      },
                      "armor": {
                        "value": 2,
                        "magicalBonus": null,
                        "dex": null
                      },
                      "proficient": null,
                      "properties": [],
                      "strength": null,
                      "type": {
                        "value": "shield",
                        "baseItem": "shield"
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000150",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000117",
                    "name": "Detect Poison and Disease",
                    "type": "spell",
                    "img": "icons/magic/air/air-burst-spiral-teal-green.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>For the duration, you can sense the presence and location of poisons, poisonous creatures, and diseases within 30 feet of you. You also identify the kind of poison, poisonous creature, or disease in each case.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>",
                        "chat": ""
                      },
                      "identifier": "detect-poison-and-disease",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 10,
                        "units": "minute"
                      },
                      "level": 1,
                      "materials": {
                        "value": "A yew leaf",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "material",
                        "concentration",
                        "mgc"
                      ],
                      "range": {
                        "value": null,
                        "units": "self"
                      },
                      "school": "div",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": 1,
                          "contiguous": false,
                          "type": "radius",
                          "size": 30,
                          "units": "ft"
                        },
                        "affects": {
                          "count": null,
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000179",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000118",
                    "name": "Guiding Bolt",
                    "type": "spell",
                    "img": "icons/magic/fire/projectile-fireball-smoke-large-blue.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>A flash of light streaks toward a creature of your choice within range. Make a ranged spell attack against the target. On a hit, the target takes 4d6 radiant damage, and the next attack roll made against this target before the end of your next turn has advantage, thanks to the mystical dim light glittering on the target until then.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the damage increases by 1d6 for each slot level above 1st.</p>",
                        "chat": ""
                      },
                      "identifier": "guiding-bolt",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 1,
                        "units": "round"
                      },
                      "level": 1,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": true
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "mgc"
                      ],
                      "range": {
                        "value": 120,
                        "units": "ft"
                      },
                      "school": "evo",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000180",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000119",
                    "name": "Bless",
                    "type": "spell",
                    "img": "icons/magic/control/buff-flight-wings-blue.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                              "_id": "EXAMPLEID0000120"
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>You bless up to three creatures of your choice within range. Whenever a target makes an attack roll or a saving throw before the spell ends, the target can roll 1d4 and add the number rolled to the attack roll or saving throw.</p>\n<p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, you can target one additional creature for each slot level above 1st.</p>",
                        "chat": ""
                      },
                      "identifier": "bless",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "ability": "",
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 1,
                        "units": "minute"
                      },
                      "level": 1,
                      "materials": {
                        "value": "A sprinkling of holy water",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "always",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "material",
                        "concentration",
                        "mgc"
                      ],
                      "range": {
                        "value": 30,
                        "units": "ft",
                        "special": ""
                      },
                      "school": "enc",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "type": "",
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 3,
                          "type": "creature",
                          "choice": false,
                          "special": ""
                        }
                      }
                    },
                    "effects": [
                      {
                        "_id": "EXAMPLEID0000120",
                        "name": "Bless",
                        "img": "icons/magic/control/buff-flight-wings-blue.webp",
                        "type": "base",
                        "system": {},
                        "changes": [
                          {
                            "key": "system.bonuses.abilities.save",
                            "value": "1d4",
                            "mode": 2,
                            "priority": null
                          },
                          {
                            "key": "system.bonuses.mwak.attack",
                            "value": "1d4",
                            "mode": 2,
                            "priority": null
                          },
                          {
                            "key": "system.bonuses.msak.attack",
                            "value": "1d4",
                            "mode": 2,
                            "priority": null
                          },
                          {
                            "key": "system.bonuses.rsak.attack",
                            "value": "1d4",
                            "mode": 2,
                            "priority": null
                          },
                          {
                            "key": "system.bonuses.rwak.attack",
                            "value": "1d4",
                            "mode": 2,
                            "priority": null
                          }
                        ],
                        "disabled": true,
                        "duration": {
                          "startTime": null,
                          "seconds": 60,
                          "combat": null,
                          "rounds": 10,
                          "turns": null,
                          "startRound": null,
                          "startTurn": null
                        },
                        "description": "",
                        "origin": "Item.EXAMPLEID0000181",
                        "tint": "#ffffff",
                        "transfer": false,
                        "statuses": [],
                        "sort": 0,
                        "flags": {},
                        "_stats": {
                          "coreVersion": "12.343",
                          "systemId": "dnd5e",
                          "systemVersion": "4.4.4",
                          "createdTime": null,
                          "modifiedTime": null,
                          "lastModifiedBy": null,
                          "compendiumSource": null,
                          "duplicateSource": null
                        }
                      }
                    ],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000155",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000121",
                    "name": "Bane",
                    "type": "spell",
                    "img": "icons/magic/unholy/strike-beam-blood-red-purple.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                              "_id": "EXAMPLEID0000122",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>Up to three creatures of your choice that you can see within range must make Charisma saving throws. Whenever a target that fails this saving throw makes an attack roll or a saving throw before the spell ends, the target must roll a d4 and subtract the number rolled from the attack roll or saving throw.</p>\n<p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, you can target one additional creature for each slot level above 1st.</p>",
                        "chat": ""
                      },
                      "identifier": "bane",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 1,
                        "units": "minute"
                      },
                      "level": 1,
                      "materials": {
                        "value": "A drop of blood",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "material",
                        "concentration",
                        "mgc"
                      ],
                      "range": {
                        "value": 30,
                        "units": "ft"
                      },
                      "school": "enc",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 3,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [
                      {
                        "_id": "EXAMPLEID0000122",
                        "name": "Bane",
                        "img": "icons/magic/unholy/strike-beam-blood-red-purple.webp",
                        "type": "base",
                        "system": {},
                        "changes": [
                          {
                            "key": "system.bonuses.abilities.save",
                            "value": "-1d4",
                            "mode": 2,
                            "priority": null
                          },
                          {
                            "key": "system.bonuses.mwak.attack",
                            "value": "-1d4",
                            "mode": 2,
                            "priority": null
                          },
                          {
                            "key": "system.bonuses.msak.attack",
                            "value": "-1d4",
                            "mode": 2,
                            "priority": null
                          },
                          {
                            "key": "system.bonuses.rsak.attack",
                            "value": "-1d4",
                            "mode": 2,
                            "priority": null
                          },
                          {
                            "key": "system.bonuses.rwak.attack",
                            "value": "-1d4",
                            "mode": 2,
                            "priority": null
                          }
                        ],
                        "disabled": true,
                        "duration": {
                          "startTime": null,
                          "seconds": 60,
                          "combat": null,
                          "rounds": 10,
                          "turns": null,
                          "startRound": null,
                          "startTurn": null
                        },
                        "description": "<p>Whenever the target makes an attack roll or a saving throw before the spell ends, the target must roll a d4 and subtract the number rolled from the attack roll or saving throw.</p>",
                        "origin": "Item.EXAMPLEID0000182",
                        "tint": "#ffffff",
                        "transfer": false,
                        "statuses": [],
                        "sort": 0,
                        "flags": {},
                        "_stats": {
                          "coreVersion": "12.343",
                          "systemId": "dnd5e",
                          "systemVersion": "4.4.4",
                          "createdTime": null,
                          "modifiedTime": null,
                          "lastModifiedBy": null,
                          "compendiumSource": null,
                          "duplicateSource": null
                        }
                      }
                    ],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000183",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000123",
                    "name": "Purify Food and Drink",
                    "type": "spell",
                    "img": "icons/magic/light/explosion-star-small-teal.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>All nonmagical food and drink within a 5-foot-radius sphere centered on a point of your choice within range is purified and rendered free of poison and disease.</p>",
                        "chat": ""
                      },
                      "identifier": "purify-food-and-drink",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": null,
                        "units": "inst"
                      },
                      "level": 1,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "ritual",
                        "mgc"
                      ],
                      "range": {
                        "value": 10,
                        "units": "ft"
                      },
                      "school": "trs",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": 1,
                          "contiguous": false,
                          "type": "sphere",
                          "size": 5,
                          "units": "ft"
                        },
                        "affects": {
                          "count": null,
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000184",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000124",
                    "name": "Thaumaturgy",
                    "type": "spell",
                    "img": "icons/magic/fire/explosion-fireball-small-purple-orange.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>You create one of the following magical effects within range:</p>\n<ul>\n<li>Your voice booms up to three times as loud as normal for 1 minute.</li>\n<li>You cause flames to flicker, brighten, dim, or change color for 1 minute.</li>\n<li>You cause harmless tremors in the ground for 1 minute.</li>\n<li>You create a sound that originates from a point of your choice within range.</li>\n<li>You cause an unlocked door or window to fly open or slam shut.</li>\n<li>You alter the appearance of your eyes for 1 minute.</li>\n</ul>\n<p>If you cast this spell multiple times, you can have up to three of its 1-minute effects active at a time, and you can dismiss such an effect as an action.</p>",
                        "chat": ""
                      },
                      "identifier": "thaumaturgy",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 1,
                        "units": "minute"
                      },
                      "level": 0,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "mgc"
                      ],
                      "range": {
                        "value": 30,
                        "units": "ft"
                      },
                      "school": "trs",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": null,
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000185",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000125",
                    "name": "Detect Evil and Good",
                    "type": "spell",
                    "img": "icons/magic/air/air-burst-spiral-blue-gray.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>For the duration, you know if there is an aberration, celestial, elemental, fey, fiend, or undead within 30 feet of you, as well as where the creature is located. Similarly, you know if there is a place or object within 30 feet of you that has been magically consecrated or desecrated.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>",
                        "chat": ""
                      },
                      "identifier": "detect-evil-and-good",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 10,
                        "units": "minute"
                      },
                      "level": 1,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "concentration",
                        "mgc"
                      ],
                      "range": {
                        "value": null,
                        "units": "self"
                      },
                      "school": "div",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": 1,
                          "contiguous": false,
                          "type": "radius",
                          "size": 30,
                          "units": "ft"
                        },
                        "affects": {
                          "count": null,
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000186",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000126",
                    "name": "Guidance",
                    "type": "spell",
                    "img": "icons/magic/control/buff-flight-wings-blue.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>You touch one willing creature. Once before the spell ends, the target can roll a d4 and add the number rolled to one ability check of its choice. It can roll the die before or after making the ability check. The spell then ends.</p>",
                        "chat": ""
                      },
                      "identifier": "guidance",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 1,
                        "units": "minute"
                      },
                      "level": 0,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "concentration",
                        "mgc"
                      ],
                      "range": {
                        "value": null,
                        "units": "touch"
                      },
                      "school": "div",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000187",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000127",
                    "name": "Create or Destroy Water",
                    "type": "spell",
                    "img": "icons/magic/air/wind-swirl-purple-blue.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>You either create or destroy water.</p><p><strong>Create Water.</strong> You create up to 10 gallons of clean water within range in an open container. Alternatively, the water falls as rain in a 30-foot cube within range.</p><p><strong>Destroy Water.</strong> You destroy up to 10 gallons of water in an open container within range. Alternatively, you destroy fog in a 30-foot cube within range.</p><p><strong>Higher Levels. </strong>When you cast this spell using a spell slot of 2nd level or higher, you create or destroy 10 additional gallons of water, or the size of the cube increases by 5 feet, for each slot level above 1st.</p>",
                        "chat": ""
                      },
                      "identifier": "create-or-destroy-water",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": null,
                        "units": "inst"
                      },
                      "level": 1,
                      "materials": {
                        "value": "A drop of water if creating water or a few grains of sand if destroying it.",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "material",
                        "mgc"
                      ],
                      "range": {
                        "value": 30,
                        "units": "ft"
                      },
                      "school": "trs",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": 1,
                          "contiguous": false,
                          "type": "cube",
                          "size": 30,
                          "units": "ft"
                        },
                        "affects": {
                          "count": null,
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000188",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000128",
                    "name": "Command",
                    "type": "spell",
                    "img": "icons/magic/fire/explosion-fireball-small-purple.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>You speak a one-word command to a creature you can see within range. The target must succeed on a Wisdom saving throw or follow the command on its next turn. The spell has no effect if the target is undead, if it doesn't understand your language, or if your command is directly harmful to it.</p><p>Some typical commands and their effects follow. You might issue a command other than one described here. If you do so, the DM determines how the target behaves. If the target can't follow your command, the spell ends.</p><p><strong>Approach.</strong> The target moves toward you by the shortest and most direct route, ending its turn if it moves within 5 feet of you.</p><p><strong>Drop.</strong> The target drops whatever it is holding and then ends its turn.</p><p><strong>Flee.</strong> The target spends its turn moving away from you by the fastest available means.</p><p><strong>Grovel.</strong> The target falls prone and then ends its turn.</p><p><strong>Halt.</strong> The target doesn't move and takes no actions. A flying creature stays aloft, provided that it is able to do so. If it must move to stay aloft, it flies the minimum distance needed to remain in the air.</p><p><strong>Higher Levels. </strong>When you cast this spell using a spell slot of 2nd level or higher, you can affect one additional creature for each slot level above 1st. The creatures must be within 30 feet of each other when you target them.</p>",
                        "chat": ""
                      },
                      "identifier": "command",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 1,
                        "units": "round"
                      },
                      "level": 1,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "mgc"
                      ],
                      "range": {
                        "value": 60,
                        "units": "ft"
                      },
                      "school": "enc",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000189",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000129",
                    "name": "Detect Magic",
                    "type": "spell",
                    "img": "icons/magic/light/explosion-star-blue.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>For the duration, you sense the presence of magic within 30 feet of you. If you sense magic in this way, you can use your action to see a faint aura around any visible creature or object in the area that bears magic, and you learn its school of magic, if any.</p><p>The spell can penetrate most barriers, but it is blocked by 1 foot of stone, 1 inch of common metal, a thin sheet of lead, or 3 feet of wood or dirt.</p>",
                        "chat": ""
                      },
                      "identifier": "detect-magic",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 10,
                        "units": "minute"
                      },
                      "level": 1,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": true
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "ritual",
                        "concentration",
                        "mgc"
                      ],
                      "range": {
                        "value": null,
                        "units": "self"
                      },
                      "school": "div",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": 1,
                          "contiguous": false,
                          "type": "radius",
                          "size": 30,
                          "units": "ft"
                        },
                        "affects": {
                          "count": null,
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000190",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000130",
                    "name": "Sanctuary",
                    "type": "spell",
                    "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>You ward a creature within range against attack. Until the spell ends, any creature who targets the warded creature with an attack or a harmful spell must first make a Wisdom saving throw. On a failed save, the creature must choose a new target or lose the attack or spell. This spell doesn't protect the warded creature from area effects, such as the explosion of a Fireball.</p><p>If the warded creature makes an attack or casts a spell that affects an enemy creature, this spell ends.</p>",
                        "chat": ""
                      },
                      "identifier": "sanctuary",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "bonus",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 1,
                        "units": "minute"
                      },
                      "level": 1,
                      "materials": {
                        "value": "A small silver mirror",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "material",
                        "mgc"
                      ],
                      "range": {
                        "value": 30,
                        "units": "ft"
                      },
                      "school": "abj",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000191",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000131",
                    "name": "Shield of Faith",
                    "type": "spell",
                    "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                              "_id": "EXAMPLEID0000132"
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>A shimmering field appears and surrounds a creature of your choice within range, granting it a +2 bonus to AC for the duration.</p>",
                        "chat": ""
                      },
                      "identifier": "shield-of-faith",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "bonus",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 10,
                        "units": "minute"
                      },
                      "level": 1,
                      "materials": {
                        "value": "A small parchment with a bit of holy text written on it.",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "material",
                        "concentration",
                        "mgc"
                      ],
                      "range": {
                        "value": 60,
                        "units": "ft"
                      },
                      "school": "abj",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [
                      {
                        "_id": "EXAMPLEID0000132",
                        "name": "Shield of Faith",
                        "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
                        "type": "base",
                        "system": {},
                        "changes": [
                          {
                            "key": "system.attributes.ac.bonus",
                            "value": "2",
                            "mode": 2,
                            "priority": null
                          }
                        ],
                        "disabled": true,
                        "duration": {
                          "startTime": null,
                          "seconds": 600,
                          "combat": null,
                          "rounds": null,
                          "turns": null,
                          "startRound": null,
                          "startTurn": null
                        },
                        "description": "<p>The target gains it a +2 bonus to AC for the duration.</p>",
                        "origin": "Compendium.dnd5e.spells.Item.EXAMPLEID0000192",
                        "tint": "#ffffff",
                        "transfer": false,
                        "statuses": [],
                        "sort": 0,
                        "flags": {},
                        "_stats": {
                          "coreVersion": "12.343",
                          "systemId": "dnd5e",
                          "systemVersion": "4.4.4",
                          "createdTime": null,
                          "modifiedTime": null,
                          "lastModifiedBy": null,
                          "compendiumSource": null,
                          "duplicateSource": null
                        }
                      }
                    ],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000192",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000133",
                    "name": "Inflict Wounds",
                    "type": "spell",
                    "img": "icons/magic/unholy/strike-beam-blood-red-teal.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>Make a melee spell Attack against a creature you can reach. On a hit, the target takes 3d10 necrotic damage.</p><p><strong>At Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the damage increases by 1d10 for each slot level above 1st.</p>",
                        "chat": ""
                      },
                      "identifier": "inflict-wounds",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": null,
                        "units": "inst"
                      },
                      "level": 1,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "mgc"
                      ],
                      "range": {
                        "value": null,
                        "units": "touch"
                      },
                      "school": "nec",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000193",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000134",
                    "name": "Sacred Flame",
                    "type": "spell",
                    "img": "icons/magic/light/beam-rays-orange.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>Flame-like radiance descends on a creature that you can see within range. The target must succeed on a Dexterity saving throw or take 1d8 radiant damage. The target gains no benefit from cover for this saving throw.</p><p>The spell's damage increases by 1d8 when you reach 5th level (2d8), 11th level (3d8), and 17th level (4d8).</p>",
                        "chat": ""
                      },
                      "identifier": "sacred-flame",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": null,
                        "units": "inst"
                      },
                      "level": 0,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "mgc"
                      ],
                      "range": {
                        "value": 60,
                        "units": "ft"
                      },
                      "school": "evo",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000194",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000135",
                    "name": "Healing Word",
                    "type": "spell",
                    "img": "icons/magic/life/heart-cross-green.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>A creature of your choice that you can see within range regains hit points equal to 1d4 + your spellcasting ability modifier. This spell has no effect on undead or constructs.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the healing increases by 1d4 for each slot level above 1st.</p>",
                        "chat": ""
                      },
                      "identifier": "healing-word",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "ability": "",
                      "activation": {
                        "type": "bonus",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": null,
                        "units": "inst"
                      },
                      "level": 1,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "always",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "mgc"
                      ],
                      "range": {
                        "value": 60,
                        "units": "ft",
                        "special": ""
                      },
                      "school": "evo",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "type": "",
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false,
                          "special": ""
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000195",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000136",
                    "name": "Cure Wounds",
                    "type": "spell",
                    "img": "icons/magic/life/heart-cross-green.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>A creature you touch regains a number of hit points equal to 1d8 + your spellcasting ability modifier. This spell has no effect on undead or constructs.</p><p><strong>Higher Levels.</strong> When you cast this spell using a spell slot of 2nd level or higher, the healing increases by 1d8 for each slot level above 1st.</p>",
                        "chat": ""
                      },
                      "identifier": "cure-wounds",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": null,
                        "units": "inst"
                      },
                      "level": 1,
                      "materials": {
                        "value": "",
                        "consumed": false,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": true
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "mgc"
                      ],
                      "range": {
                        "value": null,
                        "units": "touch"
                      },
                      "school": "evo",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000156",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000137",
                    "name": "Protection from Evil and Good",
                    "type": "spell",
                    "img": "icons/magic/defensive/shield-barrier-flaming-diamond-blue-yellow.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>Until the spell ends, one willing creature you touch is protected against certain types of creatures: aberrations, celestials, elementals, fey, fiends, and undead.</p><p>The protection grants several benefits. Creatures of those types have disadvantage on attack rolls against the target. The target also can't be charmed, frightened, or possessed by them. If the target is already charmed, frightened, or possessed by such a creature, the target has advantage on any new saving throw against the relevant effect.</p>",
                        "chat": ""
                      },
                      "identifier": "protection-from-evil-and-good",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "activation": {
                        "type": "action",
                        "value": null,
                        "condition": ""
                      },
                      "duration": {
                        "value": 10,
                        "units": "minute"
                      },
                      "level": 1,
                      "materials": {
                        "value": "Holy water or powdered silver and iron, which the spell consumes",
                        "consumed": true,
                        "cost": 0,
                        "supply": 0
                      },
                      "preparation": {
                        "mode": "prepared",
                        "prepared": false
                      },
                      "properties": [
                        "vocal",
                        "somatic",
                        "material",
                        "concentration",
                        "mgc"
                      ],
                      "range": {
                        "value": null,
                        "units": "touch"
                      },
                      "school": "abj",
                      "sourceClass": "cleric",
                      "target": {
                        "template": {
                          "count": null,
                          "contiguous": false,
                          "size": null,
                          "width": null,
                          "height": null,
                          "units": ""
                        },
                        "affects": {
                          "count": 1,
                          "type": "creature",
                          "choice": false
                        }
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.spells.Item.EXAMPLEID0000196",
                      "duplicateSource": null
                    }
                  },
                  {
                    "_id": "EXAMPLEID0000138",
                    "name": "Mace",
                    "type": "weapon",
                    "img": "icons/weapons/maces/mace-flanged-steel.webp",
                    "system": {
                      "activities": [
                        {
                          "_id": "EXAMPLEID0000034",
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
                      ],
                      "uses": {
                        "spent": 0,
                        "max": "",
                        "recovery": []
                      },
                      "description": {
                        "value": "<p>A heavy metal head mounted to the end of a sturdy haft meant to deliver powerful, crushing blows capable of shattering armor and bone alike.</p>",
                        "chat": ""
                      },
                      "identifier": "mace",
                      "source": {
                        "book": "SRD 5.1",
                        "page": "",
                        "custom": "",
                        "license": "CC-BY-4.0",
                        "revision": 1,
                        "rules": "2014"
                      },
                      "identified": true,
                      "unidentified": {
                        "description": ""
                      },
                      "container": null,
                      "quantity": 1,
                      "weight": {
                        "value": 4,
                        "units": "lb"
                      },
                      "price": {
                        "value": 5,
                        "denomination": "gp"
                      },
                      "rarity": "",
                      "attunement": "",
                      "attuned": false,
                      "equipped": true,
                      "cover": null,
                      "crewed": false,
                      "hp": {
                        "conditions": "",
                        "dt": null,
                        "max": 0,
                        "value": 0
                      },
                      "ammunition": {},
                      "armor": {
                        "value": 10
                      },
                      "damage": {
                        "base": {
                          "number": 1,
                          "denomination": 6,
                          "bonus": "",
                          "types": [
                            "bludgeoning"
                          ],
                          "custom": {
                            "enabled": false,
                            "formula": ""
                          },
                          "scaling": {
                            "mode": "",
                            "number": null,
                            "formula": ""
                          }
                        },
                        "versatile": {
                          "number": null,
                          "denomination": null,
                          "bonus": "",
                          "types": [],
                          "custom": {
                            "enabled": false,
                            "formula": ""
                          },
                          "scaling": {
                            "mode": "",
                            "number": null,
                            "formula": ""
                          }
                        }
                      },
                      "magicalBonus": null,
                      "properties": [],
                      "proficient": null,
                      "range": {
                        "value": null,
                        "long": null,
                        "reach": 5,
                        "units": "ft"
                      },
                      "type": {
                        "value": "simpleM",
                        "baseItem": "mace"
                      }
                    },
                    "effects": [],
                    "folder": null,
                    "sort": 0,
                    "ownership": {
                      "default": 0
                    },
                    "flags": {
                      "midi-qol": {
                        "onUseMacroParts": {
                          "items": []
                        }
                      }
                    },
                    "_stats": {
                      "coreVersion": "12.343",
                      "systemId": "dnd5e",
                      "systemVersion": "4.4.4",
                      "createdTime": null,
                      "modifiedTime": null,
                      "lastModifiedBy": null,
                      "compendiumSource": "Compendium.dnd5e.items.Item.EXAMPLEID0000142",
                      "duplicateSource": null
                    }
                  }
                ],
                "effects": [],
                "flags": {}
              },
              "appendNumber": false,
              "prependAdjective": false,
              "width": 1,
              "height": 1,
              "texture": {
                "src": "icons/svg/mystery-man.svg",
                "anchorX": 0.5,
                "anchorY": 0.5,
                "offsetX": 0,
                "offsetY": 0,
                "fit": "contain",
                "scaleX": 1,
                "scaleY": 1,
                "rotation": 0,
                "tint": "#ffffff",
                "alphaThreshold": 0.75
              },
              "hexagonalShape": 0,
              "x": 200,
              "y": 200,
              "elevation": 0,
              "sort": 0,
              "locked": false,
              "lockRotation": false,
              "rotation": 0,
              "alpha": 1,
              "hidden": false,
              "disposition": -1,
              "displayBars": 0,
              "bar1": {
                "attribute": "attributes.hp"
              },
              "bar2": {
                "attribute": null
              },
              "light": {
                "negative": false,
                "priority": 0,
                "alpha": 0.5,
                "angle": 360,
                "bright": 0,
                "color": null,
                "coloration": 1,
                "dim": 0,
                "attenuation": 0.5,
                "luminosity": 0.5,
                "saturation": 0,
                "contrast": 0,
                "shadows": 0,
                "animation": {
                  "type": null,
                  "speed": 5,
                  "intensity": 5,
                  "reverse": false
                },
                "darkness": {
                  "min": 0,
                  "max": 1
                }
              },
              "sight": {
                "enabled": false,
                "range": 0,
                "angle": 360,
                "visionMode": "basic",
                "color": null,
                "attenuation": 0.1,
                "brightness": 0,
                "saturation": 0,
                "contrast": 0
              },
              "detectionModes": [],
              "occludable": {
                "radius": 0
              },
              "ring": {
                "enabled": false,
                "colors": {
                  "ring": null,
                  "background": null
                },
                "effects": 1,
                "subject": {
                  "scale": 1,
                  "texture": null
                }
              },
              "_regions": [],
              "flags": {}
            }
          ],
          "lights": [],
          "notes": [],
          "sounds": [],
          "regions": [],
          "templates": [],
          "tiles": [],
          "walls": [],
          "playlist": null,
          "playlistSound": null,
          "journal": null,
          "journalEntryPage": null,
          "weather": "",
          "folder": null,
          "sort": 0,
          "ownership": {
            "EXAMPLEID0000009": 3,
            "default": 0
          },
          "flags": {},
          "_stats": {
            "coreVersion": "12.343",
            "systemId": "dnd5e",
            "systemVersion": "4.4.4",
            "createdTime": 1735689713000,
            "modifiedTime": 1735689666000,
            "lastModifiedBy": "EXAMPLEID0000009",
            "compendiumSource": null,
            "duplicateSource": null
          }
        }
      ]
    }
  }
}
```

</VersionedExample>


---

## GET /get-folder

Get a specific folder by name

**Required scope:** `structure:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| name | string | ✓ | body, query | Name of the folder to retrieve |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The folder information and its contents

### Try It Out

<ApiTester
  method="GET"
  path="/get-folder"
  parameters={[{"name":"name","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/get-folder';
const params = {
  clientId: 'your-client-id',
  name: 'test-folder'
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
curl -X GET 'http://localhost:3010/get-folder?clientId=your-client-id&name=test-folder' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/get-folder'
params = {
    'clientId': 'your-client-id',
    'name': 'test-folder'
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
  const path = '/get-folder';
  const params = {
    clientId: 'your-client-id',
    name: 'test-folder'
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
  🔤/get-folder🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤name=test-folder🔤 ➡️ name
  🔤?🧲clientId🧲&🧲name🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /get-folder🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/get-folder">

**Status:** 200

```json
{
  "type": "get-folder-result",
  "requestId": "get-folder_1735689600000_1-0a1b2c3d",
  "data": {
    "id": "EXAMPLEID0000001",
    "uuid": "Folder.EXAMPLEID0000001",
    "name": "test-folder",
    "type": "Scene",
    "parentFolder": null,
    "contents": []
  }
}
```

</VersionedExample>


---

## POST /create-folder

Create a new folder

Creates one folder with name, or each folder of path. A request with no name and no path gets the error "'name' or 'path' is required". With path, for example Campaign/NPCs/Town, the module uses a folder that exists with the same name and type at each level, and makes each folder that is absent. The module compares names exactly, and the case of a letter counts. The module removes the spaces at the start and the end of each name, and a name of spaces only is an empty name. The response has the last folder of the path in data. With path, data also has path, and created: the IDs of the folders that this request made. The module checks the path and the depth before the first write. Foundry has a depth limit for folders, and a path that goes deeper gets an error and makes no folder. If Foundry refuses a folder after that, the folders that the request made stay, and the error names their IDs. Two requests with the same new path at the same time can make two sets of folders, because Foundry permits two folders with one name. The path parameter needs module 4.0.0.

**Required scope:** `structure:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| folderType | string | ✓ | body, query | Type of folder (Scene, Actor, Item, JournalEntry, RollTable, Cards, Macro, Playlist) |
| clientId | string |  | query | Client ID for the Foundry world |
| name | string |  | body, query | Name of the new folder. Give `name` or `path`, not the two. A name can contain `/` |
| path | string |  | body, query | Folder names with `/` between them, for example `Campaign/NPCs/Town`. The path starts at `parentFolderId`, or at the root. Each name has 1 to 255 characters, and a name of spaces only is an empty name. Give `name` or `path`, not the two. Needs module 4.0.0 |
| parentFolderId | string |  | body, query | ID of the parent folder (optional for root level) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The created folder information in data. With path: the last folder of the path, with path and created inside data

### Try It Out

<ApiTester
  method="POST"
  path="/create-folder"
  parameters={[{"name":"folderType","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"name","type":"string","required":false,"source":"body"},{"name":"path","type":"string","required":false,"source":"body"},{"name":"parentFolderId","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/create-folder';
const params = {
  clientId: 'your-client-id',
  name: 'test-folder',
  folderType: 'Scene'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'POST',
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
curl -X POST 'http://localhost:3010/create-folder?clientId=your-client-id&name=test-folder&folderType=Scene' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/create-folder'
params = {
    'clientId': 'your-client-id',
    'name': 'test-folder',
    'folderType': 'Scene'
}
url = f'{base_url}{path}'

response = requests.post(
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
  const path = '/create-folder';
  const params = {
    clientId: 'your-client-id',
    name: 'test-folder',
    folderType: 'Scene'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'post',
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
  🔤/create-folder🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤name=test-folder🔤 ➡️ name
  🔤folderType=Scene🔤 ➡️ folderType
  🔤?🧲clientId🧲&🧲name🧲&🧲folderType🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤POST /create-folder🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="POST" path="/create-folder">

**Status:** 200

```json
{
  "type": "create-folder-result",
  "requestId": "create-folder_1735689600000_1-0a1b2c3d",
  "data": {
    "id": "EXAMPLEID0000001",
    "uuid": "Folder.EXAMPLEID0000001",
    "name": "test-folder",
    "type": "Scene",
    "parentFolder": null
  }
}
```

</VersionedExample>


---

## DELETE /delete-folder

Delete a folder

**Required scope:** `structure:write`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| folderId | string | ✓ | body, query | ID of the folder to delete |
| clientId | string |  | query | Client ID for the Foundry world |
| deleteAll | boolean |  | body, query | Whether to delete all entities in the folder |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Deletion confirmation

### Try It Out

<ApiTester
  method="DELETE"
  path="/delete-folder"
  parameters={[{"name":"folderId","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"deleteAll","type":"boolean","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/delete-folder';
const params = {
  clientId: 'your-client-id',
  folderId: 'EXAMPLEID0000001'
};
const queryString = new URLSearchParams(params).toString();
const url = `${baseUrl}${path}?${queryString}`;

const response = await fetch(url, {
  method: 'DELETE',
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
curl -X DELETE 'http://localhost:3010/delete-folder?clientId=your-client-id&folderId=EXAMPLEID0000001' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/delete-folder'
params = {
    'clientId': 'your-client-id',
    'folderId': 'EXAMPLEID0000001'
}
url = f'{base_url}{path}'

response = requests.delete(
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
  const path = '/delete-folder';
  const params = {
    clientId: 'your-client-id',
    folderId: 'EXAMPLEID0000001'
  };
  const queryString = new URLSearchParams(params).toString();
  const url = `${baseUrl}${path}?${queryString}`;

  const response = await axios({
    method: 'delete',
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
  🔤/delete-folder🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤folderId=EXAMPLEID0000001🔤 ➡️ folderId
  🔤?🧲clientId🧲&🧲folderId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤DELETE /delete-folder🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="DELETE" path="/delete-folder">

**Status:** 200

```json
{
  "type": "delete-folder-result",
  "requestId": "delete-folder_1735689600000_1-0a1b2c3d",
  "data": {
    "deleted": true,
    "folderId": "EXAMPLEID0000001",
    "entitiesDeleted": 0,
    "foldersDeleted": 1
  }
}
```

</VersionedExample>


---

## GET /contents/:path

This route is deprecated

Use /structure with the path query parameter instead.

**Required scope:** `structure:read`

### Returns

**object** - Error message directing to use /structure endpoint

### Try It Out

<ApiTester
  method="GET"
  path="/contents/:path"
  parameters={[]}
/>

