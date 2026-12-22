import type { InFlightPhase, Phase } from '@features/download/core/phase';
import { isSettled, phaseRank } from '@features/download/core/phase';

export type TrackStatus = 'pending' | 'ready' | 'failed';

export interface Meta {
  readonly title: string | null;
  readonly artist: string | null;
}

export interface DownloadEntry extends Meta {
  readonly trackId: string;
  readonly phase: Phase;
}

export interface LifecycleState {
  readonly entries: Readonly<Record<string, DownloadEntry>>;
  readonly statuses: Readonly<Record<string, TrackStatus>>;
}

export type TimerKind = 'dwell' | 'hold';

export type LifecycleEvent =
  | { readonly type: 'started'; readonly trackId: string; readonly meta: Meta }
  | {
      readonly type: 'progressed';
      readonly trackId: string;
      readonly phase: InFlightPhase;
      readonly meta: Meta;
    }
  | { readonly type: 'completed'; readonly trackId: string }
  | { readonly type: 'failed'; readonly trackId: string }
  | { readonly type: 'replaceFailed'; readonly trackId: string }
  | { readonly type: 'deleted'; readonly trackId: string }
  | { readonly type: 'retrySent'; readonly trackId: string }
  | { readonly type: 'retried'; readonly trackId: string }
  | { readonly type: 'retryRefused'; readonly trackId: string }
  | { readonly type: 'timer'; readonly trackId: string; readonly timer: TimerKind }
  | { readonly type: 'signedOut' };

export type TimerCommand =
  | {
      readonly kind: 'start';
      readonly trackId: string;
      readonly timer: TimerKind;
      readonly ms: number;
    }
  | { readonly kind: 'clear'; readonly trackId: string }
  | { readonly kind: 'clearAll' };

export interface LifecycleStep {
  readonly state: LifecycleState;
  readonly commands: readonly TimerCommand[];
}

export const EMPTY_LIFECYCLE: LifecycleState = { entries: {}, statuses: {} };

const FINISHING_DWELL_MS = 500;
const DONE_HOLD_MS = 1_200;
const FAILED_HOLD_MS = 4_000;
const STATUS_LIMIT = 256;
const NO_META: Meta = { title: null, artist: null };

function withoutKey<T>(record: Readonly<Record<string, T>>, key: string): Record<string, T> {
  return Object.fromEntries(Object.entries(record).filter(([name]) => name !== key));
}

function withStatus(
  statuses: LifecycleState['statuses'],
  trackId: string,
  status: TrackStatus,
): LifecycleState['statuses'] {
  const next = Object.entries({ ...withoutKey(statuses, trackId), [trackId]: status });
  return Object.fromEntries(next.slice(Math.max(next.length - STATUS_LIMIT, 0)));
}

function upsert(
  state: LifecycleState,
  trackId: string,
  phase: Phase,
  meta: Meta,
  status: TrackStatus | undefined,
): LifecycleState {
  const prior = state.entries[trackId];
  const entry: DownloadEntry = {
    trackId,
    phase,
    title: meta.title ?? prior?.title ?? null,
    artist: meta.artist ?? prior?.artist ?? null,
  };
  return {
    entries: { ...state.entries, [trackId]: entry },
    statuses: status === undefined ? state.statuses : withStatus(state.statuses, trackId, status),
  };
}

function isBehind(entry: DownloadEntry | undefined, next: Phase): boolean {
  if (entry === undefined || entry.phase === 'retrying') return false;
  return isSettled(entry.phase) || phaseRank(next) < phaseRank(entry.phase);
}

function hasRunning(state: LifecycleState): boolean {
  return Object.values(state.entries).some((entry) => !isSettled(entry.phase));
}

function step(state: LifecycleState, ...commands: readonly TimerCommand[]): LifecycleStep {
  return { state, commands };
}

function hold(trackId: string, ms: number): TimerCommand {
  return { kind: 'start', trackId, timer: 'hold', ms };
}

type StartedEvent = Extract<LifecycleEvent, { type: 'started' }>;
type ProgressedEvent = Extract<LifecycleEvent, { type: 'progressed' }>;

