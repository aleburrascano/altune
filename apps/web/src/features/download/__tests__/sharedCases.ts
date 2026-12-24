import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import type { Attempt } from '@features/download/core/attempt';
import type { ServerFrame } from '@features/download/core/frames';
import { latestId, NOTHING_HELD, readChunk } from '@features/download/core/frames';
import type {
  LifecycleEvent,
  LifecycleState,
  Row,
  TimerCommand,
  TrackNames,
} from '@features/download/core/lifecycle';
import { holdMs, nextLifecycle, rowOf } from '@features/download/core/lifecycle';
import type { InFlightPhase, Phase } from '@features/download/core/phase';
import type { RetryRefusal } from '@features/download/core/retry';
import { shownPhase } from '@features/download/core/shownDownloads';
import { fieldsOf, listOf, numberOf, textOf, textOrNull } from '@shared/apiClient';

const CASES_DIRECTORY = `${resolve(process.cwd(), '../../spec/cases/download')}/`;

export type Fields = Readonly<Record<string, unknown>>;

export function exactly(
  value: unknown,
  at: string,
  ...shapes: readonly (readonly string[])[]
): Fields {
  const fields = fieldsOf(value, at);
  const keys = Object.keys(fields);
  const fits = shapes.some(
    (shape) => shape.length === keys.length && shape.every((key) => keys.includes(key)),
  );
  if (!fits) throw new Error(`${at}: no case has exactly the keys ${keys.join(', ')}`);
  return fields;
}

function load(file: string): Fields {
  const parsed: unknown = JSON.parse(readFileSync(`${CASES_DIRECTORY}${file}`, 'utf8'));
  return fieldsOf(parsed, file);
}

interface CaseList {
  readonly key?: string;
  readonly shapes: readonly (readonly string[])[];
}

export function namedCases(file: string, { key = 'cases', shapes }: CaseList) {
  const rows = listOf(load(file)[key], `${file}.${key}`, (row, at) => exactly(row, at, ...shapes));
  return rows.map((row) => [textOf(row.name, 'name'), row] as const);
}

export function choice<T extends string>(value: unknown, allowed: readonly T[], at: string): T {
  const found = allowed.find((candidate) => candidate === value);
  if (found === undefined)
    throw new Error(`${at}: ${String(value)} is not one of ${allowed.join(', ')}`);
  return found;
}

export const REFUSALS = [
  'already-running',
  'not-failed',
  'cooling-down',
  'rate-limited',
  'paused',
  'unavailable',
  'not-found',
  'signed-out',
  'offline',
  'timeout',
  'server',
  'unknown',
] as const satisfies readonly RetryRefusal[];

export function refusalNamed(value: unknown): (typeof REFUSALS)[number] {
  return choice(value, REFUSALS, 'refusal');
}

export const PHASES: readonly Phase[] = [
  'finding',
  'downloading',
  'finishing',
  'done',
  'failed',
  'retrying',
];
const IN_FLIGHT = ['finding', 'downloading', 'finishing'] as const;
const STATUSES = ['pending', 'ready', 'failed'] as const;
const TIMERS = ['dwell', 'hold'] as const;

type CaseStatus = (typeof STATUSES)[number];

interface CaseEntry extends TrackNames {
  readonly trackId: string;
  readonly phase: Phase;
}

export interface CaseState {
  readonly entries: Readonly<Record<string, CaseEntry>>;
  readonly statuses: Readonly<Record<string, CaseStatus>>;
}

type SameEvent = Extract<
  LifecycleEvent,
  {
    type: 'deleted' | 'dismissed' | 'failedCleared' | 'retrySent' | 'retried' | 'signedOut';
  }
>;

export type CaseEvent =
  | SameEvent
  | { readonly type: 'started'; readonly trackId: string; readonly names: TrackNames }
  | {
      readonly type: 'progressed';
      readonly trackId: string;
      readonly phase: InFlightPhase;
      readonly names: TrackNames;
    }
  | {
      readonly type: 'completed' | 'failed' | 'replaceFailed' | 'retryRefused';
      readonly trackId: string;
    }
  | {
      readonly type: 'timer';
      readonly trackId: string;
      readonly timer: (typeof TIMERS)[number];
    };

interface CaseStep {
  readonly state: CaseState;
  readonly commands: readonly unknown[];
}

export const EMPTY_CASE: CaseState = { entries: {}, statuses: {} };

