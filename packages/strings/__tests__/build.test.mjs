import assert from 'node:assert/strict';
import { appendFile, mkdir, mkdtemp, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { OUTPUTS, build, stale, usage } from '../src/build.mjs';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));

async function inScratch(run) {
  const root = await mkdtemp(join(tmpdir(), 'strings-test-'));
  try {
    await mkdir(join(root, 'packages/strings/en'), { recursive: true });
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
    assert.deepEqual(await stale(root), OUTPUTS.map(({ path }) => path));
  });
});

test('a built tree is current, and one edited output is the only one reported', async () => {
  await inScratch(async (root) => {
    assert.equal(await build(root), 1);
    assert.deepEqual(await stale(root), []);
    const [edited] = OUTPUTS;
    await appendFile(join(root, edited.path), '// drift\n');
    assert.deepEqual(await stale(root), [edited.path]);
  });
});

test('a source change without a rebuild is stale in both outputs', async () => {
  await inScratch(async (root) => {
    await build(root);
    await put(root, 'packages/strings/en/library.json', JSON.stringify({ 'library.delete.action': 'Remove' }));
    assert.deepEqual(await stale(root), OUTPUTS.map(({ path }) => path));
  });
});

test('usage reads both apps and reports a key one platform does not use', async () => {
  await inScratch(async (root) => {
    await mkdir(join(root, 'apps/ios'), { recursive: true });
    await put(root, 'apps/web/src/features/a/view/A.tsx', 'export const t = strings.library.delete.action;');
    const { count, problems } = await usage(root);
    assert.equal(count, 1);
    assert.match(problems.join('\n'), /only web uses it/);
    await put(root, 'apps/ios/Altune/A.swift', 'let t = Strings.Library.Delete.action');
    assert.deepEqual((await usage(root)).problems, []);
  });
});
