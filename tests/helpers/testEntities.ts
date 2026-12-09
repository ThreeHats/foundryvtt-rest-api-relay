/**
 * Creates the world fixtures the suites share, under keys like
 * `Actor:primary`, and registers each one for the cleanup phase.
 *
 * The data comes from the world's own compendium where it can, so an actor
 * carries real system data and the system suites have something to exercise.
 * Where no compendium serves, a minimal document stands in.
 */

import { ApiRequestConfig, makeRequest, replaceVariables } from './apiRequest';
import { testVariables, setVariable } from './testVariables';
import { setGlobalVariable, getGlobalVariable } from './globalVariables';
import { captureExample } from './captureExample';
import { getClientId } from './multiVersion';
import { Capability, fetchCompendiumEntityData } from './compendiumData';

const CLEANUP_KEY = '_createdEntities';

const EXAMPLE_MACRO_COMMAND = `// Example macro that uses parameters
function myMacro(args) {
  const targetName = args.targetName || "Target";
  const damage = args.damage || 0;
  const effect = args.effect || "none";
  
  // Use the parameters
  console.log(\`Attacking \${targetName} for \${damage} \${effect} damage\`);
  
  // Return a value (can be any data type)
  return {
    success: true,
    damageDealt: damage,
    target: targetName
  };
}

// Don't forget to return the result of your function
return myMacro(args);`;

export interface EntitySpec {
  /** Names the fixture for getEntityUuid: 'primary', 'expendable'. */
  key: string;
  /** 'Actor', 'Item', 'JournalEntry'. */
  entityType: string;
  data?: Record<string, any>;
  /** Capture the POST /create call as a docs example. */
  captureForDocs?: boolean;
  /**
   * Capabilities the seeded entity must actually have (e.g. spells, features).
   * Passed to the compendium lookup, which scores candidates rather than
   * taking the first match.
   */
  requires?: Capability[];
}

export interface CreateEntitiesOptions {
  capturedExamples?: any[];
}

/** Stand-in for a type the compendium cannot serve. Carries no system data. */
function getMinimalEntityData(entityType: string): Record<string, any> {
  switch (entityType) {
    case 'Actor':
      return { name: `test-${entityType.toLowerCase()}`, type: 'base' };
    case 'Item':
      return { name: `test-${entityType.toLowerCase()}`, type: 'base' };
    case 'Macro':
      return { name: `test-${entityType.toLowerCase()}`, type: 'script', command: EXAMPLE_MACRO_COMMAND };
    default:
      return { name: `test-${entityType.toLowerCase()}` };
  }
}

async function getEntityData(version: string, entityType: string, requires?: Capability[]): Promise<Record<string, any>> {
  // Only actors and items carry system data worth taking from a compendium.
  if (entityType === 'Actor' || entityType === 'Item') {
    const compendiumData = await fetchCompendiumEntityData(version, entityType, { requires });
    if (compendiumData) {
      // The type varies by system, so later assertions read it back.
      setGlobalVariable(version, `${entityType.toLowerCase()}_compendium_type`, compendiumData.type);
      return compendiumData;
    }
  }
  return getMinimalEntityData(entityType);
}

function buildEntityKey(entityType: string, key: string): string {
  return `${entityType.toLowerCase()}_${key}_uuid`;
}

export function registerForCleanup(version: string, uuid: string): void {
  const existing = getGlobalVariable(version, CLEANUP_KEY, []) as string[];
  if (!existing.includes(uuid)) {
    existing.push(uuid);
    setGlobalVariable(version, CLEANUP_KEY, existing);
  }
}

export function getCleanupList(version: string): string[] {
  return getGlobalVariable(version, CLEANUP_KEY, []) as string[];
}

export function clearCleanupList(version: string): void {
  setGlobalVariable(version, CLEANUP_KEY, []);
}

export function getEntityUuid(version: string, entityType: string, key: string): string | undefined {
  const varKey = buildEntityKey(entityType, key);
  return getGlobalVariable(version, varKey);
}

/**
 * @example
 * await createTestEntities('13', [
 *   { key: 'primary', entityType: 'Actor', captureForDocs: true },
 *   { key: 'secondary', entityType: 'Actor' },
 *   { key: 'expendable', entityType: 'Actor' },
 * ], { capturedExamples });
 * 
 * // Later, retrieve with:
 * const uuid = getEntityUuid('13', 'Actor', 'primary');
 */
export async function createTestEntities(
  version: string,
  specs: EntitySpec[],
  options?: CreateEntitiesOptions
): Promise<Map<string, string>> {
  const results = new Map<string, string>();
  const clientId = getClientId(version);
  
  if (!clientId) {
    throw new Error(`No clientId found for version ${version}. Make sure session tests have run.`);
  }
  
  setVariable('clientId', clientId);
  
  for (const spec of specs) {
    const defaultData = await getEntityData(version, spec.entityType, spec.requires);
    const entityData = {
      ...defaultData,
      ...spec.data
    };
    
    const requestConfig: ApiRequestConfig = {
      url: {
        raw: '{{baseUrl}}/create',
        host: ['{{baseUrl}}'],
        path: ['create'],
        query: [
          { key: 'clientId', value: '{{clientId}}' }
        ]
      },
      method: 'POST',
      header: [
        { key: 'x-api-key', value: '{{apiKey}}', type: 'text' },
        { key: 'Content-Type', value: 'application/json', type: 'text' }
      ],
      body: {
        mode: 'raw',
        raw: JSON.stringify({
          entityType: spec.entityType,
          data: entityData
        }, null, 2)
      }
    };
    
    let response;
    
    if (spec.captureForDocs && options?.capturedExamples) {
      const captured = await captureExample(
        requestConfig,
        testVariables,
        '/create'
      );
      options.capturedExamples.push(captured);
      response = captured.response;
    } else {
      const resolvedConfig = replaceVariables(requestConfig, testVariables);
      const apiResponse = await makeRequest(resolvedConfig);
      response = {
        status: apiResponse.status,
        data: apiResponse.data
      };
    }
    
    if (response.status === 200 && response.data?.uuid) {
      const uuid = response.data.uuid;
      const varKey = buildEntityKey(spec.entityType, spec.key);

      setGlobalVariable(version, varKey, uuid);

      registerForCleanup(version, uuid);

      results.set(`${spec.entityType}:${spec.key}`, uuid);

      console.log(`  ✓ Created ${spec.entityType} '${spec.key}': ${uuid}`);
    } else {
      throw new Error(
        `Failed to create ${spec.entityType} '${spec.key}' for v${version}: ` +
        `HTTP ${response.status} — ${JSON.stringify(response.data)}`
      );
    }
  }
  
  return results;
}

export async function createTestEntity(
  version: string,
  entityType: string,
  key: string,
  options?: {
    data?: Record<string, any>;
    captureForDocs?: boolean;
    capturedExamples?: any[];
  }
): Promise<string | undefined> {
  const results = await createTestEntities(version, [{
    key,
    entityType,
    data: options?.data,
    captureForDocs: options?.captureForDocs
  }], {
    capturedExamples: options?.capturedExamples
  });
  
  return results.get(`${entityType}:${key}`);
}
