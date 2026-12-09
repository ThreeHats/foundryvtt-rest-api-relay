/**
 * @description The D&D 5e attack/use path through the real Midi-QoL workflow.
 * @endpoints POST /dnd5e/use-item
 *
 * The /dnd5e/use-* handler (module: src/ts/network/routers/dnd5e.ts) has a branch
 * that only runs when midi-qol is active in the world: it calls
 * `activity.use({ midiOptions: { fastForwardAttack, fastForwardDamage,
 * autoRollDamage:'always' } })`, waits on midi-qol's async attack→damage state
 * machine via the dnd5e.rollAttackV2 / dnd5e.rollDamageV2 hooks, and intercepts
 * ui.notifications.warn/error so a midi pre-roll failure (out of range, no target,
 * no slots, no ammo) surfaces as the endpoint error instead of a generic message.
 * That branch never runs in the rest of the suite, so this suite drives the real
 * stack. Each foundry-configs/vNN.json pins a midi-qol and dae build for its
 * Foundry version, with socketlib and lib-wrapper.
 *
 * midi-qol is configured for headless, fully-automated GM workflows at world
 * provisioning time (vNN.json settings → midi-qol.ConfigSettings: gmAutoAttack,
 * autoRollDamage:'always', autoFastForward:'all', etc.). It cannot be configured
 * at runtime, because the relay's execute-js guard forbids game.settings.set.
 */

import { describe, test, expect, beforeAll } from '@jest/globals';
import { Method } from 'axios';
import { requirePrecondition, recordSkip } from '../../helpers/skips';
import { ApiRequestConfig, makeRequest, replaceVariables } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { execJs } from '../../helpers/executeJs';
import { forEachVersionWithSystem } from '../../helpers/multiVersion';
import { getEntityUuid } from '../../helpers/testEntities';

