#!/usr/bin/env node
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { ErrorCatalogError, readErrorCatalog } from '../spec/errors.mjs';

const usage =
  "usage: error-catalog.mjs [root]   holds the error catalog, spec/errors/codes.json, to the code: every code's Go identifier is used outside generated and test files by exactly the modules its returnedBy lists; the openapi Problem.code enum is the catalog's problem spellings in the same order; no web or iOS source compares a code to a string literal; exit 0 pass, 1 a rule is broken, 2 usage or unreadable tree";

if (process.argv.length > 3) {
  console.error(usage);
  process.exit(2);
}
const root = process.argv[2] ?? process.cwd();

const SKIP_DIRS = new Set([
  'node_modules',
  '.build',
  '.git',
  'dist',
  '__tests__',
  'generated',
  'Generated',
  'Tests',
  'AltuneTests',
  'AltuneUITests',
]);
const OPENAPI = 'apps/api/openapi.json';

function fatal(message) {
  console.error(`error-catalog: ${message}`);
  process.exit(2);
}

function walk(dir, keep, out = []) {
  let entries;
  try {
    entries = readdirSync(join(root, dir), { withFileTypes: true });
  } catch (err) {
    fatal(`cannot read ${dir}, so nothing was checked: ${err.message}`);
  }
  for (const entry of entries) {
    const path = `${dir}/${entry.name}`;
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) walk(path, keep, out);
    } else if (entry.isFile() && keep(entry.name)) {
      out.push(path);
    }
  }
  return out;
}

function read(path) {
  return readFileSync(join(root, path), 'utf8');
}

const isGoSource = (name) =>
  name.endsWith('.go') && !name.endsWith('.generated.go') && !name.endsWith('_test.go');
const isWebSource = (name) => /\.tsx?$/.test(name) && !/\.(test|generated)\.tsx?$/.test(name);
const isSwiftSource = (name) => name.endsWith('.swift') && !name.endsWith('.generated.swift');

function moduleOf(path) {
  const [, , first, second] = path.split('/').slice(0, -1);
  const grouped = first === 'platform' || first === 'shared';
  if (first === undefined || (grouped && second === undefined))
    fatal(
      `${path} is not inside a module folder, so its use of an error code cannot be attributed to a module; move it into one`,
    );
  return grouped ? `apps/api/${first}/${second}` : `apps/api/${first}`;
}

const canNameAuthKinds = (path, source) =>
  path.startsWith('apps/api/auth/') || source.includes('"altune/api/auth');

function goReferences(identifiers) {
  const found = new Map();
  for (const path of walk('apps/api', isGoSource)) {
    const source = read(path);
    const pattern = canNameAuthKinds(path, source)
      ? /\b(?:Code|Kind)[A-Za-z0-9]+\b/g
      : /\bCode[A-Za-z0-9]+\b/g;
    for (const match of source.matchAll(pattern)) {
      if (!identifiers.has(match[0])) continue;
      if (!found.has(match[0])) found.set(match[0], new Set());
      found.get(match[0]).add(moduleOf(path));
    }
  }
  return found;
}

function checkGo(catalog, problems) {
  const references = goReferences(new Set(catalog.codes.map((entry) => entry.go)));
  for (const entry of catalog.codes) {
    const actual = references.get(entry.go);
    if (actual === undefined) {
      problems.push(
        `${entry.code} (${entry.go}) is never used outside generated and test files, so the server cannot return it; remove it from spec/errors/codes.json or return it`,
      );
      continue;
    }
    for (const folder of [...actual].sort()) {
      if (!entry.returnedBy.includes(folder))
        problems.push(
          `${entry.code} (${entry.go}) is returned from ${folder}, which its returnedBy does not list; add it to spec/errors/codes.json, or stop returning the code there`,
        );
    }
    for (const folder of entry.returnedBy) {
      if (!actual.has(folder))
        problems.push(
          `${entry.code} lists ${folder} in returnedBy, but ${folder} never uses ${entry.go} outside generated and test files; remove it from returnedBy`,
        );
    }
  }
}

