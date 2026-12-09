/**
 * Remote-relay mode.
 *
 * scripts/test-staging.sh puts `TEST_REMOTE_RELAY=true` in `.env.test` when
 * the suite runs against a relay on another host (staging), with Foundry still
 * local. A few checks cannot mean anything there:
 *
 *   - The relay's SSRF guard refuses a loopback URL, because loopback on a
 *     remote relay is that relay's own machine, not this one.
 *   - Credentials in `.env.test` belong to a shared account, so a test that
 *     changes them can lock other people out.
 *
 * Each such check records a skip with its reason. A skipped test is visible in
 * the run summary; a test that returns early is not.
 */

/** True when the relay under test runs on another host. */
export function isRemoteRelay(): boolean {
  return process.env.TEST_REMOTE_RELAY === 'true';
}

/**
 * True when a test may change the credentials of the account in `.env.test`.
 * A remote run says no, because the account is shared and a failed restore
 * would leave it with an unknown password. `TEST_ALLOW_PASSWORD_CHANGE=true`
 * says yes for an account that is nobody else's.
 */
export function mayChangeAccountPassword(): boolean {
  if (!isRemoteRelay()) return true;
  return process.env.TEST_ALLOW_PASSWORD_CHANGE === 'true';
}
