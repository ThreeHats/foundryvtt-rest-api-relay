/**
 * Structural diff between two captured example payloads.
 *
 * diffTree builds an aligned tree the viewer renders like the regular JSON
 * view — same collapsible containers, one collapse state spanning both panes.
 * Also the canonical endpoint-slug rules; scripts/buildMatrixAssets.ts
 * imports from here so its files and the components' URLs can't drift.
 */

export type DiffKind = 'same' | 'added' | 'removed' | 'changed';

export interface DiffSummary {
  added: number;
  removed: number;
  changed: number;
}

export interface DiffNode {
  /** Key in the parent container; undefined for the root and array items. */
  key?: string | number;
  path: string;
  kind: DiffKind;
  /** null = scalar row. */
  container: 'object' | 'array' | null;
  left?: unknown;
  right?: unknown;
  children: DiffNode[];
  /** Aggregate over this node's leaf rows, for collapsed-section badges. */
  stats: DiffSummary;
}

/** "GET /canvas/tokens" -> "get--canvas-tokens"; "WS roll" -> "ws--roll". */
export function endpointSlug(method: string, path: string): string {
  const clean = path.replace(/^\/+/, '').replace(/[^a-zA-Z0-9]+/g, '-').replace(/-+$/, '');
  return `${method.toLowerCase()}--${clean || 'root'}`;
}

function isPlainObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v);
}

function isContainer(v: unknown): boolean {
  return isPlainObject(v) || Array.isArray(v);
}

function emptyStats(): DiffSummary {
  return { added: 0, removed: 0, changed: 0 };
}

function addStats(into: DiffSummary, from: DiffSummary): void {
  into.added += from.added;
  into.removed += from.removed;
  into.changed += from.changed;
}

/** A whole subtree present on one side only. */
function oneSided(
  value: unknown, key: string | number | undefined, path: string,
  kind: 'added' | 'removed', side: 'left' | 'right',
): DiffNode {
  const stats = emptyStats();
  const node: DiffNode = { key, path, kind, container: null, [side]: value, children: [], stats };
  if (isContainer(value)) {
    node.container = Array.isArray(value) ? 'array' : 'object';
    const entries = Array.isArray(value)
      ? value.map((v, i) => [i, v] as const)
      : Object.entries(value as Record<string, unknown>);
    for (const [k, v] of entries) {
      const childPath = Array.isArray(value) ? `${path}[${k}]` : (path ? `${path}.${k}` : String(k));
      const child = oneSided(v, k, childPath, kind, side);
      node.children.push(child);
      addStats(stats, child.stats);
    }
    if (entries.length === 0) stats[kind]++;
  } else {
    stats[kind]++;
  }
  return node;
}

/** Nodes for a key present on both sides; a type mismatch yields two nodes. */
function bothSides(
  a: unknown, b: unknown, key: string | number | undefined, path: string,
): DiffNode[] {
  if (isPlainObject(a) && isPlainObject(b)) {
    const stats = emptyStats();
    const node: DiffNode = {
      key, path, kind: 'same', container: 'object', left: a, right: b, children: [], stats,
    };
    const keys = [...Object.keys(a), ...Object.keys(b).filter((k) => !(k in a))];
    for (const k of keys) {
      const childPath = path ? `${path}.${k}` : k;
      let children: DiffNode[];
      if (!(k in b)) children = [oneSided(a[k], k, childPath, 'removed', 'left')];
      else if (!(k in a)) children = [oneSided(b[k], k, childPath, 'added', 'right')];
      else children = bothSides(a[k], b[k], k, childPath);
      for (const c of children) {
        node.children.push(c);
        addStats(stats, c.stats);
      }
    }
    return [node];
  }

  if (Array.isArray(a) && Array.isArray(b)) {
    const stats = emptyStats();
    const node: DiffNode = {
      key, path, kind: 'same', container: 'array', left: a, right: b, children: [], stats,
    };
    const len = Math.max(a.length, b.length);
    for (let i = 0; i < len; i++) {
      const childPath = `${path}[${i}]`;
      let children: DiffNode[];
      if (i >= b.length) children = [oneSided(a[i], i, childPath, 'removed', 'left')];
      else if (i >= a.length) children = [oneSided(b[i], i, childPath, 'added', 'right')];
      else children = bothSides(a[i], b[i], i, childPath);
      for (const c of children) {
        node.children.push(c);
        addStats(stats, c.stats);
      }
    }
    return [node];
  }

  if (!isContainer(a) && !isContainer(b)) {
    if (JSON.stringify(a) === JSON.stringify(b)) {
      return [{ key, path, kind: 'same', container: null, left: a, right: b, children: [], stats: emptyStats() }];
    }
    return [{
      key, path, kind: 'changed', container: null, left: a, right: b, children: [],
      stats: { added: 0, removed: 0, changed: 1 },
    }];
  }

  // Type mismatch: the old value is removed, the new one added.
  return [
    oneSided(a, key, path, 'removed', 'left'),
    oneSided(b, key, path, 'added', 'right'),
  ];
}

export function diffTree(a: unknown, b: unknown): DiffNode {
  const nodes = bothSides(a, b, undefined, '');
  if (nodes.length === 1) return nodes[0];
  // Root-level type mismatch: wrap so callers always get one tree.
  const stats = emptyStats();
  for (const n of nodes) addStats(stats, n.stats);
  return { path: '', kind: 'same', container: null, children: nodes, stats };
}

/**
 * Common prefix/suffix lengths of two strings, for shading only the span
 * that actually differs inside a changed value.
 */
export function charAffix(a: string, b: string): [number, number] {
  const max = Math.min(a.length, b.length);
  let prefix = 0;
  while (prefix < max && a[prefix] === b[prefix]) prefix++;
  let suffix = 0;
  while (suffix < max - prefix && a[a.length - 1 - suffix] === b[b.length - 1 - suffix]) suffix++;
  return [prefix, suffix];
}

/**
 * Pull the subtrees at the given paths out of the tree (e.g. the settings
 * dump on /environment-export, which describes the fixture rather than the
 * API). Returns the pruned tree and the extracted nodes.
 */
export function extractPaths(root: DiffNode, prefixes: string[]): { main: DiffNode; grouped: DiffNode[] } {
  const grouped: DiffNode[] = [];
  const prune = (node: DiffNode): DiffNode => {
    const kept: DiffNode[] = [];
    const stats = emptyStats();
    for (const child of node.children) {
      if (prefixes.includes(child.path)) {
        grouped.push(child);
        continue;
      }
      const pruned = child.children.length > 0 ? prune(child) : child;
      kept.push(pruned);
      addStats(stats, pruned.stats);
    }
    return { ...node, children: kept, stats: node.container ? stats : node.stats };
  };
  return { main: prune(root), grouped };
}
