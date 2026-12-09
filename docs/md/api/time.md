---
tag: time
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import ApiTester from '@site/src/components/ApiTester';

# Time

## GET /time

Get the current world time and date

Returns the world time in seconds. It also returns the calendar date when a timekeeping provider supplies one. The endpoint uses the first provider that is available. The order starts with Seasons & Stars, then the Simple Calendar module (date components, season, and moon phases). Then it tries Calendaria, then the built-in calendar of Foundry v13+ (game.time.calendar). If no provider is available, the response gives bare world-time seconds. The response includes the source, a display string for a human reader, and structured components (year, month, day, weekday, hour, minute, season).

**Required scope:** `world:info`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The world time in seconds, with date/time components and calendar structure when a calendar is available

### Try It Out

<ApiTester
  method="GET"
  path="/time"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/time';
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
curl -X GET 'http://localhost:3010/time?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json"
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/time'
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
  const path = '/time';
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
  🔤/time🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Build HTTP request
  🔤GET /time🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌n❌r❌n🔤 ➡️ request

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

<VersionedExample method="GET" path="/time">

**Status:** 200

```json
{
  "source": "simple-calendar",
  "worldTime": 86400,
  "display": "January 02, 1970 00:00:00",
  "components": {
    "year": 1970,
    "month": 1,
    "monthName": "January",
    "day": 2,
    "weekday": 5,
    "weekdayName": "Friday",
    "hour": 0,
    "minute": 0,
    "second": 0,
    "seasonName": "Winter"
  },
  "sunrise": 108000,
  "sunset": 151200,
  "moons": [
    {
      "name": "Moon",
      "phase": "Waning Crescent",
      "icon": "waning-crescent"
    }
  ],
  "type": "get-time-result",
  "requestId": "get-time_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## PUT /time

Set the world time

Sets the world clock to an absolute time in seconds. When a claimed user handles the request, that user must be a GM.

**Required scope:** `world:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| time | number | ✓ | body | Absolute world time in seconds |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The new world time

### Try It Out

