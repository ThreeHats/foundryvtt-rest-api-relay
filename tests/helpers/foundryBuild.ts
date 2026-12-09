/**
 * The exact Foundry build behind each major slot.
 *
 * The matrix keys its cells by MAJOR, because the major also names identifiers
 * (TEST_CLIENT_ID_V13, FOUNDRY_V13_URL) and `FOUNDRY_V13.351_URL` is not a
 * legal variable name. The build is therefore recorded next to the major, in
 * each cell's `_cell.json`, instead of replacing it.
 *
 * Without this the build is an accident of upstream timing: the qsl-lite major
 * tag moves to the newest build of that major, so a run reports success against
 * "v14" while testing a build nobody chose.
 *
 * The file format itself lives in scripts/shared/cellBuild.ts, which the docs
 * tooling also reads.
 */

import * as fs from 'fs';
import * as path from 'path';
import { getGlobalVariable } from './globalVariables';
import { CellBuild, readCellBuild, writeCellBuildFile } from '../../scripts/shared/cellBuild';

export { CELL_META_FILE, readCellBuild } from '../../scripts/shared/cellBuild';
export type { CellBuild } from '../../scripts/shared/cellBuild';

const MATRIX_DIR = path.join(__dirname, '..', '..', 'docs', 'examples', 'matrix');

/** The build `FOUNDRY_V<major>_BUILD` pins, or null when the run is unpinned. */
export function pinnedBuild(version: string): string | null {
  return process.env[`FOUNDRY_V${version}_BUILD`] || null;
}

/**
 * The build the connected world reports, or null before its session exists.
 * session-endpoints.test.ts stores it, so it is available to every later suite.
 */
export function resolvedBuild(version: string): string | null {
  return getGlobalVariable(version, 'foundryVersion') || null;
}

/** The current variant id, which is also the matrix cell's parent directory. */
export function currentVariant(): string {
  return process.env.TEST_VARIANT || 'default';
}

/** The build the committed captures record for a cell, or null. */
export function recordedBuild(variant: string, cell: string): string | null {
  const cellDir = path.join(MATRIX_DIR, variant, cell);
  const meta = readCellBuild(cellDir);
  if (meta?.foundry) return meta.foundry;
  // Older cells have no _cell.json, but their environment-export capture
  // carries the same build.
  try {
    const file = path.join(cellDir, 'environment-export-examples.json');
    const parsed = JSON.parse(fs.readFileSync(file, 'utf8'));
    return parsed?.[0]?.response?.data?.data?.foundry?.version ?? null;
  } catch {
    return null;
  }
}

/** Record which build filled a cell. Skipped while the build is unknown. */
export function writeCellBuild(cellDir: string, variant: string, cell: string, version: string): void {
  const foundry = resolvedBuild(version);
  // No session yet, so this run learned nothing: keep what is committed.
  if (!foundry) return;
  const generation = Number.parseInt(version, 10);
  const meta: CellBuild = {
    variant,
    cell,
    generation: Number.isNaN(generation) ? null : generation,
    foundry,
    pinned: pinnedBuild(version),
  };
  writeCellBuildFile(cellDir, meta);
}

/**
 * The warning for a build that moved under a cell, or null when it did not.
 * Pure, so the unit layer can check it.
 */
export function driftMessage(
  variant: string,
  version: string,
  recorded: string | null,
  resolved: string | null
): string | null {
  if (!recorded || !resolved || recorded === resolved) return null;
  return (
    `Foundry build drift: docs/examples/matrix/${variant}/v${version} records ${recorded}, ` +
    `this run uses ${resolved}. Set FOUNDRY_V${version}_BUILD=${resolved} to make the build ` +
    `an explicit input, or recapture the cell.`
  );
}

/** Cells already reported in this process, so a warning is printed one time. */
const reported = new Set<string>();

/**
 * Print the build this run used, and warn when it differs from the pin or from
 * the committed captures.
 *
 * Call it before this run writes any cell: it reads the committed metadata.
 */
export function reportFoundryBuild(version: string): void {
  const resolved = resolvedBuild(version);
  if (!resolved || reported.has(version)) return;
  reported.add(version);

  const variant = currentVariant();
  const pin = pinnedBuild(version);
  console.log(
    `Foundry v${version} runs build ${resolved} ` +
    (pin ? `(pinned by FOUNDRY_V${version}_BUILD)` : `(unpinned — the :${version} image tag)`)
  );
  if (pin && pin !== resolved) {
    console.warn(`WARNING: FOUNDRY_V${version}_BUILD=${pin}, but the image runs ${resolved}.`);
  }
  const drift = driftMessage(variant, version, recordedBuild(variant, `v${version}`), resolved);
  if (drift) console.warn(`WARNING: ${drift}`);
}
