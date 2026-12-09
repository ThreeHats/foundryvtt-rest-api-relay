/**
 * @description Active Effects Endpoint Tests (system-agnostic)
 * @endpoints GET /effects/list, GET /effects, POST /effects, DELETE /effects
 *
 * Covers the create, read and delete operations for ActiveEffects on an
 * actor. The actor is the primary one that entity-endpoints.test.ts creates.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getEntityUuid } from '../../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];

describe('Effects', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/effects-examples.json');
      saveExamples(capturedExamples, outputPath);
      console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
    }
  });

  forEachVersion((version, getClientId) => {

    describe(`GET /effects/list (v${version})`, () => {
      test('lists the available status effects with id and name', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/effects/list',
            host: ['{{baseUrl}}'],
            path: ['effects', 'list'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const captured = await captureExample(requestConfig, testVariables, '/effects/list');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data.data;
        expect(data).toHaveProperty('effects');
        expect(data.effects).toBeInstanceOf(Array);
        expect(data.effects.length).toBeGreaterThan(0);
        expect(data.effects[0]).toHaveProperty('id');
        expect(data.effects[0]).toHaveProperty('name');
        console.log(`  Available status effects: ${data.effects.map((e: any) => e.id).join(', ')}`);
      }, 15000);
    });

    describe(`GET /effects (v${version})`, () => {
      test('returns the active effects on an actor', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/effects',
            host: ['{{baseUrl}}'],
            path: ['effects'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'uuid', value: actorUuid! }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const captured = await captureExample(requestConfig, testVariables, '/effects - list');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('uuid');
        expect(captured.response.data.data).toHaveProperty('effects');
        expect(captured.response.data.data.effects).toBeInstanceOf(Array);
      }, 15000);
    });

    describe(`POST /effects + DELETE /effects (v${version})`, () => {
      test('an added effect shows up in the list, then DELETE removes it', async () => {
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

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
                name: 'Test Effect',
                icon: 'icons/svg/aura.svg',
                changes: []
              }
            })
          }
        };

        const addCaptured = await captureExample(addConfig, testVariables, '/effects - add custom');
        capturedExamples.push(addCaptured);

        expect(addCaptured.response.status).toBe(200);
        expect(addCaptured.response.data).toHaveProperty('data');
        expect(addCaptured.response.data.data).toHaveProperty('effect');
        expect(addCaptured.response.data.data.effect).toHaveProperty('id');
        expect(addCaptured.response.data.data.effect).toHaveProperty('name', 'Test Effect');

        const effectId = addCaptured.response.data.data.effect.id;

        const getConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/effects',
            host: ['{{baseUrl}}'],
            path: ['effects'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'uuid', value: actorUuid! }
            ]
          },
          method: 'GET',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
          ]
        };

        const getResolved = replaceVariables(getConfig, testVariables);
        const getResponse = await makeRequest(getResolved);

        expect(getResponse.status).toBe(200);
        const effects = getResponse.data.data.effects;
        const found = effects.find((e: any) => e.id === effectId);
        expect(found).toBeTruthy();

        const deleteConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/effects',
            host: ['{{baseUrl}}'],
            path: ['effects'],
            query: [
              { key: 'clientId', value: '{{clientId}}' }
            ]
          },
          method: 'DELETE',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              uuid: actorUuid,
              effectId: effectId
            })
          }
        };

        const deleteCaptured = await captureExample(deleteConfig, testVariables, '/effects - remove');
        capturedExamples.push(deleteCaptured);

        expect(deleteCaptured.response.status).toBe(200);
        expect(deleteCaptured.response.data).toHaveProperty('data');
        expect(deleteCaptured.response.data.data).toHaveProperty('removedEffectId', effectId);

        const verifyResolved = replaceVariables(getConfig, testVariables);
        const verifyResponse = await makeRequest(verifyResolved);

        expect(verifyResponse.status).toBe(200);
        const remainingEffects = verifyResponse.data.data.effects;
        const stillFound = remainingEffects.find((e: any) => e.id === effectId);
        expect(stillFound).toBeFalsy();
      }, 30000);
    });

  });
});
