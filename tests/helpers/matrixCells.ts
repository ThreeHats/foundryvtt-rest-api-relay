import * as path from 'path';
import { writeCellBuild } from './foundryBuild';

/**
 * Write per-cell copies of captured examples under matrix/<variant>/<cell>/
 * next to the flat file, so versions can be diffed against each other.
 *
 * The cell keeps the MAJOR as its name; `_cell.json` records the exact build
 * that filled it (see foundryBuild.ts).
 */
export function writeMatrixCells<T extends { __version?: string }>(
  examples: T[],
  outputPath: string,
  write: (examples: T[], outputPath: string) => void
): void {
  const variant = process.env.TEST_VARIANT || 'default';
  const baseDir = path.dirname(outputPath);
  const fileName = path.basename(outputPath);

  const cells = new Map<string, T[]>();
  for (const example of examples) {
    const cell = example.__version ? `v${example.__version}` : 'common';
    const bucket = cells.get(cell);
    if (bucket) bucket.push(example);
    else cells.set(cell, [example]);
  }
  for (const [cell, captured] of cells) {
    const cellDir = path.join(baseDir, 'matrix', variant, cell);
    write(captured, path.join(cellDir, fileName));
    // 'common' holds the version-independent calls, so it has no build.
    const version = captured[0].__version;
    if (version) writeCellBuild(cellDir, variant, cell, version);
  }
}
