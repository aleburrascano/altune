import { basename } from 'node:path';
import { CatalogError } from './events.mjs';
import { readSloSpecs } from './sloSpec.mjs';

export const ELAPSED_FIELD = 'elapsed_ms';
const UNOWNED_AREA = 'core';
const SERVER_REPORTED_PREFIX = 'server_';

export function stepFields(event) {
  return event.fields.filter(
    (field) =>
      !field.required &&
      field.name.endsWith('_ms') &&
      field.name !== ELAPSED_FIELD &&
      !field.name.startsWith(SERVER_REPORTED_PREFIX),
  );
}

function stepsByStartOf(byName, startsOf) {
  const stepsByStart = new Map();
  for (const [end, starts] of startsOf) {
    for (const start of starts) {
      const steps = stepsByStart.get(start) ?? new Set();
      for (const field of stepFields(byName.get(end))) steps.add(field.name);
      stepsByStart.set(start, steps);
    }
  }
  return new Map(
    [...stepsByStart]
      .map(([start, steps]) => [start, [...steps].sort()])
      .filter(([, steps]) => steps.length > 0),
  );
}

export function readJourneys(root, catalog) {
  const byName = new Map(catalog.events.map((event) => [event.name, event]));
  const startsOf = new Map();
  const starting = new Set();
  const problems = [];
  const { slos } = readSloSpecs(root);
  for (const slo of slos.filter((s) => s.start !== undefined && s.end !== undefined)) {
    for (const name of [slo.start, slo.end]) {
      const status = byName.get(name)?.status;
      if (status === undefined || status === 'legacy')
        problems.push(
          `${slo.file}: ${slo.name}: ${name} is not a live or planned event in the event catalog`,
        );
    }
    if (!startsOf.has(slo.end)) startsOf.set(slo.end, new Set());
    startsOf.get(slo.end).add(slo.start);
    starting.add(slo.start);
  }
  if (problems.length > 0) throw new CatalogError(problems);
  const sorted = new Map([...startsOf].map(([end, starts]) => [end, [...starts].sort()]));
  const liveEvents = new Set(
    catalog.events.filter((event) => event.status === 'live').map((event) => event.name),
  );
  return {
    startsOf: sorted,
    starting,
    areas: areasOf(slos),
    liveEvents,
    stepsByStart: stepsByStartOf(byName, sorted),
  };
}

function areasOf(slos) {
  const areas = new Map();
  for (const slo of slos) {
    const area = basename(slo.file, '.yaml');
    for (const name of [slo.start, slo.end]) {
      if (name !== undefined && !areas.has(name)) areas.set(name, area);
    }
  }
  return areas;
}

export function areaOf(journeys, event) {
  return journeys.areas.get(event.name) ?? UNOWNED_AREA;
}

export function journeyRole(journeys, event) {
  return { ends: journeys.startsOf.get(event.name), starts: journeys.starting.has(event.name) };
}

export function journeyFields(journeys, event) {
  const { ends, starts } = journeyRole(journeys, event);
  return ends === undefined && !starts
    ? event.fields
    : event.fields.filter((field) => field.name !== ELAPSED_FIELD);
}

export function sentWithoutJourney(journeys, event) {
  const { ends, starts } = journeyRole(journeys, event);
  const unjoined =
    ends === undefined ? false : !ends.some((start) => journeys.liveEvents.has(start));
  return unjoined || (ends === undefined && !starts);
}

export function suppliesElapsed(journeys, event) {
  return (
    journeyRole(journeys, event).ends !== undefined &&
    event.fields.some((field) => field.name === ELAPSED_FIELD)
  );
}
