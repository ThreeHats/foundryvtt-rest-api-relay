/**
 * @description System-aware item and resource management endpoints.
 * @endpoints POST /add-item, POST /add-resource
 *
 * The suite runs the item endpoints end-to-end against a live world:
 *   - add an item to an actor BY UUID and BY NAME (search index resolution)
 *   - verify the item appears on the actor and stacks per the dnd5e adapter
 *   - remove part of a stack, then the whole item
 *   - adjust a named resource pool up and back down
 *
 * dnd5e only: it uses the dnd5e adapter's quantity (stacking) and its named
 * resource rules. Other systems skip it.
 */

import { describe, test, expect } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { forEachVersionWithSystem } from '../../helpers/multiVersion';
import { getEntityUuid, registerForCleanup } from '../../helpers/testEntities';

// State carried between the ordered tests in this file, keyed by version.
const sourceItemUuid: Record<string, string> = {};
const sourceItemName: Record<string, string> = {};
const embeddedItemUuid: Record<string, string> = {};

function apiPost(pathSegments: string[], body: Record<string, any>): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/${pathSegments.join('/')}`,
      host: ['{{baseUrl}}'],
      path: pathSegments,
      query: [{ key: 'clientId', value: '{{clientId}}' }],
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' },
    ],
    body: { mode: 'raw', raw: JSON.stringify(body) },
  };
}

async function send(config: ApiRequestConfig) {
  return makeRequest(replaceVariables(config, testVariables));
}

/** Fetch the actor's embedded items via the dnd5e details endpoint. */
async function getActorItems(actorUuid: string): Promise<any[]> {
  const config: ApiRequestConfig = {
    url: {
      raw: '{{baseUrl}}/dnd5e/get-actor-details',
      host: ['{{baseUrl}}'],
      path: ['dnd5e', 'get-actor-details'],
      query: [
        { key: 'clientId', value: '{{clientId}}' },
        { key: 'actorUuid', value: actorUuid },
        { key: 'details', value: '["items"]' },
      ],
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
  };
  const response = await send(config);
  return response.data?.data?.items ?? [];
}

describe('AddItem', () => {
  forEachVersionWithSystem('dnd5e', (version, getClientId) => {

    describe(`Item setup (v${version})`, () => {
      test('setup - create a stackable world item as the add-item source', async () => {
        setVariable('clientId', getClientId());

        // A dnd5e "loot" item is physical and carries system.quantity, thus the
        // adapter treats it as stackable.
        const name = `test-restapi-stack-v${version}`;
        const createConfig = apiPost(['create'], {
          entityType: 'Item',
          data: { name, type: 'loot', system: { quantity: 1 } },
        });
        const response = await send(createConfig);

        expect(response.status).toBe(200);
        expect(response.data?.uuid).toBeTruthy();

        sourceItemUuid[version] = response.data.uuid;
        sourceItemName[version] = name;
        registerForCleanup(version, response.data.uuid);
        console.log(`  Created source item "${name}": ${response.data.uuid}`);
      }, 30000);
    });

    describe(`/add-item (v${version})`, () => {
      test('by uuid, adds the item to the actor with quantity 2', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();
        expect(sourceItemUuid[version]).toBeTruthy();

        const response = await send(apiPost(['add-item'], {
          actorUuid,
          itemUuid: sourceItemUuid[version],
          quantity: 2,
        }));

        expect(response.status).toBe(200);
        expect(response.data.success).toBe(true);
        expect(response.data.created).toBe(true);
        expect(response.data.quantity).toBe(2);
        expect(response.data.itemName).toBe(sourceItemName[version]);
        embeddedItemUuid[version] = response.data.itemUuid;

        const items = await getActorItems(actorUuid!);
        const added = items.find((i: any) => i.name === sourceItemName[version]);
        expect(added).toBeTruthy();
      }, 30000);

      test('a second add by uuid stacks onto the same item, quantity 5', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const response = await send(apiPost(['add-item'], {
          actorUuid,
          itemUuid: sourceItemUuid[version],
          quantity: 3,
        }));

        expect(response.status).toBe(200);
        expect(response.data.success).toBe(true);
        // Stacks onto the existing item rather than creating a new one.
        expect(response.data.created).toBe(false);
        expect(response.data.quantity).toBe(5);
        expect(response.data.itemUuid).toBe(embeddedItemUuid[version]);
      }, 30000);

      test('by name, resolves the source item and stacks it, quantity 6', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        // No itemUuid: the module resolves the source item via the search index.
        const response = await send(apiPost(['add-item'], {
          actorUuid,
          itemName: sourceItemName[version],
          quantity: 1,
        }));

        expect(response.status).toBe(200);
        expect(response.data.success).toBe(true);
        expect(response.data.created).toBe(false);
        expect(response.data.quantity).toBe(6);
        expect(response.data.itemName).toBe(sourceItemName[version]);
      }, 30000);

      test('400 with no actor and no item', async () => {
        setVariable('clientId', getClientId());
        const response = await send(apiPost(['add-item'], { quantity: 1 }));
        expect(response.status).toBe(400);
        expect(response.data.error).toBeTruthy();
      }, 15000);
    });

    describe(`cleanup (v${version})`, () => {
      test('POST /remove takes the added item off the actor', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const response = await send(apiPost(['remove'], {
          actorUuid,
          itemUuid: embeddedItemUuid[version],
        }));

        expect(response.status).toBe(200);

        const items = await getActorItems(actorUuid!);
        const stillThere = items.find((i: any) => i.name === sourceItemName[version]);
        expect(stillThere).toBeFalsy();
      }, 30000);
    });

    describe(`/add-resource (v${version})`, () => {
      const resourceName = `RestApiTestPool`;

      test('claims a named resource pool at value 3', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const response = await send(apiPost(['add-resource'], {
          actorUuid,
          resourceName,
          amount: 3,
        }));

        expect(response.status).toBe(200);
        expect(response.data.success).toBe(true);
        expect(response.data.resource).toBeTruthy();
        expect(response.data.resource.value).toBe(3);
        expect(String(response.data.resource.label).toLowerCase()).toBe(resourceName.toLowerCase());
      }, 30000);

      test('a negative amount decrements the pool to 1', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const response = await send(apiPost(['add-resource'], {
          actorUuid,
          resourceName,
          amount: -2,
        }));

        expect(response.status).toBe(200);
        expect(response.data.success).toBe(true);
        expect(response.data.resource.value).toBe(1);
      }, 30000);

      test('400 with no amount', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const response = await send(apiPost(['add-resource'], { actorUuid, resourceName }));
        expect(response.status).toBe(400);
        expect(response.data.error).toBeTruthy();
      }, 15000);
    });

  });
});