const apiHeaders = [
  { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
  { key: 'Content-Type', value: 'application/json', type: 'text' },
];

function req(method: Method, pathParts: string[], body?: any): ApiRequestConfig {
  return {
    url: {
      raw: `{{baseUrl}}/${pathParts.join('/')}`,
      host: ['{{baseUrl}}'],
      path: pathParts,
      query: [{ key: 'clientId', value: '{{clientId}}' }],
    },
    method,
    header: apiHeaders,
    ...(body !== undefined ? { body: { mode: 'raw', raw: JSON.stringify(body) } } : {}),
  };
}

async function call(method: Method, pathParts: string[], body?: any) {
  return makeRequest(replaceVariables(req(method, pathParts, body), testVariables));
}

const MIDI_ACTIVE = `return { active: !!game.modules.get('midi-qol')?.active };`;

// Ensure the primary actor has a weapon whose Activity is an attack (real numeric
// attack + damage). Prefer one it already carries; otherwise import a common melee
// weapon (which ships an attack Activity) from any Item compendium.
const ENSURE_WEAPON = (actorUuid: string) => `
  const actor = await fromUuid(${JSON.stringify(actorUuid)});
  if (!actor) return null;
  const attackOf = (it) => [...(it.system?.activities?.values?.() ?? [])].find(a => a.type === 'attack');
  const hasAttack = (it) => it.type === 'weapon' && !!attackOf(it);
  let weapon = actor.items.find(hasAttack);
  if (!weapon) {
    for (const pack of game.packs.filter(p => p.documentName === 'Item')) {
      let index;
      try { index = await pack.getIndex(); } catch (e) { continue; }
      const entry = index.find(e => /^(dagger|club|mace|shortsword|longsword|handaxe|quarterstaff)$/i.test(e.name));
      if (!entry) continue;
      const src = (await pack.getDocument(entry._id)).toObject();
      if (src.type !== 'weapon') continue;
      delete src._id;
      const [created] = await actor.createEmbeddedDocuments('Item', [src]);
      if (hasAttack(created)) { weapon = created; break; }
      await created.delete();
    }
  }
  if (!weapon) return null;
  return { name: weapon.name, uuid: weapon.uuid };
`;

// Stage an out-of-range attack on a dedicated, oversized gridded scene: an attacker
// token (primary actor) at one end and a target token (secondary actor) ~670 ft
// away, beyond any personal weapon's range, with the attacker controlled so
// midi's workflow resolves a single, known attacking token. A purpose-built scene
// (not the default one) guarantees the distance is real and unclamped and that no
// walls interfere. Returns the target token uuid for the endpoint. midi's checkRange
// ("longFail", enabled via optionalRulesEnabled) then aborts the attack pre-roll and
// warns "target is N away and your range is only M", exercising the notification
// capture in the handler.
const STAGE_OUT_OF_RANGE = (actorUuid: string, targetActorUuid: string) => `
  const actor = await fromUuid(${JSON.stringify(actorUuid)});
  const targetActor = await fromUuid(${JSON.stringify(targetActorUuid)});
  if (!actor || !targetActor) return { ok: false, error: 'missing actor/target' };
  let scene = game.scenes.getName('Midi Range Test');
  if (!scene) {
    scene = await Scene.create({
      name: 'Midi Range Test', width: 14000, height: 1000, padding: 0,
      grid: { type: 1, size: 100, distance: 5, units: 'ft' },
    });
  }
  if (!scene.active) await scene.activate();
  for (let i = 0; i < 100 && !(canvas?.ready && canvas.scene?.id === scene.id); i++) await new Promise(r => setTimeout(r, 100));
  if (scene.tokens.size) await scene.deleteEmbeddedDocuments('Token', scene.tokens.map(t => t.id));
  const place = async (a, x, y) => {
    const td = await a.getTokenDocument({ x, y, disposition: 0 });
    const [c] = await scene.createEmbeddedDocuments('Token', [td.toObject()]);
    return c;
  };
  const attacker = await place(actor, 100, 400);        // ~670 ft from the target
  const target = await place(targetActor, 13500, 400);
  for (let i = 0; i < 50 && !canvas.tokens?.get(target.id); i++) await new Promise(r => setTimeout(r, 100));
  if (canvas?.tokens) { canvas.tokens.releaseAll(); canvas.tokens.get(attacker.id)?.control({ releaseOthers: true }); }
  return { ok: true, targetUuid: target.uuid, attackerId: attacker.id, targetId: target.id };
`;

const midiActive: Record<string, boolean> = {};
const weaponName: Record<string, string | null> = {};

describe('Dnd5e Midi-QoL', () => {
  forEachVersionWithSystem('dnd5e', (version, getClientId) => {
    // midi-qol is heavy (socketlib + lib-wrapper + dae boot alongside it) and this
    // world also carries Simple Calendar, so the cold world/session load runs
    // well past the usual budget.
    beforeAll(async () => {
      setVariable('clientId', getClientId());

      const { active } = await execJs(getClientId(), MIDI_ACTIVE);
      midiActive[version] = !!active;
      if (!active) return;

      const actorUuid = getEntityUuid(version, 'Actor', 'primary');
      if (!actorUuid) throw new Error(`No primary actor for v${version}`);
      const weapon = await execJs(getClientId(), ENSURE_WEAPON(actorUuid));
      weaponName[version] = weapon?.name ?? null;
      console.log(`  [midi v${version}] active=true, weapon=${weapon?.name ?? 'none'}`);
    }, 600000);

    // Two different reasons midi can be absent, and they must not look alike.
    // The midi-off variant disables it deliberately, so a recorded skip is the
    // honest result. Otherwise every config pins a midi build matching its
    // Foundry version, so absence means the world was built wrong: fail loudly
    // rather than returning, which Jest would score as a pass.
    const midiDisabledByVariant = process.env.TEST_VARIANT === 'midi-off';
    const onMidi = (name: string, fn: () => Promise<void>, timeout?: number) =>
      test(name, async () => {
        if (midiDisabledByVariant) {
          recordSkip(`midi-qol (v${version})`, name,
            'TEST_VARIANT=midi-off — this run exercises the plain dnd5e path');
          return;
        }
        requirePrecondition(
          midiActive[version],
          `midi-qol active on v${version} (check the version's foundry-config modules and moduleConfiguration)`
        );
        setVariable('clientId', getClientId());
        await fn();
      }, timeout);

    describe(`/dnd5e/use-item via midi-qol (v${version})`, () => {
      onMidi('drives a real attack→damage workflow and returns numeric rolls', async () => {
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        expect(actorUuid).toBeTruthy();
        expect(weaponName[version]).toBeTruthy();

        const resp = await call('POST', ['dnd5e', 'use-item'], {
          actorUuid,
          abilityName: weaponName[version],
        });

        expect(resp.status).toBe(200);
        expect(resp.data.data).toHaveProperty('ability', weaponName[version]);

        // The midi branch captures the attack roll from midi-qol's workflow
        // (dnd5e.rollAttackV2) and surfaces it as `roll`.
        expect(resp.data.data).toHaveProperty('roll');
        expect(typeof resp.data.data.roll.total).toBe('number');

        // And a damage roll (dnd5e.rollDamageV2). This is the decisive proof the
        // MIDI branch ran the full workflow rather than the non-midi fallback: the
        // fallback only calls rollAttack and never produces damageRolls, whereas
        // the midi branch's autoRollDamage:'always' rolls damage unconditionally.
        expect(resp.data.data).toHaveProperty('damageRolls');
        expect(Array.isArray(resp.data.data.damageRolls)).toBe(true);
        expect(resp.data.data.damageRolls.length).toBeGreaterThan(0);
        expect(typeof resp.data.data.damageRolls[0].total).toBe('number');
      }, 120000);

      onMidi('surfaces a midi pre-roll failure as the endpoint error', async () => {
        const actorUuid = getEntityUuid(version, 'Actor', 'primary');
        const targetActorUuid = getEntityUuid(version, 'Actor', 'secondary');
        expect(actorUuid).toBeTruthy();
        expect(targetActorUuid).toBeTruthy();

        const staged = await execJs(getClientId(), STAGE_OUT_OF_RANGE(actorUuid!, targetActorUuid!));
        expect(staged.ok).toBe(true);

        try {
          const resp = await call('POST', ['dnd5e', 'use-item'], {
            actorUuid,
            abilityName: weaponName[version],
            targetUuid: staged.targetUuid,
          });

          // midi's checkRange warned (target out of range) and aborted the pre-roll;
          // the handler surfaces that captured midi warning, not a generic "Action
          // could not be performed" / "Attack roll did not complete".
          expect(resp.status).toBe(400);
          expect(typeof resp.data.error).toBe('string');
          expect(resp.data.error.length).toBeGreaterThan(0);
          // midi's range/targeting pre-roll rejection ("... target is N away and your
          // range is only M", or a walls-block variant), a captured midi warning,
          // never the handler's generic fallback strings.
          expect(resp.data.error).toMatch(/range|reach|blocked|wall|too far|out of/i);
          expect(resp.data.error).not.toMatch(/^(Action could not be performed|Attack roll did not complete)$/);
        } finally {
          await call('DELETE', ['targets']);
        }
      }, 60000);
    });
  });
});
