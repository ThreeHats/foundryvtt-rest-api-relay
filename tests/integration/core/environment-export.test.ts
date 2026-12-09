/**
 * @description Environment export endpoint tests
 * @endpoints GET /environment-export
 *
 * One call returning Foundry/system/module versions with manifests and
 * compatibility ranges, the world's versions, all world and client settings,
 * and the users with roles. Asserts versions are pinnable and nothing leaks.
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { captureExample, saveExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

const capturedExamples: any[] = [];

/**
 * A version a consumer can pin: "13.351", "5.3.3", or the "v1.1.4" form some
 * modules publish. Not "^13", not "latest", not an unreleased "#{VERSION}#".
 */
const PINNABLE_VERSION = /^v?\d+(\.\d+)*$/;

describe('Environment Export', () => {
  afterAll(() => {
    if (capturedExamples.length > 0) {
      const outputPath = path.join(__dirname, '../../../docs/examples/environment-export-examples.json');
      saveExamples(capturedExamples, outputPath);
    }
  });

  forEachVersion((version, getClientId) => {
    describe(`GET /environment-export (v${version})`, () => {
      const requestConfig: ApiRequestConfig = {
        url: {
          raw: '{{baseUrl}}/environment-export',
          host: ['{{baseUrl}}'],
          path: ['environment-export'],
          query: [{ key: 'clientId', value: '{{clientId}}' }]
        },
        method: 'GET',
        header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }]
      };

      test('returns pinnable versions, manifests and compatibility', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(requestConfig, testVariables, '/environment-export');
        capturedExamples.push(captured);

        expect(captured.response.status).toBe(200);
        const data = captured.response.data.data;

        // Foundry: the generation has to agree with the version it came from,
        // and with the version this session actually connected to.
        expect(data.foundry.version).toMatch(PINNABLE_VERSION);
        expect(data.foundry.generation).toBe(Number(version));
        expect(String(data.foundry.version)).toMatch(new RegExp('^' + version + '\\.'));

        // System: a consumer reinstalls from the manifest, so it has to be a
        // URL rather than merely present.
        expect(data.system.id).toBeTruthy();
        expect(data.system.version).toMatch(PINNABLE_VERSION);
        if (data.system.manifest) {
          expect(data.system.manifest).toMatch(/^https?:\/\//);
        }
        expect(data.system.compatibility).toHaveProperty('minimum');
        expect(data.system.compatibility).toHaveProperty('verified');
        expect(data.system.compatibility).toHaveProperty('maximum');

        // World: the export is of the world this version connected to.
        const expectedWorldId = getGlobalVariable(version, 'worldId');
        if (expectedWorldId) {
          expect(data.world.id).toBe(expectedWorldId);
        }
        expect(data.world.coreVersion).toMatch(PINNABLE_VERSION);
        expect(data.world.systemVersion).toMatch(PINNABLE_VERSION);

        // Modules: every active one needs an exact version to pin.
        expect(Array.isArray(data.modules)).toBe(true);
        const active = data.modules.filter((m: any) => m.active);
        expect(active.length).toBeGreaterThan(0);
        const warned = data.warnings.join('\n');
        for (const mod of active) {
          expect(mod.id).toBeTruthy();
          expect(mod.title).toBeTruthy();
          expect(mod.compatibility).toHaveProperty('verified');

          // Either the version is pinnable, or the export says why it is not.
          // The test worlds mount modules from source, which still carry their
          // template tokens, so silently passing "#{VERSION}#" through as a
          // version is the failure this guards against.
          if (!PINNABLE_VERSION.test(String(mod.version))) {
            expect(warned).toContain(`Module ${mod.id} reports version`);
          }
          // Same for the install source.
          if (!mod.manifest) {
            expect(warned).toContain(`Module ${mod.id} has no resolvable manifest`);
          } else {
            expect(mod.manifest).toMatch(/^https?:\/\//);
          }
        }

        // This module is installed in every test world, so it is a fixed point
        // to check the per-module shape against.
        const self = data.modules.find((m: any) => m.id === 'foundry-rest-api');
        expect(self).toBeDefined();
        expect(self.active).toBe(true);

        // Users: role is what lite re-provisions against.
        expect(Array.isArray(data.users)).toBe(true);
        const gm = data.users.find((u: any) => u.isGM);
        expect(gm).toBeDefined();
        expect(typeof gm.role).toBe('number');
      }, 30000);

      test('dumps settings without carrying credentials', async () => {
        setVariable('clientId', getClientId());

        const captured = await captureExample(requestConfig, testVariables, '/environment-export - settings');
        const data = captured.response.data.data;

        // core.moduleConfiguration says which modules were enabled and belongs
        // to a namespace no module registers. Array form: toHaveProperty reads
        // a dotted string as a path, and the key itself contains dots.
        expect(data.settings.world).toHaveProperty(['core.moduleConfiguration']);
        const moduleConfig = data.settings.world['core.moduleConfiguration'];
        expect(typeof moduleConfig).toBe('object');
        expect(moduleConfig).toHaveProperty('foundry-rest-api');

        // Every key is "namespace.key".
        for (const key of Object.keys(data.settings.world)) {
          expect(key).toMatch(/^[^.]+\..+/);
        }

        // This module's own connection token is the credential most obviously
        // reachable from here, and it must not come back in the clear.
        const dumped = JSON.stringify(data.settings);
        const relayKey = testVariables.apiKey;
        expect(relayKey.length).toBeGreaterThan(8); // the suite always has one
        expect(dumped).not.toContain(relayKey);
        // A name that ends in a credential word is redacted. A name such as
        // tokenRelayUrl or tokenAutoRotate holds no credential and stays.
        for (const [key, value] of Object.entries(data.settings.client)) {
          if (/(token|secret|password|apikey)$/i.test(key) && typeof value !== 'boolean') {
            expect(value).toBe('[redacted]');
          }
        }
        const ownToken = data.settings.client['foundry-rest-api.connectionToken'];
        if (ownToken !== undefined) expect(ownToken).toBe('[redacted]');
      }, 30000);
    });
  });
});
