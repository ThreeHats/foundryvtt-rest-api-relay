/**
 * @description Generalized player prompts (choice / free-text)
 * @endpoints POST /players/prompt, GET /players/prompt/{promptId}
 *
 * The headless session has no player clients to click the prompt buttons, so
 * these tests cover prompt creation, the chat card, the status endpoint's
 * unified card schema, and validation (the answer flow is covered by module
 * unit tests).
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { expectUnifiedCardStatus } from '../../helpers/cardStatus';
import * as path from 'path';

const capturedExamples: any[] = [];
const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

function createConfig(body: any): ApiRequestConfig {
  return {
    url: { raw: '{{baseUrl}}/players/prompt', host: ['{{baseUrl}}'], path: ['players', 'prompt'], query: [{ key: 'clientId', value: '{{clientId}}' }] },
    method: 'POST', header: apiHeaders, body: { mode: 'raw', raw: JSON.stringify(body) },
  };
}
function statusConfig(promptId: string): ApiRequestConfig {
  return {
    url: { raw: `{{baseUrl}}/players/prompt/${promptId}`, host: ['{{baseUrl}}'], path: ['players', 'prompt', promptId], query: [{ key: 'clientId', value: '{{clientId}}' }] },
    method: 'GET', header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
  };
}
async function create(body: any) { return makeRequest(replaceVariables(createConfig(body), testVariables)); }

describe('Player Prompts', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      saveExamples(capturedExamples, path.join(__dirname, '../../../docs/examples/player-prompt-examples.json'));
    }
  });

  forEachVersion((version, getClientId) => {
    let promptId: string;
    let messageId: string;

    describe(`POST /players/prompt (v${version})`, () => {
      test('creates an options prompt (public by default)', async () => {
        setVariable('clientId', getClientId());
        const captured = await captureExample(
          createConfig({ users: [testVariables.username], question: 'Which tunnel?', options: ['Left', 'Right'] }),
          testVariables, '/players/prompt - create');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        expect(captured.response.data.id).toMatch(/^prompt_/);
        expect(captured.response.data.users).toHaveLength(1);
        expect(captured.response.data.visibility).toBe('public');
        expect(captured.response.data.timeoutSeconds).toBe(300);
        promptId = captured.response.data.id;
        messageId = captured.response.data.messageId;
      }, 30000);

      test('the prompt chat card contains the option buttons', async () => {
        expect(messageId).toBeTruthy();
        const chat = await makeRequest(replaceVariables({
          url: { raw: '{{baseUrl}}/chat', host: ['{{baseUrl}}'], path: ['chat'], query: [{ key: 'clientId', value: '{{clientId}}' }, { key: 'limit', value: '20' }] },
          method: 'GET', header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
        } as ApiRequestConfig, testVariables));
        const message = chat.data.data.messages.find((m: any) => m.id === messageId);
        expect(message).toBeDefined();
        expect(message.content).toContain('rest-api-player-prompt-button');
        expect(message.content).toContain('Which tunnel?');
      }, 30000);

      test('status returns the unified card schema, pending before anyone answers', async () => {
        const captured = await captureExample(statusConfig(promptId), testVariables, '/players/prompt/{promptId} - status');
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expectUnifiedCardStatus(data);
        expect(data).toMatchObject({ id: promptId, kind: 'prompt', status: 'pending', visibility: 'public', messageId, requested: 1, responded: 0 });
        expect(data.detail).toMatchObject({ question: 'Which tunnel?', options: ['Left', 'Right'] });
        expect(data.expiresAt).toBe(data.createdAt + 300 * 1000);
        expect(data.responses[0]).toMatchObject({ responded: false, respondedBy: null, respondedAt: null, value: null });
      }, 30000);

      test('gm-only visibility is echoed back', async () => {
        const res = await create({ users: [testVariables.username], question: 'Secret?', visibility: 'gm-only' });
        expect(res.status).toBe(200);
        expect(res.data.visibility).toBe('gm-only');
      }, 30000);

      test('free-text prompt (no options) omits options', async () => {
        const res = await create({ users: [testVariables.username], question: 'Name your price?' });
        expect(res.status).toBe(200);
        expect(res.data.options).toBeNull();
      }, 30000);

      test('400 for too many options, no users, a bad visibility or an unknown id', async () => {
        const tooMany = await create({ users: [testVariables.username], question: 'q', options: ['a', 'b', 'c', 'd', 'e', 'f', 'g'] });
        expect(tooMany.status).toBe(400);
        expect(JSON.stringify(tooMany.data)).toMatch(/at most 6/);

        const noUsers = await create({ users: [], question: 'q' });
        expect(noUsers.status).toBe(400);

        const badVis = await create({ users: [testVariables.username], question: 'q', visibility: 'secret' });
        expect(badVis.status).toBe(400);
        expect(JSON.stringify(badVis.data)).toMatch(/Invalid visibility/);

        const unknown = await makeRequest(replaceVariables(statusConfig('prompt_missing'), testVariables));
        expect(unknown.status).toBe(400);
        expect(JSON.stringify(unknown.data)).toMatch(/Prompt not found/);
      }, 30000);
    });
  });
});
