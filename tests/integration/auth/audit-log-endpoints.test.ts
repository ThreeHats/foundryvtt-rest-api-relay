/**
 * @description What the audit log records, how it filters and pages, and who may read it
 * @endpoints GET /audit-log
 *
 * The audit log records authenticated API-KEY calls (ts, key, client,
 * method, path, tunneled action, status, latency) best-effort and
 * asynchronously: assertions poll for expected entries. It is readable
 * with the account's dashboard session (Bearer); scoped keys get 403
 * (they are the audit's subjects, not its readers). Runs late in the
 * suite so plenty of calls have already been recorded.
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { ensureSessionToken } from '../../helpers/sessionAuth';
import * as path from 'path';

const capturedExamples: any[] = [];
let sessionToken = '';

function auditConfig(query: Record<string, string> = {}, auth?: { apiKey?: string }): ApiRequestConfig {
  const header = auth?.apiKey
    ? [{ key: 'x-api-key', value: auth.apiKey, type: 'text' }]
    : [{ key: 'Authorization', value: `Bearer ${sessionToken}` }];
  return {
    url: {
      raw: '{{baseUrl}}/audit-log',
      host: ['{{baseUrl}}'],
      path: ['audit-log'],
      query: Object.entries(query).map(([key, value]) => ({ key, value }))
    },
    method: 'GET',
    header
  };
}

function worldInfoConfig(): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/world-info',
      host: ['{{baseUrl}}'],
      path: ['world-info'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
  };
}

/**
 * Poll the audit log until predicate matches; recording is async. The
 * predicate also receives the whole payload, not just the entries.
 */
async function pollAudit(
  query: Record<string, string>,
  predicate: (entries: any[], data?: any) => boolean,
  timeoutMs = 15000
): Promise<any> {
  const deadline = Date.now() + timeoutMs;
  let last: any = null;
  while (Date.now() < deadline) {
    last = await makeRequest(replaceVariables(auditConfig(query), testVariables));
    if (last.status === 200 && predicate(last.data.entries || [], last.data)) return last;
    await new Promise(res => setTimeout(res, 1000));
  }
  return last;
}

