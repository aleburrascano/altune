import assert from 'node:assert';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { afterEach, beforeEach, describe, it } from 'node:test';
import { fileURLToPath } from 'node:url';
import { adaptersBehindDoors } from '../doorAdapters.js';

const APP = fileURLToPath(new URL('../..', import.meta.url));

describe('the adapters a door exports', () => {
  let app;
  beforeEach(() => {
    app = mkdtempSync(join(tmpdir(), 'door-adapters-'));
  });
  afterEach(() => rmSync(app, { recursive: true, force: true }));

  function addDoor(module, text) {
    mkdirSync(join(app, 'src', module), { recursive: true });
    writeFileSync(join(app, 'src', module, 'index.ts'), text);
  }

  it('names them by their public name, and leaves core exports out', () => {
    addDoor(
      'shared/a',
      `export { createStore as openStore, type StoreParts } from '@shared/a/adapters/store';
export type {
  Client,
} from '@shared/a/adapters/http/client';
export { plain } from '@shared/a/core/plain';`,
    );
    addDoor('features/b', "export { plain } from '@features/b/core/plain';");

    assert.deepEqual(adaptersBehindDoors(app), [
      { name: '@shared/a', importNames: ['openStore', 'StoreParts', 'Client'] },
    ]);
  });

  it('refuses a door that exports a whole adapter file without names', () => {
    addDoor('shared/a', "export * from '@shared/a/adapters/store';");

    assert.throws(() => adaptersBehindDoors(app), /Name each/);
  });

  it('finds the storage behind the real auth door', () => {
    const auth = adaptersBehindDoors(APP).find(({ name }) => name === '@shared/auth');

    assert.ok(auth?.importNames.includes('createAuthStorage'));
  });
});
