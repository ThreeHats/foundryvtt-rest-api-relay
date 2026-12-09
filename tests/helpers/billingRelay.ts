/**
 * Relay helpers for the billing tests (tests/billing).
 *
 * scripts/test-billing.sh starts the relay and Postgres in Docker
 * (docker-compose.billing.yml) and sets the BILLING_* variables that this
 * file reads. The tests do not use .env.test and need no Foundry.
 */
import { execFileSync } from 'child_process';
import * as fs from 'fs';
import * as path from 'path';
import { describe } from '@jest/globals';
import { deliver, pollUntil, WebhookTarget } from './stripeTest';

function env(name: string, fallback = ''): string {
  return process.env[name] || fallback;
}

/**
 * The mode of the run:
 *   - `dummy`: the relay has the key `sk_test_dummy`. Only Group A can run.
 *   - `full`: the relay has a Stripe test key. Group A and Group B run.
 *   - `restricted`: the relay has a restricted test key that cannot read
 *     subscriptions. Only Group C runs.
 */
export type BillingMode = 'dummy' | 'full' | 'restricted';

export const billing = {
  baseUrl: env('BILLING_BASE_URL', 'http://127.0.0.1:3011'),
  webhookSecret: env('BILLING_WEBHOOK_SECRET'),
  stripeKey: env('BILLING_STRIPE_KEY', 'sk_test_dummy'),
  priceId: env('BILLING_PRICE_ID'),
  mode: env('BILLING_MODE', 'dummy') as BillingMode,
  runId: env('BILLING_RUN_ID', `local${Date.now()}`),
  composeProject: env('BILLING_COMPOSE_PROJECT', 'fvtt-relay-billing'),
  composeFile: env('BILLING_COMPOSE_FILE', path.resolve(__dirname, '../../docker-compose.billing.yml')),
  adminEmail: env('ADMIN_EMAIL'),
  adminPassword: env('ADMIN_PASSWORD'),
};

export const webhookTarget: WebhookTarget = {
  url: `${billing.baseUrl}/api/webhooks/stripe`,
  secret: billing.webhookSecret,
};

// --- Skips -------------------------------------------------------------------

const SKIP_LOG = path.join(process.cwd(), 'test-results', 'billing-skips.jsonl');

/**
 * `describe` when `enabled`. If not, `describe.skip`, and the reason goes to
 * the console and to test-results/billing-skips.jsonl. The script prints that
 * file at the end of the run, thus a skipped group is not silent.
 */
export function describeBilling(enabled: boolean, suite: string, reason: string): typeof describe {
  if (enabled) return describe;
  console.log(`  SKIPPED ${suite}: ${reason}`);
  try {
    fs.mkdirSync(path.dirname(SKIP_LOG), { recursive: true });
    fs.appendFileSync(SKIP_LOG, JSON.stringify({ suite, reason }) + '\n');
  } catch {
    // The console line is sufficient when the file write fails.
  }
  return describe.skip as unknown as typeof describe;
}

// --- Accounts ----------------------------------------------------------------

export interface BillingAccount {
  email: string;
  sessionToken: string;
}

let accountCount = 0;
// Jest loads this module again for each test file, in the same process. The
// tag keeps the addresses and the event IDs of two files different.
const fileTag = Math.random().toString(36).slice(2, 8);

/**
 * Registers a relay account with an address at example.com. The relay has no
 * SMTP in this stack, thus the account is verified immediately.
 */
export async function registerBillingAccount(): Promise<BillingAccount> {
  accountCount += 1;
  const unique = `${billing.runId}-${fileTag}-${accountCount}`;
  const email = `billing-${unique}@example.com`;
  const response = await fetch(`${billing.baseUrl}/auth/register`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password: `Billing-Test-${unique}-Aa1` }),
    signal: AbortSignal.timeout(30000),
  });
  const body: any = await response.json().catch(() => ({}));
  if (response.status !== 201 || !body.sessionToken) {
    throw new Error(`Registration of ${email} gave ${response.status}: ${JSON.stringify(body).slice(0, 200)}`);
  }
  return { email, sessionToken: body.sessionToken };
}

async function sessionRequest(account: BillingAccount, method: string, route: string): Promise<{ status: number; data: any }> {
  const response = await fetch(`${billing.baseUrl}${route}`, {
    method,
    headers: { Authorization: `Bearer ${account.sessionToken}`, 'Content-Type': 'application/json' },
    body: method === 'GET' ? undefined : '{}',
    signal: AbortSignal.timeout(60000),
  });
  return { status: response.status, data: await response.json().catch(() => ({})) };
}

/** `GET /api/subscriptions/status`: the status that the account sees. */
export async function subscriptionStatus(account: BillingAccount): Promise<string> {
  const { status, data } = await sessionRequest(account, 'GET', '/api/subscriptions/status');
  if (status !== 200) throw new Error(`The status route gave ${status}: ${JSON.stringify(data).slice(0, 200)}`);
  return data.subscriptionStatus;
}

/** `POST /api/subscriptions/create-checkout-session`. */
export function createCheckoutSession(account: BillingAccount): Promise<{ status: number; data: any }> {
  return sessionRequest(account, 'POST', '/api/subscriptions/create-checkout-session');
}

// --- Database seam -----------------------------------------------------------

