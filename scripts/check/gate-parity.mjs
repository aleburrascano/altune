#!/usr/bin/env node
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import yaml from 'js-yaml';
import { checkFiles } from './check-files.mjs';

const WORKFLOWS = '.gitea/workflows';
const SCANNED = [WORKFLOWS, '.github/workflows'];
const MANIFEST = 'scripts/check/gate-parity.json';
const PR_CHECKS = '.github/workflows/pr-checks.yml';
const GATE_WORKFLOW = `${WORKFLOWS}/precheck.yml`;
const CHECK_NAME = /^export name="([^"]+)"$/m;
const GATE_SCRIPT = /bash scripts\/check\/([\w.-]+\.sh)/g;

function read(root, path) {
  return readFileSync(join(root, path), 'utf8');
}

function pushBranches(doc) {
  const branches = doc?.on?.push?.branches;
  return Array.isArray(branches) ? branches : [];
}

function needsGate(doc) {
  const branches = pushBranches(doc);
  return branches.includes('main') && !branches.includes('pr/**');
}

export function mainSteps(root) {
  const keys = [];
  for (const dir of SCANNED) {
    if (!existsSync(join(root, dir))) continue;
    const files = readdirSync(join(root, dir))
      .filter((f) => /\.ya?ml$/.test(f))
      .sort();
    for (const file of files) {
      const doc = yaml.load(read(root, `${dir}/${file}`));
      if (!needsGate(doc)) continue;
      for (const [job, spec] of Object.entries(doc.jobs ?? {})) {
        for (const step of spec.steps ?? [])
          keys.push(`${file}#${job}#${step.name ?? step.uses ?? step.run}`);
      }
    }
  }
  return keys;
}

export function gateNames(root) {
  const names = new Set();
  for (const { file } of checkFiles(root)) {
    const named = read(root, file).match(CHECK_NAME);
    if (named) names.add(named[1]);
  }
  if (existsSync(join(root, GATE_WORKFLOW))) {
    for (const m of read(root, GATE_WORKFLOW).matchAll(GATE_SCRIPT)) names.add(m[1]);
  }
  if (existsSync(join(root, PR_CHECKS))) {
    const doc = yaml.load(read(root, PR_CHECKS));
    for (const job of Object.keys(doc?.jobs ?? {})) names.add(`pr-checks/${job}`);
  }
  return names;
}

const CI_TIER = 'ci';
const LOCAL_TIERS = ['commit', 'push', CI_TIER];
const SCRIPT_CALL =
  /((?:scripts\/(?:check|runner)|(?:apps|packages)\/[\w-]+\/scripts)\/[\w.-]+\.sh)/g;
const JEST = /\bnpx jest\b|apps\/expo\/scripts\/jest\.sh/;
const FALLOW = /\bnpm run (--silent )?fallow(?![:\w-])/;

export const JUDGES = [
  {
    name: 'go tests',
    ci: /apps\/api\/scripts\/test-shard\.sh/,
    local: /apps\/api\/scripts\/test-shard\.sh/,
  },
  { name: 'jest', ci: JEST, local: JEST },
  { name: 'react-doctor', ci: /react-doctor/, local: /react-doctor/ },
  { name: 'fallow', ci: FALLOW, local: FALLOW },
  { name: 'workflow lint', ci: /workflow-lint\.sh|\bactionlint\b/, local: /workflow-lint\.sh/ },
  { name: 'pr-not-empty', ci: /pr-not-empty\.sh/, local: /pr-not-empty\.sh/ },
  { name: 'the ci tier', ci: /ci-precheck\.sh|check\/run\.sh ci/, tier: CI_TIER },
];

export const SETUP_SCRIPTS = [
  'scripts/check/changes.sh',
  'scripts/runner/check-setup.sh',
  'scripts/runner/tier-extensions.sh',
  'apps/expo/scripts/jest-test-names-merge.sh',
  'apps/api/scripts/test-backend-migrate.sh',
  'apps/ios/scripts/xcodebuild.sh',
];

function localChecks(root) {
  return checkFiles(root)
    .map(({ id, file }) => {
      const text = read(root, file);
      const tiers = (text.match(/^export tiers="([^"]*)"$/m)?.[1] ?? '')
        .split(/\s+/)
        .filter((t) => LOCAL_TIERS.includes(t));
      const body = text
        .split('\n')
        .filter((line) => !line.startsWith('export '))
        .join('\n');
      return { file: id, tiers, body };
    })
    .filter((check) => check.tiers.length > 0);
}

