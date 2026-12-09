/**
 * Helpers for the suites of the 4.0 parameters: `fields` on GET /get, the
 * player filters of GET /search, `path` on POST /create-folder, and the
 * `folder` inside `data` on POST /create.
 *
 * The module does the work of each of these parameters. A module before 4.0.0
 * ignores them, thus `module4Ready` reads the module version from the world
 * and records a skip for an old module.
 */

import { ApiResponse, makeRequest } from './apiRequest';
import { execJs, js } from './executeJs';
import { ensureSessionToken } from './sessionAuth';
import { recordSkip } from './skips';
import { testVariables } from './testVariables';

const MODULE_ID = 'foundry-rest-api';

/** The name prefix of each document, folder and pack that these suites make. The entity sweep removes `test-` names. */
export const SURFACE_PREFIX = 'test-surface';

const moduleVersions = new Map<string, string>();

/** The version of the REST API module in the world behind `clientId`. */
export async function moduleVersion(clientId: string): Promise<string> {
  const known = moduleVersions.get(clientId);
  if (known !== undefined) return known;
  const version = await execJs<string>(clientId, `return game.modules.get(${js(MODULE_ID)})?.version ?? "";`);
  moduleVersions.set(clientId, String(version ?? ''));
  return moduleVersions.get(clientId)!;
}

/**
 * True when a module of this version has the 4.0 parameters. A build from
 * source has the version `0.0.0-dev`, and that build is the code under test.
 */
export function hasModule4Parameters(version: string): boolean {
  const major = /^(\d+)\./.exec(version);
  if (!major) return true;
  const value = Number(major[1]);
  return value === 0 || value >= 4;
}

/**
 * True when the module has the 4.0 parameters. For an older module it records
 * a skip for `testName` and returns false, and the caller returns.
 *
 * A harness that builds the module from source sets TEST_REQUIRE_MODULE_4=true.
 * An old module is then an error, and no skip hides these suites.
 */
export async function module4Ready(clientId: string, suite: string, testName: string): Promise<boolean> {
  const version = await moduleVersion(clientId);
  if (hasModule4Parameters(version)) return true;
  if (process.env.TEST_REQUIRE_MODULE_4 === 'true') {
    throw new Error(`TEST_REQUIRE_MODULE_4=true, but the world has module ${version}. These tests need module 4.0.0.`);
  }
  recordSkip(suite, testName, `module ${version} is older than 4.0.0, which this parameter needs`);
  return false;
}

export interface CallOptions {
  clientId: string;
  query?: Record<string, string>;
  body?: unknown;
  /** Default: the API key of the test account, which has no Foundry user. */
  apiKey?: string;
}

