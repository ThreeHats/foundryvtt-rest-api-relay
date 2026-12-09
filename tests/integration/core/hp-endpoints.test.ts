/**
 * @description System-agnostic hp delta endpoint tests
 * @endpoints POST /actors/{uuid}/hp
 *
 * Uses the primary actor seeded by entity-endpoints. Reads its hp, applies
 * damage/heal/temp deltas via the adapter-routed endpoint, and restores the
 * original current hp afterward so later suites see an untouched actor.
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getEntityUuid } from '../../helpers/testEntities';
import { requirePrecondition } from '../../helpers/skips';
import * as path from 'path';

const capturedExamples: any[] = [];
const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

function hpConfig(uuid: string, body: any): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/actors/${uuid}/hp`,
      host: ['{{baseUrl}}'], path: ['actors', uuid, 'hp'],
      query: [{ key: 'clientId', value: '{{clientId}}' }],
    },
    method: 'POST', header: apiHeaders, body: { mode: 'raw', raw: JSON.stringify(body) },
  };
}

async function modifyHp(uuid: string, body: any) {
  return makeRequest(replaceVariables(hpConfig(uuid, body), testVariables));
}

describe('Actor HP Delta', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      saveExamples(capturedExamples, path.join(__dirname, '../../../docs/examples/hp-examples.json'));
    }
  });

  forEachVersion((version, getClientId) => {
    let actorUuid: string;
    let originalValue: number;

    describe(`POST /actors/{uuid}/hp (v${version})`, () => {
      beforeAll(() => {
        setVariable('clientId', getClientId());
        actorUuid = getEntityUuid(version, 'Actor', 'primary')!;
      });

      test('damage lowers current hp and returns {value, max, temp}', async () => {
        expect(actorUuid).toBeTruthy();
        const captured = await captureExample(hpConfig(actorUuid, { delta: -3 }), testVariables, '/actors/{uuid}/hp - damage');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        const hp = captured.response.data.hp;
        expect(hp).toHaveProperty('value');
        expect(hp).toHaveProperty('max');
        expect(hp).toHaveProperty('temp');
        originalValue = hp.value + 3;
      }, 30000);

      test('healing restores hp and clamps at max by default', async () => {
        const res = await modifyHp(actorUuid, { delta: 9999 });
        expect(res.status).toBe(200);
        expect(res.data.hp.value).toBe(res.data.hp.max);
      }, 30000);

      test('temp=true adjusts temporary hp without touching current hp', async () => {
        const before = (await modifyHp(actorUuid, { delta: 0 })).data.hp;
        const res = await modifyHp(actorUuid, { delta: 5, temp: true });
        expect(res.status).toBe(200);
        expect(res.data.hp.temp).toBe(5);
        expect(res.data.hp.value).toBe(before.value);
        await modifyHp(actorUuid, { delta: -9999, temp: true }); // reset temp to 0
      }, 30000);

      test('400 on missing delta and unknown actor', async () => {
        const noDelta = await modifyHp(actorUuid, {});
        expect(noDelta.status).toBe(400);

        const missing = await modifyHp('Actor.does-not-exist', { delta: -1 });
        expect(missing.status).toBe(400);
        expect(JSON.stringify(missing.data)).toMatch(/not found/i);
      }, 30000);

      test('restores the actor to its original current hp', async () => {
        requirePrecondition(typeof originalValue === 'number',
          'original hp recorded by the damage test');
        const cur = (await modifyHp(actorUuid, { delta: 0 })).data.hp.value;
        await modifyHp(actorUuid, { delta: originalValue - cur, clampToMax: false });
        const after = (await modifyHp(actorUuid, { delta: 0 })).data.hp.value;
        expect(after).toBe(originalValue);
      }, 30000);
    });
  });
});
