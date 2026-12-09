import { describe, test, expect } from '@jest/globals';
import { isAllowedSkip, unlistedSkips, AllowedSkip } from '../helpers/skipAllowlist';
import type { RecordedSkip } from '../helpers/skips';

const skip = (suite: string, test: string, reason: string): RecordedSkip => ({ suite, test, reason });

describe('skip allowlist', () => {
  test('matches the skips that the suites record', () => {
    const recorded: RecordedSkip[] = [
      skip('POST /fog/reveal under v14 shared fog (v13)', '(entire suite)',
        'Foundry v13 has no shared fog mode — CONST.FOG_EXPLORATION_MODES arrived in v14'),
      skip('admin auth', 'repeated failed logins return 429',
        'admin login rate limiting is disabled (no 429 after 12 attempts)'),
      skip('admin metrics', 'GET /metrics',
        'the internal listener is not reachable (set TEST_ADMIN_INTERNAL_PORT or TEST_METRICS_URL)'),
      skip('admin metrics', 'GET /metrics PII',
        'the internal listener is not reachable (set TEST_ADMIN_INTERNAL_PORT or TEST_METRICS_URL)'),
      skip('Admin User Management', 'DELETE /admin/api/users/{id} removes the user',
        'registration is disabled on this relay'),
      skip('Admin User Management', '(entire suite)',
        'admin credentials not configured (TEST_ADMIN_EMAIL/PASSWORD) or TEST_SKIP_ADMIN=true'),
      skip('webhooks', 'unsubscribed events (v14)',
        'no callback URL passed the SSRF guard — set WEBHOOK_URL_ALLOWLIST on the relay ' +
        '(or WEBHOOK_TEST_CALLBACK_HOST for the test) to enable this check'),
      skip('webhooks', 'live delivery',
        'every local callback URL was rejected by the SSRF guard — set WEBHOOK_URL_ALLOWLIST on the relay ' +
        '(or WEBHOOK_TEST_CALLBACK_HOST for the test) to enable this check'),
      skip('/canvas/templates (v14)', '(entire CRUD group)',
        'MeasuredTemplate was removed in Foundry v14.359 in favour of regions'),
      skip('midi-qol (v12)', 'attack roll applies damage',
        'TEST_VARIANT=midi-off — this run exercises the plain dnd5e path'),
      skip('Fog refresh across clients (v13)', 'a region reveal reaches the other client as a fog-refresh reload',
        'no second Foundry client — set FOUNDRY_PUBLIC_URL or FOUNDRY_HOST_PORT, and install Chrome'),
      skip('scene cleanup', 'entity sweep', 'No live session for v12'),
      skip('dnd5e suites', '(entire suite)', 'no connected client reports the dnd5e system'),
      skip('Client ID Requirements (v13)', 'no clientId on the routes that change state',
        'one client is online, so the relay would run each call in that world'),
      skip('admin auth', 'login as a non-admin user returns 401', 'registration is disabled on this relay'),
      skip('/get with fields (v13)', 'returns only the named fields, with _id',
        'module 3.4.1 is older than 4.0.0, which this parameter needs'),
      skip('Search owner filter across clients (v12)', 'ownerActive keeps the documents of a player who is logged in',
        'no second Foundry client — set FOUNDRY_PUBLIC_URL or FOUNDRY_HOST_PORT, and install Chrome'),
    ];
    expect(unlistedSkips(recorded)).toEqual([]);
  });

  test('rejects the skip for a relay with no encryption key', () => {
    // The relay makes the key at start when it is absent. A 400 that names
    // the key is thus a relay fault, and the vault test must fail on it.
    expect(isAllowedSkip(skip('credentials', 'credential vault',
      'CREDENTIALS_ENCRYPTION_KEY not configured on this relay'))).toBe(false);
  });

  test('rejects a skip with no entry', () => {
    const fake = skip('fake suite', 'fake test', 'fake reason');
    expect(isAllowedSkip(fake)).toBe(false);
    expect(unlistedSkips([fake])).toEqual([fake]);
  });

  test('rejects a listed suite and test with a new reason', () => {
    expect(isAllowedSkip(skip('admin metrics', 'GET /metrics', 'the listener crashed'))).toBe(false);
  });

  test('rejects a reason that only starts like a listed one', () => {
    expect(isAllowedSkip(skip('rate limit', 'X-RateLimit headers',
      'PER_MINUTE_REQUEST_LIMIT is disabled on this relay, and more'))).toBe(false);
  });

  test('needs suite, test and reason to match the same entry', () => {
    const allowlist: AllowedSkip[] = [
      { suite: /^a$/, test: /^x$/, reason: /^r1$/, why: 'first' },
      { suite: /^b$/, test: /^y$/, reason: /^r2$/, why: 'second' },
    ];
    expect(isAllowedSkip(skip('a', 'x', 'r1'), allowlist)).toBe(true);
    expect(isAllowedSkip(skip('a', 'x', 'r2'), allowlist)).toBe(false);
    expect(isAllowedSkip(skip('a', 'y', 'r2'), allowlist)).toBe(false);
  });
});
