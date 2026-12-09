/**
 * Takes fixture data out of the world's own compendiums.
 *
 * A bare `type: 'base'` actor has no hit points, no initiative formula and no
 * spellbook, so every system suite would have nothing to act on. A compendium
 * document arrives with all of it, already valid for the system in play.
 */

import { ApiRequestConfig, makeRequest, replaceVariables } from './apiRequest';
import { testVariables, setVariable } from './testVariables';
import { getGlobalVariable } from './globalVariables';
import { getClientId } from './multiVersion';

const cache = new Map<string, Record<string, any> | null>();

export interface CompendiumFetchOptions {
  /** Overrides the system read from the global store. */
  systemId?: string;
  /** Substring of the pack id: 'monsters', 'heroes', 'spells'. */
  packFilter?: string;
  /** Substring of the entry name. Case-insensitive. */
  entryFilter?: string;
  /**
   * Capabilities the entity must actually have, e.g. ['spells', 'features'].
   *
   * Compendium packs are not uniform: the first character in dnd5e's heroes
   * pack can be a martial with no spellbook. Candidates are fetched and
   * scored, and the first one that satisfies every requirement wins.
   */
  requires?: Capability[];
}

export type Capability = 'spells' | 'features' | 'equipable' | 'charges';

/**
 * How to detect a capability on a fetched actor, per system. Add an entry when
 * a new system joins the suite; an unknown system skips scoring and keeps the
 * previous first-match behaviour.
 */
const CAPABILITY_PROBES: Record<string, Record<Capability, (items: any[]) => boolean>> = {
  dnd5e: {
    spells:    items => items.some(i => i.type === 'spell'),
    features:  items => items.some(i => i.type === 'feat'),
    equipable: items => items.some(i => i.system?.equipped !== undefined),
    charges:   items => items.some(i => Number(i.system?.uses?.max) > 0),
  },
};

/**
 * Actors to try first, per system. Capability scoring alone picks whichever
 * capable candidate the pack happens to list first, which differed by system
 * version (dnd5e 4.3.8 gave Zanna, 5.3.3 gave Akra), so a use-* difference
 * between majors could be the actor rather than the major. These names exist in
 * every dnd5e version the suite runs against; anything not found is skipped and
 * scoring proceeds as before.
 */
const PREFERRED_ACTORS: Record<string, string[]> = {
  dnd5e: ['Akra (Dragonborn Cleric)', 'Zanna (Gnome Wizard)'],
};

/** Preferred names first (in listed order), then everything else unchanged. */
function orderByPreference<T extends { name?: string }>(systemId: string, entries: T[]): T[] {
  const preferred = PREFERRED_ACTORS[systemId];
  if (!preferred?.length) return entries;
  const rank = (e: T) => {
    const i = preferred.indexOf(e?.name ?? '');
    return i === -1 ? preferred.length : i;
  };
  return [...entries].sort((a, b) => rank(a) - rank(b));
}

/** Which of `required` the fetched entity actually satisfies. */
function missingCapabilities(systemId: string, data: any, required: Capability[]): Capability[] {
  const probes = CAPABILITY_PROBES[systemId];
  if (!probes) return [];
  const items: any[] = Array.isArray(data?.items) ? data.items : [];
  return required.filter(cap => !probes[cap]?.(items));
}

