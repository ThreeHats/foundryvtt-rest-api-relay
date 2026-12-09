/**
 * @description Cleanup: deletes the throwaway auth user and the main test
 * account, and checks the rules that guard account deletion.
 * @endpoints DELETE /auth/account, POST /auth/login
 */

import { describeWhen } from '../../helpers/skips';
import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { captureExample, appendExamples } from '../../helpers/captureExample';
import { getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

const capturedExamples: any[] = [];

// auth-endpoints.test.ts sets these throwaway credentials.
const throwawayEmail = getGlobalVariable('auth', 'throwawayEmail', '');
const throwawayPassword = getGlobalVariable('auth', 'throwawayPassword', '');
const throwawaySessionToken = getGlobalVariable('auth', 'throwawaySessionToken', '');

// register-account.test.ts sets these in ephemeral mode.
const mainAccountRegistered = getGlobalVariable('account', 'registered', false);
const mainAccountEmail = getGlobalVariable('account', 'email', '');
const mainAccountPassword = getGlobalVariable('account', 'password', '');
const mainAccountSessionToken = getGlobalVariable('account', 'sessionToken', '');

const hasThrowawayUser = throwawayEmail !== '' && throwawayPassword !== '' && throwawaySessionToken !== '';
const describeOrSkip = describeWhen(hasThrowawayUser, 'Auth Cleanup — Account Deletion',
  'no throwaway user was registered earlier in the run');

describeOrSkip('Auth Cleanup — Account Deletion', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/auth-examples.json');
      appendExamples(capturedExamples, outputPath);
      console.log(`\nAppended ${capturedExamples.length} auth-cleanup examples to ${outputPath}`);
    }
  });

  test('DELETE /auth/account returns 400 for a wrong confirmation email', async () => {
    const requestConfig: ApiRequestConfig = {
      url: {
        raw: `${testVariables.baseUrl}/auth/account`,
        host: [testVariables.baseUrl],
        path: ['auth', 'account'],
      },
      method: 'DELETE',
      header: [
        { key: 'Authorization', value: `Bearer ${throwawaySessionToken}` }
      ],
      body: {
        mode: 'raw',
        raw: JSON.stringify({
          confirmEmail: 'wrong@example.com',
          password: throwawayPassword
        })
      }
    };

    const captured = await captureExample(requestConfig, {}, '/auth/account (wrong email)');
    expect(captured.response.status).toBe(400);
  });

  test('DELETE /auth/account returns 401 for a wrong password', async () => {
    const requestConfig: ApiRequestConfig = {
      url: {
        raw: `${testVariables.baseUrl}/auth/account`,
        host: [testVariables.baseUrl],
        path: ['auth', 'account'],
      },
      method: 'DELETE',
      header: [
        { key: 'Authorization', value: `Bearer ${throwawaySessionToken}` }
      ],
      body: {
        mode: 'raw',
        raw: JSON.stringify({
          confirmEmail: throwawayEmail,
          password: 'WrongPassword1'
        })
      }
    };

    const captured = await captureExample(requestConfig, {}, '/auth/account (wrong password)');
    expect(captured.response.status).toBe(401);
  });

  test('DELETE /auth/account deletes the throwaway account', async () => {
    const requestConfig: ApiRequestConfig = {
      url: {
        raw: `${testVariables.baseUrl}/auth/account`,
        host: [testVariables.baseUrl],
        path: ['auth', 'account'],
      },
      method: 'DELETE',
      header: [
        { key: 'Authorization', value: `Bearer ${throwawaySessionToken}` }
      ],
      body: {
        mode: 'raw',
        raw: JSON.stringify({
          confirmEmail: throwawayEmail,
          password: throwawayPassword
        })
      }
    };

    const captured = await captureExample(requestConfig, {}, '/auth/account');
    capturedExamples.push(captured);

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('success', true);
    expect(captured.response.data).toHaveProperty('message');
  });

  test('POST /auth/login returns 401 for the deleted throwaway account', async () => {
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
          password: throwawayPassword
        })
      }
    };

    const captured = await captureExample(requestConfig, {}, '/auth/login (deleted user)');
    expect(captured.response.status).toBe(401);
  });
});

// Ephemeral mode only: a pre-provisioned TEST_API_KEY account stays.
const describeMainCleanup = describeWhen(mainAccountRegistered, 'Auth Cleanup — Main Test Account Deletion',
  'using a pre-provisioned TEST_API_KEY account, so there is nothing to delete');

describeMainCleanup('Auth Cleanup — Main Test Account Deletion', () => {
  test('DELETE /auth/account deletes the main test account', async () => {
    const requestConfig: ApiRequestConfig = {
      url: {
        raw: `${testVariables.baseUrl}/auth/account`,
        host: [testVariables.baseUrl],
        path: ['auth', 'account'],
      },
      method: 'DELETE',
      header: [{ key: 'Authorization', value: `Bearer ${mainAccountSessionToken}` }],
      body: {
        mode: 'raw',
        raw: JSON.stringify({
          confirmEmail: mainAccountEmail,
          password: mainAccountPassword
        })
      }
    };

    const captured = await captureExample(requestConfig, {}, '/auth/account (main test account)');
    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('success', true);
  });

  test('POST /auth/login returns 401 for the deleted main account', async () => {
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
          email: mainAccountEmail,
          password: mainAccountPassword
        })
      }
    };

    const captured = await captureExample(requestConfig, {}, '/auth/login (deleted main account)');
    expect(captured.response.status).toBe(401);
  });
});
