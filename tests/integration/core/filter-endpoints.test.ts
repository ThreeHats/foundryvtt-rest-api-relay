/**
 * @description Unified Document Filtering Endpoint Tests
 * @endpoints POST /filter
 *
 * One endpoint filters every supported document type (Actor, Item). The
 * generic name/actorType/itemType/limit criteria run on every system.
 * System-specific criteria (cr, rarity, ...) run only against dnd5e clients
 * through forEachVersionWithSystem. The compendium scope reads the index
 * that POST /compendium/index/rebuild builds.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion, forEachVersionWithSystem } from '../../helpers/multiVersion';
import { getEntityUuid } from '../../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

function filterConfig(body: any): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/filter`,
      host: ['{{baseUrl}}'],
      path: ['filter'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'POST',
    header: apiHeaders,
    body: { mode: 'raw', raw: JSON.stringify(body) }
  };
}

function rebuildIndexConfig(body: any = {}): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/compendium/index/rebuild',
      host: ['{{baseUrl}}'],
      path: ['compendium', 'index', 'rebuild'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'POST',
    header: apiHeaders,
    body: { mode: 'raw', raw: JSON.stringify(body) }
  };
}

describe('Unified Document Filtering', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/filter-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`Generic criteria (v${version})`, () => {
      test('empty criteria lists world actors with id, uuid and name', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          filterConfig({ documentType: 'Actor' }), testVariables, '/filter - actors'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.documentType).toBe('Actor');
        expect(data.scope).toBe('world');
        expect(Array.isArray(data.results)).toBe(true);
        expect(data.total).toBeGreaterThan(0);
        expect(data.results[0]).toHaveProperty('id');
        expect(data.results[0]).toHaveProperty('uuid');
        expect(data.results[0]).toHaveProperty('name');
      }, 30000);

      test('a name substring matches the test actor', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        // Read the actor name first. The filter matches a substring of it.
        const getConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/get',
            host: ['{{baseUrl}}'],
            path: ['get'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'uuid', value: actorUuid! }
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };
        const getResponse = await makeRequest(replaceVariables(getConfig, testVariables));
        expect(getResponse.status).toBe(200);
        const actorName: string = getResponse.data.data?.name || getResponse.data.name;
        expect(actorName).toBeTruthy();

        const response = await makeRequest(replaceVariables(
          filterConfig({ documentType: 'Actor', criteria: { name: actorName.slice(0, 6).toLowerCase() } }),
          testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.results.some((r: any) => r.uuid === actorUuid)).toBe(true);
      }, 30000);

      test('limit caps the returned count but not the total', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({ documentType: 'Actor', limit: 1 }), testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.returned).toBeLessThanOrEqual(1);
        expect(response.data.results.length).toBeLessThanOrEqual(1);
        expect(response.data.total).toBeGreaterThanOrEqual(response.data.returned);
      }, 30000);

      test('a name that matches no item returns an empty result set', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          filterConfig({ documentType: 'Item', scope: 'all', criteria: { name: 'zzz-no-such-item-zzz' } }),
          testVariables,
          '/filter - items'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.documentType).toBe('Item');
        expect(captured.response.data.total).toBe(0);
        expect(captured.response.data.results).toEqual([]);
        expect(captured.response.data).toHaveProperty('systemId');
      }, 30000);

      test('missing documentType is a 400', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({}), testVariables
        ));

        expect(response.status).toBe(400);
        expect(JSON.stringify(response.data)).toMatch(/documentType/);
      }, 30000);

      test('unknown documentType is a 400 that lists the supported types', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({ documentType: 'Widget' }), testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Unsupported documentType 'Widget'/);
        expect(response.data.error).toMatch(/Actor, Item/);
      }, 30000);

      test('unknown criteria key is a 400 that lists the supported keys', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({ documentType: 'Actor', criteria: { bogusField: 42 } }), testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/bogusField/);
        expect(response.data.error).toMatch(/Supported/);
      }, 30000);
    });
  });

  forEachVersionWithSystem('dnd5e', (version, getClientId) => {
    describe(`dnd5e system criteria (v${version})`, () => {
      test('a CR range returns a dnd5e-tagged result list', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          filterConfig({ documentType: 'Actor', criteria: { crMin: 0, crMax: 30 } }),
          testVariables,
          '/filter - cr range'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.systemId).toBe('dnd5e');
        expect(Array.isArray(captured.response.data.results)).toBe(true);
      }, 30000);

      test('an unreachable hp minimum returns nothing', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({ documentType: 'Actor', criteria: { hpMin: 999999 } }), testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.total).toBe(0);
      }, 30000);

      test('an ability comparison returns a result list', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({
            documentType: 'Actor',
            criteria: { abilities: [{ ability: 'str', operator: '>=', value: 1 }] }
          }),
          testVariables
        ));

        expect(response.status).toBe(200);
        expect(Array.isArray(response.data.results)).toBe(true);
      }, 30000);

      test('an unknown comparison operator is a 400', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({
            documentType: 'Actor',
            criteria: { abilities: [{ ability: 'str', operator: '~~', value: 10 }] }
          }),
          testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Invalid comparison operator/);
      }, 30000);

      test('rarity and price criteria return a result list', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          filterConfig({ documentType: 'Item', scope: 'all', criteria: { rarity: 'common', priceMax: 100000 } }),
          testVariables,
          '/filter - rarity'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(Array.isArray(captured.response.data.results)).toBe(true);
      }, 30000);

      test('an unreachable spell level returns nothing', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({ documentType: 'Item', scope: 'all', criteria: { spellLevel: 99 } }), testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.total).toBe(0);
      }, 30000);

      test('actors scope tags each item hit with its owner actor', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({ documentType: 'Item', scope: 'actors', limit: 5 }), testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.scope).toBe('actors');
        expect(Array.isArray(response.data.results)).toBe(true);
        // The seeded actors own items, so an empty list means the filter or
        // the per-result loop below checked nothing.
        expect(response.data.results.length).toBeGreaterThan(0);
        for (const result of response.data.results) {
          expect(result).toHaveProperty('actorUuid');
          expect(result).toHaveProperty('actorName');
        }
      }, 30000);

      test('compendium scope returns Compendium uuids and a build time', async () => {
        setVariable('clientId', getClientId());

        // The compendium scope needs an index; rebuild the Actor index first.
        const rebuild = await makeRequest(replaceVariables(rebuildIndexConfig(), testVariables));
        expect(rebuild.status).toBe(200);
        expect(rebuild.data.error).toBeUndefined();

        const captured = await captureExample(
          filterConfig({ documentType: 'Actor', scope: 'compendium', criteria: { crMin: 0, crMax: 30 }, limit: 10 }),
          testVariables,
          '/filter - compendium scope'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.scope).toBe('compendium');
        expect(data.builtAt).toBeGreaterThan(0);
        expect(Array.isArray(data.results)).toBe(true);
        // CR 0-30 covers every SRD monster, so the index must return hits.
        expect(data.results.length).toBeGreaterThan(0);
        for (const result of data.results) {
          expect(result.pack).toBeTruthy();
          expect(result.uuid).toMatch(/^Compendium\./);
        }
      }, 90000);

      test('compendium scope rejects live-world criteria with a 400', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          filterConfig({ documentType: 'Actor', scope: 'compendium', criteria: { hpMin: 1 } }),
          testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/compendium scope/);
      }, 30000);
    });
  });
});
