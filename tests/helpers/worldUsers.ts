/**
 * Create and remove a throwaway Foundry user inside a live world.
 *
 * Several behaviors need a second user to mean anything: fog written for
 * somebody other than the GM, a target delegated to another player, a prompt
 * addressed to a player. The Docker worlds ship one user, the Gamemaster, so
 * these suites make their own and take it away again.
 *
 * A created user is world state. Always remove it in an `afterAll`, the same
 * way `createTestEntities` cleans up its documents.
 */

import { makeRequest } from './apiRequest';
import { testVariables } from './testVariables';

export interface WorldUser {
  id: string;
  name: string;
  role: number;
}

function userRequest(method: 'POST' | 'DELETE', clientId: string, query: Record<string, string>, body?: any) {
  return makeRequest({
    url: {
      raw: `${testVariables.baseUrl}/user`,
      host: [testVariables.baseUrl],
      path: ['user'],
      query: [
        { key: 'clientId', value: clientId },
        ...Object.entries(query).map(([key, value]) => ({ key, value })),
      ],
    },
    method,
    header: [
      { key: 'x-api-key', value: testVariables.apiKey, type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' },
    ],
    ...(body ? { body: { mode: 'raw' as const, raw: JSON.stringify(body) } } : {}),
  });
}

/** Remove any user already carrying `name`, so a rerun starts clean. */
async function removeByName(clientId: string, name: string): Promise<void> {
  try {
    const listed = await makeRequest({
      url: {
        raw: `${testVariables.baseUrl}/users`,
        host: [testVariables.baseUrl],
        path: ['users'],
        query: [{ key: 'clientId', value: clientId }],
      },
      method: 'GET',
      header: [{ key: 'x-api-key', value: testVariables.apiKey, type: 'text' }],
    });
    const existing: any[] = listed.data?.data ?? [];
    for (const user of existing.filter(u => u?.name === name && u?.id)) {
      await userRequest('DELETE', clientId, { id: String(user.id) });
    }
  } catch {
    // A world that cannot be listed cannot hold a leftover either.
  }
}

/**
 * Create a world user. `role` is 1 (player) when absent; 4 makes a full GM.
 * `secret` is optional: leave it out for a passwordless user, which is what a
 * browser join needs.
 *
 * A run that died before its cleanup leaves the user behind, so any user with
 * the same name goes first.
 */
export async function createWorldUser(
  clientId: string,
  name: string,
  options: { role?: number; secret?: string } = {}
): Promise<WorldUser> {
  await removeByName(clientId, name);
  const body: Record<string, unknown> = { name, role: options.role ?? 1 };
  if (options.secret) body.password = options.secret;

  const response = await userRequest('POST', clientId, {}, body);
  if (response.status !== 200 || !response.data?.data?.id) {
    throw new Error(`Could not create the world user '${name}': ${response.status} ${JSON.stringify(response.data)}`);
  }
  const created = response.data.data;
  return { id: created.id, name: created.name, role: created.role };
}

/** Remove a user created by `createWorldUser`. Never throws: cleanup only. */
export async function deleteWorldUser(clientId: string, userId: string): Promise<void> {
  try {
    await userRequest('DELETE', clientId, { id: userId });
  } catch {
    // The world may already be gone (a failed session, a torn-down stack).
  }
}
