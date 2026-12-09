/**
 * scripts/shared/second-client.sh decides if the two-client suites must run.
 * Each case runs the function with a stand-in `curl` and its own list of
 * Chrome paths. The last blocks read the harness scripts and the helper.
 */

import { describe, test, expect, beforeEach, afterEach } from '@jest/globals';
import { spawnSync } from 'child_process';
import fs from 'fs';
import http from 'http';
import { AddressInfo } from 'net';
import os from 'os';
import path from 'path';
import { resolveFoundryUrl } from '../helpers/foundryBrowser';

const SCRIPTS = path.join(__dirname, '..', '..', 'scripts');
const HELPER = path.join(SCRIPTS, 'shared', 'second-client.sh');
const FOUNDRY = 'http://172.20.0.5:30000';

let tmp: string;
let envFile: string;
let chrome: string;

beforeEach(() => {
  tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'second-client-test-'));
  envFile = path.join(tmp, '.env.test');
  fs.writeFileSync(envFile, 'TEST_BASE_URL=http://localhost:3010\n');
  chrome = path.join(tmp, 'chrome');
  const bin = path.join(tmp, 'bin');
  fs.mkdirSync(bin);
  // Answers only the URLs in CURL_ANSWERS, as a Foundry with a route does.
  fs.writeFileSync(path.join(bin, 'curl'),
    '#!/usr/bin/env bash\nfor arg in "$@"; do url="$arg"; done\n'
    + 'case " $CURL_ANSWERS " in *" ${url%/api/status} "*) exit 0;; esac\nexit 7\n', { mode: 0o755 });
});

afterEach(() => {
  fs.rmSync(tmp, { recursive: true, force: true });
});

interface Host {
  hasChrome?: boolean;
  answers?: string[];
  shell?: string;
  chromePath?: string;
}

/** Runs write_second_client_mode on a host that has only what `host` names. */
function writeMode(host: Host, ...urls: string[]) {
  if (host.hasChrome) fs.writeFileSync(chrome, '');
  const env: Record<string, string | undefined> = {
    ...process.env,
    PATH: `${path.join(tmp, 'bin')}:${process.env.PATH}`,
    HOME: tmp,
    CURL_ANSWERS: (host.answers ?? []).join(' '),
    CHROME_PATH: host.chromePath,
    TEST_EXPECT_SECOND_CLIENT: host.shell,
  };
  const result = spawnSync('bash', ['-c',
    'set -euo pipefail; . "$1"; SECOND_CLIENT_CHROME_PATHS=("$2"); shift 2; write_second_client_mode "$@"',
    'bash', HELPER, chrome, envFile, ...urls], { env, encoding: 'utf8' });
  const written = fs.readFileSync(envFile, 'utf8').split('\n').filter(l => l.startsWith('TEST_EXPECT_SECOND_CLIENT='));
  return { status: result.status, stdout: result.stdout.trim(), stderr: result.stderr, written };
}

