/**
 * @description The client-facing WebSocket API at /ws/api.
 *
 * It covers authentication, request/response, event subscriptions and errors.
 */

import { describe, test, expect, afterAll, afterEach } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import axios from 'axios';
import { WsTestClient } from '../../helpers/wsClient';
import { testVariables } from '../../helpers/testVariables';
import { captureWsExample, saveWsExamples } from '../../helpers/captureWsExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

const capturedExamples: any[] = [];
const baseUrl = testVariables.baseUrl.replace(/^http/, 'ws');
const wsUrl = `${baseUrl}/ws/api`;

describe('WebSocket API (/ws/api)', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/ws-core-examples.json');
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

    describe(`Authentication (v${version})`, () => {
      // The server closes immediately, but through a TLS proxy (e.g. Fly.io
      // staging) the close takes ~5s to reach the client. Locally it is
      // near-instant either way. The test timeout is above the 10s connection
      // timeout of the client, and each refusal must carry close code 4002:
      // a relay that accepts the socket and never answers must fail the test.
      const REFUSED = /code: 4002/;

      test('refuses a connection with no token', async () => {
        const client = createClient();
        await expect(
          client.connect(`${baseUrl}/ws/api`, '', getClientId())
        ).rejects.toThrow(REFUSED);
      }, 15000);

      test('refuses a connection with an invalid token', async () => {
        const client = createClient();
        await expect(
          client.connect(`${baseUrl}/ws/api`, 'invalid-key-12345', getClientId())
        ).rejects.toThrow(REFUSED);
      }, 15000);

      test('no clientId auto-resolves to the single client, or is refused', async () => {
        // The server auto-resolves a blank clientId only when exactly one
        // Foundry client is connected; 0 or 2+ is ambiguous and refused.
        // Count the connected clients first, then assert the matching branch.
        const listResp = await axios.get(`${testVariables.baseUrl}/clients`, {
          headers: { 'x-api-key': testVariables.apiKey },
          validateStatus: () => true,
        });
        expect(listResp.status).toBe(200);
        // Online clients only: GET /clients also lists the known clients that
        // are offline, and the relay does not count those.
        const connectedCount = (listResp.data?.clients ?? []).filter((c: any) => c.isOnline).length;

        const client = createClient();
        if (connectedCount === 1) {
          const result = await client.connect(`${baseUrl}/ws/api`, testVariables.apiKey, '');
          expect(result.type).toBe('connected');
        } else {
          await expect(
            client.connect(`${baseUrl}/ws/api`, testVariables.apiKey, '')
          ).rejects.toThrow(REFUSED);
        }
      }, 15000);

      test('valid credentials return the supported types and event channels', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        const connected = await client.connect(wsUrl, testVariables.apiKey, clientId);

        expect(connected).toBeDefined();
        expect(connected.type).toBe('connected');
        expect(connected.clientId).toBe(clientId);
        expect(connected.supportedTypes).toBeDefined();
        expect(Array.isArray(connected.supportedTypes)).toBe(true);
        expect(connected.eventChannels).toContain('chat-events');
        expect(connected.eventChannels).toContain('roll-events');
      }, 3000);
    });

    describe(`Request/Response (v${version})`, () => {
      test('an unknown message type returns an error', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const response = await client.sendAndWait({
          type: 'nonexistent-type',
          requestId: 'test-unknown',
        });

        expect(response.type).toBe('error');
        expect(response.error).toContain('Unknown message type');
      }, 3000);

      test('a message with no requestId returns an error', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const errorPromise = new Promise<any>((resolve) => {
          client.on('message', (data: any) => {
            if (data.type === 'error' && data.error?.includes('requestId')) {
              resolve(data);
            }
          });
        });

        client.send({ type: 'search' });
        const error = await errorPromise;
        expect(error.type).toBe('error');
      }, 3000);

      test('invalid JSON returns an "Invalid JSON" error', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const errorPromise = new Promise<any>((resolve) => {
          client.on('message', (data: any) => {
            if (data.type === 'error' && data.error?.includes('Invalid JSON')) {
              resolve(data);
            }
          });
        });

        // The helper sends JSON only, thus use the raw socket.
        (client as any).ws.send('not valid json{{{');
        const error = await errorPromise;
        expect(error.error).toBe('Invalid JSON');
      }, 3000);

      test('search returns a search-result for this client', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const request = { query: 'test' };
        const response = await client.sendAndWait({ type: 'search', ...request });

        expect(response.type).toBe('search-result');
        expect(response.requestId).toBeDefined();
        expect(response.clientId).toBe(clientId);

        capturedExamples.push(
          captureWsExample('search', 'Search for entities', request, response, wsUrl)
        );
      }, 30000);

      test('start-encounter adds the tokens in tokens to the encounter', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');
        const tokenUuid = getGlobalVariable(version, 'selectedTokenUuid');
        requirePrecondition(tokenUuid, 'the token that utility-endpoints selects');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const response = await client.sendAndWait({
          type: 'start-encounter',
          tokens: [tokenUuid],
          startWithSelected: false,
        });

        expect(response.type).toBe('start-encounter-result');
        const encounter = response.encounter;
        expect(encounter.combatants.map((c: any) => c.tokenUuid)).toContain(tokenUuid);

        const ended = await client.sendAndWait({ type: 'end-encounter', encounterId: encounter.id });
        expect(ended.type).toBe('end-encounter-result');
      }, 30000);

      test('ping returns pong', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const response = await client.sendAndWait({ type: 'ping' });
        expect(response.type).toBe('pong');
      }, 3000);
    });

    describe(`Event Subscriptions (v${version})`, () => {
      test('subscribe to chat-events returns subscribed', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const response = await client.subscribe('chat-events');
        expect(response.type).toBe('subscribed');
        expect(response.channel).toBe('chat-events');
      }, 3000);

      test('subscribe to roll-events returns subscribed', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const response = await client.subscribe('roll-events');
        expect(response.type).toBe('subscribed');
        expect(response.channel).toBe('roll-events');
      }, 3000);

      test('subscribe to an unknown channel returns an "Invalid channel" error', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const response = await client.sendAndWait({
          type: 'subscribe',
          channel: 'invalid-channel',
        });

        expect(response.type).toBe('error');
        expect(response.error).toContain('Invalid channel');
      }, 3000);

      test('unsubscribe from chat-events returns unsubscribed', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        await client.subscribe('chat-events');
        const response = await client.unsubscribe('chat-events');
        expect(response.type).toBe('unsubscribed');
        expect(response.channel).toBe('chat-events');
      }, 3000);

      test('subscribe with filters returns subscribed', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);

        const response = await client.subscribe('chat-events', {
          speaker: 'GM',
          whisperOnly: false,
        });

        expect(response.type).toBe('subscribed');
        expect(response.channel).toBe('chat-events');
      }, 3000);

      test('a posted chat message arrives as a chat-event', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);
        await client.subscribe('chat-events');

        // Listen before the message goes out: the event can arrive at once.
        const eventPromise = new Promise<any>((resolve, reject) => {
          const timeout = setTimeout(
            () => reject(new Error('Timed out waiting for chat-event')),
            10000
          );
          client.onEvent('chat-event', (data) => {
            clearTimeout(timeout);
            resolve(data);
          });
        });

        const chatResp = await axios.post(
          `${testVariables.baseUrl}/chat?clientId=${clientId}`,
          { content: 'WS chat-event test' },
          { headers: { 'x-api-key': testVariables.apiKey }, validateStatus: () => true }
        );
        expect(chatResp.status).toBe(200);

        const event = await eventPromise;
        expect(event.type).toBe('chat-event');
        expect(event.data).toBeDefined();

        capturedExamples.push(
          captureWsExample('chat-event', 'Received chat-event via WS subscription', {}, event, wsUrl)
        );

        const msgId = chatResp.data?.data?.id;
        if (msgId) {
          await axios.delete(`${testVariables.baseUrl}/chat/${msgId}?clientId=${clientId}`, {
            headers: { 'x-api-key': testVariables.apiKey },
            validateStatus: () => true,
          }).catch(() => {});
        }
      }, 15000);

      test('a roll arrives as a roll-event', async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');

        const client = createClient();
        await client.connect(wsUrl, testVariables.apiKey, clientId);
        await client.subscribe('roll-events');

        // Listen before the roll goes out: the event can arrive at once.
        const eventPromise = new Promise<any>((resolve, reject) => {
          const timeout = setTimeout(
            () => reject(new Error('Timed out waiting for roll-event')),
            10000
          );
          client.onEvent('roll-event', (data) => {
            clearTimeout(timeout);
            resolve(data);
          });
        });

        const rollResp = await axios.post(
          `${testVariables.baseUrl}/roll?clientId=${clientId}`,
          { formula: '1d6', flavor: 'WS roll-event test', createChatMessage: true },
          { headers: { 'x-api-key': testVariables.apiKey }, validateStatus: () => true }
        );
        expect(rollResp.status).toBe(200);

        const event = await eventPromise;
        expect(event.type).toBe('roll-event');
        expect(event.data).toBeDefined();

        capturedExamples.push(
          captureWsExample('roll-event', 'Received roll-event via WS subscription', {}, event, wsUrl)
        );
      }, 15000);
    });
  });
});
