/**
 * @description Refusals that a key, a body or an account must get.
 * @endpoints DELETE /auth/api-keys/:id, PATCH /auth/api-keys/:id, GET /world-info,
 *   POST /batch, GET /environment-export, POST /create, DELETE /auth/connection-tokens/:id
 *
 * Each test first proves that the credential works, then removes one thing and
 * asserts the refusal. A refusal with no such proof passes for a key that never
 * worked. The suite writes no example file.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import * as http from 'http';
import * as https from 'https';
import { ApiRequestConfig, makeRequest } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { ensureSessionToken, registerAccount, deleteAccount } from '../../helpers/sessionAuth';
import { recordSkip } from '../../helpers/skips';
import { forEachVersion } from '../../helpers/multiVersion';

let sessionToken = '';

// Every key id made here, so the cleanup can delete what a failed test left.
const createdKeyIds: string[] = [];

/** A request to a session-only /auth route, as the account that owns `token`. */
function sessionRequest(method: string, urlPath: string, token: string, body?: any) {
  const config: ApiRequestConfig = {
    url: {
      raw: `${testVariables.baseUrl}${urlPath}`,
      host: [testVariables.baseUrl],
      path: urlPath.split('/').filter(Boolean),
    },
    method: method as any,
    header: [{ key: 'Authorization', value: `Bearer ${token}` }],
    body: body ? { mode: 'raw', raw: JSON.stringify(body) } : undefined,
  };
  return makeRequest(config);
}

/** A request to an API route with a scoped key. */
function keyRequest(method: string, endpoint: string, apiKey: string, query?: Record<string, string>, body?: any) {
  const config: ApiRequestConfig = {
    url: {
      raw: `${testVariables.baseUrl}${endpoint}`,
      host: [testVariables.baseUrl],
      path: endpoint.split('/').filter(Boolean),
      query: query ? Object.entries(query).map(([key, value]) => ({ key, value })) : undefined,
    },
    method: method as any,
    header: [{ key: 'x-api-key', value: apiKey }],
    body: body ? { mode: 'raw', raw: JSON.stringify(body) } : undefined,
  };
  return makeRequest(config);
}

async function createScopedKey(name: string, scopes: string[]): Promise<{ id: string; key: string }> {
  const response = await sessionRequest('POST', '/auth/api-keys', sessionToken, { name, scopes });
  expect(response.status).toBe(201);
  const id = String(response.data.id);
  createdKeyIds.push(id);
  return { id, key: response.data.key };
}

