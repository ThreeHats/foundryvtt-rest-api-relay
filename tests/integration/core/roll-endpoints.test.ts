/**
 * @description Dice rolls, roll history and the roll event stream
 * @endpoints POST /roll, GET /rolls, GET /lastroll, GET /rolls/subscribe
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables';
import { ApiRequestConfig, makeRequest } from '../../helpers/apiRequest';
import { ensureSessionToken } from '../../helpers/sessionAuth';
import { requirePrecondition } from '../../helpers/skips';
import { createWorldUser, deleteWorldUser, WorldUser } from '../../helpers/worldUsers';
import { execJs, js } from '../../helpers/executeJs';
import * as path from 'path';

const capturedExamples: any[] = [];

/**
 * Code examples for the SSE /rolls/subscribe endpoint.
 * Each language needs its own SSE client, thus these samples are hand-written.
 */
function generateRollSSECodeExamples() {
  return {
    javascript: `const { EventSource } = require('eventsource'); // npm install eventsource

const baseUrl = 'http://localhost:3010';
const apiKey = 'your-api-key-here';
const url = \`\${baseUrl}/rolls/subscribe?clientId=your-client-id\`;

// eventsource v4 uses a custom fetch function to inject headers
const eventSource = new EventSource(url, {
  fetch: (input, init) => fetch(input, {
    ...init,
    headers: { ...init?.headers, 'x-api-key': apiKey }
  })
});

eventSource.addEventListener('connected', (event) => {
  const data = JSON.parse(event.data);
  console.log('Connected:', data.clientId);
});

eventSource.addEventListener('roll', (event) => {
  const roll = JSON.parse(event.data);
  const dice = roll.dice?.map(d =>
    \`\${d.results.map(r => \`\${r.result}\${r.active ? '' : '(dropped)'}\`).join(', ')} (d\${d.faces})\`
  ).join(' + ') || '';
  console.log(\`[\${roll.user?.name}] \${roll.formula} = \${roll.rollTotal}\${roll.isCritical ? ' CRITICAL!' : ''}\${roll.isFumble ? ' FUMBLE!' : ''}\`);
  if (roll.flavor) console.log(\`  Flavor: \${roll.flavor}\`);
  if (dice) console.log(\`  Dice: \${dice}\`);
});

eventSource.onerror = (error) => {
  console.error('SSE error:', error);
};

// To disconnect later:
// eventSource.close();`,

    curl: `# Connect to the roll SSE stream (streams events until interrupted with Ctrl+C)
curl -N 'http://localhost:3010/rolls/subscribe?clientId=your-client-id' \\
  -H "x-api-key: your-api-key-here" \\
  -H "Accept: text/event-stream"

# Example output:
# event: connected
# data: {"clientId":"your-client-id"}
#
# event: roll
# data: {"id":"abc123","user":{"id":"xyz","name":"GM"},"formula":"1d20+5","rollTotal":18,"isCritical":false,"isFumble":false,"dice":[{"faces":20,"results":[{"result":13,"active":true}]}],"flavor":"Attack Roll","timestamp":1234567890}`,

    python: `import sseclient  # pip install sseclient-py
import requests
import json

base_url = 'http://localhost:3010'
url = f'{base_url}/rolls/subscribe'
params = {'clientId': 'your-client-id'}
headers = {
    'x-api-key': 'your-api-key-here',
    'Accept': 'text/event-stream'
}

# Connect to the SSE stream
response = requests.get(url, params=params, headers=headers, stream=True)
client = sseclient.SSEClient(response)

for event in client.events():
    data = json.loads(event.data)

    if event.event == 'connected':
        print(f'Connected: {data["clientId"]}')
    elif event.event == 'roll':
        user = (data.get('user') or {}).get('name', '?')
        crit = ' CRITICAL!' if data.get('isCritical') else ''
        fumble = ' FUMBLE!' if data.get('isFumble') else ''
        print(f'[{user}] {data["formula"]} = {data["rollTotal"]}{crit}{fumble}')
        if data.get('flavor'):
            print(f'  Flavor: {data["flavor"]}')
        for d in data.get('dice', []):
            results = ', '.join(
                f'{r["result"]}{"" if r.get("active", True) else "(dropped)"}'
                for r in d.get('results', [])
            )
            print(f'  Dice: {results} (d{d["faces"]})')`,

    typescript: `// npm install eventsource
import { EventSource } from 'eventsource';

const baseUrl = 'http://localhost:3010';
const apiKey = 'your-api-key-here';
const url = \`\${baseUrl}/rolls/subscribe?clientId=your-client-id\`;

// eventsource v4 uses a custom fetch function to inject headers
const eventSource = new EventSource(url, {
  fetch: (input, init) => fetch(input, {
    ...init,
    headers: { ...init?.headers, 'x-api-key': apiKey }
  })
});

interface RollEvent {
  id: string;
  messageId: string;
  user: { id: string; name: string };
  speaker: any;
  flavor: string;
  rollTotal: number;
  formula: string;
  isCritical: boolean;
  isFumble: boolean;
  dice: { faces: number; results: { result: number; active: boolean }[] }[];
  timestamp: number;
}

eventSource.addEventListener('connected', (event: MessageEvent) => {
  const data = JSON.parse(event.data);
  console.log('Connected:', data.clientId);
});

eventSource.addEventListener('roll', (event: MessageEvent) => {
  const roll: RollEvent = JSON.parse(event.data);
  const dice = roll.dice?.map(d =>
    \`\${d.results.map(r => \`\${r.result}\${r.active ? '' : '(dropped)'}\`).join(', ')} (d\${d.faces})\`
  ).join(' + ') || '';
  console.log(\`[\${roll.user?.name}] \${roll.formula} = \${roll.rollTotal}\${roll.isCritical ? ' CRITICAL!' : ''}\${roll.isFumble ? ' FUMBLE!' : ''}\`);
  if (roll.flavor) console.log(\`  Flavor: \${roll.flavor}\`);
  if (dice) console.log(\`  Dice: \${dice}\`);
});

eventSource.onerror = (error) => {
  console.error('SSE error:', error);
};

// To disconnect: eventSource.close();`,

    emojicode: `Just don't 😂`
  };
}

