/**
 * Read a stored fog-of-war image back out of a live Foundry world and sample it.
 *
 * `POST /fog/reveal` and `POST /fog/hide` paint the `explored` image of a
 * FogExploration document on an offscreen 2D canvas and store the result as a
 * base64 webp. The module unit tests replace that canvas, because jsdom cannot
 * encode webp and cannot decode an image, so nothing there proves a real
 * browser writes something Foundry reads as explored.
 *
 * Foundry's FogSamplerShader is the authority:
 *
 *     gl_FragColor = vec4(1.0, color.gb, 1.0) * step(0.15, color.r) * tintAlpha;
 *
 * A pixel counts as explored when its red channel is 0.15 or more. These
 * helpers decode the stored image inside a browser and report the red channel
 * at scene coordinates, so a test asserts on the same value the shader reads.
 */

import { execJs, js } from './executeJs';
import type { FoundryBrowserClient } from './foundryBrowser';
import { makeRequest, replaceVariables } from './apiRequest';
import { testVariables } from './testVariables';

/** Threshold from FogSamplerShader: red at or above this is explored. */
export const EXPLORED_THRESHOLD = 0.15;

/** One sampled point: where it was read, and how explored it is. */
export interface FogSample {
  /** Scene coordinates the caller asked about. */
  x: number;
  y: number;
  /** Pixel the scene coordinates map to in the stored image. */
  px: number;
  py: number;
  /** Red channel, 0 to 1, the channel the fog shader tests. */
  red: number;
  /** Whether the shader would draw this pixel as explored. */
  explored: boolean;
}

/** What one stored exploration image holds for a scene. */
export interface FogReadback {
  /** False when there is no FogExploration document to read. */
  stored: boolean;
  /** Media type of the stored data URI, e.g. `image/webp`. */
  mime?: string;
  /** Decoded image size in pixels. */
  width?: number;
  height?: number;
  /** Foundry v14 records the scene level on the document; earlier versions do not. */
  level?: string | null;
  documentId?: string | null;
  samples: FogSample[];
}

/**
 * Script that decodes `doc.explored` and samples it at scene coordinates.
 *
 * `docExpr` and `sceneExpr` are expressions the caller supplies, so the same
 * body serves a document loaded from the database and the document a client
 * currently holds in `canvas.fog.exploration`.
 *
 * Scene coordinates map through `scene.dimensions` the way the painter maps
 * them, then scale to the size the image decoded to, so a size difference
 * between writer and reader cannot move a sample point.
 */
function sampleScript(docExpr: string, sceneExpr: string, points: { x: number; y: number }[]): string {
  return `
    const points = ${js(points)};
    const scene = ${sceneExpr};
    if (!scene) throw new Error("No scene to sample fog against");
    const doc = ${docExpr};
    if (!doc || !doc.explored) return { stored: false, samples: [] };

    const src = String(doc.explored);
    const mime = src.slice(5, src.indexOf(";"));
    const img = await new Promise((resolve, reject) => {
      const el = new Image();
      el.onload = () => resolve(el);
      el.onerror = () => reject(new Error("the stored fog image did not decode"));
      el.src = src;
    });

    const surface = document.createElement("canvas");
    surface.width = img.naturalWidth || img.width;
    surface.height = img.naturalHeight || img.height;
    const ctx = surface.getContext("2d");
    ctx.drawImage(img, 0, 0);

    const d = scene.dimensions;
    const clamp = (v, max) => Math.min(max - 1, Math.max(0, Math.round(v)));
    const samples = points.map(p => {
      const px = clamp((p.x - d.sceneX) / d.sceneWidth * surface.width, surface.width);
      const py = clamp((p.y - d.sceneY) / d.sceneHeight * surface.height, surface.height);
      const red = ctx.getImageData(px, py, 1, 1).data[0] / 255;
      return { x: p.x, y: p.y, px, py, red, explored: red >= ${EXPLORED_THRESHOLD} };
    });

    return {
      stored: true,
      mime,
      width: surface.width,
      height: surface.height,
      level: doc.level ?? null,
      documentId: doc.id ?? null,
      samples
    };
  `;
}

