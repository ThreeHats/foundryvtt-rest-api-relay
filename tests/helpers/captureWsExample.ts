/**
 * The WebSocket half of the example capture. Mirrors captureExample, but keys
 * on message type instead of method+path.
 */

import { attributeVersion } from './multiVersion';
import { writeMatrixCells } from './matrixCells';
import * as fs from 'fs';
import * as path from 'path';

interface CapturedWsExample {
  messageType: string;
  description: string;
  /** Set by captureWsExample; stripped before anything is written. */
  __version?: string;
  request: Record<string, any>;
  response: Record<string, any>;
  codeExamples: {
    javascript: string;
    python: string;
    typescript: string;
  };
}

/** Keep one request/response pair, with a sample in each language. */
export function captureWsExample(
  messageType: string,
  description: string,
  request: Record<string, any>,
  response: Record<string, any>,
  wsUrl: string
): CapturedWsExample {
  return {
    messageType,
    description,
    __version: attributeVersion({ request, response, wsUrl }),
    request,
    response,
    codeExamples: {
      javascript: generateJsWsExample(messageType, request, wsUrl),
      python: generatePythonWsExample(messageType, request, wsUrl),
      typescript: generateTsWsExample(messageType, request, wsUrl),
    },
  };
}

function generateJsWsExample(type: string, request: Record<string, any>, wsUrl: string): string {
  const msg = JSON.stringify({ ...request, type, requestId: 'unique-id' }, null, 2);
  return `const ws = new WebSocket('${wsUrl}?clientId=YOUR_CLIENT_ID');

ws.onopen = () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
};

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify(${msg.replace(/\n/g, '\n    ')}));
  }
  if (data.type === '${type}-result') {
    console.log(data);
  }
};`;
}

function generatePythonWsExample(type: string, request: Record<string, any>, wsUrl: string): string {
  const msg = JSON.stringify({ ...request, type, requestId: 'unique-id' });
  // true/false/null are not Python literals.
  const pyMsg = msg.replace(/\btrue\b/g, 'True').replace(/\bfalse\b/g, 'False').replace(/\bnull\b/g, 'None');
  return `import asyncio
import websockets
import json

async def main():
    uri = '${wsUrl}?clientId=YOUR_CLIENT_ID'
    async with websockets.connect(uri) as ws:
        # Send the auth message first: the token must not be in the URL
        await ws.send(json.dumps({'type': 'auth', 'token': 'YOUR_API_KEY'}))
        connected = json.loads(await ws.recv())
        if connected.get('type') != 'connected':
            raise Exception('Auth failed')
        await ws.send(json.dumps(${pyMsg}))
        response = await ws.recv()
        data = json.loads(response)
        print(data)

asyncio.run(main())`;
}

function generateTsWsExample(type: string, request: Record<string, any>, wsUrl: string): string {
  const msg = JSON.stringify({ ...request, type, requestId: 'unique-id' }, null, 2);
  return `import WebSocket from 'ws';

const ws = new WebSocket('${wsUrl}?clientId=YOUR_CLIENT_ID');

ws.on('open', () => {
  // Send the auth message first: the token must not be in the URL
  ws.send(JSON.stringify({ type: 'auth', token: 'YOUR_API_KEY' }));
});

ws.on('message', (raw: string) => {
  const data = JSON.parse(raw);
  if (data.type === 'connected') {
    // Now send your request
    ws.send(JSON.stringify(${msg.replace(/\n/g, '\n    ')}));
  }
  if (data.type === '${type}-result') {
    console.log(data);
  }
});`;
}

// Redaction happens before anything is written, so no committed example can
// hold a real key, token, email or private hostname.
// eslint-disable-next-line @typescript-eslint/no-var-requires
const { sanitizeObject, sanitizeString, canonicalizeDocumentIds, canonicalizeTimestamps, canonicalizeRowIds,
  sortUnorderedCollections } = require('../../scripts/shared/sanitize');

function sanitizeWsExample(example: CapturedWsExample): CapturedWsExample {
  // The same canonicalization the REST path applies. Document ids come from
  // crypto.getRandomValues and change every run; Foundry returns ownership
  // maps unordered. Both once made these the last churning examples.
  return canonicalizeRowIds(canonicalizeTimestamps(sortUnorderedCollections(canonicalizeDocumentIds({
    ...example,
    request: sanitizeObject(example.request),
    response: sanitizeObject(example.response),
    codeExamples: {
      javascript: sanitizeString(example.codeExamples.javascript),
      python: sanitizeString(example.codeExamples.python),
      typescript: sanitizeString(example.codeExamples.typescript),
    },
  }))));
}

/** Deduplicate by message type, redact, write. */
function writeWsSet(examples: CapturedWsExample[], outputPath: string): void {
  const dir = path.dirname(outputPath);
  if (!fs.existsSync(dir)) {
    fs.mkdirSync(dir, { recursive: true });
  }
  const seen = new Map<string, CapturedWsExample>();
  for (const example of examples) {
    if (!seen.has(example.messageType)) {
      const { __version, ...rest } = example;
      seen.set(example.messageType, sanitizeWsExample(rest as CapturedWsExample));
    }
  }
  fs.writeFileSync(outputPath, JSON.stringify(Array.from(seen.values()), null, 2));
}

export function saveWsExamples(examples: CapturedWsExample[], outputPath: string): void {
  writeWsSet(examples, outputPath);
  writeMatrixCells(examples, outputPath, writeWsSet);
}
