/**
 * @description Foundry hook events over the WebSocket API.
 * @endpoints GET /hooks/subscribe, WS subscribe to "hooks" channel
 */

import { describe, test, expect, afterAll, afterEach } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { forEachVersion } from '../../helpers/multiVersion';
import { WsTestClient } from '../../helpers/wsClient';
import { captureWsExample, saveWsExamples } from '../../helpers/captureWsExample';
import * as path from 'path';

const capturedExamples: any[] = [];

const baseUrl = testVariables.baseUrl.replace(/^http/, 'ws');
const wsUrl = `${baseUrl}/ws/api`;

function getApiKey(): string {
  return testVariables.apiKey;
}

describe('Hooks Subscribe', () => {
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

  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/hooks-examples.json');
      saveWsExamples(capturedExamples, outputPath);
      console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
    }
  });

  forEachVersion((version, getClientId) => {
    let createdActorUuid: string | null = null;

    describe(`Hooks subscription (v${version})`, () => {
      afterEach(async () => {
        if (createdActorUuid) {
          const uuid = createdActorUuid;
          createdActorUuid = null;
          const clientId = getClientId();
          if (clientId) {
            setVariable('clientId', clientId);
            await makeRequest(replaceVariables({
              url: {
                raw: `{{baseUrl}}/delete?clientId={{clientId}}&uuid=${encodeURIComponent(uuid)}`,
                host: ['{{baseUrl}}'],
                path: ['delete'],
              },
              method: 'DELETE',
              header: [{ key: 'x-api-key', value: '{{apiKey}}' }],
            }, testVariables)).catch(() => {});
          }
        }
      });

      test('subscribe to hooks returns subscribed', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        const connected = await client.connect(wsUrl, getApiKey(), clientId);
        expect(connected).toBeDefined();
        expect(connected.type).toBe('connected');

        const request = { type: 'subscribe', channel: 'hooks' };
        const response = await client.sendAndWait(request);

        capturedExamples.push(
          captureWsExample('subscribe-hooks', 'Subscribe to hooks channel', { channel: 'hooks' }, response, wsUrl)
        );

        // hooks is a supported channel on every relay (client_api.go), so
        // anything but "subscribed" is a failure.
        expect(response.type).toBe('subscribed');
        expect(response.channel).toBe('hooks');
      }, 15000);

      test('POST /create delivers a createActor hook-event to the subscriber', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        const connected = await client.connect(wsUrl, getApiKey(), clientId);
        expect(connected).toBeDefined();

        // Here the subscription must succeed.
        const subResponse = await client.sendAndWait({ type: 'subscribe', channel: 'hooks' });
        expect(subResponse.type).toBe('subscribed');
        expect(subResponse.channel).toBe('hooks');

        // The relay sends event-subscription-update to the Foundry module
        // asynchronously. This pause lets Foundry register its hook listeners
        // before the trigger below.
        await new Promise(r => setTimeout(r, 300));

        // Listen before the trigger: the event can arrive at once.
        const hookEventPromise = new Promise<any>((resolve, reject) => {
          const timeout = setTimeout(
            () => reject(new Error('Timed out waiting for hook-event after POST /create')),
            10000
          );
          client.on('message', (data: any) => {
            if (data.type === 'hook-event') {
              clearTimeout(timeout);
              resolve(data);
            }
          });
        });

        // createActor is in FORWARDED_HOOKS, thus this create fires a hook event.
        // (createChatMessage is not in FORWARDED_HOOKS.)
        setVariable('clientId', clientId);
        const createResponse = await makeRequest(replaceVariables({
          url: {
            raw: '{{baseUrl}}/create',
            host: ['{{baseUrl}}'],
            path: ['create'],
            query: [{ key: 'clientId', value: '{{clientId}}' }],
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}' }],
          body: { mode: 'raw', raw: JSON.stringify({ entityType: 'Actor', data: { name: 'hook-test-actor', type: 'base' } }) },
        }, testVariables));

        expect(createResponse.status).toBe(200);
        createdActorUuid = createResponse.data?.uuid ?? null;

        // The fanout sends { type: "hook-event", hook: "<name>", data: {...} }
        const hookEvent = await hookEventPromise;
        expect(hookEvent).toBeDefined();
        expect(hookEvent.type).toBe('hook-event');
        expect(hookEvent.hook).toBeDefined();

        console.log(`  Received hook event: ${hookEvent.hook}`);
        capturedExamples.push(
          captureWsExample('hook-event', 'Hook event received', {}, hookEvent, wsUrl)
        );
      }, 15000);
    });

  });
});