/** Send one request to a relay route such as `/get`. Each status resolves. */
export function call(method: 'GET' | 'POST' | 'PUT' | 'DELETE', route: string, options: CallOptions): Promise<ApiResponse> {
  const segments = route.replace(/^\//, '').split('/');
  return makeRequest({
    url: {
      raw: `${testVariables.baseUrl}${route}`,
      host: [testVariables.baseUrl],
      path: segments,
      query: [
        { key: 'clientId', value: options.clientId },
        ...Object.entries(options.query ?? {}).map(([key, value]) => ({ key, value })),
      ],
    },
    method,
    header: [
      { key: 'x-api-key', value: options.apiKey ?? testVariables.apiKey, type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' },
    ],
    ...(options.body !== undefined ? { body: { mode: 'raw' as const, raw: JSON.stringify(options.body) } } : {}),
  });
}

/** Make a scoped key that runs each request as one Foundry user. */
export async function createUserBoundKey(name: string, userId: string, scopes: string[]): Promise<{ id: string; key: string }> {
  const sessionToken = await ensureSessionToken();
  const created = await makeRequest({
    url: { raw: `${testVariables.baseUrl}/auth/api-keys`, host: [testVariables.baseUrl], path: ['auth', 'api-keys'] },
    method: 'POST',
    header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
    body: { mode: 'raw', raw: JSON.stringify({ name, scopes, scopedUserId: userId }) },
  });
  if (created.status !== 201 || !created.data?.key) {
    throw new Error(`Could not create the key '${name}': ${created.status} ${JSON.stringify(created.data)}`);
  }
  return { id: String(created.data.id), key: created.data.key as string };
}

/** Delete a key of `createUserBoundKey`. Never throws: cleanup only. */
export async function deleteUserBoundKey(id: string): Promise<void> {
  try {
    const sessionToken = await ensureSessionToken();
    await makeRequest({
      url: { raw: `${testVariables.baseUrl}/auth/api-keys/${id}`, host: [testVariables.baseUrl], path: ['auth', 'api-keys', id] },
      method: 'DELETE',
      header: [{ key: 'Authorization', value: `Bearer ${sessionToken}` }],
    });
  } catch {
    // The account can be gone already.
  }
}

export interface MadeDocument {
  id: string;
  uuid: string;
}

/**
 * Make an actor in the world as the GM. The type is `npc` when the system has
 * it, else the first type of the system.
 */
export function makeActor(clientId: string, name: string, ownership: Record<string, number>, extra: Record<string, unknown> = {}): Promise<MadeDocument> {
  return execJs<MadeDocument>(clientId, `
    const types = (game.documentTypes?.Actor ?? []).filter(t => t !== "base");
    const type = types.includes("npc") ? "npc" : types[0];
    const actor = await Actor.create({ ...${js(extra)}, name: ${js(name)}, type, ownership: ${js(ownership)} });
    return { id: actor.id, uuid: actor.uuid };
  `);
}

/** Make a folder in the world as the GM. */
export function makeFolder(clientId: string, name: string, type: string, parentId: string | null = null): Promise<MadeDocument> {
  return execJs<MadeDocument>(clientId, `
    const folder = await Folder.create({ name: ${js(name)}, type: ${js(type)}, folder: ${js(parentId)} });
    return { id: folder.id, uuid: folder.uuid };
  `);
}

/** Set or clear the assigned character of a user. */
export async function setCharacter(clientId: string, userId: string, actorId: string | null): Promise<void> {
  await execJs(clientId, `
    const user = game.users.get(${js(userId)});
    if (user) await user.update({ character: ${js(actorId)} });
    return true;
  `);
}

/** Delete each document by UUID. A UUID that does not resolve is not an error. Never throws: cleanup only. */
export async function removeDocuments(clientId: string, uuids: Array<string | undefined>): Promise<void> {
  const list = uuids.filter((uuid): uuid is string => !!uuid);
  if (list.length === 0) return;
  try {
    await execJs(clientId, `
      for (const uuid of ${js(list)}) {
        try { const doc = await fromUuid(uuid); if (doc) await doc.delete(); } catch (e) { /* gone */ }
      }
      return true;
    `);
  } catch {
    // The world can be gone already.
  }
}

/**
 * Delete each world document and each folder whose name starts with `prefix`.
 * A folder goes with its subfolders. Never throws: cleanup only.
 */
export async function removeByNamePrefix(clientId: string, prefix: string): Promise<void> {
  try {
    await execJs(clientId, `
      const starts = (name) => typeof name === "string" && name.startsWith(${js(prefix)});
      for (const collection of [game.actors, game.items, game.journal, game.macros]) {
        for (const doc of collection?.filter(d => starts(d.name)) ?? []) {
          try { await doc.delete(); } catch (e) { /* gone */ }
        }
      }
      for (const folder of game.folders?.filter(f => starts(f.name)) ?? []) {
        try { if (game.folders.get(folder.id)) await folder.delete({ deleteSubfolders: true, deleteContents: true }); } catch (e) { /* gone */ }
      }
      return true;
    `);
  } catch {
    // The world can be gone already.
  }
}

/** The names of the world folders that start with `prefix`. */
export function folderNames(clientId: string, prefix: string): Promise<string[]> {
  return execJs<string[]>(clientId, `
    return game.folders.filter(f => typeof f.name === "string" && f.name.startsWith(${js(prefix)})).map(f => f.name);
  `);
}

/** A random marker for a value that a test must not see in an answer. */
export function secretMarker(label: string): string {
  return `SURFACE-${label}-${Math.random().toString(36).slice(2, 10)}${Date.now().toString(36)}`;
}

/** The keys of `value` that are not in `allowed`. */
export function extraKeys(value: Record<string, unknown>, allowed: string[]): string[] {
  return Object.keys(value ?? {}).filter(key => !allowed.includes(key));
}

/**
 * The count fields of a search answer. No count can be more than the number of
 * results that the caller got, or it tells the caller about a hidden document.
 */
export function countFields(answer: Record<string, unknown>): Array<[string, number]> {
  return Object.entries(answer ?? {})
    .filter(([key, value]) => typeof value === 'number' && /^(total|count|returned|matched|totalResults|resultCount)$/i.test(key)) as Array<[string, number]>;
}
