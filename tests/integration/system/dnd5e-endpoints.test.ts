/**
 * @description D&D 5th Edition system-specific endpoints.
 * @endpoints GET /dnd5e/get-actor-details, POST /dnd5e/modify-item-charges, POST /dnd5e/use-ability,
 *            POST /dnd5e/use-feature, POST /dnd5e/use-spell, POST /dnd5e/use-item, POST /dnd5e/modify-experience,
 *            POST /dnd5e/short-rest, POST /dnd5e/long-rest, POST /dnd5e/skill-check,
 *            POST /dnd5e/ability-save, POST /dnd5e/ability-check, POST /dnd5e/death-save,
 *            GET /dnd5e/concentration, POST /dnd5e/break-concentration, POST /dnd5e/concentration-save,
 *            POST /dnd5e/equip-item, POST /dnd5e/attune-item, POST /dnd5e/transfer-currency
 *
 * These tests run only on a Foundry instance with the dnd5e system. They use
 * actors from the dnd5e.heroes compendium, which carry features, spells, items
 * and full system data.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersionWithSystem } from '../../helpers/multiVersion';
import { getEntityUuid, registerForCleanup } from '../../helpers/testEntities';
import { getGlobalVariable } from '../../helpers/globalVariables';
import { setupSystemTestData } from '../../helpers/systemSetup';
import * as path from 'path';

const capturedExamples: any[] = [];

// Per version: did the concentration setup test succeed?
const concentrationReady: Record<string, boolean> = {};

// Per version: the item name that the inventory tests use.
const resolvedItemNames: Record<string, string> = {};

/**
 * Add a concentration effect to an actor with POST /effects.
 * It returns true on success.
 */
async function addConcentrationEffect(actorUuid: string): Promise<boolean> {
  const addConfig: ApiRequestConfig = {
    url: {
      raw: '{{baseUrl}}/effects',
      host: ['{{baseUrl}}'],
      path: ['effects'],
      query: [
        { key: 'clientId', value: '{{clientId}}' }
      ]
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' }
    ],
    body: {
      mode: 'raw',
      raw: JSON.stringify({
        uuid: actorUuid,
        effectData: {
          name: 'Concentrating',
          icon: 'icons/magic/light/orb-lightbulb-gray.webp',
          statuses: ['concentrating'],
          duration: { rounds: 10 },
          changes: []
        }
      })
    }
  };

  const resolved = replaceVariables(addConfig, testVariables);
  const response = await makeRequest(resolved);
  return response.status === 200;
}


/**
 * Pick an entry that the use-* endpoints can invoke.
 *
 * get-actor-details returns raw items, and the lists are not uniform: features
 * include class, subclass and background entries, and a character's feats are
 * mostly passive traits. Thus [0] picked entries like the Rock Gnome trait
 * "Tinker", which has no activity: the endpoint refused it, and the test read
 * that refusal as a product bug.
 *
 * dnd5e 4+ models "can this be used" as a non-empty activities collection.
 * Older data uses system.activation.type.
 */
function firstUsable(entries: any[] | undefined, kind: string): any {
  const list = Array.isArray(entries) ? entries : [];
  const usable = list.find((e: any) => {
    const activities = e?.system?.activities;
    const count = Array.isArray(activities)
      ? activities.length
      : activities && typeof activities === 'object'
        ? Object.keys(activities).length
        : 0;
    if (count > 0) return true;
    return !!e?.system?.activation?.type;
  });
  requirePrecondition(usable,
    `a usable ${kind} on the seeded actor — ${list.length} present but none has ` +
    `an activity (passive traits, classes and backgrounds cannot be used)`);
  return usable;
}

/**
 * The type of the first activity of an entry, or null when it has none.
 * The use-* endpoints run the first activity, thus this tells which d20 a
 * use rolls: 'attack' rolls an attack, 'check' rolls the actor's check.
 */
function firstActivityType(entry: any): string | null {
  const activities = entry?.system?.activities;
  const list = Array.isArray(activities)
    ? activities
    : activities && typeof activities === 'object'
      ? Object.values(activities)
      : [];
  return (list[0] as any)?.type ?? null;
}

