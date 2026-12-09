/**
 * The `_cell.json` that each captured matrix cell carries.
 *
 * A cell is named for the Foundry MAJOR (`v14`), because the major also names
 * identifiers such as `FOUNDRY_V14_URL` and `TEST_CLIENT_ID_V14`, and
 * `FOUNDRY_V14.367_URL` is not a legal variable name. The exact build is
 * therefore recorded here, next to the cell's captures.
 *
 * The format lives in scripts/shared because both the test harness (which
 * writes it) and the docs tooling (which reads it) must agree on it. The docs
 * stage of go-relay/Dockerfile copies scripts/ but not tests/.
 */

import * as fs from 'fs';
import * as path from 'path';

/** Name of the per-cell metadata file, next to that cell's captures. */
export const CELL_META_FILE = '_cell.json';

export interface CellBuild {
  variant: string;
  cell: string;
  generation: number | null;
  /** The build the run used, as the connected world reports it. */
  foundry: string | null;
  /** The build FOUNDRY_V<major>_BUILD asked for, or null for the major tag. */
  pinned: string | null;
}

/** A cell's `_cell.json`, or null when it has none. */
export function readCellBuild(cellDir: string): CellBuild | null {
  try {
    return JSON.parse(fs.readFileSync(path.join(cellDir, CELL_META_FILE), 'utf8'));
  } catch {
    return null;
  }
}

/** Write a cell's `_cell.json`. */
export function writeCellBuildFile(cellDir: string, meta: CellBuild): void {
  fs.mkdirSync(cellDir, { recursive: true });
  fs.writeFileSync(path.join(cellDir, CELL_META_FILE), JSON.stringify(meta, null, 2) + '\n');
}
