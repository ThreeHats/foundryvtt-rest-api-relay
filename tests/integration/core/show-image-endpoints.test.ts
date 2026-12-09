/**
 * @description Show an image/handout to players
 * @endpoints POST /players/show-image
 *
 * The headless session has no player clients to display the popout, so these
 * tests verify the share flow is invoked (shared=true), user targeting resolves
 * names to ids, and validation. Uses a core Foundry icon as a safe src.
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
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

function showConfig(body: any): ApiRequestConfig {
  return {
    url: { raw: '{{baseUrl}}/players/show-image', host: ['{{baseUrl}}'], path: ['players', 'show-image'], query: [{ key: 'clientId', value: '{{clientId}}' }] },
    method: 'POST', header: apiHeaders, body: { mode: 'raw', raw: JSON.stringify(body) },
  };
}
async function show(body: any) {
  return makeRequest(replaceVariables(showConfig(body), testVariables));
}

describe('Show Image', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/show-image-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`POST /players/show-image (v${version})`, () => {
      test('shares an image to all players', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          showConfig({ src: 'icons/svg/mystery-man.svg', title: 'Wanted' }),
          testVariables,
          '/players/show-image'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.shared).toBe(true);
        expect(captured.response.data.src).toBe('icons/svg/mystery-man.svg');
      }, 30000);

      test('resolves targeted users by name', async () => {
        const res = await show({ src: 'icons/svg/mystery-man.svg', users: [testVariables.username] });
        expect(res.status).toBe(200);
        // On v13+ the users array is echoed as resolved ids; older versions
        // broadcast to all and may return null. Either way the call succeeds.
        if (res.data.users !== null) {
          expect(Array.isArray(res.data.users)).toBe(true);
          expect(res.data.users.length).toBe(1);
        }
      }, 30000);

      test('400 when src is missing', async () => {
        const res = await show({ title: 'no src' });
        expect(res.status).toBe(400);
      }, 30000);
    });
  });
});
