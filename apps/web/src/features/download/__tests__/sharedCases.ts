import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { fieldsOf, listOf, numberOf, textOf, textOrNull } from '@shared/apiClient';
import type { ServerFrame } from '@features/download/core/frames';
import type {
  DownloadEntry,
  LifecycleEvent,
  LifecycleState,
  Meta,
  TimerKind,
  TrackStatus,
} from '@features/download/core/lifecycle';
import type { Phase } from '@features/download/core/phase';

const CASES_DIRECTORY = `${resolve(process.cwd(), '../../packages/test-cases/download')}/`;

export type Fields = Readonly<Record<string, unknown>>;

export function load(file: string): Fields {
  const parsed: unknown = JSON.parse(readFileSync(`${CASES_DIRECTORY}${file}`, 'utf8'));
  return fieldsOf(parsed, file);
}

export function casesOf(file: string, key = 'cases'): Fields[] {
  return listOf(load(file)[key], `${file}.${key}`, fieldsOf);
}

export function namedCases(file: string, key = 'cases'): (readonly [string, Fields])[] {
  return casesOf(file, key).map((row) => [textOf(row['name'], 'name'), row] as const);
}

function choice<T extends string>(value: unknown, allowed: readonly T[], at: string): T {
  const found = allowed.find((candidate) => candidate === value);
  if (found === undefined)
    throw new Error(`${at}: ${String(value)} is not one of ${allowed.join(', ')}`);
  return found;
}

const PHASES: readonly Phase[] = ['finding', 'downloading', 'finishing', 'done', 'failed'];
const IN_FLIGHT = ['finding', 'downloading', 'finishing'] as const;
const STATUSES: readonly TrackStatus[] = ['pending', 'ready', 'failed'];
const TIMERS: readonly TimerKind[] = ['dwell', 'hold'];

function metaOf(value: unknown, at: string): Meta {
  const fields = fieldsOf(value, at);
  return {
    title: textOrNull(fields['title'], `${at}.title`),
    artist: textOrNull(fields['artist'], `${at}.artist`),
  };
}

function entryOf(value: unknown, at: string): DownloadEntry {
  const fields = fieldsOf(value, at);
  return {
    trackId: textOf(fields['trackId'], `${at}.trackId`),
    phase: choice(fields['phase'], PHASES, `${at}.phase`),
    ...metaOf(fields, at),
  };
}

export function barEntryOf(value: unknown, at: string): DownloadEntry {
  const fields = fieldsOf(value, at);
  return entryOf({ ...fields, artist: null }, at);
}

export function stateOf(value: unknown, at: string): LifecycleState {
  const fields = fieldsOf(value, at);
  const entries = fieldsOf(fields['entries'], `${at}.entries`);
  const statuses = fieldsOf(fields['statuses'], `${at}.statuses`);
  return {
    entries: Object.fromEntries(
      Object.entries(entries).map(([id, entry]) => [id, entryOf(entry, `${at}.entries.${id}`)]),
    ),
    statuses: Object.fromEntries(
      Object.entries(statuses).map(([id, status]) => [
        id,
        choice(status, STATUSES, `${at}.statuses.${id}`),
      ]),
    ),
  };
}

export function eventOf(value: unknown, at: string): LifecycleEvent {
  const fields = fieldsOf(value, at);
  const type = textOf(fields['type'], `${at}.type`);
  if (type === 'signedOut') return { type };
  const trackId = textOf(fields['trackId'], `${at}.trackId`);
  switch (type) {
    case 'started':
      return { type, trackId, meta: metaOf(fields['meta'], `${at}.meta`) };
    case 'progressed':
      return {
        type,
        trackId,
        phase: choice(fields['phase'], IN_FLIGHT, `${at}.phase`),
        meta: metaOf(fields['meta'], `${at}.meta`),
      };
    case 'timer':
      return { type, trackId, timer: choice(fields['timer'], TIMERS, `${at}.timer`) };
    case 'completed':
    case 'failed':
    case 'replaceFailed':
    case 'deleted':
    case 'retried':
    case 'retryRefused':
      return { type, trackId };
    default:
      throw new Error(`${at}: unknown event type ${type}`);
  }
}

export function frameOf(value: unknown, at: string): ServerFrame {
  const fields = fieldsOf(value, at);
  return {
    id: textOf(fields['id'], `${at}.id`),
    event: textOf(fields['event'], `${at}.event`),
    data: fieldsOf(fields['data'], `${at}.data`),
  };
}

export function generatedEvents(spec: unknown, at: string): LifecycleEvent[] {
  const fields = fieldsOf(spec, at);
  const prefix = textOf(fields['prefix'], `${at}.prefix`);
  const count = numberOf(fields['count'], `${at}.count`);
  return Array.from({ length: count }, (_unused, index) =>
    eventOf({ type: fields['type'], trackId: `${prefix}${String(index)}` }, at),
  );
}
