/**
 * @description Token targeting for the connected client
 * @endpoints GET /targets, PUT /targets, DELETE /targets
 *
 * Runs after utility-endpoints.test.ts, which selects a token on the active
 * test scene and stores its UUID as `selectedTokenUuid`.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

const capturedExamples: any[] = [];

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

describe('Token Targeting', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/targets-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {

    describe(`PUT /targets (v${version})`, () => {
      test('targets a token by uuid and returns the target list', async () => {
        setVariable('clientId', getClientId());
        const tokenUuid = getGlobalVariable(version, 'selectedTokenUuid');
        expect(tokenUuid).toBeDefined();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/targets',
            host: ['{{baseUrl}}'],
            path: ['targets'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'PUT',
          header: apiHeaders,
          body: {
            mode: 'raw',
            raw: JSON.stringify({ uuids: [tokenUuid] })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/targets');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.targeted).toEqual([tokenUuid]);
        expect(captured.response.data.failed).toEqual([]);
        expect(captured.response.data.targets).toHaveLength(1);
        expect(captured.response.data.targets[0]).toHaveProperty('tokenUuid', tokenUuid);
      }, 30000);

      test('400 when uuids is missing', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/targets',
            host: ['{{baseUrl}}'],
            path: ['targets'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'PUT',
          header: apiHeaders,
          body: { mode: 'raw', raw: JSON.stringify({}) }
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(400);
        expect(response.data).toHaveProperty('error');
      }, 30000);
    });

    describe(`GET /targets (v${version})`, () => {
      test('lists the targeted token with its uuid and id', async () => {
        setVariable('clientId', getClientId());
        const tokenUuid = getGlobalVariable(version, 'selectedTokenUuid');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/targets',
            host: ['{{baseUrl}}'],
            path: ['targets'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const captured = await captureExample(requestConfig, testVariables, '/targets');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(Array.isArray(captured.response.data.targets)).toBe(true);
        expect(captured.response.data.targets).toHaveLength(1);
        expect(captured.response.data.targets[0]).toHaveProperty('tokenUuid', tokenUuid);
        expect(captured.response.data.targets[0]).toHaveProperty('tokenId');
      }, 30000);
    });

    describe(`DELETE /targets (v${version})`, () => {
      test('clears every target and reports the count', async () => {
        setVariable('clientId', getClientId());
        const tokenUuid = getGlobalVariable(version, 'selectedTokenUuid');

        // Set this test's own target so the cleared count asserts against a
        // state this test made, not the earlier PUT test's.
        const putConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/targets',
            host: ['{{baseUrl}}'],
            path: ['targets'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'PUT',
          header: apiHeaders,
          body: { mode: 'raw', raw: JSON.stringify({ uuids: [tokenUuid] }) }
        };
        const putResponse = await makeRequest(replaceVariables(putConfig, testVariables));
        expect(putResponse.status).toBe(200);
        expect(putResponse.data.targeted).toEqual([tokenUuid]);

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/targets',
            host: ['{{baseUrl}}'],
            path: ['targets'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'DELETE',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data).toHaveProperty('cleared', 1);
      }, 30000);

      test('GET /targets returns no targets after the clear', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/targets',
            host: ['{{baseUrl}}'],
            path: ['targets'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data.targets).toHaveLength(0);
      }, 30000);
    });
  });
});
