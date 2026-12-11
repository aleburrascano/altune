import type { QueueTrack } from '@features/playback/core/track';
import type { PlayerPhase } from '@features/playback/ports/player';

export type ListenSignalType = 'play' | 'skip' | 'completed';

export interface ListenSignal {
  readonly type: ListenSignalType;
  readonly track: QueueTrack;
  readonly dwellMs: number | null;
}

export interface ListenSnapshot {
  readonly track: QueueTrack | null;
  readonly phase: PlayerPhase;
  readonly positionMs: number;
  readonly durationMs: number;
}

export interface ListenState {
  readonly track: QueueTrack | null;
  readonly staleMs: number;
  readonly playSent: boolean;
  readonly endedSent: boolean;
  readonly lastPositionMs: number;
  readonly lastDurationMs: number;
}

export interface ListenStep {
  readonly state: ListenState;
  readonly signals: readonly ListenSignal[];
}

const LISTEN_THRESHOLD_MS = 30_000;
const LISTEN_THRESHOLD_FRACTION = 0.5;
const COMPLETION_EPSILON_MS = 2000;
const MS_PER_SECOND = 1000;
const NO_SIGNALS: readonly ListenSignal[] = [];

export const IDLE_LISTEN: ListenState = {
  track: null,
  staleMs: 0,
  playSent: false,
  endedSent: false,
  lastPositionMs: 0,
  lastDurationMs: 0,
};

function listenThresholdMs(durationMs: number): number {
  return durationMs > 0
    ? Math.min(LISTEN_THRESHOLD_MS, durationMs * LISTEN_THRESHOLD_FRACTION)
    : LISTEN_THRESHOLD_MS;
}

function durationOf(snapshot: ListenSnapshot, track: QueueTrack): number {
  if (snapshot.durationMs > 0) return snapshot.durationMs;
  return track.durationSeconds === null ? 0 : track.durationSeconds * MS_PER_SECOND;
}

function leftBehind(state: ListenState): readonly ListenSignal[] {
  if (state.track === null || state.endedSent || state.lastPositionMs <= 0) return NO_SIGNALS;
  const finished =
    state.lastDurationMs > 0 &&
    state.lastPositionMs >= state.lastDurationMs - COMPLETION_EPSILON_MS;
  const type = finished ? 'completed' : 'skip';
  return [{ type, track: state.track, dwellMs: state.lastPositionMs }];
}

function opened(track: QueueTrack, snapshot: ListenSnapshot): ListenState {
  return { ...IDLE_LISTEN, track, staleMs: snapshot.positionMs };
}

function endedStep(state: ListenState, snapshot: ListenSnapshot, track: QueueTrack): ListenStep {
  if (state.endedSent) return { state, signals: NO_SIGNALS };
  const dwell = Math.max(state.lastPositionMs, snapshot.positionMs);
  const signal: ListenSignal = { type: 'completed', track, dwellMs: dwell > 0 ? dwell : null };
  return { state: { ...state, endedSent: true }, signals: [signal] };
}

function playingStep(state: ListenState, snapshot: ListenSnapshot, track: QueueTrack): ListenStep {
  const restarted = state.endedSent ? { ...opened(track, snapshot) } : state;
  const duration = durationOf(snapshot, track);
  const crossed =
    !restarted.playSent &&
    snapshot.positionMs !== restarted.staleMs &&
    snapshot.positionMs >= listenThresholdMs(duration);
  const next: ListenState = {
    ...restarted,
    playSent: restarted.playSent || crossed,
    lastPositionMs: snapshot.positionMs,
    lastDurationMs: duration,
  };
  const signals: readonly ListenSignal[] = crossed
    ? [{ type: 'play', track, dwellMs: null }]
    : NO_SIGNALS;
  return { state: next, signals };
}

export function nextListenStep(state: ListenState, snapshot: ListenSnapshot): ListenStep {
  const { track } = snapshot;
  if (track === null) return { state: IDLE_LISTEN, signals: NO_SIGNALS };
  if (state.track?.key !== track.key) {
    return { state: opened(track, snapshot), signals: leftBehind(state) };
  }
  if (snapshot.phase === 'ended') return endedStep(state, snapshot, track);
  return playingStep(state, snapshot, track);
}