describe('Dnd5e', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/dnd5e-examples.json');
      saveExamples(capturedExamples, outputPath);
      console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
    }
  });

  forEachVersionWithSystem('dnd5e', (version, getClientId) => {

    describe(`System setup (v${version})`, () => {
      test('setup - give the actor spells and consumables from a compendium', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const result = await setupSystemTestData(version, actorUuid!);
        console.log(`  Setup complete: spell=${result.spellName || 'none'}, consumable=${result.consumableName || 'none'}`);
      }, 30000);
    });

    describe(`/dnd5e/get-actor-details (v${version})`, () => {
      test('returns resources, items, features and spells for the actor', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/get-actor-details',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'get-actor-details'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! },
              { key: 'details', value: '["resources","items","features","spells"]' }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/get-actor-details');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('uuid', actorUuid);

        const details = captured.response.data.data;

        // Every requested section must come back: resources is a dnd5e system
        // object on both characters and NPCs, the other three are arrays.
        expect(details.resources).toBeTruthy();
        expect(Array.isArray(details.items)).toBe(true);
        expect(Array.isArray(details.features)).toBe(true);
        expect(Array.isArray(details.spells)).toBe(true);
      }, 15000);

      test('returns only items when details asks for items', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/get-actor-details',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'get-actor-details'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! },
              { key: 'details', value: '["items"]' }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const resolved = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolved);

        expect(response.status).toBe(200);
        expect(response.data.data).toHaveProperty('uuid', actorUuid);
        if (response.data.data.items) {
          expect(response.data.data.items).toBeInstanceOf(Array);
        }
        expect(response.data.data).not.toHaveProperty('spells');
        expect(response.data.data).not.toHaveProperty('features');
        expect(response.data.data).not.toHaveProperty('resources');
      });
    });

    describe(`/dnd5e/modify-experience (v${version})`, () => {
      test('adds 100 xp and returns oldXp and newXp', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/modify-experience',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'modify-experience'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              amount: 100
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/modify-experience - add');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('actorUuid');
        expect(captured.response.data.data).toHaveProperty('oldXp');
        expect(captured.response.data.data).toHaveProperty('newXp');
        expect(captured.response.data.data.newXp).toBe(captured.response.data.data.oldXp + 100);
      });

      test('a negative amount removes 100 xp', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/modify-experience',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'modify-experience'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              amount: -100
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/modify-experience - remove');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.data.newXp).toBe(captured.response.data.data.oldXp - 100);
      });
    });

    describe(`/dnd5e/modify-item-charges (v${version})`, () => {
      test('spends a charge, then restores it', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const detailsConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/get-actor-details',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'get-actor-details'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! },
              { key: 'details', value: '["items"]' }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const detailsResolved = replaceVariables(detailsConfig, testVariables);
        const detailsResponse = await makeRequest(detailsResolved);

        const items = detailsResponse.data?.data?.items || [];
        const chargeItem = items.find((i: any) => {
          const max = parseInt(i.system?.uses?.max);
          return max > 0;
        });

        requirePrecondition(chargeItem,
          `a seeded test actor for modify-item-charges (no items with charges found)`);

        console.log(`  Using item with charges: "${chargeItem.name}" (max: ${chargeItem.system.uses.max}, spent: ${chargeItem.system.uses.spent})`);

        const spendConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/modify-item-charges',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'modify-item-charges'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              itemName: chargeItem.name,
              amount: -1
            })
          }
        };

        const spendCaptured = await captureExample(spendConfig, testVariables, '/dnd5e/modify-item-charges');
        capturedExamples.push(spendCaptured);

        expect(spendCaptured.response.status).toBe(200);
        expect(spendCaptured.response.data).toHaveProperty('data');
        expect(spendCaptured.response.data.data).toHaveProperty('oldCharges');
        expect(spendCaptured.response.data.data).toHaveProperty('newCharges');

        const restoreConfig: ApiRequestConfig = {
          ...spendConfig,
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              itemName: chargeItem.name,
              amount: 1
            })
          }
        };

        const restoreResolved = replaceVariables(restoreConfig, testVariables);
        const restoreResponse = await makeRequest(restoreResolved);

        expect(restoreResponse.status).toBe(200);
        expect(restoreResponse.data.data).toHaveProperty('oldCharges');
        expect(restoreResponse.data.data).toHaveProperty('newCharges');
      }, 15000);
    });

    describe(`/dnd5e/use-item (v${version})`, () => {
      test('uses an item by name from the actor inventory', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const detailsConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/get-actor-details',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'get-actor-details'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! },
              { key: 'details', value: '["items"]' }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const detailsResolved = replaceVariables(detailsConfig, testVariables);
        const detailsResponse = await makeRequest(detailsResolved);

        expect(detailsResponse.status).toBe(200);
        requirePrecondition(detailsResponse.data.data?.items?.length,
          `a seeded test actor with items for use-item`);

        const itemName = firstUsable(detailsResponse.data.data.items, 'item').name;
        console.log(`  Using item: "${itemName}"`);

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/use-item',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'use-item'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              abilityName: itemName
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/use-item');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('ability', itemName);
      }, 15000);

      test('rolls two d20s for a weapon attack with advantage', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const detailsConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/get-actor-details',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'get-actor-details'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! },
              { key: 'details', value: '["items"]' }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const detailsResponse = await makeRequest(replaceVariables(detailsConfig, testVariables));
        expect(detailsResponse.status).toBe(200);

        const items: any[] = detailsResponse.data.data?.items ?? [];
        const weapon = items.find((i: any) => i.type === 'weapon' && firstActivityType(i) === 'attack');
        requirePrecondition(weapon,
          `a weapon with an attack activity on the seeded actor for use-item advantage`);

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/use-item',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'use-item'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              abilityName: weapon.name,
              advantage: true,
              bonus: '2'
            })
          }
        };

        const response = await makeRequest(replaceVariables(requestConfig, testVariables));

        expect(response.status).toBe(200);
        expect(response.data).toHaveProperty('data');

        const roll = response.data.data.roll;
        const d20 = roll?.dice?.find((d: any) => d.faces === 20);
        expect(d20).toBeTruthy();
        expect(d20.results.length).toBe(2);
      }, 20000);
    });

    describe(`/dnd5e/use-feature (v${version})`, () => {
      test('uses a feature by name', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const detailsConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/get-actor-details',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'get-actor-details'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! },
              { key: 'details', value: '["features"]' }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const detailsResolved = replaceVariables(detailsConfig, testVariables);
        const detailsResponse = await makeRequest(detailsResolved);

        expect(detailsResponse.status).toBe(200);
        requirePrecondition(detailsResponse.data.data?.features?.length,
          `a seeded test actor with features for use-feature`);

        const featureName = firstUsable(detailsResponse.data.data.features, 'feature').name;
        console.log(`  Using feature: "${featureName}"`);

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/use-feature',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'use-feature'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              abilityName: featureName
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/use-feature');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('ability', featureName);
      }, 15000);

      test('rolls the check of a check feature with two d20s under advantage', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        // Compendium heroes seldom have a feature whose activity is a check.
        // Thus the test makes a feat with one Dexterity check activity.
        const probeName = 'test-check-probe';
        const featData = {
          name: probeName,
          type: 'feat',
          system: {
            activities: {
              restapicheck0001: { _id: 'restapicheck0001', type: 'check', check: { ability: 'dex' } }
            }
          }
        };

        const createConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/create',
            host: ['{{baseUrl}}'],
            path: ['create'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ entityType: 'Item', data: featData })
          }
        };
        const createResponse = await makeRequest(replaceVariables(createConfig, testVariables));
        expect(createResponse.status).toBe(200);
        expect(createResponse.data?.uuid).toBeTruthy();
        registerForCleanup(version, createResponse.data.uuid);

        const giveConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/give',
            host: ['{{baseUrl}}'],
            path: ['give'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ toUuid: actorUuid, itemUuid: createResponse.data.uuid, quantity: 1 })
          }
        };
        const giveResponse = await makeRequest(replaceVariables(giveConfig, testVariables));
        expect(giveResponse.status).toBe(200);

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/use-feature',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'use-feature'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ actorUuid, abilityName: probeName, advantage: true, bonus: '2' })
          }
        };
        const response = await makeRequest(replaceVariables(requestConfig, testVariables));

        expect(response.status).toBe(200);
        expect(response.data).toHaveProperty('data');

        const roll = response.data.data.roll;
        const d20 = roll?.dice?.find((d: any) => d.faces === 20);
        expect(d20).toBeTruthy();
        expect(d20.results.length).toBe(2);
      }, 20000);
    });

    describe(`/dnd5e/use-spell (v${version})`, () => {
      test('uses a spell by name', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        // The setup test stores this name. Without it, find a spell on the actor.
        let spellName = getGlobalVariable(version, 'dnd5e_test_spell_name');

        if (!spellName) {
          const detailsConfig: ApiRequestConfig = {
            url: {
              raw: '{{baseUrl}}/dnd5e/get-actor-details',
              host: ['{{baseUrl}}'],
              path: ['dnd5e', 'get-actor-details'],
              query: [
                { key: 'clientId', value: '{{clientId}}' },
                { key: 'actorUuid', value: actorUuid! },
                { key: 'details', value: '["spells"]' }
              ]
            },
            method: 'GET',
            header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
          };
          const detailsResponse = await makeRequest(replaceVariables(detailsConfig, testVariables));
          spellName = firstUsable(detailsResponse.data?.data?.spells, 'spell').name;
        }

        requirePrecondition(spellName,
          `a seeded test actor for use-spell (actor has no spells (system setup may have failed))`);

        console.log(`  Using spell: "${spellName}"`);

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/use-spell',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'use-spell'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              abilityName: spellName
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/use-spell');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('ability', spellName);
      }, 15000);
    });

    describe(`/dnd5e/use-ability (v${version})`, () => {
      test('uses an item, feature or spell by name', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const detailsConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/get-actor-details',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'get-actor-details'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! },
              { key: 'details', value: '["items","features","spells"]' }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const detailsResolved = replaceVariables(detailsConfig, testVariables);
        const detailsResponse = await makeRequest(detailsResolved);
        const details = detailsResponse.data?.data || {};

        // Prefer an item, then a feature, then a spell.
        const ability = (details.items?.[0]) || (details.features?.[0]) || (details.spells?.[0]);
        requirePrecondition(ability,
          `a seeded test actor for use-ability (actor has no abilities)`);

        console.log(`  Using ability: "${ability.name}" (${ability.type})`);

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/use-ability',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'use-ability'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              abilityName: ability.name
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/use-ability');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('ability', ability.name);
      }, 15000);
    });

    describe(`/dnd5e/skill-check (v${version})`, () => {
      test('rolls a perception check and returns a numeric total', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/skill-check',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'skill-check'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              skill: 'prc'
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/skill-check');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('skill', 'prc');
        expect(captured.response.data.data).toHaveProperty('total');
        expect(typeof captured.response.data.data.total).toBe('number');
      }, 15000);

      test('rolls a stealth check with advantage', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/skill-check',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'skill-check'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              skill: 'ste',
              advantage: true
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/skill-check - advantage');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('skill', 'ste');
        expect(captured.response.data.data).toHaveProperty('total');
      }, 15000);

      test('400 for an unknown skill', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/skill-check',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'skill-check'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              skill: 'invalid_skill'
            })
          }
        };

        const resolved = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolved);

        expect(response.status).toBe(400);
        expect(response.data).toHaveProperty('error');
        expect(response.data.error).toMatch(/invalid skill/i);
      }, 15000);
    });

    describe(`/dnd5e/ability-save (v${version})`, () => {
      test('rolls a dexterity save and returns a numeric total', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/ability-save',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'ability-save'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              ability: 'dex'
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/ability-save');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('ability', 'dex');
        expect(captured.response.data.data).toHaveProperty('total');
        expect(typeof captured.response.data.data.total).toBe('number');
      }, 15000);

      test('400 for an unknown ability', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/ability-save',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'ability-save'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              ability: 'xyz'
            })
          }
        };

        const resolved = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolved);

        expect(response.status).toBe(400);
        expect(response.data).toHaveProperty('error');
        expect(response.data.error).toMatch(/invalid ability/i);
      }, 15000);
    });

    describe(`/dnd5e/ability-check (v${version})`, () => {
      test('rolls a strength check and returns a numeric total', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/ability-check',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'ability-check'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              ability: 'str'
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/ability-check');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('ability', 'str');
        expect(captured.response.data.data).toHaveProperty('total');
        expect(typeof captured.response.data.data.total).toBe('number');
      }, 15000);
    });

    describe(`/dnd5e/death-save (v${version})`, () => {
      test('rolls a death save at 0 HP and returns the success and failure counts', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        // A death save needs 0 HP, thus kill the actor first.
        const killConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/kill',
            host: ['{{baseUrl}}'],
            path: ['kill'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'uuid', value: actorUuid! }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const killResolved = replaceVariables(killConfig, testVariables);
        await makeRequest(killResolved);

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/death-save',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'death-save'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/death-save');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('total');
        expect(typeof captured.response.data.data.total).toBe('number');
        expect(captured.response.data.data).toHaveProperty('deathSaves');
        expect(captured.response.data.data.deathSaves).toHaveProperty('success');
        expect(captured.response.data.data.deathSaves).toHaveProperty('failure');
      }, 15000);
    });

    describe(`/dnd5e/short-rest (v${version})`, () => {
      test('runs a short rest and returns the result', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/short-rest',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'short-rest'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/short-rest');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('actorUuid');
        expect(captured.response.data.data).toHaveProperty('result');
      }, 15000);
    });

    describe(`/dnd5e/long-rest (v${version})`, () => {
      test('runs a long rest with newDay and returns the result', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/long-rest',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'long-rest'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              actorUuid: actorUuid,
              newDay: true
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/long-rest');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('actorUuid');
        expect(captured.response.data.data).toHaveProperty('result');
      }, 15000);
    });

    describe(`/dnd5e/concentration (v${version})`, () => {
      test('returns the concentration status of the actor', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/concentration',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'concentration'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! }
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/concentration');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
      }, 15000);
    });

    describe(`Concentration setup (v${version})`, () => {
      test('setup - add a concentration effect to the actor', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const success = await addConcentrationEffect(actorUuid!);
        concentrationReady[version] = success;
        if (success) {
          console.log(`  Added concentration effect to test actor`);
        } else {
          console.warn(`  Failed to add concentration effect - break/save tests will fail`);
        }
        expect(success).toBe(true);
      }, 15000);
    });

    describe(`/dnd5e/concentration-save (v${version})`, () => {
      test('rolls a concentration save against 15 damage', async () => {
        if (!concentrationReady[version]) {
          requirePrecondition(false,
            'a concentration effect on the seeded actor (set up earlier in this suite)');
        }
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/concentration-save',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'concentration-save'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ actorUuid: actorUuid!, damage: 15 }, null, 2)
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/concentration-save');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);

        // A failed save ends concentration; the break test below needs it back.
        const maintained = captured.response.data?.data?.maintained;
        if (maintained === false) {
          console.log('  Concentration was broken by save, re-adding for break test');
          await addConcentrationEffect(actorUuid!);
        }
      }, 15000);
    });

    describe(`/dnd5e/break-concentration (v${version})`, () => {
      test('breaks the concentration of the actor', async () => {
        if (!concentrationReady[version]) {
          requirePrecondition(false,
            'a concentration effect on the seeded actor (set up earlier in this suite)');
        }
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/break-concentration',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'break-concentration'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ actorUuid: actorUuid! }, null, 2)
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/break-concentration');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
      }, 15000);
    });

    describe(`Inventory setup (v${version})`, () => {
      test('setup - find an equipable item on the actor', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const detailsConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/get-actor-details',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'get-actor-details'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'actorUuid', value: actorUuid! },
              { key: 'details', value: '["items"]' }
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolved = replaceVariables(detailsConfig, testVariables);
        const response = await makeRequest(resolved);
        expect(response.status).toBe(200);

        const items = response.data?.data?.items || response.data?.items || [];
        const equipableItem = items.find((item: any) =>
          item.type === 'weapon' || item.type === 'equipment' || item.type === 'armor'
        );

        if (equipableItem) {
          resolvedItemNames[version] = equipableItem.name;
          console.log(`  Found equipable item: "${equipableItem.name}" (${equipableItem.type})`);
        } else {
          console.warn(`  No equipable items found on test actor, inventory tests will fail`);
        }
      }, 15000);
    });

    describe(`/dnd5e/equip-item (v${version})`, () => {
      test('equips the item that the setup test found', async () => {
        const itemName = resolvedItemNames[version];
        requirePrecondition(itemName, 'an equipable item on the seeded dnd5e actor');
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/equip-item',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'equip-item'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ actorUuid: actorUuid!, itemName, equipped: true }, null, 2)
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/equip-item');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
      }, 15000);
    });

    describe(`/dnd5e/attune-item (v${version})`, () => {
      test('attunes the item that the setup test found', async () => {
        const itemName = resolvedItemNames[version];
        requirePrecondition(itemName, 'an equipable item on the seeded dnd5e actor');
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/attune-item',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'attune-item'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ actorUuid: actorUuid!, itemName, attuned: true }, null, 2)
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/attune-item');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
      }, 15000);
    });

    describe(`/dnd5e/transfer-currency (v${version})`, () => {
      test('moves 1 gp from the primary actor to the secondary actor', async () => {
        setVariable('clientId', getClientId());
        const sourceActorUuid = getEntityUuid(version, 'Actor', 'primary');
        const targetActorUuid = getEntityUuid(version, 'Actor', 'secondary');
        expect(sourceActorUuid).toBeTruthy();
        expect(targetActorUuid).toBeTruthy();

        // Fund the source actor first. dnd5e 5.x compendium heroes start with 0
        // currency, thus the transfer would fail the module's insufficient-funds
        // check. Make the precondition true instead of an assumption.
        const fundConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/modify-currency',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'modify-currency'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ actorUuid: sourceActorUuid!, currency: 'gp', amount: 100 })
          }
        };
        await makeRequest(replaceVariables(fundConfig, testVariables));

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/dnd5e/transfer-currency',
            host: ['{{baseUrl}}'],
            path: ['dnd5e', 'transfer-currency'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              sourceActorUuid: sourceActorUuid!,
              targetActorUuid: targetActorUuid!,
              currency: { gp: 1 }
            }, null, 2)
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/dnd5e/transfer-currency');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
      }, 15000);
    });

  });
});
