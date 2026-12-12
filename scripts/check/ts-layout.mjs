#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { posix } from 'node:path';

const usage =
  'usage: ts-layout.mjs   run inside a checkout: fails when 3 or more source files in one folder of apps/web, apps/expo, apps/dashboard or packages/* share a name prefix (file layout rule 3); exit 0 pass, 1 fail, 2 usage';
if (process.argv.length > 2) {
  console.error(usage);
  process.exit(2);
}

const ROOTS = ['apps/web', 'apps/expo', 'apps/dashboard', 'packages'];
const SOURCE = /\.(ts|tsx|js|jsx|mjs|cjs)$/;
const NOT_SOURCE_FOLDER = /(^|\/)(__tests__|__mocks__|node_modules|testdata)(\/|$)|(^|\/)\./;
const TEST_FILE = /\.(test|spec)\.[a-z]+$/;
const PREFIX_LIMIT = 3;
const FIRST_HUMP = /^(?:[A-Z]+(?=[A-Z][a-z])|[A-Z]?[a-z0-9]+|[A-Z]+)/;
const HOOK_MARKER = /^use(?=[A-Z])/;
const EXPO_README = 'apps/expo/src/README.md';

function readmeFor(folder) {
  const [top, name] = folder.split('/');
  if (folder.startsWith('apps/expo')) return EXPO_README;
  return `${top}/${name}/README.md`;
}

function git(args) {
  try {
    return execFileSync('git', args, { encoding: 'utf8', maxBuffer: 1 << 28 });
  } catch (err) {
    console.error(
      `ts-layout: git ${args[0]} failed, so nothing was checked: ${err.message.split('\n')[0]}`,
    );
    process.exit(2);
  }
}

function stemOf(name) {
  return name.split('.')[0];
}

function prefixOf(name) {
  const beforeDash = stemOf(name)
    .split('-')[0]
    .replace(/^[^A-Za-z0-9]+/, '')
    .replace(HOOK_MARKER, '');
  const hump = FIRST_HUMP.exec(beforeDash);
  return (hump ? hump[0] : beforeDash).toLowerCase();
}

const tracked = git(['ls-files', '-z', '--', ...ROOTS])
  .split('\0')
  .filter(Boolean);
const byFolder = new Map();
for (const file of tracked) {
  const folder = posix.dirname(file);
  const name = posix.basename(file);
  if (!SOURCE.test(name) || TEST_FILE.test(name) || NOT_SOURCE_FOLDER.test(folder)) continue;
  if (!byFolder.has(folder)) byFolder.set(folder, []);
  byFolder.get(folder).push(name);
}

const problems = [];
let scanned = 0;
for (const [folder, names] of [...byFolder].sort(([a], [b]) => (a < b ? -1 : 1))) {
  scanned += names.length;
  const byPrefix = new Map();
  for (const name of names) {
    const prefix = prefixOf(name);
    if (!byPrefix.has(prefix)) byPrefix.set(prefix, { stems: new Set(), files: [] });
    const group = byPrefix.get(prefix);
    group.stems.add(stemOf(name));
    group.files.push(name);
  }
  for (const [prefix, group] of [...byPrefix].sort(([a], [b]) => (a < b ? -1 : 1))) {
    if (group.stems.size < PREFIX_LIMIT) continue;
    const files = group.files.sort().join(', ');
    const head = `${folder}/${group.files.sort()[0]}: file layout rule 3: ${group.stems.size} files share the prefix "${prefix}" (${files})`;
    const fix =
      prefix === posix.basename(folder).toLowerCase()
        ? 'drop the repeated folder name from the file names'
        : 'move the group into its own folder, or name each file for what it does';
    problems.push(`${head}; ${fix} (read File layout in ${readmeFor(folder)})`);
  }
}

for (const line of problems) console.log(line);
console.log(`file layout violations: ${problems.length}`);
if (problems.length > 0) process.exit(1);
console.log(
  `ts-layout: ${scanned} source files in ${byFolder.size} folders, no 3 share a name prefix`,
);
