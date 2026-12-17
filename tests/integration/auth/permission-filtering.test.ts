/**
 * @description How the relay filters results by Foundry user.
 *
 * The endpoints that accept `userId` come from api-docs.json. Two contracts:
 * 1. An unknown userId gives 400 "User not found" on every one of them.
 * 2. A non-GM sees less than the GM does.
 *
 * After you add an endpoint, run `pnpm run docs:update` and these
 * tests cover it. The player tests create their own non-GM user in the world.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { forEachVersion, tryGetClientId } from '../../helpers/multiVersion';
import { getEntityUuid } from '../../helpers/testEntities';
import { execJs, js } from '../../helpers/executeJs';
import { WorldUser, createWorldUser, deleteWorldUser } from '../../helpers/worldUsers';
import { WsTestClient } from '../../helpers/wsClient';
import {
  SURFACE_PREFIX, CallOptions, MadeDocument, call, countFields, createUserBoundKey, deleteUserBoundKey, extraKeys,
  folderNames, makeActor, makeFolder, module4Ready, removeByNamePrefix, removeDocuments, secretMarker, setCharacter,
} from '../../helpers/apiSurface';
import {
  loadEndpoints, dummyParamValue, resolvePathParam,
  isAuthRoute, shouldSkipInvalidUserId, getCustomRequiredParams
} from '../../helpers/endpointMetadata';

interface UserIdEndpoint {
  path: string;
  method: string;
  requiredParams: Array<{ name: string; location: string; type: string }>;
}

/**
 * Discover endpoints that accept userId from api-docs.json.
 */
function extractUserIdEndpoints(): UserIdEndpoint[] {
  const allEndpoints = loadEndpoints();
  return allEndpoints
    .filter(ep => ep.hasUserId && !ep.isSSE && !isAuthRoute(ep) && !shouldSkipInvalidUserId(ep))
    .map(ep => ({
      path: ep.path,
      method: ep.method,
      requiredParams: ep.requiredParams.map(p => ({
        name: p.name,
        location: p.location,
        type: p.type,
      })),
    }));
}

function dummyValue(name: string, type: string = 'string'): any {
  return dummyParamValue(name, type);
}

// Custom validator params are centralized in endpointMetadata.ts

/**
 * Build a request config for an endpoint with all required params satisfied,
 * plus the given userId.
 */
