#!/usr/bin/env node
import { readdirSync, readFileSync } from "node:fs";
import { basename, join } from "node:path";
import { fileURLToPath } from "node:url";
import yaml from "js-yaml";

const usage = "usage: slo-specs.mjs [dir]   checks the repo rules on the OpenSLO files in dir (default spec/slo): one Service per feature file named after the file, SLO names and spec.service tied to the feature, a tier label on every SLO, at most 5 headline SLOs per file, alert policies only on headline SLOs, the evidence floor annotations (altune.app/min-total and altune.app/min-bad) on every alert condition, a 4w rolling window with Occurrences budgeting, and every metricSourceRef and alertPolicyRef naming a document in _global.yaml; exit 0 pass, 1 a rule is broken, 2 usage or unreadable files (oslo validate runs separately, in slo-specs.sh)";

const GLOBAL = "_global.yaml";
const TIERS = ["headline", "diagnostic", "aspirational"];
const MAX_HEADLINE = 5;
const REF_KINDS = { metricSourceRef: "DataSource", alertPolicyRef: "AlertPolicy" };

function isObject(value) {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}

function fatal(message) {
  console.error(`slo-specs: ${message}`);
  process.exit(2);
}

function loadFile(dir, file) {
  let text;
  try {
    text = readFileSync(join(dir, file), "utf8");
  } catch (err) {
    fatal(`cannot read ${file}, so nothing was checked: ${err.message}`);
  }
  try {
    return yaml.loadAll(text);
  } catch (err) {
    fatal(`${file} is not valid YAML, so nothing was checked: ${err.message.split("\n")[0]}`);
  }
}

function refs(node, out = []) {
  if (Array.isArray(node)) {
    for (const item of node) refs(item, out);
  } else if (isObject(node)) {
    for (const [key, value] of Object.entries(node)) {
      if (key in REF_KINDS && typeof value === "string") out.push({ key, name: value });
      else refs(value, out);
    }
  }
  return out;
}

function globalNames(docs) {
  const names = { DataSource: new Set(), AlertPolicy: new Set() };
  for (const doc of docs) {
    const kind = isObject(doc) ? doc.kind : undefined;
    const name = isObject(doc) && isObject(doc.metadata) ? doc.metadata.name : undefined;
    if (kind in names && typeof name === "string") names[kind].add(name);
  }
  return names;
}

function evidenceFloor(annotations, key) {
  const value = isObject(annotations) ? annotations[key] : undefined;
  return typeof value === "string" && /^[1-9][0-9]*$/.test(value) ? Number(value) : undefined;
}

function checkConditions(docs, fail) {
  for (const doc of docs) {
    if (!isObject(doc) || doc.kind !== "AlertCondition") continue;
    const metadata = isObject(doc.metadata) ? doc.metadata : {};
    const label = typeof metadata.name === "string" ? metadata.name : "(AlertCondition with no metadata.name)";
    const total = evidenceFloor(metadata.annotations, "altune.app/min-total");
    const bad = evidenceFloor(metadata.annotations, "altune.app/min-bad");
    if (total === undefined) fail(`${GLOBAL}: ${label}: metadata.annotations "altune.app/min-total" must be a positive whole number written as a string`);
    if (bad === undefined) fail(`${GLOBAL}: ${label}: metadata.annotations "altune.app/min-bad" must be a positive whole number written as a string`);
    if (total !== undefined && bad !== undefined && bad > total) fail(`${GLOBAL}: ${label}: altune.app/min-bad (${bad}) must not exceed altune.app/min-total (${total})`);
  }
}

