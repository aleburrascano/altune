import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import yaml from 'js-yaml';

export const SLO_DIR = 'spec/slo';
export const ROUTE_SOURCE = 'api-routes';
export const EVENT_SOURCE = 'client-events';

const GLOBAL_FILE = '_global.yaml';
const PROSE_KEY = 'journey';
const OTHERWISE_KEY = 'otherwise';
const TIERS = ['headline', 'diagnostic', 'aspirational'];
const NAME_PATTERN = /^[a-z][a-z0-9-]{0,127}$/;
const WINDOW_PATTERN = /^([1-9][0-9]*)([dw])$/;
const DURATION_PATTERN = /^([1-9][0-9]*)([smh])$/;
const COUNT_PATTERN = /^[1-9][0-9]*$/;
const SECONDS = { s: 1, m: 60, h: 3600 };
const DAYS = { d: 1, w: 7 };

export class SloSpecError extends Error {
  constructor(problems) {
    super(problems.join('\n'));
    this.name = 'SloSpecError';
    this.problems = problems;
  }
}

function isObject(value) {
  return value !== null && typeof value === 'object' && !Array.isArray(value);
}

function seconds(text) {
  const match = typeof text === 'string' ? DURATION_PATTERN.exec(text) : null;
  return match === null ? undefined : Number(match[1]) * SECONDS[match[2]];
}

function readConditions(file, docs, problems) {
  const byName = new Map();
  for (const doc of docs.filter(
    (d) => isObject(d) && d.kind === 'AlertCondition' && isObject(d.metadata),
  )) {
    const name = doc.metadata.name;
    const spec = isObject(doc.spec) ? doc.spec : {};
    const condition = isObject(spec.condition) ? spec.condition : {};
    const annotations = isObject(doc.metadata.annotations) ? doc.metadata.annotations : {};
    const total = annotations['altune.app/min-total'];
    const bad = annotations['altune.app/min-bad'];
    const read = {
      threshold: condition.threshold,
      longSeconds: seconds(condition.lookbackWindow),
      shortSeconds: seconds(condition.alertAfter),
      minTotal: COUNT_PATTERN.test(total) ? Number(total) : undefined,
      minBad: COUNT_PATTERN.test(bad) ? Number(bad) : undefined,
    };
    const ok =
      typeof read.threshold === 'number' &&
      read.threshold > 0 &&
      Object.values(read).every((v) => v !== undefined);
    if (!ok)
      problems.push(
        `${file}: ${name}: a burn rate condition needs a positive threshold, lookbackWindow, alertAfter and the min-total and min-bad annotations`,
      );
    else if (read.shortSeconds >= read.longSeconds)
      problems.push(`${file}: ${name}: alertAfter must be shorter than lookbackWindow`);
    else byName.set(name, read);
  }
  return byName;
}

function readAlerts(file, docs, problems) {
  const conditions = readConditions(file, docs, problems);
  const alerts = [];
  for (const doc of docs.filter(
    (d) => isObject(d) && d.kind === 'AlertPolicy' && isObject(d.metadata),
  )) {
    const refs =
      isObject(doc.spec) && Array.isArray(doc.spec.conditions) ? doc.spec.conditions : [];
    const condition =
      refs.length === 1 && isObject(refs[0]) ? conditions.get(refs[0].conditionRef) : undefined;
    if (condition === undefined)
      problems.push(
        `${file}: ${doc.metadata.name}: an alert policy must hold exactly one conditionRef naming a valid AlertCondition`,
      );
    else alerts.push({ name: doc.metadata.name, ...condition });
  }
  return alerts.sort((a, b) => a.name.localeCompare(b.name));
}

function readSide(where, side, problems) {
  const source = isObject(side) && isObject(side.metricSource) ? side.metricSource : undefined;
  if (source === undefined || !isObject(source.spec)) {
    problems.push(`${where}: must hold a metricSource with a spec`);
    return undefined;
  }
  const entries = Object.entries(source.spec).filter(
    ([key]) => key !== PROSE_KEY && key !== OTHERWISE_KEY,
  );
  const otherwise = source.spec[OTHERWISE_KEY];
  if (otherwise !== undefined && !isObject(otherwise)) {
    problems.push(`${where}: ${OTHERWISE_KEY} must hold the keys that pick its rows`);
    return undefined;
  }
  return {
    ref: source.metricSourceRef,
    entries: entries.map(([key, value]) => ({ key, value })),
    otherwise:
      otherwise === undefined
        ? undefined
        : Object.entries(otherwise).map(([key, value]) => ({ key, value })),
  };
}

