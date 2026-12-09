/**
 * @description Register the test account for this run.
 *
 * With TEST_API_KEY set, this file uses that pre-provisioned account and
 * registers nothing. Without it, this file registers a new account, creates a
 * fully-scoped API key, and writes the credentials to .global-vars.json. Later
 * test files read them through testVariables. auth-cleanup.test.ts deletes the
 * account at the end of the run.
 */

import { describe, test, expect } from '@jest/globals';
import { recordSkip } from '../../helpers/skips';
import { makeRequest } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { setGlobalVariable } from '../../helpers/globalVariables';
import { ALL_SCOPES } from '../../helpers/scopes';


describe('Account Setup', () => {
  test('setup - register the account and a fully-scoped API key', async () => {
    if (process.env.TEST_API_KEY) {
      // Pre-provisioned mode: nothing to register, nothing to clean up.
      setGlobalVariable('account', 'registered', false);
      recordSkip('lifecycle', 'register account', 'using a pre-provisioned TEST_API_KEY');
      return;
    }

    const email = `relay-test-${Date.now()}@example.com`;
    const password = 'TestPassword123!';

    const response = await makeRequest({
      url: {
        raw: `${testVariables.baseUrl}/auth/register`,
        host: [testVariables.baseUrl],
        path: ['auth', 'register'],
      },
      method: 'POST',
      header: [],
      body: { mode: 'raw', raw: JSON.stringify({ email, password }) },
    });

    if (response.status === 403) {
      throw new Error(
        'Registration is disabled on this server. ' +
        'Set TEST_API_KEY in .env.test to use a pre-provisioned account.'
      );
    }

    expect(response.status).toBe(201);
    expect(response.data).toHaveProperty('sessionToken');

    const sessionToken = response.data.sessionToken as string;

    const keyResponse = await makeRequest({
      url: {
        raw: `${testVariables.baseUrl}/auth/api-keys`,
        host: [testVariables.baseUrl],
        path: ['auth', 'api-keys'],
      },
      method: 'POST',
      header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
      body: {
        mode: 'raw',
        raw: JSON.stringify({ name: 'Test Key (all scopes)', scopes: ALL_SCOPES }),
      },
    });

    expect(keyResponse.status).toBe(201);
    const apiKey = keyResponse.data.key as string;

    // testVariables.ts reads these as a fallback, thus every later test file
    // uses this account.
    setGlobalVariable('account', 'apiKey', apiKey);
    setGlobalVariable('account', 'sessionToken', sessionToken);
    setGlobalVariable('account', 'email', email);
    setGlobalVariable('account', 'password', password);
    setGlobalVariable('account', 'registered', true);
  });
});
