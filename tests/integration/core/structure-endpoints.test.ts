/**
 * @description Folder create, read and delete, plus the world structure tree
 * @endpoints POST /create-folder, GET /structure, GET /contents/:path, GET /get-folder, DELETE /delete-folder
 */

import { describe, test, expect, afterAll, beforeAll } from '@jest/globals';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion, tryGetClientId } from '../../helpers/multiVersion';
import { requirePrecondition } from '../../helpers/skips';
import { execJs, js } from '../../helpers/executeJs';
import { SURFACE_PREFIX, call, folderNames, module4Ready, removeByNamePrefix } from '../../helpers/apiSurface';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';


const capturedExamples: any[] = [];

describe('Structure', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/structure-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`/create-folder (v${version})`, () => {
      test('creates a Scene folder and returns its id, uuid and type', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/create-folder',
            host: ['{{baseUrl}}'],
            path: ['create-folder'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'name',
                value: 'test-folder',
              },
              {
                key: 'folderType',
                value: 'Scene',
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
          ]
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/create-folder'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('id');
        expect(captured.response.data.data).toHaveProperty('uuid');
        expect(captured.response.data.data).toHaveProperty('name');
        expect(captured.response.data.data.name).toBe('test-folder');
        expect(captured.response.data.data).toHaveProperty('type');
        expect(captured.response.data.data.type).toBe('Scene');
        expect(captured.response.data.data).toHaveProperty('parentFolder');

        setGlobalVariable(version, 'folderName', captured.response.data.data.name);
        setGlobalVariable(version, 'folderType', captured.response.data.data.type);
        setGlobalVariable(version, 'folderId', captured.response.data.data.id);
        setGlobalVariable(version, 'folderUuid', captured.response.data.data.uuid);
      });
    });

    describe(`/structure (v${version})`, () => {
      test('lists the world folders and entities, including the new folder', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/structure',
            host: ['{{baseUrl}}'],
            path: ['structure'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'includeEntityData',
                value: 'true',
              },
              {
                key: 'recursive',
                value: 'true',
              },
              {
                key: 'types',
                value: 'Scene',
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
          '/structure'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('folders');
        expect(captured.response.data.data.folders).toBeInstanceOf(Object);
        expect(captured.response.data.data.folders).toHaveProperty(getGlobalVariable(version, 'folderName'));
        expect(captured.response.data.data.folders[getGlobalVariable(version, 'folderName')]).toHaveProperty('id');
        expect(captured.response.data.data.folders[getGlobalVariable(version, 'folderName')]).toHaveProperty('uuid');
        expect(captured.response.data.data.folders[getGlobalVariable(version, 'folderName')]).toHaveProperty('type');
        expect(captured.response.data.data).toHaveProperty('entities');
      });
    });

    describe(`/contents (v${version})`, () => {
      test('deprecated route answers 400 with a usage example', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/contents/:path',
            host: ['{{baseUrl}}'],
            path: ['contents'],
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
          '/contents/:path'
        );

        // Deprecated route: it answers 400, thus it stays out of the examples.
        expect(captured.response.status).toBe(400);
        expect(captured.response.data.error).toBeTruthy();
        expect(captured.response.data.message).toBeTruthy();
        expect(captured.response.data.example).toBeTruthy();
      });
    });

    describe(`/get-folder (v${version})`, () => {
      test('finds the folder by name and returns its contents', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/get-folder',
            host: ['{{baseUrl}}'],
            path: ['get-folder'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'name',
                value: getGlobalVariable(version, 'folderName'),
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
          '/get-folder'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('id');
        expect(captured.response.data.data).toHaveProperty('uuid');
        expect(captured.response.data.data).toHaveProperty('name');
        expect(captured.response.data.data).toHaveProperty('type');
        expect(captured.response.data.data).toHaveProperty('parentFolder');
        expect(captured.response.data.data).toHaveProperty('contents');
        expect(captured.response.data.data.contents).toBeInstanceOf(Array);
      });
    });

    describe(`/delete-folder (v${version})`, () => {
      test('deletes the folder and reports the entity and folder counts', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/delete-folder',
            host: ['{{baseUrl}}'],
            path: ['delete-folder'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'folderId',
                value: getGlobalVariable(version, 'folderId'),
              }
            ]
          },
          method: 'DELETE',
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
          '/delete-folder'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('data');
        expect(captured.response.data.data).toHaveProperty('deleted');
        expect(captured.response.data.data.deleted).toBe(true);
        expect(captured.response.data.data).toHaveProperty('folderId');
        expect(captured.response.data.data.folderId).toBe(getGlobalVariable(version, 'folderId'));
        expect(captured.response.data.data).toHaveProperty('entitiesDeleted');
        expect(captured.response.data.data).toHaveProperty('foldersDeleted');
      });
    });

    describe(`/create-folder with path (v${version})`, () => {
      const suite = `/create-folder with path (v${version})`;
      const prefix = `${SURFACE_PREFIX}-path-v${version}`;
      const root = `${prefix}-root`;
      const mid = `${prefix}-mid`;
      const leaf = `${prefix}-leaf`;
      let leafId = '';
      let midId = '';
      let rootId = '';

      /** The module puts the folder, `path` and `created` inside `data`. */
      const replyOf = (response: any) => response.data.data;

      /** The fixture folders of the world: id, name and parent id. */
      function readFolders(clientId: string) {
        return execJs<Array<{ id: string; name: string; type: string; parent: string | null }>>(clientId, `
          return game.folders.filter(f => typeof f.name === "string" && f.name.startsWith(${js(prefix)}))
            .map(f => ({ id: f.id, name: f.name, type: f.type, parent: f.folder?.id ?? null }));
        `);
      }

      beforeAll(async () => {
        await removeByNamePrefix(getClientId(), prefix);
      }, 60000);

      afterAll(async () => {
        const clientId = tryGetClientId(version);
        if (clientId) await removeByNamePrefix(clientId, prefix);
      }, 60000);

      test('makes each folder of a path of three names', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'makes each folder of a path of three names'))) return;

        const response = await call('POST', '/create-folder', {
          clientId, body: { folderType: 'JournalEntry', path: `${root}/${mid}/${leaf}` },
        });
        expect(response.status).toBe(200);
        // No copy of the two keys beside data.
        expect(response.data.path).toBeUndefined();
        expect(response.data.created).toBeUndefined();
        const reply = replyOf(response);
        expect(reply.name).toBe(leaf);
        expect(reply.type).toBe('JournalEntry');
        expect(reply.path).toBe(`${root}/${mid}/${leaf}`);
        expect(reply.created).toHaveLength(3);

        const folders = await readFolders(clientId);
        expect(folders).toHaveLength(3);
        const byName = Object.fromEntries(folders.map(f => [f.name, f]));
        expect(byName[root].parent).toBeNull();
        expect(byName[mid].parent).toBe(byName[root].id);
        expect(byName[leaf].parent).toBe(byName[mid].id);
        expect(folders.every(f => f.type === 'JournalEntry')).toBe(true);
        expect([...reply.created].sort()).toEqual(folders.map(f => f.id).sort());
        expect(reply.id).toBe(byName[leaf].id);
        expect(reply.parentFolder).toBe(byName[mid].id);

        rootId = byName[root].id;
        midId = byName[mid].id;
        leafId = byName[leaf].id;
      }, 30000);

      test('uses the folders that exist, and makes none again', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'uses the folders that exist, and makes none again'))) return;
        requirePrecondition(leafId, 'the folders that the first test of this group makes');

        const response = await call('POST', '/create-folder', {
          clientId, body: { folderType: 'JournalEntry', path: `${root}/${mid}/${leaf}` },
        });
        expect(response.status).toBe(200);
        const reply = replyOf(response);
        expect(reply.id).toBe(leafId);
        expect(reply.created).toEqual([]);
        expect(await readFolders(clientId)).toHaveLength(3);
      }, 30000);

      test('makes only the folders that are absent', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'makes only the folders that are absent'))) return;
        requirePrecondition(midId, 'the folders that the first test of this group makes');

        const response = await call('POST', '/create-folder', {
          clientId, body: { folderType: 'JournalEntry', path: `${root}/${mid}/${leaf}-2` },
        });
        expect(response.status).toBe(200);
        const reply = replyOf(response);
        expect(reply.name).toBe(`${leaf}-2`);
        expect(reply.parentFolder).toBe(midId);
        expect(reply.created).toEqual([reply.id]);
        expect(await readFolders(clientId)).toHaveLength(4);
      }, 30000);

      test('a folder of a different type with the same name is not used', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'a folder of a different type with the same name is not used'))) return;
        requirePrecondition(rootId, 'the folders that the first test of this group makes');

        const response = await call('POST', '/create-folder', { clientId, body: { folderType: 'Actor', path: root } });
        expect(response.status).toBe(200);
        const reply = replyOf(response);
        expect(reply.type).toBe('Actor');
        expect(reply.id).not.toBe(rootId);
        expect(reply.created).toEqual([reply.id]);
      }, 30000);

      test('the path starts at parentFolderId', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'the path starts at parentFolderId'))) return;
        requirePrecondition(rootId, 'the folders that the first test of this group makes');

        // Query parameters, as the name form of this route takes them.
        const response = await call('POST', '/create-folder', {
          clientId, query: { folderType: 'JournalEntry', parentFolderId: rootId, path: `${prefix}-below-root` },
        });
        expect(response.status).toBe(200);
        const reply = replyOf(response);
        expect(reply.name).toBe(`${prefix}-below-root`);
        expect(reply.parentFolder).toBe(rootId);
        expect(reply.created).toHaveLength(1);
      }, 30000);

      test('a path deeper than the Foundry limit gives an error and makes no folder', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'a path deeper than the Foundry limit gives an error and makes no folder'))) return;
        const maxDepth = await execJs<number>(clientId, `return CONST.FOLDER_MAX_DEPTH;`);
        requirePrecondition(Number.isInteger(maxDepth) && maxDepth > 0, 'CONST.FOLDER_MAX_DEPTH of this Foundry version');
        const before = await readFolders(clientId);

        const names = Array.from({ length: maxDepth + 1 }, (_, i) => `${prefix}-deep-${i + 1}`);
        const response = await call('POST', '/create-folder', {
          clientId, body: { folderType: 'JournalEntry', path: names.join('/') },
        });
        expect(response.status).toBe(400);
        expect(typeof response.data.error).toBe('string');
        expect(response.data.error.length).toBeGreaterThan(0);
        // All checks run before the first write.
        expect(await readFolders(clientId)).toEqual(before);

        // The limit counts the parent folders also.
        requirePrecondition(leafId, 'the folders that the first test of this group makes');
        const below = Array.from({ length: maxDepth - 2 }, (_, i) => `${prefix}-under-leaf-${i + 1}`);
        if (below.length > 0) {
          const nested = await call('POST', '/create-folder', {
            clientId, body: { folderType: 'JournalEntry', parentFolderId: leafId, path: below.join('/') },
          });
          expect(nested.status).toBe(400);
          expect(await readFolders(clientId)).toEqual(before);
        }
      }, 60000);

      // The relay makes these checks, thus they need no module version.
      test('400 from the relay for name and path together', async () => {
        const response = await call('POST', '/create-folder', {
          clientId: getClientId(), body: { folderType: 'JournalEntry', name: `${prefix}-both`, path: `${prefix}-both/x` },
        });
        expect(response.status).toBe(400);
        expect(response.data.error).toBe("Give 'name' or 'path', not the two");
      });

      test('400 from the relay for no name and no path', async () => {
        const response = await call('POST', '/create-folder', {
          clientId: getClientId(), body: { folderType: 'JournalEntry' },
        });
        expect(response.status).toBe(400);
        expect(response.data.error).toBe("'name' or 'path' is required");
      });

      test('400 from the relay for an empty folder name in the path', async () => {
        const clientId = getClientId();
        for (const path of [`${prefix}-empty//x`, `/${prefix}-empty`, `${prefix}-empty/`, `${prefix}-empty/ /x`, `${prefix}-empty/x/  `]) {
          const response = await call('POST', '/create-folder', { clientId, body: { folderType: 'JournalEntry', path } });
          expect(response.status).toBe(400);
          expect(response.data.error).toContain("'path' has an empty folder name");
        }
        expect(await folderNames(clientId, `${prefix}-empty`)).toEqual([]);
      });

      test('400 from the relay for a folder name of more than 255 characters', async () => {
        const response = await call('POST', '/create-folder', {
          clientId: getClientId(), body: { folderType: 'JournalEntry', path: `${prefix}-long/${'n'.repeat(256)}` },
        });
        expect(response.status).toBe(400);
        expect(response.data.error).toBe("A folder name in 'path' can hold 255 characters at most");
      });

      // POST /batch runs no route validator, thus the module makes these
      // checks. A caller must get the same text on the two routes.
      test('POST /batch gives the error text of the relay for a request that is not valid', async () => {
        const clientId = getClientId();
        if (!(await module4Ready(clientId, suite, 'POST /batch gives the error text of the relay for a request that is not valid'))) return;
        const base = `${prefix}-batch`;
        const emptyName = "'path' has an empty folder name. Put one '/' between two names, and none at the start or the end";
        const longName = "A folder name in 'path' can hold 255 characters at most";
        const cases: Array<[Record<string, unknown>, string]> = [
          [{ path: `${base}//x` }, emptyName],
          [{ path: `/${base}` }, emptyName],
          [{ path: `${base}/` }, emptyName],
          [{ path: `${base}/ /x` }, emptyName],
          [{ path: `${base}/${'n'.repeat(256)}` }, longName],
          // The limit counts characters: 256 characters of two UTF-16 units each.
          [{ path: `${base}/${'\u{1F600}'.repeat(256)}` }, longName],
          [{ name: `${base}-both`, path: `${base}-both/x` }, "Give 'name' or 'path', not the two"],
          [{}, "'name' or 'path' is required"],
          [{ path: [base, 'x'] }, "'path' must be a string"],
        ];

        const response = await call('POST', '/batch', {
          clientId,
          body: { operations: cases.map(([params]) => ({ type: 'create-folder', params: { folderType: 'JournalEntry', ...params } })) },
        });
        expect(response.status).toBe(200);
        expect(response.data.results).toHaveLength(cases.length);
        for (const [index, [params, error]] of cases.entries()) {
          const result = response.data.results[index];
          expect({ params, success: result.success, error: result.error }).toEqual({ params, success: false, error });
        }
        expect(await folderNames(clientId, base)).toEqual([]);

        // The HTTP route gives the same text for the same request.
        for (const [params, error] of cases) {
          const single = await call('POST', '/create-folder', { clientId, body: { folderType: 'JournalEntry', ...params } });
          expect(single.status).toBe(400);
          expect({ params, error: single.data.error }).toEqual({ params, error });
        }
        expect(await folderNames(clientId, base)).toEqual([]);
      }, 120000);
    });

  });

});
