#!/usr/bin/env tsx
/**
 * Runs the integration suites in one Jest process, ordered by
 * tests/helpers/testSequencer.ts.
 *
 * One process, because the suites hand world state to each other through the
 * file store, and Jest workers would race each other over it.
 */

import { spawn, ChildProcess } from 'child_process';
import path from 'path';
import fs from 'fs';
import dotenv from 'dotenv';
import { TEST_ORDER } from '../tests/helpers/testSequencer';
import { startResourceMonitor, readTestStats, printResourceReport } from './resourceMonitor';

dotenv.config({ path: path.resolve(__dirname, '../.env.test') });

/**
 * Where the cross-file store lives. This must agree with
 * `tests/helpers/globalVariables.ts`, which honors `TEST_GLOBAL_VARS_FILE` so
 * two runs against two stacks do not share one file. A hardcoded path here
 * made the kill-cleanup read the other run's store, or none at all.
 */
const GLOBAL_VARS_FILE = process.env.TEST_GLOBAL_VARS_FILE
  || path.resolve(__dirname, '../tests/.global-vars.json');

/**
 * End any headless sessions this run created. Called when the runner is killed
 * (SIGINT/SIGTERM) — Jest's globalTeardown and the end-sessions suite never get
 * to run in that case, so without this the relay keeps the ChromeDP sessions
 * alive until its inactivity timeout. (SIGKILL leftovers are swept by
 * tests/globalSetup.ts at the start of the next run.)
 */
async function killLeftoverHeadlessSessions(): Promise<void> {
  let store: any;
  try {
    store = JSON.parse(fs.readFileSync(GLOBAL_VARS_FILE, 'utf8'));
  } catch {
    return; // no state recorded yet — no sessions to kill
  }

  const baseUrl = process.env.TEST_BASE_URL || 'http://localhost:3010';
  const apiKey = store?.account?.apiKey || process.env.TEST_API_KEY || '';
  if (!apiKey) return;

  const endSession = async (sessionId: string) => {
    try {
      const res = await fetch(`${baseUrl}/end-session?sessionId=${encodeURIComponent(sessionId)}`, {
        method: 'DELETE',
        headers: { 'x-api-key': apiKey },
        signal: AbortSignal.timeout(10000),
      });
      if (res.status === 200) console.log(`   Ended headless session ${sessionId}`);
    } catch { /* relay unreachable — nothing to do */ }
  };

  for (const [key, vars] of Object.entries<any>(store)) {
    if (key === 'account' || !vars || typeof vars !== 'object') continue;
    if (typeof vars.sessionId === 'string' && vars.sessionId) {
      await endSession(vars.sessionId);
    }
  }

  // For ephemeral accounts every session on the key is test-created — sweep all.
  if (store?.account?.registered === true) {
    try {
      const res = await fetch(`${baseUrl}/session`, {
        headers: { 'x-api-key': apiKey },
        signal: AbortSignal.timeout(10000),
      });
      if (res.ok) {
        const body: any = await res.json();
        for (const s of body?.activeSessions ?? []) {
          if (s?.sessionId) await endSession(s.sessionId);
        }
      }
    } catch { /* ignore */ }
  }
}

/**
 * True while a SIGINT/SIGTERM handler is driving shutdown. The Jest 'close'
 * handler must not process.exit() in that window or it races the async
 * session cleanup.
 */
let shuttingDown = false;

/**
 * Install SIGINT/SIGTERM handlers that kill the Jest process group, end the
 * run's headless sessions on the relay, and exit.
 */
function installKillCleanup(jestProcess: ChildProcess): void {
  for (const signal of ['SIGINT', 'SIGTERM'] as const) {
    process.on(signal, () => {
      if (shuttingDown) return;
      shuttingDown = true;
      console.log(`\n\n🛑 Received ${signal} — stopping Jest and cleaning up headless sessions...`);
      try {
        if (jestProcess.pid) process.kill(-jestProcess.pid, 'SIGTERM');
      } catch { /* already gone */ }
      killLeftoverHeadlessSessions()
        .catch(() => { /* best effort */ })
        .finally(() => {
          console.log('   Kill cleanup complete.\n');
          process.exit(signal === 'SIGINT' ? 130 : 143);
        });
    });
  }
}

function indexTestFiles(dir: string): Map<string, string> {
  const index = new Map<string, string>();
  function walk(d: string) {
    for (const entry of fs.readdirSync(d, { withFileTypes: true })) {
      const full = path.join(d, entry.name);
      if (entry.isDirectory()) walk(full);
      else if (entry.name.endsWith('.test.ts')) index.set(entry.name, full);
    }
  }
  walk(dir);
  return index;
}

async function runAllTestsInOrder(): Promise<void> {
  console.log('🚀 Starting ordered test execution (single Jest process)...\n');

  const fileIndex = indexTestFiles(path.join('tests', 'integration'));
  const testFiles = TEST_ORDER.map(name => {
    const fullPath = fileIndex.get(name);
    if (!fullPath) {
      console.warn(` Test file not found: ${name}`);
      return null;
    }
    return fullPath;
  }).filter((f): f is string => f !== null);
  
  console.log(`Running ${testFiles.length} test files in order:\n`);
  testFiles.forEach((file, i) => {
    console.log(`  ${i + 1}. ${file.split('/').pop()}`);
  });
  console.log('');
  
  const sequencerPath = path.resolve(__dirname, '../tests/helpers/testSequencer.ts');
  
  const monitor = startResourceMonitor();

  return new Promise((resolve, reject) => {
    // detached: Jest gets its own process group, so the kill handlers can take
    // down the whole `sh -c jest ...` tree with a single negative-pid kill.
    const jestProcess = spawn('jest', [
      '--runInBand',                          // Run tests sequentially in one process
      '--no-cache',
      `--testSequencer=${sequencerPath}`,     // Use our custom sequencer
      ...testFiles                            // Pass all test files
    ], {
      stdio: 'inherit',
      shell: true,
      detached: true
    });

    installKillCleanup(jestProcess);

    jestProcess.on('close', (code) => {
      if (shuttingDown) return; // the signal handler owns shutdown + cleanup
      const report = monitor.stop();
      const testStats = readTestStats();
      console.log('\n' + '─'.repeat(60));
      printResourceReport(report, testStats);
      if (code !== 0) {
        console.log(`❌ Tests failed with exit code ${code}\n`);
        reject(new Error(`Tests failed with exit code ${code}`));
      } else {
        console.log('✨ All tests completed successfully!\n');
        resolve();
      }
    });

    jestProcess.on('error', (error) => {
      monitor.stop();
      console.error('Error running Jest:', error);
      reject(error);
    });
  });
}

runAllTestsInOrder().catch(error => {
  console.error('Error running tests:', error);
  process.exit(1);
});
