import assert from 'node:assert/strict';
import { appendFile, mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { build, OUTPUTS, stale } from '../src/build.mjs';
import { colorText, parseColor } from '../src/color.mjs';
import { pixels } from '../src/dimension.mjs';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));

async function inScratch(run) {
  const root = await mkdtemp(join(tmpdir(), 'design-tokens-test-'));
  try {
    await run(root);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
}

test('the committed outputs match the tokens', async () => {
  assert.deepEqual(await stale(REPO_ROOT), []);
});

test('an empty tree has every output missing', async () => {
  await inScratch(async (root) => {
    assert.deepEqual(
      await stale(root),
      OUTPUTS.map(({ path }) => path),
    );
  });
});

test('a built tree is current, and one edited output is the only one reported', async () => {
  await inScratch(async (root) => {
    await build(root);
    assert.deepEqual(await stale(root), []);
    const [edited] = OUTPUTS;
    await appendFile(join(root, edited.path), '/* drift */\n');
    assert.deepEqual(await stale(root), [edited.path]);
  });
});

test('the css gives each color once as light-dark(), following the system unless data-theme forces a scheme', async () => {
  const css = await readFile(join(REPO_ROOT, 'apps/web/src/generated/tokens.css'), 'utf8');
  assert.match(css, /:root {\n {2}color-scheme: light dark;\n/);
  assert.match(css, /--color-canvas: light-dark\(#ffffff, #121214\);/);
  assert.match(css, /--color-scrim: light-dark\(rgba\(0, 0, 0, 0\.4\), rgba\(0, 0, 0, 0\.6\)\);/);
  assert.match(css, /:root\[data-theme="light"\] {\n {2}color-scheme: light;\n}/);
  assert.match(css, /:root\[data-theme="dark"\] {\n {2}color-scheme: dark;\n}/);
  assert.equal(css.match(/--color-canvas:/g).length, 1);
});

test('the swift output names the same scale', async () => {
  const swift = await readFile(
    join(REPO_ROOT, 'packages/design-tokens/generated/swift/Tokens.swift'),
    'utf8',
  );
  assert.match(swift, /public static let md: CGFloat = 12/);
  assert.match(swift, /public static let _2xs: CGFloat = 2/);
});

const ACCENT = {
  colorSpace: 'srgb',
  components: [0.17647058823529413, 0.3568627450980392, 1],
  alpha: 1,
};

test('a color gives hex when opaque and rgba when not', () => {
  assert.equal(colorText(parseColor({ ...ACCENT, hex: '#2d5bff' }, 'accent')), '#2D5BFF');
  assert.equal(colorText(parseColor({ ...ACCENT, alpha: 0.25 }, 'tint')), 'rgba(45,91,255,0.25)');
});

test('a color that disagrees with itself or leaves sRGB is refused, naming the token', () => {
  assert.throws(
    () => parseColor({ ...ACCENT, hex: '#000000' }, 'color.dark.accent'),
    /color\.dark\.accent: hex/,
  );
  assert.throws(
    () => parseColor({ ...ACCENT, colorSpace: 'display-p3' }, 'accent'),
    /accent: colorSpace/,
  );
  assert.throws(
    () => parseColor({ ...ACCENT, components: [2, 0, 0] }, 'accent'),
    /accent: components/,
  );
  assert.throws(() => parseColor('#2D5BFF', 'accent'), /accent: a color is an object/);
});

test('a dimension must be a number of px', () => {
  assert.equal(pixels({ value: 4, unit: 'px' }, 'spacing.xs'), 4);
  assert.throws(() => pixels({ value: 1, unit: 'rem' }, 'spacing.xs'), /spacing\.xs: unit "rem"/);
  assert.throws(() => pixels('4px', 'spacing.xs'), /spacing\.xs: a dimension is an object/);
});
