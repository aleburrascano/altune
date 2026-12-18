#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { posix } from 'node:path';

const usage =
  'usage: claude-md.mjs   run inside a checkout: fails unless the root has a CLAUDE.md of 1 to 15 lines that holds more than the README import, each app under apps/ (an area) and every module README (a README.md under apps/<app>/ or packages/, outside scripts/, checks/, __tests__/, testdata/ and fixtures/ folders) has a CLAUDE.md beside it, and every CLAUDE.md but the root one is a regular file that is exactly "@README.md" beside a README.md; exit 0 pass, 1 fail, 2 usage';
if (process.argv.length > 2) {
  console.error(usage);
  process.exit(2);
}

const ROOT_DOC = 'CLAUDE.md';
const MAX_ROOT_LINES = 15;
const IMPORT = '@README.md\n';
const SYMLINK = '120000';
const NOT_MODULE_FOLDERS = new Set(['scripts', 'checks', '__tests__', 'testdata', 'fixtures']);
const RULE = `the root CLAUDE.md holds at most ${MAX_ROOT_LINES} lines, and each area and module CLAUDE.md is exactly "@README.md", so each command and trap has one home, the README`;

function git(args) {
  try {
    return execFileSync('git', args, { encoding: 'utf8', maxBuffer: 1 << 28 });
  } catch (err) {
    console.error(
      `claude-md: git ${args[0]} failed, so nothing was checked: ${err.message.split('\n')[0]}`,
    );
    process.exit(2);
  }
}

const modeOf = new Map(
  git(['ls-files', '-s', '-z'])
    .split('\0')
    .filter(Boolean)
    .map((record) => {
      const tab = record.indexOf('\t');
      return [record.slice(tab + 1), record.slice(0, tab).split(' ')[0]];
    }),
);
const tracked = [...modeOf.keys()];

const areas = [
  ...new Set(
    tracked
      .filter((file) => /^apps\/[^/]+\/./.test(file))
      .map((file) => file.split('/').slice(0, 2).join('/')),
  ),
].sort();
const areaDocs = new Set(areas.map((area) => `${area}/CLAUDE.md`));

function isModuleReadme(file) {
  if (posix.basename(file) !== 'README.md') return false;
  const dir = posix.dirname(file);
  if (!/^(apps\/[^/]+|packages)\/./.test(dir)) return false;
  return !dir.split('/').some((part) => NOT_MODULE_FOLDERS.has(part));
}

function read(file) {
  try {
    return readFileSync(file, 'utf8');
  } catch (err) {
    if (err.code === 'ENOENT') return null;
    console.error(`claude-md: cannot read ${file} (${err.code}), so nothing was checked`);
    process.exit(2);
  }
}

function lineCount(text) {
  return text === '' ? 0 : text.replace(/\n$/, '').split('\n').length;
}

function holdsOnlyTheImport(text) {
  return text
    .split('\n')
    .map((line) => line.trim())
    .every((line) => line === '' || line === IMPORT.trim());
}

function rootProblem() {
  if (modeOf.get(ROOT_DOC) === SYMLINK) return 'is a symlink; the root needs a regular CLAUDE.md';
  const text = modeOf.has(ROOT_DOC) ? read(ROOT_DOC) : null;
  if (text === null)
    return `missing; the root needs a CLAUDE.md of at most ${MAX_ROOT_LINES} lines with what applies everywhere`;
  if (holdsOnlyTheImport(text))
    return 'holds no rules; the root needs what applies everywhere, not only the README import';
  if (lineCount(text) > MAX_ROOT_LINES)
    return `${lineCount(text)} lines; the root holds at most ${MAX_ROOT_LINES}, so move the rest to a README or a check`;
  return null;
}

function importProblem(doc) {
  const readme = posix.join(posix.dirname(doc), 'README.md');
  if (!modeOf.has(doc))
    return `missing; add it holding exactly "@README.md" so an agent working here reads ${readme}`;
  if (modeOf.get(doc) === SYMLINK)
    return 'is a symlink; it must be a regular file holding exactly "@README.md"';
  if (read(doc) !== IMPORT)
    return `is not exactly the one line "@README.md"; put commands, traps and rules in ${readme}`;
  if (!modeOf.has(readme)) return `imports ${readme}, which is not tracked`;
  return null;
}

const importDocs = new Set([
  ...areaDocs,
  ...tracked.filter((file) => posix.basename(file) === 'CLAUDE.md' && file !== ROOT_DOC),
  ...tracked.filter(isModuleReadme).map((file) => posix.join(posix.dirname(file), 'CLAUDE.md')),
]);

const problems = [
  [ROOT_DOC, rootProblem()],
  ...[...importDocs].map((doc) => [doc, importProblem(doc)]),
].filter(([, problem]) => problem !== null);

if (problems.length > 0) {
  for (const [doc, problem] of problems) console.log(`✘ claude-md: ${doc}: ${problem}`);
  console.log(`claude-md: ${problems.length} problem(s); ${RULE}`);
  process.exit(1);
}
console.log(
  `claude-md: the root, ${areaDocs.size} areas and ${importDocs.size - areaDocs.size} module CLAUDE.md files follow the rule`,
);
