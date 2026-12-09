/**
 * The store every test file shares, keyed by Foundry version.
 *
 * Jest gives each test file its own module registry and global object, so a
 * value set in one file is invisible to the next. This keeps them in a file
 * instead: uuids, clientIds, sessionIds and the account credentials.
 */

import * as fs from 'fs';
import * as path from 'path';

interface GlobalVariables {
  [version: string]: {
    [key: string]: any;
  };
}

/**
 * Where the cross-file store lives.
 *
 * `TEST_GLOBAL_VARS_FILE` moves it. Two runs against two stacks otherwise
 * share one file: the second run's globalSetup deletes it, and the first run
 * then reads an empty API key and fails with "Invalid API key" halfway
 * through.
 */
export const GLOBAL_VARS_FILE = process.env.TEST_GLOBAL_VARS_FILE
  || path.join(__dirname, '..', '.global-vars.json');

function readStore(): GlobalVariables {
  try {
    if (fs.existsSync(GLOBAL_VARS_FILE)) {
      const content = fs.readFileSync(GLOBAL_VARS_FILE, 'utf8');
      return JSON.parse(content);
    }
  } catch (e) {
    // Missing or unparseable: the first reader of a fresh run.
  }
  return {};
}

function writeStore(store: GlobalVariables): void {
  try {
    fs.writeFileSync(GLOBAL_VARS_FILE, JSON.stringify(store, null, 2));
  } catch (e) {
    console.error('Failed to write global variables file:', e);
    throw e;
  }
}

export function setGlobalVariable(version: string, key: string, value: any): void {
  const store = readStore();
  if (!store[version]) {
    store[version] = {};
  }
  store[version][key] = value;
  writeStore(store);
}

export function getGlobalVariable(version: string, key: string, defaultValue?: any): any {
  const store = readStore();
  if (!store[version]) {
    return defaultValue;
  }
  const value = store[version][key];
  return value !== undefined ? value : defaultValue;
}

