---
tag: playlist
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Playlist

## GET /playlists

Get all playlists

Returns all playlists in the world with their sounds. Each playlist includes its play state, its mode, and its volume.

**Required scope:** `playlist:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**array** - Array of playlists with their sounds

### Try It Out

<ApiTester
  method="GET"
  path="/playlists"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/playlists';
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
curl -X GET 'http://localhost:3010/playlists?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/playlists'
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
  const path = '/playlists';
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
  🔤/playlists🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /playlists🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/playlists">

**Status:** 200

```json
{
  "type": "get-playlists-result",
  "requestId": "get-playlists_1735689600000_1-0a1b2c3d",
  "data": {
    "playlists": [
      {
        "id": "EXAMPLEID0000001",
        "name": "test-rest-api-playlist",
        "description": "",
        "playing": false,
        "mode": 0,
        "fade": null,
        "folder": null,
        "sorting": "a",
        "sounds": [
          {
            "id": "EXAMPLEID0000002",
            "name": "test-sound",
            "path": "sounds/dice.wav",
            "playing": false,
            "volume": 0.5,
            "repeat": false,
            "fade": null
          }
        ]
      }
    ]
  }
}
```

</VersionedExample>


---

## POST /playlist/play

Play a playlist or specific sound

Plays a full playlist, or one sound in it. Identify the playlist by ID or by name. To play one track only, also give the sound ID or the sound name.

**Required scope:** `playlist:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| playlistId | string |  | body, query | ID of the playlist (optional if playlistName provided) |
| playlistName | string |  | body, query | Name of the playlist (optional if playlistId provided) |
| soundId | string |  | body, query | ID of a specific sound to play within the playlist |
| soundName | string |  | body, query | Name of a specific sound to play (optional if soundId provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Playback status confirmation

### Try It Out

<ApiTester
  method="POST"
  path="/playlist/play"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"playlistId","type":"string","required":false,"source":"body"},{"name":"playlistName","type":"string","required":false,"source":"body"},{"name":"soundId","type":"string","required":false,"source":"body"},{"name":"soundName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/playlist/play';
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
      "playlistName": "test-rest-api-playlist"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/playlist/play?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"playlistName":"test-rest-api-playlist"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/playlist/play'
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
      "playlistName": "test-rest-api-playlist"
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
  const path = '/playlist/play';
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
        "playlistName": "test-rest-api-playlist"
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
  🔤/playlist/play🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"playlistName":"test-rest-api-playlist"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /playlist/play🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/playlist/play">

**Status:** 200

```json
{
  "type": "playlist-play-result",
  "requestId": "playlist-play_1735689600000_1-0a1b2c3d",
  "data": {
    "playlist": {
      "id": "EXAMPLEID0000001",
      "name": "test-rest-api-playlist",
      "description": "",
      "playing": true,
      "mode": 0,
      "fade": null,
      "folder": null,
      "sorting": "a",
      "sounds": [
        {
          "id": "EXAMPLEID0000002",
          "name": "test-sound",
          "path": "sounds/dice.wav",
          "playing": true,
          "volume": 0.5,
          "repeat": false,
          "fade": null
        }
      ]
    }
  }
}
```

</VersionedExample>


---

## POST /playlist/stop

Stop a playlist

Stops the specified playlist.

**Required scope:** `playlist:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| playlistId | string |  | body, query | ID of the playlist (optional if playlistName provided) |
| playlistName | string |  | body, query | Name of the playlist (optional if playlistId provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Stop confirmation

### Try It Out

<ApiTester
  method="POST"
  path="/playlist/stop"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"playlistId","type":"string","required":false,"source":"body"},{"name":"playlistName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/playlist/stop';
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
      "playlistName": "test-rest-api-playlist"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/playlist/stop?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"playlistName":"test-rest-api-playlist"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/playlist/stop'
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
      "playlistName": "test-rest-api-playlist"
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
  const path = '/playlist/stop';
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
        "playlistName": "test-rest-api-playlist"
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
  🔤/playlist/stop🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"playlistName":"test-rest-api-playlist"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /playlist/stop🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/playlist/stop">

**Status:** 200

```json
{
  "type": "playlist-stop-result",
  "requestId": "playlist-stop_1735689600000_1-0a1b2c3d",
  "data": {
    "playlist": {
      "id": "EXAMPLEID0000001",
      "name": "test-rest-api-playlist",
      "description": "",
      "playing": false,
      "mode": 0,
      "fade": null,
      "folder": null,
      "sorting": "a",
      "sounds": [
        {
          "id": "EXAMPLEID0000002",
          "name": "test-sound",
          "path": "sounds/dice.wav",
          "playing": false,
          "volume": 0.5,
          "repeat": false,
          "fade": null
        }
      ]
    }
  }
}
```

</VersionedExample>


---

## POST /playlist/next

Skip to next track in a playlist

Moves to the next sound in the specified playlist.

**Required scope:** `playlist:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| playlistId | string |  | body, query | ID of the playlist (optional if playlistName provided) |
| playlistName | string |  | body, query | Name of the playlist (optional if playlistId provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Next track information

### Try It Out

<ApiTester
  method="POST"
  path="/playlist/next"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"playlistId","type":"string","required":false,"source":"body"},{"name":"playlistName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/playlist/next';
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
      "playlistName": "test-rest-api-playlist"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/playlist/next?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"playlistName":"test-rest-api-playlist"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/playlist/next'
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
      "playlistName": "test-rest-api-playlist"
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
  const path = '/playlist/next';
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
        "playlistName": "test-rest-api-playlist"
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
  🔤/playlist/next🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"playlistName":"test-rest-api-playlist"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /playlist/next🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/playlist/next">

**Status:** 200

```json
{
  "type": "playlist-next-result",
  "requestId": "playlist-next_1735689600000_1-0a1b2c3d",
  "data": {
    "playlist": {
      "id": "EXAMPLEID0000001",
      "name": "test-rest-api-playlist",
      "description": "",
      "playing": true,
      "mode": 0,
      "fade": null,
      "folder": null,
      "sorting": "a",
      "sounds": [
        {
          "id": "EXAMPLEID0000002",
          "name": "test-sound",
          "path": "sounds/dice.wav",
          "playing": true,
          "volume": 0.5,
          "repeat": false,
          "fade": null
        }
      ]
    }
  }
}
```

</VersionedExample>


---

## POST /playlist/volume

Set volume for a playlist or specific sound

Sets the volume of a full playlist, or of one sound in it. Give the volume as a float from 0 (silent) to 1 (full volume).

**Required scope:** `playlist:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| volume | number | ✓ | body, query | Volume level from 0.0 (silent) to 1.0 (full volume) |
| clientId | string |  | query | Client ID for the Foundry world |
| playlistId | string |  | body, query | ID of the playlist (optional if playlistName provided) |
| playlistName | string |  | body, query | Name of the playlist (optional if playlistId provided) |
| soundId | string |  | body, query | ID of a specific sound to adjust volume for |
| soundName | string |  | body, query | Name of a specific sound to adjust volume for (optional if soundId provided) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Updated volume level

### Try It Out

<ApiTester
  method="POST"
  path="/playlist/volume"
  parameters={[{"name":"volume","type":"number","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"playlistId","type":"string","required":false,"source":"body"},{"name":"playlistName","type":"string","required":false,"source":"body"},{"name":"soundId","type":"string","required":false,"source":"body"},{"name":"soundName","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/playlist/volume';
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
      "playlistName": "test-rest-api-playlist",
      "volume": 0.75
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/playlist/volume?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"playlistName":"test-rest-api-playlist","volume":0.75}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/playlist/volume'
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
      "playlistName": "test-rest-api-playlist",
      "volume": 0.75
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
  const path = '/playlist/volume';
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
        "playlistName": "test-rest-api-playlist",
        "volume": 0.75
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
  🔤/playlist/volume🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"playlistName":"test-rest-api-playlist","volume":0.75}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /playlist/volume🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/playlist/volume">

**Status:** 200

```json
{
  "type": "playlist-volume-result",
  "requestId": "playlist-volume_1735689600000_1-0a1b2c3d",
  "data": {
    "playlist": {
      "id": "EXAMPLEID0000001",
      "name": "test-rest-api-playlist",
      "description": "",
      "playing": true,
      "mode": 0,
      "fade": null,
      "folder": null,
      "sorting": "a",
      "sounds": [
        {
          "id": "EXAMPLEID0000002",
          "name": "test-sound",
          "path": "sounds/dice.wav",
          "playing": true,
          "volume": 0.5,
          "repeat": false,
          "fade": null
        }
      ]
    }
  }
}
```

</VersionedExample>


---

## POST /play-sound

Play a one-shot sound effect

Plays an audio file one time by its path. Use this endpoint for sound effects, ambient sounds, or any audio that is not part of a playlist.

**Required scope:** `playlist:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| src | string | ✓ | body, query | Path to the audio file (e.g., "sounds/effect.mp3") |
| clientId | string |  | query | Client ID for the Foundry world |
| volume | number |  | body, query | Volume from 0.0 to 1.0 (default: 0.5) |
| loop | boolean |  | body, query | Whether to loop the sound (default: false) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Playback confirmation

### Try It Out

<ApiTester
  method="POST"
  path="/play-sound"
  parameters={[{"name":"src","type":"string","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"volume","type":"number","required":false,"source":"body"},{"name":"loop","type":"boolean","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/play-sound';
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
      "src": "sounds/dice.wav",
      "volume": 0.3,
      "loop": false
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/play-sound?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"src":"sounds/dice.wav","volume":0.3,"loop":false}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/play-sound'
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
      "src": "sounds/dice.wav",
      "volume": 0.3,
      "loop": False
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
  const path = '/play-sound';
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
        "src": "sounds/dice.wav",
        "volume": 0.3,
        "loop": false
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
  🔤/play-sound🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"src":"sounds/dice.wav","volume":0.3,"loop":false}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /play-sound🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/play-sound">

**Status:** 200

```json
{
  "type": "play-sound-result",
  "requestId": "play-sound_1735689600000_1-0a1b2c3d",
  "data": {
    "src": "sounds/dice.wav",
    "volume": 0.3,
    "loop": false
  }
}
```

</VersionedExample>


---

## POST /stop-sound

Stop a playing sound

Stops one active sound, found by its source path. If you omit src, this endpoint stops all active sounds.

**Required scope:** `playlist:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| src | string |  | body, query | Path to the audio file to stop (omit to stop all sounds) |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - Stop confirmation

### Try It Out

<ApiTester
  method="POST"
  path="/stop-sound"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"src","type":"string","required":false,"source":"body"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/stop-sound';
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
      "src": "sounds/dice.wav"
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/stop-sound?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"src":"sounds/dice.wav"}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/stop-sound'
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
      "src": "sounds/dice.wav"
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
  const path = '/stop-sound';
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
        "src": "sounds/dice.wav"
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
  🔤/stop-sound🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"src":"sounds/dice.wav"}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /stop-sound🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/stop-sound">

**Status:** 200

```json
{
  "type": "stop-sound-result",
  "requestId": "stop-sound_1735689600000_1-0a1b2c3d",
  "data": {
    "stopped": 0,
    "src": "sounds/dice.wav"
  }
}
```

</VersionedExample>


