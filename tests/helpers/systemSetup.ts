/**
 * Arms the test actor for the system suites.
 *
 * A dnd5e use-spell test needs an actor that holds a spell, and a charges test
 * needs one that holds something with charges. Each system says here where to
 * find them; a system with no entry runs no system suites.
 */

import { ApiRequestConfig, makeRequest, replaceVariables } from './apiRequest';
import { testVariables, setVariable } from './testVariables';
import { getGlobalVariable, setGlobalVariable } from './globalVariables';
import { getClientId } from './multiVersion';
import { fetchCompendiumEntityData } from './compendiumData';
import { registerForCleanup } from './testEntities';

export interface SystemTestConfig {
  /** 'dnd5e', 'pf2e'. */
  id: string;

  compendiumPacks: {
    actors?: string;
    spells?: string;
    consumables?: string;
  };

  /** The spell name given to the actor, or null when none could be. */
  giveSpell: (version: string, actorUuid: string) => Promise<string | null>;

  /** The consumable given to the actor, or null when none could be. */
  giveConsumable: (version: string, actorUuid: string) => Promise<{ name: string; maxCharges: number } | null>;
}

/**
 * Move a compendium item onto an actor.
 *
 * /give works between world documents, so the compendium entry becomes a world
 * item first. The world item stays behind for the sweep to remove.
 */
async function giveCompendiumItemToActor(
  version: string,
  actorUuid: string,
  entityType: string,
  options: { packFilter?: string; entryFilter?: string }
): Promise<{ uuid: string; name: string; data: Record<string, any> } | null> {
  const clientId = getClientId(version);
  if (!clientId) return null;

  setVariable('clientId', clientId);

  const itemData = await fetchCompendiumEntityData(version, entityType, options);
  if (!itemData) return null;

  const createConfig: ApiRequestConfig = {
    url: {
      raw: '{{baseUrl}}/create',
      host: ['{{baseUrl}}'],
      path: ['create'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' }
    ],
    body: {
      mode: 'raw',
      raw: JSON.stringify({ entityType: 'Item', data: itemData })
    }
  };

  const createResolved = replaceVariables(createConfig, testVariables);
  const createResponse = await makeRequest(createResolved);

  if (createResponse.status !== 200 || !createResponse.data?.uuid) {
    console.warn(`  ⚠ Failed to create world item from compendium: ${createResponse.status}`);
    return null;
  }

  const itemUuid = createResponse.data.uuid;
  registerForCleanup(version, itemUuid);

  const giveConfig: ApiRequestConfig = {
    url: {
      raw: '{{baseUrl}}/give',
      host: ['{{baseUrl}}'],
      path: ['give'],
      query: [{ key: 'clientId', value: '{{clientId}}' }]
    },
    method: 'POST',
    header: [
      { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
      { key: 'Content-Type', value: 'application/json', type: 'text' }
    ],
    body: {
      mode: 'raw',
      raw: JSON.stringify({
        toUuid: actorUuid,
        itemUuid: itemUuid,
        quantity: 1
      })
    }
  };

  const giveResolved = replaceVariables(giveConfig, testVariables);
  const giveResponse = await makeRequest(giveResolved);

  if (giveResponse.status !== 200 || !giveResponse.data?.success) {
    console.warn(`  ⚠ Failed to give item to actor: ${giveResponse.status} - ${JSON.stringify(giveResponse.data)}`);
    return null;
  }

  console.log(`  ✓ Gave "${itemData.name}" to actor`);
  return { uuid: itemUuid, name: itemData.name, data: itemData };
}

const dnd5eConfig: SystemTestConfig = {
  id: 'dnd5e',
  compendiumPacks: {
    actors: 'heroes',
    spells: 'spells',
    consumables: 'items',
  },

  giveSpell: async (version, actorUuid) => {
    const result = await giveCompendiumItemToActor(version, actorUuid, 'Item', {
      packFilter: 'spells',
    });
    if (!result) return null;

    setGlobalVariable(version, 'dnd5e_test_spell_name', result.name);
    return result.name;
  },

  giveConsumable: async (version, actorUuid) => {
    const result = await giveCompendiumItemToActor(version, actorUuid, 'Item', {
      packFilter: 'items',
      entryFilter: 'potion',
    });
    if (!result) return null;

    const maxCharges = parseInt(result.data.system?.uses?.max) || 1;
    setGlobalVariable(version, 'dnd5e_test_consumable_name', result.name);
    return { name: result.name, maxCharges };
  },
};

const SYSTEM_CONFIGS: Record<string, SystemTestConfig> = {
  dnd5e: dnd5eConfig,
};

export function getSystemConfig(systemId: string): SystemTestConfig | null {
  return SYSTEM_CONFIGS[systemId] || null;
}

/** Arm the version's actor, and report what it received. */
export async function setupSystemTestData(
  version: string,
  actorUuid: string
): Promise<{ spellName: string | null; consumableName: string | null }> {
  const systemId = getGlobalVariable(version, 'systemId');
  const config = systemId ? getSystemConfig(systemId) : null;

  if (!config) {
    return { spellName: null, consumableName: null };
  }

  console.log(`  Setting up ${config.id}-specific test data...`);

  const spellName = await config.giveSpell(version, actorUuid);
  const consumableName = (await config.giveConsumable(version, actorUuid))?.name ?? null;

  return { spellName, consumableName };
}
