import { PLATFORMS } from './events.mjs';
import { predicatesSql, resolvePredicates } from './sloPredicates.mjs';
import { ROUTE_SOURCE, SloSpecError } from './sloSpec.mjs';

export const GRACE_MS = 30000;
const MAX_ROUTE_LENGTH = 200;
const SHARED_EVENT_COLUMNS =
  'event_type, event_id, correlation_id, payload, occurred_at, platform, app_version';
const SIGNED_AND_OPEN_EVENTS = `(SELECT id, user_id, ${SHARED_EVENT_COLUMNS}, synced_from_prod FROM client_events UNION ALL SELECT id, NULL::uuid AS user_id, ${SHARED_EVENT_COLUMNS}, false AS synced_from_prod FROM open_client_events)`;
const PER_KEY_VALUE = 'search_id';
const CHANNEL_SOURCES = { operational: SIGNED_AND_OPEN_EVENTS, discovery: 'search_events' };

function tableOf(event) {
  if (event.channel === 'discovery') return 'search_events';
  return event.session === 'none' ? 'open_client_events' : 'client_events';
}
const ROUTE_KEYS = {
  notStatus: {
    holds: (v) => Number.isInteger(v) && v >= 100 && v <= 599,
    says: 'must be an HTTP status from 100 to 599',
  },
  notRejectReason: {
    holds: (v) => typeof v === 'string' && /^[a-z][a-z_]{0,31}$/.test(v),
    says: 'must be a reject reason in lower snake case',
  },
};

export class Resolution {
  constructor() {
    this.problems = [];
  }

  add(slo, message) {
    this.problems.push(`${slo.file}: ${slo.name}: ${message}`);
  }
}

function eventNamed(catalog, slo, annotation, text, resolution) {
  const event = catalog.events.find((e) => e.name === text);
  if (event === undefined) {
    resolution.add(
      slo,
      `annotation ${annotation} must name an event in the catalog exactly, got ${JSON.stringify(text)}`,
    );
    return undefined;
  }
  if (event.status === 'legacy') {
    resolution.add(slo, `${annotation} names ${event.name}, which is legacy and not measured`);
    return undefined;
  }
  return event;
}

function routeOf(slo, resolution) {
  const before = resolution.problems.length;
  const route = slo.total.find((entry) => entry.key === 'route')?.value;
  if (slo.good.find((entry) => entry.key === 'route')?.value !== route)
    resolution.add(slo, 'good and total must name the same route');
  for (const { key } of slo.total.filter((entry) => entry.key !== 'route')) {
    resolution.add(
      slo,
      `total.${key}: the total of a route SLO counts every request on the route, so it takes only a route`,
    );
  }
  if (typeof route !== 'string' || route === '' || route.length > MAX_ROUTE_LENGTH) {
    resolution.add(
      slo,
      `a route SLO needs a route of at most ${MAX_ROUTE_LENGTH} characters on total`,
    );
  }
  const found = { notStatus: 0, notRejectReason: '' };
  for (const { key, value } of slo.good.filter((entry) => entry.key !== 'route')) {
    const rule = ROUTE_KEYS[key];
    if (rule === undefined)
      resolution.add(
        slo,
        `good.${key}: a route SLO takes ${Object.keys(ROUTE_KEYS).join(' or ')} besides its route`,
      );
    else if (!rule.holds(value)) resolution.add(slo, `good.${key}: ${rule.says}`);
    else found[key] = value;
  }
  if (resolution.problems.length > before) return undefined;
  return {
    shape: 'route',
    route,
    events: [],
    pending: [],
    tables: [],
    sources: [],
    routeNotStatus: found.notStatus,
    routeNotRejectReason: found.notRejectReason,
  };
}

function shapeOf(hasStart, verdict) {
  if (verdict !== undefined) return 'verdict';
  return hasStart ? 'timed' : 'instance';
}

