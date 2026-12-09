/**
 * Runs one suite body once per configured Foundry version.
 *
 * Each version is a separate world behind its own clientId. The resolution is
 * deliberately strict: the relay resolves a blank clientId to the only
 * connected client, so an empty or stale id does not fail: it quietly sends
 * the request into another version's world and the suite passes on the wrong
 * data. Every path below therefore throws rather than return an empty id.
 */

import { getGlobalVariable } from './globalVariables';
import { recordSkip } from './skips';

const useExistingSession = process.env.USE_EXISTING_SESSION === 'true';

/** The versions in TEST_FOUNDRY_VERSIONS, or v13 alone. */
export function getConfiguredVersions(): string[] {
  const versions = (process.env.TEST_FOUNDRY_VERSIONS || '13')
    .split(',')
    .map(v => v.trim())
    .filter(v => v.length > 0);
  return versions;
}

/**
 * The clientId for one version, or a throw that names the version.
 *
 * A missing clientId must stop the version's suites. Without it, they could run
 * against another version's world.
 */
function requireClientId(version: string): string {
  if (useExistingSession) {
    const envClientId = process.env[`TEST_CLIENT_ID_V${version}`];
    if (envClientId) {
      return envClientId;
    }
    throw new Error(
      `USE_EXISTING_SESSION=true but TEST_CLIENT_ID_V${version} is not set — ` +
      `refusing to run v${version} suites without an explicit clientId.`
    );
  }

  // setup.ts compares the stored ids against GET /clients before each file
  // and marks the dead ones.
  const stale = getGlobalVariable(version, 'clientIdStale');
  if (stale) {
    throw new Error(
      `Stale clientId for Foundry v${version}: ${stale}. ` +
      `The v${version} session likely died mid-run — failing fast instead of cross-firing into another world.`
    );
  }

  if (getGlobalVariable(version, 'sessionReady') !== true) {
    throw new Error(
      `No live session for Foundry v${version}: /start-session never succeeded for this version ` +
      `(see session-endpoints failures above). Failing fast instead of running with an empty/stale clientId.`
    );
  }

  const clientId = getGlobalVariable(version, 'clientId');
  if (!clientId) {
    throw new Error(
      `Session for Foundry v${version} was marked ready but no clientId was stored — ` +
      `this should not happen; check session-endpoints.test.ts.`
    );
  }
  return clientId;
}

/**
 * Leniently resolve the clientId for a version (empty string when absent).
 * For cleanup suites only: they should skip gracefully when a session never
 * started, instead of piling collateral failures on top of the session one.
 */
export function tryGetClientId(version: string): string {
  if (useExistingSession) {
    return process.env[`TEST_CLIENT_ID_V${version}`] || '';
  }
  if (getGlobalVariable(version, 'clientIdStale')) {
    return '';
  }
  return getGlobalVariable(version, 'clientId') || '';
}

/**
 * Which Foundry version a captured example came from, by whose clientId the
 * payload carries. Undefined for version-independent calls (account, auth).
 */
export function attributeVersion(payload: unknown): string | undefined {
  const blob = JSON.stringify(payload);
  for (const version of getConfiguredVersions()) {
    const clientId = tryGetClientId(version);
    if (clientId && blob.includes(clientId)) return version;
  }
  return undefined;
}

/**
 * Run the suite body once per configured version.
 *
 * @example
 * forEachVersion((version, getClientId) => {
 *   describe(`/roll (v${version})`, () => {
 *     test('returns the total and the dice that made it', async () => {
 *       const clientId = getClientId();
 *     });
 *   });
 * });
 */
export function forEachVersion(
  testFn: (version: string, getClientId: () => string) => void
): void {
  const versions = getConfiguredVersions();

  versions.forEach(version => {
    testFn(version, () => requireClientId(version));
  });
}

/** The clientId for `version`, or the first configured one. Throws, never empty. */
export function getClientId(version?: string): string {
  const targetVersion = version || getConfiguredVersions()[0];
  return requireClientId(targetVersion);
}

/** The system the world behind `version` runs, or an empty string. */
export function getSystemId(version?: string): string {
  const targetVersion = version || getConfiguredVersions()[0];

  if (useExistingSession) {
    const override = process.env[`TEST_SYSTEM_ID_V${targetVersion}`];
    if (override) {
      return override;
    }
    // No override: session-endpoints read the system from GET /clients and
    // stored it, the same as the headless flow does.
  }

  return getGlobalVariable(targetVersion, 'systemId') || '';
}

export function getVersionsWithSystem(systemId: string): string[] {
  const versions = getConfiguredVersions();
  return versions.filter(v => getSystemId(v) === systemId);
}

/**
 * The game systems that this run must have, from TEST_EXPECT_SYSTEMS (a comma
 * list). The Docker harness sets it, because it knows the world it starts.
 */
export function expectedSystems(): string[] {
  return (process.env.TEST_EXPECT_SYSTEMS || '')
    .split(',')
    .map(s => s.trim())
    .filter(s => s.length > 0);
}

/** Run the suite body once per version that runs `systemId`. */
export function forEachVersionWithSystem(
  systemId: string,
  testFn: (version: string, getClientId: () => string) => void
): void {
  const versions = getVersionsWithSystem(systemId);

  if (versions.length === 0 && expectedSystems().includes(systemId)) {
    // The harness started a world of this system. No version that reports it
    // means the system lookup is broken, and a skip would hide every suite of
    // the system behind a green run.
    describe(`${systemId} suites`, () => {
      test(`a connected client reports the ${systemId} system`, () => {
        throw new Error(
          `TEST_EXPECT_SYSTEMS names ${systemId}, but no configured version reports that system ` +
          `(versions: ${getConfiguredVersions().join(', ')}). The session suite stores the system of each ` +
          `world. Check GET /session and GET /clients for the systemId field.`
        );
      });
    });
    return;
  }

  if (versions.length === 0) {
    // Recorded, not returned: an early return would score the whole system's
    // suite as a pass and hide the largest gap the run can have.
    recordSkip(`${systemId} suites`, '(entire suite)',
      `no connected client reports the ${systemId} system`);
    describe.skip(`(No clients with ${systemId} system)`, () => {
      test('skipped', () => {});
    });
    return;
  }
  
  versions.forEach(version => {
    testFn(version, () => requireClientId(version));
  });
}