function started(state: LifecycleState, event: StartedEvent): LifecycleStep | null {
  const { trackId } = event;
  const entry = state.entries[trackId];
  const stale = state.statuses[trackId] === 'ready' || isBehind(entry, 'finding');
  if (stale && entry?.phase !== 'retrying') return null;
  const next = upsert(state, trackId, 'finding', event.meta, 'pending');
  return step(next, { kind: 'clear', trackId });
}

function progressed(state: LifecycleState, event: ProgressedEvent): LifecycleStep | null {
  if (isBehind(state.entries[event.trackId], event.phase)) return null;
  return step(upsert(state, event.trackId, event.phase, event.meta, undefined));
}

function settledTimer(
  state: LifecycleState,
  trackId: string,
  timer: TimerKind,
): LifecycleStep | null {
  const entry = state.entries[trackId];
  if (entry === undefined) return null;
  if (timer === 'dwell') {
    if (entry.phase !== 'finishing') return null;
    const done = upsert(state, trackId, 'done', NO_META, undefined);
    return step(done, hold(trackId, DONE_HOLD_MS));
  }
  if (entry.phase === 'failed' && hasRunning(state))
    return step(state, hold(trackId, FAILED_HOLD_MS));
  if (!isSettled(entry.phase) || entry.phase === 'retrying') return null;
  return step(
    { ...state, entries: withoutKey(state.entries, trackId) },
    { kind: 'clear', trackId },
  );
}

function retrySent(state: LifecycleState, trackId: string): LifecycleStep | null {
  if (state.entries[trackId]?.phase !== 'failed') return null;
  const next = upsert(state, trackId, 'retrying', NO_META, undefined);
  return step(next, { kind: 'clear', trackId });
}

function retried(state: LifecycleState, trackId: string): LifecycleStep | null {
  if (state.entries[trackId]?.phase !== 'retrying') return null;
  const next = upsert(state, trackId, 'finding', NO_META, 'pending');
  return step(next, { kind: 'clear', trackId });
}

function refused(state: LifecycleState, trackId: string): LifecycleStep | null {
  if (state.entries[trackId]?.phase !== 'retrying') return null;
  const next = upsert(state, trackId, 'failed', NO_META, undefined);
  return step(next, { kind: 'clear', trackId }, hold(trackId, FAILED_HOLD_MS));
}

function deleted(state: LifecycleState, trackId: string): LifecycleStep {
  const next = {
    entries: withoutKey(state.entries, trackId),
    statuses: withoutKey(state.statuses, trackId),
  };
  return step(next, { kind: 'clear', trackId });
}

function settled(
  state: LifecycleState,
  trackId: string,
  phase: Phase,
  status: TrackStatus,
): LifecycleStep {
  const next = upsert(state, trackId, phase, NO_META, status);
  const timer: TimerCommand =
    phase === 'failed'
      ? hold(trackId, FAILED_HOLD_MS)
      : { kind: 'start', trackId, timer: 'dwell', ms: FINISHING_DWELL_MS };
  return step(next, { kind: 'clear', trackId }, timer);
}

function settledOnce(
  state: LifecycleState,
  trackId: string,
  phase: Phase,
  status: TrackStatus,
): LifecycleStep | null {
  const shown = state.entries[trackId]?.phase;
  const isOver = shown === undefined || shown === 'done';
  if (isOver && state.statuses[trackId] === status) return null;
  return settled(state, trackId, phase, status);
}

export function nextLifecycle(state: LifecycleState, event: LifecycleEvent): LifecycleStep | null {
  switch (event.type) {
    case 'started':
      return started(state, event);
    case 'progressed':
      return progressed(state, event);
    case 'completed':
      return settledOnce(state, event.trackId, 'finishing', 'ready');
    case 'failed':
      return settledOnce(state, event.trackId, 'failed', 'failed');
    case 'replaceFailed':
      return settled(state, event.trackId, 'failed', 'ready');
    case 'deleted':
      return deleted(state, event.trackId);
    case 'retrySent':
      return retrySent(state, event.trackId);
    case 'retried':
      return retried(state, event.trackId);
    case 'retryRefused':
      return refused(state, event.trackId);
    case 'timer':
      return settledTimer(state, event.trackId, event.timer);
    case 'signedOut':
      return step(EMPTY_LIFECYCLE, { kind: 'clearAll' });
  }
}