function verdictOf(catalog, slo, end, resolution) {
  const before = resolution.problems.length;
  const fail = (message) => resolution.add(slo, message);
  if (slo.per !== PER_KEY_VALUE)
    fail(`annotation altune.app/per must be ${PER_KEY_VALUE}, got ${JSON.stringify(slo.per)}`);
  if (slo.start !== undefined)
    fail('a per-search SLO counts one verdict per search, so it takes no altune.app/start');
  if (end.channel !== 'discovery')
    fail(`altune.app/per ${PER_KEY_VALUE} needs a discovery event, and ${end.name} is not one`);
  const other = eventNamed(catalog, slo, 'altune.app/otherwise', slo.otherwise, resolution);
  if (other !== undefined && other.channel !== 'discovery')
    fail(`altune.app/otherwise ${other.name} must be a discovery event`);
  if (other !== undefined && other.name === end.name)
    fail('altune.app/otherwise and altune.app/end must name two events');
  if (slo.otherwiseWhen === undefined || slo.otherwiseWhen.length === 0)
    fail('total.otherwise must name the keys that pick the rows of altune.app/otherwise');
  if (resolution.problems.length > before) return undefined;
  const when = resolvePredicates(
    `${slo.file}: ${slo.name}: total.otherwise`,
    slo.otherwiseWhen,
    [{ role: 'otherwise', event: other }],
    catalog.idKinds,
    resolution.problems,
  );
  return resolution.problems.length > before ? undefined : { event: other, when };
}

function eventSlo(catalog, slo, resolution) {
  const end = eventNamed(catalog, slo, 'altune.app/end', slo.end, resolution);
  const hasStart = slo.start !== undefined;
  const start = hasStart
    ? eventNamed(catalog, slo, 'altune.app/start', slo.start, resolution)
    : undefined;
  if (end === undefined || (hasStart && start === undefined)) return undefined;
  const perSearch =
    slo.per !== undefined || slo.otherwise !== undefined || slo.otherwiseWhen !== undefined;
  const verdict = perSearch ? verdictOf(catalog, slo, end, resolution) : undefined;
  if (perSearch && verdict === undefined) return undefined;
  if (hasStart && start.name === end.name) {
    resolution.add(
      slo,
      `altune.app/start and altune.app/end both name ${end.name}; a timed pair needs two events`,
    );
    return undefined;
  }
  const sides = [
    { role: 'end', event: end },
    ...(hasStart ? [{ role: 'start', event: start }] : []),
  ];
  const before = resolution.problems.length;
  const scope = `${slo.file}: ${slo.name}`;
  const good = resolvePredicates(
    `${scope}: good`,
    slo.good,
    sides,
    catalog.idKinds,
    resolution.problems,
  );
  const total = resolvePredicates(
    `${scope}: total`,
    slo.total,
    sides,
    catalog.idKinds,
    resolution.problems,
  );
  if (resolution.problems.length > before) return undefined;
  const events = hasStart ? [start, end] : [end, ...(verdict ? [verdict.event] : [])];
  const sources = events.map((e) => CHANNEL_SOURCES[e.channel]);
  if (sources.includes(undefined)) {
    resolution.add(
      slo,
      `an event of channel ${events.find((e) => CHANNEL_SOURCES[e.channel] === undefined).channel} has no table`,
    );
    return undefined;
  }
  const tables = events.map(tableOf);
  return {
    shape: shapeOf(hasStart, verdict),
    otherwiseWhen: verdict?.when ?? [],
    route: '',
    routeNotStatus: 0,
    routeNotRejectReason: '',
    tables,
    sources,
    events: events.map((e) => e.name),
    pending: events.filter((e) => e.status !== 'live').map((e) => e.name),
    sides,
    good,
    total,
  };
}

function checkPlatform(slo, resolution) {
  if (slo.platform === undefined) return;
  if (!PLATFORMS.includes(slo.platform) || slo.source === ROUTE_SOURCE) {
    resolution.add(
      slo,
      `annotation altune.app/platform must be one of ${PLATFORMS.join(', ')} on a client-events SLO, got ${JSON.stringify(slo.platform)}`,
    );
  }
}

