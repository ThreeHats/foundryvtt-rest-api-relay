/**
 * Version selector + diff viewer for a captured endpoint example.
 *
 * Renders its children (the statically injected example) until the reader
 * picks a version, then swaps in that cell's capture. Compare mode shows a
 * second selector and a side-by-side diff rendered like the regular JSON
 * view: the same collapsible containers, with one collapse state spanning
 * both panes, and the differing characters of a changed value shaded deeper
 * than the line. The selection is site-wide (see lib/matrixStore).
 */

import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import useBaseUrl from '@docusaurus/useBaseUrl';
import InteractiveJson from '@site/src/components/InteractiveJson';
import {
  Axes, CellMeta, matchingCells, resolveCell, useMatrix,
} from '@site/src/lib/matrixStore';
import {
  DiffNode, charAffix, diffTree, endpointSlug, extractPaths,
} from '@site/src/lib/exampleDiff';
import styles from './VersionedExample.module.css';

interface Props {
  method: string;
  path: string;
  children?: React.ReactNode;
}

/** Paths whose diffs describe the fixture environment, not the API. */
const FIXTURE_PATHS: Record<string, string[]> = {
  '/environment-export': ['data.settings', 'data.modules', 'data.world', 'data.foundry', 'data.system'],
};

const sliceCache = new Map<string, Promise<any | null>>();

function fetchSlice(baseUrl: string, cellId: string, slug: string): Promise<any | null> {
  const url = `${baseUrl}/${cellId}/${slug}.json`;
  let hit = sliceCache.get(url);
  if (!hit) {
    hit = fetch(url).then((r) => (r.ok ? r.json() : null)).catch(() => null);
    sliceCache.set(url, hit);
  }
  return hit;
}

type Loaded = { cellId: string; slice: any | null } | null;

/** The slice for the cell: null if the cell has no capture, undefined while the slice loads. */
function sliceFor(loaded: Loaded, cell: CellMeta | null): any | null | undefined {
  if (!cell) return null;
  return loaded?.cellId === cell.id ? loaded.slice : undefined;
}

function cellLabel(cell: CellMeta | null): string {
  if (!cell) return '?';
  return `v${cell.generation}${cell.midi ? ' + midi' : ''}`;
}

function AxisControls({ which, axes, cells }: {
  which: 'axes' | 'compareAxes';
  axes: Axes;
  cells: CellMeta[];
}): React.ReactElement {
  const { setAxes } = useMatrix();

  const generations = [...new Set(cells.map((c) => c.generation).filter((g): g is number => g != null))]
    .sort((a, b) => a - b);
  const systems = [...new Set(cells.map((c) => c.system?.id).filter(Boolean))] as string[];

  // An option is offered when at least one captured cell matches it together
  // with the rest of the current choice.
  const available = (probe: Partial<Axes>) =>
    matchingCells(cells, { ...axes, ...probe }).length > 0;
  const resolved = resolveCell(cells, axes);

  return (
    <div className={styles.controls}>
      <select
        className={styles.select}
        value={axes.generation ?? ''}
        onChange={(e) => setAxes(which, { generation: e.target.value ? Number(e.target.value) : null })}
      >
        <option value="">Foundry…</option>
        {generations.map((g) => (
          <option key={g} value={g} disabled={!available({ generation: g })}>
            v{g}{resolved?.generation === g && resolved.foundry ? ` (${resolved.foundry})` : ''}
          </option>
        ))}
      </select>

      {systems.length > 0 && (
        <select
          className={styles.select}
          value={axes.systemId ?? ''}
          onChange={(e) => setAxes(which, { systemId: e.target.value || null })}
        >
          <option value="">System: any</option>
          {systems.map((s) => (
            <option key={s} value={s} disabled={!available({ systemId: s })}>
              {s}{resolved?.system?.id === s ? ` ${resolved.system.version}` : ''}
            </option>
          ))}
        </select>
      )}

      <label className={styles.toggle} title="midi-qol active">
        <input
          type="checkbox"
          checked={axes.midi}
          disabled={!available({ midi: !axes.midi })}
          onChange={(e) => setAxes(which, { midi: e.target.checked })}
        />
        MidiQOL
      </label>
    </div>
  );
}

// --- Diff tree rendering, in the regular JSON view's visual language ---

type CopyFn = (text: string, e: React.MouseEvent) => void;

function valueClass(v: unknown): string {
  if (v === null) return 'interactive-json__null';
  switch (typeof v) {
    case 'boolean': return 'interactive-json__boolean';
    case 'number': return 'interactive-json__number';
    default: return 'interactive-json__string';
  }
}

