/**
 * @description JSON Patch (RFC 6902) endpoint test
 * @endpoints PATCH /patch
 *
 * Exposes the module's existing apply-patch handler over the relay. Seeds a
 * journal, applies a replace op to its name, and verifies through GET /get.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { registerForCleanup } from '../../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];
const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

function patchConfig(body: any): ApiRequestConfig {
  return {
    url: { raw: '{{baseUrl}}/patch', host: ['{{baseUrl}}'], path: ['patch'], query: [{ key: 'clientId', value: '{{clientId}}' }] },
    method: 'PATCH', header: apiHeaders, body: { mode: 'raw', raw: JSON.stringify(body) },
  };
}

function getConfig(uuid: string): ApiRequestConfig {
  return {
    url: { raw: '{{baseUrl}}/get', host: ['{{baseUrl}}'], path: ['get'], query: [{ key: 'clientId', value: '{{clientId}}' }, { key: 'uuid', value: uuid }] },
    method: 'GET', header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
  };
}

describe('Apply Patch', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      saveExamples(capturedExamples, path.join(__dirname, '../../../docs/examples/patch-examples.json'));
    }
  });

  forEachVersion((version, getClientId) => {
    let uuid: string;

    describe(`PATCH /patch (v${version})`, () => {
      test('seeds a document to patch', async () => {
        setVariable('clientId', getClientId());
        const res = await makeRequest(replaceVariables(
          {
            url: { raw: '{{baseUrl}}/create', host: ['{{baseUrl}}'], path: ['create'], query: [{ key: 'clientId', value: '{{clientId}}' }] },
            method: 'POST', header: apiHeaders,
            body: { mode: 'raw', raw: JSON.stringify({ entityType: 'JournalEntry', data: { name: 'test-patch-target' } }) },
          } as ApiRequestConfig, testVariables));
        expect(res.status).toBe(200);
        uuid = res.data.uuid ?? res.data.entity?.uuid;
        registerForCleanup(version, uuid);
      }, 30000);

      test('applies a replace op to a top-level field', async () => {
        const captured = await captureExample(
          patchConfig({ uuid, operations: [{ op: 'replace', path: '/name', value: 'test-patch-renamed' }] }),
          testVariables, '/patch - replace name');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        expect(captured.response.data.applied).toBe(1);

        const got = await makeRequest(replaceVariables(getConfig(uuid), testVariables));
        expect(JSON.stringify(got.data)).toContain('test-patch-renamed');
      }, 30000);

      test('400 on missing operations and unknown uuid', async () => {
        const noOps = await makeRequest(replaceVariables(patchConfig({ uuid }), testVariables));
        expect(noOps.status).toBe(400);

        const missing = await makeRequest(replaceVariables(
          patchConfig({ uuid: 'JournalEntry.does-not-exist', operations: [{ op: 'replace', path: '/name', value: 'x' }] }), testVariables));
        expect(missing.status).toBe(400);
        expect(JSON.stringify(missing.data)).toMatch(/not found/i);
      }, 30000);
    });
  });
});
