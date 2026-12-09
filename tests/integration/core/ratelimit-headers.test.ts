/**
 * @description Rate Limit Header Tests
 * @endpoints X-RateLimit-* headers on API responses
 *
 * The per-minute limiter (PER_MINUTE_REQUEST_LIMIT) stamps
 * X-RateLimit-Limit / -Remaining / -Reset on every keyed API response; the
 * monthly tracker adds X-RateLimit-Monthly-Limit / -Remaining for scoped
 * keys that carry their own monthly limit. The test compose enables the
 * per-minute limiter with a cap high enough to never throttle the suite.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { recordSkip } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { forEachVersion } from '../../helpers/multiVersion';
import { ensureSessionToken } from '../../helpers/sessionAuth';

function clientsConfig(apiKeyOverride?: string): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/clients',
      host: ['{{baseUrl}}'],
      path: ['clients'],
      query: []
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: apiKeyOverride ?? '{{apiKey}}', type: 'text' }]
  };
}

describe('Rate Limit Headers', () => {
  const createdKeyIds: string[] = [];
  let sessionToken = '';

  afterAll(async () => {
    for (const id of createdKeyIds) {
      if (id && sessionToken) {
        await makeRequest({
          url: { raw: `${testVariables.baseUrl}/auth/api-keys/${id}`, host: [testVariables.baseUrl], path: ['auth', 'api-keys', id] },
          method: 'DELETE',
          header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
        }).catch(() => {});
      }
    }
  });

  forEachVersion((version, getClientId) => {
    test(`per-minute X-RateLimit headers are present and consistent (v${version})`, async () => {
      setVariable('clientId', getClientId());

      const first = await makeRequest(replaceVariables(clientsConfig(), testVariables));
      expect(first.status).toBe(200);

      const limit = first.headers['x-ratelimit-limit'];
      if (!limit) {
        recordSkip('rate limit', 'X-RateLimit headers', 'PER_MINUTE_REQUEST_LIMIT is disabled on this relay');
        return;
      }
      expect(Number(limit)).toBeGreaterThan(0);
      const remaining1 = Number(first.headers['x-ratelimit-remaining']);
      expect(remaining1).toBeGreaterThanOrEqual(0);
      expect(remaining1).toBeLessThan(Number(limit));

      const reset = Number(first.headers['x-ratelimit-reset']);
      const now = Math.floor(Date.now() / 1000);
      expect(reset).toBeGreaterThanOrEqual(now - 5);
      expect(reset).toBeLessThanOrEqual(now + 150);

      // With the test compose's very high cap the bucket refills faster than
      // the suite consumes it, so remaining is not strictly monotonic here.
      // The Go unit tests cover the countdown. Live we just assert the trio
      // stays present and self-consistent.
      const second = await makeRequest(replaceVariables(clientsConfig(), testVariables));
      expect(second.status).toBe(200);
      const remaining2 = Number(second.headers['x-ratelimit-remaining']);
      expect(remaining2).toBeGreaterThanOrEqual(0);
      expect(remaining2).toBeLessThan(Number(limit));
    }, 30000);

    test(`scoped keys with a monthly limit get X-RateLimit-Monthly headers (v${version})`, async () => {
      sessionToken = await ensureSessionToken();
      setVariable('clientId', getClientId());

      // Create a scoped key with its own monthly limit
      const created = await makeRequest({
        url: {
          raw: `${testVariables.baseUrl}/auth/api-keys`,
          host: [testVariables.baseUrl],
          path: ['auth', 'api-keys'],
        },
        method: 'POST',
        header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
        body: {
          mode: 'raw',
          raw: JSON.stringify({
            name: 'test-ratelimit-headers-key',
            scopes: ['clients:read'],
            monthlyLimit: '777' // the create handler reads this as a string (bodyStr)
          })
        }
      });
      expect(created.status).toBe(201);
      createdKeyIds.push(String(created.data.id));
      const scopedKey = created.data.key as string;

      const response = await makeRequest(replaceVariables(clientsConfig(scopedKey), testVariables));
      expect(response.status).toBe(200);
      expect(Number(response.headers['x-ratelimit-monthly-limit'])).toBe(777);
      const monthlyRemaining = Number(response.headers['x-ratelimit-monthly-remaining']);
      expect(monthlyRemaining).toBeGreaterThan(0);
      expect(monthlyRemaining).toBeLessThanOrEqual(777);
    }, 30000);
  });
});
