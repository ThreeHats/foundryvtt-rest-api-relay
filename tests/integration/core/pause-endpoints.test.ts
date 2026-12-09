/**
 * @description Game Pause / Resume Endpoint Tests
 * @endpoints POST /pause, POST /resume
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

describe('Game Pause / Resume', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/pause-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {

    describe(`POST /pause (v${version})`, () => {
      test('pauses the game and reports paused true', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/pause',
            host: ['{{baseUrl}}'],
            path: ['pause'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: apiHeaders
        };

        const captured = await captureExample(requestConfig, testVariables, '/pause');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('paused', true);
      }, 30000);
    });

    describe(`POST /resume (v${version})`, () => {
      test('resumes the game and reports paused false', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/resume',
            host: ['{{baseUrl}}'],
            path: ['resume'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: apiHeaders
        };

        const captured = await captureExample(requestConfig, testVariables, '/resume');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('paused', false);
      }, 30000);
    });
  });
});