/** Data ready for POST /create, or null when no pack can serve it. */
export async function fetchCompendiumEntityData(
  version: string,
  entityType: string,
  options?: CompendiumFetchOptions
): Promise<Record<string, any> | null> {
  const cacheKey = `${version}:${entityType}:${options?.packFilter || ''}:${options?.entryFilter || ''}:${(options?.requires ?? []).join(',')}`;
  if (cache.has(cacheKey)) {
    return cache.get(cacheKey) ?? null;
  }

  try {
    const systemId = options?.systemId || getGlobalVariable(version, 'systemId');
    if (!systemId) {
      console.warn(`  ⚠ No systemId for v${version}, skipping compendium lookup`);
      cache.set(cacheKey, null);
      return null;
    }

    const clientId = getClientId(version);
    if (!clientId) {
      console.warn(`  ⚠ No clientId for v${version}, skipping compendium lookup`);
      cache.set(cacheKey, null);
      return null;
    }

    setVariable('clientId', clientId);

    const structureConfig: ApiRequestConfig = {
      url: {
        raw: '{{baseUrl}}/structure',
        host: ['{{baseUrl}}'],
        path: ['structure'],
        query: [
          { key: 'clientId', value: '{{clientId}}' },
          { key: 'types', value: entityType }
        ]
      },
      method: 'GET',
      header: [
        { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
      ]
    };

    const resolvedStructure = replaceVariables(structureConfig, testVariables);
    const structureResponse = await makeRequest(resolvedStructure);

    // The payload nests one level: response.data.data.compendiumPacks.
    const structureData = structureResponse.data?.data || structureResponse.data;
    if (structureResponse.status !== 200 || !structureData?.compendiumPacks) {
      console.warn(`  ⚠ /structure call failed or no compendiumPacks for ${entityType} (status ${structureResponse.status})`);
      cache.set(cacheKey, null);
      return null;
    }

    const packs = structureData.compendiumPacks;

    const candidates: { uuid: string; name: string }[] = [];
    let targetEntry: { uuid: string; name: string } | null = null;

    for (const packKey of Object.keys(packs)) {
      const pack = packs[packKey];
      // System packs only, such as dnd5e.monsters.
      if (!pack.id?.startsWith(`${systemId}.`)) continue;
      if (!pack.entities || pack.entities.length === 0) continue;

      if (options?.packFilter && !pack.id.includes(options.packFilter)) continue;

      let entry = pack.entities[0];
      if (options?.entryFilter) {
        const filter = options.entryFilter.toLowerCase();
        const match = pack.entities.find((e: any) => e.name?.toLowerCase().includes(filter));
        if (!match) continue; // Try next pack
        entry = match;
      } else if (entityType === 'Actor') {
        // A vehicle has no abilities to roll, so it is the last resort.
        const charEntry = pack.entities.find((e: any) => e.type === 'character');
        const npcEntry = pack.entities.find((e: any) => e.type === 'npc');
        const nonVehicle = pack.entities.find((e: any) => e.type !== 'vehicle');
        entry = charEntry || npcEntry || nonVehicle || entry;

        // With requirements, keep every plausible candidate so the scoring pass
        // below can look past the first one.
        if (options?.requires?.length) {
          candidates.push(
            ...pack.entities
              .filter((e: any) => e.type === 'character' || e.type === 'npc')
              .map((e: any) => ({ uuid: `Compendium.${pack.id}.${e.id}`, name: e.name }))
          );
        }
      }

      targetEntry = {
        uuid: `Compendium.${pack.id}.${entry.id}`,
        name: entry.name
      };
      if (!options?.requires?.length) break;
    }

    if (!targetEntry) {
      const filterDesc = options?.packFilter ? ` (pack: ${options.packFilter})` : '';
      console.warn(`  ⚠ No ${systemId} compendium entries found for ${entityType}${filterDesc}`);
      cache.set(cacheKey, null);
      return null;
    }

    // With requirements, walk the candidates in preference order and keep the
    // first that carries everything the suites need.
    const fetchDoc = async (uuid: string): Promise<any | null> => {
      const cfg: ApiRequestConfig = {
        url: {
          raw: '{{baseUrl}}/get', host: ['{{baseUrl}}'], path: ['get'],
          query: [
            { key: 'clientId', value: '{{clientId}}' },
            { key: 'uuid', value: uuid },
          ],
        },
        method: 'GET',
        header: [{ key: 'x-api-key', value: '{{apiKey}}', type: 'text' }],
      };
      const res = await makeRequest(replaceVariables(cfg, testVariables));
      return res.status === 200 ? res.data?.data ?? null : null;
    };

    const required = options?.requires ?? [];
    if (required.length > 0) {
      const seen = new Set<string>();
      let best: { uuid: string; name: string; doc: any; missing: Capability[] } | null = null;
      const ordered = orderByPreference(systemId, [targetEntry, ...candidates]);
      targetEntry = null;
      for (const cand of ordered) {
        if (!cand || seen.has(cand.uuid)) continue;
        seen.add(cand.uuid);
        const doc = await fetchDoc(cand.uuid);
        if (!doc) continue;
        const missing = missingCapabilities(systemId, doc, required);
        if (missing.length === 0) {
          targetEntry = cand;
          console.log(`  ✓ ${cand.name} satisfies [${required.join(', ')}]`);
          break;
        }
        if (!best || missing.length < best.missing.length) {
          best = { ...cand, doc, missing };
        }
      }
      if (!targetEntry && best) {
        // Nothing satisfied everything: take the closest and say what is short,
        // so the resulting test failure names the real cause.
        targetEntry = { uuid: best.uuid, name: best.name };
        console.warn(
          `  ⚠ No ${systemId} actor satisfies [${required.join(', ')}]; ` +
          `best is "${best.name}" missing [${best.missing.join(', ')}]`
        );
      }
    }

    if (!targetEntry) {
      console.warn(`  ⚠ No ${systemId} ${entityType} candidate could be fetched`);
      cache.set(cacheKey, null);
      return null;
    }

    const getConfig: ApiRequestConfig = {
      url: {
        raw: '{{baseUrl}}/get',
        host: ['{{baseUrl}}'],
        path: ['get'],
        query: [
          { key: 'clientId', value: '{{clientId}}' },
          { key: 'uuid', value: targetEntry.uuid }
        ]
      },
      method: 'GET',
      header: [
        { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
      ]
    };

    const resolvedGet = replaceVariables(getConfig, testVariables);
    const getResponse = await makeRequest(resolvedGet);

    if (getResponse.status !== 200 || !getResponse.data?.data) {
      console.warn(`  ⚠ /get failed for compendium entry ${targetEntry.uuid} (status ${getResponse.status})`);
      cache.set(cacheKey, null);
      return null;
    }

    // Identity, position and ownership belong to the compendium copy.
    const entityData = { ...getResponse.data.data };
    delete entityData._id;
    delete entityData._stats;
    delete entityData.folder;
    delete entityData.sort;
    delete entityData.ownership;
    delete entityData.flags;

    // The `test-` prefix is what entitySweep matches on.
    entityData.name = `test-${(entityData.name || entityType).toLowerCase()}`;

    console.log(`  ✓ Fetched compendium data for ${entityType}: type="${entityData.type}" from ${targetEntry.uuid}`);

    cache.set(cacheKey, entityData);
    return entityData;
  } catch (error) {
    console.warn(`  ⚠ Compendium lookup failed for ${entityType}:`, error);
    cache.set(cacheKey, null);
    return null;
  }
}
