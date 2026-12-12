#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { readFileSync, statSync } from 'node:fs';
import { basename, dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { checkFiles } from './check-files.mjs';

const PROJECT = /^((?:apps|packages)\/[A-Za-z0-9_-]+)(?:\/|$)/;
const CALLER_FILE = /\.(?:sh|mjs|js|yml|yaml|json|toml)$/;
const NOT_CALLER = /(?:^|\/)__tests__\/|\.md$|^\.(?:github|gitea|husky|claude)\/|(?:^|\/)README/;
const NEUTRAL_PREFIXES = ['scripts/check/', 'scripts/runner/', 'tools/'];
const SCRIPT_FILE = /\.(?:sh|mjs)$/;
const NOT_SCRIPT = /(?:^|\/)(?:__tests__|checks|fixtures|testdata|node_modules)\//;

function projectOf(path) {
  return PROJECT.exec(path)?.[1];
}

function isNeutral(input) {
  if (input.startsWith('@')) return true;
  if (!input.includes('/') && input !== '.') return true;
  return NEUTRAL_PREFIXES.some((prefix) => input.startsWith(prefix));
}

function inputsOf(text) {
  const line = /^export inputs="([^"]*)"$/m.exec(text)?.[1] ?? '';
  return line.split(/\s+/).filter(Boolean);
}

export function checkViolations(root) {
  const found = [];
  for (const { id, file } of checkFiles(root)) {
    const inputs = inputsOf(readFileSync(join(root, file), 'utf8'));
    const home = projectOf(file);
    const subject = inputs.filter((input) => !isNeutral(input));
    if (home === undefined) {
      const projects = new Set(subject.map(projectOf));
      if (subject.length > 0 && projects.size === 1 && !projects.has(undefined)) {
        const [only] = projects;
        found.push(
          `${file}: every input sits under ${only}, so the check ${id} belongs in ${only}/checks/`,
        );
      }
    } else if (!inputs.some((input) => projectOf(input) === home)) {
      found.push(
        `${file}: no input sits under ${home}, so it is not that project's check; move it to scripts/check/checks/ or name what it checks`,
      );
    }
  }
  return found;
}

function listed(root, ...paths) {
  const out = execFileSync('git', ['ls-files', '-z', '--', ...paths], {
    cwd: root,
    encoding: 'utf8',
    maxBuffer: 64 << 20,
  });
  return out.split('\0').filter((file) => file && SCRIPT_FILE.test(file));
}

function allScripts(root) {
  return listed(root, '*.sh', '*.mjs');
}

function trackedScripts(root) {
  return listed(root, 'scripts').filter((file) => !NOT_SCRIPT.test(file));
}

function callerIndex(root, names) {
  const index = new Map();
  if (names.length === 0) return index;
  let out = '';
  try {
    out = execFileSync(
      'git',
      ['grep', '-I', '-o', '-w', '-F', ...names.flatMap((name) => ['-e', name]), '--', '.'],
      {
        cwd: root,
        encoding: 'utf8',
        maxBuffer: 256 << 20,
      },
    );
  } catch (err) {
    if (err.status !== 1) throw err;
    return index;
  }
  for (const line of out.split('\n')) {
    const cut = line.indexOf(':');
    if (cut < 0) continue;
    const caller = line.slice(0, cut);
    const name = line.slice(cut + 1);
    if (!CALLER_FILE.test(caller) || NOT_CALLER.test(caller)) continue;
    if (!index.has(name)) index.set(name, new Set());
    index.get(name).add(caller);
  }
  return index;
}

export function scriptViolations(root) {
  const found = [];
  const files = trackedScripts(root).filter((file) => {
    try {
      return statSync(join(root, file)).isFile();
    } catch {
      return false;
    }
  });
  const seen = new Map();
  for (const file of allScripts(root))
    seen.set(basename(file), (seen.get(basename(file)) ?? 0) + 1);
  const tokenOf = (file) =>
    seen.get(basename(file)) > 1 ? `${basename(dirname(file))}/${basename(file)}` : basename(file);
  const index = callerIndex(root, [...new Set(files.map(tokenOf))]);
  for (const file of files) {
    const callers = [...(index.get(tokenOf(file)) ?? [])].filter((caller) => caller !== file);
    const homes = new Set(callers.map(projectOf));
    if (callers.length > 0 && homes.size === 1 && !homes.has(undefined)) {
      const [only] = homes;
      found.push(`${file}: only ${only} calls it, so it belongs in ${only}/scripts/`);
    }
  }
  return found;
}

export function violations(root) {
  return [...checkViolations(root), ...scriptViolations(root)];
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const root = process.argv[2] ?? process.cwd();
  const found = violations(root);
  for (const line of found) console.log(`locality: ${line}`);
  if (found.length > 0) {
    console.log(
      `locality: ${found.length} violation(s); a check or script that serves one app or package lives in it`,
    );
    process.exit(1);
  }
  console.log('locality: every check and script lives with what it serves');
}