function compose(args: string[], input?: string): string {
  return execFileSync('docker', ['compose', '-p', billing.composeProject, '-f', billing.composeFile, ...args], {
    input,
    encoding: 'utf8',
    stdio: ['pipe', 'pipe', 'pipe'],
    maxBuffer: 64 * 1024 * 1024,
  });
}

/** Runs SQL in the Postgres of the stack. psql reads it from stdin, thus `:'name'` variables work. */
function psql(sql: string, variables: Record<string, string>): string {
  const args = ['exec', '-T', 'db', 'psql', '-U', 'relay', '-d', 'relay_billing', '-tA', '-v', 'ON_ERROR_STOP=1'];
  for (const [name, value] of Object.entries(variables)) args.push('-v', `${name}=${value}`);
  return compose(args, sql).trim();
}

/**
 * THE SEAM: sets the Stripe customer of an account directly in the database.
 *
 * The relay has no route that sets a customer ID, and that is correct for a
 * production relay. The normal path is `create-checkout-session`, where the
 * relay makes the customer. But a customer for a test clock must be made on
 * the clock, thus the relay cannot make it. For those cases, and for the
 * synthetic events of Group A, the test writes the `stripeCustomerId` column
 * with psql in the Postgres container of the stack. The write changes no
 * other column.
 */
export function linkStripeCustomer(account: BillingAccount, customerId: string): void {
  const updated = psql(
    `UPDATE "Users" SET "stripeCustomerId" = :'customer' WHERE email = :'email' RETURNING id;`,
    { customer: customerId, email: account.email }
  );
  if (!/^\d+/.test(updated)) throw new Error(`No account row for ${account.email}`);
}

export interface AccountRow {
  stripeCustomerId: string | null;
  subscriptionStatus: string | null;
  subscriptionId: string | null;
  /** Unix seconds, or null. */
  subscriptionEndsAt: number | null;
}

/** Reads the billing columns of an account. The status route does not give the subscription ID or the end. */
export function readAccountRow(account: BillingAccount): AccountRow {
  const json = psql(
    `SELECT json_build_object(
       'stripeCustomerId', "stripeCustomerId",
       'subscriptionStatus', "subscriptionStatus",
       'subscriptionId', "subscriptionId",
       'subscriptionEndsAt', extract(epoch from "subscriptionEndsAt")::bigint
     ) FROM "Users" WHERE email = :'email';`,
    { email: account.email }
  );
  if (!json) throw new Error(`No account row for ${account.email}`);
  return JSON.parse(json) as AccountRow;
}

// --- Relay log and alerts ----------------------------------------------------

/** The log of the relay container, without color codes. */
export function relayLog(): string {
  // eslint-disable-next-line no-control-regex
  return compose(['logs', '--no-color', '--no-log-prefix', 'relay']).replace(/\x1b\[[0-9;]*m/g, '');
}

/** Waits for a log line that includes each of `parts`, and returns the line. */
export function waitForLogLine(parts: string[], timeoutMs = 30000): Promise<string> {
  return pollUntil(`the relay log has a line with: ${parts.join(' + ')}`, async () =>
    relayLog().split('\n').find(line => parts.every(part => line.includes(part))), timeoutMs);
}

/** The recent alerts of the relay, from `GET /admin/api/alerts/recent` with the seeded admin account. */
export async function recentAlerts(): Promise<Array<Record<string, any>>> {
  if (!billing.adminEmail || !billing.adminPassword) {
    throw new Error('ADMIN_EMAIL and ADMIN_PASSWORD are not set. scripts/test-billing.sh sets them.');
  }
  const login = await fetch(`${billing.baseUrl}/admin/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email: billing.adminEmail, password: billing.adminPassword }),
    signal: AbortSignal.timeout(30000),
  });
  if (login.status !== 200) throw new Error(`The admin login gave ${login.status}`);
  const cookie = login.headers.getSetCookie().map(c => c.split(';')[0]).find(c => /admin_token=/.test(c));
  if (!cookie) throw new Error('The admin login gave no session cookie');
  const response = await fetch(`${billing.baseUrl}/admin/api/alerts/recent`, {
    headers: { Cookie: cookie, 'X-CSRF-Token': login.headers.get('x-csrf-token') ?? '' },
    signal: AbortSignal.timeout(30000),
  });
  if (response.status !== 200) throw new Error(`The alert list gave ${response.status}`);
  const body: any = await response.json();
  return body.events ?? [];
}

// --- Synthetic events --------------------------------------------------------

let syntheticCount = 0;

/**
 * Makes an event that Stripe did not send. It has the shape of a Stripe event
 * and test mode (`livemode: false`) unless `overrides` changes that.
 */
export function syntheticEvent(type: string, object: Record<string, any>, overrides: Record<string, any> = {}): Record<string, any> {
  syntheticCount += 1;
  return {
    id: `evt_billingtest_${billing.runId}_${fileTag}_${syntheticCount}`,
    object: 'event',
    api_version: '2024-04-10',
    created: Math.floor(Date.now() / 1000),
    livemode: false,
    pending_webhooks: 1,
    request: { id: null, idempotency_key: null },
    type,
    data: { object },
    ...overrides,
  };
}

/** Delivers a synthetic event with a valid signature. */
export function deliverSynthetic(event: Record<string, any>): Promise<{ status: number; body: string }> {
  return deliver(webhookTarget, event);
}