function checkSlo(slo, feature, names, fail) {
  const name = isObject(slo.metadata) ? slo.metadata.name : undefined;
  const label = typeof name === "string" ? name : "(SLO with no metadata.name)";
  const spec = isObject(slo.spec) ? slo.spec : {};

  if (typeof name !== "string" || !name.startsWith(`${feature}-`)) fail(`${label}: metadata.name must start with "${feature}-"`);
  if (spec.service !== feature) fail(`${label}: spec.service is ${JSON.stringify(spec.service)}, want "${feature}"`);

  const tier = isObject(slo.metadata) && isObject(slo.metadata.labels) ? slo.metadata.labels.tier : undefined;
  if (!TIERS.includes(tier)) fail(`${label}: metadata.labels.tier is ${JSON.stringify(tier)}, want one of ${TIERS.join(", ")}`);

  const policies = spec.alertPolicies;
  if (tier === "headline") {
    const ok = Array.isArray(policies) && policies.length === 1 && isObject(policies[0]) && Object.keys(policies[0]).length === 1 && policies[0].alertPolicyRef === "default";
    if (!ok) fail(`${label}: a headline SLO must have alertPolicies: [{alertPolicyRef: default}]`);
  } else if (TIERS.includes(tier) && policies !== undefined && !(Array.isArray(policies) && policies.length === 0)) {
    fail(`${label}: ${tier} SLOs must have no alertPolicies`);
  }

  const window = spec.timeWindow;
  const windowOk = Array.isArray(window) && window.length === 1 && isObject(window[0]) && window[0].duration === "4w" && window[0].isRolling === true;
  if (!windowOk) fail(`${label}: spec.timeWindow must be a single window of duration 4w with isRolling true`);
  if (spec.budgetingMethod !== "Occurrences") fail(`${label}: spec.budgetingMethod is ${JSON.stringify(spec.budgetingMethod)}, want "Occurrences"`);

  for (const ref of refs(spec)) {
    if (!names[REF_KINDS[ref.key]].has(ref.name)) fail(`${label}: ${ref.key} "${ref.name}" is not a ${REF_KINDS[ref.key]} in ${GLOBAL}`);
  }
}

function checkFeature(file, docs, names, fail) {
  const feature = basename(file, ".yaml");
  const where = (message) => fail(`${file}: ${message}`);
  const objects = docs.filter(isObject);
  if (objects.length !== docs.length) where("holds an empty document; a file must not start or end with ---");

  const services = objects.filter((doc) => doc.kind === "Service");
  const serviceNames = services.map((doc) => (isObject(doc.metadata) ? doc.metadata.name : undefined));
  if (services.length !== 1 || serviceNames[0] !== feature) {
    where(`needs exactly one Service named "${feature}", found ${services.length} (${serviceNames.map((n) => JSON.stringify(n)).join(", ") || "none"})`);
  }

  const slos = objects.filter((doc) => doc.kind === "SLO");
  const headline = slos.filter((doc) => isObject(doc.metadata) && isObject(doc.metadata.labels) && doc.metadata.labels.tier === "headline");
  if (headline.length > MAX_HEADLINE) where(`has ${headline.length} headline SLOs, at most ${MAX_HEADLINE} are allowed`);

  for (const slo of slos) checkSlo(slo, feature, names, (message) => where(message));
}

function main() {
  const args = process.argv.slice(2);
  if (args.length > 1) {
    console.error(usage);
    process.exit(2);
  }
  const dir = args[0] ?? "spec/slo";

  let entries;
  try {
    entries = readdirSync(dir);
  } catch (err) {
    fatal(`cannot read ${dir}, so nothing was checked: ${err.message}`);
  }
  if (!entries.includes(GLOBAL)) fatal(`${dir}/${GLOBAL} is missing, so no reference can be checked`);
  const stray = entries.filter((entry) => entry.endsWith(".yml") || !entry.includes("."));
  if (stray.length > 0) fatal(`${dir} holds ${stray.join(", ")}, which is not a .yaml spec file and would get no rule check; rename or move it`);
  const features = entries.filter((file) => file.endsWith(".yaml") && file !== GLOBAL).sort();
  if (features.length === 0) fatal(`${dir} holds no feature file, so there is nothing to check`);

  const globalDocs = loadFile(dir, GLOBAL);
  const names = globalNames(globalDocs);
  const problems = [];
  checkConditions(globalDocs, (message) => problems.push(message));
  for (const file of features) checkFeature(file, loadFile(dir, file), names, (message) => problems.push(message));

  if (problems.length > 0) {
    for (const problem of problems) console.error(`slo-specs: ${problem}`);
    console.error(`slo-specs: ${problems.length} rule violation(s) in ${dir}`);
    process.exit(1);
  }
  console.log(`slo-specs: ${features.length} feature files follow the repo rules`);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) main();
