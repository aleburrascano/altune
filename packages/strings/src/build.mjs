import { mkdir, readFile, readdir, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseSource } from './source.mjs';
import { renderSwift } from './swift.mjs';
import { renderTypescript } from './typescript.mjs';
import { sourceFilter, usageProblems } from './usage.mjs';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));
const SOURCE_DIR = 'packages/strings/en';
const SCANNED = [
  { platform: 'web', root: 'apps/web/src' },
  { platform: 'ios', root: 'apps/ios' },
];

export const OUTPUTS = [
  { platform: 'web', path: 'apps/web/src/generated/strings.ts', render: renderTypescript },
  {
    platform: 'ios',
    path: 'apps/ios/AltuneKit/Sources/AltuneStrings/Strings.swift',
    render: renderSwift,
  },
];

export async function readEntries(repoRoot = REPO_ROOT) {
  const dir = join(repoRoot, SOURCE_DIR);
  const names = (await readdir(dir)).filter((name) => name.endsWith('.json')).sort();
  const files = await Promise.all(
    names.map(async (name) => ({
      area: name.slice(0, -'.json'.length),
      text: await readFile(join(dir, name), 'utf8'),
    })),
  );
  return parseSource(files);
}

export async function build(repoRoot = REPO_ROOT) {
  const entries = await readEntries(repoRoot);
  for (const { path, render } of OUTPUTS) {
    await mkdir(dirname(join(repoRoot, path)), { recursive: true });
    await writeFile(join(repoRoot, path), render(entries));
  }
  return entries.length;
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
  const entries = await readEntries(repoRoot);
  const differing = [];
  for (const { path, render } of OUTPUTS) {
    if (render(entries) !== (await readOrNull(join(repoRoot, path)))) {
      differing.push(path);
    }
  }
  return differing;
}

async function sourceFiles({ platform, root }, repoRoot) {
  const names = await readdir(join(repoRoot, root), { recursive: true });
  const wanted = names.filter((name) => sourceFilter(platform, name));
  return Promise.all(
    wanted.map(async (name) => ({
      platform,
      text: await readFile(join(repoRoot, root, name), 'utf8'),
    })),
  );
}

export async function usage(repoRoot = REPO_ROOT) {
  const entries = await readEntries(repoRoot);
  const files = (await Promise.all(SCANNED.map((scan) => sourceFiles(scan, repoRoot)))).flat();
  return { count: entries.length, problems: usageProblems(entries, files) };
}
