/**
 * @description Auth endpoints: registration, login, user data, password management, Stripe
 * @endpoints POST /auth/register, POST /auth/login, GET /auth/user-data, GET /auth/export-data,
 *   POST /auth/change-password, POST /auth/regenerate-key, POST /auth/forgot-password,
 *   POST /auth/reset-password, GET /auth/validate-reset-token/:token,
 *   GET /api/subscriptions/status, POST /api/subscriptions/create-checkout-session
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { recordSkip, requirePrecondition, describeWhen } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables';
import { mayChangeAccountPassword } from '../../helpers/remoteRelay';
import * as path from 'path';

const capturedExamples: any[] = [];

// A throwaway account, so these tests never change the shared test user.
const throwawayEmail = `auth-test-${Date.now()}@example.com`;
let throwawayPassword = 'TestPassword1';
let throwawaySessionToken = '';

const userEmail = testVariables.userEmail;
const userPassword = testVariables.userPassword;
const scopedApiKey = testVariables.apiKey;

const hasUserCredentials = userEmail !== '' && userPassword !== '';

// Set when the relay refuses registration (DISABLE_REGISTRATION).
let registrationDisabled = false;

// Records the skip of the current test when the relay refuses registration.
function skipWithoutRegistration(): boolean {
  if (registrationDisabled) {
    recordSkip('auth', expect.getState().currentTestName ?? '(unnamed test)', 'registration is disabled on this relay');
  }
  return registrationDisabled;
}

// Set from the /api/subscriptions/status response.
let stripeEnabled = false;

describe('Auth Endpoints', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/auth-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} auth examples to ${outputPath}`);
  });

  describe('/auth/register', () => {
    test('creates a user and returns 201 with a session token', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/register`,
          host: [testVariables.baseUrl],
          path: ['auth', 'register'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: throwawayEmail,
            password: throwawayPassword
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/register');

      if (captured.response.status === 403 && /registration is disabled/i.test(String(captured.response.data?.error ?? ''))) {
        registrationDisabled = true;
        recordSkip('auth', 'registration-dependent tests', 'registration is disabled on this relay');
        return;
      }

      capturedExamples.push(captured);

      expect(captured.response.status).toBe(201);
      expect(captured.response.data).toHaveProperty('id');
      expect(captured.response.data).toHaveProperty('email', throwawayEmail);
      expect(captured.response.data).not.toHaveProperty('apiKey');
      expect(captured.response.data).toHaveProperty('subscriptionStatus', 'free');
      expect(captured.response.data).toHaveProperty('sessionToken');
      expect(captured.response.data).toHaveProperty('emailVerified');

      throwawaySessionToken = captured.response.data.sessionToken;

      // Reset the credentials once, so the tests below start from a known
      // state. The response holds no key: the master key is not a credential.
      await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/regenerate-key`, host: [testVariables.baseUrl], path: ['auth', 'regenerate-key'] },
        method: 'POST',
        header: [],
        body: { mode: 'raw', raw: JSON.stringify({ email: throwawayEmail, password: throwawayPassword }) },
      });

      // regenerate-key invalidates all sessions: log in again to get a fresh one
      const loginResponse = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/login`, host: [testVariables.baseUrl], path: ['auth', 'login'] },
        method: 'POST',
        header: [],
        body: { mode: 'raw', raw: JSON.stringify({ email: throwawayEmail, password: throwawayPassword }) },
      });
      throwawaySessionToken = loginResponse.data.sessionToken ?? throwawaySessionToken;

      setGlobalVariable('auth', 'throwawayEmail', throwawayEmail);
      setGlobalVariable('auth', 'throwawayPassword', throwawayPassword);
      setGlobalVariable('auth', 'throwawaySessionToken', throwawaySessionToken);
    });

    test('400 when the password is missing', async () => {
      if (skipWithoutRegistration()) return;

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/register`,
          host: [testVariables.baseUrl],
          path: ['auth', 'register'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ email: 'incomplete@example.com' })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/register (missing fields)');
      expect(captured.response.status).toBe(400);
      expect(captured.response.data).toHaveProperty('error');
    });

    test('400 for a password that is too short', async () => {
      if (skipWithoutRegistration()) return;

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/register`,
          host: [testVariables.baseUrl],
          path: ['auth', 'register'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ email: 'weak@example.com', password: 'short' })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/register (weak password)');
      expect(captured.response.status).toBe(400);
      expect(captured.response.data).toHaveProperty('error');
    });

    test('400 for a disposable email domain', async () => {
      if (skipWithoutRegistration()) return;

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/register`,
          host: [testVariables.baseUrl],
          path: ['auth', 'register'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ email: 'test@mailinator.com', password: 'TestPassword1' })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/register (disposable email)');
      expect(captured.response.status).toBe(400);
      expect(captured.response.data).toHaveProperty('error');
    });

    test('400 for a malformed email address', async () => {
      if (skipWithoutRegistration()) return;

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/register`,
          host: [testVariables.baseUrl],
          path: ['auth', 'register'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ email: 'notanemail', password: 'TestPassword1' })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/register (malformed email)');
      expect(captured.response.status).toBe(400);
      expect(captured.response.data).toHaveProperty('error');
    });

    test('409 for an email that is already registered', async () => {
      if (skipWithoutRegistration()) return;

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/register`,
          host: [testVariables.baseUrl],
          path: ['auth', 'register'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: throwawayEmail,
            password: throwawayPassword
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/register (duplicate)');
      expect(captured.response.status).toBe(409);
      expect(captured.response.data).toHaveProperty('error');
    });
  });

  describe('/auth/login', () => {
    const describeOrSkip = describeWhen(hasUserCredentials, 'Auth — user credential flows',
      'TEST_USER_EMAIL/PASSWORD not configured');

    describeOrSkip('with test user credentials', () => {
      test('valid credentials return a session token and no API key', async () => {
        // The login uses the throwaway account, which only a registration makes.
        if (skipWithoutRegistration()) return;
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `${testVariables.baseUrl}/auth/login`,
            host: [testVariables.baseUrl],
            path: ['auth', 'login'],
          },
          method: 'POST',
          header: [],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              // The throwaway account, not the suite's main user: the response
              // carries requestsThisMonth, and the main account's tally climbs
              // with everything the run has already done, so the captured
              // example changed on every run. A new account's count does not
              // depend on the rest of the run.
              email: throwawayEmail,
              password: throwawayPassword
            })
          }
        };

        const captured = await captureExample(requestConfig, {}, '/auth/login');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('id');
        expect(captured.response.data).toHaveProperty('email', throwawayEmail);
        expect(captured.response.data).toHaveProperty('sessionToken');
        expect(captured.response.data).toHaveProperty('sessionExpiresAt');
        expect(captured.response.data).toHaveProperty('emailVerified');
        expect(captured.response.data).toHaveProperty('role');
        expect(captured.response.data).toHaveProperty('requestsThisMonth');
        // The login response must not carry an API key: the plaintext never
        // leaves the relay.
        expect(captured.response.data).not.toHaveProperty('apiKey');
      });
    });

    test('wrong password returns 401', async () => {
      if (skipWithoutRegistration()) return;
      // The throwaway account is known to exist.
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/login`,
          host: [testVariables.baseUrl],
          path: ['auth', 'login'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: throwawayEmail,
            password: 'WrongPassword1'
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/login (wrong password)');
      expect(captured.response.status).toBe(401);
      expect(captured.response.data).toHaveProperty('error');
    });

    test('400 when the password is missing', async () => {
      if (skipWithoutRegistration()) return;
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/login`,
          host: [testVariables.baseUrl],
          path: ['auth', 'login'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ email: throwawayEmail })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/login (missing fields)');
      expect(captured.response.status).toBe(400);
      expect(captured.response.data).toHaveProperty('error');
    });
  });

  describe('/auth/user-data', () => {
    test('a valid session token returns the account, its limits and no API key', async () => {
      if (skipWithoutRegistration()) return;
      requirePrecondition(throwawaySessionToken, 'a session token from the registration test');

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/user-data`,
          host: [testVariables.baseUrl],
          path: ['auth', 'user-data'],
        },
        method: 'GET',
        header: [
          { key: 'Authorization', value: `Bearer ${throwawaySessionToken}` }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/user-data');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('id');
      expect(captured.response.data).toHaveProperty('email');
      expect(captured.response.data).toHaveProperty('emailVerified');
      expect(captured.response.data).toHaveProperty('role');
      expect(captured.response.data).toHaveProperty('requestsThisMonth');
      expect(captured.response.data).toHaveProperty('subscriptionStatus');
      expect(captured.response.data).toHaveProperty('limits');
      expect(captured.response.data.limits).toHaveProperty('monthlyLimit');
      expect(captured.response.data.limits).toHaveProperty('unlimitedMonthly');
      expect(captured.response.data).not.toHaveProperty('apiKey');
    });

    test('an unknown session token returns 401', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/user-data`,
          host: [testVariables.baseUrl],
          path: ['auth', 'user-data'],
        },
        method: 'GET',
        header: [
          { key: 'Authorization', value: 'Bearer invalid-token-that-does-not-exist' }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/user-data (invalid token)');
      expect(captured.response.status).toBe(401);
    });

    test('a missing Authorization header returns 401', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/user-data`,
          host: [testVariables.baseUrl],
          path: ['auth', 'user-data'],
        },
        method: 'GET',
        header: []
      };

      const captured = await captureExample(requestConfig, {}, '/auth/user-data (no auth)');
      expect(captured.response.status).toBe(401);
    });
  });

  describe('/auth/export-data', () => {
    test('a valid session token returns the full account export', async () => {
      if (skipWithoutRegistration()) return;
      requirePrecondition(throwawaySessionToken, 'a session token from the registration test');

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/export-data`,
          host: [testVariables.baseUrl],
          path: ['auth', 'export-data'],
        },
        method: 'GET',
        header: [
          { key: 'Authorization', value: `Bearer ${throwawaySessionToken}` }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/export-data');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('exportDate');
      expect(captured.response.data).toHaveProperty('user');
      expect(captured.response.data).toHaveProperty('subscription');
      expect(captured.response.data).toHaveProperty('usage');
      expect(captured.response.data).toHaveProperty('apiAccess');
      expect(captured.response.data).toHaveProperty('scopedKeys');
    });

    test('a missing Authorization header returns 401', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/export-data`,
          host: [testVariables.baseUrl],
          path: ['auth', 'export-data'],
        },
        method: 'GET',
        header: []
      };

      const captured = await captureExample(requestConfig, {}, '/auth/export-data (no key)');
      expect(captured.response.status).toBe(401);
    });
  });

  // These tests change the password of the account in .env.test and then put
  // it back. On a remote relay that account is shared, thus a failed restore
  // locks everyone out. TEST_ALLOW_PASSWORD_CHANGE=true permits the change for
  // an account that is nobody else's.
  const mayChangePassword = mayChangeAccountPassword();
  const describeChangePassword = describeWhen(hasUserCredentials && mayChangePassword,
    'Auth — change password',
    !hasUserCredentials
      ? 'TEST_USER_EMAIL/PASSWORD not configured'
      : 'the relay is remote, so the account is shared — set TEST_ALLOW_PASSWORD_CHANGE=true to run this');

  describeChangePassword('/auth/change-password', () => {
    const newPassword = 'ChangedPassword2';
    let changePasswordSessionToken = '';
    // A session of the same account that does NOT make the change. A password
    // change must end it while the caller's own session stays usable.
    let bystanderSessionToken = '';

    const probeSession = async (token: string): Promise<number> => {
      const response = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/user-data`, host: [testVariables.baseUrl], path: ['auth', 'user-data'] },
        method: 'GET',
        header: [{ key: 'Authorization', value: `Bearer ${token}` }],
      });
      return response.status;
    };

    beforeAll(async () => {
      bystanderSessionToken = testVariables.sessionToken;
      const loginResponse = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/login`, host: [testVariables.baseUrl], path: ['auth', 'login'] },
        method: 'POST',
        header: [],
        body: { mode: 'raw', raw: JSON.stringify({ email: userEmail, password: userPassword }) },
      });
      if (loginResponse.status === 200) {
        changePasswordSessionToken = loginResponse.data.sessionToken as string;
      }
    });

    afterAll(async () => {
      // Only the caller's session survived the changes above. Later suites read
      // this token from the shared store, so mint a new one.
      const relogin = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/login`, host: [testVariables.baseUrl], path: ['auth', 'login'] },
        method: 'POST',
        header: [],
        body: { mode: 'raw', raw: JSON.stringify({ email: userEmail, password: userPassword }) },
      });
      if (relogin.status === 200 && relogin.data?.sessionToken) {
        setVariable('sessionToken', relogin.data.sessionToken as string);
        setGlobalVariable('account', 'sessionToken', relogin.data.sessionToken as string);
      }
    });

    test('changes the password, keeps the caller session and ends the others', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/change-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'change-password'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: `Bearer ${changePasswordSessionToken}` }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            currentPassword: userPassword,
            newPassword: newPassword
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/change-password');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('message');

      // The session that made the change keeps working.
      expect(await probeSession(changePasswordSessionToken)).toBe(200);
      // Every other session of the account ends.
      if (bystanderSessionToken && bystanderSessionToken !== changePasswordSessionToken) {
        expect(await probeSession(bystanderSessionToken)).toBe(401);
      }
    });

    test('POST /auth/login accepts the new password', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/login`,
          host: [testVariables.baseUrl],
          path: ['auth', 'login'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: userEmail,
            password: newPassword
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/login (new password)');
      expect(captured.response.status).toBe(200);
    });

    test('restores the original password', async () => {
      // Re-login since the password changed: the old session can be invalid now
      const reLoginResponse = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/login`, host: [testVariables.baseUrl], path: ['auth', 'login'] },
        method: 'POST',
        header: [],
        body: { mode: 'raw', raw: JSON.stringify({ email: userEmail, password: newPassword }) },
      });
      const restoreSessionToken = reLoginResponse.status === 200 ? (reLoginResponse.data.sessionToken as string) : changePasswordSessionToken;
      // The change below ends every other session, this one included. The later
      // tests must send the session that survives.
      changePasswordSessionToken = restoreSessionToken;

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/change-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'change-password'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: `Bearer ${restoreSessionToken}` }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            currentPassword: newPassword,
            newPassword: userPassword
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/change-password (restore)');
      expect(captured.response.status).toBe(200);
    });

    test('a wrong current password returns 401', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/change-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'change-password'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: `Bearer ${changePasswordSessionToken}` }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            currentPassword: 'WrongCurrent1',
            newPassword: 'NewPassword1'
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/change-password (wrong current)');
      expect(captured.response.status).toBe(401);
    });

    test('400 for a new password that is too short', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/change-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'change-password'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: `Bearer ${changePasswordSessionToken}` }
        ],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            currentPassword: userPassword,
            newPassword: 'weak'
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/change-password (weak password)');
      expect(captured.response.status).toBe(400);
    });
  });

  describe('/auth/regenerate-key', () => {
    test('rotates the key, ends every session and returns no key', async () => {
      if (skipWithoutRegistration()) return;
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/regenerate-key`,
          host: [testVariables.baseUrl],
          path: ['auth', 'regenerate-key'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: throwawayEmail,
            password: throwawayPassword
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/regenerate-key');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      // The master key is not a credential, thus the response never holds one.
      expect(captured.response.data).not.toHaveProperty('apiKey');
      expect(captured.response.data).toHaveProperty('success', true);

      // regenerate-key deletes every session, thus the old one must fail.
      const verifyOldSession: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/export-data`,
          host: [testVariables.baseUrl],
          path: ['auth', 'export-data'],
        },
        method: 'GET',
        header: [
          { key: 'Authorization', value: `Bearer ${throwawaySessionToken}` }
        ]
      };
      const verifyOld = await captureExample(verifyOldSession, {}, '/auth/export-data (old session)');
      expect(verifyOld.response.status).toBe(401);

      const reloginRes = await makeRequest({
        url: { raw: `${testVariables.baseUrl}/auth/login`, host: [testVariables.baseUrl], path: ['auth', 'login'] },
        method: 'POST',
        header: [],
        body: { mode: 'raw', raw: JSON.stringify({ email: throwawayEmail, password: throwawayPassword }) },
      });
      throwawaySessionToken = reloginRes.data?.sessionToken ?? throwawaySessionToken;
      setGlobalVariable('auth', 'throwawaySessionToken', throwawaySessionToken);

      const verifyNewConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/export-data`,
          host: [testVariables.baseUrl],
          path: ['auth', 'export-data'],
        },
        method: 'GET',
        header: [
          { key: 'Authorization', value: `Bearer ${throwawaySessionToken}` }
        ]
      };
      const verifyNew = await captureExample(verifyNewConfig, {}, '/auth/export-data (new session)');
      expect(verifyNew.response.status).toBe(200);
    });

    test('a wrong password returns 401', async () => {
      if (skipWithoutRegistration()) return;
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/regenerate-key`,
          host: [testVariables.baseUrl],
          path: ['auth', 'regenerate-key'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: throwawayEmail,
            password: 'WrongPassword1'
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/regenerate-key (wrong password)');
      expect(captured.response.status).toBe(401);
    });

    test('400 when the password is missing', async () => {
      if (skipWithoutRegistration()) return;
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/regenerate-key`,
          host: [testVariables.baseUrl],
          path: ['auth', 'regenerate-key'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ email: throwawayEmail })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/regenerate-key (missing fields)');
      expect(captured.response.status).toBe(400);
    });
  });

  let resetToken = '';
  let resetTokenAvailable = false;

  describe('/auth/forgot-password', () => {
    test('a known email returns 200 with a message', async () => {
      if (skipWithoutRegistration()) return;
      // The throwaway address keeps the mail off a real inbox.
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/forgot-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'forgot-password'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ email: throwawayEmail })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/forgot-password');

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('message');

      // The server returns the raw token only when RETURN_RESET_TOKEN=true.
      if (captured.response.data.token) {
        resetToken = captured.response.data.token;
        resetTokenAvailable = true;
        console.log('Reset token available — full password reset flow will be tested');
      } else {
        console.log('RETURN_RESET_TOKEN not enabled on server — only error paths will be tested');
      }

      // Strip test-only token field before capturing for docs
      const docCapture = { ...captured, response: { ...captured.response, data: { ...captured.response.data } } };
      delete docCapture.response.data.token;
      capturedExamples.push(docCapture);
    });

    test('an unknown email returns the same 200 message and no token', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/forgot-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'forgot-password'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({ email: 'nonexistent@example.com' })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/forgot-password (nonexistent)');
      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('message');
      // No user, thus no token, even with RETURN_RESET_TOKEN set.
      expect(captured.response.data.token).toBeUndefined();
    });

    test('400 when the email is missing', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/forgot-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'forgot-password'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({})
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/forgot-password (missing email)');
      expect(captured.response.status).toBe(400);
    });
  });

  describe('/auth/validate-reset-token', () => {
    test('an unknown token returns valid:false', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/validate-reset-token/invalidtoken123456`,
          host: [testVariables.baseUrl],
          path: ['auth', 'validate-reset-token', 'invalidtoken123456'],
        },
        method: 'GET',
        header: []
      };

      const captured = await captureExample(requestConfig, {}, '/auth/validate-reset-token/:token (invalid)');
      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('valid', false);
    });

    test('a live token returns valid:true', async () => {
      if (!resetTokenAvailable) {
        recordSkip('auth', 'password reset token flow', 'RETURN_RESET_TOKEN not enabled on this relay');
        return;
      }

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/validate-reset-token/${resetToken}`,
          host: [testVariables.baseUrl],
          path: ['auth', 'validate-reset-token', resetToken],
        },
        method: 'GET',
        header: []
      };

      const captured = await captureExample(requestConfig, {}, '/auth/validate-reset-token/:token');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('valid', true);
    });
  });

  describe('/auth/reset-password', () => {
    test('an unknown token returns 400', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/reset-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'reset-password'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            token: 'invalidtoken123456',
            password: 'NewValidPassword1'
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/reset-password (invalid token)');
      expect(captured.response.status).toBe(400);
      expect(captured.response.data).toHaveProperty('error');
    });

    test('a valid token sets the new password', async () => {
      if (!resetTokenAvailable) {
        recordSkip('auth', 'password reset token flow', 'RETURN_RESET_TOKEN not enabled on this relay');
        return;
      }

      const newResetPassword = 'ResetPassword1';
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/reset-password`,
          host: [testVariables.baseUrl],
          path: ['auth', 'reset-password'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            token: resetToken,
            password: newResetPassword
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/reset-password');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('message');

      // The later tests and the cleanup use this password.
      throwawayPassword = newResetPassword;
      setGlobalVariable('auth', 'throwawayPassword', newResetPassword);
    });

    test('POST /auth/login accepts the password the reset set', async () => {
      if (!resetTokenAvailable) {
        recordSkip('auth', 'password reset token flow', 'RETURN_RESET_TOKEN not enabled on this relay');
        return;
      }

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/login`,
          host: [testVariables.baseUrl],
          path: ['auth', 'login'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: throwawayEmail,
            password: 'ResetPassword1'
          })
        }
      };

      const captured = await captureExample(requestConfig, {}, '/auth/login (after reset)');
      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('sessionToken');

      // A reset ends every session. Later suites read this token from the
      // shared store, thus the fresh one must replace it.
      throwawaySessionToken = captured.response.data.sessionToken ?? throwawaySessionToken;
      setGlobalVariable('auth', 'throwawaySessionToken', throwawaySessionToken);
    });

    test('GET /auth/validate-reset-token/:token returns valid:false once the token is used', async () => {
      if (!resetTokenAvailable) {
        recordSkip('auth', 'password reset token flow', 'RETURN_RESET_TOKEN not enabled on this relay');
        return;
      }

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/validate-reset-token/${resetToken}`,
          host: [testVariables.baseUrl],
          path: ['auth', 'validate-reset-token', resetToken],
        },
        method: 'GET',
        header: []
      };

      const captured = await captureExample(requestConfig, {}, '/auth/validate-reset-token/:token (used)');
      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('valid', false);
    });
  });

  describe('/auth/logout', () => {
    test('a valid session token returns success:true', async () => {
      if (skipWithoutRegistration()) return;

      const loginConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/login`,
          host: [testVariables.baseUrl],
          path: ['auth', 'login'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: throwawayEmail,
            password: getGlobalVariable('auth', 'throwawayPassword', throwawayPassword),
          })
        }
      };

      const loginCaptured = await captureExample(loginConfig, {}, '/auth/login (for logout test)');
      if (loginCaptured.response.status !== 200) {
        requirePrecondition(false, 'a successful login before the logout test');
        return;
      }

      const sessionToken = loginCaptured.response.data.sessionToken;
      expect(sessionToken).toBeTruthy();

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/logout`,
          host: [testVariables.baseUrl],
          path: ['auth', 'logout'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: `Bearer ${sessionToken}` }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/logout');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('success', true);
    });

    test('a missing Bearer token returns 401', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/logout`,
          host: [testVariables.baseUrl],
          path: ['auth', 'logout'],
        },
        method: 'POST',
        header: []
      };

      const captured = await captureExample(requestConfig, {}, '/auth/logout (no token)');
      expect(captured.response.status).toBe(401);
    });

    test('an unknown Bearer token returns 401', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/logout`,
          host: [testVariables.baseUrl],
          path: ['auth', 'logout'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: 'Bearer invalidtoken123456' }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/logout (invalid token)');
      expect(captured.response.status).toBe(401);
    });
  });

  describe('/auth/resend-verification', () => {
    test('a missing Authorization header returns 401', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/resend-verification`,
          host: [testVariables.baseUrl],
          path: ['auth', 'resend-verification'],
        },
        method: 'POST',
        header: []
      };

      const captured = await captureExample(requestConfig, {}, '/auth/resend-verification (no key)');
      expect(captured.response.status).toBe(401);
    });

    test('a valid session returns 200 with a message', async () => {
      if (skipWithoutRegistration()) return;

      // regenerate-key above deleted every session, thus this needs a new login.
      const loginConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/login`,
          host: [testVariables.baseUrl],
          path: ['auth', 'login'],
        },
        method: 'POST',
        header: [],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            email: throwawayEmail,
            password: getGlobalVariable('auth', 'throwawayPassword', throwawayPassword),
          })
        }
      };

      const loginCaptured = await captureExample(loginConfig, {}, '/auth/login (for resend-verification test)');
      if (loginCaptured.response.status !== 200) {
        requirePrecondition(false, 'a successful login before the resend-verification test');
        return;
      }
      const freshSessionToken = loginCaptured.response.data.sessionToken;

      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/auth/resend-verification`,
          host: [testVariables.baseUrl],
          path: ['auth', 'resend-verification'],
        },
        method: 'POST',
        header: [
          { key: 'Authorization', value: `Bearer ${freshSessionToken}` }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/auth/resend-verification');

      // Without SMTP, registration marks the account as verified. With SMTP, the
      // relay sends the mail in the background. Both give 200.
      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('message');
      capturedExamples.push(captured);
    });
  });

  describe('Stripe Subscriptions', () => {
    test('GET /api/subscriptions/status returns the subscription status', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/api/subscriptions/status`,
          host: [testVariables.baseUrl],
          path: ['api', 'subscriptions', 'status'],
        },
        method: 'GET',
        header: [
          { key: 'x-api-key', value: scopedApiKey }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/api/subscriptions/status');
      capturedExamples.push(captured);

      expect(captured.response.status).toBe(200);
      expect(captured.response.data).toHaveProperty('subscriptionStatus');

      // A "disabled" message means Stripe is off on this relay.
      stripeEnabled = !captured.response.data.message?.includes('disabled');
    });

    test('POST /api/subscriptions/create-checkout-session returns a checkout URL when Stripe is on', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/api/subscriptions/create-checkout-session`,
          host: [testVariables.baseUrl],
          path: ['api', 'subscriptions', 'create-checkout-session'],
        },
        method: 'POST',
        header: [
          { key: 'x-api-key', value: scopedApiKey }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/api/subscriptions/create-checkout-session');

      if (stripeEnabled) {
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('url');
      } else {
        // Stripe off: either 503, or 200 with a disabled message.
        expect([200, 503]).toContain(captured.response.status);
      }
    });

    test('POST /api/subscriptions/create-portal-session returns 200 or 503', async () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: `${testVariables.baseUrl}/api/subscriptions/create-portal-session`,
          host: [testVariables.baseUrl],
          path: ['api', 'subscriptions', 'create-portal-session'],
        },
        method: 'POST',
        header: [
          { key: 'x-api-key', value: scopedApiKey }
        ]
      };

      const captured = await captureExample(requestConfig, {}, '/api/subscriptions/create-portal-session');

      if (stripeEnabled) {
        // The portal URL is optional, thus 503 is a valid answer.
        expect([200, 503]).toContain(captured.response.status);
      } else {
        expect([200, 503]).toContain(captured.response.status);
      }
    });
  });
});
