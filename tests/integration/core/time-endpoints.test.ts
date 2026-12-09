/**
 * @description World time and calendar endpoints across calendar providers
 * @endpoints GET /time, PUT /time, PUT /time/date, POST /time/advance, POST /time/advance-to
 *
 * Exercises the /time namespace across the calendar provider abstraction.
 * Each Foundry major provisions a different timekeeping module (foundry-configs/
 * vNN.json) so a distinct provider wins detection, and every version runs the
 * same normalized get/set/advance/advance-to assertions:
 *   - v12: Simple Calendar (orig, the last major it supports) → 'simple-calendar'.
 *   - v13: Seasons & Stars + Simple Calendar Reborn + Calendaria all installed;
 *     S&S wins by priority → 'seasons-and-stars'. Co-installing the SC-API-
 *     exposing Reborn and Calendaria proves the detection order (the compat-bridge
 *     trap) holds with rival engines present.
 *   - v14: Calendaria alone → 'calendaria'.
 * Simple Calendar Reborn is API-identical to orig SC (same 'simple-calendar'
 * provider, exercised on v12); simple-timekeeping is premium and excluded.
 * The `world-time` branch is the bare fallback for a world with no calendar; with
 * a provider on every configured version it should not be hit.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { Method } from 'axios';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

// The provider each version's world config provisions and expects to win
// detection. Asserted exactly (not by tolerance) to prove the abstraction picks
// the right engine per version.
const EXPECTED_SOURCE: Record<string, string> = {
  '12': 'simple-calendar',
  '13': 'seasons-and-stars',
  '14': 'calendaria',
};

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

// Absolute world time (in seconds) the suite pins the clock to before advancing.
const BASE_TIME = 86400; // day 1, 00:00

function req(method: Method, pathParts: string[], body?: any): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/${pathParts.join('/')}`,
      host: ['{{baseUrl}}'],
      path: pathParts,
      query: [{ key: 'clientId', value: '{{clientId}}' }],
    },
    method,
    header: apiHeaders,
    ...(body !== undefined ? { body: { mode: 'raw', raw: JSON.stringify(body) } } : {}),
  };
}

describe('World Time', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      saveExamples(capturedExamples, path.join(__dirname, '../../../docs/examples/time-examples.json'));
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`World Time (v${version})`, () => {
      // The world clock before the suite, put back when it ends.
      let originalTime: number | undefined;

      beforeAll(async () => {
        setVariable('clientId', getClientId());
        const response = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        if (response.status === 200 && typeof response.data?.worldTime === 'number') {
          originalTime = response.data.worldTime;
        }
      });

      afterAll(async () => {
        if (originalTime === undefined) return;
        setVariable('clientId', getClientId());
        await makeRequest(replaceVariables(req('PUT', ['time'], { time: originalTime }), testVariables));
      });

      test('PUT /time - set the world time to an absolute value', async () => {
        setVariable('clientId', getClientId());
        const captured = await captureExample(req('PUT', ['time'], { time: BASE_TIME }), testVariables, '/time');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('worldTime', BASE_TIME);
      }, 30000);

      test('PUT /time - 400 when time is missing', async () => {
        setVariable('clientId', getClientId());
        const response = await makeRequest(replaceVariables(req('PUT', ['time'], {}), testVariables));

        expect(response.status).toBe(400);
        expect(response.data).toHaveProperty('error');
      }, 30000);

      test('GET /time - returns the world time and current date', async () => {
        setVariable('clientId', getClientId());
        const captured = await captureExample(req('GET', ['time']), testVariables, '/time');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data).toHaveProperty('source');
        expect(typeof data.worldTime).toBe('number');
        const expectedSource = EXPECTED_SOURCE[version];
        if (expectedSource) {
          expect(data.source).toBe(expectedSource);
        }
        if (data.source !== 'world-time') {
          expect(data.components).toBeTruthy();
          expect(typeof data.components.hour).toBe('number');
        }
      }, 30000);

      test('POST /time/advance - advances by bare seconds', async () => {
        setVariable('clientId', getClientId());
        const before = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        const captured = await captureExample(req('POST', ['time', 'advance'], { seconds: 3600 }), testVariables, '/time/advance');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.advancedSeconds).toBe(3600);
        expect(captured.response.data.worldTime).toBe(before.data.worldTime + 3600);
      }, 30000);

      test('POST /time/advance - negative seconds rewind the clock', async () => {
        setVariable('clientId', getClientId());
        const before = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        const resp = await makeRequest(replaceVariables(req('POST', ['time', 'advance'], { seconds: -3600 }), testVariables));

        expect(resp.status).toBe(200);
        expect(resp.data.advancedSeconds).toBe(-3600);
        expect(resp.data.worldTime).toBe(before.data.worldTime - 3600);
      }, 30000);

      test('POST /time/advance - advances 2 hours', async () => {
        setVariable('clientId', getClientId());
        const before = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        const resp = await makeRequest(replaceVariables(req('POST', ['time', 'advance'], { hours: 2 }), testVariables));

        expect(resp.status).toBe(200);
        requirePrecondition(before.data.source !== 'world-time',
          `a calendar provider on v${version} for unit-based advance`);
        expect(resp.data.advancedSeconds).toBe(2 * 3600);
        expect(resp.data.worldTime).toBe(before.data.worldTime + 2 * 3600);
      }, 30000);

      test('POST /time/advance - 400 for an empty duration', async () => {
        setVariable('clientId', getClientId());
        const resp = await makeRequest(replaceVariables(req('POST', ['time', 'advance'], {}), testVariables));
        expect(resp.status).toBe(400);
        expect(resp.data).toHaveProperty('error');
      }, 30000);

      test('PUT /time/date then GET reflects the set time-of-day', async () => {
        setVariable('clientId', getClientId());
        const probe = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        // Every version's config enables a calendar module, so the bare
        // world-time fallback means none of them loaded.
        requirePrecondition(probe.data.source !== 'world-time',
          `a calendar provider on v${version} for absolute set`);

        const captured = await captureExample(req('PUT', ['time', 'date'], { hour: 10, minute: 30, second: 0 }), testVariables, '/time/date');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);

        const getResp = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        expect(getResp.data.components.hour).toBe(10);
        expect(getResp.data.components.minute).toBe(30);
      }, 30000);

      test('POST /time/advance-to - computes next dawn without advancing', async () => {
        setVariable('clientId', getClientId());
        const before = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        requirePrecondition(before.data.source !== 'world-time',
          `a calendar provider on v${version} for advance-to`);

        const captured = await captureExample(
          req('POST', ['time', 'advance-to'], { target: 'dawn', advance: false }),
          testVariables,
          '/time/advance-to',
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.advanced).toBe(false);
        expect(typeof captured.response.data.deltaSeconds).toBe('number');
        expect(captured.response.data.deltaSeconds).toBeGreaterThan(0);
        expect(captured.response.data.targetWorldTime).toBe(before.data.worldTime + captured.response.data.deltaSeconds);

        // Clock must not have moved.
        const after = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        expect(after.data.worldTime).toBe(before.data.worldTime);
      }, 30000);

      test('POST /time/advance-to - advances to noon', async () => {
        setVariable('clientId', getClientId());
        const before = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        requirePrecondition(before.data.source !== 'world-time',
          `a calendar provider on v${version} for advance-to noon`);

        const resp = await makeRequest(replaceVariables(req('POST', ['time', 'advance-to'], { target: 'noon' }), testVariables));
        expect(resp.status).toBe(200);
        expect(resp.data.advanced).toBe(true);
        const after = await makeRequest(replaceVariables(req('GET', ['time']), testVariables));
        expect(after.data.components.hour).toBe(12);
        expect(after.data.components.minute).toBe(0);
      }, 30000);
    });
  });
});