function spellingsOf(entry) {
  return entry.legacy === undefined ? [entry.code] : [entry.legacy, entry.code];
}

function checkOpenapi(catalog, problems) {
  let listed;
  try {
    listed = JSON.parse(read(OPENAPI)).components.schemas.Problem.properties.code.enum;
  } catch (err) {
    fatal(`${OPENAPI} has no Problem.code enum to read, so nothing was checked: ${err.message}`);
  }
  const expected = catalog.codes
    .filter((entry) => entry.surface === 'problem')
    .flatMap(spellingsOf);
  const missing = expected.filter((code) => !listed.includes(code));
  const extra = listed.filter((code) => !expected.includes(code));
  for (const code of missing)
    problems.push(
      `${OPENAPI} Problem.code does not list ${code}, which the catalog has; regenerate the spec from Go`,
    );
  for (const code of extra)
    problems.push(
      `${OPENAPI} Problem.code lists ${code}, which the catalog does not have; add it to spec/errors/codes.json or stop returning it`,
    );
  if (missing.length === 0 && extra.length === 0) {
    const length = Math.max(listed.length, expected.length);
    for (let at = 0; at < length; at += 1) {
      if (listed[at] === expected[at]) continue;
      problems.push(
        `${OPENAPI} Problem.code has ${listed[at] ?? 'nothing'} at position ${at} where the catalog has ${expected[at] ?? 'nothing'}; the two lists must be the same, in the same order`,
      );
      break;
    }
  }
}

function escaped(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function literalPatterns(code, platform) {
  const quoted = `["']${escaped(code)}["']`;
  if (code.includes('.')) return [new RegExp(quoted)];
  const named = '[A-Za-z_]*[Cc]ode\\w*\\)?';
  const patterns = [
    new RegExp(`${named}\\s*(?:===|!==|==|!=)\\s*${quoted}`),
    new RegExp(`${quoted}\\s*(?:===|!==|==|!=)\\s*${named}`),
  ];
  if (platform === 'iOS') patterns.push(new RegExp(`\\bcase\\s+${quoted}`));
  return patterns;
}

function checkClients(catalog, problems) {
  const dirs = [
    ['web', ['apps/web/src'], isWebSource],
    ['iOS', ['apps/ios/Altune', 'apps/ios/AltuneKit/Sources'], isSwiftSource],
  ];
  const spellings = [...new Set(catalog.codes.flatMap(spellingsOf))];
  for (const [platform, folders, keep] of dirs) {
    const patterns = spellings.map((code) => ({ code, patterns: literalPatterns(code, platform) }));
    for (const path of folders.flatMap((folder) => walk(folder, keep))) {
      const lines = read(path).split('\n');
      lines.forEach((line, index) => {
        for (const { code, patterns: matchers } of patterns) {
          if (matchers.some((matcher) => matcher.test(line))) {
            problems.push(
              `${path}:${index + 1} compares ${platform} code to the string "${code}"; use the generated ${platform === 'web' ? 'API_ERROR or AUTH_ERROR constant' : 'ApiErrorCode or AuthErrorCode case'}, so a renamed code is a compile error`,
            );
          }
        }
      });
    }
  }
}

function main() {
  let catalog;
  try {
    catalog = readErrorCatalog(root);
  } catch (err) {
    if (err instanceof ErrorCatalogError)
      fatal(`spec/errors/codes.json is not valid, so nothing was checked: ${err.message}`);
    throw err;
  }
  const problems = [];
  checkGo(catalog, problems);
  checkOpenapi(catalog, problems);
  checkClients(catalog, problems);
  if (problems.length > 0) {
    for (const problem of problems) console.error(`error-catalog: ${problem}`);
    console.error(`error-catalog: ${problems.length} rule violation(s)`);
    process.exit(1);
  }
  console.log(
    `error-catalog: ${catalog.codes.length} codes are used by the server, listed by openapi in the catalog's order, and never compared as strings by web or iOS`,
  );
}

main();
