/**
 * @description Entity CRUD Endpoint Tests
 * @endpoints POST /create, GET /get, PUT /update, DELETE /delete, POST /give, POST /remove, POST /increase, POST /decrease, POST /kill
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion, tryGetClientId } from '../../helpers/multiVersion';
import { requirePrecondition } from '../../helpers/skips';
import { execJs, js } from '../../helpers/executeJs';
import {
  SURFACE_PREFIX, MadeDocument, call, extraKeys, makeFolder, module4Ready, removeByNamePrefix, removeDocuments,
} from '../../helpers/apiSurface';
import { createTestEntities, getEntityUuid } from '../../helpers/testEntities';
import { getGlobalVariable, setGlobalVariable } from '../../helpers/globalVariables';
import { sweepTestEntities } from '../../helpers/entitySweep';
import * as path from 'path';


const capturedExamples: any[] = [];

describe('Entity', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/entity-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`Run-start sweep (v${version})`, () => {
      test('Sweep leftover test entities from previous runs', async () => {
        // A previous run killed mid-flight never reaches cleanup-entities, so
        // its test-named documents are still in the world. Sweep them before
        // creating this run's entities to keep the world deterministic.
        await sweepTestEntities(version, getClientId());
      }, 60000);
    });

    describe(`/create (v${version})`, () => {
      test('creates the actors, item, journal and macro that later suites use', async () => {
        setVariable('clientId', getClientId());

        console.log(`\nCreating test entities for v${version}...`);
        
        await createTestEntities(version, [
          // The dnd5e suite drives spells, features, charges and equip/attune off
          // this actor, so require them rather than taking whichever hero the
          // pack happens to list first.
          {
            key: 'primary',
            entityType: 'Actor',
            captureForDocs: true,
            requires: ['spells', 'features', 'equipable', 'charges'],
          },
          { key: 'secondary', entityType: 'Actor' },
          { key: 'expendable', entityType: 'Actor' },  // For delete test
        ], { capturedExamples });
        
        await createTestEntities(version, [
          { key: 'primary', entityType: 'Item' },
        ], { capturedExamples });
        
        await createTestEntities(version, [
          { key: 'primary', entityType: 'JournalEntry' },
        ], { capturedExamples });

        await createTestEntities(version, [
          { key: 'primary', entityType: 'Macro' },
        ], { capturedExamples });
        
        const primaryActorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(primaryActorUuid).toBeTruthy();
      }, 30000);
    });

    describe(`/get (v${version})`, () => {
      test('returns the actor with its test name and system type', async () => {
        setVariable('clientId', getClientId());
        
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/get',
            host: ['{{baseUrl}}'],
            path: ['get'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'uuid',
                value: actorUuid!,
              }
            ]
          },
          method: 'GET',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ]
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/get'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.data).toBeTruthy();
        // The seeded name starts with test-. The /update rename runs after
        // this test, so an "Updated " name here is stale state, not a pass.
        expect(captured.response.data.data.name).toMatch(/^test-/);
        // The type is 'base', or the type of the compendium actor it came from.
        const expectedType = getGlobalVariable(version, 'actor_compendium_type') || 'base';
        expect(captured.response.data.data.type).toBe(expectedType);
      });
    });

    describe(`/update (v${version})`, () => {
      test('renames the actor and returns the updated entity', async () => {
        setVariable('clientId', getClientId());
        
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/update',
            host: ['{{baseUrl}}'],
            path: ['update'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'uuid',
                value: actorUuid!,
              }
            ]
          },
          method: 'PUT',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
              data: {
                name: 'Updated Test Actor'
              }
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/update'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.entity).toBeTruthy();
        expect(captured.response.data.entity).toBeInstanceOf(Array);
        expect(captured.response.data.entity[0].name).toBe('Updated Test Actor');
      });
    });

    describe(`/delete (v${version})`, () => {
      test('deletes the expendable actor and echoes its uuid', async () => {
        setVariable('clientId', getClientId());
        
        const actorUuid = getEntityUuid(version, 'Actor', 'expendable');
        expect(actorUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/delete',
            host: ['{{baseUrl}}'],
            path: ['delete'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'uuid',
                
                value: actorUuid!,
              }
            ]
          },
          method: 'DELETE',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ]
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/delete'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.success).toBe(true);
        expect(captured.response.data.uuid).toBe(actorUuid);
      });
    });

    describe(`/give (v${version})`, () => {
      test('gives an item to an actor and returns the new item id', async () => {
        setVariable('clientId', getClientId());
        
        const receiverUuid = getEntityUuid(version, 'Actor', 'primary');
        const itemUuid = getEntityUuid(version, 'Item', 'primary');
        
        expect(receiverUuid).toBeTruthy();
        expect(itemUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/give',
            host: ['{{baseUrl}}'],
            path: ['give'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              }
            ]
          },
          method: 'POST',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
              toUuid: receiverUuid,
              itemUuid: itemUuid,
              quantity: 1
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/give'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.success).toBe(true);
        expect(captured.response.data.itemUuid).toBe(itemUuid);
        expect(captured.response.data.toUuid).toBe(receiverUuid);
        expect(captured.response.data.quantity).toBe(1);
        expect(captured.response.data.newItemId).toBeTruthy();

        setGlobalVariable(version, 'expendableActorSubItem', `${receiverUuid}.Item.${captured.response.data.newItemId}`);
      });
    });

    describe(`/remove (v${version})`, () => {
      test('removes the given item from the actor', async () => {
        setVariable('clientId', getClientId());
        
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        const itemUuid = getGlobalVariable(version, 'expendableActorSubItem')!;
        
        expect(actorUuid).toBeTruthy();
        expect(itemUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/remove',
            host: ['{{baseUrl}}'],
            path: ['remove'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              }
            ]
          },
          method: 'POST',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
              actorUuid: actorUuid,
              itemUuid: itemUuid,
              quantity: 1
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/remove'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.success).toBe(true);
        expect(captured.response.data.itemUuid).toBe(itemUuid);
      });
    });

    describe(`/increase (v${version})`, () => {
      test('adds the amount to an attribute and returns the new value', async () => {
        setVariable('clientId', getClientId());
        
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/increase',
            host: ['{{baseUrl}}'],
            path: ['increase'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'uuid',
                value: actorUuid!,
              }
            ]
          },
          method: 'POST',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
              attribute: 'prototypeToken.height',
              amount: 5
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/increase'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.success).toBe(true);
        expect(captured.response.data).toHaveProperty('results');
        expect(captured.response.data.results[0]).toHaveProperty('uuid', actorUuid);
        expect(captured.response.data.results[0]).toHaveProperty('attribute', 'prototypeToken.height');
        const increaseResult = captured.response.data.results[0];
        expect(increaseResult.newValue).toBe(increaseResult.oldValue + 5);
      });
    });

    describe(`/decrease (v${version})`, () => {
      test('subtracts the amount from an attribute and returns the new value', async () => {
        setVariable('clientId', getClientId());
        
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/decrease',
            host: ['{{baseUrl}}'],
            path: ['decrease'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}'
              },
              {
                key: 'uuid',
                value: actorUuid!,
              }
            ]
          },
          method: 'POST',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
              attribute: 'prototypeToken.height',
              amount: 5
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/decrease'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.success).toBe(true);
        expect(captured.response.data).toHaveProperty('results');
        expect(captured.response.data.results[0]).toHaveProperty('uuid', actorUuid);
        expect(captured.response.data.results[0]).toHaveProperty('attribute', 'prototypeToken.height');
        const decreaseResult = captured.response.data.results[0];
        expect(decreaseResult.newValue).toBe(decreaseResult.oldValue - 5);
      });
    });

    describe(`/kill (v${version})`, () => {
      test('kills an actor and returns a per-uuid result', async () => {
        setVariable('clientId', getClientId());
        
        // Kill the secondary actor. Later suites need the primary one alive.
        const actorUuid = getEntityUuid(version, 'Actor', 'secondary');
        expect(actorUuid).toBeTruthy();
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/kill',
            host: ['{{baseUrl}}'],
            path: ['kill'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'uuid',
                value: actorUuid!,
              }
            ]
          },
          method: 'POST',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ]
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/kill'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data).toHaveProperty('results');
        expect(captured.response.data.results[0]).toHaveProperty('uuid', actorUuid);
        expect(captured.response.data.results[0]).toHaveProperty('success', true);
      });
    });

    describe(`/get with fields (v${version})`, () => {
      const suite = `/get with fields (v${version})`;

      /** The full answer for the primary actor, and one `system.<a>.<b>` path that it has. */
      async function readFullActor(clientId: string) {
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        requirePrecondition(actorUuid, 'the primary actor that the /create test makes');
        const full = await call('GET', '/get', { clientId, query: { uuid: actorUuid } });
        expect(full.status).toBe(200);
        const data = full.data.data;
        const system = data.system ?? {};
        const group = Object.keys(system).find(key =>
          system[key] && typeof system[key] === 'object' && !Array.isArray(system[key]) && Object.keys(system[key]).length > 1);
        requirePrecondition(group, 'a system object with two or more keys on the primary actor');
        const leaf = Object.keys(system[group])[0];
        return { actorUuid, data, group, leaf };
      }

      test('returns only the named fields, with _id', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'returns only the named fields, with _id'))) return;
        const { actorUuid, data: full, group, leaf } = await readFullActor(clientId);

        const response = await call('GET', '/get', {
          clientId, query: { uuid: actorUuid, fields: `name,system.${group}.${leaf}` },
        });
        expect(response.status).toBe(200);
        const data = response.data.data;

        expect(extraKeys(data, ['name', 'system', '_id', 'uuid'])).toEqual([]);
        expect(data.name).toBe(full.name);
        expect(data._id).toBe(full._id);
        if ('uuid' in full) expect(data.uuid).toBe(full.uuid);
        // The dot path keeps one key at each level.
        expect(Object.keys(data.system)).toEqual([group]);
        expect(Object.keys(data.system[group])).toEqual([leaf]);
        expect(data.system[group][leaf]).toEqual(full.system[group][leaf]);
      }, 30000);

      test('a path through an array applies to each element', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'a path through an array applies to each element'))) return;
        const { actorUuid, data: full } = await readFullActor(clientId);
        requirePrecondition(Array.isArray(full.items) && full.items.length > 0, 'items on the primary actor');

        const response = await call('GET', '/get', {
          clientId, query: { uuid: actorUuid, fields: 'items.name,items.type' },
        });
        expect(response.status).toBe(200);
        const data = response.data.data;

        expect(extraKeys(data, ['items', '_id', 'uuid'])).toEqual([]);
        expect(data.items).toHaveLength(full.items.length);
        for (const item of data.items) {
          expect(extraKeys(item, ['name', 'type', '_id', 'uuid'])).toEqual([]);
          const source = full.items.find((i: any) => i._id === item._id);
          expect(source).toBeTruthy();
          expect(item.name).toBe(source.name);
          expect(item.type).toBe(source.type);
        }
      }, 30000);

      test('ignores a field name that the entity does not have', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'ignores a field name that the entity does not have'))) return;
        const { actorUuid, data: full } = await readFullActor(clientId);

        const response = await call('GET', '/get', {
          clientId, query: { uuid: actorUuid, fields: 'name,noSuchField,noSuchField.deeper' },
        });
        expect(response.status).toBe(200);
        expect(response.data.error).toBeUndefined();
        const data = response.data.data;
        expect(extraKeys(data, ['name', '_id', 'uuid'])).toEqual([]);
        expect(data.name).toBe(full.name);
      }, 30000);

      test('POST /batch takes fields as a string and as an array', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'POST /batch takes fields as a string and as an array'))) return;
        const { actorUuid, data: full, group, leaf } = await readFullActor(clientId);

        const response = await call('POST', '/batch', {
          clientId,
          body: {
            operations: [
              { type: 'entity', params: { uuid: actorUuid, fields: 'name' } },
              { type: 'entity', params: { uuid: actorUuid, fields: ['name', `system.${group}.${leaf}`] } },
            ],
          },
        });
        expect(response.status).toBe(200);
        const [asString, asArray] = response.data.results;
        expect(asString.success).toBe(true);
        expect(extraKeys(asString.data.data, ['name', '_id', 'uuid'])).toEqual([]);
        expect(asString.data.data.name).toBe(full.name);
        expect(asArray.success).toBe(true);
        expect(extraKeys(asArray.data.data, ['name', 'system', '_id', 'uuid'])).toEqual([]);
        expect(asArray.data.data.system[group][leaf]).toEqual(full.system[group][leaf]);
      }, 60000);

      // The relay makes these two checks, thus they need no module version.
      test('400 from the relay for more than 50 paths', async () => {
        const clientId = getClientId();
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        requirePrecondition(actorUuid, 'the primary actor that the /create test makes');
        const paths = Array.from({ length: 51 }, (_, i) => `flags.path${i}`).join(',');

        const response = await call('GET', '/get', { clientId, query: { uuid: actorUuid, fields: paths } });
        expect(response.status).toBe(400);
        expect(response.data.error).toBe("'fields' can hold 50 paths at most");
      });

      test('400 from the relay for a path of more than 200 characters', async () => {
        const clientId = getClientId();
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        requirePrecondition(actorUuid, 'the primary actor that the /create test makes');

        const response = await call('GET', '/get', {
          clientId, query: { uuid: actorUuid, fields: `name,${'a'.repeat(201)}` },
        });
        expect(response.status).toBe(400);
        expect(response.data.error).toBe("A path in 'fields' can hold 200 characters at most");
      });

      // POST /batch runs no route validator, thus the module makes these
      // checks. A caller must get the same text on the two routes.
      test('POST /batch gives the error text of the relay for fields over the limits', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'POST /batch gives the error text of the relay for fields over the limits'))) return;
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        requirePrecondition(actorUuid, 'the primary actor that the /create test makes');

        const paths = Array.from({ length: 51 }, (_, i) => `flags.path${i}`);
        const tooMany = "'fields' can hold 50 paths at most";
        const tooLong = "A path in 'fields' can hold 200 characters at most";
        const wrongType = "'fields' must be a comma list of paths or an array of strings";
        // A character of two UTF-16 units. The limit counts characters.
        const wide = '\u{1F600}';
        const cases: Array<[unknown, string | null]> = [
          [paths, tooMany],
          [paths.join(','), tooMany],
          // The module divides each array element at the commas.
          [[paths.slice(0, 26).join(','), paths.slice(26).join(',')], tooMany],
          [['name', 'a'.repeat(201)], tooLong],
          [`name,${'a'.repeat(201)}`, tooLong],
          [wide.repeat(201), tooLong],
          [5, wrongType],
          [['name', 5], wrongType],
          [{ name: true }, wrongType],
          // At the limit: no error.
          [paths.slice(0, 50), null],
          [`name,${'a'.repeat(200)}`, null],
          [`name,${wide.repeat(200)}`, null],
        ];

        const response = await call('POST', '/batch', {
          clientId,
          body: { operations: cases.map(([fields]) => ({ type: 'entity', params: { uuid: actorUuid, fields } })) },
        });
        expect(response.status).toBe(200);
        expect(response.data.results).toHaveLength(cases.length);
        for (const [index, [, error]] of cases.entries()) {
          const result = response.data.results[index];
          if (error === null) {
            expect({ index, success: result.success, error: result.error }).toEqual({ index, success: true, error: undefined });
            expect(result.data.data._id).toBeTruthy();
          } else {
            expect({ index, success: result.success, error: result.error }).toEqual({ index, success: false, error });
            expect(result.data?.data ?? null).toBeNull();
          }
        }

        // GET /get gives the same text for the comma forms, and takes a path of 200 characters of two units.
        for (const [fields, error] of cases) {
          if (typeof fields !== 'string') continue;
          const single = await call('GET', '/get', { clientId, query: { uuid: actorUuid, fields } });
          expect({ fields, status: single.status, error: single.data.error })
            .toEqual({ fields, status: error === null ? 200 : 400, error: error ?? undefined });
        }
      }, 120000);
    });

    describe(`/create with a folder inside data (v${version})`, () => {
      const suite = `/create with a folder inside data (v${version})`;
      const prefix = `${SURFACE_PREFIX}-create-v${version}`;
      let folderA: MadeDocument | null = null;
      let folderB: MadeDocument | null = null;
      let actorFolder: MadeDocument | null = null;
      let firstId = '';
      const made: string[] = [];

      /** POST /create for a JournalEntry, which needs no system type. */
      async function createJournal(clientId: string, body: Record<string, unknown>) {
        const response = await call('POST', '/create', { clientId, body: { entityType: 'JournalEntry', ...body } });
        if (response.data?.uuid) made.push(response.data.uuid);
        return response;
      }

      beforeAll(async () => {
        const clientId = getClientId();
        await removeByNamePrefix(clientId, prefix);
        folderA = await makeFolder(clientId, `${prefix}-a`, 'JournalEntry');
        folderB = await makeFolder(clientId, `${prefix}-b`, 'JournalEntry');
        actorFolder = await makeFolder(clientId, `${prefix}-actors`, 'Actor');
      }, 60000);

      afterAll(async () => {
        const clientId = tryGetClientId(version);
        if (!clientId) return;
        await removeDocuments(clientId, made);
        await removeByNamePrefix(clientId, prefix);
      }, 60000);

      test('puts the document in the folder of data', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'puts the document in the folder of data'))) return;
        requirePrecondition(folderA, 'the folder that beforeAll makes');

        const response = await createJournal(clientId, { data: { name: `${prefix}-in-a`, folder: folderA.id } });
        expect(response.status).toBe(200);
        expect(response.data.entity.folder).toBe(folderA.id);
        expect(response.data.warning).toBeUndefined();
        firstId = response.data.entity._id;

        // The stored document, not only the reply.
        const read = await call('GET', '/get', { clientId, query: { uuid: response.data.uuid } });
        expect(read.status).toBe(200);
        expect(read.data.data.folder).toBe(folderA.id);
      }, 30000);

      test('the folder parameter wins over the folder of data', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'the folder parameter wins over the folder of data'))) return;
        requirePrecondition(folderA && folderB, 'the folders that beforeAll makes');

        const response = await createJournal(clientId, {
          folder: folderB.id, data: { name: `${prefix}-in-b`, folder: folderA.id },
        });
        expect(response.status).toBe(200);
        expect(response.data.entity.folder).toBe(folderB.id);
      }, 30000);

      test('the folder parameter takes a folder UUID', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'the folder parameter takes a folder UUID'))) return;
        requirePrecondition(folderB, 'the folder that beforeAll makes');

        const response = await createJournal(clientId, {
          folder: `Folder.${folderB.id}`, data: { name: `${prefix}-by-uuid` },
        });
        expect(response.status).toBe(200);
        expect(response.data.entity.folder).toBe(folderB.id);
      }, 30000);

      test('a folder of data that is not in the world gives no folder and a warning', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'a folder of data that is not in the world gives no folder and a warning'))) return;

        const response = await createJournal(clientId, { data: { name: `${prefix}-no-folder`, folder: 'AbCdEfGhIjKlMnOp' } });
        expect(response.status).toBe(200);
        expect(response.data.entity.folder).toBeNull();
        expect(typeof response.data.warning).toBe('string');
        expect(response.data.warning).toContain('AbCdEfGhIjKlMnOp');
      }, 30000);

      test('a folder of data for a different document type gives no folder and a warning', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'a folder of data for a different document type gives no folder and a warning'))) return;
        requirePrecondition(actorFolder, 'the Actor folder that beforeAll makes');

        const response = await createJournal(clientId, { data: { name: `${prefix}-wrong-type`, folder: actorFolder.id } });
        expect(response.status).toBe(200);
        expect(response.data.entity.folder).toBeNull();
        expect(typeof response.data.warning).toBe('string');
      }, 30000);

      test('override keeps the document in its folder when the request names no folder', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'override keeps the document in its folder when the request names no folder'))) return;
        requirePrecondition(folderA, 'the folder that beforeAll makes');
        requirePrecondition(firstId, 'the document that the first test of this group makes');

        const response = await createJournal(clientId, {
          keepId: true, override: true, data: { _id: firstId, name: `${prefix}-in-a-again` },
        });
        expect(response.status).toBe(200);

        const stored = await execJs<{ name: string; folder: string | null }>(clientId, `
          const doc = game.journal.get(${js(firstId)});
          return { name: doc?.name ?? null, folder: doc?.folder?.id ?? null };
        `);
        expect(stored.name).toBe(`${prefix}-in-a-again`);
        expect(stored.folder).toBe(folderA.id);
      }, 30000);
    });

  });

});
