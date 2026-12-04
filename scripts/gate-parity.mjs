#!/usr/bin/env node
import { existsSync, readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import yaml from "js-yaml";

const WORKFLOWS = ".gitea/workflows";
const SCANNED = [WORKFLOWS, ".github/workflows"];
const MANIFEST = "scripts/ci/gate-parity.json";
const PRECHECK = "scripts/precheck.sh";
const PR_CHECKS = ".github/workflows/pr-checks.yml";
const GATE_WORKFLOW = `${WORKFLOWS}/precheck.yml`;
const CHECK_NAME = /\b(?:test_|jest_)?check "([^"]+)"/g;
const GATE_SCRIPT = /bash scripts\/ci\/([\w.-]+\.sh)/g;
const CI_PRECHECK = "scripts/ci/ci-precheck.sh";
const CHANGES = "scripts/ci/changes.sh";
const JEST_SCRIPT = "scripts/ci/client-jest.sh";
const JEST_JOB = "mobile-tests";
const JEST_ELSEWHERE = "PRECHECK_JEST_IN_CI_JOB";
const NARROWING = /--(findRelatedTests|onlyChanged|changedSince|lastCommit|testPathPattern|testPathIgnorePatterns|shard)\b|\s-t\s/;

function read(root, path) {
  return readFileSync(join(root, path), "utf8");
}

function pushBranches(doc) {
  const branches = doc?.on?.push?.branches;
  return Array.isArray(branches) ? branches : [];
}

function needsGate(doc) {
  const branches = pushBranches(doc);
  return branches.includes("main") && !branches.includes("pr/**");
}

export function mainSteps(root) {
  const keys = [];
  for (const dir of SCANNED) {
    if (!existsSync(join(root, dir))) continue;
    const files = readdirSync(join(root, dir)).filter((f) => /\.ya?ml$/.test(f)).sort();
    for (const file of files) {
      const doc = yaml.load(read(root, `${dir}/${file}`));
      if (!needsGate(doc)) continue;
      for (const [job, spec] of Object.entries(doc.jobs ?? {})) {
        for (const step of spec.steps ?? []) keys.push(`${file}#${job}#${step.name ?? step.uses ?? step.run}`);
      }
    }
  }
  return keys;
}

export function gateNames(root) {
  const names = new Set();
  for (const m of read(root, PRECHECK).matchAll(CHECK_NAME)) names.add(m[1]);
  if (existsSync(join(root, GATE_WORKFLOW))) {
    for (const m of read(root, GATE_WORKFLOW).matchAll(GATE_SCRIPT)) names.add(m[1]);
  }
  if (existsSync(join(root, PR_CHECKS))) {
    const doc = yaml.load(read(root, PR_CHECKS));
    for (const job of Object.keys(doc?.jobs ?? {})) names.add(`pr-checks/${job}`);
  }
  return names;
}

export function jestGaps(root) {
  if (!existsSync(join(root, CI_PRECHECK))) return [];
  const out = [];
  const skips = new RegExp(`^export ${JEST_ELSEWHERE}=1$`, "m").test(read(root, CI_PRECHECK));
  const doc = existsSync(join(root, PR_CHECKS)) ? yaml.load(read(root, PR_CHECKS)) : {};
  const job = doc?.jobs?.[JEST_JOB];
  const steps = job?.steps ?? [];
  const runsScript = steps.some((s) => typeof s.run === "string" && s.run.includes(JEST_SCRIPT));
  const onMobile = /outputs\.mobile\s*==\s*'true'/.test(String(job?.if ?? ""));
  const script = existsSync(join(root, JEST_SCRIPT)) ? read(root, JEST_SCRIPT) : "";
  const wholeSuite = /\bnpx jest\b/.test(script) && !NARROWING.test(script);
  const changes = existsSync(join(root, CHANGES)) ? read(root, CHANGES) : "";
  const mobileFlag = changes.split("\n").find((l) => /^\s*flag mobile\b/.test(l)) ?? "";
  const jobRunsAll = runsScript && onMobile && wholeSuite && mobileFlag.includes("client/");
  if (jobRunsAll && !skips) out.push(`${CI_PRECHECK} must export ${JEST_ELSEWHERE}=1: pr-checks ${JEST_JOB} already runs the whole jest suite on every change under client/, so precheck's jest there is a duplicate`);
  if (skips && !jobRunsAll) out.push(`${CI_PRECHECK} exports ${JEST_ELSEWHERE}=1, but pr-checks ${JEST_JOB} does not run the whole jest suite (${JEST_SCRIPT}, unnarrowed) on every change under client/`);
  if (skips && !read(root, PRECHECK).includes(JEST_ELSEWHERE)) out.push(`${CI_PRECHECK} exports ${JEST_ELSEWHERE}=1, but ${PRECHECK} does not read it`);
  return out;
}

export function gaps(root) {
  const manifest = JSON.parse(read(root, MANIFEST));
  const steps = mainSteps(root);
  const gates = gateNames(root);
  const out = [];
  for (const key of steps) {
    const entry = manifest[key];
    if (entry === undefined) out.push(`${key} has no gate counterpart or allow reason`);
    else if ("allow" in entry && !String(entry.allow ?? "").trim()) out.push(`${key} has an allow with an empty reason`);
    else if ("gate" in entry && !gates.has(entry.gate)) out.push(`${key} names gate "${entry.gate}", which precheck does not define`);
    else if (!("gate" in entry) && !("allow" in entry)) out.push(`${key} has no gate counterpart or allow reason`);
  }
  const live = new Set(steps);
  for (const key of Object.keys(manifest)) if (!live.has(key)) out.push(`${key} is stale: no main-triggered step matches it`);
  out.push(...jestGaps(root));
  return out;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const found = gaps(process.argv[2] ?? process.cwd());
  for (const line of found) console.log(`gate-parity: ${line}`);
  process.exit(found.length > 0 ? 1 : 0);
}