/**
 * Decode the fog image stored for `userId` on `sceneId` and sample it.
 * Runs in the relay-connected client through `POST /execute-js`.
 */
export async function sampleStoredFog(
  clientId: string,
  sceneId: string,
  userId: string,
  points: { x: number; y: number }[]
): Promise<FogReadback> {
  // Pass the documents, not their ids. On v12 and v13 FogExploration.load
  // reads `(scene || canvas.scene)?.id`, so a string id becomes null and the
  // call answers null for every scene. v14 accepts a scene id but still reads
  // `user.id`. This is the read path Foundry itself uses.
  const lookup = `
    const FogClass = foundry?.documents?.FogExploration
      ?? (typeof FogExploration !== "undefined" ? FogExploration : null);
    if (!FogClass) throw new Error("FogExploration is not available in this Foundry version");
    const targetScene = game.scenes.get(${js(sceneId)});
    if (!targetScene) throw new Error("Scene not found: " + ${js(sceneId)});
    const targetUser = game.users.get(${js(userId)});
    if (!targetUser) throw new Error("User not found: " + ${js(userId)});
    const stored = await FogClass.load({ scene: targetScene, user: targetUser });
  `;
  return execJs<FogReadback>(clientId, lookup + sampleScript('stored', `game.scenes.get(${js(sceneId)})`, points));
}

/**
 * Sample the exploration a browser client currently holds in
 * `canvas.fog.exploration`: what that client would draw right now, rather
 * than what the database stores.
 */
export async function sampleClientFog(
  client: FoundryBrowserClient,
  points: { x: number; y: number }[]
): Promise<FogReadback> {
  return client.evaluate<FogReadback>(sampleScript('canvas.fog.exploration', 'canvas.scene', points));
}

/** Scene id, geometry, and fog configuration of the viewed scene. */
export interface ViewedScene {
  id: string;
  name: string;
  sceneX: number;
  sceneY: number;
  sceneWidth: number;
  sceneHeight: number;
  /** Foundry v14 fog mode number, or null before v14. */
  fogMode: number | null;
  /** v14 `CONST.FOG_EXPLORATION_MODES`, or null before v14. */
  fogModes: Record<string, number> | null;
  /** v14 viewed level id, or null. */
  viewLevel: string | null;
}

/** Read the viewed scene's geometry and fog configuration. */
export async function readViewedScene(clientId: string): Promise<ViewedScene> {
  return execJs<ViewedScene>(clientId, `
    const scene = game.scenes?.viewed ?? canvas?.scene;
    if (!scene) throw new Error("No scene is being viewed");
    const d = scene.dimensions;
    return {
      id: scene.id,
      name: scene.name,
      sceneX: d.sceneX,
      sceneY: d.sceneY,
      sceneWidth: d.sceneWidth,
      sceneHeight: d.sceneHeight,
      fogMode: scene.fog?.mode ?? null,
      fogModes: CONST.FOG_EXPLORATION_MODES ?? null,
      viewLevel: scene._view ?? null
    };
  `);
}

/** Points of interest inside a scene rectangle, as fractions of its size. */
export function scenePoint(scene: ViewedScene, fx: number, fy: number): { x: number; y: number } {
  return {
    x: scene.sceneX + scene.sceneWidth * fx,
    y: scene.sceneY + scene.sceneHeight * fy,
  };
}

/** POST a fog action, such as `['fog', 'reveal']`, to the world behind `clientId`. */
export async function postFog(clientId: string, action: string[], body: Record<string, unknown>) {
  return makeRequest(replaceVariables({
    url: {
      raw: `{{baseUrl}}/${action.join('/')}`,
      host: ['{{baseUrl}}'],
      path: action,
      query: [{ key: 'clientId', value: clientId }],
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' },
    ],
    body: { mode: 'raw', raw: JSON.stringify(body) },
  }, testVariables));
}