function rowOfCase(entry: CaseEntry, status: CaseStatus | undefined): Row {
  const { title, artist, phase } = entry;
  const names = { title, artist, attempt: null };
  const error =
    status === 'ready'
      ? ({ kind: 'replace' } as const)
      : ({ kind: 'download', reason: 'unknown' } as const);
  switch (phase) {
    case 'finishing':
      if (status === 'ready') return { ...names, phase: 'completed' };
      return { ...names, phase, hasAudio: false };
    case 'finding':
    case 'downloading':
      return { ...names, phase, hasAudio: status === 'ready' };
    case 'done':
      return { ...names, phase };
    case 'failed':
      return { ...names, phase, error, refusal: null };
    case 'retrying':
      return { ...names, phase, error };
  }
}

export function sharedState({ entries, statuses }: CaseState): LifecycleState {
  const tracks = new Map<
    string,
    Row | { phase: 'left'; ended: 'ready' | 'failed'; attempt: null }
  >();
  for (const [trackId, ended] of Object.entries(statuses))
    if (ended !== 'pending' && !(trackId in entries))
      tracks.set(trackId, { phase: 'left', ended, attempt: null });
  for (const [trackId, entry] of Object.entries(entries))
    tracks.set(trackId, rowOfCase(entry, statuses[trackId]));
  return tracks;
}

function statusOf(row: Row): CaseStatus {
  switch (row.phase) {
    case 'finding':
    case 'downloading':
    case 'finishing':
      return row.hasAudio ? 'ready' : 'pending';
    case 'completed':
    case 'done':
      return 'ready';
    case 'failed':
    case 'retrying':
      return row.error.kind === 'replace' ? 'ready' : 'failed';
  }
}

function caseStateOf(state: LifecycleState): CaseState {
  const entries: Record<string, CaseEntry> = {};
  const statuses: Record<string, CaseStatus> = {};
  for (const [trackId, track] of state) {
    if (track.phase === 'left') statuses[trackId] = track.ended;
    else {
      const { title, artist } = track;
      entries[trackId] = { trackId, phase: shownPhase(track), title, artist };
      statuses[trackId] = statusOf(track);
    }
  }
  return { entries, statuses };
}

export function sameMeaning(state: CaseState): CaseState {
  return caseStateOf(sharedState(state));
}

export function lifecycleEventOf(event: CaseEvent, attempt: Attempt = null): LifecycleEvent {
  switch (event.type) {
    case 'started':
      return { type: event.type, trackId: event.trackId, names: event.names, attempt };
    case 'progressed':
      return {
        type: event.type,
        trackId: event.trackId,
        phase: event.phase,
        names: event.names,
        attempt,
      };
    case 'failed':
      return { type: event.type, trackId: event.trackId, reason: 'unknown', attempt };
    case 'completed':
    case 'replaceFailed':
      return { type: event.type, trackId: event.trackId, attempt };
    case 'retryRefused':
      return { type: event.type, trackId: event.trackId, refusal: 'unknown' };
    case 'timer':
      return { type: 'timer', trackId: event.trackId };
    case 'deleted':
    case 'dismissed':
    case 'failedCleared':
    case 'retrySent':
    case 'retried':
    case 'signedOut':
      return event;
  }
}

const COMMAND_SHAPES = [['kind'], ['kind', 'trackId'], ['kind', 'trackId', 'timer', 'ms']];

function caseCommandOf(command: TimerCommand, state: LifecycleState): unknown {
  if (command.kind !== 'start') return command;
  const { trackId } = command;
  const phase = rowOf(state, trackId)?.phase;
  if (phase !== 'completed' && phase !== 'done')
    throw new Error(`a timer was started for a row that is ${phase ?? 'gone'}`);
  const timer = phase === 'completed' ? 'dwell' : 'hold';
  return { kind: 'start', trackId, timer, ms: holdMs(phase) };
}

export function commandsWhereAStartStops(value: unknown, at: string): readonly Fields[] {
  const commands = listOf(value, at, (command, place) =>
    exactly(command, place, ...COMMAND_SHAPES),
  );
  return commands.filter(({ kind, trackId }, index) => {
    const next = commands[index + 1];
    return kind !== 'stop' || next?.kind !== 'start' || next.trackId !== trackId;
  });
}

export function stepCase(state: CaseState, event: CaseEvent): CaseStep | null {
  const step = nextLifecycle(sharedState(state), lifecycleEventOf(event));
  if (step === null) return null;
  return {
    state: caseStateOf(step.state),
    commands: step.commands.map((command) => caseCommandOf(command, step.state)),
  };
}

