---
tag: events
---
import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';


import SseTester from '@site/src/components/SseTester';

# Events

## GET /hooks/subscribe

Subscribe to real-time events via Server-Sent Events (SSE)

Opens a persistent SSE connection for the specified event type. Supported event types: hooks (all Foundry hooks), combat, actor, scene. The hooks, actor and scene streams carry unfiltered document data, thus an API key bound to a Foundry user gets 403 on them. Use an unbound key. The combat stream stays open to a bound key. The relay filters it: a hidden combatant comes through only when the bound user owns it. This is the rule that GET /encounters applies, thus the stream and that route agree. The relay needs the visibility data that the Foundry module sends with each combat event. A module that is too old to send it gets one error event, and no combat events, on a bound key.

**Required scope:** `events:subscribe`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| hooks | string |  | query | Comma-separated hook names to filter (hooks type only) |
| encounterId | string |  | query | Filter by encounter ID (combat type only) |
| actorUuid | string |  | query | Actor UUID to subscribe to. It applies to the actor type only, and it is optional. Omit it to receive the events of every actor on this client |
| sceneId | string |  | query | Scene ID to filter (scene type only) |

### Returns

**SSE stream** - SSE event stream

### Try It Out

<SseTester
  path="/hooks/subscribe"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"hooks","type":"string","required":false,"source":"query"},{"name":"encounterId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"query"},{"name":"sceneId","type":"string","required":false,"source":"query"}]}
/>

---

## GET /encounters/subscribe

Subscribe to real-time events via Server-Sent Events (SSE)

Opens a persistent SSE connection for the specified event type. Supported event types: hooks (all Foundry hooks), combat, actor, scene. The hooks, actor and scene streams carry unfiltered document data, thus an API key bound to a Foundry user gets 403 on them. Use an unbound key. The combat stream stays open to a bound key. The relay filters it: a hidden combatant comes through only when the bound user owns it. This is the rule that GET /encounters applies, thus the stream and that route agree. The relay needs the visibility data that the Foundry module sends with each combat event. A module that is too old to send it gets one error event, and no combat events, on a bound key.

**Required scope:** `events:subscribe`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| hooks | string |  | query | Comma-separated hook names to filter (hooks type only) |
| encounterId | string |  | query | Filter by encounter ID (combat type only) |
| actorUuid | string |  | query | Actor UUID to subscribe to. It applies to the actor type only, and it is optional. Omit it to receive the events of every actor on this client |
| sceneId | string |  | query | Scene ID to filter (scene type only) |

### Returns

**SSE stream** - SSE event stream

### Try It Out

<SseTester
  path="/encounters/subscribe"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"hooks","type":"string","required":false,"source":"query"},{"name":"encounterId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"query"},{"name":"sceneId","type":"string","required":false,"source":"query"}]}
/>

---

## GET /actor/subscribe

Subscribe to real-time events via Server-Sent Events (SSE)

Opens a persistent SSE connection for the specified event type. Supported event types: hooks (all Foundry hooks), combat, actor, scene. The hooks, actor and scene streams carry unfiltered document data, thus an API key bound to a Foundry user gets 403 on them. Use an unbound key. The combat stream stays open to a bound key. The relay filters it: a hidden combatant comes through only when the bound user owns it. This is the rule that GET /encounters applies, thus the stream and that route agree. The relay needs the visibility data that the Foundry module sends with each combat event. A module that is too old to send it gets one error event, and no combat events, on a bound key.

**Required scope:** `events:subscribe`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| hooks | string |  | query | Comma-separated hook names to filter (hooks type only) |
| encounterId | string |  | query | Filter by encounter ID (combat type only) |
| actorUuid | string |  | query | Actor UUID to subscribe to. It applies to the actor type only, and it is optional. Omit it to receive the events of every actor on this client |
| sceneId | string |  | query | Scene ID to filter (scene type only) |

### Returns

**SSE stream** - SSE event stream

### Try It Out

<SseTester
  path="/actor/subscribe"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"hooks","type":"string","required":false,"source":"query"},{"name":"encounterId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"query"},{"name":"sceneId","type":"string","required":false,"source":"query"}]}
/>

---

## GET /scene/subscribe

Subscribe to real-time events via Server-Sent Events (SSE)

Opens a persistent SSE connection for the specified event type. Supported event types: hooks (all Foundry hooks), combat, actor, scene. The hooks, actor and scene streams carry unfiltered document data, thus an API key bound to a Foundry user gets 403 on them. Use an unbound key. The combat stream stays open to a bound key. The relay filters it: a hidden combatant comes through only when the bound user owns it. This is the rule that GET /encounters applies, thus the stream and that route agree. The relay needs the visibility data that the Foundry module sends with each combat event. A module that is too old to send it gets one error event, and no combat events, on a bound key.

**Required scope:** `events:subscribe`

### Parameters

| Name | Type | Required | Source | Description |
|------|------|----------|--------|-------------|
| clientId | string |  | query | Client ID for the Foundry world |
| hooks | string |  | query | Comma-separated hook names to filter (hooks type only) |
| encounterId | string |  | query | Filter by encounter ID (combat type only) |
| actorUuid | string |  | query | Actor UUID to subscribe to. It applies to the actor type only, and it is optional. Omit it to receive the events of every actor on this client |
| sceneId | string |  | query | Scene ID to filter (scene type only) |

### Returns

**SSE stream** - SSE event stream

### Try It Out

<SseTester
  path="/scene/subscribe"
  parameters={[{"name":"clientId","type":"string","required":false,"source":"query"},{"name":"hooks","type":"string","required":false,"source":"query"},{"name":"encounterId","type":"string","required":false,"source":"query"},{"name":"actorUuid","type":"string","required":false,"source":"query"},{"name":"sceneId","type":"string","required":false,"source":"query"}]}
/>

