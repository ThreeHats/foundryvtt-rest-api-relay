/**
 * Compare captured example cells against each other.
 *
 * The matrix writes one cell per (variant, version) under
 * docs/examples/matrix/. This compares them: across Foundry generations
 * within a loadout, and across loadouts within a generation.
 *
 * Field paths are normalized first, so array position and document ids don't
 * register as differences.
 *
 * Usage:
 *   tsx scripts/diff-matrix.ts                 # every comparison, summary
 *   tsx scripts/diff-matrix.ts --detail        # list every differing path
 *   tsx scripts/diff-matrix.ts --endpoint /roll
 */

import * as fs from 'fs';
import * as path from 'path';
import { CELL_META_FILE, readCellBuild } from './shared/cellBuild';

const MATRIX_DIR = path.join(__dirname, '..', 'docs', 'examples', 'matrix');

type Example = Record<string, any>;
type Cell = Map<string, Example>; // "METHOD endpoint" -> example

const args = process.argv.slice(2);
const DETAIL = args.includes('--detail');
const ENDPOINT_FILTER = (() => {
  const i = args.indexOf('--endpoint');
  return i >= 0 ? args[i + 1] : undefined;
})();

function readCell(dir: string): Cell {
  const cell: Cell = new Map();
  if (!fs.existsSync(dir)) return cell;
  // _cell.json records the cell's Foundry build; it holds no examples.
  for (const file of fs.readdirSync(dir).filter(f => f.endsWith('.json') && f !== CELL_META_FILE)) {
    let parsed: any;
    try {
      parsed = JSON.parse(fs.readFileSync(path.join(dir, file), 'utf8'));
    } catch {
      continue;
    }
    for (const example of Array.isArray(parsed) ? parsed : [parsed]) {
      // WS captures key on messageType; REST ones on method+endpoint.
      const key = example.messageType
        ? `WS ${example.messageType}`
        : `${example.method} ${example.endpoint}`;
      if (!cell.has(key)) cell.set(key, example);
    }
  }
  return cell;
}

/**
 * Flatten to path -> value, with array indices collapsed to [] so a list of
 * three things compares against a list of two by shape rather than by length.
 */
function flatten(node: any, prefix = '', out = new Map<string, any>()): Map<string, any> {
  if (Array.isArray(node)) {
    for (const item of node) flatten(item, `${prefix}[]`, out);
  } else if (node && typeof node === 'object') {
    for (const [k, v] of Object.entries(node)) {
      flatten(v, prefix ? `${prefix}.${k}` : k, out);
    }
  } else {
    // Keep the first value seen at a path; collapsed arrays would otherwise
    // fight over the slot.
    if (!out.has(prefix)) out.set(prefix, node);
  }
  return out;
}

/** Only the response payload matters; request/codeExamples echo the caller. */
function payloadOf(example: Example): any {
  return example.response?.data ?? example.response ?? {};
}

interface Difference {
  endpoint: string;
  onlyInA: string[];
  onlyInB: string[];
  changed: { path: string; a: any; b: any }[];
}

function compareCells(a: Cell, b: Cell): { diffs: Difference[]; onlyA: string[]; onlyB: string[] } {
  const diffs: Difference[] = [];
  const onlyA: string[] = [];
  const onlyB: string[] = [];

  for (const [key, exampleA] of a) {
    if (ENDPOINT_FILTER && !key.includes(ENDPOINT_FILTER)) continue;
    const exampleB = b.get(key);
    if (!exampleB) { onlyA.push(key); continue; }

    const flatA = flatten(payloadOf(exampleA));
    const flatB = flatten(payloadOf(exampleB));

    const onlyInA = [...flatA.keys()].filter(k => !flatB.has(k));
    const onlyInB = [...flatB.keys()].filter(k => !flatA.has(k));
    const changed: Difference['changed'] = [];
    for (const [k, va] of flatA) {
      if (!flatB.has(k)) continue;
      const vb = flatB.get(k);
      if (JSON.stringify(va) !== JSON.stringify(vb)) changed.push({ path: k, a: va, b: vb });
    }

    if (onlyInA.length || onlyInB.length || changed.length) {
      diffs.push({ endpoint: key, onlyInA, onlyInB, changed });
    }
  }
  for (const key of b.keys()) {
    if (ENDPOINT_FILTER && !key.includes(ENDPOINT_FILTER)) continue;
    if (!a.has(key)) onlyB.push(key);
  }
  return { diffs, onlyA, onlyB };
}

