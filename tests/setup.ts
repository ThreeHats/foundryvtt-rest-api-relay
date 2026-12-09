import { jest } from '@jest/globals';
import dotenv from 'dotenv';
import path from 'path';
import { getGlobalVariable, setGlobalVariable } from './helpers/globalVariables';

dotenv.config({ path: path.join(__dirname, '..', '.env.test') });

jest.setTimeout(120000);

const baseUrl = process.env.TEST_BASE_URL || 'http://localhost:3010';
const useExistingSession = process.env.USE_EXISTING_SESSION === 'true';

/**
 * Validate each version's stored clientId against GET /clients.
 *
 * A session can die mid-run (browser crash, world unload). Its stored clientId
 * then points at a disconnected client, or, if the relay auto-resolves a blank
 * id, at ANOTHER version's world. Flagging staleness here makes
 * multiVersion.requireClientId() hard-fail with an attributed message instead
 * of letting suites silently cross-fire.
 */
async function validateStoredClientIds(): Promise<void> {
  if (useExistingSession) return; // validated by the session-endpoints bootstrap

  const versions = (process.env.TEST_FOUNDRY_VERSIONS || '13')
    .split(',').map(v => v.trim()).filter(Boolean);
  const tracked = versions.filter(v =>
    getGlobalVariable(v, 'sessionReady') === true && getGlobalVariable(v, 'clientId')
  );
  if (tracked.length === 0) return;

  const apiKey = getGlobalVariable('account', 'apiKey') || process.env.TEST_API_KEY || '';
  if (!apiKey) return;

  let connected: Set<string>;
  try {
    const res = await fetch(`${baseUrl}/clients`, {
      headers: { 'x-api-key': apiKey },
      signal: AbortSignal.timeout(10000),
    });
    if (!res.ok) return; // transient relay problem, don't invent staleness
    const body: any = await res.json();
    connected = new Set((body?.clients ?? []).map((c: any) => c.clientId));
  } catch {
    return; // network hiccup, leave state as-is
  }

  for (const version of tracked) {
    const clientId = getGlobalVariable(version, 'clientId');
    if (!connected.has(clientId)) {
      const detail = `clientId ${clientId} is no longer connected to the relay ` +
        `(connected: ${[...connected].join(', ') || 'none'})`;
      console.error(`❌ v${version}: ${detail}`);
      setGlobalVariable(version, 'clientIdStale', detail);
    } else if (getGlobalVariable(version, 'clientIdStale')) {
      setGlobalVariable(version, 'clientIdStale', '');
    }
  }
}

beforeAll(async () => {
  try {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), 5000);
    await fetch(`${baseUrl}/health`, { signal: controller.signal });
    clearTimeout(timeout);
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new Error(
      `\n\nCould not connect to the relay server at ${baseUrl}\n` +
      `   Error: ${message}\n\n` +
      `   Make sure the relay server is running and TEST_BASE_URL is correct in .env.test\n`
    );
  }

  await validateStoredClientIds();
}, 30000);
