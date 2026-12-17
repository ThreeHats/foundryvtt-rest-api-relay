/**
 * The skips a run may record. globalTeardown fails the run on any other skip.
 *
 * Each entry matches the suite, the test and the reason of a `recordSkip` or
 * `describeWhen` call. All three patterns must match. `why` says which
 * supported configuration makes the skip correct. A new skip needs a new
 * entry here, and a review of that entry.
 */

import type { RecordedSkip } from './skips';

export interface AllowedSkip {
  suite: RegExp;
  test: RegExp;
  reason: RegExp;
  why: string;
}

/** Make an anchored pattern from literal text. `{v}` matches a version tag such as `v13`. */
function literal(text: string): RegExp {
  const escaped = text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&').replace(/\\\{v\\\}/g, 'v\\d+');
  return new RegExp(`^${escaped}$`);
}

const ANY = /^/;
const ENTIRE_SUITE = literal('(entire suite)');
const REGISTRATION_DISABLED = literal('registration is disabled on this relay');
const NO_SECOND_CLIENT = literal(
  'no second Foundry client — set FOUNDRY_PUBLIC_URL or FOUNDRY_HOST_PORT, and install Chrome');

export const SKIP_ALLOWLIST: readonly AllowedSkip[] = [
  // Relay configuration
  {
    suite: /^(admin auth|Admin User Management|Scoped API Keys|account security|auth)$/, test: ANY, reason: REGISTRATION_DISABLED,
    why: 'DISABLE_REGISTRATION is a supported relay setting.',
  },
  {
    suite: literal('admin auth'), test: literal('repeated failed logins return 429'),
    reason: literal('admin login rate limiting is disabled (no 429 after 12 attempts)'),
    why: 'ADMIN_LOGIN_RATE_LIMIT=0 turns off the per-address admin login rate limit. The test stack sets it.',
  },
  {
    suite: literal('admin metrics'), test: /^GET \/metrics( PII)?$/,
    reason: literal('the internal listener is not reachable (set TEST_ADMIN_INTERNAL_PORT or TEST_METRICS_URL)'),
    why: 'The metrics listener is internal. The test stack does not always publish it.',
  },
  {
    suite: literal('Credential Vault'), test: ENTIRE_SUITE,
    reason: literal('the relay is remote, so its SSRF guard refuses the loopback Foundry URLs these tests store'),
    why: 'A remote relay cannot reach the loopback Foundry URLs.',
  },
  {
    suite: literal('auth'), test: literal('password reset token flow'),
    reason: literal('RETURN_RESET_TOKEN not enabled on this relay'),
    why: 'Only a relay with RETURN_RESET_TOKEN gives the reset token to the caller.',
  },
  {
    suite: literal('rate limit'), test: literal('X-RateLimit headers'),
    reason: literal('PER_MINUTE_REQUEST_LIMIT is disabled on this relay'),
    why: 'PER_MINUTE_REQUEST_LIMIT=0 turns off the per-minute limit and its headers.',
  },
  {
    suite: /^Admin /, test: ENTIRE_SUITE,
    reason: literal('admin credentials not configured (TEST_ADMIN_EMAIL/PASSWORD) or TEST_SKIP_ADMIN=true'),
    why: 'A run against a relay without admin credentials has no admin suites.',
  },
  {
    suite: literal('webhooks'), test: /^(live delivery|unsubscribed events \(v\d+\))$/,
    reason: /^(every local callback URL was rejected by|no callback URL passed) the SSRF guard — set WEBHOOK_URL_ALLOWLIST on the relay \(or WEBHOOK_TEST_CALLBACK_HOST for the test\) to enable this check$/,
    why: 'Without WEBHOOK_URL_ALLOWLIST the SSRF guard refuses every local callback URL.',
  },

  // Test account and session setup
  {
    suite: literal('lifecycle'), test: literal('register account'),
    reason: literal('using a pre-provisioned TEST_API_KEY'),
    why: 'A run with TEST_API_KEY uses an account that exists.',
  },
  {
    suite: literal('Auth — user credential flows'), test: ENTIRE_SUITE,
    reason: literal('TEST_USER_EMAIL/PASSWORD not configured'),
    why: 'A run with TEST_API_KEY can have no user credentials.',
  },
  {
    suite: literal('Auth — change password'), test: ENTIRE_SUITE,
    reason: /^(TEST_USER_EMAIL\/PASSWORD not configured|the relay is remote, so the account is shared — set TEST_ALLOW_PASSWORD_CHANGE=true to run this)$/,
    why: 'A shared account on a remote relay must keep its password.',
  },
  {
    suite: literal('Auth Cleanup — Account Deletion'), test: ENTIRE_SUITE,
    reason: literal('no throwaway user was registered earlier in the run'),
    why: 'With registration off, no throwaway user exists to delete.',
  },
  {
    suite: literal('Auth Cleanup — Main Test Account Deletion'), test: ENTIRE_SUITE,
    reason: literal('using a pre-provisioned TEST_API_KEY account, so there is nothing to delete'),
    why: 'The run must not delete an account that it did not make.',
  },
  {
    suite: literal('End Session'), test: ENTIRE_SUITE,
    reason: literal('USE_EXISTING_SESSION=true — the session outlives the suite'),
    why: 'USE_EXISTING_SESSION keeps the session after the run.',
  },
  {
    suite: literal('lifecycle'), test: literal('end-session {v}'),
    reason: literal('no session was started for this version'),
    why: 'A version with an existing client needs no headless session.',
  },
  {
    suite: literal('World switch in one browser ({v})'), test: ANY,
    reason: literal('TEST_FOUNDRY_ADMIN_KEY is not set, so the suite must not stop the world of this server'),
    why: 'The suite stops the active world, thus it runs only on a server that a harness owns.',
  },
  {
    suite: literal('cleanup'), test: literal('entity cleanup {v}'),
    reason: literal('no connected client for this version'),
    why: 'A run with a version filter connects only some versions.',
  },
  {
    suite: literal('scene cleanup'), test: /^(scene restore|scene delete|entity sweep)$/,
    reason: literal('No live session for {v}'),
    why: 'A run with a version filter connects only some versions.',
  },
  {
    suite: literal('scene cleanup'), test: literal('cleanup step'),
    reason: /^(No original active scene to restore|No test scene to delete)$/,
    why: 'The scene suites can end before they make or change a scene.',
  },
  {
    suite: literal('scene cleanup'), test: literal('delete'),
    reason: literal('Test scene is the original scene'),
    why: 'The cleanup must not delete the scene that was active before the run.',
  },

  // Foundry version, game system and run variant
  {
    suite: literal('POST /fog/reveal under v14 shared fog ({v})'), test: ENTIRE_SUITE,
    reason: literal('Foundry {v} has no shared fog mode — CONST.FOG_EXPLORATION_MODES arrived in v14'),
    why: 'Shared fog is a Foundry v14 feature.',
  },
  {
    suite: literal('POST /fog/reveal keeps exploration per user ({v})'), test: ENTIRE_SUITE,
    reason: literal('Foundry {v} has shared fog, and the shared-fog suite covers per-user writes there'),
    why: 'On v14 the shared-fog suite covers the per-user writes.',
  },
  {
    suite: literal('/canvas/templates ({v})'), test: literal('(entire CRUD group)'),
    reason: literal('MeasuredTemplate was removed in Foundry v14.359 in favour of regions'),
    why: 'Foundry v14 has no MeasuredTemplate.',
  },
  {
    suite: /^.+ suites$/, test: ENTIRE_SUITE,
    reason: /^no connected client reports the .+ system$/,
    why: 'A run can connect worlds of one game system only. A harness that knows its systems names them in '
      + 'TEST_EXPECT_SYSTEMS, and forEachVersionWithSystem then fails and records no skip.',
  },
  {
    suite: literal('midi-qol ({v})'), test: ANY,
    reason: literal('TEST_VARIANT=midi-off — this run exercises the plain dnd5e path'),
    why: 'The midi-off variant turns off midi-qol on purpose.',
  },
  {
    suite: /^(Socket delegation across two GMs and a player|Target delegation across clients|Fog refresh across clients|Player prompt expiry across clients|Search owner filter across clients|World switch in one browser) \(v\d+\)$/,
    test: ANY, reason: NO_SECOND_CLIENT,
    why: 'A run against an external Foundry can have no second browser client. A harness that supplies one sets '
      + 'TEST_EXPECT_SECOND_CLIENT=true, and openPlayerClient then throws and records no skip.',
  },
  {
    suite: /^(\/get with fields|\/create with a folder inside data|\/search player filters|Search owner filter across clients|\/create-folder with path|Player-bound key with the 4\.0 parameters) \(v\d+\)$/,
    test: ANY, reason: /^module \d+\.\d+\.\d+\S* is older than 4\.0\.0, which this parameter needs$/,
    why: 'A run can use a released module before 4.0.0, which ignores the 4.0 parameters. A harness that builds the '
      + 'module from source sets TEST_REQUIRE_MODULE_4=true, and module4Ready then throws and records no skip.',
  },
  {
    suite: literal('Client ID Requirements ({v})'), test: literal('no clientId on the routes that change state'),
    reason: literal('one client is online, so the relay would run each call in that world'),
    why: 'A run with one Foundry version has one client online. The GET routes prove the resolve of a single '
      + 'client. A run with two or more versions sends each route and gets the refusal.',
  },
];

export function isAllowedSkip(skip: RecordedSkip, allowlist: readonly AllowedSkip[] = SKIP_ALLOWLIST): boolean {
  return allowlist.some(a => a.suite.test(skip.suite) && a.test.test(skip.test) && a.reason.test(skip.reason));
}

/** Return the skips that no allowlist entry matches. */
export function unlistedSkips(
  skips: readonly RecordedSkip[],
  allowlist: readonly AllowedSkip[] = SKIP_ALLOWLIST,
): RecordedSkip[] {
  return skips.filter(s => !isAllowedSkip(s, allowlist));
}
