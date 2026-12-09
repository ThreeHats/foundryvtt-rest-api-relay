/**
 * @description Chat Export Endpoint Tests
 * @endpoints GET /chat/export
 *
 * Self-contained: chat-endpoints.test.ts flushes the log, so this suite
 * sends its own marker messages before exporting.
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
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

const MARKER_PUBLIC = 'Export marker: public message';
const MARKER_SECOND = 'Export marker: second message';

function exportConfig(query: Array<{ key: string; value: string }>): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/chat/export',
      host: ['{{baseUrl}}'],
      path: ['chat', 'export'],
      query: [{ key: 'clientId', value: '{{clientId}}' }, ...query]
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
  };
}

async function sendMessage(content: string): Promise<void> {
  const config: ApiRequestConfig = {
    url: {
      raw: '{{baseUrl}}/chat',
      host: ['{{baseUrl}}'],
      path: ['chat'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'POST',
    header: apiHeaders,
    body: { mode: 'raw', raw: JSON.stringify({ content }) }
  };
  const response = await makeRequest(replaceVariables(config, testVariables));
  expect(response.status).toBe(200);
}

describe('Chat Export', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/chat-export-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`GET /chat/export (v${version})`, () => {
      test('setup - send marker messages', async () => {
        setVariable('clientId', getClientId());
        await sendMessage(MARKER_PUBLIC);
        await sendMessage(MARKER_SECOND);
      }, 30000);

      test('exports the log as json by default', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          exportConfig([]), testVariables, '/chat/export - json'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.data.format).toBe('json');
        expect(captured.response.data.data.count).toBeGreaterThanOrEqual(2);
        const messages = captured.response.data.data.messages;
        expect(Array.isArray(messages)).toBe(true);
        const contents = messages.map((m: any) => m.content);
        expect(contents).toContain(MARKER_PUBLIC);
        expect(contents).toContain(MARKER_SECOND);

        // Chronological order
        const timestamps = messages.map((m: any) => m.timestamp);
        expect([...timestamps].sort((a, b) => a - b)).toEqual(timestamps);
      }, 30000);

      test('exports the log as plain text', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          exportConfig([{ key: 'format', value: 'text' }]),
          testVariables,
          '/chat/export - text'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.data.format).toBe('text');
        expect(typeof captured.response.data.data.content).toBe('string');
        expect(captured.response.data.data.content).toContain(MARKER_PUBLIC);
        expect(captured.response.data.data.messages).toBeUndefined();
      }, 30000);

      test('applies the from/to date range', async () => {
        setVariable('clientId', getClientId());

        // A range far in the future matches nothing
        const future = Date.now() + 24 * 60 * 60 * 1000;
        const response = await makeRequest(replaceVariables(
          exportConfig([{ key: 'from', value: String(future) }]), testVariables
        ));
        expect(response.status).toBe(200);
        expect(response.data.data.count).toBe(0);

        // A range covering now matches the markers
        const past = Date.now() - 24 * 60 * 60 * 1000;
        const covered = await makeRequest(replaceVariables(
          exportConfig([
            { key: 'from', value: String(past) },
            { key: 'to', value: String(future) }
          ]),
          testVariables
        ));
        expect(covered.status).toBe(200);
        expect(covered.data.data.count).toBeGreaterThanOrEqual(2);
      }, 30000);

      test('400 for an invalid format', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          exportConfig([{ key: 'format', value: 'csv' }]), testVariables
        ));
        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Invalid format/);
      }, 30000);

      test('400 for an invalid date', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          exportConfig([{ key: 'from', value: 'not-a-date' }]), testVariables
        ));
        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Invalid 'from' date/);
      }, 30000);
    });
  });
});