export function caseEventOf(event: LifecycleEvent): CaseEvent {
  switch (event.type) {
    case 'started':
      return { type: event.type, trackId: event.trackId, names: event.names };
    case 'progressed':
      return { type: event.type, trackId: event.trackId, phase: event.phase, names: event.names };
    case 'completed':
    case 'failed':
    case 'replaceFailed':
    case 'retryRefused':
      return { type: event.type, trackId: event.trackId };
    case 'timer':
    case 'listed':
      throw new Error(`no frame says ${event.type}`);
    case 'deleted':
    case 'dismissed':
    case 'failedCleared':
    case 'retrySent':
    case 'retried':
    case 'signedOut':
      return event;
  }
}

function namesOf(fields: Fields, at: string): TrackNames {
  return {
    title: textOrNull(fields.title, `${at}.title`),
    artist: textOrNull(fields.artist, `${at}.artist`),
  };
}

export function entryOf(value: unknown, at: string): CaseEntry {
  const fields = exactly(value, at, ['trackId', 'phase', 'title', 'artist']);
  return {
    trackId: textOf(fields.trackId, `${at}.trackId`),
    phase: choice(fields.phase, PHASES, `${at}.phase`),
    ...namesOf(fields, at),
  };
}

export function barEntryOf(value: unknown, at: string): CaseEntry {
  const fields = fieldsOf(value, at);
  return entryOf({ ...fields, artist: null }, at);
}

export function stateOf(value: unknown, at: string): CaseState {
  const fields = exactly(value, at, ['entries', 'statuses']);
  const entries = fieldsOf(fields.entries, `${at}.entries`);
  const statuses = fieldsOf(fields.statuses, `${at}.statuses`);
  return {
    entries: Object.fromEntries(
      Object.entries(entries).map(([id, entry]) => {
        const read = entryOf(entry, `${at}.entries.${id}`);
        if (read.trackId !== id) throw new Error(`${at}: the entry ${id} is of ${read.trackId}`);
        return [id, read];
      }),
    ),
    statuses: Object.fromEntries(
      Object.entries(statuses).map(([id, status]) => [
        id,
        choice(status, STATUSES, `${at}.statuses.${id}`),
      ]),
    ),
  };
}

const EVENT_SHAPES = [
  ['type'],
  ['type', 'trackId'],
  ['type', 'trackId', 'timer'],
  ['type', 'trackId', 'names'],
  ['type', 'trackId', 'phase', 'names'],
];

function eventNamesOf(value: unknown, at: string): TrackNames {
  return namesOf(exactly(value, at, ['title', 'artist']), at);
}

export function eventOf(value: unknown, at: string): CaseEvent {
  const fields = exactly(value, at, ...EVENT_SHAPES);
  const type = textOf(fields.type, `${at}.type`);
  if (type === 'signedOut' || type === 'failedCleared') return { type };
  const trackId = textOf(fields.trackId, `${at}.trackId`);
  switch (type) {
    case 'started':
      return { type, trackId, names: eventNamesOf(fields.names, `${at}.names`) };
    case 'progressed':
      return {
        type,
        trackId,
        phase: choice(fields.phase, IN_FLIGHT, `${at}.phase`),
        names: eventNamesOf(fields.names, `${at}.names`),
      };
    case 'timer':
      return { type, trackId, timer: choice(fields.timer, TIMERS, `${at}.timer`) };
    case 'completed':
    case 'failed':
    case 'replaceFailed':
    case 'deleted':
    case 'dismissed':
    case 'retrySent':
    case 'retried':
    case 'retryRefused':
      return { type, trackId };
    default:
      throw new Error(`${at}: unknown event type ${type}`);
  }
}

export function parseChunk(buffer: string, chunk: string, lastEventId: string) {
  const { blocks, held } = readChunk(readChunk(NOTHING_HELD, buffer).held, chunk);
  return {
    blocks,
    remainder: held.text + held.lineBreak,
    lastEventId: latestId(blocks, lastEventId),
  };
}

export function frameOf(value: unknown, at: string): ServerFrame {
  const fields = exactly(value, at, ['id', 'event', 'data']);
  return {
    id: textOf(fields.id, `${at}.id`),
    event: textOf(fields.event, `${at}.event`),
    data: fieldsOf(fields.data, `${at}.data`),
  };
}

export function generatedEvents(spec: unknown, at: string): CaseEvent[] {
  const fields = exactly(spec, at, ['type', 'prefix', 'count']);
  const prefix = textOf(fields.prefix, `${at}.prefix`);
  const count = numberOf(fields.count, `${at}.count`);
  return Array.from({ length: count }, (_unused, index) =>
    eventOf({ type: fields.type, trackId: `${prefix}${String(index)}` }, at),
  );
}
