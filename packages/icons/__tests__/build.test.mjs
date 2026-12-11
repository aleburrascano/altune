import assert from 'node:assert/strict';
import { appendFile, copyFile, mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { OUTPUTS, build, parseIcons, stale, swiftSource } from '../src/build.mjs';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));
const SOURCE = 'packages/icons/icons.json';
const [{ path: SWIFT_PATH }] = OUTPUTS;

async function inScratchWithSource(run) {
  const root = await mkdtemp(join(tmpdir(), 'icons-test-'));
  try {
    await mkdir(dirname(join(root, SOURCE)), { recursive: true });
    await copyFile(join(REPO_ROOT, SOURCE), join(root, SOURCE));
    await run(root);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
}

test('the committed enum matches icons.json', async () => {
  assert.deepEqual(await stale(REPO_ROOT), []);
});

test('a tree with no enum reports it missing', async () => {
  await inScratchWithSource(async (root) => {
    assert.deepEqual(await stale(root), [SWIFT_PATH]);
  });
});

test('a built tree is current, and an edited enum is reported', async () => {
  await inScratchWithSource(async (root) => {
    await build(root);
    assert.deepEqual(await stale(root), []);
    await appendFile(join(root, SWIFT_PATH), 'drift\n');
    assert.deepEqual(await stale(root), [SWIFT_PATH]);
  });
});

test('an icon added to icons.json makes the committed enum stale', async () => {
  await inScratchWithSource(async (root) => {
    await build(root);
    const icons = JSON.parse(await readFile(join(root, SOURCE), 'utf8'));
    icons.stop = { ios: 'stop.fill' };
    await writeFile(join(root, SOURCE), JSON.stringify(icons));
    assert.deepEqual(await stale(root), [SWIFT_PATH]);
  });
});

test('the enum has one case and one symbol per icon, sorted by name', () => {
  const text = swiftSource({ pause: { ios: 'pause.fill' }, play: { ios: 'play.fill' } });
  assert.equal(
    text,
    [
      'public enum Icon: String, CaseIterable, Sendable {',
      '    case pause',
      '    case play',
      '',
      '    public var systemName: String {',
      '        switch self {',
      '        case .pause: "pause.fill"',
      '        case .play: "play.fill"',
      '        }',
      '    }',
      '}',
      '',
    ].join('\n'),
  );
});

test('the source is refused, naming the icon, when it cannot be rendered', () => {
  const refusals = [
    [{ Play: { ios: 'play.fill' } }, /icon "Play" must be lowerCamelCase/],
    [{ repeat: { ios: 'repeat' } }, /icon "repeat" is a Swift keyword/],
    [{ play: { ios: 'Play Fill' } }, /icon "play" needs an "ios" SF Symbol name/],
    [{ play: {} }, /icon "play" needs an "ios" SF Symbol name/],
    [{ play: { ios: 'play.fill' }, resume: { ios: 'play.fill' } }, /"play" and "resume" both use the SF Symbol "play.fill"/],
    [{}, /at least one icon/],
    [[], /at least one icon/],
  ];
  for (const [source, message] of refusals) {
    assert.throws(() => parseIcons(JSON.stringify(source)), message);
  }
});
