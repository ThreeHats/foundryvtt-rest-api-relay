/**
 * @description Scoped API key CRUD, and auto-routing through a key's scopedClientId
 * @endpoints POST /auth/api-keys, GET /auth/api-keys, PATCH /auth/api-keys/:id,
 *   DELETE /auth/api-keys/:id, GET /key
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { ensureSessionToken, registerAccount, deleteAccount } from '../../helpers/sessionAuth';
import { recordSkip } from '../../helpers/skips';
import { captureExample, appendExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import * as path from 'path';

const capturedExamples: any[] = [];

let scopedKeyId = '';
let scopedKeyToken = '';
let routingKeyId = '';
let routingKeyToken = '';
let sessionToken = '';

// Every key id created here, so the cleanup can delete what the flow missed.
const createdKeyIds: string[] = [];

// The account that the GET /auth/api-keys example comes from. afterAll deletes it.
const exampleAccount = { email: `keys-example-${Date.now()}@example.com`, password: 'ExampleKeys1', sessionToken: '' };

describe('Scoped API Keys', () => {
  beforeAll(async () => {
    // Ephemeral mode: token comes from registration. Pre-provisioned mode:
    // logs in once with TEST_USER_EMAIL/PASSWORD and caches for the whole run.
    sessionToken = await ensureSessionToken();
  });

  afterAll(async () => {
    const outputPath = path.join(__dirname, '../../../docs/examples/auth-examples.json');
    appendExamples(capturedExamples, outputPath);
    console.log(`\nAppended ${capturedExamples.length} scoped-key examples to ${outputPath}`);

    for (const id of createdKeyIds) {
      if (id && sessionToken) {
        await makeRequest({
          url: { raw: `${testVariables.baseUrl}/auth/api-keys/${id}`, host: [testVariables.baseUrl], path: ['auth', 'api-keys', id] },
          method: 'DELETE',
          header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
        }).catch(() => {});
      }
    }

    if (exampleAccount.sessionToken) {
      await deleteAccount(exampleAccount.sessionToken, exampleAccount.email, exampleAccount.password);
    }
  });

  describe('CRUD Operations', () => {
    test('POST /auth/api-keys returns 201 with the key id and its secret', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: `Bearer ${sessionToken}` }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            name: 'Test Scoped Key',
            scopes: ['entity:read', 'structure:read'],
            monthlyLimit: '500'
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/api-keys');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(201);
      expect(captured.response.data).toHaveProperty('id');
      expect(captured.response.data).toHaveProperty('key');
      expect(captured.response.data).toHaveProperty('name', 'Test Scoped Key');
      expect(captured.response.data).toHaveProperty('enabled', true);

      scopedKeyId = String(captured.response.data.id);
      scopedKeyToken = captured.response.data.key;
      createdKeyIds.push(scopedKeyId);
    });

    test('POST /auth/api-keys returns 400 when the name is missing', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: `Bearer ${sessionToken}` }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({})
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/api-keys (missing name)');
      expect(captured.response.status).toBe(400);
      expect(captured.response.data).toHaveProperty('error');
    });

    test('GET /auth/api-keys lists the keys with the secret masked', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys'],
        },
        method: 'GET',
        header: [
          { key: 'Authorization', value: `Bearer ${sessionToken}` }
        ]
      };

      // Asserted against this account, because the point of the test is that the
      // key created earlier shows up here. The published example comes from a
      // separate account below: assertions and example have different needs.
      const captured = await captureExample(requestConfig, {}, '/auth/api-keys');

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('keys');
      expect(Array.isArray(captured.response.data.keys)).toBe(true);
      expect(captured.response.data.keys.length).toBeGreaterThanOrEqual(1);

      // The list shows the first 8 characters of the key only.
      const key = captured.response.data.keys.find((k: any) => String(k.id) === scopedKeyId);
      expect(key).toBeTruthy();
      expect(key.key).toMatch(/^.{8}\.\.\.$/);
      expect(key).toHaveProperty('name', 'Test Scoped Key');

      // The published example comes from a purpose-made account. Every key
      // carries its own requestsThisMonth, and on this suite's account that
      // tally reflects whatever the run has already done, thus the example
      // changed on every capture. A new account's key is real too, and owes
      // nothing to the rest of the run.
      const registered = await registerAccount(exampleAccount.email, exampleAccount.password);
      if (registered.disabled) {
        recordSkip('Scoped API Keys', 'GET /auth/api-keys example', 'registration is disabled on this relay');
        return;
      }
      expect(registered.status).toBe(201);
      exampleAccount.sessionToken = registered.sessionToken;

      const exampleAuth = [{ key: 'Authorization', value: `Bearer ${registered.sessionToken}` }];
      await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/api-keys`, host: [testVariables.baseUrl], path: ['auth', 'api-keys'] },
        method: 'POST',
        header: [...exampleAuth, { key: 'Content-Type', value: 'application/json', type: 'text' }],
        body: { mode: 'raw', raw: JSON.stringify({ name: 'Test Scoped Key', scopes: ['entity:read'] }) },
      });
      const forDocs = await captureExample(
        { url: { raw: `${testVariables.baseUrl}/auth/api-keys`, host: [testVariables.baseUrl], path: ['auth', 'api-keys'] },
          method: 'GET', header: exampleAuth },
        {}, '/auth/api-keys'
      );
      capturedExamples.push(forDocs);
      expect(forDocs.response.status).toBe(200);
      expect(forDocs.response.data.keys.length).toBeGreaterThanOrEqual(1);
    });

    test('PATCH /auth/api-keys/:id renames the key', async () => {
      expect(scopedKeyId).toBeTruthy();

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys/${scopedKeyId}`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys', scopedKeyId],
        },
        method: 'PATCH',
        header: [
          { key: 'Authorization', value: `Bearer ${sessionToken}` }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            name: 'Updated Scoped Key',
            monthlyLimit: 1000
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/api-keys/:id');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('name', 'Updated Scoped Key');
    });

    test('PATCH /auth/api-keys/999999 returns 404 for an unknown key', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys/999999`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys', '999999'],
        },
        method: 'PATCH',
        header: [
          { key: 'Authorization', value: `Bearer ${sessionToken}` }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ name: 'Does Not Exist' })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/api-keys/:id (not found)');
      expect(captured.response.status).toBe(404);
    });

    test('POST /auth/api-keys returns 401 when a scoped key tries to create one', async () => {
      expect(scopedKeyToken).toBeTruthy();

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys'],
        },
        method: 'POST',
        header: [
          { key: 'x-api-key', value: scopedKeyToken }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ name: 'Should Fail' })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/api-keys (non-session forbidden)');
      expect(captured.response.status).toBe(401);
      expect(captured.response.data).toHaveProperty('error');
    });

    test('GET /auth/api-keys returns 401 for a scoped key', async () => {
      expect(scopedKeyToken).toBeTruthy();

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys'],
        },
        method: 'GET',
        header: [
          { key: 'x-api-key', value: scopedKeyToken }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/api-keys (non-session forbidden)');
      expect(captured.response.status).toBe(401);
    });

    test('DELETE /auth/api-keys/:id removes the key and returns success:true', async () => {
      expect(scopedKeyId).toBeTruthy();

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys/${scopedKeyId}`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys', scopedKeyId],
        },
        method: 'DELETE',
        header: [
          { key: 'Authorization', value: `Bearer ${sessionToken}` }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/api-keys/:id');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('success', true);
    });

    test('DELETE /auth/api-keys/999999 returns 404 for an unknown key', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys/999999`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys', '999999'],
        },
        method: 'DELETE',
        header: [
          { key: 'Authorization', value: `Bearer ${sessionToken}` }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/api-keys/:id (not found)');
      expect(captured.response.status).toBe(404);
    });
  });

  describe('GET /key', () => {
    let infoKeyId = '';
    let infoKeyToken = '';
    const sessionAuth = () => [{ key: 'Authorization', value: `Bearer ${sessionToken}` }];
    const keyRequest = (token: string): ApiRequestConfig => ({
      url: { raw: `${testVariables.baseUrl}/key`, host: [testVariables.baseUrl], path: ['key'] },
      method: 'GET',
      header: [{ key: 'x-api-key', value: token }],
    });
    const requestsThisMonth = async (): Promise<number> => {
      const list = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/api-keys`, host: [testVariables.baseUrl], path: ['auth', 'api-keys'] },
        method: 'GET',
        header: sessionAuth(),
      });
      expect(list.status).toBe(200);
      const key = list.data.keys.find((k: any) => String(k.id) === infoKeyId);
      expect(key).toBeTruthy();
      return key.requestsThisMonth;
    };

    test('POST /auth/api-keys creates a narrowed key with an allowlist that omits /key', async () => {
      const created = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/api-keys`, host: [testVariables.baseUrl], path: ['auth', 'api-keys'] },
        method: 'POST',
        header: sessionAuth(),
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            name: 'Key Info Key',
            scopes: ['entity:read'],
            monthlyLimit: '500',
            endpointAllowlist: ['/get'],
          }),
        },
      });
      expect(created.status).toBe(201);
      infoKeyId = String(created.data.id);
      infoKeyToken = created.data.key;
      createdKeyIds.push(infoKeyId);
    });

    test('GET /key returns the scopes, clients, binding and limits of the key', async () => {
      expect(infoKeyToken).toBeTruthy();

      const captured = await captureExample(keyRequest(infoKeyToken), {}, '/key');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toEqual({
        kind: 'scoped',
        keyPrefix: infoKeyToken.slice(0, 8),
        scopes: ['entity:read'],
        clientIds: null,
        userBinding: null,
        monthlyLimit: 500,
        requestsThisMonth: expect.any(Number),
        endpointAllowlist: ['/get'],
        endpointDenylist: [],
      });
    });

    test('GET /key does not count toward the usage of the key', async () => {
      expect(infoKeyToken).toBeTruthy();
      const before = await requestsThisMonth();

      for (let i = 0; i < 2; i++) {
        const res = await makeRequest(keyRequest(infoKeyToken));
        expect(res.status).toBe(200);
        expect(res.headers['x-ratelimit-monthly-remaining']).toBeUndefined();
      }

      // A call that the usage middleware counts. The key has no clients:read,
      // thus the scope gate refuses it after the count.
      const counted = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/clients`, host: [testVariables.baseUrl], path: ['clients'] },
        method: 'GET',
        header: [{ key: 'x-api-key', value: infoKeyToken }],
      });
      expect(counted.status).toBe(403);

      // The count is written to the database in the background.
      let after = before;
      for (let i = 0; i < 20 && after === before; i++) {
        await new Promise((resolve) => setTimeout(resolve, 250));
        after = await requestsThisMonth();
      }
      expect(after).toBe(before + 1);
    });

    test('GET /key returns 401 for a dashboard session', async () => {
      const captured = await captureExample(
        { ...keyRequest(''), header: sessionAuth() },
        {},
        '/key (session refused)'
      );
      expect(captured.response.status).toBe(401);
      expect(captured.response.data).toHaveProperty(
        'error',
        'A scoped API key is required for API calls. Create one from your dashboard.'
      );
    });
  });

  describe('Auto-Routing', () => {
    forEachVersion((version, getClientId) => {
      describe(`Scoped key auto-routing (v${version})`, () => {
        test("POST /auth/api-keys creates a key bound to this version's clientId", async () => {
          const clientId = getClientId();
          expect(clientId).toBeTruthy();

          const requestConfig: ApiRequestConfig = {
            url: {
              raw: `${testVariables.baseUrl}/auth/api-keys`,
              host: [testVariables.baseUrl],
              path: ['auth', 'api-keys'],
            },
            method: 'POST',
            header: [
              { key: 'Authorization', value: `Bearer ${sessionToken}` }
            ],
            body: {
              mode: 'raw',
              raw: JSON.stringify({
                name: `Auto-Route Test v${version}`,
                scopes: ['structure:read'],
                scopedClientId: clientId
              })
            }
          };

          const captured = await captureExample(requestConfig, {}, '/auth/api-keys (with scopedClientId)');

          expect(captured.response.status).toBe(201);
          expect(captured.response.data).toHaveProperty('key');
          expect(captured.response.data).toHaveProperty('id');

          routingKeyId = String(captured.response.data.id);
          routingKeyToken = captured.response.data.key;
          createdKeyIds.push(routingKeyId);
        });

        test('GET /structure resolves the client from the key when no clientId is sent', async () => {
          expect(routingKeyToken).toBeTruthy();

          const requestConfig: ApiRequestConfig = {
            url: {
              raw: `${testVariables.baseUrl}/structure`,
              host: [testVariables.baseUrl],
              path: ['structure'],
            },
            method: 'GET',
            header: [
              { key: 'x-api-key', value: routingKeyToken }
            ]
          };

          const captured = await captureExample(requestConfig, {}, '/structure (scoped key auto-route)');
          capturedExamples.push(captured);

          expect(captured.response.status).toBe(200);
          expect(captured.response.data).toBeTruthy();
        });

        test('cleanup - delete the auto-routing key', async () => {
          expect(routingKeyId).toBeTruthy();

          const requestConfig: ApiRequestConfig = {
            url: {
              raw: `${testVariables.baseUrl}/auth/api-keys/${routingKeyId}`,
              host: [testVariables.baseUrl],
              path: ['auth', 'api-keys', routingKeyId],
            },
            method: 'DELETE',
            header: [
              { key: 'Authorization', value: `Bearer ${sessionToken}` }
            ]
          };

          const captured = await captureExample(requestConfig, {}, '/auth/api-keys/:id (cleanup routing key)');
          expect(captured.response.status).toBe(200);
        });
      });
    });
  });
});