function report(prefix: string, nameA: string, nameB: string, a: Cell, b: Cell): void {
  const { diffs, onlyA, onlyB } = compareCells(a, b);
  const fieldDiffs = diffs.filter(d => d.onlyInA.length || d.onlyInB.length);
  const valueOnly = diffs.length - fieldDiffs.length;

  console.log(`\n=== ${prefix}: ${nameA} vs ${nameB} ===`);
  console.log(`  ${nameA}: ${a.size} endpoints    ${nameB}: ${b.size} endpoints`);
  if (onlyA.length) console.log(`  only in ${nameA} (${onlyA.length}): ${onlyA.slice(0, 8).join(', ')}${onlyA.length > 8 ? ' …' : ''}`);
  if (onlyB.length) console.log(`  only in ${nameB} (${onlyB.length}): ${onlyB.slice(0, 8).join(', ')}${onlyB.length > 8 ? ' …' : ''}`);
  console.log(`  endpoints differing by shape: ${fieldDiffs.length}`);
  console.log(`  endpoints differing only by value: ${valueOnly}`);

  // Shape differences are the interesting ones: a field present in one cell
  // and not the other is something a caller has to handle.
  const paths = (list: string[], name: string) => {
    if (!list.length) return;
    const shown = DETAIL ? list : list.slice(0, 6);
    const more = shown.length < list.length ? ` … (+${list.length - shown.length})` : '';
    console.log(`      only in ${name}: ${shown.join(', ')}${more}`);
  };
  for (const d of fieldDiffs.slice(0, DETAIL ? fieldDiffs.length : 12)) {
    console.log(`\n  ${d.endpoint}`);
    paths(d.onlyInA, nameA);
    paths(d.onlyInB, nameB);
    if (DETAIL && d.changed.length) {
      for (const c of d.changed.slice(0, 20)) {
        console.log(`      ${c.path}: ${JSON.stringify(c.a)} -> ${JSON.stringify(c.b)}`);
      }
    }
  }
  if (!DETAIL && fieldDiffs.length > 12) {
    console.log(`\n  … ${fieldDiffs.length - 12} more (use --detail)`);
  }
}

function main(): void {
  if (!fs.existsSync(MATRIX_DIR)) {
    console.error(`No matrix at ${MATRIX_DIR} — run scripts/test-matrix.sh first.`);
    process.exit(1);
  }
  const variants = fs.readdirSync(MATRIX_DIR).filter(v =>
    fs.statSync(path.join(MATRIX_DIR, v)).isDirectory());

  const cells = new Map<string, Cell>();
  for (const variant of variants) {
    for (const cell of fs.readdirSync(path.join(MATRIX_DIR, variant))) {
      const dir = path.join(MATRIX_DIR, variant, cell);
      if (!fs.statSync(dir).isDirectory()) continue;
      cells.set(`${variant}/${cell}`, readCell(dir));
    }
  }

  console.log('Cells captured:');
  for (const [name, cell] of [...cells].sort()) {
    // The cell name holds the major; the build says which one it really was.
    const build = readCellBuild(path.join(MATRIX_DIR, ...name.split('/')))?.foundry;
    console.log(`  ${name.padEnd(24)} ${cell.size} endpoints${build ? `   Foundry ${build}` : ''}`);
  }

  // Across Foundry generations, holding the loadout still.
  for (const variant of variants) {
    const versions = [...cells.keys()]
      .filter(k => k.startsWith(`${variant}/v`))
      .sort();
    for (let i = 1; i < versions.length; i++) {
      const a = versions[i - 1], b = versions[i];
      report(variant, path.basename(a), path.basename(b), cells.get(a)!, cells.get(b)!);
    }
  }

  // Across loadouts, holding the generation still.
  if (variants.length > 1) {
    const [first, ...rest] = variants;
    for (const other of rest) {
      for (const cellName of [...cells.keys()].filter(k => k.startsWith(`${first}/v`))) {
        const version = path.basename(cellName);
        const counterpart = cells.get(`${other}/${version}`);
        if (!counterpart) continue;
        report(version, first, other, cells.get(cellName)!, counterpart);
      }
    }
  }
}

main();
