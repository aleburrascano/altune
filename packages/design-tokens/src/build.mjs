import { mkdtemp, readFile, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import StyleDictionary from 'style-dictionary';
import { assertFonts } from './fonts.mjs';
import { formats } from './formats.mjs';
import { createTransforms } from './transforms.mjs';

const PACKAGE_ROOT = fileURLToPath(new URL('..', import.meta.url));
const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));
const SOURCES = ['color', 'dimension', 'typography', 'effects'].map((name) =>
  join(PACKAGE_ROOT, 'tokens', `${name}.json`),
);

const FONTS_DIR = join(PACKAGE_ROOT, 'fonts');
const TYPOGRAPHY = join(PACKAGE_ROOT, 'tokens', 'typography.json');

export const OUTPUTS = [
  { platform: 'css', path: 'apps/web/src/generated/tokens.css' },
  { platform: 'typescript', path: 'apps/expo/src/shared/ui/core/theme/tokens.generated.ts' },
  { platform: 'swift', path: 'packages/design-tokens/generated/swift/Tokens.swift' },
];

function platformsFor(outRoot) {
  return Object.fromEntries(
    OUTPUTS.map(({ platform, path }) => [
      platform,
      {
        transforms: ['altune/name', `altune/${platform}`],
        buildPath: `${outRoot}/`,
        files: [{ destination: path, format: `altune/${platform}` }],
      },
    ]),
  );
}

async function buildInto(outRoot) {
  await assertFonts(FONTS_DIR, TYPOGRAPHY);
  const problems = [];
  const dictionary = new StyleDictionary({
    usesDtcg: true,
    source: SOURCES,
    log: { warnings: 'error', verbosity: 'silent' },
    hooks: { transforms: createTransforms(problems), formats },
    platforms: platformsFor(outRoot),
  });
  try {
    await dictionary.hasInitialized;
    await dictionary.buildAllPlatforms();
  } catch (error) {
    if (problems.length === 0) {
      throw error;
    }
    throw new Error([...new Set(problems)].join('\n'), { cause: error });
  }
}

export async function build(outRoot = REPO_ROOT) {
  await buildInto(outRoot);
}

async function readOrNull(path) {
  try {
    return await readFile(path, 'utf8');
  } catch (error) {
    if (error.code === 'ENOENT') {
      return null;
    }
    throw error;
  }
}

export async function stale(repoRoot = REPO_ROOT) {
  const scratch = await mkdtemp(join(tmpdir(), 'design-tokens-'));
  try {
    await buildInto(scratch);
    const differing = [];
    for (const { path } of OUTPUTS) {
      const [fresh, committed] = await Promise.all([
        readFile(join(scratch, path), 'utf8'),
        readOrNull(join(repoRoot, path)),
      ]);
      if (fresh !== committed) {
        differing.push(path);
      }
    }
    return differing;
  } finally {
    await rm(scratch, { recursive: true, force: true });
  }
}
