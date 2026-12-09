/**
 * The build recorded next to each matrix cell. A cell name holds the Foundry
 * MAJOR, so this is the only place the exact build is kept.
 */

import { describe, test, expect, beforeEach, afterEach } from '@jest/globals';
import { driftMessage, pinnedBuild } from '../helpers/foundryBuild';

describe('driftMessage', () => {
  test('says nothing when the recorded build matches the run', () => {
    expect(driftMessage('midi-off', '14', '14.367', '14.367')).toBeNull();
  });

  test('names both builds when the run moved off the captures', () => {
    const message = driftMessage('midi-off', '14', '14.365', '14.367');
    expect(message).toContain('docs/examples/matrix/midi-off/v14');
    expect(message).toContain('14.365');
    expect(message).toContain('14.367');
    expect(message).toContain('FOUNDRY_V14_BUILD=14.367');
  });

  test('says nothing when either build is unknown', () => {
    expect(driftMessage('midi-on', '13', null, '13.351')).toBeNull();
    expect(driftMessage('midi-on', '13', '13.351', null)).toBeNull();
  });
});

describe('pinnedBuild', () => {
  const saved = process.env.FOUNDRY_V14_BUILD;

  beforeEach(() => {
    delete process.env.FOUNDRY_V14_BUILD;
  });

  afterEach(() => {
    if (saved === undefined) delete process.env.FOUNDRY_V14_BUILD;
    else process.env.FOUNDRY_V14_BUILD = saved;
  });

  test('an unset pin reads as null, so the run follows the major tag', () => {
    expect(pinnedBuild('14')).toBeNull();
  });

  test('an empty pin reads as null too — the scripts always write the line', () => {
    process.env.FOUNDRY_V14_BUILD = '';
    expect(pinnedBuild('14')).toBeNull();
  });

  test('a set pin reads back', () => {
    process.env.FOUNDRY_V14_BUILD = '14.367';
    expect(pinnedBuild('14')).toBe('14.367');
  });
});
