#!/usr/bin/env tsx
/**
 * Connect a LOCAL Foundry world to a REMOTE relay.
 *
 * The local Docker harness lets the relay drive Foundry: the relay opens a
 * headless browser against the Foundry container over the Docker network. A
 * remote relay cannot do that, because the Foundry container is not on the
 * internet. The direction therefore turns around — the Foundry side connects
 * out to the relay — and this script does both halves of that:
 *
 *   pair     Log in to the relay, get a pairing code, and exchange it for a
 *            connection token and a clientId. Runs BEFORE Foundry starts,
 *            because the world config must carry the clientId and the relay
 *            URL. Pairing needs no world, so the order works.
 *
 *   revoke   Delete the connection token the run made. Every run mints one,
 *            and a token that stays is a live credential for the account.
 *
 *   connect  Start a local Chrome, put the connection token in localStorage
 *            (the module keeps it in client scope, which Foundry stores
 *            there), join the world as the GM, and wait until the relay lists
 *            the clientId. Then hold the browser open until a signal arrives.
 *
 * scripts/test-staging.sh drives all three. The token never reaches the world
 * database, so other users of the world never see it.
 *
 * Usage:
 *   tsx scripts/stagingClient.ts pair --state <file>
 *   tsx scripts/stagingClient.ts connect --state <file>
 *   tsx scripts/stagingClient.ts revoke --state <file>
 */

import * as fs from 'fs';
import * as path from 'path';
import { FoundryBrowserClient, openSecondClient, findChrome } from '../tests/helpers/foundryBrowser';

/** Where the module keeps the connection token. Client scope is localStorage. */
const TOKEN_STORAGE_KEY = 'foundry-rest-api.connectionToken';

const FETCH_TIMEOUT_MS = 30000;

interface PairState {
  relayHttpUrl: string;
  relayWsUrl: string;
  clientId: string;
  token: string;
  /** Id of the connection token, so `revoke` can delete it. 0 when unknown. */
  tokenId: number;
}

function required(name: string): string {
  const value = process.env[name];
  if (!value) {
    console.error(`ERROR: ${name} is not set.`);
    process.exit(1);
  }
  return value;
}

function argValue(flag: string): string | undefined {
  const index = process.argv.indexOf(flag);
  return index === -1 ? undefined : process.argv[index + 1];
}

/** Log in and return a session token. */
async function login(relayHttpUrl: string, email: string, password: string): Promise<string> {
  const response = await postJson(`${relayHttpUrl}/auth/login`, { email, password });
  if (response.status !== 200 || !response.data?.sessionToken) {
    throw new Error(
      `Login failed (${response.status}): ${JSON.stringify(response.data ?? {}).slice(0, 300)}\n` +
      `  RELAY_USER_EMAIL / RELAY_USER_PASSWORD must name an account on this relay.`
    );
  }
  return response.data.sessionToken as string;
}

async function postJson(url: string, body: unknown, headers: Record<string, string> = {}) {
  const response = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...headers },
    body: JSON.stringify(body),
    signal: AbortSignal.timeout(FETCH_TIMEOUT_MS),
  });
  const text = await response.text();
  let data: any = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = text; }
  return { status: response.status, data };
}

/** Turn an http(s) relay URL into the ws(s) URL the module setting needs. */
export function toWebSocketUrl(httpUrl: string): string {
  const trimmed = httpUrl.trim().replace(/\/+$/, '');
  if (trimmed.startsWith('https://')) return `wss://${trimmed.slice('https://'.length)}`;
  if (trimmed.startsWith('http://')) return `ws://${trimmed.slice('http://'.length)}`;
  return trimmed;
}

/**
 * Log in, mint a pairing code, and exchange it for a connection token.
 *
 * The relay binds a connection token to the account that made the pairing
 * code, so these credentials must belong to the same account as the API key
 * the suite uses. A token of another account gives a client the suite cannot
 * see.
 */
