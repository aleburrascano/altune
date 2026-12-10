import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { join, relative, sep } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import ts from 'typescript';

const CLIENT_ROOT = fileURLToPath(new URL('..', import.meta.url));
const SOURCE_EXTENSIONS = /\.(ts|tsx)$/;
const SKIPPED_FILES = /(\.generated\.ts|\.d\.ts)$/;
const TEST_FILE =
  /(\.test\.tsx?|(^|[\\/])__tests__[\\/]|(^|[\\/])__mocks__[\\/]|(^|[\\/])jest[\\/])/;
const ID_NAME = /^(track|playlist|favorite|user|artist|album|job)(Id|Key)s?$/i;
const BRAND_MARKER = /\bbrand\b|Brand\]|__brand/i;
const RAW_STRING = /^(readonly\s+)?string(\[\])?$|^ReadonlyArray<string>$/;
const USAGE =
  'usage: castCensus.mjs [--list]   counts `as` casts by kind and raw-string ids in signatures over every tracked client .ts and .tsx file; --list prints every cast that is not `as const` as file:line';

function trackedSources(root) {
  const listed = execFileSync('git', ['ls-files', '-z', '--', '*.ts', '*.tsx'], {
    cwd: root,
    encoding: 'utf8',
  });
  return listed
    .split('\0')
    .filter((name) => SOURCE_EXTENSIONS.test(name) && !SKIPPED_FILES.test(name))
    .map((name) => join(root, name));
}

function parse(path) {
  const kind = path.endsWith('x') ? ts.ScriptKind.TSX : ts.ScriptKind.TS;
  return ts.createSourceFile(path, readFileSync(path, 'utf8'), ts.ScriptTarget.Latest, true, kind);
}

function visit(node, callback) {
  callback(node);
  ts.forEachChild(node, (child) => visit(child, callback));
}

function brandNamesIn(sourceFile) {
  const names = [];
  visit(sourceFile, (node) => {
    if (ts.isTypeAliasDeclaration(node) && BRAND_MARKER.test(node.type.getText(sourceFile))) {
      names.push(node.name.text);
    }
  });
  return names;
}

function castKind(node, sourceFile, brands) {
  const target = node.type.getText(sourceFile);
  if (target === 'const') return 'as const';
  if (brands.has(target)) return 'brand construction';
  if (target === 'unknown' || target === 'any') return 'as unknown/any';
  const inner = ts.isAsExpression(node.expression) ? node.expression : null;
  if (inner && inner.type.getText(sourceFile) === 'unknown') return 'double cast';
  return 'other type assertion';
}

function rawIdName(node, sourceFile) {
  const named =
    ts.isParameter(node) || ts.isPropertySignature(node) || ts.isPropertyDeclaration(node);
  if (!named || !node.type || !ts.isIdentifier(node.name)) return null;
  if (!ID_NAME.test(node.name.text)) return null;
  return RAW_STRING.test(node.type.getText(sourceFile)) ? node.name.text : null;
}

export function census(root = CLIENT_ROOT) {
  const files = trackedSources(root).map((path) => ({ path, source: parse(path) }));
  const brands = new Set(files.flatMap(({ source }) => brandNamesIn(source)));
  const casts = [];
  const rawIds = [];
  for (const { path, source } of files) {
    const file = relative(root, path).split(sep).join('/');
    const area = TEST_FILE.test(file) ? 'tests' : 'production';
    visit(source, (node) => {
      const line = source.getLineAndCharacterOfPosition(node.getStart()).line + 1;
      if (ts.isAsExpression(node) || ts.isTypeAssertionExpression(node)) {
        casts.push({ area, file, line, kind: castKind(node, source, brands) });
      }
      const name = rawIdName(node, source);
      if (name !== null) rawIds.push({ area, file, line, name });
    });
  }
  return { brands: [...brands].sort(), casts, rawIds };
}

function tally(sites, keyOf) {
  const counts = new Map();
  for (const site of sites) counts.set(keyOf(site), (counts.get(keyOf(site)) ?? 0) + 1);
  return [...counts.entries()].sort(([a], [b]) => a.localeCompare(b));
}

function table(title, sites, keyOf) {
  return [
    `| ${title} | count |`,
    '| --- | ---: |',
    ...tally(sites, keyOf).map(([key, count]) => `| ${key} | ${count} |`),
    `| **total** | ${sites.length} |`,
  ];
}

export function render({ brands, casts, rawIds }) {
  return [
    `brands: ${brands.join(', ')}`,
    '',
    ...table('as casts (area, kind)', casts, (s) => `${s.area}, ${s.kind}`),
    '',
    ...table('raw-string ids in signatures (area, name)', rawIds, (s) => `${s.area}, ${s.name}`),
  ].join('\n');
}

export function listCasts({ casts }) {
  return casts
    .filter((site) => site.kind !== 'as const')
    .map((site) => `${site.file}:${site.line}\t${site.kind}`)
    .join('\n');
}

export function main(argv) {
  if (argv.some((arg) => arg !== '--list')) {
    process.stderr.write(`${USAGE}\n`);
    return 2;
  }
  const result = census();
  process.stdout.write(`${argv.includes('--list') ? listCasts(result) : render(result)}\n`);
  return 0;
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
  process.exitCode = main(process.argv.slice(2));
}