describe('write_second_client_mode', () => {
  test('writes true on a host with Chrome and a route to Foundry', () => {
    const result = writeMode({ hasChrome: true, answers: [FOUNDRY] }, FOUNDRY);
    expect(result.status).toBe(0);
    expect(result.written).toEqual(['TEST_EXPECT_SECOND_CLIENT=true']);
    expect(result.stdout).toBe(`Two-client suites: must run (Chrome at ${chrome}, Foundry answers at ${FOUNDRY}).`);
  });

  test('writes false on a host with no Chrome', () => {
    const result = writeMode({ answers: [FOUNDRY] }, FOUNDRY);
    expect(result.status).toBe(0);
    expect(result.written).toEqual(['TEST_EXPECT_SECOND_CLIENT=false']);
    expect(result.stdout).toBe('Two-client suites: can record a skip (no Chrome or Chromium binary on this host).');
  });

  test('writes false when Foundry does not answer the host', () => {
    const result = writeMode({ hasChrome: true }, FOUNDRY);
    expect(result.status).toBe(0);
    expect(result.written).toEqual(['TEST_EXPECT_SECOND_CLIENT=false']);
    expect(result.stdout).toBe(`Two-client suites: can record a skip (${FOUNDRY} does not answer this host).`);
  });

  test('writes false when one of two Foundry servers does not answer', () => {
    const second = 'http://localhost:30014';
    const result = writeMode({ hasChrome: true, answers: [FOUNDRY] }, FOUNDRY, second);
    expect(result.written).toEqual(['TEST_EXPECT_SECOND_CLIENT=false']);
    expect(result.stdout).toContain(`${second} does not answer this host`);
  });

  test('writes true when each of two Foundry servers answers', () => {
    const second = 'http://localhost:30014';
    const result = writeMode({ hasChrome: true, answers: [FOUNDRY, second] }, FOUNDRY, second);
    expect(result.written).toEqual(['TEST_EXPECT_SECOND_CLIENT=true']);
  });

  test('writes false when the harness has no Foundry address', () => {
    const result = writeMode({ hasChrome: true });
    expect(result.status).toBe(0);
    expect(result.written).toEqual(['TEST_EXPECT_SECOND_CLIENT=false']);
    expect(result.stdout).toContain('no Foundry address for the test process');
  });

  test('finds the Chrome that CHROME_PATH names and the Chrome of the Puppeteer cache', () => {
    const own = path.join(tmp, 'own-chrome');
    fs.writeFileSync(own, '');
    expect(writeMode({ chromePath: own, answers: [FOUNDRY] }, FOUNDRY).stdout).toContain(`Chrome at ${own}`);

    fs.rmSync(own);
    fs.writeFileSync(envFile, '');
    const cached = path.join(tmp, '.cache', 'puppeteer', 'chrome', 'linux-131.0.1', 'chrome-linux64', 'chrome');
    fs.mkdirSync(path.dirname(cached), { recursive: true });
    fs.writeFileSync(cached, '');
    expect(writeMode({ answers: [FOUNDRY] }, FOUNDRY).stdout).toContain(`Chrome at ${cached}`);
  });

  test('the shell variable turns the check off on a host that has both', () => {
    const result = writeMode({ hasChrome: true, answers: [FOUNDRY], shell: 'false' }, FOUNDRY);
    expect(result.written).toEqual(['TEST_EXPECT_SECOND_CLIENT=false']);
    expect(result.stdout).toBe('Two-client suites: can record a skip (TEST_EXPECT_SECOND_CLIENT=false in the shell or the env file).');
  });

  test('the shell variable turns the check on for a host that has no Chrome', () => {
    const result = writeMode({ shell: 'true' }, FOUNDRY);
    expect(result.written).toEqual(['TEST_EXPECT_SECOND_CLIENT=true']);
    expect(result.stdout).toBe('Two-client suites: must run (TEST_EXPECT_SECOND_CLIENT=true in the shell or the env file).');
  });

  // dotenv keeps the last line of a name. A second line from the harness
  // would thus win over the line of the caller.
  test.each([
    ['false', { hasChrome: true, answers: [FOUNDRY], shell: 'true' }, 'can record a skip'],
    ['true', { shell: 'false' }, 'must run'],
  ])('a %s line from ENV_TEST_EXTRA stays the only line', (value, host, mode) => {
    fs.appendFileSync(envFile, `TEST_EXPECT_SECOND_CLIENT=${value}\n`);
    const result = writeMode(host as Host, FOUNDRY);
    expect(result.status).toBe(0);
    expect(result.written).toEqual([`TEST_EXPECT_SECOND_CLIENT=${value}`]);
    expect(result.stdout).toBe(`Two-client suites: ${mode} (TEST_EXPECT_SECOND_CLIENT=${value} in ENV_TEST_EXTRA).`);
  });
});

