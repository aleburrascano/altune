#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { posix } from 'node:path';

const usage =
  'usage: claude-md.mjs   run inside a checkout: fails unless the root and each app under apps/ (an area) has a CLAUDE.md of 1 to 15 lines that holds more than the README import, every module README (a README.md under apps/<app>/ or packages/, outside scripts/, checks/, __tests__/, testdata/ and fixtures/ folders) has a CLAUDE.md beside it, and every other CLAUDE.md is a regular file that is exactly "@README.md" beside a README.md; exit 0 pass, 1 fail, 2 usage';
if (process.argv.length > 2) {
  console.error(usage);
  process.exit(2);
}

const MAX_LINES = 15;
const IMPORT = '@README.md\n';
const NOT_MODULE_FOLDERS = new Set(['scripts', 'checks', '__tests__', 'testdata', 'fixtures']);
const RULE =
  'the root and each apps/<app> CLAUDE.md hold that place\'s commands and traps in at most 15 lines, and each module CLAUDE.md is exactly "@README.md"';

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
const areaDocs = new Set(['CLAUDE.md', ...areas.map((area) => `${area}/CLAUDE.md`)]);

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

function contentLines(text) {
  return text
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line !== '');
}

const problems = [];

for (const doc of areaDocs) {
  const where = doc === 'CLAUDE.md' ? 'the root' : `the area ${posix.dirname(doc)}`;
  const text = modeOf.has(doc) && modeOf.get(doc) !== '120000' ? read(doc) : null;
  if (modeOf.get(doc) === '120000') {
    problems.push(`${doc}: is a symlink; ${where} needs a regular CLAUDE.md`);
  } else if (text === null) {
    problems.push(
      `${doc}: missing; ${where} needs a CLAUDE.md of at most ${MAX_LINES} lines with its commands and traps`,
    );
  } else if (contentLines(text).every((line) => line === IMPORT.trim())) {
    problems.push(
      `${doc}: holds no commands; ${where} needs its commands and traps, not only the README import`,
    );
  } else if (lineCount(text) > MAX_LINES) {
    problems.push(
      `${doc}: ${lineCount(text)} lines; ${where} holds at most ${MAX_LINES}, so move the rest to a README or a check`,
    );
  }
}

for (const file of tracked) {
  if (posix.basename(file) !== 'CLAUDE.md' || areaDocs.has(file)) continue;
  const readme = posix.join(posix.dirname(file), 'README.md');
  if (modeOf.get(file) === '120000') {
    problems.push(
      `${file}: is a symlink; a module CLAUDE.md is a regular file holding exactly "@README.md"`,
    );
  } else if (read(file) !== IMPORT) {
    problems.push(
      `${file}: a module CLAUDE.md holds exactly the line "@README.md"; put anything else in ${readme}`,
    );
  } else if (!modeOf.has(readme)) {
    problems.push(`${file}: imports ${readme}, which is not tracked`);
  }
}

for (const file of tracked) {
  if (!isModuleReadme(file)) continue;
  const doc = posix.join(posix.dirname(file), 'CLAUDE.md');
  if (!modeOf.has(doc))
    problems.push(
      `${doc}: missing; add it holding exactly "@README.md" so an agent working here reads ${file}`,
    );
}

if (problems.length > 0) {
  for (const problem of problems) console.log(`✘ claude-md: ${problem}`);
  console.log(`claude-md: ${problems.length} problem(s); ${RULE}`);
  process.exit(1);
}
const modules = tracked.filter(
  (file) => posix.basename(file) === 'CLAUDE.md' && !areaDocs.has(file),
).length;
console.log(
  `claude-md: the root, ${areas.length} areas and ${modules} module CLAUDE.md files follow the rule`,
);
