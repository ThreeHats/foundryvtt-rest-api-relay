/**
 * @description One-call token spawning from an actor
 * @endpoints POST /spawn-token
 *
 * Spawns tokens from the primary actor onto the active scene, exercises the
 * near-placement and add-to-combat paths, and registers spawned tokens for
 * cleanup. addToCombat's created encounter is ended within the test.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getEntityUuid, registerForCleanup } from '../../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];
const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

function spawnConfig(body: any): ApiRequestConfig {
  return {
    url: { raw: '{{baseUrl}}/spawn-token', host: ['{{baseUrl}}'], path: ['spawn-token'], query: [{ key: 'clientId', value: '{{clientId}}' }] },
    method: 'POST', header: apiHeaders, body: { mode: 'raw', raw: JSON.stringify(body) },
  };
}
async function spawn(body: any) {
  return makeRequest(replaceVariables(spawnConfig(body), testVariables));
}

describe('Token Spawn', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      saveExamples(capturedExamples, path.join(__dirname, '../../../docs/examples/token-spawn-examples.json'));
    }
  });

  forEachVersion((version, getClientId) => {
    let actorUuid: string;

    describe(`POST /spawn-token (v${version})`, () => {
      test('spawns count tokens at x/y', async () => {
        setVariable('clientId', getClientId());
        actorUuid = getEntityUuid(version, 'Actor', 'primary')!;
        expect(actorUuid).toBeTruthy();

        const captured = await captureExample(spawnConfig({ actorUuid, x: 1000, y: 1000, count: 2 }), testVariables, '/spawn-token - at coordinates');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        expect(captured.response.data.tokenUuids).toHaveLength(2);
        expect(captured.response.data.count).toBe(2);
        captured.response.data.tokenUuids.forEach((u: string) => registerForCleanup(version, u));
      }, 30000);

      test('places a token adjacent to an existing one via nearUuid', async () => {
        const first = await spawn({ actorUuid, x: 1500, y: 1500 });
        const nearUuid = first.data.tokenUuids[0];
        registerForCleanup(version, nearUuid);

        const res = await spawn({ actorUuid, nearUuid, hidden: true });
        expect(res.status).toBe(200);
        expect(res.data.tokenUuids).toHaveLength(1);
        registerForCleanup(version, res.data.tokenUuids[0]);
      }, 30000);

      test('addToCombat drops the token into combat and rolls initiative', async () => {
        const res = await spawn({ actorUuid, x: 500, y: 500, addToCombat: true, rollInitiative: true });
        expect(res.status).toBe(200);
        expect(res.data.combatId).toBeTruthy();
        res.data.tokenUuids.forEach((u: string) => registerForCleanup(version, u));

        // Clean up the encounter this test created.
        await makeRequest(replaceVariables({
          url: { raw: '{{baseUrl}}/end-encounter', host: ['{{baseUrl}}'], path: ['end-encounter'], query: [{ key: 'clientId', value: '{{clientId}}' }] },
          method: 'POST', header: apiHeaders, body: { mode: 'raw', raw: JSON.stringify({ encounterId: res.data.combatId }) },
        } as ApiRequestConfig, testVariables));
      }, 30000);

      test('400 when actorUuid is missing or unknown', async () => {
        const noActor = await spawn({ x: 0, y: 0 });
        expect(noActor.status).toBe(400);

        const badActor = await spawn({ actorUuid: 'Actor.does-not-exist', x: 0, y: 0 });
        expect(badActor.status).toBe(400);
        expect(JSON.stringify(badActor.data)).toMatch(/not found/i);
      }, 30000);
    });
  });
});
