/**
 * @description Restores the original active scene and deletes the test scene.
 * It must run after canvas-endpoints.test.ts, which needs the test scene active.
 */

import { describe, test, expect } from '@jest/globals';
import { recordSkip } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { forEachVersion, tryGetClientId } from '../../helpers/multiVersion';
import { getGlobalVariable } from '../../helpers/globalVariables';
import { sweepTestEntities } from '../../helpers/entitySweep';

describe('Scene Cleanup', () => {
  // tryGetClientId is lenient: with no session for a version there is nothing to
  // clean up. A throw here would only add failures on top of the session failure.
  forEachVersion((version) => {
    describe(`Restore original scene (v${version})`, () => {
      test('POST /switch-scene restores the original active scene', async () => {
        const clientId = tryGetClientId(version);
        if (!clientId) {
          recordSkip('scene cleanup', 'scene restore', `No live session for v${version}`);
          return;
        }
        setVariable('clientId', clientId);

        const originalSceneId = getGlobalVariable(version, 'originalActiveSceneId');
        if (!originalSceneId) {
          recordSkip('scene cleanup', 'cleanup step', `No original active scene to restore`);
          return;
        }

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/switch-scene',
            host: ['{{baseUrl}}'],
            path: ['switch-scene'],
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
              sceneId: originalSceneId
            }, null, 2)
          }
        };

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        expect(response.status).toBe(200);
        expect(response.data.success).toBe(true);

        // Let the scene switch finish before the delete test below.
        await new Promise(resolve => setTimeout(resolve, 5000));
      }, 30000);

      test('DELETE /scene deletes the test scene', async () => {
        const clientId = tryGetClientId(version);
        if (!clientId) {
          recordSkip('scene cleanup', 'scene delete', `No live session for v${version}`);
          return;
        }
        setVariable('clientId', clientId);

        const sceneId = getGlobalVariable(version, 'testSceneId');
        if (!sceneId) {
          recordSkip('scene cleanup', 'cleanup step', `No test scene to delete`);
          return;
        }

        // Do not delete the scene that was active before the run.
        const originalSceneId = getGlobalVariable(version, 'originalActiveSceneId');
        if (sceneId === originalSceneId) {
          recordSkip('scene cleanup', 'delete', `Test scene is the original scene`);
          return;
        }

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/scene',
            host: ['{{baseUrl}}'],
            path: ['scene'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              },
              {
                key: 'sceneId',
                value: sceneId,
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

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        if (response.status !== 200) {
          console.log(`  ⚠ Failed to delete test scene (${response.status}):`, response.data);
        }
        expect(response.status).toBe(200);
        expect(response.data.success).toBe(true);
      }, 30000);

      test('sweeps any remaining test-named entities', async () => {
        // This sweep catches entities that a suite created but did not register
        // for cleanup. It runs after the scene tests above, thus it cannot race
        // their assertions.
        const clientId = tryGetClientId(version);
        if (!clientId) {
          recordSkip('scene cleanup', 'entity sweep', `No live session for v${version}`);
          return;
        }
        await sweepTestEntities(version, clientId);
      }, 60000);
    });
  });
});