function buildRequest(endpoint: UserIdEndpoint, userId: string): ApiRequestConfig {
  // Handle path params like {documentType} (Chi style)
  const testPath = endpoint.path.replace(/\{(\w+)\}/g, (_m, name) => resolvePathParam(name));

  const queryParams: Array<{ key: string; value: string }> = [
    { key: 'userId', value: userId }
  ];
  const bodyData: Record<string, any> = {};

  for (const p of endpoint.requiredParams) {
    if (p.name === 'clientId') {
      queryParams.push({ key: 'clientId', value: '{{clientId}}' });
    } else if (p.location === 'query' || endpoint.method === 'GET') {
      // GET requests have no body: all params go in query
      const val = dummyValue(p.name, p.type);
      queryParams.push({ key: p.name, value: typeof val === 'object' ? JSON.stringify(val) : String(val) });
    } else {
      bodyData[p.name] = dummyValue(p.name, p.type);
    }
  }

  // clientId must be in the query even when it is not a declared param.
  if (!queryParams.some(q => q.key === 'clientId')) {
    queryParams.push({ key: 'clientId', value: '{{clientId}}' });
  }

  // Apply custom required params for endpoints with custom validation.
  // These go in query for GET/DELETE (DELETE handlers typically read from query),
  // and in body for POST/PUT.
  const customParams = getCustomRequiredParams(endpoint.method, endpoint.path);
  for (const [k, v] of Object.entries(customParams)) {
    if (endpoint.method === 'GET' || endpoint.method === 'DELETE') {
      if (!queryParams.some(q => q.key === k)) {
        queryParams.push({ key: k, value: typeof v === 'object' ? JSON.stringify(v) : String(v) });
      }
    } else {
      if (!(k in bodyData)) {
        bodyData[k] = v;
      }
    }
  }

  const config: ApiRequestConfig = {
    url: {
      raw: `{{baseUrl}}${testPath}`,
      host: ['{{baseUrl}}'],
      path: [testPath.replace(/^\//, '')],
      query: queryParams
    },
    method: endpoint.method as any,
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' }
    ]
  };

  if (['POST', 'PUT', 'PATCH', 'DELETE'].includes(endpoint.method)) {
    config.body = { mode: 'raw', raw: JSON.stringify(bodyData) };
  }

  return config;
}

const userIdEndpoints = extractUserIdEndpoints();

// Paths left out of the invalid-userId sweep. Empty: every endpoint that
// accepts userId must validate it.
const SKIP_INVALID_USERID: string[] = [];

describe('Permission Filtering', () => {

  forEachVersion((version, getClientId) => {

    describe(`Invalid userId (v${version})`, () => {
      const testableEndpoints = userIdEndpoints.filter(
        e => !SKIP_INVALID_USERID.includes(e.path)
      );

      testableEndpoints.forEach(endpoint => {
        test(`${endpoint.method} ${endpoint.path} - 400 "User not found" for an unknown userId`, async () => {
          setVariable('clientId', getClientId());

          const config = buildRequest(endpoint, 'nonexistent-user-xyz-99999');
          const resolved = replaceVariables(config, testVariables);
          const response = await makeRequest(resolved);

          expect(response.status).toBe(400);
          expect(response.data).toHaveProperty('error');
          expect(response.data.error).toContain('User not found');
        });
      });
    });

    describe(`Player filtering (v${version})`, () => {
      let gmUserId: string = '';
      let foundPlayerUserId: string = '';
      const testPlayerName = `permission-test-player-v${version}`;

      beforeAll(async () => {
        const clientId = getClientId();
        setVariable('clientId', clientId);

        // Create ephemeral non-GM player for permission tests
        const createConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/user',
            host: ['{{baseUrl}}'],
            path: ['user'],
            query: [{ key: 'clientId', value: '{{clientId}}' }],
          },
          method: 'POST',
          header: [{ key: 'x-api-key', value: '{{apiKey}}' }],
          body: { mode: 'raw', raw: JSON.stringify({ name: testPlayerName, role: 1 }) },
        };
        const createResp = await makeRequest(replaceVariables(createConfig, testVariables));
        if (createResp.status === 200) {
          foundPlayerUserId = createResp.data?.data?.id ?? '';
        }

        const playersConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/players',
            host: ['{{baseUrl}}'],
            path: ['players'],
            query: [{ key: 'clientId', value: '{{clientId}}' }],
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}' }],
        };
        const playersResp = await makeRequest(replaceVariables(playersConfig, testVariables));
        if (playersResp.status === 200) {
          const gm = (playersResp.data?.users ?? []).find((u: any) => u.isGM);
          if (gm) gmUserId = gm.id;
        }
      });

      afterAll(async () => {
        if (!foundPlayerUserId) return;
        const clientId = getClientId();
        if (!clientId) return;
        setVariable('clientId', clientId);
        const deleteConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/user',
            host: ['{{baseUrl}}'],
            path: ['user'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'id', value: foundPlayerUserId },
            ],
          },
          method: 'DELETE',
          header: [{ key: 'x-api-key', value: '{{apiKey}}' }],
        };
        await makeRequest(replaceVariables(deleteConfig, testVariables)).catch(() => {});
      });

      test('GET /players confirms test player is non-GM', async () => {
        requirePrecondition(foundPlayerUserId, 'a test player created in beforeAll');
        setVariable('clientId', getClientId());

        const config: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/players',
            host: ['{{baseUrl}}'],
            path: ['players'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };
        const resolved = replaceVariables(config, testVariables);
        const response = await makeRequest(resolved);

        expect(response.status).toBe(200);
        const users = response.data.users;
        expect(users).toBeInstanceOf(Array);

        const player = users.find((u: any) => u.id === foundPlayerUserId);
        expect(player).toBeTruthy();
        expect(player.isGM).toBe(false);

        expect(gmUserId).toBeTruthy();
      });

      test('GET /search — the player does not see a GM-owned actor that the GM sees', async () => {
        requirePrecondition(gmUserId, 'the GM user id resolved in beforeAll');
        requirePrecondition(foundPlayerUserId, 'a test player created in beforeAll');
        setVariable('clientId', getClientId());

        // The entity suite made this actor as the GM, and no suite before this
        // one gives the player a permission on it.
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        requirePrecondition(actorUuid, 'the primary actor that the entity suite makes');

        const makeSearchRequest = (userId: string) => {
          const config: ApiRequestConfig = {
            url: {
              raw: '{{baseUrl}}/search',
              host: ['{{baseUrl}}'],
              path: ['search'],
              // Each actor of the world, as the search suite asks for them.
              query: [
                { key: 'clientId', value: '{{clientId}}' },
                { key: 'filter', value: 'documentType:Actor' },
                { key: 'excludeCompendiums', value: 'true' },
                { key: 'userId', value: userId }
              ]
            },
            method: 'GET',
            header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
          };
          return makeRequest(replaceVariables(config, testVariables));
        };

        // Sequential to avoid overwhelming the WebSocket connection
        const gmResponse = await makeSearchRequest(gmUserId);
        const playerResponse = await makeSearchRequest(foundPlayerUserId);

        expect(gmResponse.status).toBe(200);
        expect(playerResponse.status).toBe(200);

        // Equal counts are not a proof: a /search that ignores userId gives
        // the two users the same list.
        const gmUuids = (gmResponse.data.results ?? []).map((r: any) => r.uuid);
        const playerUuids = (playerResponse.data.results ?? []).map((r: any) => r.uuid);
        expect(gmUuids).toContain(actorUuid);
        expect(playerUuids).not.toContain(actorUuid);
        expect(gmUuids.length).toBeGreaterThan(playerUuids.length);
      });

      test('PUT /update — player denied on GM-owned entity', async () => {
        requirePrecondition(foundPlayerUserId, 'a test player created in beforeAll');
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();

        const config: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/update',
            host: ['{{baseUrl}}'],
            path: ['update'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'uuid', value: actorUuid! },
              { key: 'userId', value: foundPlayerUserId }
            ]
          },
          method: 'PUT',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
          body: { mode: 'raw', raw: JSON.stringify({ data: { name: 'Should Not Update' } }) }
        };
        const response = await makeRequest(replaceVariables(config, testVariables));

        expect(response.status).toBe(400);
        expect(response.data.error).toContain('permission');
      });

      test('DELETE /delete — player denied on GM-owned entity', async () => {
        requirePrecondition(foundPlayerUserId, 'a test player created in beforeAll');
        setVariable('clientId', getClientId());

        const actorUuid = getEntityUuid(version, 'Actor', 'secondary');
        expect(actorUuid).toBeTruthy();

        const config: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/delete',
            host: ['{{baseUrl}}'],
            path: ['delete'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'uuid', value: actorUuid! },
              { key: 'userId', value: foundPlayerUserId }
            ]
          },
          method: 'DELETE',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };
        const response = await makeRequest(replaceVariables(config, testVariables));

        expect(response.status).toBe(400);
        expect(response.data.error).toContain('permission');
      });

      test('Whispered message not visible to non-recipient player', async () => {
        requirePrecondition(gmUserId, 'the GM user id resolved in beforeAll');
        requirePrecondition(foundPlayerUserId, 'a test player created in beforeAll');
        setVariable('clientId', getClientId());

        // The whisper names the GM only.
        const sendConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/chat',
            host: ['{{baseUrl}}'],
            path: ['chat'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'POST',
          header: [
            { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
            { key: 'Content-Type', value: 'application/json', type: 'text' }
          ],
          body: {
            mode: 'raw',
            raw: JSON.stringify({
              content: 'Secret GM whisper - player should not see this',
              whisper: [gmUserId]
            })
          }
        };
        const sendResponse = await makeRequest(replaceVariables(sendConfig, testVariables));
        expect(sendResponse.status).toBe(200);
        const whisperId = sendResponse.data.data?.id;
        expect(whisperId).toBeTruthy();

        const playerChatConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/chat',
            host: ['{{baseUrl}}'],
            path: ['chat'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'limit', value: '50' },
              { key: 'userId', value: foundPlayerUserId }
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };
        const playerChat = await makeRequest(replaceVariables(playerChatConfig, testVariables));
        expect(playerChat.status).toBe(200);

        const playerMessages = playerChat.data.data?.messages || [];
        const playerSeesWhisper = playerMessages.some((m: any) => m.id === whisperId);
        expect(playerSeesWhisper).toBe(false);

        const gmChatConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/chat',
            host: ['{{baseUrl}}'],
            path: ['chat'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'limit', value: '50' },
              { key: 'userId', value: gmUserId }
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };
        const gmChat = await makeRequest(replaceVariables(gmChatConfig, testVariables));
        expect(gmChat.status).toBe(200);

        const gmMessages = gmChat.data.data?.messages || [];
        expect(gmMessages.some((m: any) => m.id === whisperId)).toBe(true);

        try {
          const del: ApiRequestConfig = {
            url: {
              raw: `{{baseUrl}}/chat/${whisperId}`,
              host: ['{{baseUrl}}'],
              path: ['chat', whisperId],
              query: [{ key: 'clientId', value: '{{clientId}}' }]
            },
            method: 'DELETE',
            header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
          };
          await makeRequest(replaceVariables(del, testVariables));
        } catch { /* best effort */ }
      }, 15000);

      test('GET /chat — player sees ≤ GM messages', async () => {
        requirePrecondition(gmUserId, 'the GM user id resolved in beforeAll');
        requirePrecondition(foundPlayerUserId, 'a test player created in beforeAll');
        setVariable('clientId', getClientId());

        const makeChatRequest = (userId: string) => {
          const config: ApiRequestConfig = {
            url: {
              raw: '{{baseUrl}}/chat',
              host: ['{{baseUrl}}'],
              path: ['chat'],
              query: [
                { key: 'clientId', value: '{{clientId}}' },
                { key: 'userId', value: userId }
              ]
            },
            method: 'GET',
            header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
          };
          return makeRequest(replaceVariables(config, testVariables));
        };

        // Sequential to avoid overwhelming the WebSocket connection
        const gmResponse = await makeChatRequest(gmUserId);
        const playerResponse = await makeChatRequest(foundPlayerUserId);

        expect(gmResponse.status).toBe(200);
        expect(playerResponse.status).toBe(200);

        const gmTotal = gmResponse.data.data?.total ?? 0;
        const playerTotal = playerResponse.data.data?.total ?? 0;
        expect(gmTotal).toBeGreaterThanOrEqual(playerTotal);
      }, 30000);
    });

    // The 4.0 parameters run in the module after its permission step. A wrong
    // order of the two steps shows data to a player. Each test here sends the
    // request with a key that is limited to a player, and reads the world as
    // the GM to make sure that the fixture has the data that must stay hidden.
    describe(`Player-bound key with the 4.0 parameters (v${version})`, () => {
      const suite = `Player-bound key with the 4.0 parameters (v${version})`;
      const prefix = `${SURFACE_PREFIX}-perm-v${version}`;
      const LIMITED_KEYS = ['uuid', 'name', 'type', 'img', '_id'];
      // The scopes of the routes that these tests call. /batch needs the scope of each operation.
      const KEY_SCOPES = ['entity:read', 'entity:write', 'search', 'structure:read', 'structure:write'];

      let clientId = '';
      /** Role 1. The bound key runs each request as this user. */
      let player: WorldUser | null = null;
      /** Role 2. Owns documents that the player cannot see, and can create a JournalEntry. */
      let trusted: WorldUser | null = null;
      let boundKey: { id: string; key: string } | null = null;

      let owned: MadeDocument | null = null;
      let observed: MadeDocument | null = null;
      let limited: MadeDocument | null = null;
      let hidden: MadeDocument | null = null;
      let otherOwned: MadeDocument | null = null;
      let journal: MadeDocument | null = null;
      let actorFolder: MadeDocument | null = null;
      let journalFolder: MadeDocument | null = null;
      const madeByTests: string[] = [];

      const limitedNote = secretMarker('limited');
      const hiddenNote = secretMarker('hidden');
      const otherNote = secretMarker('other');
      const pageNote = secretMarker('page');
      const openPage = `${prefix}-page-open`;
      const secrets = [limitedNote, hiddenNote, otherNote, pageNote];

      const asPlayer = (method: 'GET' | 'POST', route: string, options: Omit<CallOptions, 'clientId' | 'apiKey'>) =>
        call(method, route, { clientId, apiKey: boundKey!.key, ...options });
      const asGM = (method: 'GET' | 'POST', route: string, options: Omit<CallOptions, 'clientId' | 'apiKey'>) =>
        call(method, route, { clientId, ...options });

      /** No answer for the player can hold one of the hidden values. */
      function expectNoSecret(response: { data: unknown }) {
        const text = JSON.stringify(response.data ?? null);
        for (const secret of secrets) expect(text).not.toContain(secret);
      }

      function requireFixtures() {
        requirePrecondition(
          boundKey && player && trusted && owned && observed && limited && hidden && otherOwned && journal
          && actorFolder && journalFolder,
          'the users, the bound key and the documents that beforeAll makes');
      }

      const note = (text: string) => ({ flags: { world: { surfaceNote: text } } });
      const actorSearch = { filter: 'documentType:Actor', excludeCompendiums: 'true', limit: '500' };

      beforeAll(async () => {
        clientId = getClientId();
        await removeByNamePrefix(clientId, prefix);
        player = await createWorldUser(clientId, `test-api-user-perm-player-v${version}`);
        trusted = await createWorldUser(clientId, `test-api-user-perm-trusted-v${version}`, { role: 2 });

        owned = await makeActor(clientId, `${prefix}-owned`, { default: 0, [player.id]: 3 }, note('owned note'));
        observed = await makeActor(clientId, `${prefix}-observed`, { default: 0, [player.id]: 2 }, note('observed note'));
        // LIMITED for the player, and a different player is the owner. Thus the
        // actor passes the hasPlayerOwner filter.
        limited = await makeActor(clientId, `${prefix}-limited`, { default: 0, [player.id]: 1, [trusted.id]: 3 }, note(limitedNote));
        hidden = await makeActor(clientId, `${prefix}-hidden`, { default: 0 }, note(hiddenNote));
        // No permission for the player, but a player owns it and it is a character.
        otherOwned = await makeActor(clientId, `${prefix}-other-owned`, { default: 0, [trusted.id]: 3 }, note(otherNote));

        journal = await execJs<MadeDocument>(clientId, `
          const entry = await JournalEntry.create({
            name: ${js(`${prefix}-journal`)},
            ownership: { default: 0, [${js(player.id)}]: 2 },
            pages: [
              { name: ${js(openPage)}, type: "text", text: { content: "open text" } },
              { name: ${js(`${prefix}-page-gm`)}, type: "text", text: { content: ${js(pageNote)} },
                ownership: { default: 0, [${js(player.id)}]: 0 } },
            ],
          });
          return { id: entry.id, uuid: entry.uuid };
        `);
        actorFolder = await makeFolder(clientId, `${prefix}-actors`, 'Actor');
        journalFolder = await makeFolder(clientId, `${prefix}-journals`, 'JournalEntry');

        await setCharacter(clientId, player.id, owned.id);
        await setCharacter(clientId, trusted.id, otherOwned.id);
        boundKey = await createUserBoundKey(`surface player key v${version}`, player.id, KEY_SCOPES);
      }, 180000);

      afterAll(async () => {
        if (boundKey) await deleteUserBoundKey(boundKey.id);
        const liveClientId = tryGetClientId(version);
        if (!liveClientId) return;
        if (player) await setCharacter(liveClientId, player.id, null).catch(() => undefined);
        if (trusted) await setCharacter(liveClientId, trusted.id, null).catch(() => undefined);
        await removeDocuments(liveClientId, [
          owned?.uuid, observed?.uuid, limited?.uuid, hidden?.uuid, otherOwned?.uuid, journal?.uuid, ...madeByTests,
        ]);
        await removeByNamePrefix(liveClientId, prefix);
        if (player) await deleteWorldUser(liveClientId, player.id);
        if (trusted) await deleteWorldUser(liveClientId, trusted.id);
      }, 180000);

      // No new parameter here: this test shows that the fixtures and the key
      // are correct, on each module version.
      test('the bound key gets the permission filter of the player', async () => {
        requireFixtures();

        const ownedRead = await asPlayer('GET', '/get', { query: { uuid: owned!.uuid } });
        expect(ownedRead.status).toBe(200);
        expect(ownedRead.data.data.flags.world.surfaceNote).toBe('owned note');

        const limitedRead = await asPlayer('GET', '/get', { query: { uuid: limited!.uuid } });
        expect(limitedRead.status).toBe(200);
        expect(extraKeys(limitedRead.data.data, LIMITED_KEYS)).toEqual([]);
        expectNoSecret(limitedRead);

        for (const document of [hidden!, otherOwned!]) {
          const read = await asPlayer('GET', '/get', { query: { uuid: document.uuid } });
          expect(read.status).toBe(400);
          expect(read.data.data ?? null).toBeNull();
          expectNoSecret(read);
        }

        const journalRead = await asPlayer('GET', '/get', { query: { uuid: journal!.uuid } });
        expect(journalRead.status).toBe(200);
        expect(journalRead.data.data.pages.map((p: any) => p.name)).toEqual([openPage]);
        expectNoSecret(journalRead);

        // The GM gets each hidden value, thus the fixtures hold them.
        for (const [document, secret] of [[limited!, limitedNote], [hidden!, hiddenNote], [otherOwned!, otherNote], [journal!, pageNote]] as const) {
          const read = await asGM('GET', '/get', { query: { uuid: document.uuid } });
          expect(read.status).toBe(200);
          expect(JSON.stringify(read.data)).toContain(secret);
        }

        const found = await asPlayer('GET', '/search', { query: { ...actorSearch, query: prefix } });
        expect(found.status).toBe(200);
        const uuids = (found.data.results as any[]).map(r => r.uuid);
        expect(uuids).toEqual(expect.arrayContaining([owned!.uuid, observed!.uuid, limited!.uuid]));
        expect(uuids).not.toContain(hidden!.uuid);
        expect(uuids).not.toContain(otherOwned!.uuid);
      }, 60000);

      test('GET /get with fields does not return a field of a document with LIMITED permission', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /get with fields does not return a field of a document with LIMITED permission'))) return;
        requireFixtures();
        const fields = 'name,type,img,system,items,flags,flags.world.surfaceNote,ownership,prototypeToken,_stats';

        const plain = await asPlayer('GET', '/get', { query: { uuid: limited!.uuid } });
        const projected = await asPlayer('GET', '/get', { query: { uuid: limited!.uuid, fields } });
        expect(projected.status).toBe(200);
        expectNoSecret(projected);
        expect(extraKeys(projected.data.data, LIMITED_KEYS)).toEqual([]);
        expect(projected.data.data.name).toBe(plain.data.data.name);
        // Each value in the projected answer is in the plain answer.
        expect(plain.data.data).toMatchObject(projected.data.data);

        // The same fields give the GM the hidden value, thus the projection can return it.
        const gm = await asGM('GET', '/get', { query: { uuid: limited!.uuid, fields } });
        expect(gm.status).toBe(200);
        expect(gm.data.data.flags.world.surfaceNote).toBe(limitedNote);
      }, 60000);

      test('GET /get with fields does not make a document appear that the player cannot see', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /get with fields does not make a document appear that the player cannot see'))) return;
        requireFixtures();

        for (const document of [hidden!, otherOwned!]) {
          const plain = await asPlayer('GET', '/get', { query: { uuid: document.uuid } });
          for (const fields of ['name', 'flags.world.surfaceNote', 'name,_id,uuid,ownership,flags,system']) {
            const projected = await asPlayer('GET', '/get', { query: { uuid: document.uuid, fields } });
            // The same refusal as with no fields: status, error text, and no data.
            expect(projected.status).toBe(plain.status);
            expect(projected.status).toBe(400);
            expect(projected.data.error).toBe(plain.data.error);
            expect(projected.data.data ?? null).toBeNull();
            expectNoSecret(projected);
            expect(JSON.stringify(projected.data)).not.toContain(`${prefix}-`);
          }
        }
      }, 120000);

      test('GET /get with fields does not return a journal page that the player cannot read', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /get with fields does not return a journal page that the player cannot read'))) return;
        requireFixtures();
        const fields = 'name,pages.name,pages.text.content,pages.ownership,pages.flags';

        const plain = await asPlayer('GET', '/get', { query: { uuid: journal!.uuid } });
        const projected = await asPlayer('GET', '/get', { query: { uuid: journal!.uuid, fields } });
        expect(projected.status).toBe(200);
        expectNoSecret(projected);
        expect(projected.data.data.pages.map((p: any) => p.name)).toEqual([openPage]);
        expect(projected.data.data.pages[0].text.content).toBe('open text');
        expect(plain.data.data).toMatchObject(projected.data.data);

        const gm = await asGM('GET', '/get', { query: { uuid: journal!.uuid, fields } });
        expect(gm.status).toBe(200);
        expect(gm.data.data.pages).toHaveLength(2);
        expect(JSON.stringify(gm.data)).toContain(pageNote);
      }, 60000);

      test('GET /get with fields on a visible document gives the same values as the answer with no fields', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /get with fields on a visible document gives the same values as the answer with no fields'))) return;
        requireFixtures();
        const fields = 'name,img,system,ownership,flags.world.surfaceNote,prototypeToken.name';
        const allowed = ['name', 'img', 'system', 'ownership', 'flags', 'prototypeToken', '_id', 'uuid'];

        for (const document of [owned!, observed!]) {
          const plain = await asPlayer('GET', '/get', { query: { uuid: document.uuid } });
          const projected = await asPlayer('GET', '/get', { query: { uuid: document.uuid, fields } });
          expect(plain.status).toBe(200);
          expect(projected.status).toBe(200);
          const full = plain.data.data;
          const part = projected.data.data;

          expect(extraKeys(part, allowed)).toEqual([]);
          for (const key of ['name', 'img', 'system', 'ownership', '_id']) {
            expect(part[key]).toEqual(full[key]);
          }
          expect(part.flags).toEqual({ world: { surfaceNote: full.flags.world.surfaceNote } });
          expect(part.prototypeToken).toEqual({ name: full.prototypeToken.name });
          expect(full).toMatchObject(part);
        }
      }, 60000);

      test('the userId parameter with fields gives the same answer as the bound key', async () => {
        if (!(await module4Ready(clientId, suite, 'the userId parameter with fields gives the same answer as the bound key'))) return;
        requireFixtures();
        const fields = 'name,flags,ownership,pages.name,pages.text.content';

        for (const document of [owned!, limited!, hidden!, journal!]) {
          const byKey = await asPlayer('GET', '/get', { query: { uuid: document.uuid, fields } });
          const byUserId = await asGM('GET', '/get', { query: { uuid: document.uuid, fields, userId: player!.id } });
          expect(byUserId.status).toBe(byKey.status);
          expect(byUserId.data.error).toEqual(byKey.data.error);
          expect(byUserId.data.data ?? null).toEqual(byKey.data.data ?? null);
          expectNoSecret(byUserId);
        }

        // A bound key keeps its user: the userId of the request cannot replace it.
        const gmUserId = await execJs<string>(clientId, `return game.user.id;`);
        const forced = await asPlayer('GET', '/get', { query: { uuid: hidden!.uuid, fields: 'name,flags', userId: gmUserId } });
        expect(forced.status).toBe(400);
        expectNoSecret(forced);
      }, 120000);

      test('POST /batch with fields gives the player the same data as GET /get', async () => {
        if (!(await module4Ready(clientId, suite, 'POST /batch with fields gives the player the same data as GET /get'))) return;
        requireFixtures();
        const fields = ['name', 'flags', 'flags.world.surfaceNote', 'ownership', 'system', 'pages.name', 'pages.text.content'];
        const targets = [owned!, limited!, hidden!, otherOwned!, journal!];

        const batch = await asPlayer('POST', '/batch', {
          body: {
            operations: [
              ...targets.map(document => ({ type: 'entity', params: { uuid: document.uuid, fields } })),
              // The comma form, and a userId that the bound key must replace.
              { type: 'entity', params: { uuid: hidden!.uuid, fields: fields.join(','), userId: 'Gamemaster' } },
            ],
          },
        });
        expect(batch.status).toBe(200);
        expectNoSecret(batch);
        expect(batch.data.results).toHaveLength(targets.length + 1);

        for (const [index, document] of targets.entries()) {
          const single = await asPlayer('GET', '/get', { query: { uuid: document.uuid, fields: fields.join(',') } });
          const result = batch.data.results[index];
          if (single.status === 200) {
            expect(result.success).toBe(true);
            expect(result.data.data).toEqual(single.data.data);
          } else {
            expect(result.success).toBe(false);
            expect(result.error).toBe(single.data.error);
            expect(result.data?.data ?? null).toBeNull();
          }
        }
        expect(batch.data.results[0].success).toBe(true);
        expect(batch.data.results[2].success).toBe(false);
        expect(batch.data.results[3].success).toBe(false);
        expect(batch.data.results[targets.length].success).toBe(false);
      }, 120000);

      test('GET /search with a player filter returns only documents that the player can see', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /search with a player filter returns only documents that the player can see'))) return;
        requireFixtures();
        const query = { ...actorSearch, query: prefix };

        const plain = await asPlayer('GET', '/search', { query });
        expect(plain.status).toBe(200);
        const plainByUuid = new Map<string, any>((plain.data.results as any[]).map(r => [r.uuid, r]));

        const filters: Array<Record<string, string>> = [
          { hasPlayerOwner: 'true' },
          { ownerActive: 'true' },
          { assignedCharacter: 'true' },
          { hasPlayerOwner: 'true', assignedCharacter: 'true' },
          { hasPlayerOwner: 'true', ownerActive: 'true', assignedCharacter: 'true' },
        ];
        const seen: Record<string, string[]> = {};
        for (const filter of filters) {
          const response = await asPlayer('GET', '/search', { query: { ...query, ...filter } });
          expect(response.status).toBe(200);
          expectNoSecret(response);
          const results = response.data.results as any[];
          const uuids = results.map(r => r.uuid);
          seen[Object.keys(filter).join('+')] = uuids;

          expect(uuids).not.toContain(hidden!.uuid);
          expect(uuids).not.toContain(otherOwned!.uuid);
          for (const result of results) {
            // A subset of the answer with no filter, with the same entry. A
            // LIMITED document thus keeps its short form.
            expect(plainByUuid.has(result.uuid)).toBe(true);
            expect(result).toEqual(plainByUuid.get(result.uuid));
          }
          for (const [name, value] of countFields(response.data)) {
            expect({ [name]: value <= results.length }).toEqual({ [name]: true });
          }
        }

        // What the player gets. The limited actor has a player owner, and the
        // player can see it, thus it stays, in its short form.
        expect(seen.hasPlayerOwner).toEqual(expect.arrayContaining([owned!.uuid, limited!.uuid]));
        expect(seen.hasPlayerOwner).not.toContain(observed!.uuid);
        expect(extraKeys(plainByUuid.get(limited!.uuid), ['uuid', 'id', 'name', 'img', 'documentType'])).toEqual([]);
        expect(seen.assignedCharacter).toEqual([owned!.uuid]);
        expect(seen['hasPlayerOwner+assignedCharacter']).toEqual([owned!.uuid]);

        // The GM gets the hidden documents with the same filters. Thus the
        // filters pass them, and only the permission step removes them.
        const gmOwners = await asGM('GET', '/search', { query: { ...query, hasPlayerOwner: 'true' } });
        const gmCharacters = await asGM('GET', '/search', { query: { ...query, assignedCharacter: 'true' } });
        expect((gmOwners.data.results as any[]).map(r => r.uuid))
          .toEqual(expect.arrayContaining([owned!.uuid, limited!.uuid, otherOwned!.uuid]));
        expect((gmCharacters.data.results as any[]).map(r => r.uuid))
          .toEqual(expect.arrayContaining([owned!.uuid, otherOwned!.uuid]));
      }, 120000);

      test('GET /search with a player filter and a limit of 1 gives the place to a document that the player can see', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /search with a player filter and a limit of 1 gives the place to a document that the player can see'))) return;
        requireFixtures();

        // Two fixture actors are the character of a player. The player cannot
        // see the first one in the sort sequence. A filter with no permission
        // check gives the one place to that actor, and the player gets no result.
        const query = { ...actorSearch, limit: '1', query: prefix, assignedCharacter: 'true' };
        const gm = await asGM('GET', '/search', { query });
        expect((gm.data.results as any[]).map(r => r.uuid)).toEqual([otherOwned!.uuid]);

        const response = await asPlayer('GET', '/search', { query });
        expect(response.status).toBe(200);
        expectNoSecret(response);
        const uuids = (response.data.results as any[]).map(r => r.uuid);
        expect(uuids).toEqual([owned!.uuid]);
        expect(JSON.stringify(response.data.results)).not.toContain(`${prefix}-other-owned`);
        for (const [name, value] of countFields(response.data)) {
          expect({ [name]: value <= uuids.length }).toEqual({ [name]: true });
        }

        // The limit only cuts the answer: the one result is the first result of the full answer.
        const wide = await asPlayer('GET', '/search', { query: { ...query, limit: '500' } });
        expect(wide.status).toBe(200);
        expect(uuids).toEqual((wide.data.results as any[]).map(r => r.uuid).slice(0, 1));

        // The full name of the hidden character matches no document that the player can see.
        const exact = { ...query, query: `${prefix}-other-owned` };
        const gmExact = await asGM('GET', '/search', { query: exact });
        expect((gmExact.data.results as any[]).map(r => r.uuid)).toEqual([otherOwned!.uuid]);
        const playerExact = await asPlayer('GET', '/search', { query: exact });
        expect(playerExact.status).toBe(200);
        expectNoSecret(playerExact);
        expect(playerExact.data.results).toEqual([]);
        expect(JSON.stringify(playerExact.data)).not.toContain(otherOwned!.id);
        for (const [name, value] of countFields(playerExact.data)) {
          expect({ [name]: value }).toEqual({ [name]: 0 });
        }
      }, 60000);

      test('GET /search with a limit of 1 and no player filter gives the place to a document that the player can see', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /search with a limit of 1 and no player filter gives the place to a document that the player can see'))) return;
        requireFixtures();

        // The query is the full name of the hidden actor, which is the best
        // match. The second actor starts with that name, and the player can see it.
        const hiddenName = `${prefix}-hidden`;
        const near = await makeActor(clientId, `${hiddenName}-twin`, { default: 0, [player!.id]: 2 });
        madeByTests.push(near.uuid);
        const query = { ...actorSearch, limit: '1', query: hiddenName };

        const gm = await asGM('GET', '/search', { query });
        expect((gm.data.results as any[]).map(r => r.uuid)).toEqual([hidden!.uuid]);

        // A hidden actor that takes the place gives the player an empty answer.
        // The player then knows that a hidden document has this name.
        const response = await asPlayer('GET', '/search', { query });
        expect(response.status).toBe(200);
        expectNoSecret(response);
        const uuids = (response.data.results as any[]).map(r => r.uuid);
        expect(uuids).toEqual([near.uuid]);
        for (const [name, value] of countFields(response.data)) {
          expect({ [name]: value <= uuids.length }).toEqual({ [name]: true });
        }

        const wide = await asPlayer('GET', '/search', { query: { ...query, limit: '500' } });
        expect(wide.status).toBe(200);
        const wideUuids = (wide.data.results as any[]).map(r => r.uuid);
        expect(wideUuids).not.toContain(hidden!.uuid);
        expect(uuids).toEqual(wideUuids.slice(0, 1));
      }, 60000);

      test('GET /get with fields and selected=true does not return a token that the player cannot see', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /get with fields and selected=true does not return a token that the player cannot see'))) return;
        requireFixtures();
        const ready = await execJs<boolean>(clientId, `return canvas?.ready === true && !!canvas.scene;`);
        requirePrecondition(ready, 'a scene that the relay client views');
        const tokenNote = secretMarker('selected-token');
        const openName = `${prefix}-token-selected-open`;
        const fields = 'name,hidden,flags';

        // Two tokens of one actor that the player can observe. Only the
        // hidden flag of the token keeps the second one from the player.
        const setup = await execJs<{ before: string[]; open: string; hidden: string; controlled: string[] }>(clientId, `
          const actor = game.actors.get(${js(observed!.id)});
          const tokenData = async (extra) => (await actor.getTokenDocument(extra)).toObject();
          const before = canvas.tokens.controlled.map(t => t.id);
          const made = await canvas.scene.createEmbeddedDocuments("Token", [
            await tokenData({ name: ${js(openName)}, x: 100, y: 100, hidden: false, flags: { world: { surfaceNote: "open token" } } }),
            await tokenData({ name: ${js(`${prefix}-token-selected-hidden`)}, x: 300, y: 100, hidden: true, flags: { world: { surfaceNote: ${js(tokenNote)} } } }),
          ]);
          const ids = made.map(t => t.id);
          for (let i = 0; i < 50 && !ids.every(id => canvas.tokens.get(id)); i++) await new Promise(r => setTimeout(r, 100));
          canvas.tokens.releaseAll();
          for (const id of ids) canvas.tokens.get(id)?.control({ releaseOthers: false });
          // Foundry does not always return the documents in the order of the request.
          const idOf = (hidden) => made.find(t => t.hidden === hidden).id;
          return { before, open: idOf(false), hidden: idOf(true), controlled: canvas.tokens.controlled.map(t => t.id) };
        `);
        try {
          expect([...setup.controlled].sort()).toEqual([setup.open, setup.hidden].sort());

          // The GM gets the two tokens and the hidden value, thus the selection holds them.
          const gm = await asGM('GET', '/get', { query: { selected: 'true', fields } });
          expect(gm.status).toBe(200);
          expect(gm.data.data).toHaveLength(2);
          expect(JSON.stringify(gm.data)).toContain(tokenNote);

          const plain = await asPlayer('GET', '/get', { query: { selected: 'true' } });
          const projected = await asPlayer('GET', '/get', { query: { selected: 'true', fields } });
          expect(plain.status).toBe(200);
          expect(projected.status).toBe(200);
          for (const response of [plain, projected]) {
            expectNoSecret(response);
            expect(JSON.stringify(response.data)).not.toContain(tokenNote);
            expect((response.data.data as any[]).map(t => t._id)).toEqual([setup.open]);
          }
          const token = projected.data.data[0];
          expect(extraKeys(token, ['name', 'hidden', 'flags', '_id', 'uuid'])).toEqual([]);
          expect(token.name).toBe(openName);
          expect(token.hidden).toBe(false);
          expect(plain.data.data[0]).toMatchObject(token);
        } finally {
          await execJs(clientId, `
            const ids = ${js([setup.open, setup.hidden])}.filter(id => canvas.scene?.tokens.get(id));
            if (ids.length) await canvas.scene.deleteEmbeddedDocuments("Token", ids);
            canvas.tokens.releaseAll();
            for (const id of ${js(setup.before)}) canvas.tokens.get(id)?.control({ releaseOthers: false });
            return true;
          `).catch(() => undefined);
        }
      }, 120000);

      test('GET /get with fields on a scene and on a token does not return a hidden token', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /get with fields on a scene and on a token does not return a hidden token'))) return;
        requireFixtures();
        const tokenNote = secretMarker('scene-token');
        const openName = `${prefix}-token-open`;
        const hiddenName = `${prefix}-token-hidden`;

        // The player can observe the scene and the actor of the two tokens.
        // The scene has no token vision, thus only the hidden flag applies.
        const scene = await execJs<{ uuid: string; open: string; hidden: string }>(clientId, `
          const scene = await Scene.create({
            name: ${js(`${prefix}-scene`)}, tokenVision: false, navigation: false,
            ownership: { default: 0, [${js(player!.id)}]: 2 },
          });
          const actor = game.actors.get(${js(observed!.id)});
          const tokenData = async (extra) => (await actor.getTokenDocument(extra)).toObject();
          const made = await scene.createEmbeddedDocuments("Token", [
            await tokenData({ name: ${js(openName)}, x: 100, y: 100, hidden: false, flags: { world: { surfaceNote: "open token" } } }),
            await tokenData({ name: ${js(hiddenName)}, x: 300, y: 100, hidden: true, flags: { world: { surfaceNote: ${js(tokenNote)} } } }),
          ]);
          return { uuid: scene.uuid, open: made.find(t => !t.hidden).uuid, hidden: made.find(t => t.hidden).uuid };
        `);
        madeByTests.push(scene.uuid);
        const sceneFields = 'name,tokens.name,tokens.hidden,tokens.flags';
        const tokenFields = 'name,hidden,flags';

        try {
          const plainScene = await asPlayer('GET', '/get', { query: { uuid: scene.uuid } });
          const projectedScene = await asPlayer('GET', '/get', { query: { uuid: scene.uuid, fields: sceneFields } });
          expect(plainScene.status).toBe(200);
          expect(projectedScene.status).toBe(200);
          for (const response of [plainScene, projectedScene]) {
            expect(JSON.stringify(response.data)).not.toContain(tokenNote);
            expect(JSON.stringify(response.data)).not.toContain(hiddenName);
            expect((response.data.data.tokens as any[]).map(t => t.name)).toEqual([openName]);
          }
          expect(extraKeys(projectedScene.data.data, ['name', 'tokens', '_id', 'uuid'])).toEqual([]);
          expect(extraKeys(projectedScene.data.data.tokens[0], ['name', 'hidden', 'flags', '_id', 'uuid'])).toEqual([]);
          expect(plainScene.data.data).toMatchObject(projectedScene.data.data);

          // The open token is a read that the player can make. The hidden token
          // gets the same refusal with fields as with no fields.
          const openToken = await asPlayer('GET', '/get', { query: { uuid: scene.open, fields: tokenFields } });
          // A refusal here was seen one time on a remote relay and not again.
          // The error then shows the answer, and the same read with no fields
          // and as GM.
          if (openToken.status !== 200) {
            const plainToken = await asPlayer('GET', '/get', { query: { uuid: scene.open } });
            const gmToken = await asGM('GET', '/get', { query: { uuid: scene.open, fields: tokenFields } });
            throw new Error(`open token read: ${openToken.status} ${JSON.stringify(openToken.data)} | no fields: ${plainToken.status} ${JSON.stringify(plainToken.data).slice(0, 300)} | GM: ${gmToken.status} ${JSON.stringify(gmToken.data).slice(0, 300)}`);
          }
          expect(openToken.status).toBe(200);
          expect(openToken.data.data.name).toBe(openName);
          expect(extraKeys(openToken.data.data, ['name', 'hidden', 'flags', '_id', 'uuid'])).toEqual([]);

          const plainToken = await asPlayer('GET', '/get', { query: { uuid: scene.hidden } });
          expect(plainToken.status).not.toBe(200);
          expect(plainToken.data.data ?? null).toBeNull();
          for (const fields of [tokenFields, 'flags.world.surfaceNote', 'name']) {
            const projected = await asPlayer('GET', '/get', { query: { uuid: scene.hidden, fields } });
            expect(projected.status).toBe(plainToken.status);
            expect(projected.data.error).toBe(plainToken.data.error);
            expect(projected.data.data ?? null).toBeNull();
            expect(JSON.stringify(projected.data)).not.toContain(tokenNote);
            expect(JSON.stringify(projected.data)).not.toContain(hiddenName);
          }

          // The GM gets the hidden token and its value with the same fields.
          const gmScene = await asGM('GET', '/get', { query: { uuid: scene.uuid, fields: sceneFields } });
          expect(gmScene.status).toBe(200);
          expect(gmScene.data.data.tokens).toHaveLength(2);
          expect(JSON.stringify(gmScene.data)).toContain(tokenNote);
          const gmToken = await asGM('GET', '/get', { query: { uuid: scene.hidden, fields: tokenFields } });
          expect(gmToken.status).toBe(200);
          expect(gmToken.data.data.flags.world.surfaceNote).toBe(tokenNote);
        } finally {
          await removeDocuments(clientId, [scene.uuid]);
        }
      }, 120000);

      test('GET /get with fields on a compendium UUID gives the player no more than the answer with no fields', async () => {
        if (!(await module4Ready(clientId, suite, 'GET /get with fields on a compendium UUID gives the player no more than the answer with no fields'))) return;
        requireFixtures();
        const packName = `${SURFACE_PREFIX}-perm-pack-v${version}`;
        const packNote = secretMarker('pack');
        const fields = 'name,pages.name,pages.text.content,flags,ownership';

        const made = await execJs<{ pack: string; uuid: string }>(clientId, `
          const Packs = foundry.documents?.collections?.CompendiumCollection ?? CompendiumCollection;
          const old = game.packs.get("world." + ${js(packName)});
          if (old) await old.deleteCompendium();
          const pack = await Packs.createCompendium({ name: ${js(packName)}, label: ${js(packName)}, type: "JournalEntry" });
          const entry = await JournalEntry.create({
            name: ${js(`${prefix}-pack-entry`)},
            pages: [{ name: ${js(`${prefix}-pack-page`)}, type: "text", text: { content: ${js(packNote)} } }],
          }, { pack: pack.collection });
          return { pack: pack.collection, uuid: entry.uuid };
        `);
        try {
          expect(made.uuid.startsWith('Compendium.')).toBe(true);

          // A pack that players can read: the selection is a part of the plain answer.
          const openPlain = await asPlayer('GET', '/get', { query: { uuid: made.uuid } });
          const openProjected = await asPlayer('GET', '/get', { query: { uuid: made.uuid, fields: 'name,pages.name' } });
          expect(openPlain.status).toBe(200);
          expect(openProjected.status).toBe(200);
          expect(extraKeys(openProjected.data.data, ['name', 'pages', '_id', 'uuid'])).toEqual([]);
          expect(openProjected.data.data.pages).toHaveLength(1);
          expect(extraKeys(openProjected.data.data.pages[0], ['name', '_id', 'uuid'])).toEqual([]);
          expect(openPlain.data.data).toMatchObject(openProjected.data.data);

          // A pack that players cannot read: the same refusal with fields as with no fields.
          await execJs(clientId, `
            await game.packs.get(${js(made.pack)}).configure({
              ownership: { PLAYER: "NONE", TRUSTED: "NONE", ASSISTANT: "OWNER", GAMEMASTER: "OWNER" },
            });
            return true;
          `);
          const plain = await asPlayer('GET', '/get', { query: { uuid: made.uuid } });
          expect(plain.status).toBe(400);
          expect(plain.data.data ?? null).toBeNull();
          for (const value of [fields, 'pages.text.content', 'name']) {
            const projected = await asPlayer('GET', '/get', { query: { uuid: made.uuid, fields: value } });
            expect(projected.status).toBe(plain.status);
            expect(projected.data.error).toBe(plain.data.error);
            expect(projected.data.data ?? null).toBeNull();
            expect(JSON.stringify(projected.data)).not.toContain(packNote);
            expect(JSON.stringify(projected.data)).not.toContain(`${prefix}-pack-`);
          }

          // The GM gets the page text with the same fields.
          const gm = await asGM('GET', '/get', { query: { uuid: made.uuid, fields } });
          expect(gm.status).toBe(200);
          expect(gm.data.data.pages[0].text.content).toBe(packNote);
        } finally {
          await execJs(clientId, `
            const pack = game.packs.get(${js(made.pack)});
            if (pack) await pack.deleteCompendium();
            return true;
          `).catch(() => undefined);
        }
      }, 120000);

      test('/ws/api gives the player the same answer as HTTP for fields and for a search filter', async () => {
        if (!(await module4Ready(clientId, suite, '/ws/api gives the player the same answer as HTTP for fields and for a search filter'))) return;
        requireFixtures();
        const fields = 'name,type,img,system,flags,flags.world.surfaceNote,ownership';
        const socket = new WsTestClient();
        try {
          await socket.connect(`${testVariables.baseUrl.replace(/^http/, 'ws')}/ws/api`, boundKey!.key, clientId);

          // /ws/api runs no route validator, thus the module gets fields as the caller wrote it.
          const limitedHttp = await asPlayer('GET', '/get', { query: { uuid: limited!.uuid, fields } });
          const limitedWs = await socket.sendAndWait({ type: 'entity', uuid: limited!.uuid, fields: fields.split(',') }, 30000);
          expect(limitedWs.type).toBe('entity-result');
          expect(limitedWs.error ?? null).toBeNull();
          expect(extraKeys(limitedWs.data, LIMITED_KEYS)).toEqual([]);
          expect(limitedWs.data).toEqual(limitedHttp.data.data);
          expect(JSON.stringify(limitedWs)).not.toContain(limitedNote);

          const hiddenHttp = await asPlayer('GET', '/get', { query: { uuid: hidden!.uuid, fields } });
          // A userId in the message cannot replace the user of the key.
          const hiddenWs = await socket.sendAndWait({ type: 'entity', uuid: hidden!.uuid, fields, userId: 'Gamemaster' }, 30000);
          expect(hiddenWs.type).toBe('entity-result');
          expect(hiddenWs.error).toBe(hiddenHttp.data.error);
          expect(hiddenWs.data ?? null).toBeNull();
          expect(JSON.stringify(hiddenWs)).not.toContain(hiddenNote);

          const tooMany = await socket.sendAndWait({
            type: 'entity', uuid: owned!.uuid, fields: Array.from({ length: 51 }, (_, i) => `flags.path${i}`),
          }, 30000);
          expect(tooMany.error).toBe("'fields' can hold 50 paths at most");
          expect(tooMany.data ?? null).toBeNull();

          // The search of the limit test: the hidden character sorts first.
          const found = await socket.sendAndWait({
            type: 'search', query: prefix, filter: 'documentType:Actor', excludeCompendiums: true, limit: 1, assignedCharacter: true,
          }, 30000);
          expect(found.type).toBe('search-result');
          expect(found.error ?? null).toBeNull();
          expect((found.results as any[]).map(r => r.uuid)).toEqual([owned!.uuid]);
          for (const secret of secrets) expect(JSON.stringify(found)).not.toContain(secret);
        } finally {
          socket.close();
        }
      }, 120000);

      // The create permission of Foundry comes first. This test needs no new
      // module code, thus it runs on each module version.
      test('POST /create with a folder inside data is refused for a player who cannot create the document', async () => {
        requireFixtures();
        const name = `${prefix}-made-by-player`;

        const plain = await asPlayer('POST', '/create', { body: { entityType: 'JournalEntry', data: { name } } });
        expect(plain.status).toBe(400);
        expect(plain.data.error).toContain('permission');

        const bodies = [
          { entityType: 'JournalEntry', data: { name, folder: journalFolder!.id } },
          { entityType: 'JournalEntry', folder: journalFolder!.id, data: { name } },
          { entityType: 'JournalEntry', data: { name, folder: journalFolder!.id, ownership: { default: 3 } } },
        ];
        for (const body of bodies) {
          const response = await asPlayer('POST', '/create', { body });
          if (response.data?.uuid) madeByTests.push(response.data.uuid);
          expect(response.status).toBe(400);
          expect(response.data.error).toBe(plain.data.error);
          expect(response.data.uuid).toBeUndefined();
        }

        const state = await execJs<{ named: number; inFolder: number }>(clientId, `
          return {
            named: game.journal.filter(j => j.name === ${js(name)}).length,
            inFolder: game.folders.get(${js(journalFolder!.id)})?.contents.length ?? -1,
          };
        `);
        expect(state).toEqual({ named: 0, inFolder: 0 });
      }, 60000);

      test('POST /create as a player does not put the document in a folder that the document cannot have', async () => {
        if (!(await module4Ready(clientId, suite, 'POST /create as a player does not put the document in a folder that the document cannot have'))) return;
        requireFixtures();
        const canCreate = await execJs<boolean>(clientId, `return game.users.get(${js(trusted!.id)})?.can("JOURNAL_CREATE") === true;`);
        requirePrecondition(canCreate, 'a Trusted Player who has the JOURNAL_CREATE permission, which is the Foundry default');
        const name = `${prefix}-made-by-trusted`;

        // An Actor folder, and a folder ID that the world does not have.
        const absent = 'AbCdEfGhIjKlMnOp';
        for (const folder of [actorFolder!.id, absent]) {
          const response = await asGM('POST', '/create', {
            query: { userId: trusted!.id },
            body: { entityType: 'JournalEntry', data: { name, folder } },
          });
          if (response.data?.uuid) madeByTests.push(response.data.uuid);
          // The player can create the document, thus the module makes it. The
          // folder is not valid for a JournalEntry, thus the document has no
          // folder, and the answer has a warning.
          expect(response.status).toBe(200);
          expect(response.data.error).toBeUndefined();
          expect(response.data.entity.name).toBe(name);
          expect(response.data.entity.folder).toBeNull();
          expect(typeof response.data.warning).toBe('string');
          expect(response.data.warning.length).toBeGreaterThan(0);
          if (folder === absent) expect(response.data.warning).toContain(absent);
        }

        const state = await execJs<{ inActorFolder: number; folders: Array<string | null> }>(clientId, `
          return {
            inActorFolder: game.folders.get(${js(actorFolder!.id)})?.contents.length ?? -1,
            folders: game.journal.filter(j => j.name === ${js(name)}).map(j => j.folder?.id ?? null),
          };
        `);
        expect(state.inActorFolder).toBe(0);
        expect(state.folders).toEqual([null, null]);
      }, 60000);

      test('POST /create with override moves only a document that the player can change', async () => {
        if (!(await module4Ready(clientId, suite, 'POST /create with override moves only a document that the player can change'))) return;
        requireFixtures();
        const canCreate = await execJs<boolean>(clientId, `return game.users.get(${js(trusted!.id)})?.can("JOURNAL_CREATE") === true;`);
        requirePrecondition(canCreate, 'a Trusted Player who has the JOURNAL_CREATE permission, which is the Foundry default');

        const from = await makeFolder(clientId, `${prefix}-override-from`, 'JournalEntry');
        const to = await makeFolder(clientId, `${prefix}-override-to`, 'JournalEntry');
        const ownName = `${prefix}-override-own`;
        const otherName = `${prefix}-override-other`;
        // The Trusted Player owns the first entry, and has no permission on the second one.
        const entries = await execJs<{ own: MadeDocument; other: MadeDocument }>(clientId, `
          const own = await JournalEntry.create({ name: ${js(ownName)}, folder: ${js(from.id)}, ownership: { default: 0, [${js(trusted!.id)}]: 3 } });
          const other = await JournalEntry.create({ name: ${js(otherName)}, folder: ${js(from.id)}, ownership: { default: 0 } });
          return { own: { id: own.id, uuid: own.uuid }, other: { id: other.id, uuid: other.uuid } };
        `);
        madeByTests.push(entries.own.uuid, entries.other.uuid);
        const stored = () => execJs<Array<{ name: string | null; folder: string | null }>>(clientId, `
          return ${js([entries.own.id, entries.other.id])}.map(id => {
            const doc = game.journal.get(id);
            return { name: doc?.name ?? null, folder: doc?.folder?.id ?? null };
          });
        `);
        const override = (id: string, data: Record<string, unknown>) => asGM('POST', '/create', {
          query: { userId: trusted!.id },
          body: { entityType: 'JournalEntry', keepId: true, override: true, data: { _id: id, ...data } },
        });

        // An owner can move the document, as in Foundry.
        const moved = await override(entries.own.id, { name: ownName, folder: to.id });
        expect(moved.status).toBe(200);
        expect(moved.data.warning).toBeUndefined();
        expect(moved.data.uuid).toBe(entries.own.uuid);
        expect(await stored()).toEqual([{ name: ownName, folder: to.id }, { name: otherName, folder: from.id }]);

        // The folder inside data gives no write to a document that the player cannot change.
        const refused = await override(entries.other.id, { name: `${otherName}-changed`, folder: to.id });
        expect(refused.status).toBe(400);
        expect(refused.data.error).toContain('permission');
        expect(refused.data.uuid).toBeUndefined();
        expect(refused.data.entity).toBeUndefined();
        expect(await stored()).toEqual([{ name: ownName, folder: to.id }, { name: otherName, folder: from.id }]);

        // A folder of a different document type is not a place for the document.
        const wrong = await override(entries.own.id, { name: ownName, folder: actorFolder!.id });
        expect(wrong.status).toBe(200);
        expect(typeof wrong.data.warning).toBe('string');
        const after = await stored();
        expect(after[0].folder).not.toBe(actorFolder!.id);
        expect(after[1]).toEqual({ name: otherName, folder: from.id });
        const inActorFolder = await execJs<number>(clientId, `return game.folders.get(${js(actorFolder!.id)})?.contents.length ?? -1;`);
        expect(inActorFolder).toBe(0);
      }, 120000);

      // The GM check of create-folder comes first. This test needs no new
      // module code, thus it runs on each module version.
      test('POST /create-folder with path is refused for a player, and no folder remains', async () => {
        requireFixtures();
        const first = `${prefix}-player-path`;

        const byName = await asPlayer('POST', '/create-folder', { body: { folderType: 'JournalEntry', name: `${first}-name` } });
        expect(byName.status).toBe(400);
        expect(byName.data.error).toContain('must be a GM');

        const bodies = [
          { folderType: 'JournalEntry', path: `${first}/${first}-child` },
          { folderType: 'JournalEntry', path: first },
          { folderType: 'JournalEntry', parentFolderId: journalFolder!.id, path: `${first}/${first}-child` },
          // The first folder exists. The player still cannot make the second one.
          { folderType: 'JournalEntry', path: `${prefix}-journals/${first}-child` },
        ];
        for (const body of bodies) {
          const response = await asPlayer('POST', '/create-folder', { body });
          expect(response.status).toBe(400);
          expect(response.data.error).toContain('must be a GM');
          expect(response.data.data ?? null).toBeNull();
        }
        // /batch sends the same message to the module, with the user of the key.
        const batch = await asPlayer('POST', '/batch', {
          body: { operations: bodies.map(params => ({ type: 'create-folder', params: { ...params, userId: 'Gamemaster' } })) },
        });
        expect(batch.status).toBe(200);
        expect(batch.data.results).toHaveLength(bodies.length);
        for (const result of batch.data.results) {
          expect(result.success).toBe(false);
          expect(result.error).toContain('must be a GM');
        }
        expect(await folderNames(clientId, first)).toEqual([]);
      }, 60000);
    });

  });
});
