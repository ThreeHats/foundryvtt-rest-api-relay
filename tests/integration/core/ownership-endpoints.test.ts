/**
 * @description Document ownership endpoint tests
 * @endpoints GET /ownership, PUT /ownership, DELETE /ownership
 *
 * Runs after entity-endpoints.test.ts, which creates the primary test actor
 * and journal entry. Uses a world user as the ownership target and removes
 * the entry again at the end, so world state is left unchanged.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getEntityUuid } from '../../helpers/testEntities';
import * as path from 'path';

const capturedExamples: any[] = [];

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' }
];

function getConfig(uuid: string): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/ownership`,
      host: ['{{baseUrl}}'],
      path: ['ownership'],
      query: [
        { key: 'clientId', value: '{{clientId}}' },
        { key: 'uuid', value: uuid }
      ]
    },
    method: 'GET',
    header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
  };
}

function putConfig(body: any): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/ownership`,
      host: ['{{baseUrl}}'],
      path: ['ownership'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'PUT',
    header: apiHeaders,
    body: { mode: 'raw', raw: JSON.stringify(body) }
  };
}

function deleteConfig(query: Record<string, string>): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/ownership`,
      host: ['{{baseUrl}}'],
      path: ['ownership'],
      query: [
        { key: 'clientId', value: '{{clientId}}' },
        ...Object.entries(query).map(([key, value]) => ({ key, value }))
      ]
    },
    method: 'DELETE',
    header: apiHeaders,
    body: { mode: 'raw', raw: JSON.stringify({}) }
  };
}

describe('Document Ownership', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/ownership-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    let targetUserId: string | undefined;
    let actorUuid: string | undefined;
    let journalUuid: string | undefined;

    function requireSetup() {
      expect(actorUuid).toBeTruthy();
      expect(targetUserId).toBeTruthy();
    }

    describe(`Document ownership CRUD (v${version})`, () => {
      test('setup - resolve test documents and a target user', async () => {
        setVariable('clientId', getClientId());
        actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();
        journalUuid = getEntityUuid(version, 'JournalEntry', 'primary');
        expect(journalUuid).toBeTruthy();

        const usersConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/users',
            host: ['{{baseUrl}}'],
            path: ['users'],
            query: [{ key: 'clientId', value: '{{clientId}}' }]
          },
          method: 'GET',
          header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
        };
        const response = await makeRequest(replaceVariables(usersConfig, testVariables));
        expect(response.status).toBe(200);
        const users = response.data.data;
        expect(Array.isArray(users)).toBe(true);
        expect(users.length).toBeGreaterThan(0);
        targetUserId = users[0].id;
      }, 30000);

      test('reading ownership returns the map, the default and a user list', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const captured = await captureExample(getConfig(actorUuid!), testVariables, '/ownership');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('uuid', actorUuid);
        expect(captured.response.data).toHaveProperty('id', actorUuid!.split('.').pop());
        expect(captured.response.data).toHaveProperty('ownership');
        expect(captured.response.data).toHaveProperty('default');
        expect(Array.isArray(captured.response.data.users)).toBe(true);
      }, 30000);

      test('a level name sets OBSERVER and reports level 2', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          putConfig({ uuid: actorUuid, targetUserId, level: 'OBSERVER' }),
          testVariables,
          '/ownership - set'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.level).toBe(2);
        expect(captured.response.data.levelName).toBe('OBSERVER');
        expect(captured.response.data.updated).toHaveLength(1);
        expect(captured.response.data.updated[0].type).toBe('Actor');
        expect(captured.response.data.updated[0].ownership[targetUserId!]).toBe(2);
        expect(captured.response.data.failed).toEqual([]);
      }, 30000);

      test('level 3 sets OWNER and reports the level name', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          putConfig({ uuid: actorUuid, targetUserId, level: 3 }), testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.level).toBe(3);
        expect(response.data.levelName).toBe('OWNER');
        expect(response.data.updated[0].ownership[targetUserId!]).toBe(3);
      }, 30000);

      test('a later read reports the new level and its name', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(getConfig(actorUuid!), testVariables));
        expect(response.status).toBe(200);
        expect(response.data.ownership[targetUserId!]).toBe(3);
        const entry = response.data.users.find((u: any) => u.userId === targetUserId);
        expect(entry).toBeDefined();
        expect(entry.levelName).toBe('OWNER');
      }, 30000);

      test('a uuids array updates the known uuid and fails the unknown one', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          putConfig({ uuids: [actorUuid, 'Actor.nosuchactor0000'], targetUserId, level: 'LIMITED' }),
          testVariables
        ));

        expect(response.status).toBe(200);
        expect(response.data.updated).toHaveLength(1);
        expect(response.data.updated[0].ownership[targetUserId!]).toBe(1);
        expect(response.data.failed).toHaveLength(1);
        expect(response.data.failed[0].identifier).toBe('Actor.nosuchactor0000');
        expect(response.data.failed[0].error).toMatch(/Document not found/);
      }, 30000);

      test('the party selector updates its matches with no failures', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          putConfig({ selector: 'party', targetUserId, level: 'OBSERVER' }), testVariables
        ));

        // The test world may or may not contain character-type actors; the
        // selector matches zero or more documents, so only the shape is fixed.
        expect(response.status).toBe(200);
        expect(Array.isArray(response.data.updated)).toBe(true);
        expect(response.data.failed).toEqual([]);
      }, 30000);

      test('400 unless exactly one of uuid, uuids or selector is given', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const none = await makeRequest(replaceVariables(
          putConfig({ targetUserId, level: 'OWNER' }), testVariables
        ));
        expect(none.status).toBe(400);
        expect(none.data.error).toMatch(/Pass exactly one of uuid, uuids, selector/);

        const both = await makeRequest(replaceVariables(
          putConfig({ uuid: actorUuid, uuids: [actorUuid], targetUserId, level: 'OWNER' }),
          testVariables
        ));
        expect(both.status).toBe(400);
        expect(both.data.error).toMatch(/Pass exactly one of uuid, uuids, selector/);
      }, 30000);

      test('400 for an unknown ownership level', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          putConfig({ uuid: actorUuid, targetUserId, level: 'SUPERUSER' }), testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Invalid ownership level/);
      }, 30000);

      test('400 when the target user does not exist', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          putConfig({ uuid: actorUuid, targetUserId: 'no-such-user-xyz', level: 'OWNER' }), testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Target user not found/);
      }, 30000);

      test('400 when the document does not exist', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          getConfig('Actor.nosuchactor0000'), testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Document not found/);
      }, 30000);

      test('set, read and clear ownership on a journal entry', async () => {
        requireSetup();
        expect(journalUuid).toBeTruthy();
        setVariable('clientId', getClientId());

        const put = await makeRequest(replaceVariables(
          putConfig({ uuid: journalUuid, targetUserId, level: 'OBSERVER' }), testVariables
        ));
        expect(put.status).toBe(200);
        expect(put.data.updated).toHaveLength(1);
        expect(put.data.updated[0].type).toBe('JournalEntry');
        expect(put.data.updated[0].ownership[targetUserId!]).toBe(2);

        const get = await makeRequest(replaceVariables(getConfig(journalUuid!), testVariables));
        expect(get.status).toBe(200);
        expect(get.data.uuid).toBe(journalUuid);
        expect(get.data.ownership[targetUserId!]).toBe(2);

        const del = await makeRequest(replaceVariables(
          deleteConfig({ uuid: journalUuid!, targetUserId: targetUserId! }), testVariables
        ));
        expect(del.status).toBe(200);
        expect(del.data.updated).toHaveLength(1);
        expect(del.data.updated[0].ownership).not.toHaveProperty(targetUserId!);
      }, 60000);

      test('a clear removes the target user from the actor map', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const captured = await captureExample(
          deleteConfig({ uuid: actorUuid!, targetUserId: targetUserId! }),
          testVariables,
          '/ownership - clear'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.targetUserId).toBe(targetUserId);
        expect(captured.response.data.updated).toHaveLength(1);
        expect(captured.response.data.updated[0].ownership).not.toHaveProperty(targetUserId!);
      }, 30000);

      test("400 when the clear target is 'default'", async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          deleteConfig({ uuid: actorUuid!, targetUserId: 'default' }), testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/not a valid clear target/);
      }, 30000);

      test('400 when the clear target user does not exist', async () => {
        requireSetup();
        setVariable('clientId', getClientId());

        const response = await makeRequest(replaceVariables(
          deleteConfig({ uuid: actorUuid!, targetUserId: 'no-such-user-xyz' }), testVariables
        ));

        expect(response.status).toBe(400);
        expect(response.data.error).toMatch(/Target user not found/);
      }, 30000);
    });
  });
});
