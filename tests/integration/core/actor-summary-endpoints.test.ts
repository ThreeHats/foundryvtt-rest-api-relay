/**
 * @description Lightweight Actor Summary Endpoint Tests
 * @endpoints GET /actors/summary
 *
 * Runs after entity-endpoints so the world contains the created test actors.
 * On dnd5e worlds the summaries carry hp/ac/level/class from the systems
 * adapter; other systems return identity fields only (systemAware=false).
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getEntityUuid } from '../../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];

function summaryConfig(query: { key: string; value: string }[] = []): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/actors/summary',
      host: ['{{baseUrl}}'],
      path: ['actors', 'summary'],
      query: [{ key: 'clientId', value: '{{clientId}}' }, ...query]
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
  };
}

describe('Actor Summary', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/actor-summary-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`GET /actors/summary (v${version})`, () => {
      test('returns lightweight summaries for all world actors', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          summaryConfig(),
          testVariables,
          '/actors/summary - list'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.error).toBeUndefined();
        expect(typeof data.systemAware).toBe('boolean');
        expect(data.count).toBe(data.actors.length);
        expect(data.total).toBeGreaterThanOrEqual(data.count);
        expect(data.actors.length).toBeGreaterThan(0);

        const primaryUuid = getEntityUuid(version, 'Actor', 'primary');
        if (primaryUuid) {
          const primary = data.actors.find((a: any) => a.uuid === primaryUuid);
          expect(primary).toBeDefined();
          expect(primary.name).toBeTruthy();
          expect(primary.type).toBeTruthy();
          if (data.systemAware) {
            // dnd5e adapter fields
            expect(primary).toHaveProperty('hp');
            expect(primary).toHaveProperty('ac');
            expect(primary).toHaveProperty('level');
            expect(primary).toHaveProperty('class');
            expect(primary.hp).toHaveProperty('value');
            expect(primary.hp).toHaveProperty('max');
          }
        }

        // Summaries must stay lightweight: no full system payloads
        for (const actor of data.actors) {
          expect(actor.system).toBeUndefined();
          expect(actor.items).toBeUndefined();
        }
      }, 30000);

      test('applies actorType filter and limit', async () => {
        setVariable('clientId', getClientId());

        const all = await makeRequest(replaceVariables(summaryConfig(), testVariables));
        expect(all.status).toBe(200);
        const total = all.data.total;

        const limited = await makeRequest(
          replaceVariables(summaryConfig([{ key: 'limit', value: '1' }]), testVariables)
        );
        expect(limited.status).toBe(200);
        expect(limited.data.count).toBeLessThanOrEqual(1);
        expect(limited.data.total).toBe(total);

        const typed = await makeRequest(
          replaceVariables(summaryConfig([{ key: 'actorType', value: 'character' }]), testVariables)
        );
        expect(typed.status).toBe(200);
        for (const actor of typed.data.actors) {
          expect(actor.type).toBe('character');
        }
      }, 30000);
    });
  });
});
