import { mkdir, readdir, readFile, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseSvg } from './svg.mjs';
import { typescriptSource } from './typescript.mjs';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));
const PACKAGE_PATH = 'packages/icons';
const SOURCE_PATH = `${PACKAGE_PATH}/icons.json`;
const SVG_DIRECTORY = `${PACKAGE_PATH}/svg`;
const LICENSE_PATH = `${PACKAGE_PATH}/LICENSE`;
const SWIFT_PATH = 'apps/ios/AltuneKit/Sources/AltuneIcons/Icon.swift';
const TYPESCRIPT_PATH = 'apps/web/src/generated/icons.ts';
const NAME_PATTERN = /^[a-z][a-zA-Z0-9]*$/;
const SYMBOL_PATTERN = /^[a-z0-9]+(\.[a-z0-9]+)*$/;
const SVG_FILE_PATTERN = /^[a-z0-9]+(-[a-z0-9]+)*\.svg$/;
const SWIFT_KEYWORDS = new Set([
  'as',
  'break',
  'case',
  'catch',
  'class',
  'continue',
  'default',
  'defer',
  'deinit',
  'do',
  'else',
  'enum',
  'extension',
  'fallthrough',
  'false',
  'for',
  'func',
  'guard',
  'if',
  'import',
  'in',
  'init',
  'inout',
  'internal',
  'is',
  'let',
  'nil',
  'operator',
  'private',
  'protocol',
  'public',
  'repeat',
  'rethrows',
  'return',
  'self',
  'static',
  'struct',
  'subscript',
  'super',
  'switch',
  'throw',
  'throws',
  'true',
  'try',
  'var',
  'where',
  'while',
]);

export const OUTPUTS = [
  { platform: 'swift', path: SWIFT_PATH },
  { platform: 'typescript', path: TYPESCRIPT_PATH },
];

function problemsOf(icons) {
  const problems = [];
  const symbolOwners = new Map();
  for (const [name, glyphs] of Object.entries(icons)) {
    if (!NAME_PATTERN.test(name)) {
      problems.push(`icon "${name}" must be lowerCamelCase`);
    }
    if (SWIFT_KEYWORDS.has(name)) {
      problems.push(`icon "${name}" is a Swift keyword`);
    }
    const symbol = glyphs?.ios;
    if (typeof symbol !== 'string' || !SYMBOL_PATTERN.test(symbol)) {
      problems.push(`icon "${name}" needs an "ios" SF Symbol name such as "play.fill"`);
    } else if (symbolOwners.has(symbol)) {
      problems.push(
        `icons "${symbolOwners.get(symbol)}" and "${name}" both use the SF Symbol "${symbol}"`,
      );
    } else {
      symbolOwners.set(symbol, name);
    }
    if (typeof glyphs?.svg !== 'string' || !SVG_FILE_PATTERN.test(glyphs.svg)) {
      problems.push(`icon "${name}" needs an "svg" file name such as "play.svg"`);
    }
  }
  return problems;
}

export function parseIcons(text) {
  const icons = JSON.parse(text);
  if (
    icons === null ||
    typeof icons !== 'object' ||
    Array.isArray(icons) ||
    Object.keys(icons).length === 0
  ) {
    throw new Error(`${SOURCE_PATH} must be an object with at least one icon`);
  }
  const problems = problemsOf(icons);
  if (problems.length > 0) {
    throw new Error(problems.join('\n'));
  }
  return icons;
}

export function swiftSource(icons) {
  const names = Object.keys(icons).sort();
  const cases = names.map((name) => `    case ${name}`).join('\n');
  const symbols = names.map((name) => `        case .${name}: "${icons[name].ios}"`).join('\n');
  return [
    'public enum Icon: String, CaseIterable, Sendable {',
    cases,
    '',
    '    public var systemName: String {',
    '        switch self {',
    symbols,
    '        }',
    '    }',
    '}',
    '',
  ].join('\n');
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

async function readSvgFiles(repoRoot) {
  const directory = join(repoRoot, SVG_DIRECTORY);
  try {
    return (await readdir(directory)).sort();
  } catch (error) {
    if (error.code === 'ENOENT') {
      return [];
    }
    throw error;
  }
}

async function readSources(repoRoot) {
  const icons = parseIcons(await readFile(join(repoRoot, SOURCE_PATH), 'utf8'));
  const files = await readSvgFiles(repoRoot);
  const referenced = new Set(Object.values(icons).map(({ svg }) => svg));
  const problems = [];
  if ((await readOrNull(join(repoRoot, LICENSE_PATH))) === null) {
    problems.push(
      `${LICENSE_PATH} is missing; the Lucide licence notice must ship with the svg files`,
    );
  }
  for (const [name, { svg }] of Object.entries(icons)) {
    if (!files.includes(svg)) {
      problems.push(`icon "${name}" names ${SVG_DIRECTORY}/${svg}, which does not exist`);
    }
  }
  for (const file of files) {
    if (!referenced.has(file)) {
      problems.push(`${SVG_DIRECTORY}/${file} is used by no icon`);
    }
  }
  if (problems.length > 0) {
    throw new Error(problems.join('\n'));
  }
  const shapesByFile = new Map();
  for (const file of referenced) {
    shapesByFile.set(
      file,
      parseSvg(
        await readFile(join(repoRoot, SVG_DIRECTORY, file), 'utf8'),
        `${SVG_DIRECTORY}/${file}`,
      ),
    );
  }
  return { icons, shapesByFile };
}

function render({ icons, shapesByFile }) {
  const shapesByName = Object.fromEntries(
    Object.entries(icons).map(([name, { svg }]) => [name, shapesByFile.get(svg)]),
  );
  return new Map([
    [SWIFT_PATH, swiftSource(icons)],
    [TYPESCRIPT_PATH, typescriptSource(shapesByName)],
  ]);
}

export async function build(repoRoot = REPO_ROOT) {
  for (const [path, text] of render(await readSources(repoRoot))) {
    const target = join(repoRoot, path);
    await mkdir(dirname(target), { recursive: true });
    await writeFile(target, text);
  }
}

export async function stale(repoRoot = REPO_ROOT) {
  const differing = [];
  for (const [path, text] of render(await readSources(repoRoot))) {
    if ((await readOrNull(join(repoRoot, path))) !== text) {
      differing.push(path);
    }
  }
  return differing;
}
