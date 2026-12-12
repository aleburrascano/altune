import assert from 'node:assert/strict';
import { appendFile, cp, mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { build, stale, usage } from '../src/build.mjs';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));
const WEB = 'apps/web/src/generated/strings.ts';
const SWIFT_DIR = 'apps/ios/AltuneKit/Sources/AltuneStrings';
const CONFIG = 'apps/ios/.swift-format';

async function inScratch(run) {
  const root = await mkdtemp(join(tmpdir(), 'strings-test-'));
  try {
    await mkdir(join(root, 'packages/strings/en'), { recursive: true });
    await mkdir(join(root, 'apps/ios'), { recursive: true });
    await cp(join(REPO_ROOT, CONFIG), join(root, CONFIG));
    await writeFile(
      join(root, 'packages/strings/en/library.json'),
      JSON.stringify({ 'library.delete.action': 'Delete' }),
    );
    await run(root);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
}

async function put(root, path, text) {
  await mkdir(dirname(join(root, path)), { recursive: true });
  await writeFile(join(root, path), text);
}

test('the committed outputs match the source', async () => {
  assert.deepEqual(await stale(REPO_ROOT), []);
});

test('the committed keys are used as declared', async () => {
  const { problems } = await usage(REPO_ROOT);
  assert.deepEqual(problems, []);
});

test('an empty tree has every output missing', async () => {
  await inScratch(async (root) => {
    assert.deepEqual(await stale(root), [
      `${SWIFT_DIR}/Strings+Library.swift`,
      `${SWIFT_DIR}/Strings.swift`,
      WEB,
    ]);
  });
});

test('a built tree is current, and one edited output is the only one reported', async () => {
  await inScratch(async (root) => {
    const { keys } = await build(root);
    assert.equal(keys, 1);
    assert.deepEqual(await stale(root), []);
    await appendFile(join(root, WEB), '// drift\n');
    assert.deepEqual(await stale(root), [WEB]);
  });
});

test('a source change without a rebuild is stale in the web and the area file', async () => {
  await inScratch(async (root) => {
    await build(root);
    await put(
      root,
      'packages/strings/en/library.json',
      JSON.stringify({ 'library.delete.action': 'Remove' }),
    );
    assert.deepEqual(await stale(root), [`${SWIFT_DIR}/Strings+Library.swift`, WEB]);
  });
});

test('a Swift file no area owns is stale, and a rebuild removes it', async () => {
  await inScratch(async (root) => {
    await build(root);
    await put(root, `${SWIFT_DIR}/Strings+Gone.swift`, 'extension Strings {}\n');
    assert.deepEqual(await stale(root), [`${SWIFT_DIR}/Strings+Gone.swift`]);
    await build(root);
    assert.deepEqual(await stale(root), []);
  });
});

test('a missing swift-format configuration fails loudly', async () => {
  await inScratch(async (root) => {
    await rm(join(root, CONFIG));
    await assert.rejects(build(root), /swift-format configuration .* does not exist/);
  });
});

test('usage reads both apps and reports a key one platform does not use', async () => {
  await inScratch(async (root) => {
    await put(
      root,
      'apps/web/src/features/a/view/A.tsx',
      'export const t = strings.library.delete.action;',
    );
    const { count, problems } = await usage(root);
    assert.equal(count, 1);
    assert.match(problems.join('\n'), /only web uses it/);
    await put(root, 'apps/ios/Altune/A.swift', 'let t = Strings.Library.Delete.action');
    assert.deepEqual((await usage(root)).problems, []);
  });
});
