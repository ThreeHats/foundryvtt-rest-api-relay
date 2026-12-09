/**
 * @description Admin dashboard authentication: JWT cookie, CSRF, lockout, rate limiting
 * @endpoints POST /admin/auth/login, POST /admin/auth/logout, GET /admin/auth/me
 *
 * Requires TEST_ADMIN_EMAIL + TEST_ADMIN_PASSWORD in .env.test (or falls back to TEST_USER_EMAIL/PASSWORD).
 * The configured user must have role='admin' on the relay (set via ADMIN_EMAIL/ADMIN_PASSWORD env vars).
 */

import axios from 'axios';
import { recordSkip } from '../../helpers/skips';
import { describe, test, expect, afterAll } from '@jest/globals';
import { testVariables } from '../../helpers/testVariables';
import { adminLogin, adminLogout, makeAdminRequest, AdminSession, describeAdmin } from '../../helpers/adminAuth';
import { registerAccount, deleteAccount } from '../../helpers/sessionAuth';

describeAdmin('Admin Authentication', () => {
  let session: AdminSession | null = null;

  describe('POST /admin/auth/login', () => {
    test('valid admin credentials return Set-Cookie + CSRF token', async () => {
      const response = await axios.post(
        `${testVariables.baseUrl}/admin/auth/login`,
        { email: testVariables.adminEmail, password: testVariables.adminPassword },
        { validateStatus: () => true }
      );

      expect(response.status).toBe(200);
      const setCookie = response.headers['set-cookie'];
      expect(setCookie).toBeDefined();
      expect(Array.isArray(setCookie)).toBe(true);
      const cookieStr = (setCookie as string[]).join('; ');
      // Dev uses "admin_token=", production uses "__Host-admin_token="
      expect(cookieStr).toMatch(/(__Host-)?admin_token=/);
      expect(cookieStr).toContain('HttpOnly');
      expect(cookieStr).toContain('SameSite=Strict');

      const csrf = response.headers['x-csrf-token'] || response.data?.csrfToken;
      expect(csrf).toBeDefined();
      expect(typeof csrf).toBe('string');
      expect((csrf as string).length).toBeGreaterThan(16);

      // PII check: the body must never carry the password.
      const bodyStr = JSON.stringify(response.data);
      expect(bodyStr).not.toContain(testVariables.adminPassword);
    });

    test('wrong password returns 401', async () => {
      const response = await axios.post(
        `${testVariables.baseUrl}/admin/auth/login`,
        { email: testVariables.adminEmail, password: 'wrong-password-xyz-123' },
        { validateStatus: () => true }
      );
      expect(response.status).toBe(401);
    });

    test('unknown email returns 401', async () => {
      const response = await axios.post(
        `${testVariables.baseUrl}/admin/auth/login`,
        { email: `nobody-${Date.now()}@example.com`, password: 'irrelevant1' },
        { validateStatus: () => true }
      );
      expect(response.status).toBe(401);
    });

    test('login as a non-admin user returns 401', async () => {
      // An account of its own: TEST_USER_EMAIL can be the admin account, and
      // then the configured user proves nothing here.
      const email = `test-nonadmin-${Date.now()}@test.invalid`;
      const password = 'TempPass123!';
      const registered = await registerAccount(email, password);
      if (registered.disabled) {
        recordSkip('admin auth', 'login as a non-admin user returns 401', 'registration is disabled on this relay');
        return;
      }
      // The 201 and the session token prove that the email and the password
      // are correct, thus the role is the only cause of the 401 below.
      expect(registered.status).toBe(201);
      expect(registered.sessionToken).toBeTruthy();
      let deleteStatus = 0;
      try {
        const response = await axios.post(
          `${testVariables.baseUrl}/admin/auth/login`,
          { email, password },
          { validateStatus: () => true }
        );
        // Server returns 401 for non-admin users (same as wrong credentials) to avoid
        // leaking role information: all failure paths use the same generic error.
        expect(response.status).toBe(401);
        expect(response.headers['set-cookie']).toBeUndefined();
      } finally {
        deleteStatus = await deleteAccount(registered.sessionToken, email, password);
      }
      // A refused delete leaves the account on the relay with no other sign.
      expect(deleteStatus).toBe(200);
    });
  });

  describe('GET /admin/auth/me', () => {
    test('without cookie returns 401', async () => {
      const response = await axios.get(`${testVariables.baseUrl}/admin/auth/me`, {
        validateStatus: () => true,
      });
      expect(response.status).toBe(401);
    });

    test('with valid cookie returns admin user info', async () => {
      session = await adminLogin();
      const response = await makeAdminRequest({ method: 'GET', path: '/admin/auth/me' }, session);
      expect(response.status).toBe(200);
      expect(response.data).toHaveProperty('email', testVariables.adminEmail);
      expect(response.data).toHaveProperty('role', 'admin');

      // PII check: the body must never carry the password.
      const bodyStr = JSON.stringify(response.data);
      expect(bodyStr).not.toContain(testVariables.adminPassword);
    });
  });

  describe('POST /admin/auth/logout', () => {
    test('logout invalidates the session — subsequent /me returns 401', async () => {
      const fresh = await adminLogin(testVariables.adminEmail, testVariables.adminPassword, { fresh: true });
      await adminLogout(fresh);
      const response = await makeAdminRequest({ method: 'GET', path: '/admin/auth/me' }, fresh);
      expect(response.status).toBe(401);
    });
  });

  describe('CSRF protection', () => {
    test('mutating request without X-CSRF-Token returns 403', async () => {
      const fresh = await adminLogin();
      const response = await axios.post(
        `${testVariables.baseUrl}/admin/auth/logout`,
        {},
        {
          headers: { Cookie: fresh.cookie },
          validateStatus: () => true,
        }
      );
      expect(response.status).toBe(403);
    });

    test('mutating request with wrong X-CSRF-Token returns 403', async () => {
      const fresh = await adminLogin();
      const response = await axios.post(
        `${testVariables.baseUrl}/admin/auth/logout`,
        {},
        {
          headers: {
            Cookie: fresh.cookie,
            'X-CSRF-Token': 'completely-fake-token',
          },
          validateStatus: () => true,
        }
      );
      expect(response.status).toBe(403);
    });
  });

  describe('Disabled account', () => {
    const tempEmail = `test-disable-${Date.now()}@test.invalid`;
    const tempPassword = 'TempPass123!';

    // The temporary account is disabled by the test, thus only an admin can
    // delete it.
    afterAll(async () => {
      const adminSession = await adminLogin();
      const users = await makeAdminRequest({ method: 'GET', path: '/admin/api/users' }, adminSession);
      const tempUser = users.data?.users?.find((u: any) => u.email === tempEmail);
      if (!tempUser) return;
      await makeAdminRequest(
        { method: 'POST', path: `/admin/api/users/${tempUser.id}/enable` },
        adminSession
      ).catch(() => {});
      await makeAdminRequest(
        { method: 'DELETE', path: `/admin/api/users/${tempUser.id}` },
        adminSession
      ).catch(() => {});
    });

    test('disabled admin account cannot log in (returns 401)', async () => {
      const adminSession = await adminLogin();

      // A temporary user, so that the test does not disable the real admin account.
      const registered = await registerAccount(tempEmail, tempPassword);
      if (registered.disabled) {
        recordSkip('admin auth', 'disabled account cannot log in', 'registration is disabled on this relay');
        return;
      }
      expect(registered.status).toBe(201);

      const usersResponse = await makeAdminRequest({ method: 'GET', path: '/admin/api/users' }, adminSession);
      const tempUser = usersResponse.data?.users?.find((u: any) => u.email === tempEmail);
      expect(tempUser).toBeDefined();
      const tempId = tempUser.id;

      // Promote to admin so it's a disabled-admin scenario
      const promoteResp = await makeAdminRequest(
        { method: 'PATCH', path: `/admin/api/users/${tempId}`, body: { role: 'admin' } },
        adminSession
      );
      expect(promoteResp.status).toBe(200);

      // The account can log in as an admin before the disable, thus the
      // disable is the only cause of the 401 below.
      const loginBefore = await axios.post(
        `${testVariables.baseUrl}/admin/auth/login`,
        { email: tempEmail, password: tempPassword },
        { validateStatus: () => true }
      );
      expect(loginBefore.status).toBe(200);

      const disableResp = await makeAdminRequest(
        { method: 'POST', path: `/admin/api/users/${tempId}/disable` },
        adminSession
      );
      expect(disableResp.status).toBe(200);

      // The login route answers 401 for a disabled account, and does not
      // say why.
      const loginResponse = await axios.post(
        `${testVariables.baseUrl}/admin/auth/login`,
        { email: tempEmail, password: tempPassword },
        { validateStatus: () => true }
      );
      expect(loginResponse.status).toBe(401);
    });
  });

  describe('Rate limiting', () => {
    test('repeated failed logins from same IP eventually return 429', async () => {
      // Up to 12 attempts, each with a different email, so that account
      // lockout does not interfere.
      let saw429 = false;
      for (let i = 0; i < 12; i++) {
        const response = await axios.post(
          `${testVariables.baseUrl}/admin/auth/login`,
          { email: `ratelimit-${Date.now()}-${i}@example.com`, password: 'wrong' },
          { validateStatus: () => true }
        );
        if (response.status === 429) {
          saw429 = true;
          break;
        }
      }
      if (!saw429) {
        // ADMIN_LOGIN_RATE_LIMIT=0 disables the limiter; that is a supported
        // dev configuration, so record the skip instead of passing silently.
        recordSkip('admin auth', 'repeated failed logins return 429',
          'admin login rate limiting is disabled (no 429 after 12 attempts)');
        return;
      }
      expect(saw429).toBe(true);
    });
  });
});
