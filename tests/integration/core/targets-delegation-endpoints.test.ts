/**
 * @description Token targeting for another user, across two clients
 * @endpoints PUT /targets, GET /targets, DELETE /targets
 *
 * Foundry broadcasts a target change only when the client of that user makes
 * it. A GM-side `setTarget(..., { user })` for somebody else writes the local
 * GM mirror and nothing more. `PUT /targets` with a `userId` therefore sends a
 * `set-user-targets` message instead. The addressed client applies the change
 * as itself, and the Foundry broadcast then updates every mirror.
 *
 * targets-endpoints.test.ts covers the targets of the connected client. It
 * cannot see the delegated path at all: one client shows the GM mirror, which
 * is what looked right while the player saw nothing. So this suite joins the
 * world as a second user in a real browser and checks where the target lands.
 * Without a browser or a route to the Foundry server it records a skip: see
 * `tests/helpers/foundryBrowser.ts`.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { forEachVersion } from '../../helpers/multiVersion';
import { getGlobalVariable } from '../../helpers/globalVariables';
import { requirePrecondition } from '../../helpers/skips';
import { execJs, js, setTokenOwner } from '../../helpers/executeJs';
import { readViewedScene } from '../../helpers/fogPixels';
import { closePlayerClient, openPlayerClient, SecondPlayer, secondClientReady, until } from '../../helpers/foundryBrowser';

const SUITE = 'Target delegation across clients';

function targetsRequest(
  method: 'GET' | 'PUT' | 'DELETE',
  clientId: string,
  query: Record<string, string>,
  body?: Record<string, unknown>
): ApiRequestConfig {
  return {
    url: {
      raw: '{{baseUrl}}/targets',
      host: ['{{baseUrl}}'],
      path: ['targets'],
      query: [
        { key: 'clientId', value: clientId },
        ...Object.entries(query).map(([key, value]) => ({ key, value })),
      ],
    },
    method,
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' },
    ],
    ...(body ? { body: { mode: 'raw' as const, raw: JSON.stringify(body) } } : {}),
  };
}

async function callTargets(
  method: 'GET' | 'PUT' | 'DELETE',
  clientId: string,
  query: Record<string, string>,
  body?: Record<string, unknown>
) {
  return makeRequest(replaceVariables(targetsRequest(method, clientId, query, body), testVariables));
}

describe(SUITE, () => {
  forEachVersion((version, getClientId) => {
    let clientId: string;
    let tokenUuid: string;
    let player: SecondPlayer | null = null;

    /** Token uuids the user of the second client currently targets. */
    async function playerTargets(): Promise<string[]> {
      return player!.client.evaluate<string[]>(`
        return Array.from(game.user.targets).map(t => t.document?.uuid ?? null).filter(Boolean);
      `);
    }

    /**
     * Target uuids the connected client holds, for itself and for the player.
     *
     * With `awaitUuid`, the script waits in the world for that uuid to appear
     * in the player's targets. The wait belongs there and not in a poll around
     * this call: every execute-js posts a notification to the chat log, so a
     * poll leaves a different number of messages behind on a fast run than on a
     * slow one, and the captured GET /chat example then changes between runs
     * for no reason. One call per read keeps the count fixed. (Same rule as the
     * seeded dice in tests/helpers/seedDice.ts: keep the call count
     * unconditional.)
     */
    async function mirrors(awaitUuid?: string): Promise<{ own: string[]; player: string[] }> {
      return execJs(clientId, `
        const other = game.users.get(${js(player!.user.id)});
        const uuids = set => Array.from(set ?? []).map(t => t.document?.uuid ?? null).filter(Boolean);
        const read = () => ({ own: uuids(game.user.targets), player: uuids(other?.targets) });
        const wanted = ${js(awaitUuid ?? null)};
        const deadline = Date.now() + 20000;
        let state = read();
        while (wanted && !state.player.includes(wanted) && Date.now() < deadline) {
          await new Promise(resolve => setTimeout(resolve, 250));
          state = read();
        }
        return state;
      `);
    }

    beforeAll(async () => {
      clientId = getClientId();
      tokenUuid = getGlobalVariable(version, 'selectedTokenUuid');
      const scene = await readViewedScene(clientId);
      player = await openPlayerClient(clientId, version, 'rest-api-target-player', scene.id);
      // The player must see the token: a request for a player targets only a visible token.
      if (player && tokenUuid) await setTokenOwner(clientId, tokenUuid, player.user.id, true);
    }, 300000);

    afterAll(async () => {
      if (clientId) {
        // Targets are world state held per client. Clear both sides.
        if (player) await callTargets('DELETE', clientId, { userId: player.user.id });
        await callTargets('DELETE', clientId, {});
        if (player && tokenUuid) await setTokenOwner(clientId, tokenUuid, player.user.id, false).catch(() => undefined);
      }
      await closePlayerClient(clientId, player);
    }, 120000);

    test('PUT /targets for another user lands on that user client', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'PUT /targets for another user lands on that user client')) return;
      requirePrecondition(tokenUuid, 'a selected token uuid from utility-endpoints');

      const response = await callTargets('PUT', clientId, { userId: player!.user.id }, { uuids: [tokenUuid] });
      expect(response.status).toBe(200);
      expect(response.data.delegated).toBe(true);
      expect(response.data.userId).toBe(player!.user.id);
      expect(response.data.targeted).toEqual([tokenUuid]);
      expect(response.data.failed).toEqual([]);

      // The addressed client applies the change as itself. This is the whole
      // point: a GM-side setTarget for another user never reaches them.
      const applied = await until(playerTargets, list => list.includes(tokenUuid), 20000);
      expect(applied).toContain(tokenUuid);
    }, 120000);

    test('the connected client mirrors the player target and keeps none of its own', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'the connected client mirrors the player target and keeps none of its own')) return;

      // The client of that player broadcast the change, so every mirror of
      // that user updates. That broadcast is what makes GET /targets a local
      // read on the connected client.
      const seen = await mirrors(tokenUuid);
      expect(seen.player).toContain(tokenUuid);
      // The delegating GM must not target the token as itself. Doing that was
      // the bug: it looked correct from one client and did nothing for the player.
      expect(seen.own).not.toContain(tokenUuid);

      const list = await callTargets('GET', clientId, { userId: player!.user.id });
      expect(list.status).toBe(200);
      expect(list.data.userId).toBe(player!.user.id);
      expect(list.data.targets.map((t: any) => t.tokenUuid)).toContain(tokenUuid);

      const ownList = await callTargets('GET', clientId, {});
      expect(ownList.status).toBe(200);
      expect(ownList.data.targets.map((t: any) => t.tokenUuid)).not.toContain(tokenUuid);
    }, 120000);

    test('DELETE /targets for another user releases the target on that client', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'DELETE /targets for another user releases the target on that client')) return;

      const response = await callTargets('DELETE', clientId, { userId: player!.user.id });
      expect(response.status).toBe(200);
      expect(response.data.delegated).toBe(true);
      expect(response.data.cleared).toBeGreaterThan(0);

      const cleared = await until(playerTargets, list => list.length === 0, 20000);
      expect(cleared).toEqual([]);
    }, 120000);

    test('a disconnected target user is refused with a structured error', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'a disconnected target user is refused with a structured error')) return;

      const disconnected = player!.user;
      await player!.client.close();
      // Foundry marks the user inactive once the socket closes. One execute-js
      // that waits, not a poll around several, see mirrors() above.
      const gone = await execJs<boolean>(clientId, `
        const other = game.users.get(${js(disconnected.id)});
        const deadline = Date.now() + 30000;
        while (other?.active === true && Date.now() < deadline) {
          await new Promise(resolve => setTimeout(resolve, 250));
        }
        return other?.active === true;
      `);
      expect(gone).toBe(false);

      const response = await callTargets('PUT', clientId, { userId: disconnected.id }, { uuids: [tokenUuid] });
      expect(response.status).toBeGreaterThanOrEqual(400);
      // Silence was the alternative. The message names the cause, so a caller
      // can tell an absent player from a change that landed.
      expect(JSON.stringify(response.data)).toMatch(/not connected/i);

      const stillEmpty = await callTargets('GET', clientId, {});
      expect(stillEmpty.data.targets.map((t: any) => t.tokenUuid)).not.toContain(tokenUuid);
    }, 120000);
  });
});
