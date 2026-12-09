/**
 * @description The app-initiated key request flow: device, web, denial and validation
 * @endpoints POST /auth/key-request, GET /auth/key-request/:code/status,
 *   GET /auth/key-request/:code, POST /auth/key-request/:code/approve,
 *   POST /auth/key-request/:code/deny, POST /auth/key-request/exchange
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { ensureSessionToken } from '../../helpers/sessionAuth';
import { requirePrecondition } from '../../helpers/skips';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import * as path from 'path';

const capturedExamples: any[] = [];

const keysToCleanup: string[] = [];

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

function noAuthConfig(method: string, urlPath: string, body?: any): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}${urlPath}`,
      host: ['{{baseUrl}}'],
      path: urlPath.split('/').filter(Boolean),
    },
    method: method as any,
    body: body ? { mode: 'raw', raw: JSON.stringify(body) } : undefined,
  };
}

// Module-level teardown: runs after ALL describe blocks so every describe
// has a chance to push examples before the file is written.
afterAll(async () => {
  if (capturedExamples.length > 0) {
    const outputPath = path.join(__dirname, '../../../docs/examples/key-request-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  }

  for (const id of keysToCleanup) {
    await makeRequest(replaceVariables(authConfig('DELETE', `/auth/api-keys/${id}`), testVariables)).catch(() => {});
  }
});

// Session-only routes need a Bearer token; in pre-provisioned mode this logs
// in with TEST_USER_EMAIL/PASSWORD once and caches it for the whole run.
beforeAll(async () => {
  await ensureSessionToken();
});

describe('Device Flow', () => {
  let requestCode = '';

  test('POST /auth/key-request creates pending request with code', async () => {
    const captured = await captureExample(
      noAuthConfig('POST', '/auth/key-request', {
        appName: 'Test Discord Bot',
        appDescription: 'A test integration',
        scopes: ['entity:read', 'roll:read', 'chat:read'],
      }),
      testVariables,
      '/auth/key-request - Create key request'
    );

    expect(captured.response.status).toBe(201);
    expect(captured.response.data).toHaveProperty('code');
    // The key-request code is 8 characters over a 32-character alphabet
    // (about 40 bits). The pairing code from POST /auth/connection-tokens is
    // a different code, with 6 characters.
    expect(captured.response.data.code).toHaveLength(8);
    expect(captured.response.data).toHaveProperty('approvalUrl');
    expect(captured.response.data).toHaveProperty('expiresIn');

    // Self-host regression guard: the approval link must point back at THIS
    // relay (derived from the request host), never the public frontend default.
    const approvalUrl: string = captured.response.data.approvalUrl;
    expect(approvalUrl).toContain(`/approve/${captured.response.data.code}`);
    expect(approvalUrl).not.toContain('foundryrestapi.com');

    requestCode = captured.response.data.code;

    capturedExamples.push(captured);
  });

  test('GET /auth/key-request/:code/status returns "pending" before approval', async () => {
    requirePrecondition(requestCode, 'the request code that the first test makes');

    const captured = await captureExample(
      noAuthConfig('GET', `/auth/key-request/${requestCode}/status`),
      testVariables,
      '/auth/key-request/:code/status - Poll status (pending)'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('status', 'pending');
    // Not pushed to capturedExamples: the approved response is more useful for docs
  });

  test('GET /auth/key-request/:code returns details (authenticated)', async () => {
    requirePrecondition(requestCode, 'the request code that the first test makes');

    const captured = await captureExample(
      authConfig('GET', `/auth/key-request/${requestCode}`),
      testVariables,
      '/auth/key-request/:code - Get request details'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('appName', 'Test Discord Bot');
    expect(captured.response.data).toHaveProperty('requestedScopes');
    expect(captured.response.data.requestedScopes).toContain('entity:read');

    capturedExamples.push(captured);
  });

  test('POST /auth/key-request/:code/approve creates scoped key', async () => {
    requirePrecondition(requestCode, 'the request code that the first test makes');

    const captured = await captureExample(
      authConfig('POST', `/auth/key-request/${requestCode}/approve`, {
        scopes: ['entity:read', 'roll:read'], // Remove chat:read
      }),
      testVariables,
      '/auth/key-request/:code/approve - Approve request'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('success', true);
    expect(captured.response.data).toHaveProperty('keyId');
    keysToCleanup.push(String(captured.response.data.keyId));

    capturedExamples.push(captured);
  });

  test('GET /auth/key-request/:code/status returns "approved" with apiKey', async () => {
    requirePrecondition(requestCode, 'the request code that the first test makes');

    const captured = await captureExample(
      noAuthConfig('GET', `/auth/key-request/${requestCode}/status`),
      testVariables,
      '/auth/key-request/:code/status - Poll status (approved)'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('status', 'approved');
    expect(captured.response.data).toHaveProperty('apiKey');
    expect(captured.response.data).toHaveProperty('scopes');
    expect(captured.response.data.scopes).toContain('entity:read');
    expect(captured.response.data.scopes).toContain('roll:read');
    expect(captured.response.data.scopes).not.toContain('chat:read'); // Was removed during approval

    capturedExamples.push(captured);
  });

  test('polling after key retrieval returns "exchanged" (no key)', async () => {
    requirePrecondition(requestCode, 'the request code that the first test makes');

    const response = await makeRequest(replaceVariables(noAuthConfig('GET', `/auth/key-request/${requestCode}/status`), testVariables));
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('status', 'exchanged');
    expect(response.data).not.toHaveProperty('apiKey');
  });
});

describe('Web Flow', () => {
  test('POST /auth/key-request/exchange returns apiKey after callback approval', async () => {
    // A callbackUrl makes this the web flow.
    const createResponse = await makeRequest(replaceVariables(noAuthConfig('POST', '/auth/key-request', {
      appName: 'Web App Integration',
      scopes: ['entity:read'],
      callbackUrl: 'https://example.com/foundry/callback',
    }), testVariables));
    expect(createResponse.status).toBe(201);
    const code = createResponse.data.code;

    // The dashboard user approves; the web flow adds an exchangeCode.
    const approveResponse = await makeRequest(replaceVariables(authConfig('POST', `/auth/key-request/${code}/approve`, {
      scopes: ['entity:read'],
    }), testVariables));
    expect(approveResponse.status).toBe(200);
    expect(approveResponse.data).toHaveProperty('exchangeCode');
    const exchangeCode = approveResponse.data.exchangeCode;
    keysToCleanup.push(String(approveResponse.data.keyId));

    // The app exchanges the code for the key, with no auth.
    const captured = await captureExample(
      noAuthConfig('POST', '/auth/key-request/exchange', { code: exchangeCode }),
      testVariables,
      '/auth/key-request/exchange - Exchange code for API key'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('apiKey');
    expect(captured.response.data).toHaveProperty('scopes');
    expect(captured.response.data.scopes).toContain('entity:read');

    capturedExamples.push(captured);

    // The exchange code is one-time use.
    const reuse = await makeRequest(replaceVariables(noAuthConfig('POST', '/auth/key-request/exchange', { code: exchangeCode }), testVariables));
    expect(reuse.status).toBe(410);
  });
});

describe('Denial Flow', () => {
  test('POST /auth/key-request/:code/deny marks as denied', async () => {
    const createResponse = await makeRequest(replaceVariables(noAuthConfig('POST', '/auth/key-request', {
      appName: 'Denied App',
      scopes: ['entity:read'],
    }), testVariables));
    expect(createResponse.status).toBe(201);

    const code = createResponse.data.code;

    const captured = await captureExample(
      authConfig('POST', `/auth/key-request/${code}/deny`),
      testVariables,
      '/auth/key-request/:code/deny - Deny request'
    );

    expect(captured.response.status).toBe(200);
    expect(captured.response.data).toHaveProperty('success', true);
    capturedExamples.push(captured);

    const statusResponse = await makeRequest(replaceVariables(noAuthConfig('GET', `/auth/key-request/${code}/status`), testVariables));
    expect(statusResponse.status).toBe(200);
    expect(statusResponse.data).toHaveProperty('status', 'denied');
  });
});

describe('Approval Controls', () => {
  test('approver cannot grant scopes not in original request', async () => {
    const createResponse = await makeRequest(replaceVariables(noAuthConfig('POST', '/auth/key-request', {
      appName: 'Limited App',
      scopes: ['entity:read'],
    }), testVariables));
    expect(createResponse.status).toBe(201);

    const code = createResponse.data.code;

    const response = await makeRequest(replaceVariables(authConfig('POST', `/auth/key-request/${code}/approve`, {
      scopes: ['entity:read', 'execute-js'], // execute-js was NOT requested
    }), testVariables));

    expect(response.status).toBe(400);
    expect(response.data.error).toContain('execute-js');
  });
});

describe('Key Request Validation', () => {
  test('POST /auth/key-request with missing fields returns 400', async () => {
    const response = await makeRequest(replaceVariables(noAuthConfig('POST', '/auth/key-request', {
      appName: '', // empty
      scopes: [],  // empty
    }), testVariables));
    expect(response.status).toBe(400);
    expect(response.data).toHaveProperty('error');
  });

  test('POST /auth/key-request with invalid scopes returns 400', async () => {
    const response = await makeRequest(replaceVariables(noAuthConfig('POST', '/auth/key-request', {
      appName: 'Bad Scopes App',
      scopes: ['not-a-real-scope'],
    }), testVariables));
    expect(response.status).toBe(400);
    expect(response.data).toHaveProperty('error');
  });
});