function resolveSlo(catalog, slo, resolution) {
  checkPlatform(slo, resolution);
  checkHold(slo, resolution);
  if (typeof slo.end !== 'string' && slo.source !== ROUTE_SOURCE) {
    resolution.add(slo, 'annotation altune.app/end must name the event that ends the journey');
    return undefined;
  }
  const resolved =
    slo.source === ROUTE_SOURCE ? routeOf(slo, resolution) : eventSlo(catalog, slo, resolution);
  if (resolved === undefined) return undefined;
  const held = typeof slo.hold === 'string' ? [slo.hold.trim()] : [];
  return { ...slo, ...resolved, pending: [...resolved.pending, ...held] };
}

function checkHold(slo, resolution) {
  if (slo.hold === undefined) return;
  if (typeof slo.hold !== 'string' || slo.hold.trim() === '' || slo.source === ROUTE_SOURCE) {
    resolution.add(
      slo,
      'annotation altune.app/pending must be the reason, as non-empty text, on a client-events SLO',
    );
  }
}

function graceOf(slos) {
  const elapsed = slos.flatMap((s) => s.good).filter((p) => p.field.name === 'elapsed_ms');
  const limits = elapsed
    .filter((p) => p.op === '<=' || p.op === 'between')
    .map((p) => [p.value].flat().at(-1));
  return Math.max(0, ...limits) + GRACE_MS;
}

function groupKey(slo) {
  return [
    slo.shape,
    ...slo.events,
    ...slo.sources,
    predicatesSql(slo.total),
    predicatesSql(slo.otherwiseWhen ?? []),
    slo.platform ?? '',
  ].join('|');
}

function platformSql(alias, platform) {
  return platform === '' ? '' : ` AND ${alias}.platform = '${platform}'`;
}

function sameJourneyOwner(startSource, endSource) {
  const userless = [];
  if (startSource === SIGNED_AND_OPEN_EVENTS) userless.push('s.user_id IS NULL');
  if (endSource === SIGNED_AND_OPEN_EVENTS) userless.push('x.user_id IS NULL');
  const owners = [...userless, 'x.user_id = s.user_id'];
  return owners.length === 1 ? owners[0] : `(${owners.join(' OR ')})`;
}

function timedSql(group, goods) {
  const [start, end] = group.events;
  const [startSource, endSource] = group.sources;
  const judged = `(e.payload IS NOT NULL OR s.occurred_at < $2::timestamptz - interval '${group.graceMs} milliseconds')`;
  const total = predicatesSql(group.total);
  const startTotal = predicatesSql(group.total.filter((p) => p.role === 'start'));
  const endTotal = predicatesSql(group.total.filter((p) => p.role === 'end'));
  const counted = `${startTotal} AND (e.payload IS NULL OR ${endTotal})`;
  const columns = goods.map(
    (good, i) =>
      `count(*) FILTER (WHERE e.payload IS NOT NULL AND ${total} AND ${good}) AS good_${i}`,
  );
  return [
    "SELECT COALESCE(s.platform, '') AS platform, COALESCE(s.app_version, '') AS app_version,",
    `count(*) FILTER (WHERE ${judged} AND ${counted}) AS total,`,
    `${columns.join(', ')}`,
    `FROM ${startSource} s`,
    `LEFT JOIN LATERAL (SELECT x.payload FROM ${endSource} x`,
    `WHERE ${sameJourneyOwner(startSource, endSource)} AND x.correlation_id = s.correlation_id AND x.event_type = '${end}' AND NOT x.synced_from_prod`,
    'ORDER BY x.occurred_at, x.id LIMIT 1) e ON TRUE',
    `WHERE s.event_type = '${start}' AND NOT s.synced_from_prod AND s.correlation_id IS NOT NULL AND s.occurred_at >= $1::timestamptz AND s.occurred_at < $2::timestamptz${platformSql('s', group.platform)}`,
    'GROUP BY 1, 2',
  ].join(' ');
}

