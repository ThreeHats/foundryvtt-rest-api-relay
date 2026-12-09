/**
 * @description Initiative Management Endpoint Tests
 * @endpoints PATCH /encounters/{encounterId}/combatants/{combatantId}/initiative,
 *            POST /encounters/{encounterId}/combatants/{combatantId}/reroll
 *
 * Self-contained: it starts its own encounter from the token that
 * utility-endpoints.test.ts selects, then ends that encounter.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

const capturedExamples: any[] = [];

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

describe('Initiative Management', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/initiative-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {

    describe(`Setup: start encounter (v${version})`, () => {
      test('setup - start an encounter from the selected token', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/start-encounter',
            host: ['{{baseUrl}}'],
            path: ['start-encounter'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: apiHeaders,
          body: {
            mode: 'raw',
            raw: JSON.stringify({ startWithSelected: true })
          }
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data.encounter.combatants.length).toBeGreaterThan(0);

        setGlobalVariable(version, 'initiativeEncounterId', response.data.encounter.id);
        setGlobalVariable(version, 'initiativeCombatantId', response.data.encounter.combatants[0].id);
      }, 30000);
    });

    describe(`PATCH /encounters/{id}/combatants/{cid}/initiative (v${version})`, () => {
      test('sets an explicit initiative value on the combatant', async () => {
        setVariable('clientId', getClientId());
        const encounterId = getGlobalVariable(version, 'initiativeEncounterId');
        const combatantId = getGlobalVariable(version, 'initiativeCombatantId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/encounters/${encounterId}/combatants/${combatantId}/initiative`,
            host: ['{{baseUrl}}'],
            path: ['encounters', encounterId, 'combatants', combatantId, 'initiative'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'PATCH',
          header: apiHeaders,
          body: {
            mode: 'raw',
            raw: JSON.stringify({ initiative: 15 })
          }
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/encounters/{encounterId}/combatants/{combatantId}/initiative'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('encounterId', encounterId);
        expect(captured.response.data.combatant).toMatchObject({ id: combatantId, initiative: 15 });
      }, 30000);

      test('400 when initiative is missing', async () => {
        setVariable('clientId', getClientId());
        const encounterId = getGlobalVariable(version, 'initiativeEncounterId');
        const combatantId = getGlobalVariable(version, 'initiativeCombatantId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/encounters/${encounterId}/combatants/${combatantId}/initiative`,
            host: ['{{baseUrl}}'],
            path: ['encounters', encounterId, 'combatants', combatantId, 'initiative'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'PATCH',
          header: apiHeaders,
          body: { mode: 'raw', raw: JSON.stringify({}) }
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(400);
        expect(response.data).toHaveProperty('error');
      }, 30000);

      test('400 for an unknown combatant', async () => {
        setVariable('clientId', getClientId());
        const encounterId = getGlobalVariable(version, 'initiativeEncounterId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/encounters/${encounterId}/combatants/does-not-exist/initiative`,
            host: ['{{baseUrl}}'],
            path: ['encounters', encounterId, 'combatants', 'does-not-exist', 'initiative'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'PATCH',
          header: apiHeaders,
          body: { mode: 'raw', raw: JSON.stringify({ initiative: 5 }) }
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(400);
        expect(response.data).toHaveProperty('error');
      }, 30000);
    });

    describe(`POST /encounters/{id}/combatants/{cid}/reroll (v${version})`, () => {
      test('rerolls the combatant and returns a numeric initiative', async () => {
        setVariable('clientId', getClientId());
        const encounterId = getGlobalVariable(version, 'initiativeEncounterId');
        const combatantId = getGlobalVariable(version, 'initiativeCombatantId');

        // Bare type:'base' actors lack system attributes and cannot roll
        // initiative (same caveat as rollAll in encounter-endpoints).
        const hasCompendiumActor = !!getGlobalVariable(version, 'actor_compendium_type');
        if (!hasCompendiumActor) {
          requirePrecondition(false,
            'a test actor with system initiative data (seeded from a dnd5e character)');
        }

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/encounters/${encounterId}/combatants/${combatantId}/reroll`,
            host: ['{{baseUrl}}'],
            path: ['encounters', encounterId, 'combatants', combatantId, 'reroll'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: apiHeaders
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/encounters/{encounterId}/combatants/{combatantId}/reroll'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('combatant');
        expect(captured.response.data.combatant).toHaveProperty('id', combatantId);
        expect(typeof captured.response.data.combatant.initiative).toBe('number');
      }, 30000);
    });

    describe(`Cleanup: end encounter (v${version})`, () => {
      test('cleanup - end the test encounter', async () => {
        setVariable('clientId', getClientId());
        const encounterId = getGlobalVariable(version, 'initiativeEncounterId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/end-encounter',
            host: ['{{baseUrl}}'],
            path: ['end-encounter'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: apiHeaders,
          body: {
            mode: 'raw',
            raw: JSON.stringify({ encounter: encounterId })
          }
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
      }, 30000);
    });
  });
});
