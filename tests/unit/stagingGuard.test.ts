/**
 * scripts/shared/staging-guard.sh decides whether the integration suite may
 * write to a remote relay. Each case runs the script as test-staging.sh would.
 */

import { describe, test, expect } from '@jest/globals';
import { spawnSync } from 'child_process';
import path from 'path';

const GUARD = path.join(__dirname, '..', '..', 'scripts', 'shared', 'staging-guard.sh');

function check(url: string, extraEnv: Record<string, string> = {}) {
  const env: Record<string, string> = {};
  for (const [key, value] of Object.entries(process.env)) {
    if (value !== undefined && !key.startsWith('STAGING_')) env[key] = value;
  }
  const result = spawnSync('bash', [GUARD, '--check', url], {
    env: { ...env, ...extraEnv },
    encoding: 'utf8',
  });
  return { code: result.status, stderr: result.stderr };
}

describe('staging guard: URLs that parsers read in different ways', () => {
  test.each([
    ['a fragment before the @', 'https://foundryrestapi.com#@relay.staging.dev'],
    ['a backslash before the @', 'https://foundryrestapi.com\\@relay.staging.dev'],
    ['a space in the URL', 'https://relay.staging.dev /path'],
    ['a tab in the URL', 'https://relay.staging.dev\t'],
    ['a newline in the URL', 'https://relay.staging.dev\nhttps://foundryrestapi.com'],
  ])('refuses %s', (_name, url) => {
    const { code, stderr } = check(url);
    expect(code).toBe(1);
    expect(stderr).toContain("contains whitespace, '#' or '\\'");
  });

  test.each([
    ['a user name', 'https://user@relay.staging.dev'],
    ['a user name and a password', 'https://user:pass@relay.staging.dev'],
    ['a production host as the user name', 'https://foundryrestapi.com@relay.staging.dev'],
  ])('refuses %s', (_name, url) => {
    const { code, stderr } = check(url);
    expect(code).toBe(1);
    expect(stderr).toContain('contains a user name or a password');
  });

  test('refuses a scheme with no slashes, which the URL parser still reads', () => {
    const { code, stderr } = check('https:foundryrestapi.com');
    expect(code).toBe(1);
    expect(stderr).toContain('is not a URL');
  });
});

describe('staging guard: production hosts', () => {
  test.each([
    'https://foundryrestapi.com',
    'https://www.foundryrestapi.com',
    'https://foundryrestapi.fly.dev',
    'https://foundryvtt-rest-api-relay.fly.dev',
    'https://FOUNDRYVTT-REST-API-RELAY.fly.dev/',
    'https://foundryvtt-rest-api-relay.fly.dev.',
    'https://foundryrestapi.com.',
    'https://foundryrestapi%2Ecom',
    'https:///foundryrestapi.com',
  ])('denies %s', (url) => {
    const { code, stderr } = check(url);
    expect(code).toBe(1);
    expect(stderr).toContain('is the production relay');
  });

  test('the opt-in phrase does not lift the deny', () => {
    const { code } = check('https://foundryvtt-rest-api-relay.fly.dev', {
      STAGING_ALLOW_UNKNOWN_HOST: 'i-understand-this-is-not-staging',
      STAGING_HOSTS: 'foundryvtt-rest-api-relay.fly.dev',
    });
    expect(code).toBe(1);
  });
});

describe('staging guard: staging hosts', () => {
  test.each([
    'https://foundryvtt-rest-api-relay-staging.fly.dev',
    'https://relay-staging.fly.dev:443/',
    'https://staging.example.com',
    'https://relay.staging.example.net',
  ])('allows %s', (url) => {
    expect(check(url).code).toBe(0);
  });

  test('a host that only starts with "staging-" is not a known staging host', () => {
    const { code, stderr } = check('https://staging-relay.example.net');
    expect(code).toBe(1);
    expect(stderr).toContain('is neither the production relay nor a known staging host');
  });

  test('STAGING_HOSTS adds an exact host', () => {
    expect(check('https://relay.example.net', { STAGING_HOSTS: 'relay.example.net' }).code).toBe(0);
  });
});