function displayText(v: unknown): string {
  return JSON.stringify(v) ?? 'undefined';
}

/** A scalar value span; hot=[start,end) marks the chars shaded deeper. */
function ScalarValue({ value, hot, onCopy }: {
  value: unknown;
  hot?: [number, number];
  onCopy: CopyFn;
}): React.ReactElement {
  const text = displayText(value);
  const copy = (e: React.MouseEvent) => {
    e.stopPropagation();
    onCopy(typeof value === 'string' ? value : text, e);
  };
  const cls = `interactive-json__value ${valueClass(value)}`;
  if (!hot || hot[0] >= hot[1]) {
    return <span className={cls} title="Click to copy value" onClick={copy}>{text}</span>;
  }
  return (
    <span className={cls} title="Click to copy value" onClick={copy}>
      {text.slice(0, hot[0])}
      <span className={styles.charHot}>{text.slice(hot[0], hot[1])}</span>
      {text.slice(hot[1])}
    </span>
  );
}

function Key({ node, onCopy }: { node: DiffNode; onCopy: CopyFn }): React.ReactElement | null {
  if (node.key === undefined) return null;
  const display = typeof node.key === 'string' ? `"${node.key}"` : String(node.key);
  return (
    <>
      <span
        className="interactive-json__key"
        title={node.path}
        onClick={(e) => { e.stopPropagation(); onCopy(node.path, e); }}
      >
        {display}
      </span>
      <span className="interactive-json__punct">: </span>
    </>
  );
}

function Badge({ stats }: { stats: DiffNode['stats'] }): React.ReactElement | null {
  if (!stats.added && !stats.removed && !stats.changed) return null;
  return (
    <span className={styles.badge}>
      {stats.added > 0 && <span className={styles.addedText}>+{stats.added}</span>}
      {stats.removed > 0 && <span className={styles.removedText}>−{stats.removed}</span>}
      {stats.changed > 0 && <span className={styles.changedText}>~{stats.changed}</span>}
    </span>
  );
}

const kindCellClass: Record<string, [string, string]> = {
  same: ['', ''],
  removed: [styles.removed, styles.absent],
  added: [styles.absent, styles.added],
  changed: [styles.changedLeft, styles.changedRight],
};

function DiffTreeNode({ node, depth, isLast, collapsed, toggle, onCopy }: {
  node: DiffNode;
  depth: number;
  isLast: boolean;
  collapsed: (id: string, node: DiffNode, depth: number) => boolean;
  toggle: (id: string, next: boolean) => void;
  onCopy: CopyFn;
}): React.ReactElement {
  const id = `${node.kind}:${node.path}`;
  const indent = '  '.repeat(depth);
  const comma = isLast ? '' : ',';
  const [leftCls, rightCls] = kindCellClass[node.kind];
  const gutterL = node.kind === 'removed' || node.kind === 'changed' ? '−' : ' ';
  const gutterR = node.kind === 'added' || node.kind === 'changed' ? '+' : ' ';
  const onLeft = node.kind !== 'added';
  const onRight = node.kind !== 'removed';

  const row = (left: React.ReactNode, right: React.ReactNode) => (
    <>
      <div className={`${styles.diffCell} ${leftCls}`}>
        {onLeft && <><span className={styles.gutter}>{gutterL}</span>{indent}{left}</>}
      </div>
      <div className={`${styles.diffCell} ${rightCls}`}>
        {onRight && <><span className={styles.gutter}>{gutterR}</span>{indent}{right}</>}
      </div>
    </>
  );

  if (!node.container) {
    if (node.kind === 'changed') {
      const lText = displayText(node.left);
      const rText = displayText(node.right);
      const [pre, suf] = charAffix(lText, rText);
      return row(
        <>
          <Key node={node} onCopy={onCopy} />
          <ScalarValue value={node.left} hot={[pre, lText.length - suf]} onCopy={onCopy} />
          <span className="interactive-json__punct">{comma}</span>
        </>,
        <>
          <Key node={node} onCopy={onCopy} />
          <ScalarValue value={node.right} hot={[pre, rText.length - suf]} onCopy={onCopy} />
          <span className="interactive-json__punct">{comma}</span>
        </>,
      );
    }
    const value = node.kind === 'added' ? node.right : node.left;
    const cell = (
      <>
        <Key node={node} onCopy={onCopy} />
        <ScalarValue value={value} onCopy={onCopy} />
        <span className="interactive-json__punct">{comma}</span>
      </>
    );
    return row(cell, cell);
  }

  const [open, close] = node.container === 'array' ? ['[', ']'] : ['{', '}'];
  if (node.children.length === 0) {
    const cell = (
      <>
        <Key node={node} onCopy={onCopy} />
        <span className="interactive-json__punct">{open}{close}{comma}</span>
      </>
    );
    return row(cell, cell);
  }

  if (collapsed(id, node, depth)) {
    const count = node.children.length;
    const label = node.container === 'array'
      ? `${count} item${count !== 1 ? 's' : ''}`
      : `${count} key${count !== 1 ? 's' : ''}`;
    const cell = (
      <>
        <Key node={node} onCopy={onCopy} />
        <span
          className="interactive-json__collapse-toggle"
          title="Click to expand"
          onClick={(e) => { e.stopPropagation(); toggle(id, false); }}
        >
          {open} <span className="interactive-json__collapsed-label">{label}</span> {close}
        </span>
        <span className="interactive-json__punct">{comma}</span>
        <Badge stats={node.stats} />
      </>
    );
    return row(cell, cell);
  }

  const openCell = (
    <>
      <Key node={node} onCopy={onCopy} />
      <span
        className="interactive-json__collapse-toggle"
        title="Click to collapse"
        onClick={(e) => { e.stopPropagation(); toggle(id, true); }}
      >
        {open}
      </span>
    </>
  );
  const closeCell = <span className="interactive-json__punct">{close}{comma}</span>;

  return (
    <>
      {row(openCell, openCell)}
      {node.children.map((child, i) => (
        <DiffTreeNode
          key={`${child.kind}:${child.path}:${i}`}
          node={child}
          depth={depth + 1}
          isLast={i === node.children.length - 1}
          collapsed={collapsed}
          toggle={toggle}
          onCopy={onCopy}
        />
      ))}
      {row(closeCell, closeCell)}
    </>
  );
}