describe('API Audit Log', () => {
  beforeAll(async () => {
    sessionToken = await ensureSessionToken();
  });

  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/audit-log-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`GET /audit-log (v${version})`, () => {
      test('records authenticated API-key calls with method/path/status/latency', async () => {
        setVariable('clientId', getClientId());

        // Make a call we can then find in the log.
        const wi = await makeRequest(replaceVariables(worldInfoConfig(), testVariables));
        expect(wi.status).toBe(200);

        // The audit log spans the whole run, so with more than one version
        // connected the newest /world-info entry belongs to whichever version
        // called most recently. Scope both the query and the match to this one.
        const response = await pollAudit(
          { path: '/world-info', clientId: getClientId() },
          entries => entries.some(
            (e: any) => e.path === '/world-info' && e.status === 200 && e.clientId === getClientId()
          )
        );
        expect(response.status).toBe(200);
        expect(response.data.total).toBeGreaterThan(0);

        const entry = response.data.entries.find(
          (e: any) => e.path === '/world-info' && e.status === 200 && e.clientId === getClientId()
        );
        expect(entry).toBeDefined();
        expect(entry.method).toBe('GET');
        expect(entry.latencyMs).toBeGreaterThanOrEqual(0);
        expect(entry.keyPrefix).toBeTruthy();
        expect(entry.keyId).toBeTruthy(); // calls come from the scoped test key
        expect(entry.createdAt).toBeTruthy();
        // Tunneled call: the WS action and resolved client are recorded.
        expect(entry.action).toBe('world-info');
        expect(entry.clientId).toBe(getClientId());

        // Filtered to this client's successful calls and bounded with `since`,
        // so the page is always full and `total` counts this burst rather than
        // every /world-info call earlier suites made.
        //
        // Timestamps store to second precision, so the bound must land on a
        // whole second; +50ms because setTimeout can fire a hair early.
        const wanted = 5;
        await new Promise(res => setTimeout(res, 1000 - (Date.now() % 1000) + 50));
        const since = new Date(Math.floor(Date.now() / 1000) * 1000).toISOString();

        for (let i = 0; i < wanted; i++) {
          await makeRequest(replaceVariables(worldInfoConfig(), testVariables));
        }
        const exampleQuery = {
          path: '/world-info', status: '200', clientId: getClientId(),
          limit: String(wanted), since
        };
        // Recording is async, so the rows have to be waited for; the count
        // comes from the same snapshot as the page.
        const settled = await pollAudit(exampleQuery, entries => entries.length === wanted);
        expect(settled.data.entries.length).toBe(wanted);
        expect(settled.data.total).toBe(wanted); // the window holds exactly this burst

        const captured = await captureExample(
          auditConfig(exampleQuery),
          testVariables,
          '/audit-log - list'
        );
        capturedExamples.push(captured);
        expect(captured.response.status).toBe(200);
      }, 60000);

      test('supports since/until/clientId/status filters and pagination', async () => {
        setVariable('clientId', getClientId());

        // Reading the log appends to it: every /audit-log call is itself an
        // audited API call, so paging over "now" races the writes it causes.
        // The bound is held in the past rather than at "now" because timestamps
        // are stored to the second: a bound of this instant still admits rows
        // written later in the same second, which is enough to shift the window
        // under a paging request and hand page 2 the row page 1 started with.
        const snapshot = new Date(Date.now() - 2000).toISOString();

        const all = await makeRequest(replaceVariables(
          auditConfig({ limit: '5', until: snapshot }), testVariables
        ));
        expect(all.status).toBe(200);
        expect(all.data.entries.length).toBeLessThanOrEqual(5);
        expect(all.data.limit).toBe(5);
        expect(all.data.total).toBeGreaterThan(0);

        // Newest first
        const times = all.data.entries.map((e: any) => new Date(e.createdAt).getTime());
        for (let i = 1; i < times.length; i++) {
          expect(times[i - 1]).toBeGreaterThanOrEqual(times[i]);
        }

        // Pagination: offset skips entries. Rows are written asynchronously, so
        // a row stamped before the bound can still arrive after the first read
        // and move the window. Read both pages until they see the same total.
        let page1 = all;
        let page2 = await makeRequest(replaceVariables(
          auditConfig({ limit: '5', offset: '5', until: snapshot }), testVariables
        ));
        const deadline = Date.now() + 15000;
        while (page2.data?.total !== page1.data?.total && Date.now() < deadline) {
          await new Promise((r) => setTimeout(r, 500));
          page1 = await makeRequest(replaceVariables(
            auditConfig({ limit: '5', until: snapshot }), testVariables
          ));
          page2 = await makeRequest(replaceVariables(
            auditConfig({ limit: '5', offset: '5', until: snapshot }), testVariables
          ));
        }
        expect(page2.status).toBe(200);
        expect(page2.data.offset).toBe(5);
        expect(page2.data.total).toBe(page1.data.total);

        // Page 2 must not repeat any of page 1.
        const firstPage = page1.data.entries.map((e: any) => e.id);
        const repeated = page2.data.entries.filter((e: any) => firstPage.includes(e.id));
        expect(repeated).toEqual([]);

        const okOnly = await makeRequest(replaceVariables(
          auditConfig({ status: '200', limit: '20' }), testVariables
        ));
        expect(okOnly.status).toBe(200);
        for (const e of okOnly.data.entries) expect(e.status).toBe(200);

        const byClient = await makeRequest(replaceVariables(
          auditConfig({ clientId: getClientId(), limit: '20' }), testVariables
        ));
        expect(byClient.status).toBe(200);
        for (const e of byClient.data.entries) expect(e.clientId).toBe(getClientId());

        // since in the future = empty
        const future = new Date(Date.now() + 3600_000).toISOString();
        const noneSince = await makeRequest(replaceVariables(
          auditConfig({ since: future }), testVariables
        ));
        expect(noneSince.status).toBe(200);
        expect(noneSince.data.entries).toEqual([]);

        // path prefix pattern
        const prefixed = await makeRequest(replaceVariables(
          auditConfig({ path: '/world*', limit: '20' }), testVariables
        ));
        expect(prefixed.status).toBe(200);
        for (const e of prefixed.data.entries) {
          expect(e.path.startsWith('/world')).toBe(true);
        }

        // Bad filter values are rejected
        const badSince = await makeRequest(replaceVariables(
          auditConfig({ since: 'yesterday' }), testVariables
        ));
        expect(badSince.status).toBe(400);
      }, 60000);

      test('scoped keys cannot read the audit log', async () => {
        // {{apiKey}} is the all-scopes SCOPED key the suite runs with: even
        // full scopes must not grant audit access.
        const denied = await makeRequest(replaceVariables(
          auditConfig({}, { apiKey: '{{apiKey}}' }), testVariables
        ));
        expect(denied.status).toBe(403);
        expect(JSON.stringify(denied.data)).toMatch(/dashboard session/i);
      }, 60000);
    });
  });
});
