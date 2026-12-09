/**
 * @description Handshake, start and read-back of a headless Foundry session.
 * @endpoints POST /session-handshake, POST /start-session, GET /session
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion, getConfiguredVersions } from '../../helpers/multiVersion';
import { setGlobalVariable } from '../../helpers/globalVariables';
import { reportFoundryBuild } from '../../helpers/foundryBuild';
import { seedDice } from '../../helpers/seedDice';
import { requirePrecondition } from '../../helpers/skips';
import * as path from 'path';
import crypto from 'crypto';

const useExistingSession = process.env.USE_EXISTING_SESSION === 'true';

const capturedExamples: any[] = [];

const handshakeData: Record<string, { token: string; publicKey: string; nonce: string }> = {};

// USE_EXISTING_SESSION picks one of two flows. Each mode defines only its own
// block, thus the other block is not a skip.
function describeInMode(existingSession: boolean, name: string, fn: () => void): void {
  if (useExistingSession === existingSession) describe(name, fn);
}

// In existing-session mode the /start-session flow below does not run, so the
// global variables it normally captures (systemId, worldId, foundryVersion)
// are never set, and system-gated suites (e.g. dnd5e) would silently skip.
// Resolve them from GET /clients by matching each version's TEST_CLIENT_ID.
describeInMode(true, 'Existing-session metadata bootstrap', () => {
  test('GET /clients resolves systemId/worldId for configured clientIds', async () => {
    const response = await makeRequest({
      url: {
        raw: `${testVariables.baseUrl}/clients`,
        host: [testVariables.baseUrl],
        path: ['clients'],
      },
      method: 'GET',
      header: [{ key: 'x-api-key', value: testVariables.apiKey, type: 'text' }],
    });
    expect(response.status).toBe(200);
    const clients: any[] = response.data?.clients || [];

    for (const version of getConfiguredVersions()) {
      const clientId = process.env[`TEST_CLIENT_ID_V${version}`];
      if (!clientId) continue; // forEachVersion already warns about missing ids
      const match = clients.find(c => c.clientId === clientId);
      if (!match) {
        throw new Error(
          `TEST_CLIENT_ID_V${version}=${clientId} is not connected to the relay ` +
          `(connected: ${clients.map(c => c.clientId).join(', ') || 'none'})`
        );
      }
      if (match.systemId) {
        setGlobalVariable(version, 'systemId', match.systemId);
        console.log(`✅ Resolved systemId=${match.systemId} for v${version} from /clients`);
      }
      if (match.worldId) {
        setGlobalVariable(version, 'worldId', match.worldId);
      }
      if (match.foundryVersion) {
        setGlobalVariable(version, 'foundryVersion', match.foundryVersion);
        reportFoundryBuild(version);
      }
    }
  });
});

/**
 * Generate code examples that show the complete session flow:
 * 1. Call /session-handshake to get token, publicKey, nonce
 * 2. Encrypt password with RSA-OAEP using publicKey and nonce
 * 3. Call /start-session with handshakeToken and encryptedPassword
 */
