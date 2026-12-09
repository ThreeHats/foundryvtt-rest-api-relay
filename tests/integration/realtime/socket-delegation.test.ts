/**
 * @description Socket delegation between the relay GM, a second GM and a player
 * @endpoints PUT /targets, GET /targets, DELETE /targets, GET /clients, POST /players/prompt, GET /players/prompt/{promptId}
 *
 * The module sends work between Foundry clients on the `module.<id>` socket
 * channel. Foundry stamps the sender user ID on each message as the second
 * listener argument, and the module trusts only that ID, never the payload.
 * One client cannot see any of this. This suite opens two more clients in
 * real browsers, a second full GM (role 4) and a player, and checks:
 *
 *   - A delegated `set-user-targets` reaches the player with the ID of the
 *     relay GM as the sender, and the HTTP result comes back through that GM.
 *   - The second GM does not take the relay slot. It can delegate a relay
 *     call to the GM that holds the slot, and the reply comes back to it.
 *   - The same socket messages, forged by the player, do nothing.
 *   - `respondedById` in `player-prompt-status` names the user who answered:
 *     the player, or a GM who answered for the player.
 *
 * Without a browser or a route to the Foundry server it records a skip: see
 * `tests/helpers/foundryBrowser.ts`.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { forEachVersion } from '../../helpers/multiVersion';
import { getGlobalVariable } from '../../helpers/globalVariables';
import { recordSkip, requirePrecondition } from '../../helpers/skips';
import { readViewedScene } from '../../helpers/fogPixels';
import { setTokenOwner } from '../../helpers/executeJs';
import { closePlayerClient, openPlayerClient, SecondPlayer, until } from '../../helpers/foundryBrowser';

const SUITE = 'Socket delegation across two GMs and a player';
const MODULE_ID = 'foundry-rest-api';
const CHANNEL = `module.${MODULE_ID}`;

/** How long a forged message gets to cause an effect before the check. */
const FORGERY_WINDOW_MS = 5000;

/** Relay errors for a remote request to the source world itself. Each one proves the relay answered. */
const RELAY_REMOTE_ERRORS =
  /source world itself|connection-token-authenticated|source token not found|source world not registered|not paired with this client ID/;

function request(
  method: 'GET' | 'POST' | 'PUT' | 'DELETE',
  path: string[],
  query: Record<string, string>,
  body?: Record<string, unknown>
): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/${path.join('/')}`,
      host: ['{{baseUrl}}'],
      path,
      query: Object.entries(query).map(([key, value]) => ({ key, value })),
    },
    method,
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' },
    ],
    ...(body ? { body: { mode: 'raw' as const, raw: JSON.stringify(body) } } : {}),
  };
}

async function call(
  method: 'GET' | 'POST' | 'PUT' | 'DELETE',
  path: string[],
  query: Record<string, string>,
  body?: Record<string, unknown>
) {
  return makeRequest(replaceVariables(request(method, path, query, body), testVariables));
}

/**
 * Page script: record every message on the module channel with the sender ID
 * that Foundry stamped. Installs one listener per page.
 */
const RECORD_CHANNEL = `
  if (!window.__restApiSocketLog) {
    window.__restApiSocketLog = [];
    game.socket.on(${JSON.stringify(CHANNEL)}, (data, senderId) => {
      window.__restApiSocketLog.push({ data, senderId: senderId ?? null });
    });
  }
  return true;
