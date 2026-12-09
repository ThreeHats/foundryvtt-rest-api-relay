/**
 * @description Admin user management endpoints: list (search/filter/sort), detail,
 *   disable/enable, subscription/verified edits, revoke-keys, password reset, delete.
 * @endpoints GET /admin/api/users (search, role/status/verified/rotation/subscription
 *   filters, sortable columns), GET /admin/api/users/{id}, PATCH /admin/api/users/{id}
 *   (role, emailVerified, subscriptionStatus, maxHeadlessSessions),
 *   POST /admin/api/users/{id}/disable, POST /admin/api/users/{id}/enable,
 *   POST /admin/api/users/{id}/revoke-keys, POST /admin/api/users/{id}/send-password-reset,
 *   DELETE /admin/api/users/{id}
 *
 * Includes PII safety checks: list responses must NOT contain password, full apiKey,
 * stripeCustomerId, or verificationTokenHash.
 */

import { test, expect, beforeAll, afterAll } from '@jest/globals';
import axios from 'axios';
import WebSocket from 'ws';
import { testVariables } from '../../helpers/testVariables';
import { adminLogin, makeAdminRequest, AdminSession, describeAdmin } from '../../helpers/adminAuth';
import { recordSkip, requirePrecondition } from '../../helpers/skips';
import { registerAccount } from '../../helpers/sessionAuth';