/** Create a scoped key bound to one Foundry user. Gives the key and its ID. */
async function createBoundKey(name: string, userId: string, scopes: string[]): Promise<{ id: string; key: string }> {
  const sessionToken = await ensureSessionToken();
  const created = await makeRequest({
    url: { raw: `${testVariables.baseUrl}/auth/api-keys`, host: [testVariables.baseUrl], path: ['auth', 'api-keys'] },
    method: 'POST',
    header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
    body: { mode: 'raw', raw: JSON.stringify({ name, scopes, scopedUserId: userId }) },
  } as ApiRequestConfig);
  if (created.status !== 201) {
    throw new Error(`Could not create the key '${name}': ${created.status} ${JSON.stringify(created.data)}`);
  }
  return { id: String(created.data.id), key: created.data.key as string };
}

async function deleteKey(id: string): Promise<void> {
  try {
    const sessionToken = await ensureSessionToken();
    await makeRequest({
      url: { raw: `${testVariables.baseUrl}/auth/api-keys/${id}`, host: [testVariables.baseUrl], path: ['auth', 'api-keys', id] },
      method: 'DELETE',
      header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
    } as ApiRequestConfig);
  } catch {
    // Cleanup only.
  }
}

async function postRoll(clientId: string, apiKey: string, body: Record<string, unknown>) {
  return makeRequest({
    url: {
      raw: `${testVariables.baseUrl}/roll`,
      host: [testVariables.baseUrl],
      path: ['roll'],
      query: [{ key: 'clientId', value: clientId }],
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: apiKey },
      { key: 'Content-Type', value: 'application/json' },
    ],
    body: { mode: 'raw', raw: JSON.stringify(body) },
  } as ApiRequestConfig);
}

