/**
 * @description Scoped-key endpoint allowlist and denylist enforcement
 * @endpoints POST /auth/api-keys (endpointAllowlist/endpointDenylist),
 *   PATCH /auth/api-keys/:id, plus enforcement on any API route
 *
 * Keys may optionally carry an endpoint allowlist (only these paths callable)
 * and/or denylist (never callable; deny wins), with exact-path or
 * trailing-'*' prefix patterns. Enforcement happens alongside the scope
 * checks: the key must hold the scope AND be permitted to call the path.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { ensureSessionToken } from '../../helpers/sessionAuth';
import { forEachVersion } from '../../helpers/multiVersion';

let sessionToken = '';
const createdKeyIds: string[] = [];

function keysUrl(id?: string) {
  const path = ['auth', 'api-keys', ...(id ? [id] : [])];
  return {
    raw: `${testVariables.baseUrl}/auth/${path.slice(1).join('/')}`,
    host: [testVariables.baseUrl],
    path,
  };
}

async function createKey(body: Record<string, unknown>) {
  const response = await makeRequest({
    url: keysUrl(),
    method: 'POST',
    header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
    body: { mode: 'raw', raw: JSON.stringify(body) },
  } as ApiRequestConfig);
  if (response.status === 201) {
    createdKeyIds.push(String(response.data.id));
  }
  return response;
}

function apiGet(path: string, apiKey: string, clientId: string) {
  return makeRequest({
    url: {
      raw: `${testVariables.baseUrl}${path}`,
      host: [testVariables.baseUrl],
      path: path.split('/').filter(Boolean),
      query: [{ key: 'clientId', value: clientId }],
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: apiKey }],
  } as ApiRequestConfig);
}

describe('Scoped-Key Endpoint Permissions', () => {
  beforeAll(async () => {
    sessionToken = await ensureSessionToken();
  });

  afterAll(async () => {
    for (const id of createdKeyIds) {
      await makeRequest({
        url: keysUrl(id),
        method: 'DELETE',
        header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
      } as ApiRequestConfig).catch(() => {});
    }
  });

  test('rejects invalid endpoint patterns on create', async () => {
    const noSlash = await createKey({
      name: 'EP invalid pattern',
      scopes: ['world:info'],
      endpointAllowlist: ['world-info'],
    });
    expect(noSlash.status).toBe(400);
    expect(JSON.stringify(noSlash.data)).toMatch(/must start with '\//);

    const midStar = await createKey({
      name: 'EP invalid star',
      scopes: ['world:info'],
      endpointDenylist: ['/ta*bles'],
    });
    expect(midStar.status).toBe(400);
    expect(JSON.stringify(midStar.data)).toMatch(/final character/i);
  });

  forEachVersion((version, getClientId) => {
    describe(`enforcement (v${version})`, () => {
      test('allowlist: only listed endpoints are callable', async () => {
        const clientId = getClientId();
        const created = await createKey({
          name: 'EP allowlist key',
          scopes: ['world:info', 'entity:read', 'roll:read'],
          endpointAllowlist: ['/world-info', '/tables/*'],
        });
        expect(created.status).toBe(201);
        expect(created.data.endpointAllowlist).toEqual(['/world-info', '/tables/*']);
        const key = created.data.key;

        const allowed = await apiGet('/world-info', key, clientId);
        expect(allowed.status).toBe(200);

        // Holds entity:read, but /actors/summary is not on the allowlist.
        const blocked = await apiGet('/actors/summary', key, clientId);
        expect(blocked.status).toBe(403);
        expect(JSON.stringify(blocked.data)).toMatch(/not permitted to call/i);

        // Holds roll:read, but /rolls is not on the allowlist either.
        const rolls = await apiGet('/rolls', key, clientId);
        expect(rolls.status).toBe(403);
      }, 60000);

      test('denylist wins over scopes and allowlist', async () => {
        const clientId = getClientId();
        const created = await createKey({
          name: 'EP denylist key',
          scopes: ['world:info', 'entity:read'],
          endpointAllowlist: ['/world-info', '/actors/*'],
          endpointDenylist: ['/actors/*'],
        });
        expect(created.status).toBe(201);
        const key = created.data.key;

        const allowed = await apiGet('/world-info', key, clientId);
        expect(allowed.status).toBe(200);

        const denied = await apiGet('/actors/summary', key, clientId);
        expect(denied.status).toBe(403);
      }, 60000);

      test('PATCH updates take effect immediately', async () => {
        const clientId = getClientId();
        const created = await createKey({
          name: 'EP patch key',
          scopes: ['world:info'],
        });
        expect(created.status).toBe(201);
        const key = created.data.key;
        const id = String(created.data.id);

        const before = await apiGet('/world-info', key, clientId);
        expect(before.status).toBe(200);

        const patched = await makeRequest({
          url: keysUrl(id),
          method: 'PATCH',
          header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
          body: { mode: 'raw', raw: JSON.stringify({ endpointDenylist: ['/world-info'] }) },
        } as ApiRequestConfig);
        expect(patched.status).toBe(200);
        expect(patched.data.endpointDenylist).toEqual(['/world-info']);

        const after = await apiGet('/world-info', key, clientId);
        expect(after.status).toBe(403);

        // Clearing the denylist restores access.
        const cleared = await makeRequest({
          url: keysUrl(id),
          method: 'PATCH',
          header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
          body: { mode: 'raw', raw: JSON.stringify({ endpointDenylist: null }) },
        } as ApiRequestConfig);
        expect(cleared.status).toBe(200);

        const restored = await apiGet('/world-info', key, clientId);
        expect(restored.status).toBe(200);
      }, 60000);

      test('keys without endpoint lists are unrestricted', async () => {
        const clientId = getClientId();
        const created = await createKey({
          name: 'EP unrestricted key',
          scopes: ['world:info', 'entity:read'],
        });
        expect(created.status).toBe(201);
        const key = created.data.key;

        expect((await apiGet('/world-info', key, clientId)).status).toBe(200);
        expect((await apiGet('/actors/summary', key, clientId)).status).toBe(200);
      }, 60000);
    });
  });
});
