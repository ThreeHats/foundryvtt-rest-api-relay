/**
 * Makes dice reproducible across runs.
 *
 * Every captured example that holds a roll result changed on each capture, so
 * docs/examples churned for reasons that had nothing to do with the API.
 * Foundry routes all dice through one overridable hook and ships a seedable
 * Mersenne Twister, so a seeded instance in that hook makes each world's rolls
 * repeat run to run:
 *
 *   v12  client/config.js:301   randomUniform: foundry.dice.MersenneTwister.random
 *   v13+ client/config.mjs:356  (same)
 *   dice/terms/dice.mjs:370     this.mapRandomFace(CONFIG.Dice.randomUniform())
 *
 * Two rules follow, and both have cost a debugging session:
 *
 * 1. A seeded generator is a deterministic *stream*, not a fixed value: the Nth
 *    draw is what repeats. Keep the number of draws per world unconditional.
 *    One extra draw (a timing-dependent retry, a branch that rolls only on
 *    dnd5e 5.x) moves every roll after it in that world.
 *
 * 2. Compare only runs of the same shape. A one-cell run and a 12/13/14 run
 *    draw a different number of times before they reach the same test, so the
 *    same seed gives different values. A capture diff between them is noise.
 *
 * This does not make document ids stable: Foundry mints those with
 * crypto.getRandomValues, which cannot be seeded. The sanitizer canonicalizes
 * them instead.
 */

import { execJs } from './executeJs';

/** Fixed so a rerun reproduces the previous run's rolls. Any constant works. */
export const DICE_SEED = 20260805;

/**
 * Point CONFIG.Dice.randomUniform at a seeded Mersenne Twister in one client's
 * world. Returns the first draw so a caller can assert the hook took effect.
 *
 * Avoids globalThis/Function/eval: the relay rejects scripts containing them.
 */
export async function seedDice(clientId: string, seed = DICE_SEED): Promise<number | null> {
  const script = `
    const mt = new foundry.dice.MersenneTwister(${seed});
    CONFIG.Dice.randomUniform = () => mt.random();
    return CONFIG.Dice.randomUniform();
  `;

  try {
    const value = await execJs(clientId, script);
    return typeof value === 'number' ? value : null;
  } catch {
    return null;
  }
}