<ApiTester
  method="PUT"
  path="/time"
  parameters={[{"name":"time","type":"number","required":true,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/time';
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
      "time": 86400
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X PUT 'http://localhost:3010/time?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"time":86400}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/time'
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
      "time": 86400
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
  const path = '/time';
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
        "time": 86400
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
  🔤/time🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"time":86400}🔤 ➡️ body

  💭 Build HTTP request
  🔤PUT /time🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="PUT" path="/time">

**Status:** 200

```json
{
  "worldTime": 86400,
  "type": "set-time-result",
  "requestId": "set-time_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## PUT /time/date

Set the calendar date

Sets the in-world clock to an absolute date. Month and day are 1-based to match the GET /time response. Omitted components keep their current value. When a claimed user handles the request, that user must be a GM.

**Required scope:** `world:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| year | number |  | body | Absolute year |
| month | number |  | body | Month of year (1-based) |
| day | number |  | body | Day of month (1-based) |
| hour | number |  | body | Hour of day |
| minute | number |  | body | Minute of hour |
| second | number |  | body | Second of minute |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The new date/time components

### Try It Out

<ApiTester
  method="PUT"
  path="/time/date"
  parameters={[{"name":"year","type":"number","required":false,"source":"body"},{"name":"month","type":"number","required":false,"source":"body"},{"name":"day","type":"number","required":false,"source":"body"},{"name":"hour","type":"number","required":false,"source":"body"},{"name":"minute","type":"number","required":false,"source":"body"},{"name":"second","type":"number","required":false,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/time/date';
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
      "hour": 10,
      "minute": 30,
      "second": 0
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X PUT 'http://localhost:3010/time/date?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"hour":10,"minute":30,"second":0}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/time/date'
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
      "hour": 10,
      "minute": 30,
      "second": 0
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
  const path = '/time/date';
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
        "hour": 10,
        "minute": 30,
        "second": 0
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
  🔤/time/date🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"hour":10,"minute":30,"second":0}🔤 ➡️ body

  💭 Build HTTP request
  🔤PUT /time/date🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="PUT" path="/time/date">

**Status:** 200

```json
{
  "source": "simple-calendar",
  "worldTime": 124200,
  "display": "January 02, 1970 10:30:00",
  "components": {
    "year": 1970,
    "month": 1,
    "monthName": "January",
    "day": 2,
    "weekday": 5,
    "weekdayName": "Friday",
    "hour": 10,
    "minute": 30,
    "second": 0,
    "seasonName": "Winter"
  },
  "sunrise": 108000,
  "sunset": 151200,
  "moons": [
    {
      "name": "Moon",
      "phase": "Waning Crescent",
      "icon": "waning-crescent"
    }
  ],
  "type": "set-time-date-result",
  "requestId": "set-time-date_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## POST /time/advance

Advance the world time

Advances the in-world clock by a duration. Give bare seconds, or give years, months, weeks, days, hours, minutes, and seconds together. The month lengths come from the active calendar. If a timekeeping module is installed, the clock change goes through that module. A negative value moves the clock back. When a claimed user handles the request, that user must be a GM.

**Required scope:** `world:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| seconds | number |  | body | Number of seconds to advance (negative to rewind) |
| minutes | number |  | body | Number of minutes to advance |
| hours | number |  | body | Number of hours to advance |
| days | number |  | body | Number of days to advance |
| weeks | number |  | body | Number of weeks to advance |
| months | number |  | body | Number of months to advance (calendar-aware month lengths) |
| years | number |  | body | Number of years to advance |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The number of seconds advanced and the new date/time

### Try It Out

<ApiTester
  method="POST"
  path="/time/advance"
  parameters={[{"name":"seconds","type":"number","required":false,"source":"body"},{"name":"minutes","type":"number","required":false,"source":"body"},{"name":"hours","type":"number","required":false,"source":"body"},{"name":"days","type":"number","required":false,"source":"body"},{"name":"weeks","type":"number","required":false,"source":"body"},{"name":"months","type":"number","required":false,"source":"body"},{"name":"years","type":"number","required":false,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/time/advance';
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
      "seconds": 3600
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/time/advance?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"seconds":3600}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/time/advance'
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
      "seconds": 3600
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
  const path = '/time/advance';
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
        "seconds": 3600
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
  🔤/time/advance🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"seconds":3600}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /time/advance🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/time/advance">

**Status:** 200

```json
{
  "advancedSeconds": 3600,
  "source": "simple-calendar",
  "worldTime": 90000,
  "display": "January 02, 1970 01:00:00",
  "components": {
    "year": 1970,
    "month": 1,
    "monthName": "January",
    "day": 2,
    "weekday": 5,
    "weekdayName": "Friday",
    "hour": 1,
    "minute": 0,
    "second": 0,
    "seasonName": "Winter"
  },
  "sunrise": 108000,
  "sunset": 151200,
  "moons": [
    {
      "name": "Moon",
      "phase": "Waning Crescent",
      "icon": "waning-crescent"
    }
  ],
  "type": "advance-time-result",
  "requestId": "advance-time_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


---

## POST /time/advance-to

Advance to the next time of day

Computes the timestamp of the next dawn, noon, dusk, or midnight, or of an explicit hour, then moves the clock to it. If Simple Calendar is installed, dawn and dusk use its season-aware sunrise and sunset. Set advance=false to compute the target timestamp but keep the clock where it is. This endpoint supports flows such as "long rest until dawn". When a claimed user handles the request, that user must be a GM, unless advance is false.

**Required scope:** `world:control`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| target | string |  | body | Time of day: dawn, noon, dusk, or midnight (default: dawn) |
| hour | number |  | body | Explicit target hour (overrides target) |
| advance | boolean |  | body | Set false to compute the target without advancing (default: true) |
| clientId | string |  | query | Client ID for the Foundry world |
| userId | string |  | query, body | Foundry user ID or username to scope permissions (omit for GM-level access) |

### Returns

**object** - The computed target world time and the seconds advanced

### Try It Out

<ApiTester
  method="POST"
  path="/time/advance-to"
  parameters={[{"name":"target","type":"string","required":false,"source":"body"},{"name":"hour","type":"number","required":false,"source":"body"},{"name":"advance","type":"boolean","required":false,"source":"body"},{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"userId","type":"string","required":false,"source":"query"}]}
/>

### Code Examples

<Tabs groupId="programming-language">
<TabItem value="javascript" label="JavaScript">

```javascript
const baseUrl = 'http://localhost:3010';
const path = '/time/advance-to';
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
      "target": "dawn",
      "advance": false
    })
});
const data = await response.json();
console.log(data);
```

</TabItem>
<TabItem value="curl" label="cURL">

```bash
curl -X POST 'http://localhost:3010/time/advance-to?clientId=your-client-id' \
  -H "x-api-key: your-api-key-here" \
  -H "Content-Type: application/json" \
  -d '{"target":"dawn","advance":false}'
```

</TabItem>
<TabItem value="python" label="Python">

```python
import requests

base_url = 'http://localhost:3010'
path = '/time/advance-to'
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
      "target": "dawn",
      "advance": False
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
  const path = '/time/advance-to';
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
        "target": "dawn",
        "advance": false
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
  🔤/time/advance-to🔤 ➡️ path

  💭 Query parameters
  🔤clientId=your-client-id🔤 ➡️ clientId
  🔤?🧲clientId🧲🔤 ➡️ queryString

  💭 Request body
  🔤{"target":"dawn","advance":false}🔤 ➡️ body

  💭 Build HTTP request
  🔤POST /time/advance-to🧲queryString🧲 HTTP/1.1❌r❌nHost: localhost:3010❌r❌nx-api-key: your-api-key-here❌r❌nContent-Type: application/json❌r❌nContent-Length: 12❌r❌n❌r❌n🧲body🧲🔤 ➡️ request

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

<VersionedExample method="POST" path="/time/advance-to">

**Status:** 200

```json
{
  "target": "dawn",
  "advanced": false,
  "deltaSeconds": 70200,
  "targetWorldTime": 194400,
  "source": "simple-calendar",
  "worldTime": 124200,
  "display": "January 02, 1970 10:30:00",
  "components": {
    "year": 1970,
    "month": 1,
    "monthName": "January",
    "day": 2,
    "weekday": 5,
    "weekdayName": "Friday",
    "hour": 10,
    "minute": 30,
    "second": 0,
    "seasonName": "Winter"
  },
  "sunrise": 108000,
  "sunset": 151200,
  "moons": [
    {
      "name": "Moon",
      "phase": "Waning Crescent",
      "icon": "waning-crescent"
    }
  ],
  "type": "advance-time-to-result",
  "requestId": "advance-time-to_1735689600000_1-0a1b2c3d"
}
```

</VersionedExample>


