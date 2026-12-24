import type { Attempt } from '@features/download/core/attempt';
import type { ErrorReason } from '@features/download/core/errorReason';
import type { InFlightPhase } from '@features/download/core/phase';
import { isFailed, isRunning, phaseRank } from '@features/download/core/phase';
import type { RowRefusal } from '@features/download/core/retry';

export interface TrackNames {
  readonly title: string | null;
  readonly artist: string | null;
}

type RowError =
  | { readonly kind: 'download'; readonly reason: ErrorReason }
  | { readonly kind: 'replace' };

interface OfAttempt {
  readonly attempt: Attempt;
}

interface RowAbout extends TrackNames, OfAttempt {}

interface RunningRow extends RowAbout {
  readonly phase: InFlightPhase;
  readonly hasAudio: boolean;
}

interface FinishedRow extends RowAbout {
  readonly phase: 'completed' | 'done';
}

interface FailedRow extends RowAbout {
  readonly phase: 'failed';
  readonly error: RowError;
  readonly refusal: RowRefusal | null;
}

interface RetryingRow extends RowAbout {
  readonly phase: 'retrying';
  readonly error: RowError;
}

export type Row = RunningRow | FinishedRow | FailedRow | RetryingRow;

interface PastTrack extends OfAttempt {
  readonly phase: 'left';
  readonly ended: 'ready' | 'failed';
}

type Track = Row | PastTrack;

export type LifecycleState = ReadonlyMap<string, Track>;

interface About<Type extends string> {
  readonly type: Type;
  readonly trackId: string;
}

interface StartedEvent extends About<'started'>, OfAttempt {
  readonly names: TrackNames;
}

interface ProgressedEvent extends About<'progressed'>, OfAttempt {
  readonly phase: InFlightPhase;
  readonly names: TrackNames;
}

interface FailedEvent extends About<'failed'>, OfAttempt {
  readonly reason: ErrorReason;
}

interface CompletedEvent extends About<'completed'>, OfAttempt {}

interface ReplaceFailedEvent extends About<'replaceFailed'>, OfAttempt {}

interface RefusedEvent extends About<'retryRefused'> {
  readonly refusal: RowRefusal;
}

export interface ListedTrack {
  readonly trackId: string;
  readonly phase: InFlightPhase;
  readonly names: TrackNames;
}

interface ListedEvent {
  readonly type: 'listed';
  readonly tracks: readonly ListedTrack[];
  readonly shownWhenAsked: LifecycleState;
}

export type LifecycleEvent =
  | ListedEvent
  | StartedEvent
  | ProgressedEvent
  | FailedEvent
  | RefusedEvent
  | CompletedEvent
  | ReplaceFailedEvent
  | About<'deleted'>
  | About<'retrySent'>
  | About<'retried'>
  | About<'dismissed'>
  | About<'timer'>
  | { readonly type: 'failedCleared' }
  | { readonly type: 'signedOut' };

export type TimerCommand =
  | { readonly kind: 'start'; readonly trackId: string }
  | { readonly kind: 'stop'; readonly trackId: string }
  | { readonly kind: 'stopAll' };

interface LifecycleStep {
  readonly state: LifecycleState;
  readonly commands: readonly TimerCommand[];
}

export const EMPTY_LIFECYCLE: ReadonlyMap<string, Track> = new Map();

const FINISHING_DWELL_MS = 500;
const DONE_HOLD_MS = 1_200;
const FINISHED_LIMIT = 256;
const FAILED_LIMIT = 256;
const NO_NAME: TrackNames = { title: null, artist: null };

