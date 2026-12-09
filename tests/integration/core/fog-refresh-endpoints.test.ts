/**
 * @description Fog of War: the other clients reload after a region edit
 * @endpoints POST /fog/reveal, POST /fog/reset
 *
 * Foundry does not broadcast a FogExploration write, and the module writes with
 * `loadFog: false`, so no client reloads on its own. The module therefore emits
 * a `fog-refresh` message on the module socket channel, and every client that
 * views the changed scene reloads its exploration from the database.
 *
 * That whole mechanism is invisible to a suite with one client: the connected
 * GM refreshes itself directly. So this suite joins the world as a second user
 * in a real browser and watches what that client does. Without a browser or a
 * route to the Foundry server it records a skip: see
 * `tests/helpers/foundryBrowser.ts`.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { forEachVersion } from '../../helpers/multiVersion';
import {
  EXPLORED_THRESHOLD,
  readViewedScene,
  sampleClientFog,
  sampleStoredFog,
  scenePoint,
  ViewedScene,
  postFog,
} from '../../helpers/fogPixels';
import { closePlayerClient, openPlayerClient, SecondPlayer, secondClientReady } from '../../helpers/foundryBrowser';

const MODULE_ID = 'foundry-rest-api';
const SUITE = 'Fog refresh across clients';

/** What the second client recorded about fog refreshes. */
interface FogProbe {
  refreshes: { sceneId: string; senderId: string }[];
  loads: number;
}

describe(SUITE, () => {
  forEachVersion((version, getClientId) => {
    let clientId: string;
    let scene: ViewedScene;
    let player: SecondPlayer | null = null;
    let circle: { x: number; y: number; radius: number };
    let inCircle: { x: number; y: number };
    let untouched: { x: number; y: number };

    beforeAll(async () => {
      clientId = getClientId();
      scene = await readViewedScene(clientId);

      circle = { ...scenePoint(scene, 0.35, 0.65), radius: Math.min(scene.sceneWidth, scene.sceneHeight) * 0.12 };
      inCircle = scenePoint(scene, 0.35, 0.65);
      untouched = scenePoint(scene, 0.92, 0.08);

      await postFog(clientId, ['fog', 'reset'], {});

      player = await openPlayerClient(clientId, version, 'rest-api-fog-refresh-player', scene.id);
      if (!player) return;

      // Watch both halves of the mechanism from inside that client: the socket
      // message it receives, and the fog reload the module runs in response.
      await player.client.evaluate(`
        window.__relayFogProbe = { refreshes: [], loads: 0 };
        const fog = canvas.fog;
        if (!fog.__relayProbeInstalled) {
          fog.__relayProbeInstalled = true;
          const original = fog.load.bind(fog);
          fog.load = async function (...args) {
            window.__relayFogProbe.loads += 1;
            return original(...args);
          };
        }
        game.socket.on("module.${MODULE_ID}", (data, senderId) => {
          if (data && data.type === "fog-refresh") {
            window.__relayFogProbe.refreshes.push({ sceneId: data.sceneId, senderId: senderId ?? null });
          }
        });
        return true;
      `);
    }, 300000);

    afterAll(async () => {
      if (clientId) await postFog(clientId, ['fog', 'reset'], {});
      await closePlayerClient(clientId, player);
    }, 120000);

    test('the second client joins the same world and views the same scene', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'the second client joins the same world and views the same scene')) return;
      expect(player!.identity.sceneId).toBe(scene.id);
      expect(player!.identity.userId).toBe(player!.user.id);

      const seenByGm = await sampleStoredFog(clientId, scene.id, player!.user.id, [inCircle]);
      // The reset cleared the scene, so the joining client explored nothing yet.
      expect(seenByGm.stored === false || seenByGm.samples[0].explored === false).toBe(true);
    }, 120000);

    test('a region reveal reaches the other client as a fog-refresh reload', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'a region reveal reaches the other client as a fog-refresh reload')) return;

      const before = await player!.client.evaluate<FogProbe>(`return window.__relayFogProbe;`);

      const reveal = await postFog(clientId, ['fog', 'reveal'], { circle });
      expect(reveal.status).toBe(200);
      expect(reveal.data.failed).toEqual([]);
      expect([...reveal.data.usersUpdated, ...reveal.data.usersCreated]).toContain(player!.user.id);

      // The message crosses the Foundry server, so give it a moment to arrive.
      const deadline = Date.now() + 20000;
      let probe: FogProbe = before;
      while (Date.now() < deadline) {
        probe = await player!.client.evaluate<FogProbe>(`return window.__relayFogProbe;`);
        if (probe.refreshes.length > before.refreshes.length && probe.loads > before.loads) break;
        await new Promise(resolve => setTimeout(resolve, 500));
      }

      expect(probe.refreshes.length).toBeGreaterThan(before.refreshes.length);
      expect(probe.refreshes[probe.refreshes.length - 1].sceneId).toBe(scene.id);
      // The reload is the point of the message: without it the client keeps a
      // stale texture and overwrites the edit on its next debounced save.
      expect(probe.loads).toBeGreaterThan(before.loads);
    }, 120000);

    test('the other client then holds the revealed region as explored', async () => {
      if (!secondClientReady(player, `${SUITE} (v${version})`, 'the other client then holds the revealed region as explored')) return;

      // Read what that client would draw right now, not what the database holds.
      let readback = await sampleClientFog(player!.client, [inCircle, untouched]);
      const deadline = Date.now() + 20000;
      while (Date.now() < deadline && (!readback.stored || !readback.samples[0].explored)) {
        await new Promise(resolve => setTimeout(resolve, 500));
        readback = await sampleClientFog(player!.client, [inCircle, untouched]);
      }

      expect(readback.stored).toBe(true);
      expect(readback.samples[0].red).toBeGreaterThanOrEqual(EXPLORED_THRESHOLD);
      expect(readback.samples[0].explored).toBe(true);
      expect(readback.samples[1].explored).toBe(false);
    }, 120000);
  });
});
