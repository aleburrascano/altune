import { mkdir, readdir, readFile, rm, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { formatSwift } from './format.mjs';
import { parseSource } from './source.mjs';
import { renderSwift } from './swift.mjs';
import { renderTypescript } from './typescript.mjs';
import { sourceFilter, usageProblems } from './usage.mjs';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));
const SOURCE_DIR = 'packages/strings/en';
const WEB_OUTPUT = 'apps/web/src/generated/strings.ts';
const SWIFT_DIR = 'apps/ios/AltuneKit/Sources/AltuneStrings';
const SWIFT_FORMAT_CONFIG = 'apps/ios/.swift-format';
const SWIFT_OUTPUT = /^Strings(\+[A-Za-z0-9]+)?\.swift$/;
const SKIPPED_DIRECTORIES = ['.build', 'DerivedData', 'node_modules'];
const SCANNED = [
  { platform: 'web', root: 'apps/web/src' },
  { platform: 'ios', root: 'apps/ios' },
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

export function outputsOf(entries, repoRoot = REPO_ROOT) {
  const outputs = new Map([[WEB_OUTPUT, renderTypescript(entries)]]);
  const configuration = join(repoRoot, SWIFT_FORMAT_CONFIG);
  for (const [name, text] of renderSwift(entries)) {
    outputs.set(`${SWIFT_DIR}/${name}`, formatSwift(text, configuration));
  }
  return outputs;
}

async function swiftOnDisk(repoRoot) {
  try {
    const names = await readdir(join(repoRoot, SWIFT_DIR));
    return names.filter((name) => SWIFT_OUTPUT.test(name)).map((name) => `${SWIFT_DIR}/${name}`);
  } catch (error) {
    if (error.code === 'ENOENT') {
      return [];
    }
    throw error;
  }
}

export async function build(repoRoot = REPO_ROOT) {
  const entries = await readEntries(repoRoot);
  const outputs = outputsOf(entries, repoRoot);
  for (const path of await swiftOnDisk(repoRoot)) {
    if (!outputs.has(path)) {
      await rm(join(repoRoot, path));
    }
  }
  for (const [path, text] of outputs) {
    await mkdir(dirname(join(repoRoot, path)), { recursive: true });
    await writeFile(join(repoRoot, path), text);
  }
  return { keys: entries.length, files: [...outputs.keys()] };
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
  const outputs = outputsOf(await readEntries(repoRoot), repoRoot);
  const differing = [];
  for (const [path, text] of outputs) {
    if (text !== (await readOrNull(join(repoRoot, path)))) {
      differing.push(path);
    }
  }
  for (const path of await swiftOnDisk(repoRoot)) {
    if (!outputs.has(path)) {
      differing.push(path);
    }
  }
  return differing.sort();
}

async function walk(dir, prefix = '') {
  const found = [];
  for (const item of await readdir(dir, { withFileTypes: true })) {
    const name = `${prefix}${item.name}`;
    if (item.isDirectory()) {
      if (!SKIPPED_DIRECTORIES.includes(item.name)) {
        found.push(...(await walk(join(dir, item.name), `${name}/`)));
      }
    } else {
      found.push(name);
    }
  }
  return found;
}

async function sourceFiles({ platform, root }, repoRoot) {
  const names = await walk(join(repoRoot, root));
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