export function holdMs(phase: 'completed' | 'done'): number {
  switch (phase) {
    case 'completed':
      return FINISHING_DWELL_MS;
    case 'done':
      return DONE_HOLD_MS;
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
  return isRunning(row.phase);
}

export function isUnended(row: Row): boolean {
  return isRunningRow(row) || row.phase === 'retrying';
}

function rankOf(row: Row): number {
  return phaseRank(row.phase === 'completed' ? 'finishing' : row.phase);
}

function isBehind(row: Row | undefined, next: InFlightPhase): boolean {
  if (row === undefined || row.phase === 'retrying') return false;
  return phaseRank(next) < rankOf(row);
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

function about(track: Track | undefined, names: TrackNames, attempt: Attempt): RowAbout {
  const row = track?.phase === 'left' ? undefined : track;
  return {
    attempt: attempt ?? track?.attempt ?? null,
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
  if (isStale && !isFailed(row?.phase)) return null;
  const next: Row = {
    ...about(state.get(trackId), event.names, event.attempt),
    phase: 'finding',
    hasAudio: false,
  };
  return step(withRow(state, trackId, next), { kind: 'stop', trackId });
}

function progressed(state: LifecycleState, event: ProgressedEvent): LifecycleStep | null {
  const { trackId, phase } = event;
  const row = rowOf(state, trackId);
  if (isBehind(row, phase)) return null;
  const known = about(state.get(trackId), event.names, event.attempt);
  const next: Row =
    row?.phase === 'completed'
      ? { ...row, ...known }
      : { ...known, phase, hasAudio: hasAudio(state.get(trackId)) };
  return step(withRow(state, trackId, next));
}

function listedRow(
  state: LifecycleState,
  { trackId, phase, names }: ListedTrack,
  shownWhenAsked: LifecycleState,
): Row | null {
  const row = rowOf(state, trackId);
  if (row === undefined)
    return state.has(trackId) ? null : { ...about(row, names, null), phase, hasAudio: false };
  const known = {
    attempt: row.attempt,
    title: row.title ?? names.title,
    artist: row.artist ?? names.artist,
  };
  if (row.phase === 'failed')
    return shownWhenAsked.get(trackId) === row
      ? { ...known, phase, hasAudio: hasAudio(row) }
      : null;
  if (!isRunningRow(row)) return null;
  const next: Row = {
    ...known,
    phase: isBehind(row, phase) ? row.phase : phase,
    hasAudio: row.hasAudio,
  };
  const isSame = next.phase === row.phase && next.title === row.title && next.artist === row.artist;
  return isSame ? null : next;
}

function listed(
  state: LifecycleState,
  { tracks, shownWhenAsked }: ListedEvent,
): LifecycleStep | null {
  const next = tracks.reduce((before, track) => {
    const row = listedRow(before, track, shownWhenAsked);
    return row === null ? before : withRow(before, track.trackId, row);
  }, state);
  return next === state ? null : step(next);
}

function oldestOver(
  limit: number,
  others: readonly string[],
  keptCount: number,
): readonly string[] {
  return others.slice(0, Math.max(others.length + keptCount - limit, 0));
}

function oldestFinished(state: LifecycleState, kept: readonly string[]): readonly string[] {
  const finished = [...state].filter(
    ([trackId, track]) => !kept.includes(trackId) && isFinished(track),
  );
  const past = finished.filter(([, track]) => track.phase === 'left');
  const listed = finished.filter(([, track]) => track.phase !== 'left');
  return [...past, ...listed].map(([trackId]) => trackId);
}

function forgettingOldest(next: LifecycleStep, kept: readonly string[]): LifecycleStep {
  const others = oldestFinished(next.state, kept);
  const forgotten = oldestOver(FINISHED_LIMIT, others, kept.length);
  if (forgotten.length === 0) return next;
  const stops = forgotten.map((trackId): TimerCommand => ({ kind: 'stop', trackId }));
  return { state: without(next.state, forgotten), commands: [...next.commands, ...stops] };
}

function completed(
  state: LifecycleState,
  { trackId, attempt }: CompletedEvent,
): LifecycleStep | null {
  const track = state.get(trackId);
  const isRepeated = track?.phase === 'left' ? track.ended === 'ready' : track?.phase === 'done';
  if (isRepeated) return null;
  const row: Row = { ...about(state.get(trackId), NO_NAME, attempt), phase: 'completed' };
  const next = step(withRow(state, trackId, row), { kind: 'start', trackId });
  return forgettingOldest(next, [trackId]);
}

function failed(
  state: LifecycleState,
  { trackId, attempt }: FailedEvent | ReplaceFailedEvent,
  error: RowError,
): LifecycleStep | null {
  const track = state.get(trackId);
  const isRepeated = track?.phase === 'left' && track.ended === 'failed';
  if (isRepeated && error.kind === 'download') return null;
  const known = about(state.get(trackId), NO_NAME, attempt);
  const row: FailedRow = { ...known, phase: 'failed', error, refusal: null };
  return listedAsFailed(state, trackId, row);
}

function left(state: LifecycleState, trackIds: readonly string[]): LifecycleStep {
  const past = trackIds.map((trackId): [string, PastTrack] => [
    trackId,
    {
      phase: 'left',
      ended: hasAudio(state.get(trackId)) ? 'ready' : 'failed',
      attempt: state.get(trackId)?.attempt ?? null,
    },
  ]);
  const stops = trackIds.map((trackId): TimerCommand => ({ kind: 'stop', trackId }));
  const next = new Map([...without(state, trackIds), ...past]);
  return forgettingOldest(step(next, ...stops), trackIds);
}

function failedIds(state: LifecycleState): readonly string[] {
  return rowsOf(state)
    .filter(([, { phase }]) => phase === 'failed')
    .map(([trackId]) => trackId);
}

function listedAsFailed(state: LifecycleState, trackId: string, row: FailedRow): LifecycleStep {
  const others = failedIds(state).filter((other) => other !== trackId);
  const next = left(withRow(state, trackId, row), oldestOver(FAILED_LIMIT, others, 1));
  return step(next.state, { kind: 'stop', trackId }, ...next.commands);
}

function dismissed(state: LifecycleState, trackId: string): LifecycleStep | null {
  return isFailed(rowOf(state, trackId)?.phase) ? left(state, [trackId]) : null;
}

function failedCleared(state: LifecycleState): LifecycleStep | null {
  const trackIds = failedIds(state);
  return trackIds.length === 0 ? null : left(state, trackIds);
}

function timeUp(state: LifecycleState, trackId: string): LifecycleStep | null {
  const row = rowOf(state, trackId);
  switch (row?.phase) {
    case 'completed':
      return step(withRow(state, trackId, { ...row, phase: 'done' }), { kind: 'start', trackId });
    case 'done':
      return left(state, [trackId]);
    case undefined:
    case 'failed':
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
  const { title, artist, attempt, error } = row;
  const next = withRow(state, trackId, { title, artist, attempt, phase: 'retrying', error });
  return step(next, { kind: 'stop', trackId });
}

function retried(state: LifecycleState, trackId: string): LifecycleStep | null {
  const row = rowOf(state, trackId);
  if (row?.phase !== 'retrying') return null;
  const attempt = row.attempt === null ? null : row.attempt + 1;
  const next: Row = { ...about(row, NO_NAME, attempt), phase: 'finding', hasAudio: false };
  return step(withRow(state, trackId, next), { kind: 'stop', trackId });
}

function refused(state: LifecycleState, event: RefusedEvent): LifecycleStep | null {
  const { trackId, refusal } = event;
  const row = rowOf(state, trackId);
  if (row?.phase !== 'retrying') return null;
  return listedAsFailed(state, trackId, { ...row, phase: 'failed', refusal });
}

function isRunningTrack(track: Track): track is RunningRow {
  return track.phase !== 'left' && isRunningRow(track);
}

function isOldNews(track: Track, known: number, attempt: number): boolean {
  return attempt < known || (attempt === known && !isRunningTrack(track));
}

function takenOver(
  state: LifecycleState,
  trackId: string,
  track: Track,
  attempt: number,
): LifecycleStep {
  if (isRunningTrack(track)) return step(withRow(state, trackId, { ...track, attempt }));
  const row = about(rowOf(state, trackId), NO_NAME, attempt);
  const next: Row = { ...row, phase: 'finding', hasAudio: false };
  return step(withRow(state, trackId, next), { kind: 'stop', trackId });
}

export function nextLifecycle(state: LifecycleState, event: LifecycleEvent): LifecycleStep | null {
  if (!('attempt' in event) || event.attempt === null) return afterEvent(state, event);
  const { trackId, attempt } = event;
  const track = state.get(trackId);
  if (track === undefined || track.attempt === null) return afterEvent(state, event);
  if (isOldNews(track, track.attempt, attempt)) return null;
  if (attempt === track.attempt) return afterEvent(state, event);
  const newer = takenOver(state, trackId, track, attempt);
  const next = afterEvent(newer.state, event);
  return next === null
    ? newer
    : { state: next.state, commands: [...newer.commands, ...next.commands] };
}

function afterEvent(state: LifecycleState, event: LifecycleEvent): LifecycleStep | null {
  switch (event.type) {
    case 'listed':
      return listed(state, event);
    case 'started':
      return started(state, event);
    case 'progressed':
      return progressed(state, event);
    case 'completed':
      return completed(state, event);
    case 'failed':
      return failed(state, event, { kind: 'download', reason: event.reason });
    case 'replaceFailed':
      return failed(state, event, { kind: 'replace' });
    case 'deleted':
      return step(without(state, [event.trackId]), { kind: 'stop', trackId: event.trackId });
    case 'retrySent':
      return retrySent(state, event.trackId);
    case 'retried':
      return retried(state, event.trackId);
    case 'retryRefused':
      return refused(state, event);
    case 'dismissed':
      return dismissed(state, event.trackId);
    case 'failedCleared':
      return failedCleared(state);
    case 'timer':
      return timeUp(state, event.trackId);
    case 'signedOut':
      return step(EMPTY_LIFECYCLE, { kind: 'stopAll' });
  }
}
