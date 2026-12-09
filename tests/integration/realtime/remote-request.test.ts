/**
 * @description The relay-brokered cross-world tunnel (remote-request / remote-response).
 *
 * remote-request lets a Foundry module run a supported action on another world
 * through the relay tunnel. The source connection token must carry
 * allowedTargetClients and remoteScopes. An API-key client is always refused.
 *
 * This suite has the API-key refusal only. An end-to-end test needs two
 * Foundry modules with configured connection tokens, and no such test exists.
 */

import { describe, test, expect, afterAll, afterEach } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { testVariables } from '../../helpers/testVariables';
import { WsTestClient } from '../../helpers/wsClient';
import { captureWsExample, saveWsExamples } from '../../helpers/captureWsExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];
const baseUrl = testVariables.baseUrl.replace('http', 'ws');
const wsUrl = `${baseUrl}/ws/api`;

describe('Remote-Request Cross-World Tunnel', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/remote-request-examples.json');
      saveWsExamples(capturedExamples, outputPath);
      console.log(`\nSaved ${capturedExamples.length} WS examples to ${outputPath}`);
    }
  });

  forEachVersion((version, getClientId) => {
    const clients: WsTestClient[] = [];

    function createClient(): WsTestClient {
      const client = new WsTestClient();
      clients.push(client);
      return client;
    }

    afterEach(() => {
      for (const client of clients) {
        client.close();
      }
      clients.length = 0;
    });

    describe(`remote-request validation (v${version})`, () => {
      test('remote-request is not a valid message type on the API-key socket', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const response = await client.sendAndWait({
          type: 'remote-request',
          requestId: 'test-rejection-1',
          targetClientId: 'fvtt_target',
          action: 'entity',
          payload: {},
        }, 10000);

        // remote-request is not in PendingRequestTypes, so the API-key WS
        // surface refuses it before it can reach the tunnel handler.
        expect(response.type).toBe('error');
        expect(String(response.error)).toMatch(/unknown message type/i);
        expect(String(response.error)).toContain('remote-request');

        capturedExamples.push(
          captureWsExample(
            'remote-request',
            'Remote action tunnel — refused on the API-key WS surface (unknown message type)',
            {
              targetClientId: 'fvtt_target',
              action: 'entity',
              payload: { entityType: 'Actor', id: 'Actor.abc123' },
              autoStartIfOffline: false,
            },
            response,
            wsUrl
          )
        );
      }, 15000);
    });
  });
});