function generateSessionCodeExamples() {
  return {
    javascript: `// Step 1: Get handshake credentials
const baseUrl = 'http://localhost:3010';
const apiKey = 'your-api-key';

const handshakeResponse = await fetch(\`\${baseUrl}/session-handshake\`, {
  method: 'POST',
  headers: {
    'x-api-key': apiKey,
    'x-foundry-url': 'http://localhost:30000',
    'x-world-name': 'my-world',
    'x-username': 'Gamemaster'
  }
});
const { token, publicKey, nonce } = await handshakeResponse.json();

// Step 2: Encrypt password using Web Crypto API (RSA-OAEP with SHA-256)
const password = 'your-password';
const payload = JSON.stringify({ password, nonce });

// Import the public key
const pemContents = publicKey
  .replace('-----BEGIN PUBLIC KEY-----', '')
  .replace('-----END PUBLIC KEY-----', '')
  .replace(/\\n/g, '');
const binaryKey = Uint8Array.from(atob(pemContents), c => c.charCodeAt(0));

const cryptoKey = await crypto.subtle.importKey(
  'spki',
  binaryKey,
  { name: 'RSA-OAEP', hash: 'SHA-256' },
  false,
  ['encrypt']
);

// Encrypt the payload
const encrypted = await crypto.subtle.encrypt(
  { name: 'RSA-OAEP' },
  cryptoKey,
  new TextEncoder().encode(payload)
);
const encryptedPassword = btoa(String.fromCharCode(...new Uint8Array(encrypted)));

// Step 3: Start the session
const sessionResponse = await fetch(\`\${baseUrl}/start-session\`, {
  method: 'POST',
  headers: {
    'x-api-key': apiKey,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({ handshakeToken: token, encryptedPassword })
});
const { sessionId, clientId } = await sessionResponse.json();
console.log('Session started:', { sessionId, clientId });`,

    typescript: `import crypto from 'crypto';

// Step 1: Get handshake credentials
const baseUrl = 'http://localhost:3010';
const apiKey = 'your-api-key';

const handshakeResponse = await fetch(\`\${baseUrl}/session-handshake\`, {
  method: 'POST',
  headers: {
    'x-api-key': apiKey,
    'x-foundry-url': 'http://localhost:30000',
    'x-world-name': 'my-world',
    'x-username': 'Gamemaster'
  }
});
const { token, publicKey, nonce } = await handshakeResponse.json();

// Step 2: Encrypt password using Node.js crypto (RSA-OAEP with SHA-256)
const password = 'your-password';
const payload = JSON.stringify({ password, nonce });
const encryptedPassword = crypto.publicEncrypt(
  { key: publicKey, padding: crypto.constants.RSA_PKCS1_OAEP_PADDING, oaepHash: 'sha256' },
  Buffer.from(payload, 'utf8')
).toString('base64');

// Step 3: Start the session
const sessionResponse = await fetch(\`\${baseUrl}/start-session\`, {
  method: 'POST',
  headers: {
    'x-api-key': apiKey,
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({ handshakeToken: token, encryptedPassword })
});
const { sessionId, clientId } = await sessionResponse.json();
console.log('Session started:', { sessionId, clientId });`,

    python: `import requests
from cryptography.hazmat.primitives import serialization, hashes
from cryptography.hazmat.primitives.asymmetric import padding
import base64
import json

base_url = 'http://localhost:3010'
api_key = 'your-api-key'

# Step 1: Get handshake credentials
handshake_response = requests.post(
    f'{base_url}/session-handshake',
    headers={
        'x-api-key': api_key,
        'x-foundry-url': 'http://localhost:30000',
        'x-world-name': 'my-world',
        'x-username': 'Gamemaster'
    }
)
handshake_data = handshake_response.json()
token = handshake_data['token']
public_key_pem = handshake_data['publicKey']
nonce = handshake_data['nonce']

# Step 2: Encrypt password using RSA-OAEP with SHA-256
password = 'your-password'
payload = json.dumps({'password': password, 'nonce': nonce})

public_key = serialization.load_pem_public_key(public_key_pem.encode())
encrypted = public_key.encrypt(
    payload.encode(),
    padding.OAEP(
        mgf=padding.MGF1(algorithm=hashes.SHA256()),
        algorithm=hashes.SHA256(),
        label=None
    )
)
encrypted_password = base64.b64encode(encrypted).decode()

# Step 3: Start the session
session_response = requests.post(
    f'{base_url}/start-session',
    headers={'x-api-key': api_key},
    json={'handshakeToken': token, 'encryptedPassword': encrypted_password}
)
session_data = session_response.json()
print('Session started:', session_data)`,

    curl: `# Session creation requires encryption - use the JavaScript, Python, or TypeScript examples.
# 
# The flow is:
# 1. POST /session-handshake to get token, publicKey, nonce
# 2. Encrypt JSON payload { password, nonce } with RSA-OAEP using publicKey
# 3. POST /start-session with { handshakeToken, encryptedPassword }
#
# Example handshake request:
curl -X POST 'http://localhost:3010/session-handshake' \\
  -H "x-api-key: your-api-key" \\
  -H "x-foundry-url: http://localhost:30000" \\
  -H "x-world-name: my-world" \\
  -H "x-username: Gamemaster"`,
    emojicode: `Just don't 😂`
  };
}

