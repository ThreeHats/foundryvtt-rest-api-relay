/**
 * @description Client listing endpoint tests
 * @endpoints GET /clients
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

const capturedExamples: any[] = [];

describe('Clients', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/clients-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`/clients (v${version})`, () => {
      test('lists connected clients with world and system fields', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/clients',
            host: ['{{baseUrl}}'],
            path: ['clients'],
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
          '/clients'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('total');
        expect(captured.response.data).toHaveProperty('clients');
        expect(Array.isArray(captured.response.data.clients)).toBe(true);
        expect(captured.response.data.total).toBeGreaterThanOrEqual(1);

        const client = captured.response.data.clients[0];
        expect(client).toHaveProperty('clientId');
        expect(client).toHaveProperty('instanceId');
        expect(client).toHaveProperty('lastSeen');
        expect(client).toHaveProperty('connectedSince');
        expect(client).toHaveProperty('worldId');
        expect(client).toHaveProperty('worldTitle');
        expect(client).toHaveProperty('foundryVersion');
        expect(client).toHaveProperty('systemId');
        expect(client).toHaveProperty('systemTitle');
        expect(client).toHaveProperty('systemVersion');

        // This version's clientId must be in the list, and must report the
        // worldId the session stored at startup. A stale or cross-wired
        // clientId (another version's world answers) fails here, and not in a
        // later suite.
        const ownClientId = getClientId();
        const ownClient = captured.response.data.clients.find(
          (c: any) => c.clientId === ownClientId
        );
        expect(ownClient).toBeDefined();
        const expectedWorldId = getGlobalVariable(version, 'worldId');
        if (expectedWorldId) {
          expect(ownClient.worldId).toBe(expectedWorldId);
        }
      });

      test('401 without an API key', async () => {
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/clients',
            host: ['{{baseUrl}}'],
            path: ['clients'],
          },
          method: 'GET',
          header: []
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/clients (unauthorized)'
        );

        expect(captured.response.status).toBe(401);
      });
    });
  });
});
