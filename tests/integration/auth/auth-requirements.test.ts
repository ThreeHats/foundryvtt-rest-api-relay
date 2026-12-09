/**
 * @description Every endpoint refuses a missing or invalid API key, and refuses
 *   a missing or unknown clientId.
 *
 * The endpoint list comes from the generated api-docs.json. After you add an
 * endpoint, run `pnpm run docs:update` and these tests cover it.
 */

import { describe, test, expect, beforeAll } from '@jest/globals';
import axios from 'axios';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { forEachVersion } from '../../helpers/multiVersion';
import { recordSkip } from '../../helpers/skips';
import {
  loadEndpoints, EndpointInfo, dummyParamValue, resolvePathParam, isAuthRoute
} from '../../helpers/endpointMetadata';

interface EndpointTest {
  path: string;
  method: string;
  hasClientId: boolean;
  config: ApiRequestConfig;
}

function buildEndpointTests(): EndpointTest[] {
  const endpoints = loadEndpoints();
  const tests: EndpointTest[] = [];

  for (const ep of endpoints) {
    // Skip SSE/subscribe endpoints (long-lived connections)
    if (ep.isSSE) continue;

    // Skip auth routes: they have their own auth (session-based) or are public
    if (isAuthRoute(ep)) continue;

    // Resolve path parameters like {documentType}
    const testPath = ep.path.replace(/\{(\w+)\}/g, (_, name) => resolvePathParam(name));

    const queryParams: Array<{ key: string; value: string }> = [];
    const bodyData: Record<string, any> = {};

    if (ep.hasClientId) {
      queryParams.push({ key: 'clientId', value: '{{clientId}}' });
    }

    // Dummy values keep the request valid; auth is the subject here.
    for (const p of ep.requiredParams) {
      if (p.name === 'clientId') continue; // already handled
      const val = dummyParamValue(p.name, p.type);
      if (p.location === 'query' || ep.method === 'GET') {
        queryParams.push({ key: p.name, value: typeof val === 'object' ? JSON.stringify(val) : String(val) });
      } else {
        bodyData[p.name] = val;
      }
    }

    const config: ApiRequestConfig = {
      url: {
        raw: `{{baseUrl}}${testPath}`,
        host: ['{{baseUrl}}'],
        path: [testPath.replace(/^\//, '')],
        query: queryParams,
      },
      method: ep.method as any,
      header: [
        { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      ],
    };

    if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(ep.method)) {
      config.body = { mode: 'raw', raw: JSON.stringify(bodyData) };
    }

    tests.push({
      path: ep.path,
      method: ep.method,
      // /audit-log cannot go through this harness: it takes clientId only as
      // a report filter (no tunnel, no auto-resolution) and only a session may
      // read it, thus the scoped test key gets 403 whatever the clientId is.
      hasClientId: ep.hasClientId && ep.path !== '/audit-log',
      config,
    });
  }

  return tests;
}

describe('Authentication Requirements', () => {
  const endpointTests = buildEndpointTests();

  forEachVersion((version, getClientId) => {
    describe(`API Key Requirements (v${version})`, () => {
      endpointTests.forEach(endpoint => {
        test(`${endpoint.method} ${endpoint.path} - 401 without an API key`, async () => {
          setVariable('clientId', getClientId());

          const configNoKey = JSON.parse(JSON.stringify(endpoint.config));
          configNoKey.header = configNoKey.header?.filter((h: any) => h.key !== 'x-api-key') || [];
          const replaced = replaceVariables(configNoKey, testVariables);

          const response = await makeRequest(replaced);
          expect(response.status).toBe(401);
          expect(response.data).toHaveProperty('error');
        });

        test(`${endpoint.method} ${endpoint.path} - 401 for an unknown API key`, async () => {
          setVariable('clientId', getClientId());

          const configInvalidKey = JSON.parse(JSON.stringify(endpoint.config));
          const apiKeyHeader = configInvalidKey.header?.find((h: any) => h.key === 'x-api-key');
          if (apiKeyHeader) {
            apiKeyHeader.value = 'invalid-api-key-12345';
          }
          const replaced = replaceVariables(configInvalidKey, testVariables);

          const response = await makeRequest(replaced);
          expect(response.status).toBe(401);
          expect(response.data).toHaveProperty('error');
        });
      });
    });

    describe(`Client ID Requirements (v${version})`, () => {
      const SUITE = `Client ID Requirements (v${version})`;
      let connectedClientCount = 0;
      let stateChangeSkipRecorded = false;

      // No catch: with an unknown count, the tests below cannot tell if the
      // relay would refuse a call with no clientId or run it.
      beforeAll(async () => {
        const baseUrl = testVariables.baseUrl;
        const apiKey = testVariables.apiKey;
        const resp = await axios.get(`${baseUrl}/clients`, {
          headers: { 'x-api-key': apiKey },
        });
        // Count ONLINE clients only: that is the denominator the server's
        // clientId auto-resolve uses. /clients `total` also includes offline
        // KnownClients rows, which would put us in the "ambiguous → expect
        // 400" branch while the relay happily auto-resolves the single
        // connected client and returns 200.
        expect(Array.isArray(resp.data?.clients)).toBe(true);
        const clients: any[] = resp.data.clients;
        connectedClientCount = clients.filter(c => c.isOnline).length;
      });

      endpointTests.filter(e => e.hasClientId).forEach(endpoint => {
        test(`${endpoint.method} ${endpoint.path} - no clientId: the single connected client resolves, else 400/404`, async () => {
          setVariable('clientId', getClientId());

          // With one client online, the relay resolves it and runs the call.
          // The body holds only the required parameters, and for routes such
          // as DELETE /chat, POST /fog/reset and POST /dnd5e/long-rest that is
          // a complete request: it would clear the chat log or reset the fog
          // of the connected world. The GET routes prove the resolve of a
          // single client, thus the other methods are not sent.
          if (connectedClientCount === 1 && endpoint.method !== 'GET') {
            if (!stateChangeSkipRecorded) {
              stateChangeSkipRecorded = true;
              recordSkip(SUITE, 'no clientId on the routes that change state',
                'one client is online, so the relay would run each call in that world');
            }
            return;
          }

          const configNoClient = JSON.parse(JSON.stringify(endpoint.config));
          if (configNoClient.url.query) {
            configNoClient.url.query = configNoClient.url.query.filter((q: any) => q.key !== 'clientId');
          }
          const replaced = replaceVariables(configNoClient, testVariables);

          const response = await makeRequest(replaced);

          if (connectedClientCount === 1) {
            expect([200, 400, 408]).toContain(response.status);
          } else {
            // Ambiguous (or absent) client: the relay must refuse rather than
            // pick one, or a request silently lands in another version's world.
            expect([400, 404]).toContain(response.status);
          }
        });

        test(`${endpoint.method} ${endpoint.path} - 404 for an unknown clientId`, async () => {
          setVariable('clientId', getClientId());

          const configInvalidClient = JSON.parse(JSON.stringify(endpoint.config));
          const clientIdParam = configInvalidClient.url.query?.find((q: any) => q.key === 'clientId');
          if (clientIdParam) {
            clientIdParam.value = 'invalid-client-id-12345';
          }
          const replaced = replaceVariables(configInvalidClient, testVariables);

          const response = await makeRequest(replaced);
          expect(response.status).toBe(404);
          expect(response.data).toHaveProperty('error');
        });
      });
    });
  });
});
