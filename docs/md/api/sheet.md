---
tag: sheet
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Sheet

## GET /sheet

Get actor sheet as screenshot image

Captures the rendered actor sheet and returns it as a PNG or JPEG image. Works on both Foundry v12 and v13+.

**Required scope:** `sheet:read`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| uuid | string |  | query | The UUID of the entity to screenshot |
| selected | boolean |  | query | Whether to screenshot the sheet of the selected entity |
| actor | boolean |  | query | Whether to use the actor of the selected token when selected is true |
| clientId | string |  | query | Client ID for the Foundry world |
| format | string |  | query | Image format: png or jpeg (default: png) |
| quality | number |  | query | Image quality 0-1 for JPEG (default: 0.9) |
| scale | number |  | query | Capture scale factor (default: 1) |
| userId | string |  | query | Foundry user ID or username to scope permissions (omit for GM-level access). A key that is bound to a Foundry user always reads as that user |

### Returns

**binary** - The sheet screenshot as an image

### Try It Out

<ApiTester
  method="GET"
  path="/sheet"
  parameters={[{"name":"uuid","type":"string","required":false,"source":"query"},{"name":"selected","type":"boolean","required":false,"source":"query"},{"name":"actor","type":"boolean","required":false,"source":"query"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"format","type":"string","required":false,"source":"query"},{"name":"quality","type":"number","required":false,"source":"query"},{"name":"scale","type":"number","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/sheet';
const params = {
  clientId: 'your-client-id',
  uuid: 'Actor.EXAMPLEID0000001',
  format: 'png'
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
curl -X GET 'http://localhost:3010/sheet?clientId=your-client-id&uuid=Actor.EXAMPLEID0000001&format=png' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/sheet'
params = {
    'clientId': 'your-client-id',
    'uuid': 'Actor.EXAMPLEID0000001',
    'format': 'png'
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
  const path = '/sheet';
  const params = {
    clientId: 'your-client-id',
    uuid: 'Actor.EXAMPLEID0000001',
    format: 'png'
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
  🔤/sheet🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤uuid=Actor.EXAMPLEID0000001🔤 ➡️ uuid
  🔤format=png🔤 ➡️ format
  🔤?🧲clientId🧲&🧲uuid🧲&🧲format🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /sheet🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/sheet">

**Status:** 200

```json
"<binary image data omitted>"
```

</VersionedExample>