describe('Negative access', () => {
  beforeAll(async () => {
    sessionToken = await ensureSessionToken();
  });

  afterAll(async () => {
    for (const id of createdKeyIds) {
      await sessionRequest('DELETE', `/auth/api-keys/${id}`, sessionToken).catch(() => {});
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`A key that the owner removed or disabled (v${version})`, () => {
      test('a deleted key gets 401 on the next call', async () => {
        const clientId = getClientId();
        const key = await createScopedKey('negative-deleted', ['world:info']);

        const before = await keyRequest('GET', '/world-info', key.key, { clientId });
        expect(before.status).toBe(200);

        const removed = await sessionRequest('DELETE', `/auth/api-keys/${key.id}`, sessionToken);
        expect(removed.status).toBe(200);

        const after = await keyRequest('GET', '/world-info', key.key, { clientId });
        expect(after.status).toBe(401);
        expect(after.data).toHaveProperty('error');
      });

      test('a disabled key gets 401 on the next call, and works again when enabled', async () => {
        const clientId = getClientId();
        const key = await createScopedKey('negative-disabled', ['world:info']);

        const before = await keyRequest('GET', '/world-info', key.key, { clientId });
        expect(before.status).toBe(200);

        const disabled = await sessionRequest('PATCH', `/auth/api-keys/${key.id}`, sessionToken, { enabled: false });
        expect(disabled.status).toBe(200);
        expect(disabled.data).toHaveProperty('enabled', false);

        const refused = await keyRequest('GET', '/world-info', key.key, { clientId });
        expect(refused.status).toBe(401);
        expect(refused.data.error).toContain('disabled');

        const enabled = await sessionRequest('PATCH', `/auth/api-keys/${key.id}`, sessionToken, { enabled: true });
        expect(enabled.status).toBe(200);

        const again = await keyRequest('GET', '/world-info', key.key, { clientId });
        expect(again.status).toBe(200);
      });
    });

    describe(`POST /batch checks the scope of each operation (v${version})`, () => {
      test('an operation outside the scopes of the key fails, and the others run', async () => {
        const clientId = getClientId();
        // The /batch route has no scope of its own. world:info permits the
        // first operation, and nothing permits the second.
        const key = await createScopedKey('negative-batch', ['world:info']);

        const response = await keyRequest('POST', '/batch', key.key, { clientId }, {
          operations: [
            { type: 'world-info' },
            { type: 'rolls', params: { limit: 1 } },
          ],
        });

        expect(response.status).toBe(200);
        expect(response.data.results).toHaveLength(2);
        expect(response.data.succeeded).toBe(1);
        expect(response.data.failed).toBe(1);

        const [info, rolls] = response.data.results;
        expect(info.success).toBe(true);
        expect(rolls.success).toBe(false);
        expect(rolls.error).toContain('roll:read');
        expect(rolls.data).toBeUndefined();
      });
    });

    describe(`GET /environment-export needs its own scope (v${version})`, () => {
      test('a key with read scopes but no environment:export gets 403', async () => {
        const clientId = getClientId();
        const key = await createScopedKey('negative-environment', ['world:info', 'entity:read']);

        const allowed = await keyRequest('GET', '/world-info', key.key, { clientId });
        expect(allowed.status).toBe(200);

        const refused = await keyRequest('GET', '/environment-export', key.key, { clientId });
        expect(refused.status).toBe(403);
        expect(refused.data.error).toContain('environment:export');
      });
    });
  });

  describe('Body limit', () => {
    /**
     * Send the headers of a POST with `contentLength` and wait for the answer.
     *
     * `Expect: 100-continue` makes the client hold the body until the relay
     * asks for it. The relay refuses on Content-Length, thus the 413 comes
     * with no body sent. Without the header, the relay closes the connection
     * while the client still writes, and the client can see a reset and no
     * status. If the relay does ask, the body goes out and the status of that
     * exchange comes back.
     */
    function postWithLength(urlText: string, apiKey: string, contentLength: number): Promise<{ status: number; body: string }> {
      const url = new URL(urlText);
      const transport = url.protocol === 'https:' ? https : http;
      return new Promise((resolve, reject) => {
        const request = transport.request(url, {
          method: 'POST',
          headers: {
            'x-api-key': apiKey,
            'Content-Type': 'application/json',
            'Content-Length': String(contentLength),
            Expect: '100-continue',
          },
          timeout: 30000,
        });
        request.on('response', (response) => {
          const chunks: Buffer[] = [];
          response.on('data', (chunk: Buffer) => chunks.push(chunk));
          response.on('end', () => resolve({ status: response.statusCode ?? 0, body: Buffer.concat(chunks).toString('utf8') }));
        });
        request.on('continue', () => {
          const head = '{"pad":"';
          const tail = '"}';
          request.end(head + 'a'.repeat(contentLength - head.length - tail.length) + tail);
        });
        request.on('timeout', () => request.destroy(new Error('no answer from the relay in 30 s')));
        request.on('error', reject);
        request.flushHeaders();
      });
    }

    test('a JSON body over MAX_JSON_BODY_SIZE_MB gets 413', async () => {
      // The relay default is 250 MB. A relay with a different limit states it
      // to the suite in TEST_MAX_JSON_BODY_SIZE_MB.
      const limitMb = Number(process.env.TEST_MAX_JSON_BODY_SIZE_MB || 250);
      const response = await postWithLength(
        `${testVariables.baseUrl}/create`, testVariables.apiKey, (limitMb + 1) * 1024 * 1024);

      expect(response.status).toBe(413);
      expect(response.body).toContain('too large');
    }, 60000);

    test('a JSON body below the limit is not refused for its size', async () => {
      // The control: the same route and key, a small body with no entity
      // data. The relay reads it and answers 400 for the missing fields.
      const response = await postWithLength(`${testVariables.baseUrl}/create`, testVariables.apiKey, 64);
      expect(response.status).toBe(400);
    }, 60000);
  });

  describe('Connection token of a different account', () => {
    const other = { email: `negative-access-${Date.now()}@example.com`, password: 'NegativeAccess1', sessionToken: '' };
    let tokenId = '';
    let pairedClientId = '';

    afterAll(async () => {
      if (tokenId) {
        await sessionRequest('DELETE', `/auth/connection-tokens/${tokenId}`, sessionToken).catch(() => {});
      }
      if (pairedClientId) {
        const known = await sessionRequest('GET', '/auth/known-clients', sessionToken).catch(() => null);
        const row = known?.data?.clients?.find((c: any) => c.clientId === pairedClientId);
        if (row?.id) {
          await sessionRequest('DELETE', `/auth/known-clients/${row.id}`, sessionToken).catch(() => {});
        }
      }
      if (other.sessionToken) {
        // A refused delete leaves the account on the relay with no other sign.
        expect(await deleteAccount(other.sessionToken, other.email, other.password)).toBe(200);
      }
    });

    test('DELETE /auth/connection-tokens/:id from a second account gets 404 and keeps the token', async () => {
      const registered = await registerAccount(other.email, other.password);
      if (registered.disabled) {
        recordSkip('auth', 'connection token delete from a second account', 'registration is disabled on this relay');
        return;
      }
      expect(registered.status).toBe(201);
      expect(registered.sessionToken).toBeTruthy();
      other.sessionToken = registered.sessionToken;

      // The main account pairs a world, which makes a connection token.
      const code = await sessionRequest('POST', '/auth/connection-tokens', sessionToken);
      expect(code.status).toBe(201);
      const paired = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/pair`, host: [testVariables.baseUrl], path: ['auth', 'pair'] },
        method: 'POST',
        body: { mode: 'raw', raw: JSON.stringify({ code: code.data.code, worldId: 'test-world-negative-access', worldTitle: 'Negative Access' }) },
      });
      expect(paired.status).toBe(200);
      pairedClientId = paired.data.clientId;

      const listed = await sessionRequest('GET', '/auth/connection-tokens', sessionToken);
      expect(listed.status).toBe(200);
      const token = listed.data.tokens.find((t: any) => t.clientId === pairedClientId);
      expect(token).toBeDefined();
      tokenId = String(token.id);

      // The second account does not see the token and cannot delete it.
      const otherList = await sessionRequest('GET', '/auth/connection-tokens', other.sessionToken);
      expect(otherList.status).toBe(200);
      expect(otherList.data.tokens.map((t: any) => String(t.id))).not.toContain(tokenId);

      const foreignDelete = await sessionRequest('DELETE', `/auth/connection-tokens/${tokenId}`, other.sessionToken);
      expect(foreignDelete.status).toBe(404);

      const stillListed = await sessionRequest('GET', '/auth/connection-tokens', sessionToken);
      expect(stillListed.status).toBe(200);
      expect(stillListed.data.tokens.map((t: any) => String(t.id))).toContain(tokenId);

      // The owner can delete it.
      const ownDelete = await sessionRequest('DELETE', `/auth/connection-tokens/${tokenId}`, sessionToken);
      expect(ownDelete.status).toBe(200);

      const afterDelete = await sessionRequest('GET', '/auth/connection-tokens', sessionToken);
      expect(afterDelete.status).toBe(200);
      expect(afterDelete.data.tokens.map((t: any) => String(t.id))).not.toContain(tokenId);
      tokenId = '';
    });
  });
});
