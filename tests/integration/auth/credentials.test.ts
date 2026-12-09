/**
 * @description The credential vault and the known-clients registry
 * @endpoints POST /auth/credentials, GET /auth/credentials, PATCH /auth/credentials/:id,
 *   DELETE /auth/credentials/:id, GET /auth/known-clients, DELETE /auth/known-clients/:id
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { describeWhen, requirePrecondition } from '../../helpers/skips';
import { isRemoteRelay } from '../../helpers/remoteRelay';
import { ApiRequestConfig, makeRequest } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { ensureSessionToken } from '../../helpers/sessionAuth';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import * as path from 'path';

const capturedExamples: any[] = [];

const credsToCleanup: string[] = [];

function authConfig(method: string, urlPath: string, body?: any): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}${urlPath}`,
      host: ['{{baseUrl}}'],
      path: urlPath.split('/').filter(Boolean),
    },
    method: method as any,
    header: [{ key: 'Authorization', value: 'Bearer {{sessionToken}}' }],
    body: body ? { mode: 'raw', raw: JSON.stringify(body) } : undefined,
  };
}

// Session-only routes need a Bearer token; in pre-provisioned mode this logs
// in with TEST_USER_EMAIL/PASSWORD once and caches it for the whole run.
beforeAll(async () => {
  await ensureSessionToken();
});

// The vault stores a Foundry URL, and the relay checks it against its SSRF
// guard. Every URL here is loopback, which only names a Foundry server when
// the relay runs on this machine.
const describeVault = describeWhen(!isRemoteRelay(), 'Credential Vault',
  'the relay is remote, so its SSRF guard refuses the loopback Foundry URLs these tests store');

describeVault('Credential Vault', () => {
  let credentialId = '';

  afterAll(async () => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/credentials-examples.json');
      saveExamples(capturedExamples, outputPath);
      console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
    }

    for (const id of credsToCleanup) {
      await makeRequest(authConfig('DELETE', `/auth/credentials/${id}`)).catch(() => {});
    }
  });

  test('POST /auth/credentials creates credential set', async () => {
    const captured = await captureExample(
      authConfig('POST', '/auth/credentials', {
        name: 'Test Foundry Server',
        foundryUrl: 'http://localhost:30000',
        foundryUsername: 'testgm',
        foundryPassword: 'testpassword123',
      }),
      testVariables,
      '/auth/credentials - Create credential set'
    );

    expect(captured.response.status).toBe(201);
    expect(captured.response.data).toHaveProperty('id');
    expect(captured.response.data).toHaveProperty('name', 'Test Foundry Server');
    expect(captured.response.data).toHaveProperty('foundryUrl', 'http://localhost:30000');
    expect(captured.response.data).toHaveProperty('foundryUsername', 'testgm');

    credentialId = String(captured.response.data.id);
    credsToCleanup.push(credentialId);

    capturedExamples.push(captured);
  });

  test('GET /auth/credentials lists credentials without passwords', async () => {
    const captured = await captureExample(
      authConfig('GET', '/auth/credentials'),
      testVariables,
      '/auth/credentials - List credentials'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('credentials');
    expect(Array.isArray(captured.response.data.credentials)).toBe(true);

    for (const cred of captured.response.data.credentials) {
      expect(cred).not.toHaveProperty('encryptedFoundryPassword');
      expect(cred).not.toHaveProperty('passwordIv');
      expect(cred).not.toHaveProperty('passwordAuthTag');
      expect(cred).not.toHaveProperty('foundryPassword');
    }

    capturedExamples.push(captured);
  });

  test('PATCH /auth/credentials/:id updates name/url/username', async () => {
    requirePrecondition(credentialId, 'the credential that the create test makes');

    const captured = await captureExample(
      authConfig('PATCH', `/auth/credentials/${credentialId}`, {
        name: 'Updated Server Name',
        foundryUrl: 'http://localhost:31000',
        foundryPassword: 'testpassword123',
      }),
      testVariables,
      '/auth/credentials/:id - Update credential'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('name', 'Updated Server Name');
    expect(captured.response.data).toHaveProperty('foundryUrl', 'http://localhost:31000');

    capturedExamples.push(captured);
  });

  test('DELETE /auth/credentials/:id removes credential', async () => {
    requirePrecondition(credentialId, 'the credential that the create test makes');

    const captured = await captureExample(
      authConfig('DELETE', `/auth/credentials/${credentialId}`),
      testVariables,
      '/auth/credentials/:id - Delete credential'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('success', true);

    // Deleted here, thus the cleanup must not try again.
    const idx = credsToCleanup.indexOf(credentialId);
    if (idx >= 0) credsToCleanup.splice(idx, 1);

    capturedExamples.push(captured);
  });
});

describe('Known Clients', () => {
  test('GET /auth/known-clients returns list with online/offline status', async () => {
    const captured = await captureExample(
      authConfig('GET', '/auth/known-clients'),
      testVariables,
      '/auth/known-clients - List known clients'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('clients');
    expect(Array.isArray(captured.response.data.clients)).toBe(true);

    if (captured.response.data.clients.length > 0) {
      const client = captured.response.data.clients[0];
      expect(client).toHaveProperty('clientId');
      expect(client).toHaveProperty('isOnline');
    }

    capturedExamples.push(captured);
  });
});