describeAdmin('Admin User Management', () => {
  let session: AdminSession;
  let throwawayUserId: number | null = null;
  let throwawayEmail = '';
  let throwawaySessionToken = '';
  let registrationDisabled = false;

  // Records the skip of the current test when the relay refuses registration,
  // and fails the test when there is no throwaway user for another reason.
  function skipWithoutThrowawayUser(): boolean {
    if (registrationDisabled) {
      recordSkip('Admin User Management', expect.getState().currentTestName ?? '(unnamed test)',
        'registration is disabled on this relay');
      return true;
    }
    requirePrecondition(throwawayUserId, 'a throwaway user from the registration in beforeAll');
    requirePrecondition(throwawaySessionToken, 'a session token from the registration in beforeAll');
    return false;
  }

  beforeAll(async () => {
    session = await adminLogin();

    // Create a throwaway test user via the public registration endpoint
    // (so we have a non-admin user to disable/enable/delete in tests).
    const email = `admin-test-${Date.now()}@example.com`;
    const registered = await registerAccount(email, 'TestPassword1');
    if (registered.disabled) {
      registrationDisabled = true;
      return;
    }
    expect(registered.status).toBe(201);
    throwawayUserId = registered.data.id;
    throwawayEmail = email;
    throwawaySessionToken = registered.sessionToken;
  });

  afterAll(async () => {
    // The last test deletes the user and nulls the id; this catches the case
    // where the suite failed before it got there.
    if (throwawayUserId) {
      await makeAdminRequest(
        { method: 'DELETE', path: `/admin/api/users/${throwawayUserId}` },
        session
      ).catch(() => {});
    }
  });

  test('GET /admin/api/users returns paginated list with PII-safe fields', async () => {
    const response = await makeAdminRequest({ method: 'GET', path: '/admin/api/users', query: { limit: 10 } }, session);
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('users');
    expect(response.data).toHaveProperty('total');
    expect(Array.isArray(response.data.users)).toBe(true);

    if (response.data.users.length > 0) {
      const u = response.data.users[0];
      expect(u).toHaveProperty('id');
      expect(u).toHaveProperty('email');
      expect(u).toHaveProperty('role');
      expect(u).toHaveProperty('disabled');
      expect(u).toHaveProperty('subscriptionStatus');
      expect(u).toHaveProperty('requestsToday');

      expect(u).not.toHaveProperty('password');
      expect(u).not.toHaveProperty('apiKey');
      expect(u).not.toHaveProperty('stripeCustomerId');
      expect(u).not.toHaveProperty('verificationTokenHash');
    }
  });

  test('GET /admin/api/users supports pagination', async () => {
    const r1 = await makeAdminRequest({ method: 'GET', path: '/admin/api/users', query: { limit: 1, offset: 0 } }, session);
    expect(r1.status).toBe(200);
    expect(r1.data.users.length).toBeLessThanOrEqual(1);
    expect(r1.data.limit).toBe(1);
    expect(r1.data.offset).toBe(0);
  });

  test('GET /admin/api/users/{id} returns user detail', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest({ method: 'GET', path: `/admin/api/users/${throwawayUserId}` }, session);
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('id', throwawayUserId);
    expect(response.data).not.toHaveProperty('password');
    expect(response.data).not.toHaveProperty('apiKey');
  });

  test('POST /admin/api/users/{id}/disable disables user', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'POST', path: `/admin/api/users/${throwawayUserId}/disable` },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('message', 'User disabled');
  });

  test('disabled user session is rejected by user-data endpoint', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await axios.get(`${testVariables.baseUrl}/auth/user-data`, {
      headers: { 'Authorization': `Bearer ${throwawaySessionToken}` },
      validateStatus: () => true,
    });
    expect(response.status).toBe(403);
  });

  test('POST /admin/api/users/{id}/enable re-enables user', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'POST', path: `/admin/api/users/${throwawayUserId}/enable` },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('message', 'User enabled');
  });

  test('POST /admin/api/users/{id}/revoke-keys revokes keys and disconnects the world', async () => {
    if (skipWithoutThrowawayUser()) return;
    const auth = { headers: { Authorization: `Bearer ${throwawaySessionToken}` } };
    // The auth middleware refuses the keys of an unverified account.
    const verify = await makeAdminRequest(
      { method: 'PATCH', path: `/admin/api/users/${throwawayUserId}`, body: { emailVerified: true } },
      session
    );
    expect(verify.status).toBe(200);

    const keyRes = await axios.post(
      `${testVariables.baseUrl}/auth/api-keys`,
      { name: 'revoke test', scopes: ['world:info'] },
      auth
    );
    expect(keyRes.status).toBe(201);
    const scopedKey: string = keyRes.data.key;
    const keyCheck = await axios.get(`${testVariables.baseUrl}/key`, {
      headers: { 'x-api-key': scopedKey },
      validateStatus: () => true,
    });
    expect(keyCheck.status).toBe(200);

    const codeRes = await axios.post(`${testVariables.baseUrl}/auth/connection-tokens`, {}, auth);
    expect(codeRes.status).toBe(201);
    const pairRes = await axios.post(`${testVariables.baseUrl}/auth/pair`, {
      code: codeRes.data.code,
      worldId: 'test-admin-revoke',
      worldTitle: 'Test Admin Revoke',
    });
    expect(pairRes.status).toBe(200);

    const wsUrl = `${testVariables.baseUrl.replace(/^http/, 'ws')}/relay?id=${encodeURIComponent(pairRes.data.clientId)}` +
      '&worldId=test-admin-revoke&worldTitle=Test%20Admin%20Revoke';
    const ws = new WebSocket(wsUrl);
    const closed = new Promise<number>((resolve) => ws.on('close', (code) => resolve(code)));
    try {
      await new Promise<void>((resolve, reject) => {
        const timeout = setTimeout(() => reject(new Error('Relay connection timed out')), 10000);
        ws.on('open', () => ws.send(JSON.stringify({ type: 'auth', token: pairRes.data.token })));
        ws.on('message', (raw: Buffer | string) => {
          const data = JSON.parse(typeof raw === 'string' ? raw : raw.toString('utf8'));
          if (data.type === 'auth-success') { clearTimeout(timeout); resolve(); }
          else if (data.type === 'error') { clearTimeout(timeout); reject(new Error(`Relay auth error: ${data.message}`)); }
        });
        ws.on('error', (err) => { clearTimeout(timeout); reject(err); });
      });

      const response = await makeAdminRequest(
        { method: 'POST', path: `/admin/api/users/${throwawayUserId}/revoke-keys` },
        session
      );
      expect(response.status).toBe(200);
      expect(response.data.deleted).toMatchObject({ scopedKeys: 1, connectionTokens: 1 });
      expect(response.data.deleted.clientsDisconnected).toBeGreaterThanOrEqual(1);
      expect(JSON.stringify(response.data)).not.toMatch(/[0-9a-f]{64}/);

      const code = await Promise.race([
        closed,
        new Promise<number>((_, reject) => setTimeout(() => reject(new Error('world stayed connected')), 10000)),
      ]);
      expect(code).toBe(4002);

      const after = await axios.get(`${testVariables.baseUrl}/key`, {
        headers: { 'x-api-key': scopedKey },
        validateStatus: () => true,
      });
      expect(after.status).toBe(401);

      const sessionCheck = await axios.get(`${testVariables.baseUrl}/auth/user-data`, {
        ...auth,
        validateStatus: () => true,
      });
      expect(sessionCheck.status).toBe(401);
    } finally {
      ws.terminate();
    }
  });

  test('POST /admin/api/users/{id}/revoke-keys 404s for an unknown user', async () => {
    const response = await makeAdminRequest(
      { method: 'POST', path: '/admin/api/users/999999999/revoke-keys' },
      session
    );
    expect(response.status).toBe(404);
  });

  test('GET /admin/api/users?search=<email> finds the user by email', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'GET', path: '/admin/api/users', query: { search: throwawayEmail } },
      session
    );
    expect(response.status).toBe(200);
    const match = response.data.users.find((u: any) => u.id === throwawayUserId);
    expect(match).toBeDefined();
    expect(match.email).toBe(throwawayEmail);
    // PII stays stripped under filtered queries too.
    expect(match).not.toHaveProperty('password');
    expect(match).not.toHaveProperty('apiKey');
  });

  test('GET /admin/api/users?search=<id> matches the numeric id', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'GET', path: '/admin/api/users', query: { search: String(throwawayUserId) } },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data.users.some((u: any) => u.id === throwawayUserId)).toBe(true);
  });

  test('GET /admin/api/users?role=user returns only non-admin users', async () => {
    const response = await makeAdminRequest(
      { method: 'GET', path: '/admin/api/users', query: { role: 'user', limit: 100 } },
      session
    );
    expect(response.status).toBe(200);
    for (const u of response.data.users) {
      expect(u.role).toBe('user');
    }
  });

  test('GET /admin/api/users?sort=id&dir=desc returns descending ids', async () => {
    const response = await makeAdminRequest(
      { method: 'GET', path: '/admin/api/users', query: { sort: 'id', dir: 'desc', limit: 100 } },
      session
    );
    expect(response.status).toBe(200);
    const ids = response.data.users.map((u: any) => u.id);
    const sorted = [...ids].sort((a, b) => b - a);
    expect(ids).toEqual(sorted);
  });

  test('GET /admin/api/users with an injection-y sort falls back safely (no 500)', async () => {
    const response = await makeAdminRequest(
      { method: 'GET', path: '/admin/api/users', query: { sort: 'id); DROP TABLE Users;--' } },
      session
    );
    expect(response.status).toBe(200);
    expect(Array.isArray(response.data.users)).toBe(true);
  });

  test('PATCH /admin/api/users/{id} updates subscriptionStatus', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'PATCH', path: `/admin/api/users/${throwawayUserId}`, body: { subscriptionStatus: 'active' } },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('subscriptionStatus', 'active');
  });

  test('PATCH /admin/api/users/{id} rejects an invalid subscriptionStatus', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'PATCH', path: `/admin/api/users/${throwawayUserId}`, body: { subscriptionStatus: 'not-a-real-status' } },
      session
    );
    expect(response.status).toBe(400);
  });

  test('PATCH /admin/api/users/{id} can set emailVerified', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'PATCH', path: `/admin/api/users/${throwawayUserId}`, body: { emailVerified: true } },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('emailVerified', true);
  });

  test('POST /admin/api/users/{id}/send-password-reset succeeds', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'POST', path: `/admin/api/users/${throwawayUserId}/send-password-reset` },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('message');
  });

  test('POST /admin/api/users/{id}/send-password-reset 404s for an unknown user', async () => {
    const response = await makeAdminRequest(
      { method: 'POST', path: '/admin/api/users/999999999/send-password-reset' },
      session
    );
    expect(response.status).toBe(404);
  });

  test('admin cannot disable themselves', async () => {
    const me = await makeAdminRequest({ method: 'GET', path: '/admin/auth/me' }, session);
    expect(me.status).toBe(200);
    const myId = me.data.id;
    const response = await makeAdminRequest(
      { method: 'POST', path: `/admin/api/users/${myId}/disable` },
      session
    );
    expect(response.status).toBe(400);
  });

  test('non-admin cannot access /admin/api/users (no cookie)', async () => {
    const response = await axios.get(`${testVariables.baseUrl}/admin/api/users`, {
      validateStatus: () => true,
    });
    expect(response.status).toBe(401);
  });

  test('DELETE /admin/api/users/{id} removes the user', async () => {
    if (skipWithoutThrowawayUser()) return;
    const response = await makeAdminRequest(
      { method: 'DELETE', path: `/admin/api/users/${throwawayUserId}` },
      session
    );
    expect(response.status).toBe(200);
    const check = await makeAdminRequest(
      { method: 'GET', path: `/admin/api/users/${throwawayUserId}` },
      session
    );
    expect(check.status).toBe(404);
    throwawayUserId = null; // already deleted
  });
});
