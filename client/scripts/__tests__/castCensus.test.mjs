import { after, before, describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';

import { census, listCasts, render } from '../castCensus.mjs';

const FILES = {
  'src/shared/catalog/core/ids.ts': [
    'declare const brand: unique symbol;',
    'export type TrackId = string & { readonly [brand]: true };',
    'export const asTrackId = (raw: string) => raw as TrackId;',
  ].join('\n'),
  'src/features/library/core/rows.ts': [
    'export const a = JSON.parse("1") as number;',
    'export const b = JSON.parse("{}") as unknown as { x: number };',
    'export const c = ["a"] as const;',
    'export const d = {} as unknown;',
    'export function open(trackId: string, label: string, playlistIds: string[]): void {}',
  ].join('\n'),
  'src/features/library/__tests__/rows.test.ts': 'export const e = 1 as number;',
  'src/shared/apiClient/core/wire.generated.ts': 'export const skipped = 1 as number;',
};

let root;

before(() => {
  root = mkdtempSync(join(tmpdir(), 'cast-census-'));
  execFileSync('git', ['init', '-q'], { cwd: root });
  for (const [name, text] of Object.entries(FILES)) {
    mkdirSync(dirname(join(root, name)), { recursive: true });
    writeFileSync(join(root, name), text);
  }
  execFileSync('git', ['add', '.'], { cwd: root });
});

after(() => {
  rmSync(root, { recursive: true, force: true });
});

describe('census', () => {
  test('sorts every cast into its kind and area, skipping generated files', () => {
    const { casts, brands } = census(root);

    assert.deepEqual(brands, ['TrackId']);
    const kinds = casts.map((site) => `${site.area}:${site.file}:${site.kind}`).sort();
    assert.deepEqual(kinds, [
      'production:src/features/library/core/rows.ts:as const',
      'production:src/features/library/core/rows.ts:as unknown/any',
      'production:src/features/library/core/rows.ts:as unknown/any',
      'production:src/features/library/core/rows.ts:double cast',
      'production:src/features/library/core/rows.ts:other type assertion',
      'production:src/shared/catalog/core/ids.ts:brand construction',
      'tests:src/features/library/__tests__/rows.test.ts:other type assertion',
    ]);
  });

  test('counts id-named string parameters and leaves other names alone', () => {
    const { rawIds } = census(root);

    assert.deepEqual(
      rawIds.map((site) => site.name),
      ['trackId', 'playlistIds'],
    );
  });
});

describe('listCasts and render', () => {
  test('lists the casts that are not as const, one file:line and kind per row', () => {
    const rows = listCasts(census(root)).split('\n');

    assert.equal(rows.length, 6);
    assert.ok(rows.includes('src/features/library/core/rows.ts:1\tother type assertion'));
    assert.ok(!rows.some((row) => row.endsWith('as const')));
  });

  test('renders one table per measure with a total row', () => {
    const text = render(census(root));

    assert.match(text, /\| as casts \(area, kind\) \| count \|/);
    assert.match(text, /\| \*\*total\*\* \| 7 \|/);
    assert.match(text, /\| production, brand construction \| 1 \|/);
    assert.match(text, /\| raw-string ids in signatures \(area, name\) \| count \|/);
  });
});