describe('the Chrome paths of the harness', () => {
  test('are the paths that the test helper reads', () => {
    const shell = spawnSync('bash', ['-c', '. "$1"; printf "%s\\n" "${SECOND_CLIENT_CHROME_PATHS[@]}"', 'bash', HELPER],
      { encoding: 'utf8' }).stdout.trim().split('\n');
    const helper = fs.readFileSync(path.join(__dirname, '..', 'helpers', 'foundryBrowser.ts'), 'utf8');
    const block = /const CHROME_CANDIDATES = \[([\s\S]*?)\];/.exec(helper);
    expect(block).not.toBeNull();
    const paths = [...block![1].matchAll(/'([^']+)'/g)].map(m => m[1]);
    expect(paths.length).toBeGreaterThan(0);
    expect(shell).toEqual(paths);
    expect(block![1]).toContain('process.env.CHROME_PATH');
    expect(helper).toContain("path.join(os.homedir(), '.cache', 'puppeteer', 'chrome')");
    expect(helper).toContain("path.join(cache, build, 'chrome-linux64', 'chrome')");
  });
});

describe('the harness scripts', () => {
  // A script that writes the variable itself has no test of the host.
  test.each(['test-docker.sh', 'test-docker-multi.sh'])('%s writes the mode only through write_second_client_mode', (name) => {
    const text = fs.readFileSync(path.join(SCRIPTS, name), 'utf8');
    expect(text).toMatch(/^\s*write_second_client_mode "\$REPO_DIR\/\.env\.test"/m);
    expect(text).not.toMatch(/echo[^\n]*TEST_EXPECT_SECOND_CLIENT=/);
  });

  test('test-docker.sh writes the mode after the lines of ENV_TEST_EXTRA', () => {
    const text = fs.readFileSync(path.join(SCRIPTS, 'test-docker.sh'), 'utf8');
    const extra = text.indexOf('printf \'%s\\n\' "$ENV_TEST_EXTRA" >> "$REPO_DIR/.env.test"');
    expect(extra).toBeGreaterThan(-1);
    expect(text.indexOf('write_second_client_mode "$REPO_DIR/.env.test"')).toBeGreaterThan(extra);
  });

  test('test-docker-multi.sh names the Foundry server of each version', () => {
    const text = fs.readFileSync(path.join(SCRIPTS, 'test-docker-multi.sh'), 'utf8');
    expect(text).toContain('echo "FOUNDRY_PUBLIC_URL_V${v}=http://localhost:${!port_var}" >> "$REPO_DIR/.env.test"');
  });
});

describe('resolveFoundryUrl', () => {
  const names = ['FOUNDRY_PUBLIC_URL', 'FOUNDRY_HOST_PORT', 'FOUNDRY_PUBLIC_URL_V13', 'FOUNDRY_PUBLIC_URL_V14'];
  let saved: Record<string, string | undefined>;
  let server: http.Server;
  let origin: string;

  beforeEach(async () => {
    saved = Object.fromEntries(names.map(n => [n, process.env[n]]));
    for (const n of names) delete process.env[n];
    server = http.createServer((_req, res) => {
      res.setHeader('Content-Type', 'application/json');
      res.end('{"active":true,"world":"test-world"}');
    });
    await new Promise<void>(resolve => server.listen(0, '127.0.0.1', resolve));
    origin = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
  });

  afterEach(async () => {
    for (const n of names) {
      if (saved[n] === undefined) delete process.env[n];
      else process.env[n] = saved[n];
    }
    await new Promise(resolve => server.close(resolve));
  });

  test('gives the server of the version when the run names one for each version', async () => {
    process.env.FOUNDRY_PUBLIC_URL_V13 = `${origin}/`;
    process.env.FOUNDRY_PUBLIC_URL_V14 = 'http://127.0.0.1:9';
    expect(await resolveFoundryUrl('test-world', '13')).toBe(origin);
    // The server of version 14 does not answer. The answer is not the server of version 13.
    expect(await resolveFoundryUrl('test-world', '14')).toBeNull();
  });

  test('the server of the version comes before the server of the run', async () => {
    process.env.FOUNDRY_PUBLIC_URL = 'http://127.0.0.1:9';
    process.env.FOUNDRY_PUBLIC_URL_V13 = origin;
    expect(await resolveFoundryUrl('test-world', '13')).toBe(origin);
  });

  test('gives the server of the run when the version has none', async () => {
    process.env.FOUNDRY_PUBLIC_URL = origin;
    expect(await resolveFoundryUrl('test-world', '12')).toBe(origin);
    expect(await resolveFoundryUrl('test-world')).toBe(origin);
  });
});
