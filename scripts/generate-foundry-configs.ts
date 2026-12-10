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
 * Each config is checked against the quicksilvervtt-lite config schema, because
 * lite stops the boot on a config that does not match. The pinned copy is
 * test/foundry-configs/foundry-config.schema.json (scripts/fetch-lite-schema.sh
 * updates it). LITE_SCHEMA=<path> names another schema file, for example the
 * one from the image under test.
 *
 * Usage:
 *   tsx scripts/generate-foundry-configs.ts [majors...]     # default: 12 13 14
 */

import * as fs from 'fs';
import * as path from 'path';
import Ajv2020, { type ValidateFunction } from 'ajv/dist/2020';

const REPO_DIR = path.join(__dirname, '..');
const CONFIG_DIR = path.join(REPO_DIR, 'test', 'foundry-configs');
const OUT_DIR = path.join(CONFIG_DIR, 'generated');
export const PINNED_SCHEMA = path.join(CONFIG_DIR, 'foundry-config.schema.json');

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

/** The schema file in use: LITE_SCHEMA when it is set, else the pinned copy. */
export function schemaPath(): string {
  return process.env.LITE_SCHEMA || PINNED_SCHEMA;
}

const validators = new Map<string, ValidateFunction>();

function validatorFor(file: string): ValidateFunction {
  const key = path.resolve(file);
  let validate = validators.get(key);
  if (validate) return validate;
  // Strict for the pinned copy, so the unit suite finds a schema that Ajv
  // does not fully read. A schema from an image can be newer than this code.
  const pinned = key === path.resolve(PINNED_SCHEMA);
  const ajv = new Ajv2020({ strict: pinned ? true : 'log', validateFormats: pinned, allErrors: true });
  ajv.addKeyword('x-schema-version');
  try {
    validate = ajv.compile(JSON.parse(fs.readFileSync(file, 'utf8')));
  } catch (err) {
    throw new Error(`Cannot use the lite config schema ${file}: ${(err as Error).message}`);
  }
  validators.set(key, validate);
  return validate;
}

/** Schema errors of `config`, one line each. An empty list means it matches. */
export function schemaErrors(config: unknown, file: string = schemaPath()): string[] {
  const validate = validatorFor(file);
  if (validate(config)) return [];
  return (validate.errors ?? []).map(e => {
    const allowed = Array.isArray(e.params?.allowedValues) ? `: ${e.params.allowedValues.join(', ')}` : '';
    return `${e.instancePath || '/'} ${e.message}${allowed}`;
  });
}

function assertMatchesSchema(config: unknown, name: string): void {
  const errors = schemaErrors(config);
  if (errors.length > 0) {
    throw new Error(`${name} does not match the lite config schema (${schemaPath()}):\n  ${errors.join('\n  ')}`);
  }
}

/** Write every variant for `major`, returning the generated file paths by id. */
export function generateForMajor(major: string): Record<string, string> {
  const basePath = path.join(CONFIG_DIR, `v${major}.json`);
  if (!fs.existsSync(basePath)) {
    throw new Error(`No base config for major ${major} at ${basePath}`);
  }
  const base = JSON.parse(fs.readFileSync(basePath, 'utf8'));
  assertMatchesSchema(base, `v${major}.json`);
  fs.mkdirSync(OUT_DIR, { recursive: true });

  const written: Record<string, string> = {};
  for (const variant of VARIANTS) {
    const config = JSON.parse(JSON.stringify(base));
    variant.apply(config, major);
    applyRelayOverride(config);
    assertMatchesSchema(config, `v${major}-${variant.id}.json`);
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
    let written: Record<string, string>;
    try {
      written = generateForMajor(major);
    } catch (err) {
      console.error(`ERROR: ${(err as Error).message}`);
      process.exit(1);
    }
    for (const [id, file] of Object.entries(written)) {
      console.log(`  v${major} ${id.padEnd(9)} -> ${path.relative(REPO_DIR, file)}`);
    }
  }
}
