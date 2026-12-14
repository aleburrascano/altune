#!/usr/bin/env node
import { readdirSync, readFileSync } from 'node:fs';
import { basename, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import yaml from 'js-yaml';
import { actionEvents, CatalogError, parseEventCatalog, readActionsIn } from '../spec/events.mjs';

const usage =
  'usage: slo-specs.mjs [dir [catalog]]   checks the repo rules on the OpenSLO files in dir (default spec/slo): one Service per feature file named after the file, SLO names and spec.service tied to the feature, a tier label on every SLO, a feature label on every SLO that names a file of the sibling features directory (default <dir>/../features), at most 5 headline SLOs per file, alert policies only on headline SLOs, the evidence floor annotations (altune.app/min-total and altune.app/min-bad) on every alert condition, a 4w rolling window with Occurrences budgeting, every metricSourceRef and alertPolicyRef naming a document in _global.yaml, every client-events SLO naming its end event (and its start event, when timed) in altune.app/end and altune.app/start as exactly one event of the catalog (default <dir>/../events/catalog.json) that is not legacy, and every planned event named by an SLO or used as the event of an action in the sibling features directory (the fallback event of actions.mjs counts as used); exit 0 pass, 1 a rule is broken, 2 usage or unreadable files (oslo validate runs separately, in slo-specs.sh)';

const GLOBAL = '_global.yaml';
const README = 'README.md';
const EVENT_SOURCE = 'client-events';
const START_KEY = 'altune.app/start';
const END_KEY = 'altune.app/end';
const OTHERWISE_KEY = 'altune.app/otherwise';
const TIERS = ['headline', 'diagnostic', 'aspirational'];
const MAX_HEADLINE = 5;
const REF_KINDS = { metricSourceRef: 'DataSource', alertPolicyRef: 'AlertPolicy' };

function isObject(value) {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function fatal(message) {
  console.error(`slo-specs: ${message}`);
  process.exit(2);
}

function loadFile(dir, file) {
  let text;
  try {
    text = readFileSync(join(dir, file), 'utf8');
  } catch (err) {
    fatal(`cannot read ${file}, so nothing was checked: ${err.message}`);
  }
  try {
    return yaml.loadAll(text);
  } catch (err) {
    fatal(`${file} is not valid YAML, so nothing was checked: ${err.message.split('\n')[0]}`);
  }
}

function refs(node, out = []) {
  if (Array.isArray(node)) {
    for (const item of node) refs(item, out);
  } else if (isObject(node)) {
    for (const [key, value] of Object.entries(node)) {
      if (key in REF_KINDS && typeof value === 'string') out.push({ key, name: value });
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
    if (kind in names && typeof name === 'string') names[kind].add(name);
  }
  return names;
}

function evidenceFloor(annotations, key) {
  const value = isObject(annotations) ? annotations[key] : undefined;
  return typeof value === 'string' && /^[1-9][0-9]*$/.test(value) ? Number(value) : undefined;
}

function checkConditions(docs, fail) {
  for (const doc of docs) {
    if (!isObject(doc) || doc.kind !== 'AlertCondition') continue;
    const metadata = isObject(doc.metadata) ? doc.metadata : {};
    const label =
      typeof metadata.name === 'string' ? metadata.name : '(AlertCondition with no metadata.name)';
    const total = evidenceFloor(metadata.annotations, 'altune.app/min-total');
    const bad = evidenceFloor(metadata.annotations, 'altune.app/min-bad');
    if (total === undefined)
      fail(
        `${GLOBAL}: ${label}: metadata.annotations "altune.app/min-total" must be a positive whole number written as a string`,
      );
    if (bad === undefined)
      fail(
        `${GLOBAL}: ${label}: metadata.annotations "altune.app/min-bad" must be a positive whole number written as a string`,
      );
    if (total !== undefined && bad !== undefined && bad > total)
      fail(
        `${GLOBAL}: ${label}: altune.app/min-bad (${bad}) must not exceed altune.app/min-total (${total})`,
      );
  }
}

function sourceOf(spec) {
  const indicator =
    isObject(spec.indicator) && isObject(spec.indicator.spec) ? spec.indicator.spec : {};
  const good =
    isObject(indicator.ratioMetric) && isObject(indicator.ratioMetric.good)
      ? indicator.ratioMetric.good
      : {};
  return isObject(good.metricSource) ? good.metricSource.metricSourceRef : undefined;
}

function namedEvent(label, key, value, catalog, fail) {
  if (typeof value !== 'string') {
    fail(`${label}: metadata.annotations "${key}" must name one event of the catalog`);
    return undefined;
  }
  const event = catalog.get(value);
  if (event === undefined) {
    fail(
      `${label}: ${key} ${JSON.stringify(value)} is not an event in the catalog; name exactly one event, with no prose or "or"`,
    );
    return undefined;
  }
  if (event.status === 'legacy') {
    fail(
      `${label}: ${key} names ${value}, which is legacy: no client in this repo sends it, so no SLO may measure it`,
    );
    return undefined;
  }
  return value;
}

function checkEvents(label, spec, annotations, catalog, named, fail) {
  if (sourceOf(spec) !== EVENT_SOURCE) return;
  const end = namedEvent(label, END_KEY, annotations[END_KEY], catalog, fail);
  const hasStart = START_KEY in annotations;
  const start = hasStart
    ? namedEvent(label, START_KEY, annotations[START_KEY], catalog, fail)
    : undefined;
  const otherwise =
    OTHERWISE_KEY in annotations
      ? namedEvent(label, OTHERWISE_KEY, annotations[OTHERWISE_KEY], catalog, fail)
      : undefined;
  if (end !== undefined) named.add(end);
  if (start !== undefined) named.add(start);
  if (otherwise !== undefined) named.add(otherwise);
  if (start !== undefined && start === end)
    fail(`${label}: ${START_KEY} and ${END_KEY} both name ${end}; a timed pair needs two events`);
}

function checkSlo(slo, feature, names, catalog, named, featureIds, fail) {
  const name = isObject(slo.metadata) ? slo.metadata.name : undefined;
  const label = typeof name === 'string' ? name : '(SLO with no metadata.name)';
  const spec = isObject(slo.spec) ? slo.spec : {};

  if (typeof name !== 'string' || !name.startsWith(`${feature}-`))
    fail(`${label}: metadata.name must start with "${feature}-"`);
  if (spec.service !== feature)
    fail(`${label}: spec.service is ${JSON.stringify(spec.service)}, want "${feature}"`);

  const tier =
    isObject(slo.metadata) && isObject(slo.metadata.labels) ? slo.metadata.labels.tier : undefined;
  if (!TIERS.includes(tier))
    fail(
      `${label}: metadata.labels.tier is ${JSON.stringify(tier)}, want one of ${TIERS.join(', ')}`,
    );

  const owner =
    isObject(slo.metadata) && isObject(slo.metadata.labels)
      ? slo.metadata.labels.feature
      : undefined;
  if (!featureIds.has(owner))
    fail(
      `${label}: metadata.labels.feature is ${JSON.stringify(owner)}, want the id of a file in spec/features; label the SLO with the feature it measures`,
    );

  const policies = spec.alertPolicies;
  if (tier === 'headline') {
    const ok =
      Array.isArray(policies) &&
      policies.length === 1 &&
      isObject(policies[0]) &&
      Object.keys(policies[0]).length === 1 &&
      policies[0].alertPolicyRef === 'default';
    if (!ok) fail(`${label}: a headline SLO must have alertPolicies: [{alertPolicyRef: default}]`);
  } else if (
    TIERS.includes(tier) &&
    policies !== undefined &&
    !(Array.isArray(policies) && policies.length === 0)
  ) {
    fail(`${label}: ${tier} SLOs must have no alertPolicies`);
  }

  const window = spec.timeWindow;
  const windowOk =
    Array.isArray(window) &&
    window.length === 1 &&
    isObject(window[0]) &&
    window[0].duration === '4w' &&
    window[0].isRolling === true;
  if (!windowOk)
    fail(`${label}: spec.timeWindow must be a single window of duration 4w with isRolling true`);
  if (spec.budgetingMethod !== 'Occurrences')
    fail(
      `${label}: spec.budgetingMethod is ${JSON.stringify(spec.budgetingMethod)}, want "Occurrences"`,
    );

  for (const ref of refs(spec)) {
    if (!names[REF_KINDS[ref.key]].has(ref.name))
      fail(`${label}: ${ref.key} "${ref.name}" is not a ${REF_KINDS[ref.key]} in ${GLOBAL}`);
  }

  const annotations =
    isObject(slo.metadata) && isObject(slo.metadata.annotations) ? slo.metadata.annotations : {};
  checkEvents(label, spec, annotations, catalog, named, fail);
}

function checkFeature(file, docs, names, catalog, named, featureIds, fail) {
  const feature = basename(file, '.yaml');
  const where = (message) => fail(`${file}: ${message}`);
  const objects = docs.filter(isObject);
  if (objects.length !== docs.length)
    where('holds an empty document; a file must not start or end with ---');

  const services = objects.filter((doc) => doc.kind === 'Service');
  const serviceNames = services.map((doc) =>
    isObject(doc.metadata) ? doc.metadata.name : undefined,
  );
  if (services.length !== 1 || serviceNames[0] !== feature) {
    where(
      `needs exactly one Service named "${feature}", found ${services.length} (${serviceNames.map((n) => JSON.stringify(n)).join(', ') || 'none'})`,
    );
  }

  const slos = objects.filter((doc) => doc.kind === 'SLO');
  const headline = slos.filter(
    (doc) =>
      isObject(doc.metadata) &&
      isObject(doc.metadata.labels) &&
      doc.metadata.labels.tier === 'headline',
  );
  if (headline.length > MAX_HEADLINE)
    where(`has ${headline.length} headline SLOs, at most ${MAX_HEADLINE} are allowed`);

  for (const slo of slos)
    checkSlo(slo, feature, names, catalog, named, featureIds, (message) => where(message));
}

function loadFeatureIds(dir) {
  let entries;
  try {
    entries = readdirSync(dir);
  } catch (err) {
    fatal(
      `cannot read the features directory ${dir}, so no feature label was checked: ${err.message}`,
    );
  }
  const ids = new Set(
    entries.filter((entry) => entry.endsWith('.json')).map((entry) => basename(entry, '.json')),
  );
  if (ids.size === 0) fatal(`${dir} holds no feature file, so no feature label can be checked`);
  return ids;
}

function loadCatalog(path) {
  let text;
  try {
    text = readFileSync(path, 'utf8');
  } catch (err) {
    fatal(`cannot read the event catalog ${path}, so no event name was checked: ${err.message}`);
  }
  try {
    return new Map(parseEventCatalog(text).events.map((event) => [event.name, event]));
  } catch (err) {
    if (!(err instanceof CatalogError)) throw err;
    fatal(
      `the event catalog ${path} is invalid, so no event name was checked: ${err.message.split('\n')[0]}`,
    );
  }
}

function main() {
  const args = process.argv.slice(2);
  if (args.length > 2) {
    console.error(usage);
    process.exit(2);
  }
  const dir = args[0] ?? 'spec/slo';
  const catalog = loadCatalog(args[1] ?? join(dir, '..', 'events', 'catalog.json'));
  const featureIds = loadFeatureIds(join(dir, '..', 'features'));

  let entries;
  try {
    entries = readdirSync(dir);
  } catch (err) {
    fatal(`cannot read ${dir}, so nothing was checked: ${err.message}`);
  }
  if (!entries.includes(GLOBAL))
    fatal(`${dir}/${GLOBAL} is missing, so no reference can be checked`);
  const features = entries.filter((file) => file.endsWith('.yaml') && file !== GLOBAL).sort();
  if (features.length === 0) fatal(`${dir} holds no feature file, so there is nothing to check`);

  const globalDocs = loadFile(dir, GLOBAL);
  const names = globalNames(globalDocs);
  const problems = [];
  for (const entry of entries) {
    if (entry !== README && !entry.endsWith('.yaml'))
      problems.push(
        `${entry}: not a .yaml spec file or ${README}, so no rule covers it; rename or move it`,
      );
  }
  checkConditions(globalDocs, (message) => problems.push(message));
  const named = new Set();
  for (const file of features)
    checkFeature(file, loadFile(dir, file), names, catalog, named, featureIds, (message) =>
      problems.push(message),
    );
  let usedByActions;
  try {
    usedByActions = actionEvents(readActionsIn(join(dir, '..', 'features')));
  } catch (err) {
    if (!(err instanceof CatalogError)) throw err;
    fatal(`${err.message}, so no action event was checked`);
  }
  for (const event of catalog.values()) {
    if (event.status === 'planned' && !named.has(event.name) && !usedByActions.has(event.name))
      problems.push(
        `the catalog event ${event.name} is planned but no SLO names it and no action in spec/features uses it; delete it from the catalog, name it in an SLO or use it as the event of an action`,
      );
  }

  if (problems.length > 0) {
    for (const problem of problems) console.error(`slo-specs: ${problem}`);
    console.error(`slo-specs: ${problems.length} rule violation(s) in ${dir}`);
    process.exit(1);
  }
  console.log(`slo-specs: ${features.length} feature files follow the repo rules`);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) main();