`;

/**
 * Page script: emit a `remoteRequest-delegate` and wait for a
 * `ws-delegate-result` with the same delegateId. Gives null when no result
 * comes back within `waitMs`.
 */
function delegateScript(delegateId: string, targetClientId: string, waitMs: number): string {
  return `
    const delegateId = ${JSON.stringify(delegateId)};
    return await new Promise(resolve => {
      const listener = (data, senderId) => {
        if (data?.type !== "ws-delegate-result" || data.delegateId !== delegateId) return;
        finish({ success: data.success, error: data.error ?? null, senderId: senderId ?? null });
      };
      const finish = value => {
        clearTimeout(timer);
        game.socket.off(${JSON.stringify(CHANNEL)}, listener);
        resolve(value);
      };
      const timer = setTimeout(() => finish(null), ${waitMs});
      game.socket.on(${JSON.stringify(CHANNEL)}, listener);
      game.socket.emit(${JSON.stringify(CHANNEL)}, {
        type: "remoteRequest-delegate",
        delegateId,
        targetClientId: ${JSON.stringify(targetClientId)},
        action: "get",
        payload: {},
        opts: { autoStartIfOffline: false, timeoutMs: 10000 }
      });
    });
  `;
}

describe(SUITE, () => {
  forEachVersion((version, getClientId) => {
    let clientId: string;
    let tokenUuid: string;
    let relayGmId = '';
    let connectedSince: unknown = null;
    let secondGm: SecondPlayer | null = null;
    let player: SecondPlayer | null = null;
    const messageIds: string[] = [];
    const promptIds: string[] = [];

    function clientsReady(testName: string): boolean {
      if (secondGm && player) return true;
      recordSkip(
        `${SUITE} (v${version})`,
        testName,
        'no second Foundry client — set FOUNDRY_PUBLIC_URL or FOUNDRY_HOST_PORT, and install Chrome'
      );
      return false;
    }

    /** Token UUIDs that the user of one browser targets. */
    async function targetsOf(client: SecondPlayer): Promise<string[]> {
      return client.client.evaluate<string[]>(`
        return Array.from(game.user.targets).map(t => t.document?.uuid ?? null).filter(Boolean);
      `);
    }

    /** The `connectedSince` of this world's relay connection, or null when it is not listed. */
    async function relayConnection(): Promise<unknown> {
      const listed = await call('GET', ['clients'], {});
      expect(listed.status).toBe(200);
      const own = (listed.data?.clients ?? []).find((c: any) => c.clientId === clientId);
      return own ? own.connectedSince : null;
    }

    /** The user that the relay connection runs as: GET /targets with no userId is that user. */
    async function relayUserId(): Promise<string> {
      const own = await call('GET', ['targets'], { clientId });
      expect(own.status).toBe(200);
      return own.data.userId;
    }

    async function createPrompt(question: string): Promise<{ promptId: string; messageId: string }> {
      const created = await call('POST', ['players', 'prompt'], { clientId }, {
        users: [player!.user.id],
        question,
        options: ['Yes', 'No'],
        visibility: 'gm-only',
        timeoutSeconds: 120,
      });
      expect(created.status).toBe(200);
      promptIds.push(created.data.id);
      messageIds.push(created.data.messageId);
      return { promptId: created.data.id, messageId: created.data.messageId };
    }

    async function answeredStatus(promptId: string) {
      return until(
        () => call('GET', ['players', 'prompt', promptId], { clientId }),
        r => r.status === 200 && r.data?.responded === 1,
        20000
      );
    }

    beforeAll(async () => {
      clientId = getClientId();
      tokenUuid = getGlobalVariable(version, 'selectedTokenUuid');
      relayGmId = await relayUserId();
      connectedSince = await relayConnection();
      const scene = await readViewedScene(clientId);
      secondGm = await openPlayerClient(clientId, version, 'rest-api-delegation-gm', scene.id, { role: 4 });
      if (secondGm) {
        player = await openPlayerClient(clientId, version, 'rest-api-delegation-player', scene.id);
      }
      if (player) await player.client.evaluate(RECORD_CHANNEL);
      // The player must see the token: a request for a player targets only a visible token.
      if (player && tokenUuid) await setTokenOwner(clientId, tokenUuid, player.user.id, true);
    }, 300000);

    afterAll(async () => {
      if (clientId && player) {
        await call('DELETE', ['targets'], { clientId, userId: player.user.id });
        if (tokenUuid) await setTokenOwner(clientId, tokenUuid, player.user.id, false).catch(() => undefined);
      }
      if (secondGm) {
        await secondGm.client.evaluate(`
          for (const t of Array.from(game.user.targets)) t.setTarget(false, { user: game.user, releaseOthers: false });
          return true;
        `).catch(() => undefined);
        // A GM sees every whisper, thus also every reply to the prompts.
        const replies = await secondGm.client.evaluate<string[]>(`
          const promptIds = ${JSON.stringify(promptIds)};
          return game.messages.contents
            .filter(m => promptIds.includes(m.flags?.[${JSON.stringify(MODULE_ID)}]?.playerPromptResponse?.promptId))
            .map(m => m.id);
        `).catch(() => [] as string[]);
        messageIds.push(...replies);
      }
      for (const id of messageIds) await call('DELETE', ['chat', id], { clientId });
      await closePlayerClient(clientId, player);
      await closePlayerClient(clientId, secondGm);
    }, 120000);

    test('the second GM does not take the relay slot', async () => {
      if (!clientsReady('the second GM does not take the relay slot')) return;

      expect(relayGmId).toBeTruthy();
      expect(relayGmId).not.toBe(secondGm!.user.id);
      expect(secondGm!.identity.userId).toBe(secondGm!.user.id);

      const relayState = await secondGm!.client.evaluate<{ hasApi: boolean; connected: boolean }>(`
        const api = game.modules.get(${JSON.stringify(MODULE_ID)})?.api;
        return { hasApi: typeof api?.isRelayConnected === "function", connected: api?.isRelayConnected?.() === true };
      `);
      expect(relayState).toEqual({ hasApi: true, connected: false });

      // The same connection still serves the world, as the same user.
      expect(await relayConnection()).toEqual(connectedSince);
      expect(await relayUserId()).toBe(relayGmId);
    }, 120000);

    test('a delegated target change reaches the player with the relay GM as sender', async () => {
      if (!clientsReady('a delegated target change reaches the player with the relay GM as sender')) return;
      requirePrecondition(tokenUuid, 'a selected token uuid from utility-endpoints');

      const response = await call('PUT', ['targets'], { clientId, userId: player!.user.id }, { uuids: [tokenUuid] });
      expect(response.status).toBe(200);
      expect(response.data.delegated).toBe(true);
      expect(response.data.userId).toBe(player!.user.id);
      expect(response.data.targeted).toEqual([tokenUuid]);

      const seen = await until(
        () => player!.client.evaluate<any[]>(`
          return window.__restApiSocketLog.filter(e => e.data?.type === "set-user-targets");
        `),
        list => list.length > 0,
        20000
      );
      expect(seen.length).toBeGreaterThan(0);
      expect(seen[0].data.userId).toBe(player!.user.id);
      expect(seen[0].senderId).toBe(relayGmId);

      const applied = await until(() => targetsOf(player!), list => list.includes(tokenUuid), 20000);
      expect(applied).toContain(tokenUuid);
    }, 120000);

    test('the second GM delegates a relay call and gets the reply from the relay GM', async () => {
      if (!clientsReady('the second GM delegates a relay call and gets the reply from the relay GM')) return;

      // A remote request to the source world itself: the relay refuses it, and
      // its refusal is the reply that has to come back.
      const result = await secondGm!.client.evaluate<any>(
        delegateScript(`delegation-gm-${Date.now()}`, clientId, 20000)
      );
      expect(result).not.toBeNull();
      expect(result.senderId).toBe(relayGmId);
      expect(result.success).toBe(false);
      expect(result.error).toMatch(RELAY_REMOTE_ERRORS);
    }, 120000);

    test('socket messages forged by the player are refused', async () => {
      if (!clientsReady('socket messages forged by the player are refused')) return;
      requirePrecondition(tokenUuid, 'a selected token uuid from utility-endpoints');

      // The same delegate request that the second GM sent. A full GM sender
      // gets a result. A player gets nothing.
      const delegated = await player!.client.evaluate<any>(
        delegateScript(`delegation-player-${Date.now()}`, clientId, FORGERY_WINDOW_MS)
      );
      expect(delegated).toBeNull();

      // A target change for the second GM. The payload claims the relay GM as
      // sender, but only the server-stamped ID counts.
      await player!.client.evaluate(`
        game.socket.emit(${JSON.stringify(CHANNEL)}, {
          type: "set-user-targets",
          userId: ${JSON.stringify(secondGm!.user.id)},
          uuids: [${JSON.stringify(tokenUuid)}],
          senderId: ${JSON.stringify(relayGmId)}
        });
        return true;
      `);
      await new Promise(resolve => setTimeout(resolve, FORGERY_WINDOW_MS));
      expect(await targetsOf(secondGm!)).not.toContain(tokenUuid);
    }, 120000);

    test('a gm-only prompt answered by the player gives the player as respondedById', async () => {
      if (!clientsReady('a gm-only prompt answered by the player gives the player as respondedById')) return;

      const { promptId } = await createPrompt('Do you open the door?');
      const clicked = await until(
        () => player!.client.evaluate<boolean>(`
          const card = document.querySelector('.rest-api-player-prompt[data-prompt-id="' + ${JSON.stringify(promptId)} + '"]');
          const button = card?.querySelector('.rest-api-player-prompt-button[data-answer="Yes"]')
            ?? card?.querySelector('.rest-api-player-prompt-button');
          if (!button || button.disabled) return false;
          button.click();
          return true;
        `),
        done => done,
        20000
      );
      expect(clicked).toBe(true);

      const status = await answeredStatus(promptId);
      expect(status.status).toBe(200);
      expect(status.data.responded).toBe(1);
      expect(status.data.responses[0]).toMatchObject({
        targetId: player!.user.id,
        responded: true,
        respondedBy: player!.user.name,
        respondedById: player!.user.id,
      });
    }, 120000);

    test('a gm-only prompt answered by a GM for the player gives that GM as respondedById', async () => {
      if (!clientsReady('a gm-only prompt answered by a GM for the player gives that GM as respondedById')) return;

      const { promptId } = await createPrompt('Do you close the door?');
      // A GM answers for a target with a reply that names the target. The
      // server stamps the GM as the author.
      await secondGm!.client.evaluate(`
        await ChatMessage.create({
          content: "<p>Answered for the player</p>",
          whisper: ChatMessage.getWhisperRecipients("GM").map(u => u.id),
          flags: {
            ${JSON.stringify(MODULE_ID)}: {
              playerPromptResponse: {
                promptId: ${JSON.stringify(promptId)},
                userId: ${JSON.stringify(player!.user.id)},
                userName: ${JSON.stringify(player!.user.name)},
                answer: "No"
              }
            }
          }
        });
        return true;
      `);

      const status = await answeredStatus(promptId);
      expect(status.status).toBe(200);
      expect(status.data.responded).toBe(1);
      expect(status.data.responses[0]).toMatchObject({
        targetId: player!.user.id,
        responded: true,
        respondedBy: secondGm!.user.name,
        respondedById: secondGm!.user.id,
        value: 'No',
      });
    }, 120000);
  });
});
