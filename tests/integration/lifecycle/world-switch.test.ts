/**
 * @description One browser, two worlds: each world keeps its own pairing
 * @endpoints POST /auth/connection-tokens, POST /auth/pair, GET /world-info
 *
 * A Foundry server runs one world at a time, and every world on it has the same
 * origin. Thus the worlds share the localStorage of a browser, where the module
 * keeps its connection token. The relay accepts a token only for the world that
 * it was paired with. A module that keeps one token for each browser must then
 * pair again after each change of world.
 *
 * This suite makes two worlds, pairs both in one browser with the Connection
 * dialog, and goes back to each one. It looks only at what a GM and the relay
 * see, never at the settings that hold the token.
 *
 * It stops the world of the Foundry server. Thus it runs after the suites that
 * need that world, and only when the harness gives TEST_FOUNDRY_ADMIN_KEY.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import axios from 'axios';
import { testVariables } from '../../helpers/testVariables';
import { forEachVersion } from '../../helpers/multiVersion';
import { recordSkip, requirePrecondition } from '../../helpers/skips';
import { FoundryBrowserClient, configuredWorld, joinWorld, secondClientUrl, until } from '../../helpers/foundryBrowser';
import { FoundryAdmin } from '../../helpers/foundryWorlds';

const MODULE_ID = 'foundry-rest-api';
const GM = 'Gamemaster';
const ADMIN_KEY = process.env.TEST_FOUNDRY_ADMIN_KEY ?? '';
const CONNECT_MS = 30000;

const relayUrl = testVariables.baseUrl.replace(/\/+$/, '');
const bearer = () => ({ headers: { Authorization: `Bearer ${testVariables.sessionToken}` } });

/** The ids of the connection tokens that the account holds for these worlds. */
async function tokenIds(clientIds: string[]): Promise<number[]> {
  const response = await axios.get(`${relayUrl}/auth/connection-tokens?limit=200`, bearer());
  return response.data.tokens
    .filter((t: any) => clientIds.includes(t.clientId))
    .map((t: any) => t.id)
    .sort((a: number, b: number) => a - b);
}

