/**
 * Guards for hand-maintained lists that go stale silently: a scope the test
 * key never requests, a suite nobody registered. Run in the unit layer.
 */

import { describe, test, expect } from '@jest/globals';
import { ALL_SCOPES } from '../helpers/scopes';
import { TEST_ORDER } from '../helpers/testSequencer';
import * as fs from 'fs';
import * as path from 'path';

const SCOPES_GO = path.join(__dirname, '../../go-relay/internal/model/scopes.go');
const FRONTEND = path.join(__dirname, '../../frontend/src');
const EXAMPLES = path.join(__dirname, '../../docs/examples');
// eslint-disable-next-line @typescript-eslint/no-var-requires
const { sanitizeExampleForDocs } = require('../../scripts/shared/sanitize');

/** Scope-shaped quoted strings, e.g. 'entity:read'. */
const SCOPE_RE = /'([a-z][a-z0-9-]*:[a-z-]+|execute-js|search|dnd5e)'/g;

/** Scope constants, as identifier -> value. */
function scopeConstants(source: string): Map<string, string> {
  const out = new Map<string, string>();
  for (const m of source.matchAll(/^\s*(Scope\w+)\s*=\s*"([^"]+)"/gm)) {
    out.set(m[1], m[2]);
  }
  return out;
}

/** The values listed in a `var <name> = []string{ ... }` block. */
function scopeList(source: string, name: string, constants: Map<string, string>): string[] {
  const block = new RegExp(`var ${name} = \\[\\]string\\{([\\s\\S]*?)\\n\\}`).exec(source);
  if (!block) throw new Error(`could not find ${name} in scopes.go`);
  const values: string[] = [];
  for (const m of block[1].matchAll(/(Scope\w+)/g)) {
    const value = constants.get(m[1]);
    if (value) values.push(value);
  }
  return values;
}

/** The scopes ActionToScopeRequired maps its actions to. */
function actionMapScopes(source: string, constants: Map<string, string>): Set<string> {
  const block = /var ActionToScopeRequired = map\[string\]string\{([\s\S]*?)\n\}/.exec(source);
  if (!block) throw new Error('could not find ActionToScopeRequired in scopes.go');
  const out = new Set<string>();
  for (const m of block[1].matchAll(/(Scope\w+),/g)) {
    const value = constants.get(m[1]);
    if (value) out.add(value);
  }
  return out;
}

