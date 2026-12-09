/**
 * @description Outbound webhook registration, listing, update, delete and delivery.
 * @endpoints POST /webhooks, GET /webhooks, PATCH /webhooks/{webhookId}, DELETE /webhooks/{webhookId},
 *   POST /auth/api-keys, PATCH /auth/api-keys/:id (webhooks:manage with a user binding)
 *
 * Covers the relay-local webhook CRUD lifecycle (secret shown once, list
 * hides secrets, event/URL validation) plus a live delivery test: a local
 * HTTP server is registered as a webhook, a roll is triggered via POST /roll,
 * and the signed callback (X-Webhook-Signature = HMAC-SHA256 of the raw body)
 * is asserted with a poll tolerant of async retry timing.
 *
 * Destination URLs pass through the relay's SSRF guard (urlguard). Webhook
 * destinations have their OWN list, WEBHOOK_URL_ALLOWLIST: a Foundry
 * exception in FOUNDRY_URL_ALLOWLIST does not open webhook deliveries to the
 * same host. The docker test stack allowlists `host.docker.internal` +
 * `localhost` there, so the in-test callback server is registrable; when
 * running against a relay whose allowlist blocks every local candidate, the
 * live-delivery test logs a warning and skips rather than weakening the guard.
 * Override the candidate host with WEBHOOK_TEST_CALLBACK_HOST if needed.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { requirePrecondition, recordSkip } from '../../helpers/skips';
import { ensureSessionToken } from '../../helpers/sessionAuth';
import * as http from 'http';
import * as crypto from 'crypto';
import * as path from 'path';
import { AddressInfo } from 'net';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';

const capturedExamples: any[] = [];

function webhookConfig(method: 'GET' | 'POST' | 'PATCH' | 'DELETE', pathSuffix = '', body?: any): ApiRequestConfig {
  const header = [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }];
  if (body !== undefined) {
    header.push({ key: 'Content-Type', value: 'application/json', type: 'text' });
  }
  return {
    url: {
      raw: `{{baseUrl}}/webhooks${pathSuffix}`,
      host: ['{{baseUrl}}'],
      path: ['webhooks', ...pathSuffix.split('/').filter(Boolean)],
    },
    method,
    header,
    ...(body !== undefined ? { body: { mode: 'raw' as const, raw: JSON.stringify(body) } } : {}),
  };
}

async function callWebhooks(method: 'GET' | 'POST' | 'PATCH' | 'DELETE', pathSuffix = '', body?: any) {
  return makeRequest(replaceVariables(webhookConfig(method, pathSuffix, body), testVariables));
}

/**
 * Same call as callWebhooks, but kept for the docs. The signing secret and the
 * destination URL go through the shared sanitizer at save time, so the written
 * example carries a placeholder in place of the secret.
 *
 * `description` is the route template, which is how the docs pipeline matches
 * an example to its heading.
 */
async function captureWebhooks(
  method: 'GET' | 'POST' | 'PATCH' | 'DELETE',
  pathSuffix: string,
  body: any | undefined,
  description: string
) {
  const captured = await captureExample(
    webhookConfig(method, pathSuffix, body), testVariables, description);
  capturedExamples.push(captured);
  return captured.response;
}

interface ReceivedDelivery {
  path: string;
  body: string;
  signature: string;
  id: string;
  event: string;
  contentType: string;
}

