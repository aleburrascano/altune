import { predicatesSql, resolvePredicates } from "./sloPredicates.mjs";
import { ROUTE_SOURCE, SloSpecError } from "./sloSpec.mjs";

export const GRACE_MS = 30000;
const MAX_ROUTE_LENGTH = 200;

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
    resolution.add(slo, `annotation ${annotation} must name an event in the catalog exactly, got ${JSON.stringify(text)}`);
    return undefined;
  }
  if (event.status === "legacy") {
    resolution.add(slo, `${annotation} names ${event.name}, which is legacy and not measured`);
    return undefined;
  }
  return event;
}

function routeOf(slo, resolution) {
  const keys = [...slo.good, ...slo.total];
  const route = slo.total.find((entry) => entry.key === "route")?.value;
  if (slo.good.find((entry) => entry.key === "route")?.value !== route) resolution.add(slo, "good and total must name the same route");
  for (const { key } of keys.filter((entry) => entry.key !== "route")) {
    resolution.add(slo, `${key}: a route SLO takes only a route; route outcome predicates are not defined yet`);
  }
  if (typeof route !== "string" || route === "" || route.length > MAX_ROUTE_LENGTH) {
    resolution.add(slo, `a route SLO needs a route of at most ${MAX_ROUTE_LENGTH} characters on total`);
    return undefined;
  }
  return { shape: "route", route, events: [], pending: [] };
}

function eventSlo(catalog, slo, resolution) {
  const end = eventNamed(catalog, slo, "altune.app/end", slo.end, resolution);
  const hasStart = slo.start !== undefined;
  const start = hasStart ? eventNamed(catalog, slo, "altune.app/start", slo.start, resolution) : undefined;
  if (end === undefined || (hasStart && start === undefined)) return undefined;
  if (hasStart && start.name === end.name) {
    resolution.add(slo, `altune.app/start and altune.app/end both name ${end.name}; a timed pair needs two events`);
    return undefined;
  }
  const sides = [{ role: "end", event: end }, ...(hasStart ? [{ role: "start", event: start }] : [])];
  const before = resolution.problems.length;
  const scope = `${slo.file}: ${slo.name}`;
  const good = resolvePredicates(`${scope}: good`, slo.good, sides, catalog.idKinds, resolution.problems);
  const total = resolvePredicates(`${scope}: total`, slo.total, sides, catalog.idKinds, resolution.problems);
  if (resolution.problems.length > before) return undefined;
  const events = hasStart ? [start, end] : [end];
  return {
    shape: hasStart ? "timed" : "instance",
    route: "",
    events: events.map((e) => e.name),
    pending: events.filter((e) => e.status !== "live").map((e) => e.name),
    sides,
    good,
    total,
  };
}

function resolveSlo(catalog, slo, resolution) {
  if (typeof slo.end !== "string" && slo.source !== ROUTE_SOURCE) {
    resolution.add(slo, "annotation altune.app/end must name the event that ends the journey");
    return undefined;
  }
  const resolved = slo.source === ROUTE_SOURCE ? routeOf(slo, resolution) : eventSlo(catalog, slo, resolution);
  return resolved === undefined ? undefined : { ...slo, ...resolved };
}

function graceOf(slos) {
  const elapsed = slos.flatMap((s) => s.good).filter((p) => p.field.name === "elapsed_ms");
  const limits = elapsed.filter((p) => p.op === "<=" || p.op === "between").map((p) => [p.value].flat().at(-1));
  return Math.max(0, ...limits) + GRACE_MS;
}

function groupKey(slo) {
  return [slo.shape, ...slo.events, predicatesSql(slo.total)].join("|");
}

function timedSql(group, goods) {
  const [start, end] = group.events;
  const judged = `(e.payload IS NOT NULL OR s.occurred_at < $2::timestamptz - interval '${group.graceMs} milliseconds')`;
  const total = predicatesSql(group.total);
  const startTotal = predicatesSql(group.total.filter((p) => p.role === "start"));
  const endTotal = predicatesSql(group.total.filter((p) => p.role === "end"));
  const counted = `${startTotal} AND (e.payload IS NULL OR ${endTotal})`;
  const columns = goods.map((good, i) => `count(*) FILTER (WHERE e.payload IS NOT NULL AND ${total} AND ${good}) AS good_${i}`);
  return [
    "SELECT COALESCE(s.platform, '') AS platform, COALESCE(s.app_version, '') AS app_version,",
    `count(*) FILTER (WHERE ${judged} AND ${counted}) AS total,`,
    `${columns.join(", ")}`,
    "FROM client_events s",
    "LEFT JOIN LATERAL (SELECT x.payload FROM client_events x",
    `WHERE x.user_id = s.user_id AND x.correlation_id = s.correlation_id AND x.event_type = '${end}'`,
    "ORDER BY x.occurred_at, x.id LIMIT 1) e ON TRUE",
    `WHERE s.event_type = '${start}' AND s.correlation_id IS NOT NULL AND s.occurred_at >= $1::timestamptz AND s.occurred_at < $2::timestamptz`,
    "GROUP BY 1, 2",
  ].join(" ");
}

function instanceSql(group, goods) {
  const total = predicatesSql(group.total);
  const columns = goods.map((good, i) => `count(*) FILTER (WHERE ${total} AND ${good}) AS good_${i}`);
  return [
    "SELECT COALESCE(e.platform, '') AS platform, COALESCE(e.app_version, '') AS app_version,",
    `count(*) FILTER (WHERE ${total}) AS total,`,
    `${columns.join(", ")}`,
    "FROM client_events e",
    `WHERE e.event_type = '${group.events[0]}' AND e.occurred_at >= $1::timestamptz AND e.occurred_at < $2::timestamptz`,
    "GROUP BY 1, 2",
  ].join(" ");
}

function queriesOf(slos) {
  const groups = new Map();
  for (const slo of slos.filter((s) => s.shape !== "route")) {
    const key = groupKey(slo);
    if (!groups.has(key)) groups.set(key, { key, shape: slo.shape, events: slo.events, total: slo.total, members: [] });
    groups.get(key).members.push(slo);
  }
  const ordered = [...groups.values()].sort((a, b) => a.key.localeCompare(b.key));
  return ordered.map((group, i) => {
    const goods = group.members.map((m) => predicatesSql(m.good));
    group.id = `q${String(i + 1).padStart(3, "0")}`;
    group.members.forEach((m, j) => {
      m.query = group.id;
      m.column = `good_${j}`;
    });
    group.graceMs = graceOf(group.members);
    const sql = group.shape === "timed" ? timedSql(group, goods) : instanceSql(group, goods);
    return { id: group.id, sql };
  });
}

export function buildSloModel(catalog, spec) {
  const resolution = new Resolution();
  const slos = spec.slos.map((slo) => resolveSlo(catalog, slo, resolution));
  if (resolution.problems.length > 0) throw new SloSpecError(resolution.problems);
  const queries = queriesOf(slos);
  return { slos, queries, alerts: spec.alerts };
}
