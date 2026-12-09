/**
 * Test Entity Sweep
 *
 * Deletes any documents in the Foundry world that match the naming conventions
 * used by the test suites (createTestEntities' `test-` prefix plus the handful
 * of bespoke names individual suites use). The per-uuid cleanup in
 * cleanup-entities.test.ts handles entities registered during THIS run; the
 * sweep additionally catches:
 *   - leftovers from a previous run that was killed before cleanup ran, and
 *   - entities a suite created without registering them for cleanup.
 *
 * Runs via POST /execute-js (requires the module's allowExecuteJs setting,
 * which the Docker test worlds enable). When execute-js is unavailable the
 * sweep logs and returns without failing: it is belt-and-braces, not the
 * primary cleanup mechanism.
 *
 * Safety: in USE_EXISTING_SESSION mode (a user's own world) the sweep is
 * skipped unless TEST_ENTITY_SWEEP=true, so it can never delete look-alike
 * documents in a real world without explicit opt-in.
 */

import { execJs } from './executeJs';

// Name patterns for world documents created by the suites. Keep in sync with:
//   - testEntities.ts / compendiumData.ts  -> `test-...` prefix
//   - table/playlist suites                -> test-rest-api-*
//   - scopes.test.ts                       -> scope-test-*
//   - hooks-subscribe.test.ts              -> hook-test-actor
//   - scene-image.test.ts                  -> scene-image-test-actor
//   - entity-endpoints.test.ts rename step -> "Updated Test Actor"
//   - structure-endpoints.test.ts folder   -> rest-api-tests
//   - user-endpoints.test.ts               -> test-api-user
const SWEEP_SCRIPT = `
const patterns = [
  /^test-/i,
  /^scope-test-/i,
  /^hook-test-actor$/i,
  /^scene-image-test-actor$/i,
  /^updated test actor$/i,
];
const matches = (name) => patterns.some((p) => p.test(name ?? ''));
const deleted = [];

// If a matched scene is the active one, activate a non-test scene first so
// deletion leaves the world with an active scene.
const active = game.scenes?.active;
if (active && matches(active.name)) {
  const fallback = game.scenes.find((s) => !matches(s.name));
  if (fallback) { await fallback.activate(); }
}

const collections = [
  game.actors, game.items, game.scenes, game.macros,
  game.tables, game.journal, game.playlists, game.cards,
];
for (const collection of collections) {
  if (!collection) continue;
  const docs = collection.filter((d) => matches(d.name));
  for (const doc of docs) {
    try { await doc.delete(); deleted.push(doc.documentName + ':' + doc.name); }
    catch (e) { /* locked or already gone */ }
  }
}

// Folders created by structure tests.
const folders = (game.folders ?? []).filter(
  (f) => matches(f.name) || /^rest-api-tests$/i.test(f.name ?? '')
);
for (const f of folders) {
  try { await f.delete(); deleted.push('Folder:' + f.name); } catch (e) {}
}

// Users created by user-endpoints tests.
const users = (game.users ?? []).filter((u) => /^test-api-user/i.test(u.name ?? ''));
for (const u of users) {
  try { await u.delete(); deleted.push('User:' + u.name); } catch (e) {}
}

return JSON.stringify(deleted);
`;

export interface SweepResult {
  ran: boolean;
  deleted: string[];
  reason?: string;
}

/**
 * Sweep test-named documents from the world connected as `clientId`.
 */
export async function sweepTestEntities(version: string, clientId: string): Promise<SweepResult> {
  if (!clientId) {
    return { ran: false, deleted: [], reason: 'no clientId' };
  }
  const useExistingSession = process.env.USE_EXISTING_SESSION === 'true';
  if (useExistingSession && process.env.TEST_ENTITY_SWEEP !== 'true') {
    return {
      ran: false,
      deleted: [],
      reason: 'USE_EXISTING_SESSION=true (set TEST_ENTITY_SWEEP=true to opt in)',
    };
  }

  let result: string;
  try {
    result = await execJs<string>(clientId, SWEEP_SCRIPT);
  } catch (error) {
    const reason = `execute-js unavailable (${error instanceof Error ? error.message : error})`;
    console.warn(`  ⚠ Test-entity sweep skipped for v${version}: ${reason}`);
    return { ran: false, deleted: [], reason };
  }

  let deleted: string[] = [];
  try {
    deleted = JSON.parse(result || '[]');
  } catch {
    // Result not parseable: treat as no deletions reported.
  }
  if (deleted.length > 0) {
    console.log(`  🧹 Sweep removed ${deleted.length} leftover test entities for v${version}:`);
    for (const name of deleted) console.log(`     - ${name}`);
  }
  return { ran: true, deleted };
}