describe('Webhook Endpoints', () => {
  const createdWebhookIds: number[] = [];

  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/webhooks-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  afterAll(async () => {
    for (const id of createdWebhookIds) {
      try {
        await callWebhooks('DELETE', `/${id}`);
      } catch {
        // best-effort cleanup
      }
    }
  });

  describe('Webhook CRUD', () => {
    let webhookId: number;
    let secret: string;

    test('POST /webhooks registers a webhook and returns the secret once', async () => {
      const response = await captureWebhooks('POST', '', {
        url: 'https://example.com/foundry-webhook-test',
        events: ['roll', 'connect'],
        label: 'integration-test',
      }, '/webhooks');

      expect(response.status).toBe(201);
      expect(response.data).toHaveProperty('webhook');
      expect(response.data).toHaveProperty('secret');
      expect(typeof response.data.secret).toBe('string');
      expect(response.data.secret.length).toBeGreaterThanOrEqual(32);

      const wh = response.data.webhook;
      expect(wh.url).toBe('https://example.com/foundry-webhook-test');
      expect(wh.events).toEqual(['roll', 'connect']);
      expect(wh.label).toBe('integration-test');
      expect(wh.enabled).toBe(true);
      expect(wh.consecutiveFailures).toBe(0);
      // The secret must never live on the webhook object itself
      expect(wh).not.toHaveProperty('secret');

      webhookId = wh.id;
      secret = response.data.secret;
      createdWebhookIds.push(webhookId);
    });

    test('GET /webhooks lists webhooks without secrets', async () => {
      const response = await captureWebhooks('GET', '', undefined, '/webhooks');

      expect(response.status).toBe(200);
      expect(Array.isArray(response.data.webhooks)).toBe(true);
      expect(response.data.total).toBeGreaterThanOrEqual(1);

      const mine = response.data.webhooks.find((w: any) => w.id === webhookId);
      expect(mine).toBeDefined();
      expect(mine.events).toEqual(['roll', 'connect']);
      expect(mine).toHaveProperty('enabled');
      expect(mine).toHaveProperty('consecutiveFailures');
      expect(mine).toHaveProperty('lastStatus');
      expect(mine).toHaveProperty('lastError');
      expect(mine).toHaveProperty('lastDeliveryAt');
      // No webhook in the list may expose its secret
      for (const w of response.data.webhooks) {
        expect(w).not.toHaveProperty('secret');
        expect(JSON.stringify(w)).not.toContain(secret ?? 'never-matches');
      }
    });

    test('POST /webhooks rejects unknown event names', async () => {
      const response = await callWebhooks('POST', '', {
        url: 'https://example.com/foundry-webhook-test',
        events: ['roll', 'not-a-real-event'],
      });
      expect(response.status).toBe(400);
      expect(response.data.error).toContain('not-a-real-event');
    });

    test('POST /webhooks rejects missing url and empty events', async () => {
      const noUrl = await callWebhooks('POST', '', { events: ['roll'] });
      expect(noUrl.status).toBe(400);

      const noEvents = await callWebhooks('POST', '', { url: 'https://example.com/hook', events: [] });
      expect(noEvents.status).toBe(400);

      const badScheme = await callWebhooks('POST', '', { url: 'ftp://example.com/hook', events: ['roll'] });
      expect(badScheme.status).toBe(400);
    });

    test('POST /webhooks rejects private/metadata-range URLs (urlguard)', async () => {
      // 169.254.169.254 is the cloud metadata range. The test stack does not
      // put it in WEBHOOK_URL_ALLOWLIST, so the guard must refuse it.
      const response = await callWebhooks('POST', '', {
        url: 'http://169.254.169.254/latest/meta-data',
        events: ['roll'],
      });
      if (response.status === 201) createdWebhookIds.push(response.data.webhook.id);
      expect(response.status).toBe(400);
      expect(String(response.data.error)).toMatch(/URL/i);
    });

    test('PATCH /webhooks/{webhookId} updates events, label and enabled state', async () => {
      const update = await captureWebhooks('PATCH', `/${webhookId}`, {
        events: ['combat-start', 'combat-end'],
        label: 'integration-test-updated',
        enabled: false,
      }, '/webhooks/:webhookId');
      expect(update.status).toBe(200);
      expect(update.data.webhook.events).toEqual(['combat-start', 'combat-end']);
      expect(update.data.webhook.label).toBe('integration-test-updated');
      expect(update.data.webhook.enabled).toBe(false);
      expect(update.data.webhook).not.toHaveProperty('secret');

      const badEvents = await callWebhooks('PATCH', `/${webhookId}`, { events: ['nope'] });
      expect(badEvents.status).toBe(400);

      // Invalid replacement URL is rejected by the SSRF guard
      const badUrl = await callWebhooks('PATCH', `/${webhookId}`, { url: 'file:///etc/passwd' });
      expect(badUrl.status).toBe(400);

      // Re-enable resets failure bookkeeping
      const reenable = await callWebhooks('PATCH', `/${webhookId}`, { enabled: true });
      expect(reenable.status).toBe(200);
      expect(reenable.data.webhook.enabled).toBe(true);
      expect(reenable.data.webhook.consecutiveFailures).toBe(0);
    });

    test('PATCH/DELETE on unknown webhook IDs return 404', async () => {
      const patch = await callWebhooks('PATCH', '/999999', { label: 'x' });
      expect(patch.status).toBe(404);
      const del = await callWebhooks('DELETE', '/999999');
      expect(del.status).toBe(404);
      const badId = await callWebhooks('DELETE', '/not-a-number');
      expect(badId.status).toBe(400);
    });

    test('DELETE /webhooks/{webhookId} removes the webhook', async () => {
      const del = await captureWebhooks('DELETE', `/${webhookId}`, undefined, '/webhooks/:webhookId');
      expect(del.status).toBe(200);
      expect(del.data.success).toBe(true);

      const list = await callWebhooks('GET');
      const stillThere = list.data.webhooks.find((w: any) => w.id === webhookId);
      expect(stillThere).toBeUndefined();

      const idx = createdWebhookIds.indexOf(webhookId);
      if (idx !== -1) createdWebhookIds.splice(idx, 1);
    });
  });

  // A webhook delivers GM-level events, thus a key that is bound to a Foundry
  // user cannot hold webhooks:manage or register a webhook.
  describe('User-bound keys', () => {
    const boundUserId = 'Xb3kP9qL2mN8vR1t';
    const createdKeyIds: string[] = [];

    function keysRequest(method: 'POST' | 'PATCH' | 'DELETE', id?: string, body?: Record<string, unknown>) {
      const segments = ['auth', 'api-keys', ...(id ? [id] : [])];
      return makeRequest({
        url: {
          raw: `${testVariables.baseUrl}/${segments.join('/')}`,
          host: [testVariables.baseUrl],
          path: segments,
        },
        method,
        header: [{ key: 'Authorization', value: `Bearer ${testVariables.sessionToken}` }],
        ...(body !== undefined ? { body: { mode: 'raw' as const, raw: JSON.stringify(body) } } : {}),
      } as ApiRequestConfig);
    }

    async function createKey(body: Record<string, unknown>) {
      const response = await keysRequest('POST', undefined, body);
      if (response.status === 201) {
        createdKeyIds.push(String(response.data.id));
      }
      return response;
    }

    beforeAll(async () => {
      await ensureSessionToken();
    });

    afterAll(async () => {
      for (const id of createdKeyIds) {
        await keysRequest('DELETE', id).catch(() => {});
      }
    });

    test('POST /auth/api-keys refuses webhooks:manage with a user binding', async () => {
      const one = await createKey({
        name: 'webhook bound one user',
        scopes: ['webhooks:manage', 'events:subscribe'],
        scopedUserId: boundUserId,
      });
      expect(one.status).toBe(400);
      expect(JSON.stringify(one.data)).toContain('webhooks:manage');

      const perClient = await createKey({
        name: 'webhook bound per client',
        scopes: ['webhooks:manage'],
        scopedUserIds: { [testVariables.clientId || 'fvtt_test']: boundUserId },
      });
      expect(perClient.status).toBe(400);
    });

    test('PATCH /auth/api-keys/:id refuses a user binding on a key with webhooks:manage', async () => {
      const created = await createKey({ name: 'webhook gm key', scopes: ['webhooks:manage', 'events:subscribe'] });
      expect(created.status).toBe(201);

      const patched = await keysRequest('PATCH', String(created.data.id), { scopedUserId: boundUserId });
      expect(patched.status).toBe(400);
      expect(JSON.stringify(patched.data)).toContain('webhooks:manage');
    });

    test('a user-bound key cannot get webhooks:manage, thus POST /webhooks is refused', async () => {
      const created = await createKey({ name: 'webhook player key', scopes: ['events:subscribe'], scopedUserId: boundUserId });
      expect(created.status).toBe(201);

      const response = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/webhooks`, host: [testVariables.baseUrl], path: ['webhooks'] },
        method: 'POST',
        header: [
          { key: 'x-api-key', value: created.data.key },
          { key: 'Content-Type', value: 'application/json' },
        ],
        body: { mode: 'raw', raw: JSON.stringify({ url: 'https://example.com/bound-key-hook', events: ['roll'] }) },
      } as ApiRequestConfig);
      expect(response.status).toBe(403);
      expect(JSON.stringify(response.data)).toContain('lacks required scope');
    });
  });

  describe('Live delivery', () => {
    let server: http.Server;
    let serverPort: number;
    const received: ReceivedDelivery[] = [];
    // A callback host that the relay accepted, set by the roll test.
    let callbackHost = '';

    beforeAll(async () => {
      server = http.createServer((req, res) => {
        let body = '';
        req.on('data', (chunk) => (body += chunk));
        req.on('end', () => {
          received.push({
            path: String(req.url),
            body,
            signature: String(req.headers['x-webhook-signature'] || ''),
            id: String(req.headers['x-webhook-id'] || ''),
            event: String(req.headers['x-webhook-event'] || ''),
            contentType: String(req.headers['content-type'] || ''),
          });
          res.writeHead(200);
          res.end('ok');
        });
      });
      await new Promise<void>((resolve) => server.listen(0, '0.0.0.0', resolve));
      serverPort = (server.address() as AddressInfo).port;
    });

    afterAll(async () => {
      // close() only stops new connections and then waits for the open ones to
      // drain; the relay delivers over keep-alive, so those sockets sit idle and
      // the callback never fires: the hook hit its 120s timeout and failed the
      // whole suite. Drop the live connections first.
      server.closeAllConnections?.();
      await new Promise<void>((resolve) => server.close(() => resolve()));
    });

    forEachVersion((version, getClientId) => {
      test(`webhook receives a signed roll event (v${version})`, async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');
        setVariable('clientId', clientId);

        // Register one webhook per reachable callback candidate. Which host
        // can route from the relay back to this test process depends on the
        // environment: host.docker.internal for the docker test stack (in
        // WEBHOOK_URL_ALLOWLIST and extra_hosts there), localhost/127.0.0.1
        // for a host-run relay with a permissive allowlist.
        const candidateHosts = [
          process.env.WEBHOOK_TEST_CALLBACK_HOST,
          'host.docker.internal',
          'localhost',
          '127.0.0.1',
        ].filter((h, i, arr): h is string => !!h && arr.indexOf(h) === i);

        const secretsById = new Map<number, string>();
        for (const host of candidateHosts) {
          const response = await callWebhooks('POST', '', {
            url: `http://${host}:${serverPort}/foundry-hook`,
            events: ['roll'],
            label: `live-delivery-${host}`,
          });
          if (response.status === 201) {
            secretsById.set(response.data.webhook.id, response.data.secret);
            createdWebhookIds.push(response.data.webhook.id);
            callbackHost ||= host;
          } else {
            console.log(`  Candidate ${host} rejected at registration (${response.status}): ${response.data?.error}`);
          }
        }

        if (secretsById.size === 0) {
          recordSkip('webhooks', 'live delivery',
            'every local callback URL was rejected by the SSRF guard — set WEBHOOK_URL_ALLOWLIST ' +
            'on the relay (or WEBHOOK_TEST_CALLBACK_HOST for the test) to enable this check');
          return;
        }

        // Give the relay a moment to tell the Foundry module to enable its
        // roll-events hook (event-subscription-update goes out on registration).
        await new Promise((r) => setTimeout(r, 1500));

        const rollConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/roll',
            host: ['{{baseUrl}}'],
            path: ['roll'],
            query: [{ key: 'clientId', value: '{{clientId}}' }],
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' },
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({ formula: '1d20', flavor: 'Webhook delivery test', createChatMessage: true }),
          },
        };
        const rollResponse = await makeRequest(replaceVariables(rollConfig, testVariables));
        expect(rollResponse.status).toBe(200);

        // `received` is shared by every version's run, and webhooks registered
        // by earlier versions stay live and subscribe to `roll` without a client
        // filter, so one roll here fans out to every version's webhook, and all
        // of those deliveries carry THIS clientId. Only the ones signed with
        // this version's secrets are ours, and which arrives first is a race.
        // Match on both, or the assertion depends on delivery order.
        const signedHere = (d: ReceivedDelivery) =>
          [...secretsById.values()].some(
            (secret) =>
              d.signature === 'sha256=' + crypto.createHmac('sha256', secret).update(d.id).update('.').update(d.body).digest('hex')
          );
        const mine = () => received.filter((d) => {
          try {
            return JSON.parse(d.body)?.clientId === clientId && signedHere(d);
          } catch { return false; }
        });

        // A second roll always goes out, rather than only when the first looks
        // slow. The dice are seeded (helpers/seedDice.ts), so a draw count that
        // depends on timing would shift every later roll in this world and make
        // the captured examples differ between runs. Two rolls also keeps the
        // original safety net for the module's hook enablement racing the first.
        await new Promise((r) => setTimeout(r, 1500));
        await makeRequest(replaceVariables(rollConfig, testVariables));

        // Poll for the delivery, tolerant of async dispatch + retry timing.
        const deadline = Date.now() + 20000;
        while (mine().length === 0 && Date.now() < deadline) {
          await new Promise((r) => setTimeout(r, 500));
        }

        expect(mine().length).toBeGreaterThan(0);
        const delivery = mine()[0];

        expect(delivery.event).toBe('roll');
        expect(delivery.contentType).toContain('application/json');

        // Selection already required a valid signature under one of the secrets
        // returned at creation; assert the shape so a malformed header can't
        // slip through as "no matching delivery".
        expect(delivery.signature).toMatch(/^sha256=[0-9a-f]{64}$/);

        const payload = JSON.parse(delivery.body);
        expect(payload.event).toBe('roll');
        expect(payload.clientId).toBe(clientId);
        expect(typeof payload.timestamp).toBe('string');
        expect(payload.data).toBeDefined();
        // The roll fields sit directly under payload.data.
        const roll = payload.data;
        expect(roll).toBeDefined();
        expect(roll).toHaveProperty('rollTotal');
        expect(roll).toHaveProperty('formula');

        console.log(`  Webhook delivered: [${roll?.user?.name}] ${roll?.formula} = ${roll?.rollTotal}`);
      }, 60000);

      test(`webhook does not fire for unsubscribed events (v${version})`, async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');
        if (!callbackHost) {
          recordSkip('webhooks', `unsubscribed events (v${version})`,
            'no callback URL passed the SSRF guard — set WEBHOOK_URL_ALLOWLIST ' +
            'on the relay (or WEBHOOK_TEST_CALLBACK_HOST for the test) to enable this check');
          return;
        }
        setVariable('clientId', clientId);

        // The roll webhooks must not get a chat message. A second webhook that
        // subscribes to chat shows when the relay has handled the message, so
        // the test does not wait a fixed time for an absence.
        const chatHook = await callWebhooks('POST', '', {
          url: `http://${callbackHost}:${serverPort}/chat-hook`,
          events: ['chat'],
          label: `chat-sentinel-v${version}`,
        });
        expect(chatHook.status).toBe(201);
        createdWebhookIds.push(chatHook.data.webhook.id);

        const before = received.length;
        const chatConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/chat',
            host: ['{{baseUrl}}'],
            path: ['chat'],
            query: [{ key: 'clientId', value: '{{clientId}}' }],
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' },
          ],
          body: { mode: 'raw', raw: JSON.stringify({ content: 'webhook filter test message' }) },
        };
        const chatSeen = () => received.slice(before).some((d) => {
          try {
            return d.path === '/chat-hook' && JSON.parse(d.body)?.clientId === clientId;
          } catch { return false; }
        });

        // The module turns on its chat hook a short time after the
        // registration, thus a message can come before it. Send again until
        // the chat webhook gets one.
        const messageIds: string[] = [];
        try {
          const deadline = Date.now() + 20000;
          while (!chatSeen() && Date.now() < deadline) {
            const chatResponse = await makeRequest(replaceVariables(chatConfig, testVariables));
            expect([200, 201]).toContain(chatResponse.status);
            const messageId = chatResponse.data?.data?.id;
            if (messageId) messageIds.push(messageId);
            const wait = Date.now() + 2000;
            while (!chatSeen() && Date.now() < wait) {
              await new Promise((r) => setTimeout(r, 250));
            }
          }
        } finally {
          for (const messageId of messageIds) {
            await makeRequest(replaceVariables({
              url: {
                raw: `{{baseUrl}}/chat/${messageId}`,
                host: ['{{baseUrl}}'],
                path: ['chat', messageId],
                query: [{ key: 'clientId', value: '{{clientId}}' }],
              },
              method: 'DELETE',
              header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
            }, testVariables));
          }
        }
        expect(chatSeen()).toBe(true);

        const toRollHooks = received.slice(before).filter((d) => d.path === '/foundry-hook' && d.event !== 'roll');
        expect(toRollHooks).toEqual([]);
      }, 30000);
    });
  });
});