async function pair(stateFile: string): Promise<void> {
  const relayHttpUrl = required('RELAY_HTTP_URL').replace(/\/+$/, '');
  const email = required('RELAY_USER_EMAIL');
  const password = required('RELAY_USER_PASSWORD');
  const worldId = process.env.FOUNDRY_WORLD || 'test-world';
  const worldTitle = process.env.FOUNDRY_WORLD_TITLE || 'Test World';
  const serverOrigin = required('FOUNDRY_PUBLIC_URL').replace(/\/+$/, '');

  console.log(`  Logging in to ${relayHttpUrl} as ${email}...`);
  const sessionToken = await login(relayHttpUrl, email, password);

  console.log('  Requesting a pairing code...');
  const code = await postJson(
    `${relayHttpUrl}/auth/connection-tokens`,
    {},
    { Authorization: `Bearer ${sessionToken}` }
  );
  if (code.status !== 201 || !code.data?.code) {
    throw new Error(`Pairing code request failed (${code.status}): ${JSON.stringify(code.data ?? {}).slice(0, 300)}`);
  }

  console.log('  Exchanging the code for a connection token...');
  const paired = await postJson(`${relayHttpUrl}/auth/pair`, {
    code: code.data.code,
    worldId,
    worldTitle,
    serverOrigin,
  });
  if (paired.status !== 200 || !paired.data?.token || !paired.data?.clientId) {
    throw new Error(`Pairing failed (${paired.status}): ${JSON.stringify(paired.data ?? {}).slice(0, 300)}`);
  }

  const state: PairState = {
    relayHttpUrl,
    relayWsUrl: toWebSocketUrl(relayHttpUrl),
    clientId: paired.data.clientId,
    token: paired.data.token,
    tokenId: await findTokenId(relayHttpUrl, sessionToken, paired.data.clientId),
  };

  fs.mkdirSync(path.dirname(stateFile), { recursive: true });
  fs.writeFileSync(stateFile, JSON.stringify(state, null, 2), { mode: 0o600 });
  // The mode option applies only to a new file. A file from an earlier run
  // keeps its mode, and this one holds a live connection token.
  fs.chmodSync(stateFile, 0o600);
  console.log(`  Paired. clientId=${state.clientId}, relay=${state.relayWsUrl}`);
}

/**
 * Find the id of the newest connection token of a client, so the run can
 * delete it afterwards. Returns 0 when the lookup fails: a missing id costs a
 * cleanup, not the run.
 */
async function findTokenId(relayHttpUrl: string, sessionToken: string, clientId: string): Promise<number> {
  try {
    const response = await fetch(`${relayHttpUrl}/auth/connection-tokens?limit=200`, {
      headers: { Authorization: `Bearer ${sessionToken}` },
      signal: AbortSignal.timeout(FETCH_TIMEOUT_MS),
    });
    if (!response.ok) return 0;
    const body: any = await response.json();
    const mine = (body?.tokens ?? []).filter((t: any) => t?.clientId === clientId);
    if (mine.length === 0) return 0;
    mine.sort((a: any, b: any) => Number(b.id) - Number(a.id));
    return Number(mine[0].id) || 0;
  } catch {
    return 0;
  }
}

/** Delete the connection token this run made. Warns rather than failing. */
async function revoke(stateFile: string): Promise<void> {
  let state: PairState;
  try {
    state = JSON.parse(fs.readFileSync(stateFile, 'utf8'));
  } catch {
    return; // nothing was paired
  }
  let tokenId = state.tokenId;
  try {
    const sessionToken = await login(
      state.relayHttpUrl, required('RELAY_USER_EMAIL'), required('RELAY_USER_PASSWORD')
    );
    // The pair step can fail to find the id. Find it again by clientId.
    if (!tokenId) tokenId = await findTokenId(state.relayHttpUrl, sessionToken, state.clientId);
    if (!tokenId) {
      console.warn(`  WARNING: no connection token found for ${state.clientId}. Delete it in the dashboard.`);
      return;
    }
    const response = await fetch(`${state.relayHttpUrl}/auth/connection-tokens/${tokenId}`, {
      method: 'DELETE',
      headers: { Authorization: `Bearer ${sessionToken}` },
      signal: AbortSignal.timeout(FETCH_TIMEOUT_MS),
    });
    if (response.ok) {
      console.log(`  Deleted the connection token this run made (id ${tokenId}).`);
    } else {
      console.warn(`  WARNING: could not delete token ${tokenId} (${response.status}). Delete it in the dashboard.`);
    }
  } catch (error) {
    console.warn(`  WARNING: could not delete the token for ${state.clientId}: ${(error as Error).message}`);
  }
}

/** Poll GET /clients until the relay reports the clientId as connected. */
async function waitForClient(state: PairState, apiKey: string, timeoutMs: number): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  let lastSeen = 'none';
  while (Date.now() < deadline) {
    try {
      const response = await fetch(`${state.relayHttpUrl}/clients`, {
        headers: { 'x-api-key': apiKey },
        signal: AbortSignal.timeout(15000),
      });
      if (response.ok) {
        const body: any = await response.json();
        const ids = (body?.clients ?? []).map((c: any) => c.clientId);
        lastSeen = ids.join(', ') || 'none';
        if (ids.includes(state.clientId)) return;
      } else if (response.status === 401 || response.status === 403) {
        throw new Error(`The relay refused the API key (${response.status}). Check the key and its scopes.`);
      }
    } catch (error) {
      if (error instanceof Error && error.message.startsWith('The relay refused')) throw error;
      // A cold Fly machine or a slow network — keep polling.
    }
    await new Promise(r => setTimeout(r, 3000));
  }
  throw new Error(
    `The relay did not list clientId ${state.clientId} within ${Math.round(timeoutMs / 1000)}s ` +
    `(connected: ${lastSeen}).`
  );
}

