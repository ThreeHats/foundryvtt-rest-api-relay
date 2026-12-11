/**
 * Guards for the release workflow. The spec files in the git tree hold the
 * version "dev". Only the workflow puts the tag in them, thus each release
 * step that ships a spec must come after that step.
 */

import { describe, test, expect } from '@jest/globals';
import * as fs from 'fs';
import * as path from 'path';

const WORKFLOW = fs.readFileSync(
  path.join(__dirname, '../../.github/workflows/fly-deploy.yml'),
  'utf8',
);

/** The text of one step, from its name line to the next step. */
function step(name: string): string {
  const start = WORKFLOW.indexOf(`- name: ${name}\n`);
  if (start === -1) throw new Error(`the workflow has no step "${name}"`);
  const next = WORKFLOW.indexOf('\n      - name: ', start + 1);
  return WORKFLOW.slice(start, next === -1 ? undefined : next);
}

function position(name: string): number {
  const at = WORKFLOW.indexOf(`- name: ${name}\n`);
  if (at === -1) throw new Error(`the workflow has no step "${name}"`);
  return at;
}

const SPEC_FILES = ['public/openapi.json', 'public/asyncapi.json', 'public/api-docs.json'];

describe('release workflow: version of the API specs', () => {
  test('docgen gets the tag as API_VERSION', () => {
    const generate = step('Generate API specs');
    expect(generate).toContain('go run ./cmd/docgen');
    expect(generate).toMatch(/API_VERSION: \$\{\{ github\.ref_name \}\}/);
  });

  test('the workflow checks the version of each spec file', () => {
    const check = step('Check the version in the API specs');
    expect(check).toMatch(/TAG: \$\{\{ github\.ref_name \}\}/);
    expect(check).toContain('exit 1');
    for (const file of SPEC_FILES) expect(check).toContain(file);
  });

  test('each step that ships a spec comes after the generation and the check', () => {
    const checked = position('Check the version in the API specs');
    expect(position('Generate API specs')).toBeLessThan(checked);
    for (const name of [
      'Build and push Docker image',
      'Deploy to Fly.io',
      'Create ZIP archive',
      'Create GitHub Release',
    ]) {
      expect(position(name)).toBeGreaterThan(checked);
    }
  });

  test('the GitHub release has each spec file', () => {
    const release = step('Create GitHub Release');
    const artifacts = /artifacts: "([^"]+)"/.exec(release);
    expect(artifacts).not.toBeNull();
    const list = artifacts![1].split(',');
    for (const file of SPEC_FILES) expect(list).toContain(file);
  });
});
