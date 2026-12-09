/**
 * @description Combat Encounter Management Endpoint Tests
 * @endpoints POST /start-encounter, GET /encounters, POST /next-turn, POST /next-round, POST /last-turn, POST /last-round, POST /remove-from-encounter, POST /add-to-encounter, POST /end-encounter
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion, getSystemId } from '../../helpers/multiVersion';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables';
import { requirePrecondition } from '../../helpers/skips';
import * as path from 'path';


const capturedExamples: any[] = [];

function postConfig(endpoint: string, body: any, query: Array<{ key: string; value: string }> = []): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/${endpoint}`,
      host: ['{{baseUrl}}'],
      path: [endpoint],
      query: [{ key: 'clientId', value: '{{clientId}}' }, ...query]
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' }
    ],
    body: { mode: 'raw', raw: JSON.stringify(body) }
  };
}

async function endEncounter(encounterId: string): Promise<void> {
  const response = await makeRequest(replaceVariables(
    postConfig('end-encounter', {}, [{ key: 'encounterId', value: encounterId }]),
    testVariables
  ));
  expect(response.status).toBe(200);
}

describe('Encounter', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/encounter-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`/start-encounter (v${version})`, () => {
      test('starts an encounter from the selected token and returns its combatants', async () => {
        setVariable('clientId', getClientId());

        // Only roll initiative if the actor was created from compendium data
        // (bare type:'base' actors lack system attributes and crash on rollAll)
        const hasCompendiumActor = !!getGlobalVariable(version, 'actor_compendium_type');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/start-encounter',
            host: ['{{baseUrl}}'],
            path: ['start-encounter'],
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
              startWithSelected: true,
              ...(hasCompendiumActor ? { rollAll: true } : {}),
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/start-encounter'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounter');
        expect(captured.response.data.encounter).toHaveProperty('id');
        expect(captured.response.data.encounter).toHaveProperty('round');
        expect(captured.response.data.encounter).toHaveProperty('turn');
        expect(captured.response.data.encounter).toHaveProperty('combatants');
        expect(captured.response.data.encounter.combatants).toBeInstanceOf(Array);
        expect(captured.response.data.encounter.combatants.length).toBeGreaterThan(0);
        expect(captured.response.data.encounter.combatants[0]).toHaveProperty('id');
        expect(captured.response.data.encounter.combatants[0]).toHaveProperty('name');
        expect(captured.response.data.encounter.combatants[0]).toHaveProperty('tokenUuid', getGlobalVariable(version, 'selectedTokenUuid'));
        expect(captured.response.data.encounter.combatants[0]).toHaveProperty('actorUuid', getGlobalVariable(version, 'selectedActorUuid'));
        expect(captured.response.data.encounter.combatants[0]).toHaveProperty('img');
        expect(captured.response.data.encounter.combatants[0]).toHaveProperty('initiative');
        expect(captured.response.data.encounter.combatants[0]).toHaveProperty('hidden');
        expect(captured.response.data.encounter.combatants[0]).toHaveProperty('defeated');

        // An actor built from compendium data has the system attributes that
        // an initiative roll needs, thus the value must be a number.
        const systemId = getSystemId(version);
        if (systemId && getGlobalVariable(version, 'actor_compendium_type')) {
          const initiative = captured.response.data.encounter.combatants[0].initiative;
          expect(typeof initiative).toBe('number');
        }

        setGlobalVariable(version, 'encounterId', captured.response.data.encounter.id);
        setGlobalVariable(version, 'encounterStartRound', captured.response.data.encounter.round);
      });
    });

    describe(`/encounters (v${version})`, () => {
      test('lists the active encounters with their combatants', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/encounters',
            host: ['{{baseUrl}}'],
            path: ['encounters'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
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
          '/encounters'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounters');
        expect(captured.response.data.encounters.length).toBeGreaterThan(0);
        expect(captured.response.data.encounters[0]).toHaveProperty('id');
        expect(captured.response.data.encounters[0]).toHaveProperty('round');
        expect(captured.response.data.encounters[0]).toHaveProperty('turn');
        expect(captured.response.data.encounters[0]).toHaveProperty('combatants');
        expect(captured.response.data.encounters[0].combatants).toBeInstanceOf(Array);
        expect(captured.response.data.encounters[0].combatants.length).toBeGreaterThan(0);
        expect(captured.response.data.encounters[0].combatants[0]).toHaveProperty('id');
        expect(captured.response.data.encounters[0].combatants[0]).toHaveProperty('name');
        expect(captured.response.data.encounters[0].combatants[0]).toHaveProperty('tokenUuid', getGlobalVariable(version, 'selectedTokenUuid'));
        expect(captured.response.data.encounters[0].combatants[0]).toHaveProperty('actorUuid', getGlobalVariable(version, 'selectedActorUuid'));
        expect(captured.response.data.encounters[0].combatants[0]).toHaveProperty('img');
        expect(captured.response.data.encounters[0].combatants[0]).toHaveProperty('initiative');
        expect(captured.response.data.encounters[0].combatants[0]).toHaveProperty('hidden');
        expect(captured.response.data.encounters[0].combatants[0]).toHaveProperty('defeated');
      });
    });

    describe(`/next-turn (v${version})`, () => {
      test('advances one turn and returns the current turn and round', async () => {
        setVariable('clientId', getClientId());
        
        const encounterId = getGlobalVariable(version, 'encounterId');
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/next-turn',
            host: ['{{baseUrl}}'],
            path: ['next-turn'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'encounterId',
                value: encounterId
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
          '/next-turn'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounterId', encounterId);
        expect(captured.response.data.action).toBe('nextTurn');
        expect(captured.response.data).toHaveProperty('currentTurn');
        expect(captured.response.data).toHaveProperty('currentRound');
        expect(captured.response.data).toHaveProperty('actorTurn');
        expect(captured.response.data).toHaveProperty('tokenTurn');
        expect(captured.response.data).toHaveProperty('encounter');
        expect(captured.response.data.encounter).toHaveProperty('id', encounterId);
        expect(captured.response.data.encounter).toHaveProperty('round');
        expect(captured.response.data.encounter).toHaveProperty('turn');
      });
    });

    describe(`/next-round (v${version})`, () => {
      test('advances one round past the round the encounter started on', async () => {
        setVariable('clientId', getClientId());
        
        const encounterId = getGlobalVariable(version, 'encounterId');
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/next-round',
            host: ['{{baseUrl}}'],
            path: ['next-round'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'encounterId',
                value: encounterId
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
          '/next-round'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounterId', encounterId);
        expect(captured.response.data.action).toBe('nextRound');
        expect(captured.response.data).toHaveProperty('currentTurn');
        expect(captured.response.data).toHaveProperty('currentRound');
        expect(captured.response.data).toHaveProperty('actorTurn');
        expect(captured.response.data).toHaveProperty('tokenTurn');
        expect(captured.response.data).toHaveProperty('encounter');
        expect(captured.response.data.encounter).toHaveProperty('id', encounterId);
        expect(captured.response.data.encounter).toHaveProperty('round');
        expect(captured.response.data.encounter).toHaveProperty('turn');

        const startRound = getGlobalVariable(version, 'encounterStartRound') as number;
        expect(captured.response.data.currentRound).toBeGreaterThan(startRound);
      });
    });

    describe(`/last-turn (v${version})`, () => {
      test('steps back one turn and reports the previousTurn action', async () => {
        setVariable('clientId', getClientId());
        
        const encounterId = getGlobalVariable(version, 'encounterId');
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/last-turn',
            host: ['{{baseUrl}}'],
            path: ['last-turn'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'encounterId',
                value: encounterId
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
          '/last-turn'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounterId', encounterId);
        expect(captured.response.data.action).toBe('previousTurn');
        expect(captured.response.data).toHaveProperty('currentTurn');
        expect(captured.response.data).toHaveProperty('currentRound');
        expect(captured.response.data).toHaveProperty('actorTurn');
        expect(captured.response.data).toHaveProperty('tokenTurn');
        expect(captured.response.data).toHaveProperty('encounter');
        expect(captured.response.data.encounter).toHaveProperty('id', encounterId);
        expect(captured.response.data.encounter).toHaveProperty('round');
        expect(captured.response.data.encounter).toHaveProperty('turn');
      });
    });

    describe(`/last-round (v${version})`, () => {
      test('steps back one round and reports the previousRound action', async () => {
        setVariable('clientId', getClientId());
        
        const encounterId = getGlobalVariable(version, 'encounterId');
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/last-round',
            host: ['{{baseUrl}}'],
            path: ['last-round'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'encounterId',
                value: encounterId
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
          '/last-round'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounterId', encounterId);
        expect(captured.response.data.action).toBe('previousRound');
        expect(captured.response.data).toHaveProperty('currentTurn');
        expect(captured.response.data).toHaveProperty('currentRound');
        expect(captured.response.data).toHaveProperty('actorTurn');
        expect(captured.response.data).toHaveProperty('tokenTurn');
        expect(captured.response.data).toHaveProperty('encounter');
        expect(captured.response.data.encounter).toHaveProperty('id', encounterId);
        expect(captured.response.data.encounter).toHaveProperty('round');
        expect(captured.response.data.encounter).toHaveProperty('turn');
      });
    });

    describe(`/remove-from-encounter (v${version})`, () => {
      test('removes the selected token and reports no failures', async () => {
        setVariable('clientId', getClientId());
        
        const encounter = getGlobalVariable(version, 'encounterId');
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/remove-from-encounter',
            host: ['{{baseUrl}}'],
            path: ['remove-from-encounter'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'encounterId',
                value: encounter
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
              selected: true
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/remove-from-encounter'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounterId', encounter);
        expect(captured.response.data).toHaveProperty('removed');
        expect(captured.response.data.removed).toBeInstanceOf(Array);
        expect(captured.response.data.removed.length).toBeGreaterThan(0);
        expect(captured.response.data.removed).toContain(getGlobalVariable(version, 'selectedTokenUuid'));
        expect(captured.response.data).toHaveProperty('failed');
        expect(captured.response.data.failed).toBeInstanceOf(Array);
        expect(captured.response.data.failed.length).toBe(0);
      });
    });

    describe(`/add-to-encounter (v${version})`, () => {
      test('adds the selected token back and reports no failures', async () => {
        setVariable('clientId', getClientId());

        // Only roll initiative if the actor has proper system data
        const hasCompendiumActor = !!getGlobalVariable(version, 'actor_compendium_type');

        const encounter = getGlobalVariable(version, 'encounterId');
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/add-to-encounter',
            host: ['{{baseUrl}}'],
            path: ['add-to-encounter'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'encounterId',
                value: encounter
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
              selected: true,
              uuids: [],
              rollInitiative: hasCompendiumActor
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/add-to-encounter'
        );
        capturedExamples.push(captured);
        
        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounterId', encounter);
        expect(captured.response.data).toHaveProperty('added');
        expect(captured.response.data.added).toBeInstanceOf(Array);
        expect(captured.response.data.added.length).toBeGreaterThan(0);
        expect(captured.response.data.added).toContain(getGlobalVariable(version, 'selectedTokenUuid'));
        expect(captured.response.data).toHaveProperty('failed');
        expect(captured.response.data.failed).toBeInstanceOf(Array);
        expect(captured.response.data.failed.length).toBe(0);
      });
    });

    describe(`/end-encounter (v${version})`, () => {
      test('ends the encounter and returns its id', async () => {
        setVariable('clientId', getClientId());
        
        const encounterId = getGlobalVariable(version, 'encounterId');
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/end-encounter',
            host: ['{{baseUrl}}'],
            path: ['end-encounter'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'encounterId',
                value: encounterId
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
          '/end-encounter'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounterId', encounterId);
        expect(captured.response.data).toHaveProperty('message');
      });
    });

    describe(`/start-encounter with tokens (v${version})`, () => {
      test('adds the tokens in tokens to the encounter', async () => {
        setVariable('clientId', getClientId());
        const tokenUuid = getGlobalVariable(version, 'selectedTokenUuid');
        requirePrecondition(tokenUuid, 'the token that utility-endpoints selects');

        const response = await makeRequest(replaceVariables(
          postConfig('start-encounter', { tokens: [tokenUuid], startWithSelected: false }),
          testVariables
        ));

        expect(response.status).toBe(200);
        const encounter = response.data.encounter;
        expect(encounter.combatants.map((c: any) => c.tokenUuid)).toContain(tokenUuid);
        await endEncounter(encounter.id);
      });

      test('a /batch step adds the tokens in tokens to the encounter', async () => {
        setVariable('clientId', getClientId());
        const tokenUuid = getGlobalVariable(version, 'selectedTokenUuid');
        requirePrecondition(tokenUuid, 'the token that utility-endpoints selects');

        const response = await makeRequest(replaceVariables(
          postConfig('batch', {
            operations: [{ type: 'start-encounter', tokens: [tokenUuid], startWithSelected: false }]
          }),
          testVariables
        ));

        expect(response.status).toBe(200);
        const [step] = response.data.results;
        expect(step.success).toBe(true);
        const encounter = step.data.encounter;
        expect(encounter.combatants.map((c: any) => c.tokenUuid)).toContain(tokenUuid);
        await endEncounter(encounter.id);
      }, 60000);
    });

  });

});
