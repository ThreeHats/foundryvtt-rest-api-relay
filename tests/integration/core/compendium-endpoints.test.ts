/**
 * @description Compendium Endpoint Tests
 * @endpoints GET /compendium, GET /compendium/{pack}/{id}
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { requirePrecondition } from '../../helpers/skips';
import { execJs, js } from '../../helpers/executeJs';
import { WorldUser, createWorldUser, deleteWorldUser } from '../../helpers/worldUsers';
import { SURFACE_PREFIX, call } from '../../helpers/apiSurface';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

const capturedExamples: any[] = [];

describe('Compendium', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/compendium-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {

    describe(`GET /compendium (v${version})`, () => {
      // Exact path: it must keep answering beside /compendium/index and
      // /compendium/{pack}/{id}.
      test('lists the world packs with id, label and documentType', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/compendium',
            host: ['{{baseUrl}}'],
            path: ['compendium'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const captured = await captureExample(requestConfig, testVariables, '/compendium');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('compendiums');
        expect(Array.isArray(captured.response.data.compendiums)).toBe(true);

        if (captured.response.data.compendiums.length > 0) {
          const pack = captured.response.data.compendiums[0];
          expect(pack).toHaveProperty('id');
          expect(pack).toHaveProperty('label');
          expect(pack).toHaveProperty('documentType');
        } else {
          console.log('  ⚠ World has no compendium packs');
        }
      }, 30000);
    });

    describe(`GET /compendium/{pack}/{id} (v${version})`, () => {
      test('Setup: find a compendium entry via /search', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/search',
            host: ['{{baseUrl}}'],
            path: ['search'],
            query: [
              { key: 'clientId', value: '{{clientId}}' },
              { key: 'query', value: 'a' },
              { key: 'limit', value: '50' }
            ]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);

        // Compendium UUIDs look like: Compendium.<package>.<pack>.<DocType>.<id>
        // or (v10-) Compendium.<package>.<pack>.<id>
        const results = response.data.results || [];
        const compendiumEntry = results.find((r: any) => typeof r.uuid === 'string' && r.uuid.startsWith('Compendium.'));

        requirePrecondition(compendiumEntry,
          'a Compendium.* result from /search (dnd5e ships packs, so an empty ' +
          'result means the index or the world is wrong)');

        const parts = compendiumEntry.uuid.split('.');
        const packId = `${parts[1]}.${parts[2]}`;
        const docId = parts[parts.length - 1];

        setGlobalVariable(version, 'compendiumPackId', packId);
        setGlobalVariable(version, 'compendiumDocId', docId);
      }, 60000);

      test('returns the pack id and the document with id, name and data', async () => {
        setVariable('clientId', getClientId());
        const packId = getGlobalVariable(version, 'compendiumPackId');
        const docId = getGlobalVariable(version, 'compendiumDocId');

        if (!packId || !docId) {
          requirePrecondition(false,
            'a compendium entry in this world (dnd5e ships packs; an empty result means the world was built wrong)');
        }

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: `{{baseUrl}}/compendium/${packId}/${docId}`,
            host: ['{{baseUrl}}'],
            path: ['compendium', packId, docId],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const captured = await captureExample(requestConfig, testVariables, '/compendium/{pack}/{id}');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('pack', packId);
        expect(captured.response.data).toHaveProperty('document');
        expect(captured.response.data.document).toHaveProperty('id');
        expect(captured.response.data.document).toHaveProperty('name');
        expect(captured.response.data.document).toHaveProperty('data');
      }, 30000);

      test('400 for an unknown pack', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/compendium/nope.nothing/xyz',
            host: ['{{baseUrl}}'],
            path: ['compendium', 'nope.nothing', 'xyz'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(400);
        expect(response.data).toHaveProperty('error');
      }, 30000);
    });

    // PUT /update and DELETE /delete take the UUID of a pack entry. These
    // tests need no new parameter, thus they run with each module version.
    describe(`Compendium entry writes by UUID (v${version})`, () => {
      const packName = `${SURFACE_PREFIX}-pack-v${version}`;
      const entryName = `${SURFACE_PREFIX}-pack-entry`;
      let clientId = '';
      let pack = '';
      let keptUuid = '';
      let deletedUuid = '';
      let lockedUuid = '';
      let player: WorldUser | null = null;

      /** The names of the pack entries, by UUID, read from the pack and not from a cache of the world. */
      function readPack() {
        return execJs<Record<string, string>>(clientId, `
          const pack = game.packs.get(${js(pack)});
          const docs = await pack.getDocuments();
          return Object.fromEntries(docs.map(d => [d.uuid, d.name]));
        `);
      }

      function setLocked(locked: boolean) {
        return execJs(clientId, `
          await game.packs.get(${js(pack)}).configure({ locked: ${js(locked)} });
          return game.packs.get(${js(pack)}).locked;
        `);
      }

      beforeAll(async () => {
        clientId = getClientId();
        const made = await execJs<{ pack: string; uuids: string[] }>(clientId, `
          const Packs = foundry.documents?.collections?.CompendiumCollection ?? CompendiumCollection;
          const old = game.packs.get("world." + ${js(packName)});
          if (old) await old.deleteCompendium();
          const pack = await Packs.createCompendium({ name: ${js(packName)}, label: ${js(packName)}, type: "JournalEntry" });
          const uuids = [];
          for (const suffix of ["kept", "deleted", "locked"]) {
            const doc = await JournalEntry.create({ name: ${js(entryName)} + "-" + suffix }, { pack: pack.collection });
            uuids.push(doc.uuid);
          }
          return { pack: pack.collection, uuids };
        `);
        pack = made.pack;
        [keptUuid, deletedUuid, lockedUuid] = made.uuids;
        player = await createWorldUser(clientId, `test-api-user-pack-v${version}`);
      }, 120000);

      afterAll(async () => {
        if (!clientId) return;
        if (pack) {
          await execJs(clientId, `
            const pack = game.packs.get(${js(pack)});
            if (pack) { await pack.configure({ locked: false }); await pack.deleteCompendium(); }
            return true;
          `).catch(() => undefined);
        }
        if (player) await deleteWorldUser(clientId, player.id);
      }, 120000);

      test('the test pack is a world pack that is not locked', async () => {
        requirePrecondition(pack, 'the world pack that beforeAll makes');
        expect(pack).toBe(`world.${packName}`);
        expect(keptUuid.startsWith(`Compendium.${pack}.`)).toBe(true);
        const locked = await execJs<boolean>(clientId, `return game.packs.get(${js(pack)}).locked;`);
        expect(locked).toBe(false);
      }, 30000);

      test('PUT /update changes an entry of a pack that is not locked', async () => {
        requirePrecondition(keptUuid, 'the pack entries that beforeAll makes');

        const response = await call('PUT', '/update', {
          clientId, query: { uuid: keptUuid }, body: { data: { name: `${entryName}-renamed` } },
        });
        expect(response.status).toBe(200);
        expect(response.data.error).toBeUndefined();

        expect((await readPack())[keptUuid]).toBe(`${entryName}-renamed`);
        const read = await call('GET', '/get', { clientId, query: { uuid: keptUuid } });
        expect(read.status).toBe(200);
        expect(read.data.data.name).toBe(`${entryName}-renamed`);
      }, 30000);

      test('DELETE /delete removes an entry of a pack that is not locked', async () => {
        requirePrecondition(deletedUuid, 'the pack entries that beforeAll makes');

        const response = await call('DELETE', '/delete', { clientId, query: { uuid: deletedUuid } });
        expect(response.status).toBe(200);
        expect(response.data.success).toBe(true);

        const entries = await readPack();
        expect(Object.keys(entries)).not.toContain(deletedUuid);
        expect(Object.keys(entries)).toContain(keptUuid);
      }, 30000);

      test('a player with no owner level on the pack cannot update or delete an entry', async () => {
        requirePrecondition(player && lockedUuid, 'the player and the pack entries that beforeAll makes');
        const before = await readPack();

        const update = await call('PUT', '/update', {
          clientId, query: { uuid: lockedUuid, userId: player.id }, body: { data: { name: `${entryName}-by-player` } },
        });
        expect(update.status).toBe(400);
        expect(update.data.error).toContain('permission');

        const remove = await call('DELETE', '/delete', { clientId, query: { uuid: lockedUuid, userId: player.id } });
        expect(remove.status).toBe(400);
        expect(remove.data.error).toContain('permission');

        expect(await readPack()).toEqual(before);
      }, 30000);

      test('a locked pack refuses update and delete with the Foundry error', async () => {
        requirePrecondition(lockedUuid, 'the pack entries that beforeAll makes');
        expect(await setLocked(true)).toBe(true);
        try {
          const before = await readPack();

          const update = await call('PUT', '/update', {
            clientId, query: { uuid: lockedUuid }, body: { data: { name: `${entryName}-while-locked` } },
          });
          expect(update.status).toBe(400);
          expect(update.data.error).toMatch(/lock/i);

          const remove = await call('DELETE', '/delete', { clientId, query: { uuid: lockedUuid } });
          expect(remove.status).toBe(400);
          expect(remove.data.error).toMatch(/lock/i);

          expect(await readPack()).toEqual(before);
        } finally {
          await setLocked(false).catch(() => undefined);
        }
      }, 60000);
    });
  });
});
