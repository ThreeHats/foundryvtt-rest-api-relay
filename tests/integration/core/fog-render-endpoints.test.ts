/**
 * @description Fog of War: the stored image is one the fog shader reads
 * @endpoints POST /fog/reveal, POST /fog/hide, POST /fog/reset
 *
 * fog-ping-endpoints.test.ts proves the endpoints answer and report which
 * users they touched. It cannot prove the image they store is one Foundry
 * draws as explored, and the module unit tests cannot either: they replace the
 * canvas, because jsdom neither encodes webp nor decodes an image.
 *
 * So this suite reads the stored FogExploration document back inside the
 * browser that wrote it, decodes the base64 webp, and samples the red channel:
 * the exact value `FogSamplerShader` tests with `step(0.15, color.r)`.
 *
 * The second half covers Foundry v14 shared fog. A v14 scene can set
 * `fog.mode` to `SHARED`, where the server hands every player's exploration to
 * a client and the client unions them, so a reveal for one player shows for
 * the whole table. Per-user writes must still work under that mode, and the
 * written document must carry the scene level the union filters on.
 */

import { describe, test, expect, beforeAll, afterAll } from '@jest/globals';
import { forEachVersion } from '../../helpers/multiVersion';
import { describeWhen, requirePrecondition } from '../../helpers/skips';
import { execJs, js } from '../../helpers/executeJs';
import {
  EXPLORED_THRESHOLD,
  readViewedScene,
  sampleStoredFog,
  ViewedScene,
  postFog,
} from '../../helpers/fogPixels';
import { createWorldUser, deleteWorldUser, WorldUser } from '../../helpers/worldUsers';

/** The id of the Foundry user the relay-connected client runs as. */
async function connectedUserId(clientId: string): Promise<string> {
  return execJs<string>(clientId, `return game.user.id;`);
}