function DiffTreeView({ root }: { root: DiffNode }): React.ReactElement {
  const [overrides, setOverrides] = useState<Record<string, boolean>>({});
  const [toast, setToast] = useState<{ text: string; position: { x: number; y: number } } | null>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const toastTimeout = useRef<ReturnType<typeof setTimeout>>();

  const onCopy: CopyFn = useCallback((text, e) => {
    navigator.clipboard.writeText(text).catch(() => {});
    const rect = containerRef.current?.getBoundingClientRect();
    if (rect) {
      setToast({ text, position: { x: e.clientX - rect.left, y: e.clientY - rect.top - 28 } });
    }
    if (toastTimeout.current) clearTimeout(toastTimeout.current);
    toastTimeout.current = setTimeout(() => setToast(null), 1500);
  }, []);

  // Same default as the regular view: fold below depth 3. The badge marks
  // folded sections that hide differences.
  const collapsed = useCallback((id: string, _node: DiffNode, depth: number) => {
    return overrides[id] ?? depth >= 3;
  }, [overrides]);

  const toggle = useCallback((id: string, next: boolean) => {
    setOverrides((prev) => ({ ...prev, [id]: next }));
  }, []);

  return (
    <div className={`interactive-json interactive-json--static ${styles.diffJson}`} ref={containerRef}>
      {toast && (
        <span className="interactive-json__toast" style={{ left: toast.position.x, top: toast.position.y }}>
          Copied: {toast.text.length > 40 ? `${toast.text.slice(0, 40)}...` : toast.text}
        </span>
      )}
      <div className={styles.diffGrid}>
        {/* A root type mismatch comes back as a bare node around a removed and an added side. */}
        {(root.container || root.children.length === 0 ? [root] : root.children).map((node, i) => (
          <DiffTreeNode
            key={`${node.kind}:${i}`}
            node={node}
            depth={0}
            isLast
            collapsed={collapsed}
            toggle={toggle}
            onCopy={onCopy}
          />
        ))}
      </div>
    </div>
  );
}

