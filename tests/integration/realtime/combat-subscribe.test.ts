/**
 * @description Combat event subscriptions over the WebSocket API.
 * @endpoints WS subscribe to "combat-events" channel
 */

import { describe, test, expect, afterAll, afterEach } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { WsTestClient } from '../../helpers/wsClient';
import { captureWsExample, saveWsExamples } from '../../helpers/captureWsExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

const baseUrl = testVariables.baseUrl.replace(/^http/, 'ws');
const wsUrl = `${baseUrl}/ws/api`;

function getApiKey(): string {
  return testVariables.apiKey;
}

describe('Combat Subscribe', () => {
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
      const outputPath = path.join(__dirname, '../../../docs/examples/combat-subscribe-examples.json');
      saveWsExamples(capturedExamples, outputPath);
      console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
    }
  });

  forEachVersion((version, getClientId) => {

    describe(`Combat event subscription (v${version})`, () => {
      test('subscribe to combat-events returns subscribed', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        const connected = await client.connect(wsUrl, getApiKey(), clientId);
        expect(connected).toBeDefined();
        expect(connected.type).toBe('connected');

        const request = { channel: 'combat-events' };
        const response = await client.sendAndWait({ type: 'subscribe', ...request });

        capturedExamples.push(
          captureWsExample('subscribe-combat-events', 'Subscribe to combat events', request, response, wsUrl)
        );

        // combat-events is a supported channel on every relay (client_api.go),
        // so anything but "subscribed" is a failure.
        expect(response.type).toBe('subscribed');
        expect(response.channel).toBe('combat-events');
      }, 15000);

      test('unsubscribe from combat-events returns unsubscribed', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        const connected = await client.connect(wsUrl, getApiKey(), clientId);
        expect(connected).toBeDefined();

        const subResponse = await client.sendAndWait({ type: 'subscribe', channel: 'combat-events' });
        expect(subResponse.type).toBe('subscribed');

        const unsubResponse = await client.sendAndWait({ type: 'unsubscribe', channel: 'combat-events' });

        capturedExamples.push(
          captureWsExample('unsubscribe-combat-events', 'Unsubscribe from combat events', { channel: 'combat-events' }, unsubResponse, wsUrl)
        );

        expect(unsubResponse.type).toBe('unsubscribed');
        expect(unsubResponse.channel).toBe('combat-events');
      }, 15000);

      test('POST /start-encounter delivers a combat-event to the subscriber', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, getApiKey(), clientId);

        // Here the subscription must succeed.
        const subResponse = await client.sendAndWait({ type: 'subscribe', channel: 'combat-events' });
        expect(subResponse.type).toBe('subscribed');
        expect(subResponse.channel).toBe('combat-events');

        // Listen before the trigger: the event can arrive at once.
        const combatEventPromise = new Promise<any>((resolve, reject) => {
          const timeout = setTimeout(
            () => reject(new Error('Timed out waiting for combat-event after POST /start-encounter')),
            10000
          );
          client.on('message', (data: any) => {
            if (data.type === 'combat-event') {
              clearTimeout(timeout);
              resolve(data);
            }
          });
        });

        setVariable('clientId', clientId);
        const startResponse = await makeRequest(replaceVariables({
          url: {
            raw: '{{baseUrl}}/start-encounter',
            host: ['{{baseUrl}}'],
            path: ['start-encounter'],
            query: [{ key: 'clientId', value: '{{clientId}}' }],
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}' }],
          body: { mode: 'raw', raw: JSON.stringify({ startWithSelected: false }) },
        }, testVariables));

        expect(startResponse.status).toBe(200);

        const combatEvent = await combatEventPromise;
        expect(combatEvent).toBeDefined();
        expect(combatEvent.type).toBe('combat-event');

        console.log(`  Received combat event: ${combatEvent.eventType || combatEvent.hookName || 'unknown'}`);
        capturedExamples.push(
          captureWsExample('combat-event', 'Combat event received', {}, combatEvent, wsUrl)
        );

        await makeRequest(replaceVariables({
          url: {
            raw: '{{baseUrl}}/end-encounter',
            host: ['{{baseUrl}}'],
            path: ['end-encounter'],
            query: [{ key: 'clientId', value: '{{clientId}}' }],
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}' }],
          body: { mode: 'raw', raw: '{}' },
        }, testVariables)).catch(() => {});
      }, 20000);
    });

  });
});
