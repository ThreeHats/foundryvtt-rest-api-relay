/**
 * Global setup - runs ONCE before all test files.
 *
 * A killed run never reaches globalTeardown, so `.global-vars.json` (per-version
 * clientIds, sessionIds, account credentials) survives into the next run and
 * poisons it: a stale clientId can point at a live-but-wrong client and suites
 * silently cross-fire into another version's world. This setup:
 *
 *  1. Sweeps headless sessions left over from a previous killed run, using the
 *     stale file's recorded sessionIds + account apiKey as the "these were
 *     created by a test run" tag.
 *  2. Deletes the stale `.global-vars.json` so every run starts clean.
 */
import * as fs from 'fs';
import { resetSkipLog } from './helpers/skips';
import * as path from 'path';
import dotenv from 'dotenv';

const GLOBAL_VARS_FILE = process.env.TEST_GLOBAL_VARS_FILE
  || path.join(__dirname, '.global-vars.json');
const FETCH_TIMEOUT_MS = 10000;

interface StaleStore {
  account?: {
    apiKey?: string;
    registered?: boolean;
  };
  [version: string]: any;
}

async function fetchWithTimeout(url: string, init: RequestInit = {}): Promise<Response> {
  return fetch(url, { ...init, signal: AbortSignal.timeout(FETCH_TIMEOUT_MS) });
}

/**
 * End headless sessions left behind by a previous run that was killed before
 * its end-sessions/globalTeardown phase could run.
 */
async function sweepLeftoverSessions(baseUrl: string, stale: StaleStore): Promise<void> {
  const apiKey = stale.account?.apiKey || process.env.TEST_API_KEY || '';
  if (!apiKey) {
    console.log('   No API key in stale store - skipping leftover-session sweep');
    return;
  }

  const endSession = async (sessionId: string, label: string) => {
    try {
      const res = await fetchWithTimeout(
        `${baseUrl}/end-session?sessionId=${encodeURIComponent(sessionId)}`,
        { method: 'DELETE', headers: { 'x-api-key': apiKey } }
      );
      if (res.status === 200) {
        console.log(`   Ended leftover headless session ${sessionId} (${label})`);
      }
    } catch {
      // Relay unreachable or session gone - nothing to clean.
    }
  };

  // 1. Per-version sessionIds recorded by the previous run's session-endpoints
  //    suite. These are definitively test-created, so always end them.
  for (const [key, vars] of Object.entries(stale)) {
    if (key === 'account' || !vars || typeof vars !== 'object') continue;
    if (typeof vars.sessionId === 'string' && vars.sessionId) {
      await endSession(vars.sessionId, `v${key}`);
    }
  }

  // 2. If the previous run registered an ephemeral account, every session on
  //    that key belongs to a test run - sweep the full list. (Skipped for
  //    pre-provisioned keys, which may own real user sessions.)
  if (stale.account?.registered === true) {
    try {
      const res = await fetchWithTimeout(`${baseUrl}/session`, {
        headers: { 'x-api-key': apiKey },
      });
      if (res.ok) {
        const body: any = await res.json();
        for (const session of body?.activeSessions ?? []) {
          if (session?.sessionId) {
            await endSession(session.sessionId, 'ephemeral account sweep');
          }
        }
      }
    } catch {
      // Relay unreachable (fresh Docker stack) - previous sessions died with it.
    }
  }
}

export default async function globalSetup() {
  resetSkipLog();
  dotenv.config({ path: path.join(__dirname, '..', '.env.test') });
  const baseUrl = process.env.TEST_BASE_URL || 'http://localhost:3010';

  let stale: StaleStore | null = null;
  try {
    stale = JSON.parse(fs.readFileSync(GLOBAL_VARS_FILE, 'utf8'));
  } catch {
    // No stale file (clean previous run) or unparseable - nothing to do.
  }

  if (stale) {
    console.log('\n🧹 Global Setup: stale .global-vars.json found (previous run did not exit cleanly)');
    await sweepLeftoverSessions(baseUrl, stale);
    try {
      fs.unlinkSync(GLOBAL_VARS_FILE);
      console.log('   Removed stale global variables file\n');
    } catch (error) {
      console.warn('   Failed to remove stale global variables file:', error);
    }
  }
}
