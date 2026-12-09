/** Runs once, after the last test file. */
import fs from 'fs/promises';
import { reportSkips } from './helpers/skips';
import { unlistedSkips } from './helpers/skipAllowlist';
import path from 'path';

const GLOBAL_VARS_FILE = process.env.TEST_GLOBAL_VARS_FILE
  || path.join(__dirname, '.global-vars.json');

export default async function globalTeardown() {
  const unlisted = unlistedSkips(reportSkips());
  console.log('\n🧹 Global Teardown: Cleaning up...\n');

  try {
    await fs.unlink(GLOBAL_VARS_FILE);
    console.log('   Removed global variables file');
  } catch (error) {
    // Absent already: a clean run, or globalSetup swept it.
  }
  
  if (unlisted.length > 0) {
    const list = unlisted.map(s => `  ${s.suite} › ${s.test} — ${s.reason}`).join('\n');
    throw new Error(
      `${unlisted.length} skip(s) are not on the allowlist in tests/helpers/skipAllowlist.ts:\n${list}\n` +
      'Fix the cause of each skip, or add an allowlist entry that says why the skip is correct.'
    );
  }

  console.log('\n✅ Global Teardown Complete\n');
}
