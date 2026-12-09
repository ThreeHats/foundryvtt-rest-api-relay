/**
 * @description Canvas Ping + Fog of War Endpoint Tests
 * @endpoints POST /canvas/ping, POST /fog/reset, POST /fog/reveal, POST /fog/hide
 *
 * Runs after the scene suite, so a test scene is active and viewed. It pings
 * that scene, resets its fog, reveals a circle region and a polygon region,
 * then hides the circle again. The region endpoints edit the stored
 * FogExploration image of each user (white = explored, black = unexplored).
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

function postConfig(urlPath: string[], body: Record<string, unknown>): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/${urlPath.join('/')}`,
      host: ['{{baseUrl}}'],
      path: urlPath,
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'POST',
    header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
    body: { mode: 'raw', raw: JSON.stringify(body, null, 2) }
  };
}

describe('Canvas Pings & Fog of War', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/fog-ping-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`POST /canvas/ping (v${version})`, () => {
      test('pings the viewed scene at coordinates', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          postConfig(['canvas', 'ping'], { x: 1000, y: 1000 }),
          testVariables,
          '/canvas/ping - trigger'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.x).toBe(1000);
        expect(captured.response.data.y).toBe(1000);
        expect(captured.response.data.sceneId).toBeTruthy();
        expect(captured.response.data.pulled).toBe(false);
      }, 60000);

      test('pull with a ping style and color reports pulled true', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          postConfig(['canvas', 'ping'], {
            x: 500, y: 750, pull: true, pingStyle: 'alert', pingColor: '#ff6400'
          }),
          testVariables
        ));
        expect(response.status).toBe(200);
        expect(response.data.pulled).toBe(true);
      }, 60000);

      test('a missing y and a scene that is not viewed both return 4xx', async () => {
        setVariable('clientId', getClientId());

        const noCoords = await makeRequest(replaceVariables(
          postConfig(['canvas', 'ping'], { x: 100 }),
          testVariables
        ));
        expect(noCoords.status).toBeGreaterThanOrEqual(400);

        const wrongScene = await makeRequest(replaceVariables(
          postConfig(['canvas', 'ping'], { x: 100, y: 100, sceneId: 'not-a-real-scene' }),
          testVariables
        ));
        expect(wrongScene.status).toBeGreaterThanOrEqual(400);
        expect(JSON.stringify(wrongScene.data)).toMatch(/viewed scene/i);
      }, 60000);
    });

    describe(`POST /fog/reset (v${version})`, () => {
      test('resets fog for the viewed scene', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          postConfig(['fog', 'reset'], {}),
          testVariables,
          '/fog/reset - reset'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.reset).toBe(true);
        expect(captured.response.data.sceneId).toBeTruthy();
      }, 60000);
    });

    describe(`POST /fog/reveal + /fog/hide (v${version})`, () => {
      const circle = { x: 1000, y: 1000, radius: 300 };

      test('reveals a circle region, then hides it back', async () => {
        setVariable('clientId', getClientId());

        const reveal = await captureExample(
          postConfig(['fog', 'reveal'], { circle }),
          testVariables,
          '/fog/reveal - circle'
        );
        capturedExamples.push(reveal);

        expect(reveal.response.status).toBe(200);
        expect(reveal.response.data.action).toBe('reveal');
        expect(reveal.response.data.sceneId).toBeTruthy();
        expect(Array.isArray(reveal.response.data.usersUpdated)).toBe(true);
        expect(Array.isArray(reveal.response.data.usersCreated)).toBe(true);
        expect(
          reveal.response.data.usersUpdated.length + reveal.response.data.usersCreated.length
        ).toBeGreaterThan(0);
        expect(reveal.response.data.failed).toEqual([]);

        const hide = await captureExample(
          postConfig(['fog', 'hide'], { circle }),
          testVariables,
          '/fog/hide - circle'
        );
        capturedExamples.push(hide);

        expect(hide.response.status).toBe(200);
        expect(hide.response.data.action).toBe('hide');
        expect(hide.response.data.sceneId).toBe(reveal.response.data.sceneId);
        // The reveal stored exploration for every user, so the hide edits
        // at least those same records.
        expect(hide.response.data.usersUpdated.length).toBeGreaterThan(0);
        expect(hide.response.data.failed).toEqual([]);
      }, 60000);

      test('reveals a polygon region', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          postConfig(['fog', 'reveal'], {
            polygon: [
              { x: 500, y: 500 },
              { x: 900, y: 500 },
              { x: 900, y: 900 },
              { x: 500, y: 900 }
            ]
          }),
          testVariables
        ));
        expect(response.status).toBe(200);
        expect(response.data.action).toBe('reveal');
        expect(response.data.failed).toEqual([]);
      }, 60000);

      test('rejects a missing region, both regions, and a short polygon', async () => {
        setVariable('clientId', getClientId());

        const none = await makeRequest(replaceVariables(
          postConfig(['fog', 'reveal'], {}),
          testVariables
        ));
        expect(none.status).toBeGreaterThanOrEqual(400);
        expect(JSON.stringify(none.data)).toMatch(/polygon|circle/i);

        const both = await makeRequest(replaceVariables(
          postConfig(['fog', 'hide'], {
            circle,
            polygon: [{ x: 0, y: 0 }, { x: 100, y: 0 }, { x: 100, y: 100 }]
          }),
          testVariables
        ));
        expect(both.status).toBeGreaterThanOrEqual(400);

        const short = await makeRequest(replaceVariables(
          postConfig(['fog', 'reveal'], { polygon: [{ x: 0, y: 0 }, { x: 100, y: 100 }] }),
          testVariables
        ));
        expect(short.status).toBeGreaterThanOrEqual(400);
      }, 60000);
    });
  });
});
