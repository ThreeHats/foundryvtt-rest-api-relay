/**
 * @description Interactive Player Roll Request Endpoint Tests
 * @endpoints POST /rolls/request, GET /rolls/request/{rollRequestId}
 *
 * The headless test session has no human players to click the roll buttons,
 * so these tests cover request creation, the chat message, and the status
 * endpoint's unified card schema (the click flow is covered by module unit
 * tests).
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { expectUnifiedCardStatus } from '../../helpers/cardStatus';
import { getEntityUuid } from '../../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

function createConfig(body: any): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/rolls/request',
      host: ['{{baseUrl}}'],
      path: ['rolls', 'request'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'POST',
    header: apiHeaders,
    body: { mode: 'raw', raw: JSON.stringify(body) }
  };
}

function statusConfig(rollRequestId: string): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/rolls/request/${rollRequestId}`,
      host: ['{{baseUrl}}'],
      path: ['rolls', 'request', rollRequestId],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
  };
}

describe('Player Roll Requests', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/roll-request-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    let rollRequestId: string | undefined;
    let requestMessageId: string | undefined;
    let requestActorUuid: string | undefined;

    describe(`POST /rolls/request (v${version})`, () => {
      test('creates a roll request with clickable buttons', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const captured = await captureExample(
          createConfig({
            characters: [actorUuid],
            formula: '1d20',
            label: 'Integration Perception Check'
          }),
          testVariables,
          '/rolls/request - create'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.id).toMatch(/^rollreq_/);
        expect(captured.response.data.messageId).toBeTruthy();
        expect(captured.response.data.characters).toHaveLength(1);
        expect(captured.response.data.characters[0]).toHaveProperty('uuid', actorUuid);
        expect(captured.response.data.failed).toEqual([]);
        expect(captured.response.data.visibility).toBe('public');
        expect(captured.response.data.timeoutSeconds).toBe(300);

        rollRequestId = captured.response.data.id;
        requestMessageId = captured.response.data.messageId;
        requestActorUuid = actorUuid;
      }, 30000);

      test('the request chat message contains the roll buttons', async () => {
        expect(requestMessageId).toBeTruthy();
        setVariable('clientId', getClientId());

        const chatConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/chat',
            host: ['{{baseUrl}}'],
            path: ['chat'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'limit', value: '20' }
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };
        const response = await makeRequest(replaceVariables(chatConfig, testVariables));
        expect(response.status).toBe(200);

        const message = response.data.data.messages.find((m: any) => m.id === requestMessageId);
        expect(message).toBeDefined();
        expect(message.content).toContain('rest-api-roll-request-button');
        expect(message.content).toContain(`data-request-id="${rollRequestId}"`);
        // formula/visibility are deliberately absent from the markup: the
        // module reads them from the message flag, which a player cannot forge.
        expect(message.content).not.toContain('data-formula');
        expect(message.content).not.toContain('data-visibility');
      }, 30000);

      test('gm-only visibility is echoed back', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const response = await makeRequest(replaceVariables(
          createConfig({
            characters: [actorUuid],
            formula: '1d20',
            label: 'Secret Check',
            visibility: 'gm-only'
          }),
          testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.visibility).toBe('gm-only');
      }, 30000);

      test('unresolvable characters are reported in failed', async () => {
        setVariable('clientId', getClientId());
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');

        const response = await makeRequest(replaceVariables(
          createConfig({
            characters: [actorUuid, 'no-such-character-xyz'],
            formula: '1d20'
          }),
          testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.characters).toHaveLength(1);
        expect(response.data.failed).toHaveLength(1);
        expect(response.data.failed[0].identifier).toBe('no-such-character-xyz');
      }, 30000);

      test('400 when no characters resolve or visibility is invalid', async () => {
        setVariable('clientId', getClientId());

        const noneResolved = await makeRequest(replaceVariables(
          createConfig({ characters: ['no-such-character-xyz'], formula: '1d20' }),
          testVariables
        ));
        expect(noneResolved.status).toBe(400);
        expect(noneResolved.data.error).toMatch(/No characters resolved/);

        const badVisibility = await makeRequest(replaceVariables(
          createConfig({ characters: ['whoever'], formula: '1d20', visibility: 'secret' }),
          testVariables
        ));
        expect(badVisibility.status).toBe(400);
        expect(badVisibility.data.error).toMatch(/Invalid visibility/);
      }, 30000);
    });

    describe(`GET /rolls/request/{rollRequestId} (v${version})`, () => {
      test('returns the unified card schema, pending before anyone rolls', async () => {
        expect(rollRequestId).toBeTruthy();
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          statusConfig(rollRequestId!),
          testVariables,
          '/rolls/request/{rollRequestId} - status'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data;
        expectUnifiedCardStatus(data);
        expect(data).toMatchObject({
          id: rollRequestId,
          kind: 'roll-request',
          status: 'pending',
          visibility: 'public',
          messageId: requestMessageId,
          requested: 1,
          responded: 0
        });
        expect(data.detail).toMatchObject({ formula: '1d20', label: 'Integration Perception Check' });
        expect(data.expiresAt).toBe(data.createdAt + 300 * 1000);
        expect(data.responses[0]).toMatchObject({
          targetId: requestActorUuid,
          responded: false,
          respondedBy: null,
          respondedAt: null,
          value: null
        });
      }, 30000);

      test('400 for an unknown roll request id', async () => {
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          statusConfig('rollreq_does_not_exist'), testVariables
        ));
        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Roll request not found/);
      }, 30000);
    });
  });
});