function readSlo(file, doc, problems) {
  const metadata = isObject(doc.metadata) ? doc.metadata : {};
  const name = metadata.name;
  const where = `${file}: ${name}`;
  const spec = isObject(doc.spec) ? doc.spec : {};
  const annotations = isObject(metadata.annotations) ? metadata.annotations : {};
  const before = problems.length;

  if (typeof name !== 'string' || !NAME_PATTERN.test(name))
    problems.push(
      `${file}: an SLO name must be lower case words joined by hyphens, got ${JSON.stringify(name)}`,
    );
  const tier = isObject(metadata.labels) ? metadata.labels.tier : undefined;
  if (!TIERS.includes(tier))
    problems.push(`${where}: labels.tier must be one of ${TIERS.join(', ')}`);
  if (typeof spec.service !== 'string')
    problems.push(`${where}: spec.service must name the feature`);

  const objective =
    Array.isArray(spec.objectives) && spec.objectives.length === 1 ? spec.objectives[0] : undefined;
  const target = isObject(objective) ? objective.target : undefined;
  if (typeof target !== 'number' || !(target > 0 && target < 1))
    problems.push(`${where}: objectives must hold one objective with a target between 0 and 1`);

  const window =
    Array.isArray(spec.timeWindow) && spec.timeWindow.length === 1 && isObject(spec.timeWindow[0])
      ? WINDOW_PATTERN.exec(spec.timeWindow[0].duration)
      : null;
  if (window === null)
    problems.push(`${where}: timeWindow must hold one window written as days or weeks, such as 4w`);

  const policies = Array.isArray(spec.alertPolicies) ? spec.alertPolicies : [];
  if (
    policies.length > 1 ||
    !policies.every((p) => isObject(p) && typeof p.alertPolicyRef === 'string')
  )
    problems.push(`${where}: alertPolicies must hold at most one alertPolicyRef`);

  const ratio =
    isObject(spec.indicator) &&
    isObject(spec.indicator.spec) &&
    isObject(spec.indicator.spec.ratioMetric)
      ? spec.indicator.spec.ratioMetric
      : {};
  const good = readSide(`${where}: good`, ratio.good, problems);
  const total = readSide(`${where}: total`, ratio.total, problems);
  if (good?.otherwise !== undefined)
    problems.push(`${where}: good: ${OTHERWISE_KEY} belongs on total, which counts the searches`);
  if (good !== undefined && total !== undefined && good.ref !== total.ref)
    problems.push(`${where}: good and total must read the same metricSourceRef`);
  if (good !== undefined && ![EVENT_SOURCE, ROUTE_SOURCE].includes(good.ref))
    problems.push(
      `${where}: metricSourceRef must be ${EVENT_SOURCE} or ${ROUTE_SOURCE}, got ${JSON.stringify(good.ref)}`,
    );

  if (problems.length > before) return undefined;
  return {
    name,
    feature: spec.service,
    tier,
    target,
    windowDays: Number(window[1]) * DAYS[window[2]],
    policy: policies.length === 1 ? policies[0].alertPolicyRef : '',
    start: annotations['altune.app/start'],
    end: annotations['altune.app/end'],
    per: annotations['altune.app/per'],
    otherwise: annotations['altune.app/otherwise'],
    platform: annotations['altune.app/platform'],
    hold: annotations['altune.app/pending'],
    source: good.ref,
    good: good.entries,
    total: total.entries,
    otherwiseWhen: total.otherwise,
    file,
  };
}

function loadDocs(root, file) {
  try {
    return yaml.loadAll(readFileSync(join(root, SLO_DIR, file), 'utf8'));
  } catch (err) {
    throw new SloSpecError([
      `${SLO_DIR}/${file}: cannot be read as YAML: ${err.message.split('\n')[0]}`,
    ]);
  }
}

export function readSloSpecs(root) {
  const dir = join(root, SLO_DIR);
  if (!existsSync(dir)) throw new SloSpecError([`${SLO_DIR}: is missing`]);
  const files = readdirSync(dir)
    .filter((f) => f.endsWith('.yaml'))
    .sort();
  if (!files.includes(GLOBAL_FILE))
    throw new SloSpecError([`${SLO_DIR}/${GLOBAL_FILE}: is missing`]);
  const problems = [];
  const alerts = readAlerts(`${SLO_DIR}/${GLOBAL_FILE}`, loadDocs(root, GLOBAL_FILE), problems);
  const slos = [];
  const seen = new Set();
  for (const file of files.filter((f) => f !== GLOBAL_FILE)) {
    for (const doc of loadDocs(root, file).filter((d) => isObject(d) && d.kind === 'SLO')) {
      const slo = readSlo(`${SLO_DIR}/${file}`, doc, problems);
      if (slo === undefined) continue;
      if (seen.has(slo.name)) problems.push(`${slo.file}: ${slo.name}: the name is used twice`);
      seen.add(slo.name);
      if (slo.policy !== '' && !alerts.some((a) => a.name === slo.policy))
        problems.push(
          `${slo.file}: ${slo.name}: alertPolicyRef "${slo.policy}" is not an AlertPolicy in ${GLOBAL_FILE}`,
        );
      slos.push(slo);
    }
  }
  if (problems.length > 0) throw new SloSpecError(problems);
  return { slos: slos.sort((a, b) => a.name.localeCompare(b.name)), alerts };
}