/** Ask the page what the module thinks the connection state is. */
async function moduleDiagnostics(client: FoundryBrowserClient): Promise<string> {
  try {
    return await client.evaluate<string>(`
      const mod = game.modules.get("foundry-rest-api");
      const settings = (key) => { try { return game.settings.get("foundry-rest-api", key); } catch { return "<unset>"; } };
      return JSON.stringify({
        active: !!mod?.active,
        hasSocketManager: !!mod?.socketManager,
        wsRelayUrl: settings("wsRelayUrl"),
        pairedRelayUrl: settings("pairedRelayUrl"),
        clientId: settings("clientId"),
        tokenPresent: !!window.localStorage.getItem(${JSON.stringify(TOKEN_STORAGE_KEY)}),
        userRole: game.user?.role,
      });
    `);
  } catch (error) {
    return `diagnostics unavailable: ${(error as Error).message}`;
  }
}

async function connect(stateFile: string): Promise<void> {
  const state: PairState = JSON.parse(fs.readFileSync(stateFile, 'utf8'));
  const apiKey = required('RELAY_API_KEY');
  const world = process.env.FOUNDRY_WORLD || 'test-world';
  const gmUser = process.env.FOUNDRY_GM_USERNAME || 'Gamemaster';
  const gmPassword = process.env.FOUNDRY_GM_PASSWORD || '';
  const readyTimeoutMs = Number(process.env.STAGING_CLIENT_TIMEOUT_MS || 180000);

  if (!findChrome()) {
    throw new Error(
      'No Chrome or Chromium binary was found. The local browser holds the relay connection, ' +
      'so install one or set CHROME_PATH.'
    );
  }

  console.log(`  Starting a local browser against ${process.env.FOUNDRY_PUBLIC_URL} as ${gmUser}...`);
  const opened = await openSecondClient({
    world,
    username: gmUser,
    secret: gmPassword,
    // The join page already sits on the Foundry origin, so the value survives
    // the navigation to /game, where the module reads it.
    beforeJoin: async client => {
      await client.evaluate(
        `window.localStorage.setItem(${JSON.stringify(TOKEN_STORAGE_KEY)}, ` +
        `JSON.stringify(${JSON.stringify(state.token)})); return true;`
      );
    },
  });

  if (!opened) {
    throw new Error(
      `Could not reach the Foundry world '${world}'. Set FOUNDRY_PUBLIC_URL to the published Foundry port.`
    );
  }

  console.log(`  Joined as ${opened.identity.userName}. Waiting for the relay to list the client...`);
  try {
    await waitForClient(state, apiKey, readyTimeoutMs);
  } catch (error) {
    console.error(`  ${(error as Error).message}`);
    console.error(`  Module state: ${await moduleDiagnostics(opened.client)}`);
    await opened.client.close();
    throw error;
  }

  console.log(`  Relay client is live: ${state.clientId}`);
  // The harness reads this line to learn the id.
  console.log(`STAGING_CLIENT_ID=${state.clientId}`);

  let closing = false;
  const shutdown = async (signal: string) => {
    if (closing) return;
    closing = true;
    console.log(`\n  ${signal} received — closing the Foundry browser.`);
    await opened.client.close().catch(() => { /* already gone */ });
    process.exit(0);
  };
  process.on('SIGTERM', () => void shutdown('SIGTERM'));
  process.on('SIGINT', () => void shutdown('SIGINT'));

  // Hold the browser open. The suite drives the world through the relay for as
  // long as this process lives.
  await new Promise(() => { /* until a signal arrives */ });
}

async function main(): Promise<void> {
  const command = process.argv[2];
  const stateFile = argValue('--state');
  if (!stateFile) {
    console.error('ERROR: --state <file> is required.');
    process.exit(1);
  }

  switch (command) {
    case 'pair':
      await pair(stateFile);
      break;
    case 'connect':
      await connect(stateFile);
      break;
    case 'revoke':
      await revoke(stateFile);
      break;
    default:
      console.error(`Usage: tsx scripts/stagingClient.ts <pair|connect|revoke> --state <file>`);
      process.exit(2);
  }
}

if (require.main === module) {
  main().catch(error => {
    console.error(`ERROR: ${error instanceof Error ? error.message : String(error)}`);
    process.exit(1);
  });
}
