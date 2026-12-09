/**
 * @description Email verification: the registration response and the /auth/verify token check
 * @endpoints POST /auth/register, GET /auth/verify, POST /auth/resend-verification
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { recordSkip } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import * as path from 'path';

const capturedExamples: any[] = [];

describe('Email Verification', () => {
  const testEmail = `verify-test-${Date.now()}@example.com`;
  const testPassword = 'TestPassword123!';
  let registeredSessionToken = '';
  let registrationDisabled = false;

  afterAll(async () => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/account-security-examples.json');
      saveExamples(capturedExamples, outputPath);
      console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
    }

    // /auth/register returns a sessionToken (never an API key), and
    // DELETE /auth/account authenticates with that Bearer token.
    if (!registrationDisabled && registeredSessionToken) {
      const config: ApiRequestConfig = {
        url: { raw: '{{baseUrl}}/auth/account', host: ['{{baseUrl}}'], path: ['auth', 'account'] },
        method: 'DELETE',
        header: [{ key: 'Authorization', value: `Bearer ${registeredSessionToken}` }],
        body: { mode: 'raw', raw: JSON.stringify({ confirmEmail: testEmail, password: testPassword }) },
      };
      const resp = await makeRequest(replaceVariables(config, testVariables)).catch(() => null);
      if (!resp || resp.status !== 200) {
        console.warn(`Cleanup of ${testEmail} failed (status ${resp?.status ?? 'n/a'}) — the account leaks.`);
      }
    }
  });

  test('POST /auth/register returns user with emailVerified field', async () => {
    const requestConfig: ApiRequestConfig = {
      url: { raw: '{{baseUrl}}/auth/register', host: ['{{baseUrl}}'], path: ['auth', 'register'] },
      method: 'POST',
      body: { mode: 'raw', raw: JSON.stringify({ email: testEmail, password: testPassword }) },
    };

    const captured = await captureExample(requestConfig, testVariables, '/auth/register - with email verification');

    if (captured.response.status === 403 && /registration is disabled/i.test(String(captured.response.data?.error ?? ''))) {
      registrationDisabled = true;
      recordSkip('account security', 'email verification', 'registration is disabled on this relay');
      return;
    }

    expect(captured.response.status).toBe(201);
    expect(captured.response.data).toHaveProperty('emailVerified');
    expect(captured.response.data).toHaveProperty('sessionToken');
    registeredSessionToken = captured.response.data.sessionToken;

    if (captured.response.status < 400) {
      capturedExamples.push(captured);
    }
  });

  test('GET /auth/verify rejects an unknown token with 400', async () => {
    if (registrationDisabled) {
      recordSkip('account security', 'unknown verification token', 'registration is disabled on this relay');
      return;
    }

    const requestConfig: ApiRequestConfig = {
      url: {
        raw: '{{baseUrl}}/auth/verify',
        host: ['{{baseUrl}}'],
        path: ['auth', 'verify'],
        query: [{ key: 'token', value: 'invalid-token-abc123' }],
      },
      method: 'GET',
    };

    const captured = await captureExample(requestConfig, testVariables, '/auth/verify - invalid token');

    // The response is an HTML page, not JSON.
    expect(captured.response.status).toBe(400);
  });
});
