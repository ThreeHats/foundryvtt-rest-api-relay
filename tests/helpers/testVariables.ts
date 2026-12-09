/** Every value the suites read from the environment or the account store. */

import * as fs from 'fs';
import * as path from 'path';

// Written by register-account.test.ts in ephemeral mode. Empty until it runs.
function readRegisteredAccount(): { apiKey: string; sessionToken: string; email: string; password: string } {
  try {
    const file = process.env.TEST_GLOBAL_VARS_FILE
      || path.join(__dirname, '../.global-vars.json');
    if (fs.existsSync(file)) {
      const store = JSON.parse(fs.readFileSync(file, 'utf8'));
      return {
        apiKey: store?.account?.apiKey || '',
        sessionToken: store?.account?.sessionToken || '',
        email: store?.account?.email || '',
        password: store?.account?.password || '',
      };
    }
  } catch {
    // Absent or unreadable: fall through to the environment and the defaults.
  }
  return { apiKey: '', sessionToken: '', email: '', password: '' };
}

const registeredAccount = readRegisteredAccount();

// TEST_API_KEY, TEST_USER_EMAIL, and TEST_USER_PASSWORD are one semantic unit:
// all three are credentials for the same pre-provisioned account. If TEST_API_KEY
// is not set (ephemeral mode), ignore the email/password env vars too and use
// the registered account's credentials instead. Mixing them would point the
// change-password and login tests at a different account than the API key.
const preProvisioned = !!process.env.TEST_API_KEY;

export const testVariables = {
  baseUrl: process.env.TEST_BASE_URL || 'http://localhost:3010',
  apiKey: process.env.TEST_API_KEY || registeredAccount.apiKey || 'test-api-key',
  sessionToken: registeredAccount.sessionToken || '',

  clientId: '', // Set per version from the global store
  username: 'Gamemaster',

  // Test user credentials (for login, change-password, and account-deletion tests).
  // In pre-provisioned mode: must come from TEST_USER_EMAIL / TEST_USER_PASSWORD.
  // In ephemeral mode: come from the account registered by register-account.test.ts.
  userEmail: preProvisioned ? (process.env.TEST_USER_EMAIL || '') : (registeredAccount.email || ''),
  userPassword: preProvisioned ? (process.env.TEST_USER_PASSWORD || '') : (registeredAccount.password || ''),

  // Admin credentials (for admin dashboard tests).
  // Falls back to TEST_USER_EMAIL/PASSWORD if dedicated admin vars unset.
  adminEmail: process.env.TEST_ADMIN_EMAIL || process.env.TEST_USER_EMAIL || '',
  adminPassword: process.env.TEST_ADMIN_PASSWORD || process.env.TEST_USER_PASSWORD || '',

  // Filled in as entity-endpoints creates them.
  testActorUuid: '',
  testItemUuid: '',
  testSceneUuid: '',
  testMacroUuid: ''
};

export function setVariable(key: keyof typeof testVariables, value: string): void {
  testVariables[key] = value;
}