function ciRunLines(root) {
  if (!existsSync(join(root, PR_CHECKS))) return [];
  const doc = yaml.load(read(root, PR_CHECKS));
  const out = [];
  for (const [job, spec] of Object.entries(doc?.jobs ?? {})) {
    for (const step of spec.steps ?? []) {
      if (typeof step.run !== 'string') continue;
      for (const line of step.run.split('\n')) out.push({ job, line });
    }
  }
  return out;
}

function counterparts(judge, checks) {
  if (judge.tier) return checks.filter((c) => c.tiers.includes(judge.tier));
  return checks.filter((c) => judge.local.test(c.body));
}

export function tierParity(root) {
  const checks = localChecks(root);
  const lines = ciRunLines(root);
  const jobs = new Map();
  const problems = [];
  for (const { job, line } of lines) {
    const matched = JUDGES.filter((j) => j.ci.test(line));
    for (const judge of matched) {
      if (!jobs.has(job)) jobs.set(job, new Set());
      jobs.get(job).add(judge.name);
    }
    for (const [, script] of line.matchAll(SCRIPT_CALL)) {
      if (!SETUP_SCRIPTS.includes(script) && !matched.some((j) => j.ci.test(script))) {
        problems.push(
          `pr-checks job ${job} runs ${script}, which is neither a judged suite (JUDGES) nor a setup script (SETUP_SCRIPTS) in scripts/check/gate-parity.mjs`,
        );
      }
    }
  }
  const jobRows = [...jobs.entries()]
    .sort(([a], [b]) => a.localeCompare(b))
    .map(([job, names]) => ({
      job,
      runs: [...names].sort().map((name) => {
        const judge = JUDGES.find((j) => j.name === name);
        return { name, locals: counterparts(judge, checks) };
      }),
    }));
  for (const { job, runs } of jobRows) {
    for (const { name, locals } of runs) {
      if (locals.length === 0)
        problems.push(
          `pr-checks job ${job} runs ${name}, and no local tier (commit, push or ci) runs it: add a check in a checks/ folder that does`,
        );
    }
  }
  const checkRows = checks.map((c) => {
    const ownJobs = new Set(c.tiers.includes(CI_TIER) ? ['precheck'] : []);
    for (const judge of JUDGES.filter((j) => !j.tier && j.local.test(c.body))) {
      for (const row of jobRows)
        if (row.runs.some((r) => r.name === judge.name)) ownJobs.add(row.job);
    }
    return { file: c.file, tiers: c.tiers, jobs: [...ownJobs].sort() };
  });
  return { checkRows, jobRows, problems };
}

export function parityTable(root) {
  const { checkRows, jobRows } = tierParity(root);
  const out = ['LOCAL CHECK -> the CI job that runs the same thing'];
  const wide = Math.max(0, ...checkRows.map((c) => c.file.length));
  for (const c of checkRows)
    out.push(
      `  ${c.tiers.join('+').padEnd(9)} ${c.file.padEnd(wide)}  ${c.jobs.join(', ') || '(local only)'}`,
    );
  out.push('', 'CI JOB -> the local checks that run the same thing');
  for (const { job, runs } of jobRows) {
    for (const { name, locals } of runs) {
      const listed =
        name === 'the ci tier'
          ? `run.sh ci (${locals.length} checks)`
          : locals.map((c) => `${c.file} [${c.tiers.join('+')}]`).join(', ') || 'NONE';
      out.push(`  ${job.padEnd(22)} ${name.padEnd(14)} ${listed}`);
    }
  }
  return out.join('\n');
}

export function gaps(root) {
  const manifest = JSON.parse(read(root, MANIFEST));
  const steps = mainSteps(root);
  const gates = gateNames(root);
  const out = [...tierParity(root).problems];
  for (const key of steps) {
    const entry = manifest[key];
    if (entry === undefined) out.push(`${key} has no gate counterpart or allow reason`);
    else if ('allow' in entry && !String(entry.allow ?? '').trim())
      out.push(`${key} has an allow with an empty reason`);
    else if ('gate' in entry && !gates.has(entry.gate))
      out.push(`${key} names gate "${entry.gate}", which precheck does not define`);
    else if (!('gate' in entry) && !('allow' in entry))
      out.push(`${key} has no gate counterpart or allow reason`);
  }
  const live = new Set(steps);
  for (const key of Object.keys(manifest))
    if (!live.has(key)) out.push(`${key} is stale: no main-triggered step matches it`);
  return out;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const [first, second] = process.argv.slice(2);
  if (first === '--table') {
    console.log(parityTable(second ?? process.cwd()));
    process.exit(0);
  }
  const found = gaps(first ?? process.cwd());
  for (const line of found) console.log(`gate-parity: ${line}`);
  process.exit(found.length > 0 ? 1 : 0);
}
