import type { ErrorReason } from '@features/download/core/errorReason';
import type { InFlightPhase } from '@features/download/core/phase';
import { phaseRank } from '@features/download/core/phase';
import type { RetryRefusal } from '@features/download/core/retry';

export interface TrackNames {
  readonly title: string | null;
  readonly artist: string | null;
}

type RowError =
  | { readonly kind: 'download'; readonly reason: ErrorReason }
  | { readonly kind: 'replace' };

interface RunningRow extends TrackNames {
  readonly phase: InFlightPhase;
  readonly hasAudio: boolean;
}

interface FinishedRow extends TrackNames {
  readonly phase: 'completed' | 'done';
}

interface FailedRow extends TrackNames {
  readonly phase: 'failed';
  readonly error: RowError;
  readonly refusal: RetryRefusal | null;
}

interface RetryingRow extends TrackNames {
  readonly phase: 'retrying';
  readonly error: RowError;
}

export type Row = RunningRow | FinishedRow | FailedRow | RetryingRow;

interface PastTrack {
  readonly phase: 'left';
  readonly ended: 'ready' | 'failed';
}

type Track = Row | PastTrack;

export type LifecycleState = ReadonlyMap<string, Track>;

interface About<Type extends string> {
  readonly type: Type;
  readonly trackId: string;
}

interface StartedEvent extends About<'started'> {
  readonly names: TrackNames;
}

interface ProgressedEvent extends About<'progressed'> {
  readonly phase: InFlightPhase;
  readonly names: TrackNames;
}

interface FailedEvent extends About<'failed'> {
  readonly reason: ErrorReason;
}

interface RefusedEvent extends About<'retryRefused'> {
  readonly refusal: RetryRefusal;
}

export type LifecycleEvent =
  | StartedEvent
  | ProgressedEvent
  | FailedEvent
  | RefusedEvent
  | About<'completed'>
  | About<'replaceFailed'>
  | About<'deleted'>
  | About<'retrySent'>
  | About<'retried'>
  | About<'waitOver'>
  | { readonly type: 'signedOut' };

export type TimerCommand =
  | { readonly kind: 'start'; readonly trackId: string }
  | { readonly kind: 'stop'; readonly trackId: string }
  | { readonly kind: 'stopAll' };

export interface LifecycleStep {
  readonly state: LifecycleState;
  readonly commands: readonly TimerCommand[];
}

export const EMPTY_LIFECYCLE: ReadonlyMap<string, Track> = new Map();

const FINISHING_DWELL_MS = 500;
const DONE_HOLD_MS = 1_200;
const FAILED_HOLD_MS = 4_000;
const FINISHED_LIMIT = 256;
const NO_NAME: TrackNames = { title: null, artist: null };

export function waitMs(phase: 'completed' | 'done' | 'failed'): number {
  switch (phase) {
    case 'completed':
      return FINISHING_DWELL_MS;
    case 'done':
      return DONE_HOLD_MS;
    case 'failed':
      return FAILED_HOLD_MS;
  }
}

export function rowOf(state: LifecycleState, trackId: string): Row | undefined {
  const track = state.get(trackId);
  return track?.phase === 'left' ? undefined : track;
}

function isListed(track: [string, Track]): track is [string, Row] {
  return track[1].phase !== 'left';
}

export function rowsOf(state: LifecycleState): readonly (readonly [string, Row])[] {
  return [...state].filter(isListed);
}

function isFinished(track: Track): boolean {
  return track.phase === 'completed' || track.phase === 'done' || track.phase === 'left';
}

export function isRunningRow(row: Row): row is RunningRow {
  return row.phase === 'finding' || row.phase === 'downloading' || row.phase === 'finishing';
}

export function isUnended(row: Row): boolean {
  return isRunningRow(row) || row.phase === 'retrying';
}

function isSettled(row: Row): boolean {
  return row.phase === 'done' || row.phase === 'failed' || row.phase === 'retrying';
}

function rankOf(row: Row): number {
  return phaseRank(row.phase === 'completed' ? 'finishing' : row.phase);
}

function isBehind(row: Row | undefined, next: InFlightPhase): boolean {
  if (row === undefined || row.phase === 'retrying') return false;
  return isSettled(row) || phaseRank(next) < rankOf(row);
}

function hasAudio(track: Track | undefined): boolean {
  switch (track?.phase) {
    case undefined:
      return false;
    case 'left':
      return track.ended === 'ready';
    case 'completed':
    case 'done':
      return true;
    case 'failed':
    case 'retrying':
      return track.error.kind === 'replace';
    case 'finding':
    case 'downloading':
    case 'finishing':
      return track.hasAudio;
  }
}

function named(row: Row | undefined, names: TrackNames): TrackNames {
  return {
    title: names.title ?? row?.title ?? null,
    artist: names.artist ?? row?.artist ?? null,
  };
}

function without(state: LifecycleState, trackIds: readonly string[]): LifecycleState {
  return new Map([...state].filter(([trackId]) => !trackIds.includes(trackId)));
}

function withRow(state: LifecycleState, trackId: string, row: Row): LifecycleState {
  const kept = rowOf(state, trackId) === undefined ? without(state, [trackId]) : state;
  return new Map([...kept, [trackId, row]]);
}

function step(state: LifecycleState, ...commands: readonly TimerCommand[]): LifecycleStep {
  return { state, commands };
}

