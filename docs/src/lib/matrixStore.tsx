/**
 * Site-wide selection for the versioned-example viewer. One selection for the
 * whole docs site: picking v13 on one endpoint page means every page shows
 * v13 until it changes. Persisted to localStorage and synced across tabs.
 */

import React, { createContext, useContext, useEffect, useMemo, useState } from 'react';
import useBaseUrl from '@docusaurus/useBaseUrl';

export interface CellMeta {
  id: string;
  variant: string;
  cell: string;
  midi: boolean;
  /** The exact Foundry build of the cell, e.g. "14.367". */
  foundry: string | null;
  /** That build if the capture run pinned it, else null. */
  pinned?: string | null;
  generation: number | null;
  system: { id: string; version: string } | null;
}

export interface Manifest {
  cells: CellMeta[];
  endpoints: Record<string, string[]>;
}

/** Axis choices; a full set resolves to exactly one captured cell. */
export interface Axes {
  generation: number | null;
  systemId: string | null;
  midi: boolean;
}

export interface MatrixSelection {
  axes: Axes;
  compare: boolean;
  compareAxes: Axes;
}

const DEFAULT_AXES: Axes = { generation: null, systemId: null, midi: false };
const DEFAULT: MatrixSelection = { axes: DEFAULT_AXES, compare: false, compareAxes: DEFAULT_AXES };
const STORAGE_KEY = 'apiMatrixSelection';

interface MatrixContextValue {
  manifest: Manifest | null;
  selection: MatrixSelection;
  setSelection: (update: Partial<MatrixSelection>) => void;
  setAxes: (which: 'axes' | 'compareAxes', update: Partial<Axes>) => void;
}

const MatrixContext = createContext<MatrixContextValue>({
  manifest: null,
  selection: DEFAULT,
  setSelection: () => {},
  setAxes: () => {},
});

function load(): MatrixSelection {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return DEFAULT;
    const parsed = JSON.parse(raw);
    return {
      axes: { ...DEFAULT_AXES, ...parsed.axes },
      compare: !!parsed.compare,
      compareAxes: { ...DEFAULT_AXES, ...parsed.compareAxes },
    };
  } catch {
    return DEFAULT;
  }
}

export function MatrixProvider({ children }: { children: React.ReactNode }): React.ReactElement {
  const [manifest, setManifest] = useState<Manifest | null>(null);
  const [selection, setSelectionState] = useState<MatrixSelection>(DEFAULT);
  const manifestUrl = useBaseUrl('/api-matrix/manifest.json');

  // Hydrate from localStorage after mount (SSR renders the default).
  useEffect(() => {
    setSelectionState(load());
    const onStorage = (e: StorageEvent) => {
      if (e.key === STORAGE_KEY) setSelectionState(load());
    };
    window.addEventListener('storage', onStorage);
    return () => window.removeEventListener('storage', onStorage);
  }, []);

  useEffect(() => {
    let alive = true;
    fetch(manifestUrl)
      .then((r) => (r.ok ? r.json() : null))
      .then((m) => { if (alive) setManifest(m); })
      .catch(() => {});
    return () => { alive = false; };
  }, [manifestUrl]);

  const value = useMemo<MatrixContextValue>(() => {
    const persist = (next: MatrixSelection) => {
      setSelectionState(next);
      try { window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next)); } catch {}
    };
    return {
      manifest,
      selection,
      setSelection: (update) => persist({ ...selection, ...update }),
      setAxes: (which, update) => persist({ ...selection, [which]: { ...selection[which], ...update } }),
    };
  }, [manifest, selection]);

  return <MatrixContext.Provider value={value}>{children}</MatrixContext.Provider>;
}

export function useMatrix(): MatrixContextValue {
  return useContext(MatrixContext);
}

/** Cells matching a partial axis choice (null axis = unconstrained). */
export function matchingCells(cells: CellMeta[], axes: Partial<Axes>): CellMeta[] {
  return cells.filter((c) =>
    c.cell !== 'common'
    && (axes.generation == null || c.generation === axes.generation)
    && (axes.systemId == null || c.system?.id === axes.systemId)
    && (axes.midi === undefined || c.midi === axes.midi));
}

/** The single cell a full axis choice resolves to, if any. */
export function resolveCell(cells: CellMeta[], axes: Axes): CellMeta | null {
  if (axes.generation == null) return null;
  const matches = matchingCells(cells, axes);
  return matches[0] ?? null;
}
