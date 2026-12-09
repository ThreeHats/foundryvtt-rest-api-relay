/**
 * Derive world-config variants from the per-major configs.
 *
 * test/foundry-configs/v<major>.json is the source of truth for a major: which
 * system, which modules, and the tuning each was chosen against. A variant is a
 * transform of that file rather than a separate copy, so a change to the base
 * (a module bump, a new setting) reaches every variant without being applied by
 * hand three times.
 *
 * Variants are generated, not committed — test/foundry-configs/generated/ is
 * gitignored, and the scripts regenerate before every run.
 *
 * Usage:
 *   tsx scripts/generate-foundry-configs.ts [majors...]     # default: 12 13 14
 */

import * as fs from 'fs';
import * as path from 'path';

const REPO_DIR = path.join(__dirname, '..');
const CONFIG_DIR = path.join(REPO_DIR, 'test', 'foundry-configs');
const OUT_DIR = path.join(CONFIG_DIR, 'generated');

/** Modules that make up the midi-qol stack, including its hard dependencies. */
const MIDI_STACK = ['midi-qol', 'dae', 'lib-wrapper'];

export interface Variant {
  /** Suffix used in the generated filename and in TEST_VARIANT. */
  id: string;
  describe: string;
  apply: (config: any, major: string) => void;
}

export const VARIANTS: Variant[] = [
  {
    id: 'midi-on',
    describe: 'midi-qol active — the automation most dnd5e tables actually run',
    apply: () => { /* the base config is already the midi-on case */ },
  },
  {
    id: 'midi-off',
    describe: 'midi-qol disabled — the plain dnd5e path, which nothing else covers',
    apply: (config) => {
      const mc = config?.settings?.['core.moduleConfiguration'];
      // Left installed and only deactivated, so the sole difference from
      // midi-on is activation rather than what is present on disk.
      for (const id of MIDI_STACK) {
        if (mc && id in mc) mc[id] = false;
      }
      // midi's tuning block is meaningless with the module off, and leaving it
      // in would suggest the run was configured for automation it isn't using.
      delete config?.settings?.['midi-qol.ConfigSettings'];
    },
  },
];

export function variantIds(): string[] {
  return VARIANTS.map(v => v.id);
}

/**
 * Point the module at another relay.
 *
 * The base configs name the relay container (ws://relay:3010), which only
 * exists in the local Docker stack. A remote-relay run has no such container,
 * so scripts/test-staging.sh sets these two variables and the world boots
 * already paired: `clientId` and `pairedRelayUrl` are world settings, and the
 * module refuses to send a token to a URL the world did not pair against.
 * Both variables unset leaves the config as it is.
 */
function applyRelayOverride(config: any): void {
  const relayUrl = process.env.RELAY_WS_URL;
  const clientId = process.env.RELAY_CLIENT_ID;
  if (!relayUrl && !clientId) return;

  const settings = config?.settings;
  if (!settings) return;
  if (relayUrl) {
    settings['foundry-rest-api.wsRelayUrl'] = relayUrl;
    settings['foundry-rest-api.pairedRelayUrl'] = relayUrl;
  }
  if (clientId) {
    settings['foundry-rest-api.clientId'] = clientId;
  }
}

/** Write every variant for `major`, returning the generated file paths by id. */
export function generateForMajor(major: string): Record<string, string> {
  const basePath = path.join(CONFIG_DIR, `v${major}.json`);
  if (!fs.existsSync(basePath)) {
    throw new Error(`No base config for major ${major} at ${basePath}`);
  }
  const base = JSON.parse(fs.readFileSync(basePath, 'utf8'));
  fs.mkdirSync(OUT_DIR, { recursive: true });

  const written: Record<string, string> = {};
  for (const variant of VARIANTS) {
    const config = JSON.parse(JSON.stringify(base));
    variant.apply(config, major);
    applyRelayOverride(config);
    const out = path.join(OUT_DIR, `v${major}-${variant.id}.json`);
    fs.writeFileSync(out, JSON.stringify(config, null, 2) + '\n');
    written[variant.id] = out;
  }
  return written;
}

if (require.main === module) {
  const majors = process.argv.slice(2);
  const targets = majors.length > 0 ? majors : ['12', '13', '14'];
  for (const major of targets) {
    const written = generateForMajor(major);
    for (const [id, file] of Object.entries(written)) {
      console.log(`  v${major} ${id.padEnd(9)} -> ${path.relative(REPO_DIR, file)}`);
    }
  }
}
