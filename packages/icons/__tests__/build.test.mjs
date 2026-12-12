import assert from 'node:assert/strict';
import { appendFile, cp, mkdir, mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { build, OUTPUTS, parseIcons, stale, swiftSource } from '../src/build.mjs';
import { parseSvg } from '../src/svg.mjs';
import { typescriptSource } from '../src/typescript.mjs';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));
const PACKAGE = 'packages/icons';
const SOURCE = `${PACKAGE}/icons.json`;
const OUTPUT_PATHS = OUTPUTS.map(({ path }) => path);
const [, TYPESCRIPT_PATH] = OUTPUT_PATHS;

const ROOT =
  'xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"';

function svgOf(body, root = ROOT) {
  return `<svg\n  ${root}\n>\n${body}\n</svg>\n`;
}

async function inScratchWithSources(run) {
  const root = await mkdtemp(join(tmpdir(), 'icons-test-'));
  try {
    await mkdir(join(root, 'packages'), { recursive: true });
    await cp(join(REPO_ROOT, PACKAGE), join(root, PACKAGE), {
      recursive: true,
      filter: (path) => !path.includes('node_modules') && !path.includes('__tests__'),
    });
    await run(root);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
}

async function rewriteSource(root, change) {
  const icons = JSON.parse(await readFile(join(root, SOURCE), 'utf8'));
  change(icons);
  await writeFile(join(root, SOURCE), JSON.stringify(icons));
}

test('the committed outputs match icons.json and the svg files', async () => {
  assert.deepEqual(await stale(REPO_ROOT), []);
});

test('a tree with no outputs reports every one missing', async () => {
  await inScratchWithSources(async (root) => {
    assert.deepEqual(await stale(root), OUTPUT_PATHS);
  });
});

test('a built tree is current, and one edited output is the only one reported', async () => {
  await inScratchWithSources(async (root) => {
    await build(root);
    assert.deepEqual(await stale(root), []);
    await appendFile(join(root, TYPESCRIPT_PATH), 'drift\n');
    assert.deepEqual(await stale(root), [TYPESCRIPT_PATH]);
  });
});

test('an icon added to icons.json makes both outputs stale', async () => {
  await inScratchWithSources(async (root) => {
    await build(root);
    await rewriteSource(root, (icons) => {
      icons.stop = { ios: 'stop.fill', svg: 'play.svg' };
    });
    assert.deepEqual(await stale(root), OUTPUT_PATHS);
  });
});

test('an svg file edited without rebuilding makes the web output stale and leaves iOS alone', async () => {
  await inScratchWithSources(async (root) => {
    await build(root);
    await writeFile(join(root, PACKAGE, 'svg/play.svg'), svgOf('<path d="M1 1h2" />'));
    assert.deepEqual(await stale(root), [TYPESCRIPT_PATH]);
  });
});

test('the enum has one case and one symbol per icon, sorted by name', () => {
  const text = swiftSource({
    pause: { ios: 'pause.fill', svg: 'pause.svg' },
    play: { ios: 'play.fill', svg: 'play.svg' },
  });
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

test('the typescript output lists the names, then the shapes of each, in the form biome keeps', () => {
  const text = typescriptSource({
    play: [{ tag: 'path', attrs: { d: 'M5 5l14 7z' } }],
    dot: [
      { tag: 'circle', attrs: { cx: '12', cy: '12', r: '1' } },
      { tag: 'path', attrs: { d: 'M1 1' } },
    ],
  });
  assert.equal(
    text,
    [
      "export type IconTag = 'circle' | 'ellipse' | 'line' | 'path' | 'polygon' | 'polyline' | 'rect';",
      '',
      'export interface IconShape {',
      '  readonly tag: IconTag;',
      '  readonly attrs: Readonly<Record<string, string>>;',
      '}',
      '',
      "export type IconName = 'dot' | 'play';",
      '',
      'export const ICON_SHAPES: Readonly<Record<IconName, readonly IconShape[]>> = {',
      '  dot: [',
      "    { tag: 'circle', attrs: { cx: '12', cy: '12', r: '1' } },",
      "    { tag: 'path', attrs: { d: 'M1 1' } },",
      '  ],',
      "  play: [{ tag: 'path', attrs: { d: 'M5 5l14 7z' } }],",
      '};',
      '',
    ].join('\n'),
  );
});

test('a long list of names becomes a union with one member per line', () => {
  const names = [
    'alpha',
    'bravo',
    'charlie',
    'delta',
    'echo',
    'foxtrot',
    'golf',
    'hotel',
    'india',
    'juliet',
    'kilo',
    'lima',
  ];
  const shapes = Object.fromEntries(
    names.map((name) => [name, [{ tag: 'path', attrs: { d: 'M1 1' } }]]),
  );
  const text = typescriptSource(shapes);
  assert.ok(text.includes("export type IconName =\n  | 'alpha'\n  | 'bravo'\n"), text);
  assert.ok(text.includes("\n  | 'lima';\n"), text);
});

test('a shape that does not fit in 100 columns is broken over lines', () => {
  const long = 'M'.padEnd(120, '1');
  const text = typescriptSource({ long: [{ tag: 'path', attrs: { d: long } }] });
  const expected = [
    '  long: [',
    '    {',
    "      tag: 'path',",
    '      attrs: {',
    `        d: '${long}',`,
    '      },',
    '    },',
    '  ],',
  ].join('\n');
  assert.ok(text.includes(expected), text);
});

test('the source is refused, naming the icon, when it cannot be rendered', () => {
  const refusals = [
    [{ Play: { ios: 'play.fill', svg: 'play.svg' } }, /icon "Play" must be lowerCamelCase/],
    [{ repeat: { ios: 'repeat', svg: 'repeat.svg' } }, /icon "repeat" is a Swift keyword/],
    [{ play: { ios: 'Play Fill', svg: 'play.svg' } }, /icon "play" needs an "ios" SF Symbol name/],
    [{ play: { svg: 'play.svg' } }, /icon "play" needs an "ios" SF Symbol name/],
    [{ play: { ios: 'play.fill' } }, /icon "play" needs an "svg" file name/],
    [{ play: { ios: 'play.fill', svg: '../play.svg' } }, /icon "play" needs an "svg" file name/],
    [
      {
        play: { ios: 'play.fill', svg: 'play.svg' },
        resume: { ios: 'play.fill', svg: 'play.svg' },
      },
      /"play" and "resume" both use the SF Symbol "play.fill"/,
    ],
    [{}, /at least one icon/],
    [[], /at least one icon/],
  ];
  for (const [source, message] of refusals) {
    assert.throws(() => parseIcons(JSON.stringify(source)), message);
  }
});

test('an icon without both platforms fails the build', async () => {
  await inScratchWithSources(async (root) => {
    await rewriteSource(root, (icons) => {
      delete icons.play.svg;
    });
    await assert.rejects(stale(root), /icon "play" needs an "svg" file name/);
    await rewriteSource(root, (icons) => {
      icons.play.svg = 'play.svg';
      delete icons.play.ios;
    });
    await assert.rejects(stale(root), /icon "play" needs an "ios" SF Symbol name/);
  });
});

test('the build names a missing svg file, an unused svg file and a missing licence', async () => {
  await inScratchWithSources(async (root) => {
    await rewriteSource(root, (icons) => {
      icons.play.svg = 'nope.svg';
    });
    await assert.rejects(
      stale(root),
      /icon "play" names packages\/icons\/svg\/nope\.svg, which does not exist/,
    );
    await assert.rejects(
      stale(root),
      /packages\/icons\/svg\/play\.svg is used by no icon|is used by no icon/,
    );
  });
  await inScratchWithSources(async (root) => {
    await rm(join(root, PACKAGE, 'LICENSE'));
    await assert.rejects(stale(root), /packages\/icons\/LICENSE is missing/);
  });
});

test('an svg that is not a plain Lucide drawing is refused', () => {
  assert.deepEqual(parseSvg(svgOf('<path d="M1 1h2" />'), 'a.svg'), [
    { tag: 'path', attrs: { d: 'M1 1h2' } },
  ]);
  const refusals = [
    [
      svgOf('<path d="M1 1" />', ROOT.replace('stroke-width="2"', 'stroke-width="3"')),
      /must be a Lucide svg/,
    ],
    [svgOf('<script>alert(1)</script>'), /holds markup other than self-closing shapes/],
    [svgOf('<image href="x" />'), /uses <image>/],
    [
      svgOf('<path d="M1 1" onclick="x()" />'),
      /attribute the icon component does not accept: onclick="x\(\)"/,
    ],
    [svgOf('<path d="M1 1&quot;" />'), /attribute the icon component does not accept/],
    [
      svgOf('<path d="M1 1" style="color:red" />'),
      /attribute the icon component does not accept: style=/,
    ],
    [svgOf('<path d="M1 1" href="x" />'), /attribute the icon component does not accept: href=/],
    [svgOf('<path d="M1 1" onload=\'x\' />'), /not written name="value"/],
    [svgOf('<path d="M1 1" onload=x />'), /not written name="value"/],
    [svgOf(''), /holds markup other than self-closing shapes/],
    ['<div></div>', /must be a Lucide svg/],
  ];
  for (const [text, message] of refusals) {
    assert.throws(() => parseSvg(text, 'a.svg'), message);
  }
});