describe('World switch in one browser', () => {
  forEachVersion(version => {
    describe(`v${version}`, () => {
      const suite = `World switch in one browser (v${version})`;
      const worldA = `rest-api-switch-a-${Date.now()}`;
      const worldB = `rest-api-switch-b-${Date.now()}`;
      let skipReason = '';
      let foundryUrl = '';
      let originalWorld = '';
      let admin: FoundryAdmin | null = null;
      let browser: FoundryBrowserClient | null = null;
      let clientA = '';
      let clientB = '';
      let pairedTokens: number[] = [];

      function ready(testName: string): boolean {
        if (skipReason) recordSkip(suite, testName, skipReason);
        return !skipReason;
      }

      /** Start a world and join it as the GM, in the one browser of the suite. */
      async function openWorld(world: string): Promise<void> {
        await admin!.launch(world);
        await browser!.navigate(`${foundryUrl}/join`);
        await joinWorld(browser!, GM);
        const opened = await browser!.evaluate<string>('return game.world.id;');
        expect(opened).toBe(world);
      }

      async function reload(): Promise<void> {
        await browser!.navigate(`${foundryUrl}/game`);
        await browser!.waitFor('return typeof game !== "undefined" && game.ready === true;', 120000, 'the world to load');
      }

      /** Turn the module on, then pair with a code in the Connection dialog. Returns the clientId. The page must reload after this. */
      async function setUpAndPair(): Promise<string> {
        await browser!.evaluate(`
          const modules = game.settings.get("core", "moduleConfiguration");
          await game.settings.set("core", "moduleConfiguration", { ...modules, "${MODULE_ID}": true });
        `);
        await reload();
        await browser!.evaluate(`
          await game.settings.set("${MODULE_ID}", "wsRelayUrl", ${JSON.stringify(relayUrl.replace(/^http/, 'ws'))});
        `);

        const code = await axios.post(`${relayUrl}/auth/connection-tokens`, {}, bearer());
        await browser!.evaluate(`game.modules.get("${MODULE_ID}").api.openConnectionDialog();`);
        const press = (selector: string) => browser!.waitFor(
          `const button = document.querySelector(${JSON.stringify(selector)}); button?.click(); return !!button;`,
          15000, selector
        );
        await press('.rest-api-connection-dialog button[data-action="pair"]');
        await browser!.waitFor(`
          const input = document.querySelector("#rest-api-pairing-code-input");
          if (!input) return false;
          input.value = ${JSON.stringify(code.data.code)};
          return true;
        `, 15000, 'the Enter Pairing Code dialog');
        await press('button[data-action="connect"]');
        await browser!.waitFor(
          `return !!game.settings.get("${MODULE_ID}", "pairedRelayUrl");`, 30000, 'the pairing to complete');

        return browser!.evaluate<string>(`return game.settings.get("${MODULE_ID}", "clientId");`);
      }

      /**
       * The page reports the connection, and an API call for `clientId` gets its
       * answer from `world`. The relay lists a closed page as online for a time,
       * thus `isOnline` of GET /clients is no proof.
       */
      async function expectConnected(clientId: string, world: string): Promise<void> {
        const isConnected = () => browser!.evaluate<boolean>(
          `return game.modules.get("${MODULE_ID}").api.isRelayConnected();`);
        expect(await until(isConnected, value => value, CONNECT_MS)).toBe(true);

        const info = await axios.get(`${relayUrl}/world-info`, {
          params: { clientId },
          headers: { 'x-api-key': testVariables.apiKey },
          validateStatus: () => true,
        });
        expect(info.status).toBe(200);
        expect(info.data.data?.world?.id ?? info.data.world?.id).toBe(world);
      }

      beforeAll(async () => {
        if (!ADMIN_KEY) {
          skipReason = 'TEST_FOUNDRY_ADMIN_KEY is not set, so the suite must not stop the world of this server';
          return;
        }
        const url = await secondClientUrl(version);
        if (!url) {
          skipReason = 'no second Foundry client — set FOUNDRY_PUBLIC_URL or FOUNDRY_HOST_PORT, and install Chrome';
          return;
        }
        requirePrecondition(testVariables.sessionToken, 'a dashboard session for the pairing codes');
        foundryUrl = url;
        admin = new FoundryAdmin(url, ADMIN_KEY);
        const before = await admin.requireStatus();
        // The suite stops this world, thus the server must be the one that the configuration names.
        const expected = configuredWorld(version);
        requirePrecondition(before.version.split('.')[0] === version && before.world === expected,
          `Foundry v${version} with the world "${expected}" at ${url} (found v${before.version}, world "${before.world}")`);
        requirePrecondition(before.world, 'an active world before the suite');
        requirePrecondition(before.system, 'the game system of that world');
        originalWorld = before.world;

        await admin.shutdown();
        await admin.create(worldA, before.system);
        await admin.create(worldB, before.system);
        browser = await FoundryBrowserClient.launch('about:blank');
      }, 300000);

      afterAll(async () => {
        await browser?.close();
        // Foundry comes first: a relay error must not leave the server without its world.
        if (admin && originalWorld) {
          await admin.shutdown();
          for (const world of [worldA, worldB]) {
            await admin.remove(world).catch(error => console.warn(`Could not delete ${world}: ${error.message}`));
          }
          await admin.launch(originalWorld);
        }
        if (testVariables.sessionToken && clientA) {
          const known = await axios.get(`${relayUrl}/auth/known-clients`, bearer());
          for (const row of known.data.clients) {
            if (row.clientId !== clientA && row.clientId !== clientB) continue;
            await axios.delete(`${relayUrl}/auth/known-clients/${row.id}`, bearer());
          }
        }
      }, 300000);

      test('each world pairs and connects', async () => {
        if (!ready('each world pairs and connects')) return;

        await openWorld(worldA);
        clientA = await setUpAndPair();
        await reload();
        await expectConnected(clientA, worldA);

        await openWorld(worldB);
        clientB = await setUpAndPair();
        await reload();
        expect(clientB).not.toBe(clientA);
        await expectConnected(clientB, worldB);

        pairedTokens = await tokenIds([clientA, clientB]);
        expect(pairedTokens).toHaveLength(2);
      }, 600000);

      test('the first world connects again with no new pairing', async () => {
        if (!ready('the first world connects again with no new pairing')) return;
        requirePrecondition(clientB, 'two paired worlds from the test before');

        await openWorld(worldA);
        await expectConnected(clientA, worldA);
        expect(await tokenIds([clientA, clientB])).toEqual(pairedTokens);
      }, 300000);

      test('the second world still connects after that', async () => {
        if (!ready('the second world still connects after that')) return;
        requirePrecondition(clientB, 'two paired worlds from the first test');

        await openWorld(worldB);
        await expectConnected(clientB, worldB);
        expect(await tokenIds([clientA, clientB])).toEqual(pairedTokens);
      }, 300000);

      test('a world with the client id of the other world does not use its pairing', async () => {
        if (!ready('a world with the client id of the other world does not use its pairing')) return;
        requirePrecondition(clientB, 'two paired worlds from the first test');

        // An Assistant GM can write this setting, and a copy of a world starts with it.
        const setClientId = (id: string) => browser!.evaluate(
          `await game.settings.set("${MODULE_ID}", "clientId", ${JSON.stringify(id)});`);
        const dialogText = async () => {
          await browser!.evaluate(`game.modules.get("${MODULE_ID}").api.openConnectionDialog();`);
          const text = 'document.querySelector(".rest-api-connection-dialog")?.textContent';
          await browser!.waitFor(`return !!${text};`, 15000, 'the Connection dialog');
          return browser!.evaluate<string>(`return ${text};`);
        };

        await openWorld(worldB);
        await setClientId(clientA);
        await reload();
        expect(await dialogText()).toContain('Not paired');
        expect(await browser!.evaluate<boolean>(
          `return game.modules.get("${MODULE_ID}").api.isRelayConnected();`)).toBe(false);

        // With its own id the world connects again, thus the pairing is still there.
        await setClientId(clientB);
        await reload();
        await expectConnected(clientB, worldB);
      }, 300000);
    });
  });
});
