/**
 * Session-token helper for suites that hit session-only /auth routes
 * (connection tokens, credentials, notifications, key requests, scoped keys).
 *
 * Ephemeral mode: register-account.test.ts stores a sessionToken in
 * .global-vars.json and testVariables picks it up automatically.
 *
 * Pre-provisioned mode (TEST_API_KEY set): there is no registered account, so
 * we log in once with TEST_USER_EMAIL / TEST_USER_PASSWORD and persist the
 * token to the global-vars store so every later test file reuses it instead
 * of logging in again (which would pressure the auth rate limit).
 */
import { testVariables, setVariable } from './testVariables';
import { makeRequest } from './apiRequest';
import { setGlobalVariable } from './globalVariables';

/**
 * Ensure testVariables.sessionToken is populated, logging in if necessary.
 * Call from a beforeAll in any suite that sends `Bearer {{sessionToken}}`.
 * Throws with an actionable message when no credentials are available.
 */
export async function ensureSessionToken(): Promise<string> {
  if (testVariables.sessionToken) {
    return testVariables.sessionToken;
  }

  if (!testVariables.userEmail || !testVariables.userPassword) {
    throw new Error(
      'No session token available: set TEST_USER_EMAIL and TEST_USER_PASSWORD in .env.test ' +
      '(pre-provisioned mode) so session-only /auth tests can log in.'
    );
  }

  const response = await makeRequest({
    url: {
      raw: `${testVariables.baseUrl}/auth/login`,
      host: [testVariables.baseUrl],
      path: ['auth', 'login'],
    },
    method: 'POST',
    header: [],
    body: {
      mode: 'raw',
      raw: JSON.stringify({ email: testVariables.userEmail, password: testVariables.userPassword }),
    },
  });

  if (response.status !== 200 || !response.data?.sessionToken) {
    throw new Error(
      `Login for session-only tests failed: ${response.status} ` +
      `${JSON.stringify(response.data ?? {}).slice(0, 200)}`
    );
  }

  const token = response.data.sessionToken as string;
  // Current file sees it via {{sessionToken}} substitution immediately…
  setVariable('sessionToken', token);
  // …and later test files pick it up at load through readRegisteredAccount().
  setGlobalVariable('account', 'sessionToken', token);
  return token;
}

export interface RegisterResult {
  status: number;
  data: any;
  /** True only for the relay's explicit "registration is disabled" refusal. */
  disabled: boolean;
  sessionToken: string;
}

/**
 * POST /auth/register. Only the 403 "Registration is disabled" answer sets
 * `disabled`: a 500 or a 400 is a failure, not a relay configuration.
 */
export async function registerAccount(email: string, password: string): Promise<RegisterResult> {
  const response = await makeRequest({
    url: { raw: `${testVariables.baseUrl}/auth/register`, host: [testVariables.baseUrl], path: ['auth', 'register'] },
    method: 'POST',
    header: [{ key: 'Content-Type', value: 'application/json', type: 'text' }],
    body: { mode: 'raw', raw: JSON.stringify({ email, password }) },
  });
  return {
    status: response.status,
    data: response.data,
    disabled: response.status === 403 && /registration is disabled/i.test(String(response.data?.error ?? '')),
    sessionToken: response.data?.sessionToken ?? '',
  };
}

/** DELETE /auth/account for an account that a suite registered. Returns the status. */
export async function deleteAccount(sessionToken: string, email: string, password: string): Promise<number> {
  const response = await makeRequest({
    url: { raw: `${testVariables.baseUrl}/auth/account`, host: [testVariables.baseUrl], path: ['auth', 'account'] },
    method: 'DELETE',
    header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
    body: { mode: 'raw', raw: JSON.stringify({ confirmEmail: email, password }) },
  }).catch(() => null);
  return response?.status ?? 0;
}
