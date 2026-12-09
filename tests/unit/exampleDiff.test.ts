/**
 * The diff engine behind the docs site's version viewer, and the slug rules
 * shared between buildMatrixAssets.ts and the VersionedExample component.
 */

import { describe, test, expect } from '@jest/globals';
import {
  charAffix, diffTree, endpointSlug, extractPaths,
} from '../../docs/src/lib/exampleDiff';

describe('endpointSlug', () => {
  test('stable across method case and path punctuation', () => {
    expect(endpointSlug('GET', '/canvas/tokens')).toBe('get--canvas-tokens');
    expect(endpointSlug('get', '/canvas/tokens/')).toBe('get--canvas-tokens');
    expect(endpointSlug('PATCH', '/auth/api-keys/:id')).toBe('patch--auth-api-keys-id');
    expect(endpointSlug('ws', 'roll')).toBe('ws--roll');
  });
});

describe('diffTree', () => {
  test('stats aggregate up to every ancestor', () => {
    const root = diffTree(
      { data: { keep: 1, gone: 'x', nest: { v: 'walk' } } },
      { data: { keep: 1, fresh: 'y', nest: { v: 'displace' } } },
    );
    expect(root.stats).toEqual({ added: 1, removed: 1, changed: 1 });
    const data = root.children.find((c: any) => c.key === 'data')!;
    expect(data.stats).toEqual({ added: 1, removed: 1, changed: 1 });
    const nest = data.children.find((c: any) => c.key === 'nest')!;
    expect(nest.stats).toEqual({ added: 0, removed: 0, changed: 1 });
  });

  test('a type mismatch becomes a removed node beside an added one', () => {
    const root = diffTree({ v: 3 }, { v: { total: 3 } });
    const kinds = root.children.map((c: any) => [c.kind, c.container]);
    expect(kinds).toEqual([['removed', null], ['added', 'object']]);
    expect(root.children[0].path).toBe(root.children[1].path);
  });

  test('a type mismatch at the root wraps both sides as children', () => {
    const root = diffTree([1], { total: 1 });
    expect(root.container).toBeNull();
    expect(root.children.map((c: any) => [c.kind, c.container])).toEqual([['removed', 'array'], ['added', 'object']]);
    expect(root.stats).toEqual({ added: 1, removed: 1, changed: 0 });
  });

  test('containers on both sides stay aligned with mixed children', () => {
    const root = diffTree({ list: [1, 2] }, { list: [1, 2, 3] });
    const list = root.children[0];
    expect(list.container).toBe('array');
    expect(list.kind).toBe('same');
    expect(list.children.map((c: any) => c.kind)).toEqual(['same', 'same', 'added']);
  });

  test('charAffix isolates the differing span', () => {
    expect(charAffix('"walk"', '"warp"')).toEqual([3, 1]);
    expect(charAffix('"same"', '"same"')).toEqual([6, 0]);
    // Overlapping affixes must not double-count shared middles.
    const [pre, suf] = charAffix('"aa"', '"aaa"');
    expect(pre + suf).toBeLessThanOrEqual(4);
  });

  test('extractPaths prunes the tree and re-aggregates stats', () => {
    const root = diffTree(
      { data: { settings: { a: 1 }, name: 'x' } },
      { data: { settings: { a: 2 }, name: 'y' } },
    );
    const { main, grouped } = extractPaths(root, ['data.settings']);
    expect(grouped.map((g: any) => g.path)).toEqual(['data.settings']);
    expect(grouped[0].stats.changed).toBe(1);
    expect(main.stats).toEqual({ added: 0, removed: 0, changed: 1 }); // only data.name
  });
});