export default function VersionedExample({ method, path, children }: Props): React.ReactElement {
  const { manifest, selection, setSelection } = useMatrix();
  const assetBase = useBaseUrl('/api-matrix');
  const slug = endpointSlug(method, path);

  const availability = manifest?.endpoints[slug];
  const versionedCells = useMemo(
    () => (manifest ? manifest.cells.filter((c) => c.cell !== 'common' && availability?.includes(c.id)) : []),
    [manifest, availability],
  );
  const versionIndependent = !!availability && versionedCells.length === 0;

  const cellA = manifest ? resolveCell(versionedCells, selection.axes) : null;
  const cellB = manifest && selection.compare ? resolveCell(versionedCells, selection.compareAxes) : null;

  // A slice belongs to the cell that the fetch was for. Until the slice of the
  // current cell arrives, the value is undefined: loading, not "not captured".
  const [loadedA, setLoadedA] = useState<Loaded>(null);
  const [loadedB, setLoadedB] = useState<Loaded>(null);
  const [expanded, setExpanded] = useState(false);

  useEffect(() => {
    let alive = true;
    setLoadedA(null);
    setLoadedB(null);
    if (cellA) fetchSlice(assetBase, cellA.id, slug).then((s) => { if (alive) setLoadedA({ cellId: cellA.id, slice: s }); });
    if (cellB) fetchSlice(assetBase, cellB.id, slug).then((s) => { if (alive) setLoadedB({ cellId: cellB.id, slice: s }); });
    return () => { alive = false; };
  }, [assetBase, slug, cellA?.id, cellB?.id]);

  const sliceA = sliceFor(loadedA, cellA);
  const sliceB = sliceFor(loadedB, cellB);

  // Diffing large payloads is expensive and every endpoint on the page has
  // one of these components: compute once per slice pair, not per render.
  // Hooks stay above the early returns below.
  const diffed = useMemo(() => {
    if (!selection.compare || !sliceA || !sliceB) return null;
    const tree = diffTree(sliceA.data ?? sliceA.response, sliceB.data ?? sliceB.response);
    const fixture = FIXTURE_PATHS[path];
    return fixture ? extractPaths(tree, fixture) : { main: tree, grouped: [] };
  }, [selection.compare, sliceA, sliceB, path]);

  // No manifest (build without assets, or JS off): plain static example.
  if (!manifest || !availability) return <>{children}</>;

  if (versionIndependent) {
    return (
      <div>
        <div className={styles.bar}>
          <span className={styles.note}>identical across Foundry versions</span>
        </div>
        {children}
      </div>
    );
  }

  const comparing = selection.compare && cellA && cellB && sliceA && sliceB;
  const loading = (cellA && sliceA === undefined)
    || (selection.compare && cellA && cellB && sliceB === undefined);
  let diffContent: React.ReactNode = null;

  if (comparing && diffed) {
    const { main, grouped } = diffed;
    const s = main.stats;

    diffContent = (
      <div className={styles.diffWrap}>
        <button type="button" className={styles.summary} onClick={() => setExpanded(!expanded)}>
          <span>{cellLabel(cellA)} → {cellLabel(cellB)}</span>
          <span className={styles.addedText}>+{s.added}</span>
          <span className={styles.removedText}>−{s.removed}</span>
          <span className={styles.changedText}>~{s.changed}</span>
          <span className={styles.expandHint}>{expanded ? 'hide diff' : 'view diff'}</span>
        </button>
        {expanded && (
          <>
            <div className={styles.paneHeaders}>
              <span>{cellLabel(cellA)} ({cellA.foundry})</span>
              <span>{cellLabel(cellB)} ({cellB.foundry})</span>
            </div>
            <DiffTreeView root={main} />
            {grouped.length > 0 && (
              <details className={styles.fixtureGroup}>
                <summary>Environment settings — fixture configuration, not API shape</summary>
                {grouped.map((g) => <DiffTreeView key={g.path} root={g} />)}
              </details>
            )}
          </>
        )}
      </div>
    );
  }

  return (
    <div>
      <div className={styles.bar}>
        <AxisControls which="axes" axes={selection.axes} cells={versionedCells} />
        <label className={styles.toggle}>
          <input
            type="checkbox"
            checked={selection.compare}
            onChange={(e) => setSelection({ compare: e.target.checked })}
          />
          Compare
        </label>
      </div>
      {selection.compare && (
        <div className={styles.bar}>
          <span className={styles.compareLabel}>against</span>
          <AxisControls which="compareAxes" axes={selection.compareAxes} cells={versionedCells} />
        </div>
      )}

      {comparing ? diffContent : loading ? (
        <div className={styles.note}>loading…</div>
      ) : cellA ? (
        sliceA ? (
          <InteractiveJson data={sliceA.data ?? sliceA.response} className="interactive-json--static" />
        ) : (
          <div className={styles.note}>not captured for {cellLabel(cellA)}</div>
        )
      ) : (
        children
      )}
    </div>
  );
}
