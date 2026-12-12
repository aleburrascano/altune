#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { posix } from 'node:path';

const usage =
  'usage: doc-paths-exist.mjs   run inside a checkout: fails on a repo path named in a tracked markdown file that is not in the tree (a backticked token, or a relative link target, that starts with apps/ packages/ spec/ scripts/ docs/ .gitea/ .github/ or .claude/); URLs, globs (*) and placeholders (<...>, {...}, $, ~, |) are skipped by syntax; exit 0 pass, 1 fail, 2 usage';
if (process.argv.length > 2) {
  console.error(usage);
  process.exit(2);
}

const TOP_DIRS = /^(apps|packages|spec|scripts|docs|\.gitea|\.github|\.claude)\//;
const PLACEHOLDER = /[*<>{}$~|]/;
const SCHEME = /^[a-z][a-z0-9+.-]*:/i;

function git(args) {
  try {
    return execFileSync('git', args, { encoding: 'utf8', maxBuffer: 1 << 28 });
  } catch (err) {
    console.error(
      `doc-paths-exist: git ${args[0]} failed, so nothing was checked: ${err.message.split('\n')[0]}`,
    );
    process.exit(2);
  }
}

const tracked = git(['ls-files', '-z']).split('\0').filter(Boolean);
const inTree = new Set(tracked);
for (const file of tracked) {
  for (let dir = posix.dirname(file); dir !== '.'; dir = posix.dirname(dir)) inTree.add(dir);
}
const markdown = tracked.filter((file) => file.endsWith('.md'));

const problems = [];
let checked = 0;

function check(doc, line, token, isLink) {
  if (token === '' || SCHEME.test(token) || token.startsWith('#') || token.startsWith('//')) return;
  if (PLACEHOLDER.test(token)) return;
  const path = token
    .split('#')[0]
    .replace(/[.,;:!?)]+$/, '')
    .replace(/:\d+(:\d+)?$/, '');
  if (!TOP_DIRS.test(path)) return;
  checked += 1;
  const resolved = posix
    .normalize(isLink ? posix.join(posix.dirname(doc), path) : path)
    .replace(/\/$/, '');
  if (inTree.has(resolved)) return;
  problems.push({ doc, line, token, resolved });
}

for (const doc of markdown) {
  let text;
  try {
    text = readFileSync(doc, 'utf8');
  } catch (err) {
    console.error(`doc-paths-exist: cannot read ${doc} (${err.code}), so nothing was checked`);
    process.exit(2);
  }
  let inFence = false;
  text.split('\n').forEach((line, index) => {
    if (/^\s*(```|~~~)/.test(line)) {
      inFence = !inFence;
      return;
    }
    if (inFence) return;
    for (const span of line.matchAll(/`([^`\n]+)`/g)) {
      for (const word of span[1].trim().split(/\s+/)) check(doc, index + 1, word, false);
    }
    for (const link of line.matchAll(/\]\(([^)\s]+)(?:\s+"[^"]*")?\)/g)) {
      check(doc, index + 1, link[1], true);
    }
  });
}

for (const { doc, line, token, resolved } of problems) {
  console.log(
    `doc-paths-exist: ${doc}:${line} names ${token}, which is not in the tree (looked for ${resolved}). Fix: point it at the file's current path (git log --follow --name-only -- <old path>), or delete the reference.`,
  );
}
if (problems.length > 0) {
  console.log(
    `doc-paths-exist: ${problems.length} dead path reference(s) in ${markdown.length} tracked markdown files`,
  );
  process.exit(1);
}
console.log(
  `doc-paths-exist: ${checked} repo paths in ${markdown.length} tracked markdown files all exist in the tree`,
);
