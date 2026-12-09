/**
 * Run JavaScript inside a connected Foundry world through `POST /execute-js`.
 *
 * Some behavior only exists in the browser: the image a shader samples, the
 * client-side mirror of another user's targets, a field one Foundry version
 * added. An HTTP assertion cannot see any of it, so these suites read it back
 * from the world itself.
 *
 * The relay guards the script text. It refuses `eval(`, `Function(`,
 * `globalThis`, `localStorage`, `atob(`, `btoa(`, `crypto.`,
 * `game.settings.set`, and the words `apiKey` and `password`. Keep scripts to
 * reads and document writes, and name variables around those words.
 */

import { makeRequest } from './apiRequest';
import { testVariables } from './testVariables';

/**
 * Execute `script` in the world behind `clientId` and return its result.
 * Throws with the relay's own message when the call or the script fails, so a
 * broken script never looks like a passing assertion.
 */
export async function execJs<T = any>(clientId: string, script: string): Promise<T> {
  const response = await makeRequest({
    url: {
      raw: `${testVariables.baseUrl}/execute-js`,
      host: [testVariables.baseUrl],
      path: ['execute-js'],
      query: [{ key: 'clientId', value: clientId }],
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: testVariables.apiKey, type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' },
    ],
    body: { mode: 'raw', raw: JSON.stringify({ script }) },
  });

  if (response.status !== 200 || response.data?.success !== true) {
    throw new Error(
      `execute-js failed (${response.status}): ${JSON.stringify(response.data)}`
    );
  }
  return response.data.result as T;
}

/** Embed a value in a script as a literal. */
export function js(value: unknown): string {
  return JSON.stringify(value ?? null);
}

/**
 * Give or remove OWNER on the actor of a token for one user.
 *
 * A request with a player `userId` can target only a token that the player can
 * see. On a scene with token vision, a player with no token sees none, so the
 * target suites make the player an owner of the token first.
 */
export async function setTokenOwner(clientId: string, tokenUuid: string, userId: string, owner: boolean): Promise<void> {
  await execJs(clientId, `
    const token = await fromUuid(${js(tokenUuid)});
    const actor = token?.actor;
    if (!actor) return false;
    await actor.update(${owner ? `{ ["ownership." + ${js(userId)}]: 3 }` : `{ ["ownership.-=" + ${js(userId)}]: null }`});
    return true;
  `);
}