describe('Fog of War rendering', () => {
  forEachVersion((version, getClientId) => {
    let clientId: string;
    let scene: ViewedScene;
    let gmUserId: string;

    // Three regions, each well inside the scene rectangle so no sample point
    // can fall outside the stored image, and each far enough from the others
    // that one paint cannot reach another's sample point.
    let circle: { x: number; y: number; radius: number };
    let square: { x: number; y: number }[];
    let playerCircle: { x: number; y: number; radius: number };
    let inCircle: { x: number; y: number };
    let inSquare: { x: number; y: number };
    let inPlayerCircle: { x: number; y: number };
    let untouched: { x: number; y: number };

    beforeAll(async () => {
      clientId = getClientId();
      scene = await readViewedScene(clientId);
      gmUserId = await connectedUserId(clientId);

      const at = (fx: number, fy: number) => ({
        x: scene.sceneX + scene.sceneWidth * fx,
        y: scene.sceneY + scene.sceneHeight * fy,
      });
      const shorter = Math.min(scene.sceneWidth, scene.sceneHeight);

      circle = { ...at(0.5, 0.5), radius: shorter * 0.2 };
      inCircle = at(0.5, 0.5);

      square = [at(0.6, 0.05), at(0.9, 0.05), at(0.9, 0.3), at(0.6, 0.3)];
      inSquare = at(0.75, 0.18);

      playerCircle = { ...at(0.15, 0.85), radius: shorter * 0.08 };
      inPlayerCircle = at(0.15, 0.85);

      untouched = at(0.92, 0.92);

      // Start from bare ground, so a sample can only read what this suite paints.
      const reset = await postFog(clientId, ['fog', 'reset'], {});
      expect(reset.status).toBe(200);
    }, 90000);

    afterAll(async () => {
      // Fog is world state. Leave the scene as unexplored as it was found.
      if (clientId) await postFog(clientId, ['fog', 'reset'], {});
    }, 60000);

    describe(`POST /fog/reveal paints an explored region (v${version})`, () => {
      test('the stored image is a webp whose red channel reads as explored', async () => {
        const reveal = await postFog(clientId, ['fog', 'reveal'], { circle });
        expect(reveal.status).toBe(200);
        expect(reveal.data.failed).toEqual([]);
        expect([...reveal.data.usersUpdated, ...reveal.data.usersCreated]).toContain(gmUserId);

        const readback = await sampleStoredFog(clientId, scene.id, gmUserId, [inCircle, untouched]);
        requirePrecondition(readback.stored, `a stored FogExploration document for the connected user on v${version}`);

        // Foundry writes fog as webp at quality 0.8. The painter falls back to
        // PNG only where the browser cannot encode webp; Chrome can, so a PNG
        // here would mean the primary path degraded without anyone noticing.
        expect(readback.mime).toBe('image/webp');
        expect(readback.width).toBeGreaterThan(0);
        expect(readback.height).toBeGreaterThan(0);

        const [center, outside] = readback.samples;
        expect(center.red).toBeGreaterThanOrEqual(EXPLORED_THRESHOLD);
        expect(center.explored).toBe(true);
        // Ground outside the circle stays black, so the shader draws fog there.
        expect(outside.red).toBeLessThan(EXPLORED_THRESHOLD);
        expect(outside.explored).toBe(false);
      }, 90000);

      test('a second reveal adds to the exploration the first one stored', async () => {
        const reveal = await postFog(clientId, ['fog', 'reveal'], { polygon: square });
        expect(reveal.status).toBe(200);
        expect(reveal.data.failed).toEqual([]);
        // Exploration accumulates, so the second call edits the document the
        // first one wrote instead of starting another.
        expect(reveal.data.usersUpdated).toContain(gmUserId);
        expect(reveal.data.usersCreated).toEqual([]);

        const readback = await sampleStoredFog(clientId, scene.id, gmUserId, [inSquare, inCircle, untouched]);
        expect(readback.stored).toBe(true);
        const [inNewRegion, inFirstRegion, outside] = readback.samples;
        expect(inNewRegion.explored).toBe(true);
        expect(inFirstRegion.explored).toBe(true);
        expect(outside.explored).toBe(false);
      }, 90000);

      // `hide` only edits an existing document. A load that answers null makes
      // the endpoint a silent no-op, so this test also guards the document
      // form of the FogExploration.load call in the module.
      test('POST /fog/hide paints one region back to unexplored', async () => {
        const hide = await postFog(clientId, ['fog', 'hide'], { circle });
        expect(hide.status).toBe(200);
        expect(hide.data.failed).toEqual([]);
        expect(hide.data.usersUpdated).toContain(gmUserId);

        const readback = await sampleStoredFog(clientId, scene.id, gmUserId, [inCircle, inSquare]);
        expect(readback.stored).toBe(true);
        const [hidden, keptExplored] = readback.samples;
        expect(hidden.red).toBeLessThan(EXPLORED_THRESHOLD);
        expect(hidden.explored).toBe(false);
        // Hiding one region must not erase the rest of the exploration.
        expect(keptExplored.explored).toBe(true);
      }, 90000);
    });

    const isV14 = version === '14';
    const sharedSuite = `POST /fog/reveal under v14 shared fog (v${version})`;

    describeWhen(
      isV14,
      sharedSuite,
      `Foundry v${version} has no shared fog mode — CONST.FOG_EXPLORATION_MODES arrived in v14`
    )(sharedSuite, () => {
      let player: WorldUser | null = null;
      let originalMode: number | null = null;

      beforeAll(async () => {
        player = await createWorldUser(clientId, 'rest-api-shared-fog-player');
        originalMode = scene.fogMode;
        requirePrecondition(
          scene.fogModes && typeof scene.fogModes.SHARED === 'number',
          'CONST.FOG_EXPLORATION_MODES.SHARED on v14'
        );
        await execJs(clientId, `
          const scene = game.scenes.get(${js(scene.id)});
          await scene.update({ "fog.mode": CONST.FOG_EXPLORATION_MODES.SHARED });
          return scene.fog.mode;
        `);
      }, 90000);

      afterAll(async () => {
        if (originalMode !== null) {
          await execJs(clientId, `
            const scene = game.scenes.get(${js(scene.id)});
            await scene.update({ "fog.mode": ${js(originalMode)} });
            return scene.fog.mode;
          `);
        }
        if (player) await deleteWorldUser(clientId, player.id);
      }, 60000);

      test('the scene reports shared exploration to the fog layer', async () => {
        const state = await execJs<{ mode: number; sharedMode: number; shared: boolean }>(clientId, `
          const scene = game.scenes.get(${js(scene.id)});
          return {
            mode: scene.fog.mode,
            sharedMode: CONST.FOG_EXPLORATION_MODES.SHARED,
            shared: canvas.fog.sharedExploration === true
          };
        `);
        expect(state.mode).toBe(state.sharedMode);
        // The fog layer, not only the document, must agree: its getter is what
        // makes a load ask the server for every player's exploration.
        expect(state.shared).toBe(true);
      }, 60000);

      test('a per-user reveal still writes that user a painted document', async () => {
        requirePrecondition(player, 'the shared-fog test player');
        const reveal = await postFog(clientId, ['fog', 'reveal'], { circle: playerCircle, users: [player!.id] });
        expect(reveal.status).toBe(200);
        expect(reveal.data.failed).toEqual([]);
        expect([...reveal.data.usersUpdated, ...reveal.data.usersCreated]).toEqual([player!.id]);

        const readback = await sampleStoredFog(clientId, scene.id, player!.id, [inPlayerCircle, untouched]);
        expect(readback.stored).toBe(true);
        expect(readback.mime).toBe('image/webp');
        expect(readback.samples[0].explored).toBe(true);
        expect(readback.samples[1].explored).toBe(false);

        // v14 keys exploration by scene level as well as by user. A document
        // written with the wrong level is stored but never drawn, because the
        // load query and the shared union both filter on it.
        expect(readback.level).toBe(scene.viewLevel);
      }, 90000);

      test('the shared load unions that player exploration into this client', async () => {
        requirePrecondition(player, 'the shared-fog test player');
        // canvas.fog.load() is the real path: under SHARED it asks the server
        // with queryOptions.sharedFog and caches every document that comes
        // back, which is how one player's reveal reaches the whole table.
        const union = await execJs<{ shared: boolean; users: string[] }>(clientId, `
          await canvas.fog.load();
          const collection = game.collections.get("FogExploration");
          const docs = collection?.contents ?? Array.from(collection ?? []);
          const users = docs
            .filter(d => (d.scene?.id ?? d.scene) === ${js(scene.id)})
            .map(d => d.user?.id ?? d.user);
          return { shared: canvas.fog.sharedExploration === true, users };
        `);
        expect(union.shared).toBe(true);
        expect(union.users).toContain(player!.id);
      }, 90000);
    });

    const individualSuite = `POST /fog/reveal keeps exploration per user (v${version})`;

    describeWhen(
      !isV14,
      individualSuite,
      `Foundry v${version} has shared fog, and the shared-fog suite covers per-user writes there`
    )(individualSuite, () => {
      let player: WorldUser | null = null;

      beforeAll(async () => {
        player = await createWorldUser(clientId, 'rest-api-individual-fog-player');
      }, 60000);

      afterAll(async () => {
        if (player) await deleteWorldUser(clientId, player.id);
      }, 60000);

      test('this version has no shared fog mode', async () => {
        const state = await execJs<{ modes: unknown; mode: unknown }>(clientId, `
          const scene = game.scenes.get(${js(scene.id)});
          return { modes: CONST.FOG_EXPLORATION_MODES ?? null, mode: scene.fog?.mode ?? null };
        `);
        expect(state.modes).toBeNull();
        expect(state.mode).toBeNull();
      }, 60000);

      test('a reveal for one user leaves every other user unexplored there', async () => {
        requirePrecondition(player, 'the individual-fog test player');
        const reveal = await postFog(clientId, ['fog', 'reveal'], { circle: playerCircle, users: [player!.id] });
        expect(reveal.status).toBe(200);
        expect(reveal.data.failed).toEqual([]);
        expect([...reveal.data.usersUpdated, ...reveal.data.usersCreated]).toEqual([player!.id]);

        const forPlayer = await sampleStoredFog(clientId, scene.id, player!.id, [inPlayerCircle]);
        expect(forPlayer.stored).toBe(true);
        expect(forPlayer.samples[0].explored).toBe(true);

        // Before v14 exploration is one image per user, so the connected GM,
        // which asked for nothing, has nothing explored in that circle.
        const forGm = await sampleStoredFog(clientId, scene.id, gmUserId, [inPlayerCircle]);
        expect(forGm.samples[0]?.explored ?? false).toBe(false);
      }, 90000);
    });
  });
});
