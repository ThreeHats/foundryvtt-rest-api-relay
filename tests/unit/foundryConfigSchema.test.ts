/**
 * quicksilvervtt-lite stops the boot on a config that does not match its
 * schema. These cases check each base config and each variant against the
 * pinned copy of that schema.
 */

import { describe, test, expect, afterEach } from '@jest/globals';
import crypto from 'crypto';
import fs from 'fs';
import os from 'os';
import path from 'path';
import { PINNED_SCHEMA, VARIANTS, generateForMajor, schemaErrors } from '../../scripts/generate-foundry-configs';

const CONFIG_DIR = path.join(__dirname, '..', '..', 'test', 'foundry-configs');
const MAJORS = ['11', '12', '13', '14'];

function baseConfig(major: string): any {
  return JSON.parse(fs.readFileSync(path.join(CONFIG_DIR, `v${major}.json`), 'utf8'));
}

describe('test configs against the lite config schema', () => {
  for (const major of MAJORS) {
    for (const variant of VARIANTS) {
      test(`v${major} ${variant.id} matches`, () => {
        const config = baseConfig(major);
        variant.apply(config, major);
        expect(schemaErrors(config, PINNED_SCHEMA)).toEqual([]);
      });
    }
  }

  test('a world id that is not a slug does not match', () => {
    const config = baseConfig('13');
    config.world.id = 'My World';
    expect(schemaErrors(config, PINNED_SCHEMA)).toEqual([expect.stringContaining('/world/id')]);
  });

  test('the pinned schema names its source and has the recorded checksum', () => {
    const source = fs.readFileSync(`${PINNED_SCHEMA}.source`, 'utf8');
    expect(source).toMatch(/^quicksilvervtt-lite (commit [0-9a-f]{40}|tag \S+)\nsha256 [0-9a-f]{64}\n$/);
    const sum = crypto.createHash('sha256').update(fs.readFileSync(PINNED_SCHEMA)).digest('hex');
    expect(source).toContain(`sha256 ${sum}\n`);
  });
});

describe('a schema from LITE_SCHEMA', () => {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'lite-schema-'));
  const savedEnv = process.env.LITE_SCHEMA;
  let count = 0;

  function schemaFile(schema: object): string {
    const file = path.join(tmp, `schema-${count++}.json`);
    fs.writeFileSync(file, JSON.stringify(schema));
    return file;
  }

  afterEach(() => {
    if (savedEnv === undefined) delete process.env.LITE_SCHEMA;
    else process.env.LITE_SCHEMA = savedEnv;
  });

  test('a keyword or a format that this code does not know is not an error', () => {
    const schema = JSON.parse(fs.readFileSync(PINNED_SCHEMA, 'utf8'));
    schema['x-later-keyword'] = true;
    schema.properties.laterField = { type: 'string', format: 'later-format' };
    const warn = jest.spyOn(console, 'warn').mockImplementation(() => {});
    try {
      expect(schemaErrors(baseConfig('13'), schemaFile(schema))).toEqual([]);
    } finally {
      warn.mockRestore();
    }
  });

  test('a file that is not a schema gives an error that names the file', () => {
    const file = schemaFile({ type: 'no-such-type' });
    expect(() => schemaErrors({}, file)).toThrow(file);
  });

  test('the generator refuses a config that does not match', () => {
    process.env.LITE_SCHEMA = schemaFile({ type: 'object', required: ['laterRequiredField'] });
    expect(() => generateForMajor('13')).toThrow(/v13\.json does not match the lite config schema[^]*laterRequiredField/);
  });
});
