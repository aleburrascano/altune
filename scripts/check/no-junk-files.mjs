#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { closeSync, lstatSync, openSync, readSync } from 'node:fs';
import { basename } from 'node:path';

const usage =
  'usage: no-junk-files.mjs   run inside a checkout: fails on a tracked file that is empty (unless named .gitkeep or __init__.py), named zz_*, editor or OS junk (.DS_Store, *.orig, *.rej, *.swp, *~), or an ELF or Mach-O executable without a text extension (stray build output such as a vet binary); exit 0 pass, 1 fail, 2 usage';
if (process.argv.length > 2) {
  console.error(usage);
  process.exit(2);
}

const EMPTY_BY_DESIGN = new Set(['.gitkeep', '__init__.py']);
const JUNK_NAME = /^\.DS_Store$|\.(orig|rej|swp)$|~$/;
const TEXT_EXTENSIONS = new Set([
  'go',
  'mod',
  'sum',
  'md',
  'txt',
  'json',
  'yml',
  'yaml',
  'toml',
  'ts',
  'tsx',
  'js',
  'jsx',
  'mjs',
  'cjs',
  'css',
  'html',
  'sh',
  'swift',
  'sql',
  'xml',
  'py',
  'rules',
  'pin',
  'plist',
  'kt',
]);
const BINARY_MAGIC = {
  '7f454c46': 'ELF',
  feedface: 'Mach-O',
  feedfacf: 'Mach-O',
  cefaedfe: 'Mach-O',
  cffaedfe: 'Mach-O',
};

function git(args, input) {
  try {
    return execFileSync('git', args, { encoding: 'utf8', input, maxBuffer: 1 << 28 });
  } catch (err) {
    console.error(
      `no-junk-files: git ${args[0]} failed, so nothing was checked: ${err.message.split('\n')[0]}`,
    );
    process.exit(2);
  }
}

const EMPTY_BLOB = git(['hash-object', '-t', 'blob', '--stdin'], '').trim();
const entries = git(['ls-files', '-s', '-z'])
  .split('\0')
  .filter(Boolean)
  .map((record) => {
    const tab = record.indexOf('\t');
    const [mode, sha] = record.slice(0, tab).split(' ');
    return { mode, sha, path: record.slice(tab + 1) };
  });

function binaryKind(path) {
  let stat;
  try {
    stat = lstatSync(path);
  } catch (err) {
    if (err.code === 'ENOENT') return null;
    throw err;
  }
  if (!stat.isFile() || stat.size < 4) return null;
  const fd = openSync(path, 'r');
  try {
    const buf = Buffer.alloc(4);
    const got = readSync(fd, buf, 0, 4, 0);
    return got === 4 ? (BINARY_MAGIC[buf.toString('hex')] ?? null) : null;
  } finally {
    closeSync(fd);
  }
}

function extensionOf(name) {
  const dot = name.lastIndexOf('.');
  return dot > 0 ? name.slice(dot + 1).toLowerCase() : '';
}

const problems = [];
for (const { mode, sha, path } of entries) {
  if (mode === '160000') continue;
  const name = basename(path);
  if (name.startsWith('zz_')) {
    problems.push([path, 'a zz_ scratch file', `rename it to its real name, or git rm -- ${path}`]);
  }
  if (JUNK_NAME.test(name)) {
    problems.push([path, 'editor or OS junk', `git rm -- ${path}`]);
  }
  if (sha === EMPTY_BLOB && !EMPTY_BY_DESIGN.has(name)) {
    problems.push([
      path,
      'an empty file (only .gitkeep and __init__.py may be empty)',
      `give it content, or git rm -- ${path}`,
    ]);
  }
  if (!TEXT_EXTENSIONS.has(extensionOf(name))) {
    const kind = binaryKind(path);
    if (kind) {
      problems.push([
        path,
        `a stray ${kind} executable (build output)`,
        `git rm -- ${path} (and gitignore its output path if a tool writes it there)`,
      ]);
    }
  }
}

for (const [path, reason, fix] of problems) {
  console.log(`no-junk-files: ${path} is ${reason}. Fix: ${fix}`);
}
if (problems.length > 0) {
  console.log(
    `no-junk-files: ${problems.length} junk file(s) tracked; every tracked file must be real source, config, docs or intended data`,
  );
  process.exit(1);
}
console.log(
  `no-junk-files: ${entries.length} tracked files, none is empty without a reason, scratch, editor junk or build output`,
);