async function getRolls(clientId: string, apiKey: string, route: 'rolls' | 'lastroll') {
  return makeRequest({
    url: {
      raw: `${testVariables.baseUrl}/${route}`,
      host: [testVariables.baseUrl],
      path: [route],
      query: [{ key: 'clientId', value: clientId }],
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: apiKey }],
  } as ApiRequestConfig);
}

describe('Roll', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/roll-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`/roll (v${version})`, () => {
      test('rolls a formula and returns the total, dice and crit/fumble flags', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/roll',
            host: ['{{baseUrl}}'],
            path: ['roll'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              }
            ]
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
              formula: '2d20kh',
              flavor: 'Test Roll',
              createChatMessage: true
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/roll'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('roll');
        expect(captured.response.data.data.roll).toHaveProperty('formula');
        expect(captured.response.data.data.roll).toHaveProperty('total');
        expect(captured.response.data.data.roll).toHaveProperty('isCritical');
        expect(captured.response.data.data.roll).toHaveProperty('isFumble');
        expect(captured.response.data.data.roll).toHaveProperty('dice');

        // The /rolls and /lastroll tests compare their totals against this.
        setGlobalVariable(version, 'lastRollTotal', captured.response.data.data.roll.total);
      });
    });

    describe(`/rolls (v${version})`, () => {
      test('lists recent rolls with the newest first', async () => {
        setVariable('clientId', getClientId());

        // Wait for Foundry to commit the roll to chat history (async on Foundry side)
        await new Promise((resolve) => setTimeout(resolve, 500));

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/rolls',
            host: ['{{baseUrl}}'],
            path: ['rolls'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'limit',
                value: '20',
              }
            ]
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
          '/rolls'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(Array.isArray(captured.response.data.data)).toBe(true);
        expect(captured.response.data.data.length).toBeLessThanOrEqual(20);
        expect(captured.response.data.data.length).toBeGreaterThan(0);
        expect(captured.response.data.data[0]).toHaveProperty('formula');
        expect(captured.response.data.data[0]).toHaveProperty('rollTotal', getGlobalVariable(version, 'lastRollTotal'));
        expect(captured.response.data.data[0]).toHaveProperty('isCritical');
        expect(captured.response.data.data[0]).toHaveProperty('isFumble');
        expect(captured.response.data.data[0]).toHaveProperty('dice');
      });
    });

    describe(`/lastroll (v${version})`, () => {
      test('returns the newest roll with its total and dice', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/lastroll',
            host: ['{{baseUrl}}'],
            path: ['lastroll'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              }
            ]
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
          '/lastroll'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('formula');
        expect(captured.response.data.data).toHaveProperty('rollTotal', getGlobalVariable(version, 'lastRollTotal'));
        expect(captured.response.data.data).toHaveProperty('isCritical');
        expect(captured.response.data.data).toHaveProperty('isFumble');
        expect(captured.response.data.data).toHaveProperty('dice');
      });
    });

    describe(`GET /rolls/subscribe - SSE connection (v${version})`, () => {
      test('streams a connected event, then the roll event for a new roll', async () => {
        setVariable('clientId', getClientId());

        const axios = (await import('axios')).default;
        const baseUrl = testVariables.baseUrl;
        const clientId = getClientId();
        const apiKey = testVariables.apiKey;

        const sseResponse = await axios({
          url: `${baseUrl}/rolls/subscribe?clientId=${clientId}`,
          method: 'GET',
          headers: { 'x-api-key': apiKey },
          responseType: 'stream',
          timeout: 15000,
          validateStatus: () => true
        });

        expect(sseResponse.status).toBe(200);
        expect(sseResponse.headers['content-type']).toBe('text/event-stream');
        expect(sseResponse.headers['cache-control']).toBe('no-cache');
        expect(sseResponse.headers['connection']).toBe('keep-alive');

        // The roll must come after the stream opens, or the event is lost.
        const rollEvent = await new Promise<{ connected: string; roll: string }>((resolve, reject) => {
          let buffer = '';
          let connected = '';
          let rollTriggered = false;

          const timer = setTimeout(() => {
            sseResponse.data.destroy();
            reject(new Error(`Timed out waiting for roll SSE event. Buffer: ${buffer}`));
          }, 10000);

          sseResponse.data.on('data', async (chunk: Buffer) => {
            buffer += chunk.toString();

            if (!rollTriggered && buffer.includes('event: connected')) {
              rollTriggered = true;
              connected = buffer;

              try {
                await axios({
                  url: `${baseUrl}/roll?clientId=${clientId}`,
                  method: 'POST',
                  headers: {
                    'x-api-key': apiKey,
                    'Content-Type': 'application/json'
                  },
                  data: { formula: '1d20', flavor: 'SSE Test Roll', createChatMessage: true }
                });
              } catch (err) {
                clearTimeout(timer);
                sseResponse.data.destroy();
                reject(new Error(`Failed to trigger roll: ${err}`));
              }
            }

            if (rollTriggered && buffer.includes('event: roll')) {
              clearTimeout(timer);
              sseResponse.data.destroy();
              resolve({ connected, roll: buffer });
            }
          });

          sseResponse.data.on('error', (err: Error) => {
            if (!err.message.includes('aborted') && !err.message.includes('destroyed')) {
              clearTimeout(timer);
              reject(err);
            }
          });
        });

        expect(rollEvent.connected).toContain('event: connected');
        expect(rollEvent.connected).toContain(clientId);
        expect(rollEvent.roll).toContain('event: roll');
        expect(rollEvent.roll).toContain('formula');
        expect(rollEvent.roll).toContain('rollTotal');
        expect(rollEvent.roll).toContain('1d20');

        // captureExample cannot record a stream, thus this test builds the example.
        capturedExamples.push({
          endpoint: '/rolls/subscribe',
          method: 'GET',
          description: '/rolls/subscribe',
          request: {
            url: `${baseUrl}/rolls/subscribe?clientId=${clientId}`,
            method: 'GET',
            headers: { 'x-api-key': apiKey }
          },
          response: {
            status: 200,
            data: { event: 'connected', data: { clientId } }
          },
          codeExamples: generateRollSSECodeExamples()
        });
      }, 20000);
    });

    // A key bound to a Foundry user gets what that user can see in Foundry. The
    // example captures stay out of this block, thus the docs do not change.
    describe(`Roll visibility for a user-bound key (v${version})`, () => {
      let reader: WorldUser | null = null;
      let other: WorldUser | null = null;
      let outsider: WorldUser | null = null;
      const keyIds: string[] = [];
      let readerKey = '';
      let outsiderKey = '';

      beforeAll(async () => {
        const clientId = getClientId();
        requirePrecondition(clientId, 'a connected Foundry client for this version');
        reader = await createWorldUser(clientId, 'rest-api-roll-reader');
        other = await createWorldUser(clientId, 'rest-api-roll-other');
        outsider = await createWorldUser(clientId, 'rest-api-roll-outsider');

        const readerCreated = await createBoundKey('roll stream reader', reader.id, ['events:subscribe', 'roll:read']);
        keyIds.push(readerCreated.id);
        readerKey = readerCreated.key;
        const outsiderCreated = await createBoundKey('roll list outsider', outsider.id, ['roll:read']);
        keyIds.push(outsiderCreated.id);
        outsiderKey = outsiderCreated.key;
      }, 60000);

      afterAll(async () => {
        for (const id of keyIds) await deleteKey(id);
        const clientId = getClientId();
        for (const user of [reader, other, outsider]) {
          if (user) await deleteWorldUser(clientId, user.id);
        }
      }, 60000);

      test('the roll stream gives a public roll of another user and no blind roll', async () => {
        const clientId = getClientId();
        const axios = (await import('axios')).default;
        const publicFlavor = `visibility public v${version}`;
        const blindFlavor = `visibility blind v${version}`;
        const endFlavor = `visibility end v${version}`;

        const openStream = async (apiKey: string) => {
          const response = await axios({
            url: `${testVariables.baseUrl}/rolls/subscribe?clientId=${clientId}`,
            method: 'GET',
            headers: { 'x-api-key': apiKey },
            responseType: 'stream',
            timeout: 30000,
            validateStatus: () => true,
          });
          expect(response.status).toBe(200);
          let received = '';
          let onConnected: () => void = () => {};
          const connected = new Promise<void>((resolve) => { onConnected = resolve; });
          const done = new Promise<string>((resolve, reject) => {
            const timer = setTimeout(() => {
              response.data.destroy();
              reject(new Error(`Timed out waiting for the end roll. Buffer: ${received}`));
            }, 25000);
            response.data.on('data', (chunk: Buffer) => {
              received += chunk.toString();
              if (received.includes('event: connected')) onConnected();
              if (received.includes(endFlavor)) {
                clearTimeout(timer);
                response.data.destroy();
                resolve(received);
              }
            });
            response.data.on('error', (err: Error) => {
              if (!err.message.includes('aborted') && !err.message.includes('destroyed')) {
                clearTimeout(timer);
                reject(err);
              }
            });
          });
          return { connected, done, close: () => response.data.destroy() };
        };

        const readerStream = await openStream(readerKey);
        const controlStream = await openStream(testVariables.apiKey);
        try {
          await Promise.all([readerStream.connected, controlStream.connected]);

          const publicRoll = await postRoll(clientId, testVariables.apiKey, {
            formula: '1d6', flavor: publicFlavor, createChatMessage: true, userId: other!.id,
          });
          expect(publicRoll.status).toBe(200);

          const blind = await execJs(clientId, `
            const roll = await new Roll("1d4").evaluate();
            const data = await roll.toMessage({ flavor: ${js(blindFlavor)}, author: ${js(reader!.id)} }, { create: false });
            data.whisper = [game.user.id];
            data.blind = true;
            const message = await ChatMessage.create(data);
            return message.blind;
          `);
          expect(blind).toBe(true);

          const endRoll = await postRoll(clientId, testVariables.apiKey, {
            formula: '1d6', flavor: endFlavor, createChatMessage: true,
          });
          expect(endRoll.status).toBe(200);

          const [readerBuffer, controlBuffer] = await Promise.all([readerStream.done, controlStream.done]);

          const blindEvents = controlBuffer
            .split('\n')
            .filter((line) => line.startsWith('data: ') && line.includes(blindFlavor))
            .map((line) => JSON.parse(line.slice('data: '.length)));
          expect(blindEvents).toHaveLength(1);
          const blindBody = blindEvents[0].data ?? blindEvents[0];
          expect(blindBody).toHaveProperty('blind', true);
          expect(Array.isArray(blindBody.whisper)).toBe(true);
          expect(blindBody.whisper.length).toBeGreaterThan(0);
          expect(blindBody.whisper).not.toContain(reader!.id);

          expect(readerBuffer).toContain(publicFlavor);
          expect(readerBuffer).not.toContain(blindFlavor);
        } finally {
          readerStream.close();
          controlStream.close();
        }
      }, 40000);

      test('a whispered roll gives rollMode gm and the whisper list, and a third player does not list it', async () => {
        const clientId = getClientId();
        const flavor = `visibility whisper v${version}`;

        const rolled = await postRoll(clientId, testVariables.apiKey, {
          formula: '1d8', flavor, createChatMessage: true, whisper: [other!.name],
        });
        expect(rolled.status).toBe(200);
        const rollId = rolled.data.data.id;

        await new Promise((resolve) => setTimeout(resolve, 500));

        const last = await getRolls(clientId, testVariables.apiKey, 'lastroll');
        expect(last.status).toBe(200);
        expect(last.data.data).toHaveProperty('id', rollId);
        expect(last.data.data).toHaveProperty('rollMode', 'gm');
        expect(last.data.data.whisper).toContain(other!.id);
        expect(last.data.data).toHaveProperty('blind', false);

        const listed = await getRolls(clientId, outsiderKey, 'rolls');
        expect(listed.status).toBe(200);
        const ids = (listed.data.data as any[]).map((r) => r.id);
        expect(ids).not.toContain(rollId);
      }, 30000);
    });

  });

});
