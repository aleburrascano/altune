#!/usr/bin/env node
import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import yaml from 'js-yaml';
import { checkFiles } from './check-files.mjs';

const PR_CHECKS = '.github/workflows/pr-checks.yml';
const TIMINGS = 'scripts/check/timings';
const SLOW_SECONDS = 15;
const BROAD_INPUT = /^(\.|scripts|(apps|packages)\/[^/]+)$/;
const SELECTOR = /\b(affected_go_packages|affected-tests\.sh|vitest-affected\.sh)\b/;
const CHANGES_FLAG = /needs\.changes\.outputs\.\w+/;

export const EVERY_CHANGE_JOBS = {
  changes: 'it computes what the change affects',
  precheck: 'the check runner serves each check whose inputs did not change from its cache',
  'workflow-lint': 'it takes under 20 seconds',
  'pr-checks': 'it is the gate, and reads the result of every other job',
};

function read(root, path) {
  return readFileSync(join(root, path), 'utf8');
}

function header(text, key) {
  return text.match(new RegExp(`^export ${key}="(.*)"$`, 'm'))?.[1] ?? '';
}

function bodyOf(text) {
  return text
    .split('\n')
    .filter((line) => !line.startsWith('export '))
    .join('\n');
}

function secondsById(root) {
  if (!existsSync(join(root, TIMINGS))) return new Map();
  const rows = read(root, TIMINGS).split('\n').filter(Boolean);
  return new Map(
    rows.map((row) => {
      const [id, seconds] = row.split(' ');
      return [id, Number(seconds)];
    }),
  );
}

function judgeCheck(text, seconds) {
  const inputs = header(text, 'inputs').split(/\s+/).filter(Boolean);
  const narrowed = header(text, 'narrowed') === '1';
  const whole = header(text, 'whole').trim();
  const selects = SELECTOR.test(bodyOf(text));
  if (narrowed && !selects)
    return { problem: 'says narrowed="1" and calls no selector, so it runs everything' };
  if (selects && !narrowed)
    return {
      problem:
        'selects what to run without narrowed="1", so the runner would serve its partial pass as a whole one',
    };
  if (narrowed) return { how: 'runs only what the change affects' };
  if (inputs.length === 0)
    return { problem: 'has no inputs, so it runs on every pull request whatever changed' };
  const broad = inputs.filter((input) => BROAD_INPUT.test(input));
  if (seconds < SLOW_SECONDS || broad.length === 0)
    return { how: `runs when its inputs change (${seconds}s)` };
  if (whole) return { how: `runs whole when its inputs change (${seconds}s): ${whole}` };
  return {
    problem: `takes ${seconds}s and reruns on any change under ${broad.join(', ')}: select what the change affects (narrowed="1"), or say in whole="<reason>" why it cannot`,
  };
}

function checkPlaces(root) {
  const seconds = secondsById(root);
  const places = [];
  for (const { id, file } of checkFiles(root)) {
    const text = read(root, file);
    if (!header(text, 'tiers').split(/\s+/).includes('ci')) continue;
    places.push({ place: `check ${id}`, ...judgeCheck(text, seconds.get(id) ?? 0) });
  }
  return places;
}

function judgeJob(name, job) {
  if (CHANGES_FLAG.test(String(job.if ?? '')))
    return { how: 'runs when its flag in the changes job is on' };
  const reason = EVERY_CHANGE_JOBS[name];
  if (reason) return { how: `runs on every change: ${reason}` };
  return {
    problem:
      'runs on every pull request: give it an if: on a flag of the changes job, or a reason in EVERY_CHANGE_JOBS',
  };
}

function mainPlace(doc) {
  const push = doc?.on?.push ?? {};
  const place = 'main after each merge';
  if (!(push.branches ?? []).includes('main'))
    return { place, problem: 'pr-checks does not run on a push to main' };
  if (push.paths || push['paths-ignore'])
    return { place, problem: 'a path filter keeps some merges from running everything on main' };
  return { place, how: 'runs everything' };
}

export function places(root) {
  const doc = yaml.load(read(root, PR_CHECKS));
  const jobs = Object.entries(doc?.jobs ?? {}).map(([name, job]) => ({
    place: `job ${name}`,
    ...judgeJob(name, job),
  }));
  return [mainPlace(doc), ...jobs, ...checkPlaces(root)];
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const args = process.argv.slice(2);
  const list = args[0] === '--list';
  const root = args[list ? 1 : 0] ?? process.cwd();
  const found = places(root);
  if (list) {
    for (const { place, how, problem } of found)
      console.log(`${problem ? 'BROKEN' : 'fine'}\t${place}\t${problem ?? how}`);
    console.log(`affected-only: ${found.length} places`);
  } else {
    const broken = found.filter((entry) => entry.problem);
    for (const { place, problem } of broken) console.log(`affected-only: ${place} ${problem}`);
    process.exitCode = broken.length > 0 ? 1 : 0;
  }
}
