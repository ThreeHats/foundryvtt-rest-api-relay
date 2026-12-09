/**
 * @description Entity search by text query and by filter
 * @endpoints GET /search
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion, tryGetClientId } from '../../helpers/multiVersion';
import { getEntityUuid } from '../../helpers/testEntities';
import { requirePrecondition } from '../../helpers/skips';
import { execJs, js } from '../../helpers/executeJs';
import { WorldUser, createWorldUser, deleteWorldUser } from '../../helpers/worldUsers';
import { SecondPlayer, closePlayerClient, openPlayerClient, secondClientReady, until } from '../../helpers/foundryBrowser';
import {
  SURFACE_PREFIX, MadeDocument, call, makeActor, module4Ready, removeByNamePrefix, removeDocuments, setCharacter,
} from '../../helpers/apiSurface';
import * as path from 'path';

const capturedExamples: any[] = [];

/** The suite that needs a second Foundry client. The skip allowlist names it. */
const OWNER_ACTIVE_SUITE = 'Search owner filter across clients';

describe('Search', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/search-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`/search (v${version})`, () => {
      test('a filter with no query returns only actors, including the seeded actor', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/search',
            host: ['{{baseUrl}}'],
            path: ['search'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'filter', value: 'documentType:Actor' },
              { key: 'excludeCompendiums', value: 'true' },
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const captured = await captureExample(requestConfig, testVariables, '/search');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('results');
        expect(Array.isArray(captured.response.data.results)).toBe(true);
        expect(captured.response.data.results.length).toBeGreaterThan(0);
        expect(captured.response.data.results.every((r: any) => r.documentType === 'Actor')).toBe(true);
        const expectedUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(captured.response.data.results.some((r: any) => r.uuid === expectedUuid)).toBe(true);
      });

      test('a text query returns the matching items and echoes the query', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/search',
            host: ['{{baseUrl}}'],
            path: ['search'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'query',
                value: 'test-',
              },
              {
                key: 'filter',
                value: `documentType:Item`,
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
          '/search'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('query');
        expect(captured.response.data).toHaveProperty('results');
        expect(captured.response.data.results.length).toBeGreaterThan(0);
        const expectedUuid = getEntityUuid(version, 'Item', 'primary');
        expect(captured.response.data.results.some((r: any) => r.uuid === expectedUuid)).toBe(true);
        expect(captured.response.data.results[0]).toHaveProperty('documentType', 'Item');
      });
    });

    describe(`/search player filters (v${version})`, () => {
      const suite = `/search player filters (v${version})`;
      // The GM actor has the query as its full name, thus it is the best match.
      const prefix = `${SURFACE_PREFIX}-search-v${version}`;
      let player: WorldUser | null = null;
      let gmOnly: MadeDocument | null = null;
      let owned: MadeDocument | null = null;
      let shared: MadeDocument | null = null;
      let assigned: MadeDocument | null = null;

      /** The UUIDs that GET /search gives for the fixture actors, at GM level. */
      async function search(clientId: string, extra: Record<string, string>) {
        const response = await call('GET', '/search', {
          clientId,
          query: { query: prefix, filter: 'documentType:Actor', excludeCompendiums: 'true', limit: '500', ...extra },
        });
        expect(response.status).toBe(200);
        // The search also gives near matches. Only the fixtures count here.
        return (response.data.results as any[])
          .filter(r => String(r.name).startsWith(prefix))
          .map(r => r.uuid as string);
      }

      beforeAll(async () => {
        const clientId = getClientId();
        await removeByNamePrefix(clientId, prefix);
        player = await createWorldUser(clientId, `test-api-user-search-v${version}`);
        gmOnly = await makeActor(clientId, prefix, { default: 0 });
        owned = await makeActor(clientId, `${prefix}-owned`, { default: 0, [player.id]: 3 });
        // A shared actor, for example a loot actor: each player is an owner.
        shared = await makeActor(clientId, `${prefix}-shared`, { default: 3 });
        assigned = await makeActor(clientId, `${prefix}-assigned`, { default: 0, [player.id]: 3 });
        await setCharacter(clientId, player.id, assigned.id);
      }, 120000);

      afterAll(async () => {
        const clientId = tryGetClientId(version);
        if (!clientId) return;
        if (player) await setCharacter(clientId, player.id, null).catch(() => undefined);
        await removeDocuments(clientId, [gmOnly?.uuid, owned?.uuid, shared?.uuid, assigned?.uuid]);
        await removeByNamePrefix(clientId, prefix);
        if (player) await deleteWorldUser(clientId, player.id);
      }, 120000);

      test('with no filter, the search finds the four fixture actors', async () => {
        const clientId = getClientId();
        requirePrecondition(gmOnly && owned && shared && assigned, 'the actors that beforeAll makes');
        const uuids = await search(clientId, {});
        expect(uuids).toEqual(expect.arrayContaining([gmOnly.uuid, owned.uuid, shared.uuid, assigned.uuid]));
      }, 30000);

      test('hasPlayerOwner keeps only the documents that a player owns', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'hasPlayerOwner keeps only the documents that a player owns'))) return;
        requirePrecondition(gmOnly && owned && shared && assigned, 'the actors that beforeAll makes');

        const uuids = await search(clientId, { hasPlayerOwner: 'true' });
        expect(uuids).toEqual(expect.arrayContaining([owned.uuid, shared.uuid, assigned.uuid]));
        expect(uuids).not.toContain(gmOnly.uuid);

        // The seeded actor of the entity suite has no player owner.
        const seeded = getEntityUuid(version, 'Actor', 'primary');
        requirePrecondition(seeded, 'the primary actor that the entity suite makes');
        const all = await call('GET', '/search', {
          clientId,
          query: { filter: 'documentType:Actor', excludeCompendiums: 'true', limit: '500', hasPlayerOwner: 'true' },
        });
        expect(all.status).toBe(200);
        const allUuids = (all.data.results as any[]).map(r => r.uuid);
        expect(allUuids).toContain(owned.uuid);
        expect(allUuids).not.toContain(seeded);
      }, 30000);

      test('hasPlayerOwner=false is the same as no filter', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'hasPlayerOwner=false is the same as no filter'))) return;
        const without = await search(clientId, {});
        const withFalse = await search(clientId, { hasPlayerOwner: 'false', ownerActive: 'false', assignedCharacter: 'false' });
        expect(withFalse).toEqual(without);
      }, 30000);

      test('assignedCharacter keeps only the character of a player', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'assignedCharacter keeps only the character of a player'))) return;
        requirePrecondition(gmOnly && owned && shared && assigned, 'the actors that beforeAll makes');

        const uuids = await search(clientId, { assignedCharacter: 'true' });
        expect(uuids).toEqual([assigned.uuid]);
      }, 30000);

      test('the filters combine with AND', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'the filters combine with AND'))) return;
        requirePrecondition(assigned, 'the actors that beforeAll makes');

        const uuids = await search(clientId, { hasPlayerOwner: 'true', assignedCharacter: 'true' });
        expect(uuids).toEqual([assigned.uuid]);
      }, 30000);

      test('ownerActive drops the documents of a player who is not logged in', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'ownerActive drops the documents of a player who is not logged in'))) return;
        requirePrecondition(player && owned && assigned && gmOnly, 'the fixtures that beforeAll makes');
        const active = await execJs<boolean>(clientId, `return game.users.get(${js(player.id)})?.active === true;`);
        requirePrecondition(active === false, 'a test player who is not logged in');

        const uuids = await search(clientId, { ownerActive: 'true' });
        // The only owner of these two is the test player.
        expect(uuids).not.toContain(owned.uuid);
        expect(uuids).not.toContain(assigned.uuid);
        expect(uuids).not.toContain(gmOnly.uuid);

        // A filter that drops each document passes the lines above. Thus the
        // test sets the login state of the player on the relay client, and the
        // same search must then return the documents of the player.
        const setActive = (value: boolean) => execJs<boolean>(clientId, `
          const user = game.users.get(${js(player!.id)});
          user.active = ${js(value)};
          return user.active === true;
        `);
        try {
          requirePrecondition(await setActive(true), 'a relay client that shows the test player as logged in after the test sets that state');
          const whileActive = await search(clientId, { ownerActive: 'true' });
          expect(whileActive).toEqual(expect.arrayContaining([owned.uuid, assigned.uuid, shared!.uuid]));
          expect(whileActive).not.toContain(gmOnly.uuid);
        } finally {
          await setActive(false).catch(() => undefined);
        }
        expect(await search(clientId, { ownerActive: 'true' })).toEqual(uuids);
      }, 60000);

      test('the limit applies after the filter', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'the limit applies after the filter'))) return;
        requirePrecondition(gmOnly && owned && shared && assigned, 'the actors that beforeAll makes');

        // Without the filter, the best match is the GM actor.
        const first = await search(clientId, { limit: '1' });
        expect(first).toEqual([gmOnly.uuid]);

        // A filter that runs after the cut gives an empty list here.
        const uuids = await search(clientId, { limit: '1', hasPlayerOwner: 'true' });
        expect(uuids).toHaveLength(1);
        expect([owned.uuid, shared.uuid, assigned.uuid]).toContain(uuids[0]);
      }, 30000);

      test('a compendium entry passes no player filter', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'a compendium entry passes no player filter'))) return;

        // The compendium suite finds pack entries with this query.
        const plain = await call('GET', '/search', { clientId, query: { query: 'a', limit: '50' } });
        expect(plain.status).toBe(200);
        requirePrecondition(
          (plain.data.results as any[]).some(r => String(r.uuid).startsWith('Compendium.')),
          'a Compendium.* result for the query "a" with no player filter');

        for (const name of ['hasPlayerOwner', 'ownerActive', 'assignedCharacter']) {
          const response = await call('GET', '/search', { clientId, query: { query: 'a', limit: '500', [name]: 'true' } });
          expect(response.status).toBe(200);
          const packEntries = (response.data.results as any[]).filter(r => String(r.uuid).startsWith('Compendium.'));
          expect(packEntries).toEqual([]);
        }
      }, 60000);

      // The relay makes this check, thus it needs no module version.
      test.each(['hasPlayerOwner', 'ownerActive', 'assignedCharacter'])(
        '400 from the relay when %s is not a boolean', async (name) => {
          const clientId = getClientId();
          const response = await call('GET', '/search', { clientId, query: { query: 'a', [name]: 'yes' } });
          expect(response.status).toBe(400);
          expect(response.data.error).toBe(`'${name}' must be a valid boolean`);
        });
    });

    describe(`${OWNER_ACTIVE_SUITE} (v${version})`, () => {
      const suite = `${OWNER_ACTIVE_SUITE} (v${version})`;
      const prefix = `${SURFACE_PREFIX}-active-v${version}`;
      let clientId = '';
      let online: SecondPlayer | null = null;
      let offline: WorldUser | null = null;
      let ownedByOnline: MadeDocument | null = null;
      let ownedByOffline: MadeDocument | null = null;

      beforeAll(async () => {
        clientId = getClientId();
        await removeByNamePrefix(clientId, prefix);
        const sceneId = await execJs<string | null>(clientId, `return canvas.scene?.id ?? null;`);
        requirePrecondition(sceneId, 'a scene that the relay client views');
        online = await openPlayerClient(clientId, version, 'rest-api-search-online-player', sceneId);
        if (!online) return;
        offline = await createWorldUser(clientId, `test-api-user-search-offline-v${version}`);
        ownedByOnline = await makeActor(clientId, `${prefix}-online`, { default: 0, [online.user.id]: 3 });
        ownedByOffline = await makeActor(clientId, `${prefix}-offline`, { default: 0, [offline.id]: 3 });
      }, 300000);

      afterAll(async () => {
        if (!clientId) return;
        await removeDocuments(clientId, [ownedByOnline?.uuid, ownedByOffline?.uuid]);
        await removeByNamePrefix(clientId, prefix);
        if (offline) await deleteWorldUser(clientId, offline.id);
        await closePlayerClient(clientId, online);
      }, 120000);

      test('ownerActive keeps the documents of a player who is logged in', async () => {
        const testName = 'ownerActive keeps the documents of a player who is logged in';
        if (!secondClientReady(online, suite, testName)) return;
        if (!(await module4Ready(clientId, suite, testName))) return;
        requirePrecondition(ownedByOnline && ownedByOffline, 'the actors that beforeAll makes');
        const active = await until(
          () => execJs<boolean>(clientId, `return game.users.get(${js(online!.user.id)})?.active === true;`),
          value => value === true, 15000);
        requirePrecondition(active, 'the second client shows as logged in on the relay client');

        const response = await call('GET', '/search', {
          clientId,
          query: { query: prefix, filter: 'documentType:Actor', excludeCompendiums: 'true', ownerActive: 'true' },
        });
        expect(response.status).toBe(200);
        const fixtures = (results: any[]) => results.filter(r => String(r.name).startsWith(prefix)).map(r => r.uuid);
        expect(fixtures(response.data.results)).toEqual([ownedByOnline.uuid]);

        // The two actors have a player owner. Only one owner is logged in.
        const owners = await call('GET', '/search', {
          clientId,
          query: { query: prefix, filter: 'documentType:Actor', excludeCompendiums: 'true', hasPlayerOwner: 'true' },
        });
        expect(fixtures(owners.data.results).sort())
          .toEqual([ownedByOnline.uuid, ownedByOffline.uuid].sort());
      }, 60000);
    });

  });

});