/** The scopes a named object/array literal lists, found by balanced delimiters. */
function scopesIn(file: string, literal: string): Set<string> {
  const name = path.basename(file);
  const source = fs.readFileSync(file, 'utf8');
  const at = source.indexOf(literal);
  if (at === -1) throw new Error(`could not find ${literal} in ${name}`);
  // Match the assignment, not the `[` in a type like Record<string, string[]>.
  const assign = /=\s*([[{])/.exec(source.slice(at));
  if (!assign) throw new Error(`could not find the ${literal} literal in ${name}`);

  const start = at + assign.index + assign[0].length - 1;
  const open = source[start];
  const close = open === '[' ? ']' : '}';
  let depth = 0;
  for (let i = start; i < source.length; i++) {
    if (source[i] === open) depth++;
    else if (source[i] === close && --depth === 0) {
      const block = source.slice(start, i + 1);
      return new Set([...block.matchAll(SCOPE_RE)].map(m => m[1]));
    }
  }
  throw new Error(`unterminated ${literal} literal in ${name}`);
}

describe('scope list parity with the relay', () => {
  const source = fs.readFileSync(SCOPES_GO, 'utf8');
  const constants = scopeConstants(source);

  test("the test key requests exactly the relay's AllScopes", () => {
    const relayScopes = scopeList(source, 'AllScopes', constants);
    expect(relayScopes.length).toBeGreaterThan(20); // the parse found a real list

    const missing = relayScopes.filter(s => !ALL_SCOPES.includes(s));
    const extra = ALL_SCOPES.filter(s => !relayScopes.includes(s));

    expect({ missing, extra }).toEqual({ missing: [], extra: [] });
  });

  test('every scope the action map requires is a real scope', () => {
    const relayScopes = scopeList(source, 'AllScopes', constants);
    const unknown = [...actionMapScopes(source, constants)].filter(s => !relayScopes.includes(s));
    expect(unknown).toEqual([]);
  });
});

describe('frontend scope lists include every relay scope', () => {
  const source = fs.readFileSync(SCOPES_GO, 'utf8');
  const constants = scopeConstants(source);
  const relayScopes = scopeList(source, 'AllScopes', constants);

  test.each([
    ['lib/scopeDescriptions.ts', 'scopeDescriptions'],
    ['lib/scopeDescriptions.ts', 'scopeGroups'],
  ])('%s %s covers AllScopes', (file, literal) => {
    const listed = scopesIn(path.join(FRONTEND, file), literal);
    expect(relayScopes.filter(s => !listed.has(s))).toEqual([]);
  });

  test('ALL_SCOPES covers every scope the action map requires', () => {
    // ALL_SCOPES mirrors ActionToScopeRequired rather than AllScopes, so a
    // scope no remote-request action uses (events:subscribe, …) does not belong
    // there. The dnd5e and effects actions joined the map when the batch and
    // WebSocket transports gained full action coverage, so those scopes do.
    const file = path.join(FRONTEND, 'lib/scopeDescriptions.ts');
    const listed = scopesIn(file, 'ALL_SCOPES');
    const missing = [...actionMapScopes(source, constants)].filter(s => !listed.has(s));
    expect(missing).toEqual([]);
  });
});

describe('every integration test file is registered to run', () => {
  // TEST_ORDER only warns about listed names with no file; a file nobody
  // listed is silently never run.
  test('TEST_ORDER covers tests/integration', () => {
    const listed = new Set(TEST_ORDER);

    const found: string[] = [];
    const walk = (dir: string) => {
      for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
        const full = path.join(dir, entry.name);
        if (entry.isDirectory()) walk(full);
        else if (entry.name.endsWith('.test.ts')) found.push(entry.name);
      }
    };
    walk(path.join(__dirname, '../integration'));

    const unregistered = found.filter(f => !listed.has(f));
    expect(unregistered).toEqual([]);
  });
});

/**
 * The committed examples must not change when the suite runs again with no code
 * change. Proving that takes two harness runs, which no unit test can do, but
 * most of the ways the property breaks show up here in a second: a capture holds
 * a value the sanitizer knows how to canonicalize, and did not.
 *
 * The check is a fixed point. Sanitizing a committed example must return it
 * unchanged, which is also what updateDocsWithExamples relies on when it runs
 * the sanitizer again over these files. A failure means one of two things:
 *   - the sanitizer gained a rule and the captures predate it. Re-capture with
 *     scripts/test-matrix.sh.
 *   - an example was edited by hand into a shape a run would not produce.
 *
 * What it cannot see is a per-run value with no rule yet, a count that depends
 * on prior traffic, an id in a shape nothing matches. Those still need the two
 * runs and a diff.
 */
describe('captured examples stay canonical', () => {
  function exampleFiles(dir: string): string[] {
    const out: string[] = [];
    for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) out.push(...exampleFiles(full));
      // _cell.json records the build that filled the cell; it is not a capture.
      else if (entry.name.endsWith('.json') && entry.name !== '_cell.json') out.push(full);
    }
    return out;
  }

  /** Every value in a capture, with the path that reaches it. */
  function* values(node: unknown, at = ''): Generator<[string, unknown]> {
    if (Array.isArray(node)) {
      for (let i = 0; i < node.length; i++) yield* values(node[i], `${at}[${i}]`);
    } else if (node && typeof node === 'object') {
      for (const [k, v] of Object.entries(node)) yield* values(v, `${at}.${k}`);
    } else {
      yield [at, node];
    }
  }

  test('sanitizing a committed example returns it unchanged', () => {
    const files = exampleFiles(EXAMPLES);
    expect(files.length).toBeGreaterThan(50); // the walk found the real set

    const changed = files.filter((file) => {
      const captured = JSON.parse(fs.readFileSync(file, 'utf8'));
      const sanitized = Array.isArray(captured)
        ? captured.map(sanitizeExampleForDocs)
        : sanitizeExampleForDocs(captured);
      return JSON.stringify(sanitized) !== JSON.stringify(captured);
    }).map((file) => path.relative(EXAMPLES, file));

    expect(changed).toEqual([]);
  });

  /**
   * A wall-clock value that no rule canonicalizes.
   *
   * The timestamp rules read a key or a whole-value shape. A date split into
   * year/month/day fields matches neither, which is how a calendar module's
   * current date, seeded from the host clock, drifted through the captures
   * unseen until two runs landed either side of midnight.
   *
   * Every canonical instant anchors to 2025-01-01, so a modern year, or an
   * epoch value away from that anchor, is a real clock reading that got
   * through. A capture that legitimately holds such a number needs an
   * exclusion here, but the first thing to check is a missing sanitizer rule.
   */
  test('no example carries a wall-clock value', () => {
    const BASE_MS = 1735689600000;   // 2025-01-01T00:00:00Z
    const DAY_MS = 86400000;
    const inWindow = (ms: number) => ms >= BASE_MS && ms <= BASE_MS + DAY_MS;

    const leaks: string[] = [];
    for (const file of exampleFiles(EXAMPLES)) {
      const name = path.relative(EXAMPLES, file);
      for (const [at, value] of values(JSON.parse(fs.readFileSync(file, 'utf8')))) {
        if (typeof value === 'number' && Number.isInteger(value)) {
          if (value >= 2020 && value <= 2035 && value !== 2025) leaks.push(`${name} ${at} = ${value}`);
          if (value >= 1e12 && value < 1e14 && !inWindow(value)) leaks.push(`${name} ${at} = ${value}`);
          if (value >= 1e9 && value < 1e11 && !inWindow(value * 1000)) leaks.push(`${name} ${at} = ${value}`);
        }
        // The dnd5e rules edition ("2014" or "2024") is not a clock value.
        if (typeof value === 'string' && !at.endsWith('.system.source.rules')) {
          for (const year of value.match(/\b20(?:2[0-9]|3[0-5])\b/g) ?? []) {
            if (year !== '2025') leaks.push(`${name} ${at} = "${year}"`);
          }
          // Epoch milliseconds inside a string: the code snippets are built
          // from the raw request, so an unanchored request-body timestamp can
          // reach them. A 13-digit number that starts with 1 is an instant
          // between 2001 and 2033.
          for (const ms of value.match(/(?<![0-9.])1\d{12}(?![0-9.])/g) ?? []) {
            if (!inWindow(Number(ms))) leaks.push(`${name} ${at} = "${ms}"`);
          }
        }
      }
    }
    expect(leaks).toEqual([]);
  });

  /**
   * A raw Foundry document id.
   *
   * canonicalizeDocumentIds finds ids by the key that holds them, so an id
   * under a key no rule names goes through untouched. `system.container` and
   * `flags.dnd5e.advancementOrigin` both did: they were stable only because
   * the ids belonged to a compendium pack, and one minted by a test would have
   * churned every run. Neither the fixed-point test nor the wall-clock test
   * could see them.
   *
   * Read only from a value that is a document reference and nothing else: one
   * id, or dot-separated segments (`Actor.<id>`, `<itemId>.<advancementId>`).
   * Prose, file paths and code snippets hold sixteen-character words of their
   * own, and every attempt to tell those from an id by shape has misfired.
   *
   * A word of exactly sixteen characters that is not an id needs a line in
   * NOT_AN_ID. The first thing to check is a key missing from ID_KEY.
   */
  test('no example carries a raw Foundry document id', () => {
    const NOT_AN_ID = new Set([
      'CompendiumEntity',  // a search result's resultType
      'defaultLevel0000',  // Foundry's own sentinel level
    ]);
    const REFERENCE = /^[A-Za-z0-9]+(\.[A-Za-z0-9]+)*$/;
    const ID = /^[A-Za-z0-9]{16}$/;
    const PLACEHOLDER = /^EXAMPLEID\d{7}$/;

    const leaks: string[] = [];
    for (const file of exampleFiles(EXAMPLES)) {
      const name = path.relative(EXAMPLES, file);
      for (const [at, value] of values(JSON.parse(fs.readFileSync(file, 'utf8')))) {
        if (typeof value !== 'string' || !REFERENCE.test(value)) continue;
        for (const part of value.split('.')) {
          if (ID.test(part) && !PLACEHOLDER.test(part) && !NOT_AN_ID.has(part)) {
            leaks.push(`${name} ${at} = "${value}"`);
          }
        }
      }
    }
    expect(leaks).toEqual([]);
  });

  /**
   * Short module ids, numbered in order from one.
   *
   * A calendar mints one id per month, weekday and season: six to ten
   * lowercase hex characters. The sanitizer replaces each one with "e" and
   * seven digits, by first appearance. The ids in a committed example must
   * thus read e0000001, e0000002, and so on.
   *
   * A gap or a jump means one id was not replaced. A stand-in keeps the hex
   * shape, thus a real id can read as one. A calendar minted "e1948927". The
   * pass took it for its own, left it raw, and numbered the other 26 ids from
   * 1948928. The next run minted a different number and all 27 ids moved. No
   * other guard can see that. The 16-character rule above does not apply, and
   * the raw id looks exactly like a stand-in.
   *
   * A hex word under an id key that is not an id needs an exclusion here. The
   * first thing to check is a missing rule.
   */
  test('short module ids are numbered in order from one', () => {
    const ID_KEY = new RegExp(
      '^(_id|uuid|id|[a-z][A-Za-z0-9]*(Id|Uuid)' +
      '|scene|actor|token|user|author|combat|combatant|item|journal|macro|playlist|folder|parent' +
      '|container|lastModifiedBy|advancementOrigin' +
      ')$'
    );
    const SHORT_HEX = /^[0-9a-f]{6,10}$/;

    const leaks: string[] = [];
    for (const file of exampleFiles(EXAMPLES)) {
      const name = path.relative(EXAMPLES, file);
      const parsed = JSON.parse(fs.readFileSync(file, 'utf8'));
      const examples = Array.isArray(parsed) ? parsed : [parsed];
      examples.forEach((example, index) => {
        const seen = new Set<string>();
        const found: string[] = [];
        for (const [at, value] of values(example)) {
          if (typeof value !== 'string' || !SHORT_HEX.test(value)) continue;
          const key = at.split('.').pop() ?? '';
          if (!ID_KEY.test(key) || seen.has(value)) continue;
          seen.add(value);
          found.push(value);
        }
        found.forEach((id, n) => {
          const want = 'e' + String(n + 1).padStart(7, '0');
          if (id !== want) leaks.push(`${name}[${index}] ${id} should be ${want}`);
        });
      });
    }
    expect(leaks).toEqual([]);
  });
});
