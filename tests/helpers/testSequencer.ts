/**
 * Runs the integration suites in TEST_ORDER, not in the order Jest finds them.
 *
 * The suites share one world: earlier files create the account, the session,
 * the test scene and the entities that later files operate on. A file that
 * moves up or down the list can therefore break files far away from it, so
 * each entry records what it needs from the files before it.
 *
 * A file not on this list never runs. tests/unit/drift-guards.test.ts fails
 * until the list names it.
 */

import Sequencer from '@jest/test-sequencer';
import type { Test } from '@jest/test-result';
import path from 'path';

export const TEST_ORDER = [
  // Account: registers the ephemeral account, or validates the pre-provisioned one.
  'register-account.test.ts',

  // Session and clients.
  'session-endpoints.test.ts',   // Opens the sessions every later file uses
  'client-endpoints.test.ts',    // Needs an open session

  // World fixtures. Later files address these by name.
  'entity-endpoints.test.ts',    // Creates the primary actor, items and journal

  // Auth. Runs before the bulk so a broken key fails early.
  'auth-requirements.test.ts',
  'auth-endpoints.test.ts',

  // Scene and canvas. The test scene stays active for everything below.
  'scene-endpoints.test.ts',     // Creates and activates the test scene
  'canvas-endpoints.test.ts',    // Leaves behind the persistent token

  // Core endpoints, on the test scene and its token.
  'structure-endpoints.test.ts',
  'search-endpoints.test.ts',
  'roll-endpoints.test.ts',
  'sheet-endpoints.test.ts',
  'macro-endpoints.test.ts',
  'utility-endpoints.test.ts',   // Selects the token the encounter tests need
  'environment-export.test.ts',  // Read-only
  'targets-endpoints.test.ts',   // Uses the selected token
  'targets-delegation-endpoints.test.ts', // Needs a second Foundry client
  'encounter-endpoints.test.ts',
  'initiative-endpoints.test.ts', // Runs its own encounter
  'fileSystem-endpoints.test.ts',
  'chat-endpoints.test.ts',
  'chat-export-endpoints.test.ts', // Sends its own messages
  'permission-filtering.test.ts',
  'scoped-keys-endpoints.test.ts', // Needs a clientId
  'scopes.test.ts',
  'endpoint-permissions.test.ts',
  'negative-access.test.ts',      // Makes its own keys and a second account
  'audit-log-endpoints.test.ts',  // Reads the calls the files above made

  // Self-contained endpoints. Each seeds and cleans what it needs.
  'table-endpoints.test.ts',
  'compendium-endpoints.test.ts',
  'ownership-endpoints.test.ts', // Uses the primary actor and journal
  'filter-endpoints.test.ts',
  'door-endpoints.test.ts',      // Adds its own walls to the test scene
  'fog-ping-endpoints.test.ts',  // Uses the viewed test scene
  'fog-render-endpoints.test.ts', // Reads the painted fog image back and samples it
  'fog-refresh-endpoints.test.ts', // Needs a second Foundry client
  'roll-request-endpoints.test.ts', // Uses the primary actor
  'journal-page-endpoints.test.ts', // Seeds and cleans its own journal
  'player-prompt-endpoints.test.ts',
  'player-prompt-expiry-endpoints.test.ts', // Needs a second Foundry client
  'socket-delegation.test.ts',   // Opens a second GM and a player, uses the selected token
  'show-image-endpoints.test.ts',
  'token-spawn-endpoints.test.ts', // Uses the primary actor
  'hp-endpoints.test.ts', // Uses the primary actor, then restores its hp
  'patch-endpoints.test.ts', // Seeds and cleans its own journal
  'creature-index-endpoints.test.ts',
  'actor-summary-endpoints.test.ts', // Reads the actors entity-endpoints made
  'batch-endpoints.test.ts',
  'ratelimit-headers.test.ts',
  'time-endpoints.test.ts',
  'pause-endpoints.test.ts',
  'playlist-endpoints.test.ts',
  'hooks-subscribe.test.ts',
  'combat-subscribe.test.ts',
  'webhook-endpoints.test.ts',   // Live delivery needs the rolls roll-endpoints made
  'websocket-api.test.ts',
  'scene-image.test.ts',         // Repaints the test scene, then restores it
  'user-endpoints.test.ts',      // Creates and deletes its own user
  'effects-endpoints.test.ts',   // Uses the primary actor

  // System-specific. Each skips itself where the system is absent.
  'dnd5e-endpoints.test.ts',
  'dnd5e-midi.test.ts',          // midi-qol suite; records skips under TEST_VARIANT=midi-off
  'add-item-endpoints.test.ts',  // Uses the primary actor

  // Pairing and key issue. Independent of the world.
  'account-security.test.ts',
  'connection-tokens.test.ts',
  'credentials.test.ts',
  'key-request.test.ts',
  'notifications.test.ts',
  'known-clients.test.ts',
  'remote-request.test.ts',       // The API-key refusal only: it needs no second world

  // Admin dashboard. Needs an admin user and cookie auth, not the API key.
  'admin-auth.test.ts',
  'admin-users.test.ts',
  'admin-keys.test.ts',
  'admin-clients.test.ts',
  'admin-audit.test.ts',
  'admin-health.test.ts',
  'admin-metrics.test.ts',
  'admin-ops.test.ts',
  'admin-alerts.test.ts',
  'admin-sessions.test.ts',
  'admin-subscriptions.test.ts',

  // Teardown. This order is load-bearing: entities, then the scene they sit
  // on, then the sessions that reached them, then the account.
  'cleanup-entities.test.ts',
  'scene-cleanup.test.ts',       // Restores the original active scene
  'end-sessions.test.ts',
  'world-switch.test.ts',        // Stops the world. Needs the account for its pairing codes
  'auth-cleanup.test.ts',
];

class OrderedTestSequencer extends Sequencer {
  sort(tests: Array<Test>): Array<Test> {
    const sorted = [...tests].sort((a, b) => {
      const aFilename = path.basename(a.path);
      const bFilename = path.basename(b.path);
      
      const aOrder = TEST_ORDER.indexOf(aFilename);
      const bOrder = TEST_ORDER.indexOf(bFilename);
      
      // An unregistered file sorts last.
      const aFinalOrder = aOrder === -1 ? Infinity : aOrder;
      const bFinalOrder = bOrder === -1 ? Infinity : bOrder;
      
      return aFinalOrder - bFinalOrder;
    });
    
    return sorted;
  }
}

export default OrderedTestSequencer;
