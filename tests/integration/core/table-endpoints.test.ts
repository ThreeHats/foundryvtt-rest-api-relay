/**
 * @description Rollable table create, read, draw, reset, update and delete
 * @endpoints GET /tables, POST /tables, GET /tables/{tableId},
 *            POST /tables/{tableId}/roll, GET /tables/{tableId}/results,
 *            POST /tables/{tableId}/reset, PATCH /tables/{tableId},
 *            DELETE /tables/{tableId}
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

const capturedExamples: any[] = [];

const TEST_TABLE_NAME = 'test-rest-api-table';

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

describe('Rollable Tables', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/table-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {

    describe(`POST /tables (v${version})`, () => {
      test('creates a rollable table with two results', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/tables',
            host: ['{{baseUrl}}'],
            path: ['tables'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: apiHeaders,
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              name: TEST_TABLE_NAME,
              description: 'Table created by the integration suite',
              formula: '1d2',
              replacement: true,
              displayRoll: false,
              results: [
                { text: 'Result One', weight: 1, range: [1, 1] },
                { text: 'Result Two', weight: 1, range: [2, 2] }
              ]
            })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/tables');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('table');
        expect(captured.response.data.table).toHaveProperty('id');
        expect(captured.response.data.table).toHaveProperty('name', TEST_TABLE_NAME);
        expect(captured.response.data.table.results).toHaveLength(2);

        setGlobalVariable(version, 'testTableId', captured.response.data.table.id);
      }, 30000);
    });

    describe(`GET /tables (v${version})`, () => {
      test('lists the tables with their formula and result count', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/tables',
            host: ['{{baseUrl}}'],
            path: ['tables'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const captured = await captureExample(requestConfig, testVariables, '/tables');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('tables');
        expect(Array.isArray(captured.response.data.tables)).toBe(true);

        const testTable = captured.response.data.tables.find((t: any) => t.name === TEST_TABLE_NAME);
        expect(testTable).toBeDefined();
        expect(testTable).toHaveProperty('formula', '1d2');
        expect(testTable).toHaveProperty('resultsCount', 2);
      }, 30000);
    });

    describe(`GET /tables/{tableId} (v${version})`, () => {
      test('returns the table with its results and drawn flags', async () => {
        setVariable('clientId', getClientId());
        const tableId = getGlobalVariable(version, 'testTableId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/tables/${tableId}`,
            host: ['{{baseUrl}}'],
            path: ['tables', tableId],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data).toHaveProperty('table');
        expect(response.data.table).toHaveProperty('id', tableId);
        expect(response.data.table).toHaveProperty('results');
        expect(response.data.table.results).toHaveLength(2);
        expect(response.data.table.results[0]).toHaveProperty('text');
        expect(response.data.table.results[0]).toHaveProperty('drawn');
      }, 30000);

      test('400 for an unknown table id', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/tables/does-not-exist',
            host: ['{{baseUrl}}'],
            path: ['tables', 'does-not-exist'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(400);
        expect(response.data).toHaveProperty('error');
      }, 30000);
    });

    describe(`POST /tables/{tableId}/roll (v${version})`, () => {
      test('draws one result and returns the roll total', async () => {
        setVariable('clientId', getClientId());
        const tableId = getGlobalVariable(version, 'testTableId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/tables/${tableId}/roll`,
            host: ['{{baseUrl}}'],
            path: ['tables', tableId, 'roll'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: apiHeaders,
          body: {
            mode: 'raw',
            raw: JSON.stringify({ displayChat: false })
          }
        };

        const captured = await captureExample(requestConfig, testVariables, '/tables/{tableId}/roll');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('results');
        expect(captured.response.data.results).toHaveLength(1);
        expect(typeof captured.response.data.total).toBe('number');
        expect(['Result One', 'Result Two']).toContain(captured.response.data.results[0].text);
      }, 30000);
    });

    describe(`GET /tables/{tableId}/results (v${version})`, () => {
      test('lists the two results of the table', async () => {
        setVariable('clientId', getClientId());
        const tableId = getGlobalVariable(version, 'testTableId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/tables/${tableId}/results`,
            host: ['{{baseUrl}}'],
            path: ['tables', tableId, 'results'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data).toHaveProperty('results');
        expect(response.data.results).toHaveLength(2);
      }, 30000);
    });

    describe(`POST /tables/{tableId}/reset (v${version})`, () => {
      test('resets the drawn results and echoes the table id', async () => {
        setVariable('clientId', getClientId());
        const tableId = getGlobalVariable(version, 'testTableId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/tables/${tableId}/reset`,
            host: ['{{baseUrl}}'],
            path: ['tables', tableId, 'reset'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: apiHeaders
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data).toHaveProperty('tableId', tableId);
      }, 30000);
    });

    describe(`PATCH /tables/{tableId} (v${version})`, () => {
      test('updates the table description', async () => {
        setVariable('clientId', getClientId());
        const tableId = getGlobalVariable(version, 'testTableId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/tables/${tableId}`,
            host: ['{{baseUrl}}'],
            path: ['tables', tableId],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'PATCH',
          header: apiHeaders,
          body: {
            mode: 'raw',
            raw: JSON.stringify({ data: { description: 'Updated by the integration suite' } })
          }
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data).toHaveProperty('table');
        expect(response.data.table).toHaveProperty('id', tableId);
      }, 30000);
    });

    describe(`DELETE /tables/{tableId} (v${version})`, () => {
      test('deletes the table and echoes the table id', async () => {
        setVariable('clientId', getClientId());
        const tableId = getGlobalVariable(version, 'testTableId');

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/tables/${tableId}`,
            host: ['{{baseUrl}}'],
            path: ['tables', tableId],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'DELETE',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data).toHaveProperty('tableId', tableId);
      }, 30000);
    });
  });
});
