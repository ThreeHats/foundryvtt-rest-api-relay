/**
 * scripts/shared/foundry-cache.sh starts a root container that does a
 * recursive chmod. Each case runs the function with a stand-in `docker` that
 * records its arguments. The last block reads the two harness scripts.
 */

import { describe, test, expect, beforeEach, afterEach } from '@jest/globals';
import { spawnSync } from 'child_process';
import fs from 'fs';
import os from 'os';
import path from 'path';

const SCRIPTS = path.join(__dirname, '..', '..', 'scripts');
const HELPER = path.join(SCRIPTS, 'shared', 'foundry-cache.sh');

let tmp: string;
let dockerLog: string;

beforeEach(() => {
  tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'foundry-cache-test-'));
  dockerLog = path.join(tmp, 'docker.log');
  const bin = path.join(tmp, 'bin');
  fs.mkdirSync(bin);
  fs.writeFileSync(path.join(bin, 'docker'), `#!/usr/bin/env bash\necho "$*" >> "${dockerLog}"\n`, { mode: 0o755 });
});

afterEach(() => {
  fs.rmSync(tmp, { recursive: true, force: true });
});

function dockerCalls(): string[] {
  return fs.existsSync(dockerLog) ? fs.readFileSync(dockerLog, 'utf8').trim().split('\n') : [];
}

function makeCache(name: string): string {
  const dir = path.join(tmp, name);
  fs.mkdirSync(dir, { recursive: true });
  fs.writeFileSync(path.join(dir, 'foundryvtt-13.351.zip'), 'zip');
  return dir;
}

function open(cacheDir: string, harnessDir: string) {
  return spawnSync('bash', ['-c', '. "$1"; open_harness_cache "$2" "$3" busybox', 'bash', HELPER, cacheDir, harnessDir], {
    env: { ...process.env, PATH: `${path.join(tmp, 'bin')}:${process.env.PATH}` },
    encoding: 'utf8',
  });
}

describe('open_harness_cache', () => {
  test('starts the root chmod on the harness cache dir', () => {
    const harness = makeCache('harness');
    expect(open(harness, harness).status).toBe(0);
    const calls = dockerCalls();
    expect(calls).toHaveLength(1);
    expect(calls[0]).toContain(`-v ${harness}:/cache`);
    expect(calls[0]).toContain('-R a+rwX /cache');
  });

  test('reads a second spelling of the harness dir as the harness dir', () => {
    const harness = makeCache('harness');
    expect(open(path.join(tmp, 'other', '..', 'harness'), harness).status).toBe(0);
    expect(dockerCalls()).toHaveLength(1);
  });

  test('starts no container for a cache dir that the user named', () => {
    const harness = makeCache('harness');
    const own = makeCache('own-cache');
    expect(open(own, harness).status).toBe(0);
    expect(dockerCalls()).toEqual([]);
  });

  test('reads a symbolic link to the harness dir as the harness dir', () => {
    const harness = makeCache('harness');
    const link = path.join(tmp, 'link');
    fs.symlinkSync(harness, link);
    expect(open(link, harness).status).toBe(0);
    expect(dockerCalls()).toHaveLength(1);
  });

  test('says why it starts no container for a cache dir that the user named', () => {
    const harness = makeCache('harness');
    const own = makeCache('own-cache');
    const result = open(own, harness);
    expect(result.status).toBe(0);
    expect(result.stderr).toContain('is not the harness cache dir');
    expect(result.stderr.trim().split('\n')).toHaveLength(1);
    expect(dockerCalls()).toEqual([]);
  });

  test('starts no container when the harness dir does not exist', () => {
    const own = makeCache('own-cache');
    expect(open(own, path.join(tmp, 'absent')).status).toBe(0);
    expect(dockerCalls()).toEqual([]);
  });

  // The realpath of BSD and macOS has no -m option: it prints an error and no
  // path. A guard that compares two empty answers is then true for each dir.
  test('starts no container for a cache dir that the user named when realpath has no -m option', () => {
    fs.writeFileSync(path.join(tmp, 'bin', 'realpath'),
      '#!/usr/bin/env bash\necho "realpath: illegal option -- m" >&2\nexit 1\n', { mode: 0o755 });
    const harness = makeCache('harness');
    const own = makeCache('own-cache');
    expect(open(own, harness).status).toBe(0);
    expect(dockerCalls()).toEqual([]);
    expect(open(harness, harness).status).toBe(0);
    expect(dockerCalls()).toHaveLength(1);
  });

  test('starts no container for a cache dir that it cannot resolve', () => {
    // Root can enter each directory, thus the case has no meaning for root.
    if (process.getuid?.() === 0) return;
    const harness = makeCache('harness');
    fs.chmodSync(harness, 0o444);
    try {
      const result = open(harness, harness);
      expect(result.status).toBe(0);
      expect(result.stderr).toContain('cannot resolve');
      expect(dockerCalls()).toEqual([]);
    } finally {
      fs.chmodSync(harness, 0o755);
    }
  });

  test('starts no container for an empty harness cache dir', () => {
    const harness = path.join(tmp, 'harness');
    fs.mkdirSync(harness);
    expect(open(harness, harness).status).toBe(0);
    expect(dockerCalls()).toEqual([]);
  });
});

describe('the harness scripts', () => {
  // A script with its own `docker run --user 0 ... chmod -R` has no test of
  // the directory. The shared function is the one place for that command.
  test.each(['test-docker.sh', 'test-docker-multi.sh'])('%s opens the cache only through open_harness_cache', (name) => {
    const text = fs.readFileSync(path.join(SCRIPTS, name), 'utf8');
    expect(text).toMatch(/^\s*open_harness_cache "\$FOUNDRY_CACHE_DIR" /m);
    expect(text).not.toMatch(/--user 0/);
    expect(text).not.toMatch(/chmod[^\n]*-R/);
  });
});
