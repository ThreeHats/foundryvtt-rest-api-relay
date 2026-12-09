/**
 * @description Batch Operation Endpoint Tests
 * @endpoints POST /batch
 *
 * The batch endpoint executes up to 25 operations SEQUENTIALLY over the same
 * WS tunnel with per-operation scope checks and per-operation results: it is
 * NOT atomic (earlier ops stay applied when later ones fail). These tests
 * cover mixed success/failure, stopOnError skipping, and the op cap.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

function batchConfig(body: any): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/batch',
      host: ['{{baseUrl}}'],
      path: ['batch'],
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

describe('Batch Operations', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/batch-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`POST /batch (v${version})`, () => {
      test('executes mixed operations with per-op results', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          batchConfig({
            operations: [
              { type: 'world-info' },
              { type: 'get-table', params: { tableId: 'batch-test-definitely-missing' } },
              { type: 'not-a-real-action' },
              { type: 'rolls', params: { limit: 3 } }
            ]
          }),
          testVariables,
          '/batch - mixed operations'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.results).toHaveLength(4);
        expect(data.succeeded).toBe(2);
        expect(data.failed).toBe(2);
        expect(data.skipped).toBe(0);
        expect(data.stopped).toBe(false);

        const [info, table, unknown, rolls] = data.results;
        expect(info.success).toBe(true);
        expect(info.data).toBeDefined();
        // The transport envelope stays out of per-op data: one success flag
        // per result, and condition paths resolve against this cleaned data.
        expect(info.data.type).toBeUndefined();
        expect(info.data.success).toBeUndefined();
        expect(info.data.requestId).toBeUndefined();

        expect(table.success).toBe(false);
        expect(table.error).toMatch(/not found/i);

        expect(unknown.success).toBe(false);
        expect(unknown.error).toMatch(/unknown action/i);

        expect(rolls.success).toBe(true);
      }, 60000);

      test('stopOnError skips remaining operations after the first failure', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(batchConfig({
          stopOnError: true,
          operations: [
            { type: 'world-info' },
            { type: 'get-table', params: { tableId: 'batch-test-definitely-missing' } },
            { type: 'world-info' }
          ]
        }), testVariables));

        expect(response.status).toBe(200);
        const data = response.data;
        expect(data.stopped).toBe(true);
        expect(data.results[0].success).toBe(true);
        expect(data.results[1].success).toBe(false);
        expect(data.results[2].skipped).toBe(true);
        expect(data.results[2].success).toBe(false);
        expect(data.skipped).toBe(1);
      }, 60000);

      test('sequential mutations apply in order (pause then resume)', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(batchConfig({
          operations: [
            { type: 'pause-game' },
            { type: 'resume-game' }
          ]
        }), testVariables));

        expect(response.status).toBe(200);
        expect(response.data.succeeded).toBe(2);
        expect(response.data.failed).toBe(0);
        // The world must end unpaused since resume ran after pause
        expect(response.data.results[1].data.paused).toBe(false);
      }, 60000);

      test('conditional operations run or skip based on the previous result', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          batchConfig({
            operations: [
              { type: 'pause-game' },
              // Condition paths resolve against the previous op's results[].data:
              // pause-game reports paused at the top level, so the path is
              // 'paused' (world-info would need 'data.paused').
              // paused is true after pause-game → runs
              {
                type: 'resume-game',
                condition: { path: 'paused', op: 'eq', value: true }
              },
              // paused is false after resume-game → skipped
              {
                type: 'pause-game',
                condition: { path: 'paused', op: 'eq', value: true }
              },
              // previous op was condition-skipped → nil prev data → skipped
              {
                type: 'pause-game',
                condition: { path: 'paused', op: 'exists' }
              }
            ]
          }),
          testVariables,
          '/batch - conditional operations'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expect(data.results).toHaveLength(4);
        expect(data.succeeded).toBe(2);
        expect(data.failed).toBe(0);
        expect(data.skipped).toBe(2);
        expect(data.stopped).toBe(false);

        const [, resume, rePause, afterSkip] = data.results;
        expect(resume.success).toBe(true);
        expect(resume.conditionMet).toBe(true);

        expect(rePause.skipped).toBe(true);
        expect(rePause.conditionMet).toBe(false);
        expect(rePause.error).toMatch(/condition not met/i);

        expect(afterSkip.skipped).toBe(true);
        expect(afterSkip.conditionMet).toBe(false);

        // The world must end unpaused: the conditional re-pause never ran.
        const info = await makeRequest(replaceVariables(batchConfig({
          operations: [{ type: 'world-info' }]
        }), testVariables));
        // world-info nests its payload under data (matching GET /world-info's
        // response.data.data shape).
        expect(info.data.results[0].data.data.paused).toBe(false);
      }, 60000);

      test('rejects invalid conditions before executing anything', async () => {
        setVariable('clientId', getClientId());

        const firstOp = await makeRequest(replaceVariables(batchConfig({
          operations: [
            { type: 'world-info', condition: { path: 'paused', op: 'exists' } }
          ]
        }), testVariables));
        expect(firstOp.status).toBe(400);
        expect(JSON.stringify(firstOp.data)).toMatch(/no previous operation/i);

        const badOp = await makeRequest(replaceVariables(batchConfig({
          operations: [
            { type: 'world-info' },
            { type: 'world-info', condition: { path: 'paused', op: 'matches', value: 1 } }
          ]
        }), testVariables));
        expect(badOp.status).toBe(400);
        expect(JSON.stringify(badOp.data)).toMatch(/unknown op/i);
      }, 30000);

      test('rejects empty and oversized batches', async () => {
        setVariable('clientId', getClientId());

        const empty = await makeRequest(replaceVariables(batchConfig({ operations: [] }), testVariables));
        expect(empty.status).toBe(400);

        const oversized = await makeRequest(replaceVariables(batchConfig({
          operations: Array.from({ length: 26 }, () => ({ type: 'world-info' }))
        }), testVariables));
        expect(oversized.status).toBe(400);
        expect(JSON.stringify(oversized.data)).toMatch(/max 25/);
      }, 30000);
    });
  });
});
