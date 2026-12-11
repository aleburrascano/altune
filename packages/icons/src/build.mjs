import { readFile, mkdir, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const REPO_ROOT = fileURLToPath(new URL('../../..', import.meta.url));
const SOURCE_PATH = 'packages/icons/icons.json';
const SWIFT_PATH = 'apps/ios/AltuneKit/Sources/AltuneIcons/Icon.swift';
const NAME_PATTERN = /^[a-z][a-zA-Z0-9]*$/;
const SYMBOL_PATTERN = /^[a-z0-9]+(\.[a-z0-9]+)*$/;
const SWIFT_KEYWORDS = new Set([
  'as', 'break', 'case', 'catch', 'class', 'continue', 'default', 'defer', 'deinit', 'do', 'else',
  'enum', 'extension', 'fallthrough', 'false', 'for', 'func', 'guard', 'if', 'import', 'in', 'init',
  'inout', 'internal', 'is', 'let', 'nil', 'operator', 'private', 'protocol', 'public', 'repeat',
  'rethrows', 'return', 'self', 'static', 'struct', 'subscript', 'super', 'switch', 'throw',
  'throws', 'true', 'try', 'var', 'where', 'while',
]);

export const OUTPUTS = [{ platform: 'swift', path: SWIFT_PATH }];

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
      continue;
    }
    if (symbolOwners.has(symbol)) {
      problems.push(`icons "${symbolOwners.get(symbol)}" and "${name}" both use the SF Symbol "${symbol}"`);
    }
    symbolOwners.set(symbol, name);
  }
  return problems;
}

export function parseIcons(text) {
  const icons = JSON.parse(text);
  if (icons === null || typeof icons !== 'object' || Array.isArray(icons) || Object.keys(icons).length === 0) {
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

async function readIcons(repoRoot) {
  return parseIcons(await readFile(join(repoRoot, SOURCE_PATH), 'utf8'));
}

export async function build(repoRoot = REPO_ROOT) {
  const icons = await readIcons(repoRoot);
  const target = join(repoRoot, SWIFT_PATH);
  await mkdir(dirname(target), { recursive: true });
  await writeFile(target, swiftSource(icons));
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
  const icons = await readIcons(repoRoot);
  const committed = await readOrNull(join(repoRoot, SWIFT_PATH));
  return committed === swiftSource(icons) ? [] : [SWIFT_PATH];
}
