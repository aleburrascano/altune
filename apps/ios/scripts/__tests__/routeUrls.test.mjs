import { after, before, describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

import { routeUrls, urlOf } from '../routeUrls.mjs';

const SCRIPT = fileURLToPath(new URL('../routeUrls.mjs', import.meta.url));
const REAL_APP = fileURLToPath(new URL('../../src/app', import.meta.url));

const SHIPPED_URLS = [
  '/',
  '/auth/callback',
  '/auth/confirm',
  '/auth/recovery',
  '/discover',
  '/discover/detail',
  '/discover/featuring',
  '/discover/unreleased',
  '/forgot-password',
  '/library',
  '/library/detail',
  '/library/featuring',
  '/library/playlist/[id]',
  '/library/unreleased',
  '/player',
  '/player/lyrics',
  '/player/queue',
  '/reset-password',
  '/settings',
  '/sign-in',
  '/sign-up',
];

const FILES = [
  '_layout.tsx',
  'index.tsx',
  '(auth)/_layout.tsx',
  '(auth)/sign-in.tsx',
  '(tabs)/_layout.tsx',
  '(tabs)/library/index.tsx',
  '(tabs)/library/playlist/[id].tsx',
  'auth/callback.tsx',
  'player/_layout.tsx',
  'player/index.tsx',
  'notes.md',
];

let root;

before(() => {
  root = mkdtempSync(join(tmpdir(), 'route-urls-'));
  for (const file of FILES) {
    mkdirSync(dirname(join(root, file)), { recursive: true });
    writeFileSync(join(root, file), 'export default null;\n');
  }
});

after(() => rmSync(root, { recursive: true, force: true }));

describe('urlOf', () => {
  test('drops a (group) segment, keeps the rest', () => {
    assert.equal(urlOf('(auth)/sign-in.tsx'), '/sign-in');
    assert.equal(urlOf('(tabs)/library/playlist/[id].tsx'), '/library/playlist/[id]');
  });

  test('an index file is its folder, and the root index is /', () => {
    assert.equal(urlOf('player/index.tsx'), '/player');
    assert.equal(urlOf('index.tsx'), '/');
    assert.equal(urlOf('(tabs)/library/index.tsx'), '/library');
  });

  test('a folder that is not a group stays in the URL', () => {
    assert.equal(urlOf('auth/callback.tsx'), '/auth/callback');
  });
});

describe('routeUrls', () => {
  test('lists every route file, skips _layout and non-route files, sorted', () => {
    assert.deepEqual(routeUrls(root), [
      '/',
      '/auth/callback',
      '/library',
      '/library/playlist/[id]',
      '/player',
      '/sign-in',
    ]);
  });

  test('moving a file into a group leaves its URL unchanged', () => {
    const moved = mkdtempSync(join(tmpdir(), 'route-urls-moved-'));
    try {
      writeFileSync(join(moved, 'reset-password.tsx'), 'export default null;\n');
      const before = routeUrls(moved);
      rmSync(join(moved, 'reset-password.tsx'));
      mkdirSync(join(moved, '(auth)'));
      writeFileSync(join(moved, '(auth)', 'reset-password.tsx'), 'export default null;\n');
      assert.deepEqual(routeUrls(moved), before);
      assert.deepEqual(before, ['/reset-password']);
    } finally {
      rmSync(moved, { recursive: true, force: true });
    }
  });

  test('throws for a folder that does not exist, so a moved app/ cannot pass as an empty list', () => {
    assert.throws(() => routeUrls(join(root, 'missing')), /ENOENT/);
  });
});

describe('the shipped app', () => {
  test('serves exactly the URLs it served before the feature modules were renamed', () => {
    assert.deepEqual(routeUrls(REAL_APP), SHIPPED_URLS);
  });

  test('keeps the email-link URLs', () => {
    const urls = routeUrls(REAL_APP);
    for (const url of ['/auth/callback', '/auth/confirm', '/auth/recovery', '/reset-password']) {
      assert.ok(urls.includes(url), `${url} is missing`);
    }
  });
});

describe('the command', () => {
  test('prints one URL per line', () => {
    const out = execFileSync(process.execPath, [SCRIPT, root], { encoding: 'utf8' });
    assert.equal(out.trimEnd().split('\n')[0], '/');
  });

  test('exits 1 with a message for a missing folder', () => {
    assert.throws(
      () =>
        execFileSync(process.execPath, [SCRIPT, join(root, 'missing')], {
          encoding: 'utf8',
          stdio: 'pipe',
        }),
      (error) => error.status === 1 && /routeUrls: ENOENT/.test(error.stderr),
    );
  });

  test('exits 2 with usage for extra arguments', () => {
    assert.throws(
      () =>
        execFileSync(process.execPath, [SCRIPT, root, 'extra'], {
          encoding: 'utf8',
          stdio: 'pipe',
        }),
      (error) => error.status === 2 && /usage:/.test(error.stderr),
    );
  });
});