function started(state: LifecycleState, event: StartedEvent): LifecycleStep | null {
  const { trackId } = event;
  const row = rowOf(state, trackId);
  const isStale = hasAudio(state.get(trackId)) || isBehind(row, 'finding');
  if (isStale && row?.phase !== 'retrying') return null;
  const next: Row = { ...named(row, event.names), phase: 'finding', hasAudio: false };
  return step(withRow(state, trackId, next), { kind: 'stop', trackId });
}

function progressed(state: LifecycleState, event: ProgressedEvent): LifecycleStep | null {
  const { trackId, phase } = event;
  const row = rowOf(state, trackId);
  if (isBehind(row, phase)) return null;
  const name = named(row, event.names);
  const next: Row =
    row?.phase === 'completed'
      ? { ...row, ...name }
      : { ...name, phase, hasAudio: hasAudio(state.get(trackId)) };
  return step(withRow(state, trackId, next));
}

function oldestFinished(state: LifecycleState, kept: string): readonly string[] {
  const finished = [...state].filter(([trackId, track]) => trackId !== kept && isFinished(track));
  const past = finished.filter(([, track]) => track.phase === 'left');
  const listed = finished.filter(([, track]) => track.phase !== 'left');
  return [...past, ...listed].map(([trackId]) => trackId);
}

function forgettingOldest(next: LifecycleStep, kept: string): LifecycleStep {
  const others = oldestFinished(next.state, kept);
  const forgotten = others.slice(0, Math.max(others.length + 1 - FINISHED_LIMIT, 0));
  if (forgotten.length === 0) return next;
  const stops = forgotten.map((trackId): TimerCommand => ({ kind: 'stop', trackId }));
  return { state: without(next.state, forgotten), commands: [...next.commands, ...stops] };
}

function completed(state: LifecycleState, trackId: string): LifecycleStep | null {
  const track = state.get(trackId);
  const isRepeated = track?.phase === 'left' ? track.ended === 'ready' : track?.phase === 'done';
  if (isRepeated) return null;
  const row: Row = { ...named(rowOf(state, trackId), NO_NAME), phase: 'completed' };
  const next = step(withRow(state, trackId, row), { kind: 'start', trackId });
  return forgettingOldest(next, trackId);
}

function failed(state: LifecycleState, trackId: string, error: RowError): LifecycleStep | null {
  const track = state.get(trackId);
  const isRepeated = track?.phase === 'left' && track.ended === 'failed';
  if (isRepeated && error.kind === 'download') return null;
  const name = named(rowOf(state, trackId), NO_NAME);
  const row: Row = { ...name, phase: 'failed', error, refusal: null };
  return step(withRow(state, trackId, row), { kind: 'start', trackId });
}

function left(state: LifecycleState, trackId: string): LifecycleStep {
  const past: PastTrack = {
    phase: 'left',
    ended: hasAudio(state.get(trackId)) ? 'ready' : 'failed',
  };
  const next = new Map([...without(state, [trackId]), [trackId, past] as const]);
  return forgettingOldest(step(next, { kind: 'stop', trackId }), trackId);
}

function waitOver(state: LifecycleState, trackId: string): LifecycleStep | null {
  const row = rowOf(state, trackId);
  switch (row?.phase) {
    case 'completed':
      return step(withRow(state, trackId, { ...row, phase: 'done' }), { kind: 'start', trackId });
    case 'failed':
      return rowsOf(state).some(([, other]) => !isSettled(other))
        ? step(state, { kind: 'start', trackId })
        : left(state, trackId);
    case 'done':
      return left(state, trackId);
    case undefined:
    case 'finding':
    case 'downloading':
    case 'finishing':
    case 'retrying':
      return null;
  }
}

function retrySent(state: LifecycleState, trackId: string): LifecycleStep | null {
  const row = rowOf(state, trackId);
  if (row?.phase !== 'failed') return null;
  const { title, artist, error } = row;
  const next = withRow(state, trackId, { title, artist, phase: 'retrying', error });
  return step(next, { kind: 'stop', trackId });
}

function retried(state: LifecycleState, trackId: string): LifecycleStep | null {
  const row = rowOf(state, trackId);
  if (row?.phase !== 'retrying') return null;
  const next: Row = { ...named(row, NO_NAME), phase: 'finding', hasAudio: false };
  return step(withRow(state, trackId, next), { kind: 'stop', trackId });
}

function refused(state: LifecycleState, event: RefusedEvent): LifecycleStep | null {
  const { trackId, refusal } = event;
  const row = rowOf(state, trackId);
  if (row?.phase !== 'retrying') return null;
  const next = withRow(state, trackId, { ...row, phase: 'failed', refusal });
  return step(next, { kind: 'start', trackId });
}

export function nextLifecycle(state: LifecycleState, event: LifecycleEvent): LifecycleStep | null {
  switch (event.type) {
    case 'started':
      return started(state, event);
    case 'progressed':
      return progressed(state, event);
    case 'completed':
      return completed(state, event.trackId);
    case 'failed':
      return failed(state, event.trackId, { kind: 'download', reason: event.reason });
    case 'replaceFailed':
      return failed(state, event.trackId, { kind: 'replace' });
    case 'deleted':
      return step(without(state, [event.trackId]), { kind: 'stop', trackId: event.trackId });
    case 'retrySent':
      return retrySent(state, event.trackId);
    case 'retried':
      return retried(state, event.trackId);
    case 'retryRefused':
      return refused(state, event);
    case 'waitOver':
      return waitOver(state, event.trackId);
    case 'signedOut':
      return step(EMPTY_LIFECYCLE, { kind: 'stopAll' });
  }
}
