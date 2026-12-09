/**
 * Explicit skip accounting.
 *
 * `return` inside a Jest test body scores the test as PASSED: a test that did
 * nothing is indistinguishable from one that asserted everything. Several
 * suites used that pattern for "dependency not installed" and "setup didn't
 * complete", so the run reported green while whole areas went unexercised.
 *
 * Two different situations were sharing that one shortcut:
 *
 *   - A precondition the environment is *supposed* to provide (a module that
 *     should be installed, a fixture an earlier test should have created).
 *     Missing means the environment is broken, so `requirePrecondition` fails.
 *
 *   - A capability that is legitimately optional for this run (a relay feature
 *     switched off by config). `recordSkip` marks it, and the skip is reported
 *     at the end of the run instead of vanishing into a pass.
 */

import * as fs from 'fs';
import * as path from 'path';

/**
 * Jest runs each test file in its own worker, so skips are appended to a file
 * rather than kept in memory: globalTeardown reads it back to report the run.
 */
const SKIP_LOG = path.join(process.cwd(), 'test-results', '.skips.jsonl');

export interface RecordedSkip {
  suite: string;
  test: string;
  reason: string;
}

/**
 * Record a skip of the current test for a legitimate reason. The caller then
 * returns from the test body. The skip must match an entry in
 * `skipAllowlist.ts`, or globalTeardown fails the run.
 */
export function recordSkip(suite: string, test: string, reason: string): void {
  const entry: RecordedSkip = { suite, test, reason };
  console.log(`  ○ SKIPPED ${suite} › ${test} — ${reason}`);
  try {
    fs.mkdirSync(path.dirname(SKIP_LOG), { recursive: true });
    fs.appendFileSync(SKIP_LOG, JSON.stringify(entry) + '\n');
  } catch {
    // Reporting must never break a run; the console line above still stands.
  }
}

/** Drop any skips recorded by a previous run. Called from globalSetup. */
export function resetSkipLog(): void {
  try { fs.rmSync(SKIP_LOG, { force: true }); } catch { /* first run */ }
}

/** Read back every skip recorded across all workers this run. */
export function readSkipLog(): RecordedSkip[] {
  try {
    return fs.readFileSync(SKIP_LOG, 'utf8').trim().split('\n')
      .filter(Boolean).map(l => JSON.parse(l) as RecordedSkip);
  } catch {
    return [];
  }
}

/**
 * `describe` when `enabled`, else `describe.skip` with the skip recorded.
 *
 * A bare `describe.skip` is invisible here: Jest counts the tests as skipped but
 * the run still reports "no tests were skipped", so a whole suite can vanish
 * without a trace.
 */
export function describeWhen(enabled: boolean, suite: string, reason: string) {
  // Required lazily: globalSetup/globalTeardown import this module for the skip
  // log and run outside the Jest environment, where importing @jest/globals throws.
  // eslint-disable-next-line @typescript-eslint/no-var-requires
  const { describe } = require('@jest/globals') as typeof import('@jest/globals');
  if (!enabled) recordSkip(suite, '(entire suite)', reason);
  return enabled ? describe : (describe.skip as unknown as typeof describe);
}

/**
 * Assert a precondition the environment must provide. Fails the test with a
 * message naming what is missing, rather than passing silently.
 *
 * Use for anything that *should* be there: an installed module, a fixture a
 * previous test creates, a client the harness connects. Use `recordSkip` only
 * when absence is a supported configuration.
 */
export function requirePrecondition(value: unknown, what: string): asserts value {
  if (value === undefined || value === null || value === false || value === '') {
    throw new Error(
      `Missing precondition: ${what}. This is required for the test to mean ` +
      `anything, so it fails rather than passing without asserting.`
    );
  }
}

/**
 * Print the skip summary of the run and return every recorded skip.
 * globalTeardown fails the run on the skips that the allowlist does not match.
 */
export function reportSkips(): RecordedSkip[] {
  const all = readSkipLog();
  if (all.length === 0) {
    console.log('\n○ No tests were skipped — every test either asserted or failed.');
    return all;
  }
  console.log(`\n○ ${all.length} test(s) skipped this run:`);
  for (const s of all) console.log(`    ${s.suite} › ${s.test} — ${s.reason}`);
  return all;
}
