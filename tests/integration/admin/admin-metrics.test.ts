/**
 * @description Admin metrics: both in-app rolling counters and Prometheus /metrics.
 * @endpoints GET /admin/api/metrics/overview, GET /admin/api/metrics/by-endpoint,
 *   GET /admin/api/metrics/top-consumers, GET /metrics (internal listener)
 */

import { describe, test, expect, beforeAll } from '@jest/globals';
import { recordSkip } from '../../helpers/skips';
import axios from 'axios';
import { testVariables } from '../../helpers/testVariables';
import { adminLogin, makeAdminRequest, AdminSession, describeAdmin } from '../../helpers/adminAuth';

describeAdmin('Admin In-App Metrics', () => {
  let session: AdminSession;

  beforeAll(async () => {
    session = await adminLogin();
  });

  test('GET /admin/api/metrics/overview returns request counters', async () => {
    const response = await makeAdminRequest(
      { method: 'GET', path: '/admin/api/metrics/overview' },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('requestsPerMinute');
    expect(response.data).toHaveProperty('requestsPerHour');
    expect(response.data).toHaveProperty('requestsPerDay');
    expect(response.data).toHaveProperty('errorsTotal');
    expect(typeof response.data.requestsPerMinute).toBe('number');
    expect(typeof response.data.requestsPerDay).toBe('number');
  });

  test('GET /admin/api/metrics/by-endpoint returns endpoint breakdown', async () => {
    const response = await makeAdminRequest(
      { method: 'GET', path: '/admin/api/metrics/by-endpoint' },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('endpoints');
    expect(Array.isArray(response.data.endpoints)).toBe(true);

    if (response.data.endpoints.length > 0) {
      const ep = response.data.endpoints[0];
      expect(ep).toHaveProperty('path');
      expect(ep).toHaveProperty('count');
    }
  });

  test('GET /admin/api/metrics/top-consumers returns user IDs only (no emails)', async () => {
    const response = await makeAdminRequest(
      { method: 'GET', path: '/admin/api/metrics/top-consumers', query: { limit: 5 } },
      session
    );
    expect(response.status).toBe(200);
    expect(response.data).toHaveProperty('users');
    expect(Array.isArray(response.data.users)).toBe(true);
    if (response.data.users.length > 0) {
      const u = response.data.users[0];
      expect(u).toHaveProperty('userId');
      expect(u).toHaveProperty('count');
      // PII: should not contain email
      expect(u).not.toHaveProperty('email');
    }
  });

  test('non-admin cannot access /admin/api/metrics/overview', async () => {
    const response = await axios.get(`${testVariables.baseUrl}/admin/api/metrics/overview`, {
      validateStatus: () => true,
    });
    expect(response.status).toBe(401);
  });
});

/**
 * The Prometheus endpoint is on the internal admin listener only
 * (ADMIN_INTERNAL_PORT), thus the public port must not serve it. Set
 * TEST_ADMIN_INTERNAL_PORT, or TEST_METRICS_URL, to exercise the endpoint
 * itself.
 */
const internalPort = process.env.TEST_ADMIN_INTERNAL_PORT || '';
const metricsUrl = process.env.TEST_METRICS_URL
  || (internalPort
    ? `${new URL(testVariables.baseUrl).protocol}//${new URL(testVariables.baseUrl).hostname}:${internalPort}/metrics`
    : '');

describe('Prometheus /metrics endpoint', () => {
  let body: string | null = null;

  beforeAll(async () => {
    if (!metricsUrl) return;
    try {
      const response = await axios.get(metricsUrl, { validateStatus: () => true });
      if (response.status === 200) {
        body = String(response.data);
      }
    } catch {
      // Left null: the internal listener is unreachable from the test host.
    }
  });

  test('the public port does not serve /metrics', async () => {
    const response = await axios.get(`${testVariables.baseUrl}/metrics`, {
      validateStatus: () => true,
    });
    expect(response.status).toBe(404);
  });

  test('GET /metrics exposes the Prometheus counters', () => {
    if (body === null) {
      recordSkip('admin metrics', 'GET /metrics',
        'the internal listener is not reachable (set TEST_ADMIN_INTERNAL_PORT or TEST_METRICS_URL)');
      return;
    }
    expect(body).toContain('http_requests_total');
    expect(body).toContain('ws_connections_active');
  });

  test('GET /metrics does not expose PII in labels', () => {
    if (body === null) {
      recordSkip('admin metrics', 'GET /metrics PII',
        'the internal listener is not reachable (set TEST_ADMIN_INTERNAL_PORT or TEST_METRICS_URL)');
      return;
    }
    // PII safety: never expose emails or API keys in metric labels
    expect(body).not.toContain('@');
    if (testVariables.adminEmail) {
      expect(body).not.toContain(testVariables.adminEmail);
    }
    if (testVariables.apiKey.length >= 16) {
      expect(body).not.toContain(testVariables.apiKey);
    }
  });
});
