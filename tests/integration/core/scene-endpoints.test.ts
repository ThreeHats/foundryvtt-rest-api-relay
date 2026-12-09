/**
 * @description Scene create, read, update, delete and activation
 * @endpoints GET /scene, POST /scene, PUT /scene, DELETE /scene, POST /switch-scene
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables';
import { requirePrecondition } from '../../helpers/skips';

import * as path from 'path';

const capturedExamples: any[] = [];

describe('Scene', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/scene-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`/scene (v${version})`, () => {
      test('setup - record the active scene id for the later restore', async () => {
        setVariable('clientId', getClientId());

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
                key: 'active',
                value: 'true',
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

        const resolvedConfig = replaceVariables(requestConfig, testVariables);
        const response = await makeRequest(resolvedConfig);

        // scene-cleanup.test.ts reads this id to put the scene back at the
        // end of the run. A failure here would disarm that restore, so it fails
        // loudly instead of passing.
        expect(response.status).toBe(200);
        requirePrecondition(response.data?.data?._id,
          'an active scene in the test world (its id arms the restore in scene-cleanup)');
        setGlobalVariable(version, 'originalActiveSceneId', response.data.data._id);
      });

      test('creates a scene and returns its id and name', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/scene',
            host: ['{{baseUrl}}'],
            path: ['scene'],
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
              data: {
                name: 'test-scene',
                width: 1000,
                height: 1000,
                grid: { size: 100 }
              }
            }, null, 2)
          }
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/scene - Create scene'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.data).toBeTruthy();
        expect(captured.response.data.data.name).toBe('test-scene');
        expect(captured.response.data.data._id).toBeTruthy();

        const sceneId = captured.response.data.data._id;
        setGlobalVariable(version, 'testSceneId', sceneId);

        // Not registered for entity cleanup. scene-cleanup.test.ts puts the
        // original scene back first, then deletes this one. Foundry cannot
        // delete the active scene.
      }, 30000);

      test('creates an expendable scene for the delete test', async () => {
        setVariable('clientId', getClientId());

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/scene',
            host: ['{{baseUrl}}'],
            path: ['scene'],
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
              data: {
                name: 'test-scene-expendable',
                width: 500,
                height: 500
              }
            }, null, 2)
          }
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/scene - Create expendable scene'
        );

        expect(captured.response.status).toBe(200);
        expect(captured.response.data.data).toBeTruthy();
        expect(captured.response.data.data.name).toBe('test-scene-expendable');

        const sceneId = captured.response.data.data._id;
        setGlobalVariable(version, 'expendableSceneId', sceneId);
      }, 30000);

      test('lists all scenes, including the new test scene', async () => {
        setVariable('clientId', getClientId());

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
                key: 'all',
                value: 'true',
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
          '/scene - Get all scenes'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.data).toBeInstanceOf(Array);
        expect(captured.response.data.data.length).toBeGreaterThan(0);

        const testScene = captured.response.data.data.find((s: any) => s.name === 'test-scene');
        expect(testScene).toBeTruthy();
      });

      test('finds a scene by name', async () => {
        setVariable('clientId', getClientId());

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
                key: 'name',
                value: 'test-scene',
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
          '/scene - Get scene by name'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.data).toBeTruthy();
        expect(captured.response.data.data.name).toBe('test-scene');
      });

      test('finds a scene by id', async () => {
        setVariable('clientId', getClientId());

        const sceneId = getGlobalVariable(version, 'testSceneId');
        expect(sceneId).toBeTruthy();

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
          '/scene - Get scene by ID'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.data).toBeTruthy();
        expect(captured.response.data.data._id).toBe(sceneId);
        expect(captured.response.data.data.name).toBe('test-scene');
      });

      test('renames a scene', async () => {
        setVariable('clientId', getClientId());

        const sceneId = getGlobalVariable(version, 'testSceneId');
        expect(sceneId).toBeTruthy();

        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/scene',
            host: ['{{baseUrl}}'],
            path: ['scene'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
              }
            ]
          },
          method: 'PUT',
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
              sceneId: sceneId,
              data: {
                name: 'test-scene-updated'
              }
            }, null, 2)
          }
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/scene - Update scene'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.data).toBeTruthy();
        expect(captured.response.data.data.name).toBe('test-scene-updated');
      }, 30000);
    });

    describe(`/switch-scene (v${version})`, () => {
      test('activates the test scene', async () => {
        setVariable('clientId', getClientId());

        const sceneId = getGlobalVariable(version, 'testSceneId');
        expect(sceneId).toBeTruthy();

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
              sceneId: sceneId
            }, null, 2)
          }
        };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/switch-scene - Activate scene'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.success).toBe(true);
        expect(captured.response.data.data).toBeTruthy();

        // Foundry loads the new scene asynchronously. Wait before the next request.
        await new Promise(resolve => setTimeout(resolve, 5000));
      }, 30000);

      test('GET /scene reports the switched scene as active', async () => {
        setVariable('clientId', getClientId());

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
                key: 'active',
                value: 'true',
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
          '/scene - Get active scene'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.data).toBeTruthy();

        const sceneId = getGlobalVariable(version, 'testSceneId');
        expect(captured.response.data.data._id).toBe(sceneId);
      });
    });

    describe(`/scene DELETE (v${version})`, () => {
      test('deletes the expendable scene by id', async () => {
        setVariable('clientId', getClientId());

        const sceneId = getGlobalVariable(version, 'expendableSceneId');
        expect(sceneId).toBeTruthy();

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

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/scene - Delete scene'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toBeTruthy();
        expect(captured.response.data.success).toBe(true);
      }, 30000);
    });

  });

});
