/**
 * Reads public/api-docs.json, so auth-requirements.test.ts and
 * permission-filtering.test.ts cover every route without a hand-kept list.
 *
 * A new route is covered as soon as `pnpm run docs:update` regenerates that
 * file. A hand-kept list would have gone stale the first time it was skipped.
 */

import * as fs from 'fs';
import * as path from 'path';

export interface EndpointParam {
  name: string;
  type: string;       // "string", "number", "boolean", "array", "object"
  location: string;   // "query", "body", "query/body", "params"
  description: string;
  required: boolean;
}

export interface EndpointInfo {
  path: string;
  method: string;
  description: string;
  tag: string;
  requiredParams: EndpointParam[];
  optionalParams: EndpointParam[];
  hasClientId: boolean;
  hasUserId: boolean;
  isSSE: boolean;
}

// Auth routes sit outside the API auth middleware: they are public, or they
// carry a session. Neither answers to x-api-key, so neither is tested for it.
const AUTH_ROUTE_PREFIX = '/auth/';

// These accept a userId but never report an unknown one, so the
// invalid-userId case has nothing to assert.
const SKIP_INVALID_USERID_ENDPOINTS = [
  '/effects/list',   // Returns system effects regardless of userId
  '/upload',         // Custom handler validates file data before userId reaches module
];

// Handlers with their own ValidateParams demand one of several params that
// api-docs.json can only list as optional. Keyed "METHOD /path".
const CUSTOM_REQUIRED_PARAMS: Record<string, Record<string, any>> = {
  'GET /scene': { all: 'true' },
  'PUT /scene': { sceneId: 'fakeScene123' },
  'DELETE /scene': { name: 'fakeScene' },
  'POST /switch-scene': { name: 'fakeScene' },
  'POST /select': { uuids: ['Actor.fakeId12345678'] },
  'POST /execute-js': { script: 'return 1' },
  'GET /user': { id: 'fakeUser123' },
  'PUT /user': { id: 'fakeUser123' },
  'DELETE /user': { id: 'fakeUser123' },
  'GET /get-folder': { name: 'test' },
  'POST /create-folder': { name: 'test', folderType: 'Actor' },
  'DELETE /delete-folder': { folderId: 'fakeFolderId' },
  'POST /upload': { path: 'test', filename: 'test.txt' },
  'GET /sheet': { uuid: 'Actor.fakeId12345678' },
  'GET /search': { query: 'test' },
  // Item/resource endpoints validate actor + item presence before the module
  // reaches the userId check, so supply both to exercise invalid-userId handling.
  'POST /add-item': { actorUuid: 'Actor.fakeId12345678', itemUuid: 'Item.fakeId12345678' },
  'POST /add-resource': { actorUuid: 'Actor.fakeId12345678' },
};

let cachedEndpoints: EndpointInfo[] | null = null;

/** Every route in api-docs.json. Read once per process. */
export function loadEndpoints(): EndpointInfo[] {
  if (cachedEndpoints) return cachedEndpoints;

  const docsPath = path.join(__dirname, '../../public/api-docs.json');
  // An empty list gives the two sweep suites no test, and they then pass with
  // nothing checked.
  if (!fs.existsSync(docsPath)) {
    throw new Error(`api-docs.json not found at ${docsPath}. Run: pnpm run docs:update`);
  }

  const raw = JSON.parse(fs.readFileSync(docsPath, 'utf8'));
  const endpoints: EndpointInfo[] = [];

  for (const ep of raw.endpoints || []) {
    const requiredParams: EndpointParam[] = (ep.requiredParameters || []).map((p: any) => ({
      name: p.name,
      type: p.type || 'string',
      location: p.location || 'body',
      description: p.description || '',
      required: true,
    }));

    const optionalParams: EndpointParam[] = (ep.optionalParameters || []).map((p: any) => ({
      name: p.name,
      type: p.type || 'string',
      location: p.location || 'query',
      description: p.description || '',
      required: false,
    }));

    const allParams = [...requiredParams, ...optionalParams];
    const hasClientId = allParams.some(p => p.name === 'clientId');
    const hasUserId = allParams.some(p => p.name === 'userId');
    const isSSE = (ep.path || '').includes('/subscribe');

    endpoints.push({
      path: ep.path,
      method: (ep.method || 'GET').toUpperCase(),
      description: ep.description || '',
      tag: ep.tag || '',
      requiredParams,
      optionalParams,
      hasClientId,
      hasUserId,
      isSSE,
    });
  }

  cachedEndpoints = endpoints;
  console.log(`  Loaded ${endpoints.length} endpoints from api-docs.json`);
  return endpoints;
}

/**
 * A stand-in value for one param. Its only job is to get past the handler's
 * required-param check, so the test can reach the behaviour it came for.
 */
export function dummyParamValue(name: string, type: string): any {
  switch (name) {
    case 'clientId': return '{{clientId}}';
    case 'uuid': return 'Actor.fakeId12345678';
    case 'actorUuid': return 'Actor.fakeId12345678';
    case 'sourceActorUuid': return 'Actor.fakeId12345678';
    case 'targetActorUuid': return 'Actor.fakeId12345679';
    case 'itemUuid': return 'Item.fakeId12345678';
    case 'query': return 'test';
    case 'formula': return '1d20';
    case 'entityType': return 'Actor';
    case 'documentType': return 'Actor';
    case 'content': return 'test';
    case 'name': return 'test';
    case 'folderId': return 'fakeFolder123';
    case 'folderType': return 'Actor';
    case 'attribute': return 'name';
    case 'sceneId': return 'fakeScene123';
    case 'script': return 'return 1';
    case 'skill': return 'acr';
    case 'ability': return 'str';
    case 'damage': return 10;
    case 'amount': return 1;
    case 'data': return { name: 'test' };
    case 'details': return ['resources'];
    case 'currency': return type === 'object' ? { gp: 1 } : 'gp';
    case 'statusId': return 'poisoned';
    case 'documentId': return 'fakeDoc123';
    case 'hooks': return 'updateActor';
  }

  switch (type) {
    case 'number': return 1;
    case 'boolean': return true;
    case 'array': return ['test'];
    case 'object': return { name: 'test' };
    default: return 'test-value';
  }
}

export function isAuthRoute(ep: EndpointInfo): boolean {
  return ep.path.startsWith(AUTH_ROUTE_PREFIX);
}

export function shouldSkipInvalidUserId(ep: EndpointInfo): boolean {
  return SKIP_INVALID_USERID_ENDPOINTS.includes(ep.path);
}

export function getCustomRequiredParams(method: string, path: string): Record<string, any> {
  return CUSTOM_REQUIRED_PARAMS[`${method} ${path}`] || {};
}

/** A value for a Chi path parameter such as `{documentType}`. */
export function resolvePathParam(name: string): string {
  switch (name) {
    case 'documentType': return 'Token';
    case 'messageId': return 'fakeMsg123';
    case 'uuid': return 'Actor.fakeId12345678';
    default: return 'dummy';
  }
}
