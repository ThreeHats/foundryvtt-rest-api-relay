/**
 * @description File System Endpoint Tests
 * @endpoints POST /upload, GET /file-system, GET /download
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import axios from 'axios';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { setGlobalVariable, getGlobalVariable } from '../../helpers/globalVariables'
import * as path from 'path';

const capturedExamples: any[] = [];

// A 1x1 transparent PNG.
const pngBytes = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==',
  'base64'
);

// 20 MB of pseudo-random bytes: more than one upload chunk of 6 MiB.
function largeTestFile(): Buffer {
  const file = Buffer.alloc(20 << 20);
  let seed = 12345;
  for (let i = 0; i < file.length; i++) {
    seed = (seed * 1103515245 + 12345) >>> 0;
    file[i] = seed >>> 24;
  }
  return file;
}

describe('FileSystem', () => {
  afterAll(() => {
    const outputPath = path.join(__dirname, '../../../docs/examples/fileSystem-examples.json');
    saveExamples(capturedExamples, outputPath);
    console.log(`\nSaved ${capturedExamples.length} examples to ${outputPath}`);
  });

  forEachVersion((version, getClientId) => {
    describe(`/upload (v${version})`, () => {
      test('uploads a base64 text file and returns its stored path', async () => {
        setVariable('clientId', getClientId());

        const testContent = 'Hello from REST API test!';
        const base64Content = Buffer.from(testContent).toString('base64');
        const fileData = `data:text/plain;base64,${base64Content}`;
        setGlobalVariable(version, 'testFileData', fileData);
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/upload',
            host: ['{{baseUrl}}'],
            path: ['upload'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
                description: 'The ID of the Foundry client to connect to'
              },
              {
                key: 'path',
                value: 'rest-api-tests'
              },
              {
                key: 'source',
                value: 'data'
              },
              {
                key: 'filename',
                value: 'test-file.txt'
              },
              {
                key: 'mimeType',
                value: 'text/plain'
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
              fileData: fileData,
              mimeType: 'text/plain',
              overwrite: true
            }, null, 2)
        }
      };

        const captured = await captureExample(
          requestConfig,
          testVariables,
          '/upload'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('success', true);
        expect(captured.response.data).toHaveProperty('path', 'rest-api-tests/test-file.txt');
      });

      test('uploads a binary PNG, and GET /download gives the same bytes', async () => {
        const headers = { 'x-api-key': testVariables.apiKey };
        const upload = await axios.post(`${testVariables.baseUrl}/upload`, pngBytes, {
          params: {
            clientId: getClientId(),
            path: 'rest-api-tests',
            source: 'data',
            filename: 'test-image.png',
            overwrite: 'true',
          },
          headers: { ...headers, 'Content-Type': 'image/png' },
          validateStatus: () => true,
        });
        expect(upload.status).toBe(200);
        expect(upload.data).toHaveProperty('success', true);
        expect(upload.data).toHaveProperty('path', 'rest-api-tests/test-image.png');

        const download = await axios.get(`${testVariables.baseUrl}/download`, {
          params: {
            clientId: getClientId(),
            path: 'rest-api-tests/test-image.png',
            source: 'data',
            format: 'base64',
          },
          headers,
          validateStatus: () => true,
        });
        expect(download.status).toBe(200);
        expect(download.data.mimeType).toContain('image/png');
        const receivedBase64 = download.data.fileData.split(',')[1];
        expect(Buffer.from(receivedBase64, 'base64').equals(pngBytes)).toBe(true);
      });

      test('GET /clients gives the full upload limit for a module with chunked uploads', async () => {
        const headers = { 'x-api-key': testVariables.apiKey };
        const status = await axios.get(`${testVariables.baseUrl}/api/status`, { validateStatus: () => true });
        expect(status.status).toBe(200);
        const clients = await axios.get(`${testVariables.baseUrl}/clients`, { headers, validateStatus: () => true });
        expect(clients.status).toBe(200);
        const entry = clients.data.clients.find((c: any) => c.clientId === getClientId());
        expect(entry).toBeDefined();
        expect(entry.maxUploadSizeMB).toBe(status.data.maxUploadSizeMB);
      });

      test('uploads a 20 MB binary file, and GET /download gives the same bytes', async () => {
        const headers = { 'x-api-key': testVariables.apiKey };
        const bigFile = largeTestFile();
        // Foundry gives 200 when it refuses a file extension. Thus the file name
        // must use an extension from UPLOADABLE_FILE_EXTENSIONS.
        const upload = await axios.post(`${testVariables.baseUrl}/upload`, bigFile, {
          params: {
            clientId: getClientId(),
            path: 'rest-api-tests',
            source: 'data',
            filename: 'test-large.webm',
            overwrite: 'true',
          },
          headers: { ...headers, 'Content-Type': 'video/webm' },
          maxBodyLength: Infinity,
          maxContentLength: Infinity,
          validateStatus: () => true,
        });
        expect(upload.status).toBe(200);
        expect(upload.data).toHaveProperty('success', true);

        const download = await axios.get(`${testVariables.baseUrl}/download`, {
          params: {
            clientId: getClientId(),
            path: 'rest-api-tests/test-large.webm',
            source: 'data',
            format: 'base64',
          },
          headers,
          maxContentLength: Infinity,
          validateStatus: () => true,
        });
        expect(download.data.error).toBeUndefined();
        expect(download.status).toBe(200);
        const receivedBase64 = download.data.fileData.split(',')[1];
        expect(Buffer.from(receivedBase64, 'base64').equals(bigFile)).toBe(true);
      });

      test('uploads a 20 MB file as JSON, and GET /download gives the same bytes', async () => {
        const headers = { 'x-api-key': testVariables.apiKey };
        const bigFile = largeTestFile();
        const upload = await axios.post(`${testVariables.baseUrl}/upload`, {
          path: 'rest-api-tests',
          source: 'data',
          filename: 'test-large-json.webm',
          overwrite: true,
          fileData: `data:video/webm;base64,${bigFile.toString('base64')}`,
        }, {
          params: { clientId: getClientId() },
          headers,
          maxBodyLength: Infinity,
          maxContentLength: Infinity,
          validateStatus: () => true,
        });
        expect(upload.status).toBe(200);
        expect(upload.data).toHaveProperty('success', true);

        const download = await axios.get(`${testVariables.baseUrl}/download`, {
          params: {
            clientId: getClientId(),
            path: 'rest-api-tests/test-large-json.webm',
            source: 'data',
            format: 'base64',
          },
          headers,
          maxContentLength: Infinity,
          validateStatus: () => true,
        });
        expect(download.data.error).toBeUndefined();
        expect(download.status).toBe(200);
        const receivedBase64 = download.data.fileData.split(',')[1];
        expect(Buffer.from(receivedBase64, 'base64').equals(bigFile)).toBe(true);
      });
    });

    describe(`/file-system (v${version})`, () => {
      test('lists the data source and includes the uploaded directory', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/file-system',
            host: ['{{baseUrl}}'],
            path: ['file-system'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
                description: 'The ID of the Foundry client to connect to'
              },
              {
                key: 'source',
                value: 'data',
                description: 'The source directory to use (data, systems, modules, etc.)'
              },
              {
                key: 'recursive',
                value: 'false',
                description: 'Whether to recursively list all subdirectories'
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
          '/file-system'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('success', true);
        expect(captured.response.data).toHaveProperty('path');
        expect(captured.response.data).toHaveProperty('source', 'data');
        expect(captured.response.data).toHaveProperty('results');
        expect(captured.response.data.results).toBeInstanceOf(Array);
        expect(captured.response.data.results.length).toBeGreaterThan(0);
        expect(captured.response.data.results[0]).toHaveProperty('name');
        expect(captured.response.data.results[0]).toHaveProperty('path');
        expect(captured.response.data.results[0]).toHaveProperty('type');
        expect(captured.response.data.results).toContainEqual(
          expect.objectContaining({
            name: 'rest-api-tests',
            path: 'rest-api-tests',
            type: 'directory'
          })
        );
      });
    });

    describe(`/download (v${version})`, () => {
      test('returns the uploaded file as base64 with its mime type', async () => {
        setVariable('clientId', getClientId());
        
        const requestConfig: ApiRequestConfig = {
          url: {
            raw: '{{baseUrl}}/download',
            host: ['{{baseUrl}}'],
            path: ['download'],
            query: [
              {
                key: 'clientId',
                value: '{{clientId}}',
                description: 'The ID of the Foundry client to connect to'
              },
              {
                key: 'path',
                value: 'rest-api-tests/test-file.txt',
                description: 'The full path to the file to download'
              },
              {
                key: 'source',
                value: 'data',
                description: 'The source directory to use (data, systems, modules, etc.)'
              },
              {
                key: 'format',
                value: 'base64',
                description: 'The format to return the file in (binary, base64)'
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
          '/download'
        );
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        expect(captured.response.data).toHaveProperty('success', true);
        expect(captured.response.data).toHaveProperty('path', 'rest-api-tests/test-file.txt');
        expect(captured.response.data).toHaveProperty('mimeType');
        expect(captured.response.data.mimeType).toContain('text/plain');
        expect(captured.response.data).toHaveProperty('fileData');
        // Compare only the base64 payload, not the data URL prefix.
        const expectedBase64 = getGlobalVariable(version, 'testFileData').split(',')[1];
        const receivedBase64 = captured.response.data.fileData.split(',')[1];
        expect(receivedBase64).toBe(expectedBase64);
      });
    });

  });

});