function instanceSql(group, goods) {
  const total = predicatesSql(group.total);
  const columns = goods.map(
    (good, i) => `count(*) FILTER (WHERE ${total} AND ${good}) AS good_${i}`,
  );
  return [
    "SELECT COALESCE(e.platform, '') AS platform, COALESCE(e.app_version, '') AS app_version,",
    `count(*) FILTER (WHERE ${total}) AS total,`,
    `${columns.join(', ')}`,
    `FROM ${group.sources[0]} e`,
    `WHERE e.event_type = '${group.events[0]}' AND NOT e.synced_from_prod AND e.occurred_at >= $1::timestamptz AND e.occurred_at < $2::timestamptz${platformSql('e', group.platform)}`,
    'GROUP BY 1, 2',
  ].join(' ');
}

function verdictSql(group, goods) {
  const [end, otherwise] = group.events;
  const first = `e.event_type = '${end}' AND ${predicatesSql(group.total)}`;
  const instead = `e.event_type = '${otherwise}' AND ${predicatesSql(group.otherwiseWhen)}`;
  const earlierFirst = `p.event_type = '${end}' AND ${predicatesSql(group.total, 'p')}`;
  const earlierInstead = `p.event_type = '${otherwise}' AND ${predicatesSql(group.otherwiseWhen, 'p')}`;
  const columns = goods.map(
    (good, i) => `count(*) FILTER (WHERE e.event_type = '${end}' AND ${good}) AS good_${i}`,
  );
  return [
    "SELECT COALESCE(e.platform, '') AS platform, COALESCE(e.app_version, '') AS app_version,",
    'count(*) AS total,',
    `${columns.join(', ')}`,
    'FROM (SELECT DISTINCT ON (e.user_id, e.search_id) e.event_type, e.payload, e.platform, e.app_version',
    `FROM ${group.sources[0]} e`,
    `WHERE e.search_id IS NOT NULL AND NOT e.synced_from_prod AND e.occurred_at >= $1::timestamptz AND e.occurred_at < $2::timestamptz${platformSql('e', group.platform)}`,
    `AND ((${first}) OR (${instead}))`,
    `AND NOT EXISTS (SELECT 1 FROM ${group.sources[0]} p WHERE p.search_id = e.search_id AND p.user_id = e.user_id AND NOT p.synced_from_prod AND p.occurred_at < $1::timestamptz AND ((${earlierFirst}) OR (${earlierInstead})))`,
    `ORDER BY e.user_id, e.search_id, (e.event_type = '${end}') DESC, e.occurred_at, e.id) e`,
    'GROUP BY 1, 2',
  ].join(' ');
}

function sqlOf(group, goods) {
  if (group.shape === 'timed') return timedSql(group, goods);
  return group.shape === 'verdict' ? verdictSql(group, goods) : instanceSql(group, goods);
}

function queriesOf(slos) {
  const groups = new Map();
  for (const slo of slos.filter((s) => s.shape !== 'route')) {
    const key = groupKey(slo);
    if (!groups.has(key))
      groups.set(key, {
        key,
        shape: slo.shape,
        events: slo.events,
        tables: slo.tables,
        sources: slo.sources,
        total: slo.total,
        otherwiseWhen: slo.otherwiseWhen ?? [],
        platform: slo.platform ?? '',
        members: [],
      });
    groups.get(key).members.push(slo);
  }
  const ordered = [...groups.values()].sort((a, b) => a.key.localeCompare(b.key));
  return ordered.map((group, i) => {
    const goods = group.members.map((m) => predicatesSql(m.good));
    group.id = `q${String(i + 1).padStart(3, '0')}`;
    group.members.forEach((m, j) => {
      m.query = group.id;
      m.column = `good_${j}`;
    });
    group.graceMs = graceOf(group.members);
    const sql = sqlOf(group, goods);
    return { id: group.id, sql, graceMs: group.shape === 'timed' ? group.graceMs : 0 };
  });
}

export function buildSloModel(catalog, spec) {
  const resolution = new Resolution();
  const slos = spec.slos.map((slo) => resolveSlo(catalog, slo, resolution));
  if (resolution.problems.length > 0) throw new SloSpecError(resolution.problems);
  const queries = queriesOf(slos);
  return { slos, queries, alerts: spec.alerts };
}
