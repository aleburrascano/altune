import { createHash } from 'node:crypto';
import { holds } from './sloPredicates.mjs';

function slotOf(predicate) {
  return `${predicate.role}:${predicate.field.name}`;
}

function domainOf(field, predicates) {
  if (field.type === 'boolean') return [true, false];
  if (field.type === 'enum') return field.values;
  const points = new Set([field.minimum, field.maximum]);
  for (const predicate of predicates) {
    for (const bound of [predicate.value].flat())
      for (const step of [-1, 0, 1]) points.add(bound + step);
  }
  const whole = field.type === 'integer';
  return [...points]
    .filter((v) => v >= field.minimum && v <= field.maximum && (!whole || Number.isInteger(v)))
    .sort((a, b) => a - b);
}

function slotsOf(slo) {
  const slots = new Map();
  for (const [part, predicates] of [
    ['total', slo.total],
    ['good', slo.good],
  ]) {
    for (const predicate of predicates) {
      const slot = slots.get(slotOf(predicate)) ?? {
        role: predicate.role,
        field: predicate.field,
        total: [],
        good: [],
      };
      slot[part].push(predicate);
      slots.set(slotOf(predicate), slot);
    }
  }
  return [...slots.values()];
}

function baseOf(event) {
  return Object.fromEntries(Object.entries(event.example).filter(([, value]) => value !== null));
}

function correlationOf(slo, outcome) {
  const hex = createHash('sha1').update(`synth-${slo.name}-${outcome}`).digest('hex');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-4${hex.slice(13, 16)}-8${hex.slice(17, 20)}-${hex.slice(20, 32)}`;
}

const OPEN_TABLE = 'open_client_events';
const SIGNED_TABLE = 'client_events';

function tableOf(slo, side, payload) {
  const table = side.role === 'start' ? slo.tables[0] : slo.tables.at(-1);
  const session = side.event.session;
  const when = typeof session === 'object' ? session.noneWhen : undefined;
  const signedOut = when?.values.includes(payload[when.field]) === true;
  return table === SIGNED_TABLE && signedOut ? OPEN_TABLE : table;
}

function heldOf(slo) {
  return slo.pending.length > 0 ? { held: true } : undefined;
}

function eventRow(slo, side, payload, outcome, offsetMs) {
  const table = tableOf(slo, side, payload);
  return {
    table,
    event_type: side.event.name,
    correlation_id: correlationOf(slo, outcome),
    ...(slo.shape === 'verdict' ? { search_id: correlationOf(slo, outcome) } : undefined),
    offset_ms: offsetMs,
    payload,
    ...(slo.platform === undefined ? undefined : { platform: slo.platform }),
  };
}

function badSlot(slots) {
  for (const slot of slots.filter((s) => s.good.length > 0)) {
    const all = [...slot.total, ...slot.good];
    const value = domainOf(slot.field, all).find(
      (v) => slot.total.every((p) => holds(p, v)) && !slot.good.every((p) => holds(p, v)),
    );
    if (value !== undefined) return { slot, value };
  }
  return undefined;
}

function journey(slo, slots, outcome, override) {
  const payloads = new Map(slo.sides.map((side) => [side.role, baseOf(side.event)]));
  for (const slot of slots) {
    const all = [...slot.total, ...slot.good];
    const value =
      override?.slot === slot
        ? override.value
        : domainOf(slot.field, all).find((v) => all.every((p) => holds(p, v)));
    payloads.get(slot.role)[slot.field.name] = value;
  }
  const ordered = [...slo.sides].reverse();
  return ordered.map((side, i) => eventRow(slo, side, payloads.get(side.role), outcome, i));
}

export function synthOf(slo, problems) {
  const slots = slotsOf(slo);
  const unsatisfiable = slots.find((slot) => {
    const all = [...slot.total, ...slot.good];
    return !domainOf(slot.field, all).some((v) => all.every((p) => holds(p, v)));
  });
  if (unsatisfiable !== undefined) {
    problems.push(
      `${slo.file}: ${slo.name}: no value of ${unsatisfiable.field.name} satisfies its predicates, so no good instance exists`,
    );
    return undefined;
  }
  const bad = badSlot(slots);
  if (bad === undefined && slo.shape === 'timed') {
    return {
      name: slo.name,
      good: journey(slo, slots, 'good'),
      bad: journey(slo, slots, 'bad').slice(0, 1),
      ...heldOf(slo),
    };
  }
  if (bad === undefined) {
    problems.push(
      `${slo.file}: ${slo.name}: good has no predicate beyond total that a value can break, so no bad instance exists`,
    );
    return undefined;
  }
  return {
    name: slo.name,
    good: journey(slo, slots, 'good'),
    bad: journey(slo, slots, 'bad', bad),
    ...heldOf(slo),
  };
}

export function synthModel(model) {
  const problems = [];
  const synthesised = model.slos
    .filter((s) => s.shape !== 'route')
    .map((slo) => synthOf(slo, problems));
  return { problems, slos: synthesised.filter((s) => s !== undefined) };
}
