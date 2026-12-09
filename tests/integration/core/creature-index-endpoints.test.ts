/**
 * @description System-Aware Compendium Index Endpoint Tests
 * @endpoints POST /compendium/index/rebuild, GET /compendium/index
 *
 * The index is stored in a world-scoped module setting, one sub-index per
 * document type (Actor by default, Item optional), and rebuilt manually
 * only. These tests rebuild the index from the test world's packs and
 * verify the cached index, filters, limit and offset behavior, and per-type
 * isolation.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

function rebuildConfig(body: any = {}): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/compendium/index/rebuild',
      host: ['{{baseUrl}}'],
      path: ['compendium', 'index', 'rebuild'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' }
    ],
    body: { mode: 'raw', raw: JSON.stringify(body) }
  };
}

function indexConfig(query: { key: string; value: string }[] = []): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/compendium/index',
      host: ['{{baseUrl}}'],
      path: ['compendium', 'index'],
      query: [{ key: 'clientId', value: '{{clientId}}' }, ...query]
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
  };
}

describe('Compendium Index', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/creature-index-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    let entryCount = 0;
    let itemEntryCount = 0;

    describe(`POST /compendium/index/rebuild (v${version})`, () => {
      test('rebuilds the Actor index by default', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          rebuildConfig(),
          testVariables,
          '/compendium/index/rebuild - rebuild'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.error).toBeUndefined();
        expect(data.documentType).toBe('Actor');
        expect(data.builtAt).toBeGreaterThan(0);
        expect(Array.isArray(data.packsIndexed)).toBe(true);
        expect(typeof data.entryCount).toBe('number');
        expect(data.sizeBytes).toBeGreaterThan(0);

        // Every indexed pack's per-pack counts must sum to the total
        const sum = data.packsIndexed.reduce((acc: number, p: any) => acc + p.entries, 0);
        expect(sum).toBe(data.entryCount);

        entryCount = data.entryCount;
      }, 90000);

      test('rebuilds the Item index without touching the Actor index', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          rebuildConfig({ documentType: 'Item' }),
          testVariables,
          '/compendium/index/rebuild - items'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.error).toBeUndefined();
        expect(data.documentType).toBe('Item');
        expect(typeof data.entryCount).toBe('number');
        itemEntryCount = data.entryCount;

        // The Actor index must survive an Item rebuild.
        const actorIndex = await makeRequest(replaceVariables(indexConfig(), testVariables));
        expect(actorIndex.status).toBe(200);
        expect(actorIndex.data.total).toBe(entryCount);
      }, 90000);

      test('rejects an unknown documentType', async () => {
        setVariable('clientId', getClientId());
        const response = await makeRequest(
          replaceVariables(rebuildConfig({ documentType: 'Widget' }), testVariables)
        );
        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Unsupported documentType 'Widget'/);
      }, 30000);

      test('rejects unknown pack ids', async () => {
        setVariable('clientId', getClientId());
        const response = await makeRequest(
          replaceVariables(rebuildConfig({ packs: ['world.does-not-exist'] }), testVariables)
        );
        expect(response.status).toBe(400);
        expect(JSON.stringify(response.data)).toMatch(/not found/);
      }, 30000);
    });

    describe(`GET /compendium/index (v${version})`, () => {
      test('returns the cached Actor index by default', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          indexConfig(),
          testVariables,
          '/compendium/index - get'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.error).toBeUndefined();
        expect(data.documentType).toBe('Actor');
        expect(data.builtAt).toBeGreaterThan(0);
        // total is the unpaged count; the response itself is paged so a large
        // index cannot put megabytes on the relay socket.
        expect(data.total).toBe(entryCount);
        expect(data.returned).toBe(Math.min(entryCount, data.limit));
        expect(data.entries).toHaveLength(data.returned);
        expect(data.truncated).toBe(entryCount > data.limit);

        if (entryCount > 0) {
          const entry = data.entries[0];
          expect(entry.uuid).toMatch(/^Compendium\./);
          expect(entry.name).toBeTruthy();
          expect(entry.pack).toBeTruthy();
        }
      }, 30000);

      test('returns the cached Item index for documentType=Item', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          indexConfig([{ key: 'documentType', value: 'Item' }]),
          testVariables,
          '/compendium/index - items'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.error).toBeUndefined();
        expect(data.documentType).toBe('Item');
        expect(data.total).toBe(itemEntryCount);

        if (itemEntryCount > 0) {
          const entry = data.entries[0];
          expect(entry.uuid).toMatch(/^Compendium\./);
          expect(entry.pack).toBeTruthy();
        }

        // Item filters are accepted and only narrow the result.
        const filtered = await makeRequest(
          replaceVariables(indexConfig([
            { key: 'documentType', value: 'Item' },
            { key: 'rarity', value: 'common' }
          ]), testVariables)
        );
        expect(filtered.status).toBe(200);
        expect(filtered.data.total).toBeLessThanOrEqual(itemEntryCount);
      }, 30000);

      test('applies limit and filters index-side', async () => {
        setVariable('clientId', getClientId());

        const limited = await makeRequest(
          replaceVariables(indexConfig([{ key: 'limit', value: '1' }]), testVariables)
        );
        expect(limited.status).toBe(200);
        expect(limited.data.total).toBe(entryCount);
        expect(limited.data.returned).toBeLessThanOrEqual(1);

        // An impossible CR range must return zero entries (system-aware
        // installs) or zero matches (generic installs have no cr field).
        const filtered = await makeRequest(
          replaceVariables(indexConfig([{ key: 'crMin', value: '99999' }]), testVariables)
        );
        expect(filtered.status).toBe(200);
        expect(filtered.data.returned).toBe(0);
      }, 30000);

      test('offset returns the next page', async () => {
        if (entryCount < 2) {
          requirePrecondition(false, 'two or more creature entries in the rebuilt index (dnd5e ships Actor packs)');
          return;
        }
        setVariable('clientId', getClientId());

        const page1 = await makeRequest(
          replaceVariables(indexConfig([{ key: 'limit', value: '1' }]), testVariables)
        );
        expect(page1.status).toBe(200);
        expect(page1.data.offset).toBe(0);
        expect(page1.data.returned).toBe(1);
        expect(page1.data.truncated).toBe(true);

        const captured = await captureExample(
          indexConfig([{ key: 'limit', value: '1' }, { key: 'offset', value: '1' }]),
          testVariables,
          '/compendium/index - page 2'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const page2 = captured.response.data;
        expect(page2.error).toBeUndefined();
        expect(page2.total).toBe(entryCount);
        expect(page2.offset).toBe(1);
        expect(page2.limit).toBe(1);
        expect(page2.returned).toBe(1);
        expect(page2.truncated).toBe(entryCount > 2);
        expect(page2.entries[0].uuid).not.toBe(page1.data.entries[0].uuid);
      }, 30000);

      test('name filter narrows results', async () => {
        if (entryCount === 0) {
          requirePrecondition(false, 'creature entries in the rebuilt index (dnd5e ships Actor packs)');
          return;
        }
        setVariable('clientId', getClientId());

        const all = await makeRequest(replaceVariables(indexConfig(), testVariables));
        const firstName = all.data.entries[0].name as string;
        const needle = firstName.slice(0, Math.min(4, firstName.length));

        const filtered = await makeRequest(
          replaceVariables(indexConfig([{ key: 'name', value: needle }]), testVariables)
        );
        expect(filtered.status).toBe(200);
        expect(filtered.data.returned).toBeGreaterThan(0);
        for (const entry of filtered.data.entries) {
          expect(entry.name.toLowerCase()).toContain(needle.toLowerCase());
        }
      }, 30000);
    });
  });
});
