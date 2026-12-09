/**
 * @description A prompt that runs out of time, seen from the player client
 * @endpoints POST /players/prompt, GET /players/prompt/{promptId}
 *
 * A prompt card expires on the connected GM client: a timer marks the card,
 * rewrites the chat message with the buttons disabled, and the status endpoint
 * then reports `expired`. Two halves of that only exist on the other clients:
 * the rewritten card a player sees, and the refusal of a reply that arrives
 * after the deadline.
 *
 * player-prompt-endpoints.test.ts covers creation, the card markup, and the
 * status schema with nobody to answer. This suite joins the world as the
 * prompted player in a real browser, watches the card go dead, then re-enables
 * the button and clicks it: the disabled attribute is only cosmetic, so the
 * check that matters is the one on the GM client. Without a browser or a route
 * to the Foundry server it records a skip: see
 * `tests/helpers/foundryBrowser.ts`.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { forEachVersion } from '../../helpers/multiVersion';
import { expectUnifiedCardStatus } from '../../helpers/cardStatus';
import { readViewedScene } from '../../helpers/fogPixels';
import { closePlayerClient, openPlayerClient, SecondPlayer, secondClientReady, until } from '../../helpers/foundryBrowser';

const SUITE = 'Player prompt expiry across clients';
const TIMEOUT_SECONDS = 5;

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

function request(
  method: 'GET' | 'POST' | 'DELETE',
  clientId: string,
  path: string[],
  body?: Record<string, unknown>
): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/${path.join('/')}`,
      host: ['{{baseUrl}}'],
      path,
      query: [{ key: 'clientId', value: clientId }],
    },
    method,
    header: apiHeaders,
    ...(body ? { body: { mode: 'raw' as const, raw: JSON.stringify(body) } } : {}),
  };
}

async function call(
  method: 'GET' | 'POST' | 'DELETE',
  clientId: string,
  path: string[],
  body?: Record<string, unknown>
) {
  return makeRequest(replaceVariables(request(method, clientId, path, body), testVariables));
}

/** What the player client shows for one prompt card. */
interface RenderedCard {
  /** The card is in this client's chat collection. */
  known: boolean;
  /** The card markup is in the page. */
  rendered: boolean;
  /** Every button in the rendered card is disabled. */
  allDisabled: boolean;
  /** Number of buttons found in the rendered card. */
  buttons: number;
  /** Whether the stored message content marks the buttons disabled. */
  contentDisabled: boolean;
}

describe(SUITE, () => {
  forEachVersion((version, getClientId) => {
    let clientId: string;
    let player: SecondPlayer | null = null;
    let promptId = '';
    let messageId = '';

    /** Read how the player client holds and renders the card. */
    async function readCard(): Promise<RenderedCard> {
      return player!.client.evaluate<RenderedCard>(`
        const promptId = ${JSON.stringify(promptId)};
        const messageId = ${JSON.stringify(messageId)};
        const message = game.messages.get(messageId);
        const card = document.querySelector('.rest-api-player-prompt[data-prompt-id="' + promptId + '"]');
        const buttons = card ? Array.from(card.querySelectorAll('.rest-api-player-prompt-button')) : [];
        return {
          known: !!message,
          rendered: !!card,
          buttons: buttons.length,
          allDisabled: buttons.length > 0 && buttons.every(b => b.disabled === true),
          contentDisabled: !!message && /<button[^>]*\\bdisabled\\b/.test(String(message.content))
        };
      `);
    }

    async function status() {
      return call('GET', clientId, ['players', 'prompt', promptId]);
    }

    beforeAll(async () => {
      clientId = getClientId();
      const scene = await readViewedScene(clientId);
      player = await openPlayerClient(clientId, version, 'rest-api-prompt-player', scene.id);
    }, 300000);

    afterAll(async () => {
      if (clientId && player) {
        // The prompt card and any reply are chat messages this suite created.
        if (messageId) await call('DELETE', clientId, ['chat', messageId]);
        const replies = await player.client.evaluate<string[]>(`
          const promptId = ${JSON.stringify(promptId)};
          return game.messages.contents
            .filter(m => m.flags?.["foundry-rest-api"]?.playerPromptResponse?.promptId === promptId)
            .map(m => m.id);
        `).catch(() => [] as string[]);
        for (const id of replies) await call('DELETE', clientId, ['chat', id]);
      }
      await closePlayerClient(clientId, player);
    }, 120000);

    test('the prompted player sees a live card with working buttons', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'the prompted player sees a live card with working buttons')) return;

      const created = await call('POST', clientId, ['players', 'prompt'], {
        users: [player!.user.id],
        question: 'Do you open the door?',
        options: ['Yes', 'No'],
        timeoutSeconds: TIMEOUT_SECONDS,
      });
      expect(created.status).toBe(200);
      expect(created.data.timeoutSeconds).toBe(TIMEOUT_SECONDS);
      promptId = created.data.id;
      messageId = created.data.messageId;
      expect(promptId).toMatch(/^prompt_/);

      const card = await until(readCard, c => c.rendered && c.buttons > 0, 20000);
      expect(card.known).toBe(true);
      expect(card.rendered).toBe(true);
      expect(card.buttons).toBe(2);
      expect(card.allDisabled).toBe(false);
      expect(card.contentDisabled).toBe(false);
    }, 120000);

    test('the expiry re-renders the card on the player client with the buttons off', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'the expiry re-renders the card on the player client with the buttons off')) return;

      // The GM client rewrites the message content when the timer fires, and
      // Foundry broadcasts that update, so every client re-renders the card.
      const card = await until(readCard, c => c.allDisabled, (TIMEOUT_SECONDS + 20) * 1000);
      expect(card.contentDisabled).toBe(true);
      expect(card.rendered).toBe(true);
      expect(card.allDisabled).toBe(true);

      const reported = await status();
      expect(reported.status).toBe(200);
      expectUnifiedCardStatus(reported.data);
      expect(reported.data.status).toBe('expired');
      expect(reported.data.responded).toBe(0);
    }, 120000);

    test('a reply sent after the deadline does not count', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'a reply sent after the deadline does not count')) return;

      // A disabled attribute lives in the page and a player can undo it, so
      // the refusal has to come from the GM client's own deadline check.
      const clicked = await player!.client.evaluate<boolean>(`
        const promptId = ${JSON.stringify(promptId)};
        const card = document.querySelector('.rest-api-player-prompt[data-prompt-id="' + promptId + '"]');
        const button = card?.querySelector('.rest-api-player-prompt-button');
        if (!button) return false;
        button.disabled = false;
        button.click();
        return true;
      `);
      expect(clicked).toBe(true);

      // The click posts a flagged chat message. Wait until that reply exists,
      // so the assertion below is about a refused reply, not a missing one.
      const replies = await until(
        () => player!.client.evaluate<number>(`
          const promptId = ${JSON.stringify(promptId)};
          return game.messages.contents
            .filter(m => m.flags?.["foundry-rest-api"]?.playerPromptResponse?.promptId === promptId).length;
        `),
        count => count > 0,
        20000
      );
      expect(replies).toBeGreaterThan(0);

      // The refusal is silent: no state flips when the GM drops the late
      // reply, so give it a bounded window, then read the status once.
      await new Promise(resolve => setTimeout(resolve, 3000));
      const reported = await status();
      expect(reported.status).toBe(200);
      expect(reported.data.status).toBe('expired');
      expect(reported.data.responded).toBe(0);
      expect(reported.data.responses[0]).toMatchObject({
        targetId: player!.user.id,
        responded: false,
        respondedBy: null,
        value: null,
      });
    }, 120000);
  });
});
