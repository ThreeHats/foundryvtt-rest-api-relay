/**
 * @description Door State Endpoint Tests
 * @endpoints PUT /canvas/walls/{wallId}/door
 *
 * Self-contained: creates a door wall on the active test scene (which
 * scene-endpoints.test.ts activated), drives it through the open/locked/
 * closed states, and deletes it again.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

function doorConfig(wallId: string, body: any): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/canvas/walls/${wallId}/door`,
      host: ['{{baseUrl}}'],
      path: ['canvas', 'walls', wallId, 'door'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'PUT',
    header: apiHeaders,
    body: { mode: 'raw', raw: JSON.stringify(body) }
  };
}

describe('Door State', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/door-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    let doorWallId: string | undefined;
    let plainWallId: string | undefined;

    describe(`PUT /canvas/walls/{wallId}/door (v${version})`, () => {
      test('setup - create a door wall and a plain wall', async () => {
        setVariable('clientId', getClientId());

        for (const [key, data] of [
          ['door', { c: [500, 500, 700, 500], door: 1 }],
          ['plain', { c: [500, 700, 700, 700] }],
        ] as const) {
          const createConfig: ApiRequestConfig = {
            url: {
              raw: '{{baseUrl}}/canvas/walls',
              host: ['{{baseUrl}}'],
              path: ['canvas', 'walls'],
              query: [{ key: 'clientId', value: '{{clientId}}' }]
            },
            method: 'POST',
            header: apiHeaders,
            body: { mode: 'raw', raw: JSON.stringify({ data }) }
          };
          const response = await makeRequest(replaceVariables(createConfig, testVariables));
          expect(response.status).toBe(200);
          expect(response.data.data[0]._id).toBeTruthy();
          if (key === 'door') doorWallId = response.data.data[0]._id;
          else plainWallId = response.data.data[0]._id;
        }
      }, 30000);

      test('opens the door by name', async () => {
        expect(doorWallId).toBeTruthy();
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          doorConfig(doorWallId!, { state: 'open' }),
          testVariables,
          '/canvas/walls/{wallId}/door - open'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toMatchObject({
          wallId: doorWallId, ds: 1, state: 'open'
        });
      }, 30000);

      test('locks the door by name and closes it by number', async () => {
        expect(doorWallId).toBeTruthy();
        setVariable('clientId', getClientId());

        const lock = await makeRequest(replaceVariables(
          doorConfig(doorWallId!, { state: 'locked' }), testVariables
        ));
        expect(lock.status).toBe(200);
        expect(lock.data.ds).toBe(2);

        const close = await makeRequest(replaceVariables(
          doorConfig(doorWallId!, { state: 0 }), testVariables
        ));
        expect(close.status).toBe(200);
        expect(close.data).toMatchObject({ ds: 0, state: 'closed' });
      }, 30000);

      test('door state is persisted on the wall document', async () => {
        expect(doorWallId).toBeTruthy();
        setVariable('clientId', getClientId());

        const open = await makeRequest(replaceVariables(
          doorConfig(doorWallId!, { state: 'open' }), testVariables
        ));
        expect(open.status).toBe(200);

        const getConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/canvas/walls',
            host: ['{{baseUrl}}'],
            path: ['canvas', 'walls'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'documentId', value: doorWallId! }
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };
        const response = await makeRequest(replaceVariables(getConfig, testVariables));
        expect(response.status).toBe(200);
        expect(response.data.data[0].ds).toBe(1);
        expect(response.data.data[0].door).toBe(1);
      }, 30000);

      test('400 when the wall is not a door', async () => {
        expect(plainWallId).toBeTruthy();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          doorConfig(plainWallId!, { state: 'open' }), testVariables
        ));
        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/is not a door/);
      }, 30000);

      test('400 for invalid state and unknown wall', async () => {
        expect(doorWallId).toBeTruthy();
        setVariable('clientId', getClientId());

        const badState = await makeRequest(replaceVariables(
          doorConfig(doorWallId!, { state: 'ajar' }), testVariables
        ));
        expect(badState.status).toBe(400);
        expect(badState.data.error).toMatch(/Invalid door state/);

        const badWall = await makeRequest(replaceVariables(
          doorConfig('noSuchWall123456', { state: 'open' }), testVariables
        ));
        expect(badWall.status).toBe(400);
        expect(badWall.data.error).toMatch(/Wall not found/);
      }, 30000);

      test('400 when state is missing', async () => {
        expect(doorWallId).toBeTruthy();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          doorConfig(doorWallId!, {}), testVariables
        ));
        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/state/);
      }, 30000);

      test('cleanup - delete the test walls', async () => {
        setVariable('clientId', getClientId());

        for (const wallId of [doorWallId, plainWallId]) {
          if (!wallId) continue;
          const deleteConfig: ApiRequestConfig = {
            url: {
              raw: '{{baseUrl}}/canvas/walls',
              host: ['{{baseUrl}}'],
              path: ['canvas', 'walls'],
              query: [
                { key: 'clientId', value: '{{clientId}}' },
                { key: 'documentId', value: wallId }
              ]
            },
            method: 'DELETE',
            header: apiHeaders,
            body: { mode: 'raw', raw: JSON.stringify({}) }
          };
          const response = await makeRequest(replaceVariables(deleteConfig, testVariables));
          expect(response.status).toBe(200);
        }
      }, 30000);
    });
  });
});