describeInMode(false, 'Session', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/session-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`/session-handshake (v${version})`, () => {
      test('returns a handshake token, public key and nonce', async () => {
        const foundryUrl = process.env[`FOUNDRY_V${version}_URL`];
        if (!foundryUrl) {
          throw new Error(`FOUNDRY_V${version}_URL environment variable is required`);
        }
        const worldName = process.env[`FOUNDRY_V${version}_WORLD`] || process.env.TEST_DEFAULT_WORLD || 'test-world';
        const username = process.env.FOUNDRY_USERNAME || 'testuser';
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/session-handshake',
            host: ['{{baseUrl}}'],
            path: ['session-handshake'],
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'x-foundry-url', value: foundryUrl, type: 'text' },
            { key: 'x-world-name', value: worldName, type: 'text' },
            { key: 'x-username', value: username, type: 'text' }
          ]
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/session-handshake'
        );
        // Not captured for the docs: the /start-session example covers this call.

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.token).toBeTruthy();
        expect(captured.response.data.publicKey).toBeTruthy();
        expect(captured.response.data.nonce).toBeTruthy();

        // The start-session test below reads this.
        handshakeData[version] = {
          token: captured.response.data.token,
          publicKey: captured.response.data.publicKey,
          nonce: captured.response.data.nonce
        };
      });
    });

    describe(`/start-session (v${version})`, () => {
      test('starts a headless session and stores its clientId', async () => {
        // The handshake test above fills this.
        const hs = handshakeData[version];
        expect(hs).toBeTruthy();
        
        // ?? not || so an explicitly empty FOUNDRY_PASSWORD (passwordless GM) is sent as-is.
        const password = process.env.FOUNDRY_PASSWORD ?? 'password';
        const payload = JSON.stringify({ password, nonce: hs.nonce });
        const encryptedPassword = crypto.publicEncrypt(
          { key: hs.publicKey, padding: crypto.constants.RSA_PKCS1_OAEP_PADDING, oaepHash: 'sha256' },
          Buffer.from(payload, 'utf8')
        ).toString('base64');
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/start-session',
            host: ['{{baseUrl}}'],
            path: ['start-session'],
          },
          method: 'POST',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              handshakeToken: hs.token,
              encryptedPassword: encryptedPassword,
              ...(process.env.CAPTURE_BROWSER_CONSOLE && { captureBrowserConsole: process.env.CAPTURE_BROWSER_CONSOLE }),
              foundryVersion: version
            }, null, 2)
        }
      };

        const customCodeExamples = generateSessionCodeExamples();

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/start-session',
          { customCodeExamples }
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.clientId).toBeTruthy();

        const clientId = captured.response.data.clientId;
        const sessionId = captured.response.data.sessionId || null;

        // Store session data in globalVariables for other test files.
        // sessionReady is the per-version fail-fast flag: suites refuse to run
        // (multiVersion.requireClientId throws) unless it is true, so a failed
        // /start-session can never let later suites cross-fire into another
        // version's world with an empty/stale clientId.
        setGlobalVariable(version, 'clientId', clientId);
        setGlobalVariable(version, 'sessionReady', true);
        if (sessionId) {
          setGlobalVariable(version, 'sessionId', sessionId);
        }

        if (captured.response.data.existingSession) {
          console.log(`Reusing existing client=${clientId} for v${version}`);
        } else {
          expect(sessionId).toBeTruthy();
          console.log(`Stored clientId=${clientId} and sessionId=${sessionId} for v${version}`);
        }
      }, 90000); // headless Foundry needs time to start
    });

    describe(`dice seeding (v${version})`, () => {
      // Runs here because the session exists by now and nothing has rolled
      // yet. roll-endpoints is 9 files later, and seeding after the first
      // roll would leave that roll's captured example varying between runs.
      test('rolls are made reproducible for this world', async () => {
        const first = await seedDice(getClientId());
        requirePrecondition(
          first !== null,
          `dice seeding on v${version} — /execute-js must be reachable with the ` +
          `execute-js scope, or every captured roll result varies between runs`
        );
        expect(first).toBeGreaterThanOrEqual(0);
        expect(first).toBeLessThan(1);
      });
    });

    describe(`/session (v${version})`, () => {
      test('lists at least one active session', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/session',
            host: ['{{baseUrl}}'],
            path: ['session'],
          },
          method: 'GET',
          header: [
            {
              key: 'x-api-key',
              value: '{{apiKey}}',
              type: 'text'
            }
          ]
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/session'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.activeSessions).toBeTruthy();
        expect(captured.response.data.activeSessions.length).toBeGreaterThan(0);
        
        // Store client details (systemId, etc.) for use by other tests.
        // Match on clientId: a multi-version run has one session per major, and
        // sessions[0] would then attribute another major's world to this one.
        const sessions = captured.response.data.activeSessions;
        if (sessions && sessions.length > 0) {
          const session = sessions.find((s: any) => s.clientId === getClientId());
          requirePrecondition(session, `an active session for clientId ${getClientId()}`);
          if (session.systemId) {
            setGlobalVariable(version, 'systemId', session.systemId);
            console.log(`✅ Stored systemId=${session.systemId} for v${version}`);
          }
          if (session.worldId) {
            setGlobalVariable(version, 'worldId', session.worldId);
          }
          if (session.foundryVersion) {
            setGlobalVariable(version, 'foundryVersion', session.foundryVersion);
            // Before any cell is written this run, so the drift check still
            // compares against the committed captures.
            reportFoundryBuild(version);
          }
        }
      });
    });

  });

});
