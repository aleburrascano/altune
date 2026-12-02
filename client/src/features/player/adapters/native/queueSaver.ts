import { playbackPort } from '@features/player/core/playerRuntime';
import TrackPlayer from 'react-native-track-player';

import { trackKey } from '@shared/catalog';
import type { PlayerQueueStore, QueueStoreAccess } from '@features/player/core/queueTypes';
import { reportClientError } from '@shared/telemetry';
import { currentSessionEpoch, isSameSession } from '@shared/session';

import { withNativeQueue } from '@features/player/adapters/native/nativeQueueLock';
import { activeNativeTrackId } from '@features/player/adapters/native/nativeTrack';
import type { IsSkippable } from '@features/player/ports/ports';
import { recordQueueSaveFailure } from '@features/player/core/playbackHealth';
import { savedQueueLists } from '@features/player/core/queueSaveWindow';
import { QueueRejectedError, warnPlayback } from '@features/player/core/errors';
import { progressSecondsToRoundedMs } from '@features/player/core/time';

async function currentPositionMsOrZero(): Promise<number> {
  try {
    const progress = await TrackPlayer.getProgress();
    return progressSecondsToRoundedMs(progress.position);
  } catch {
    return 0;
  }
}

interface ConsistentSnapshot {
  state: PlayerQueueStore;
  positionMs: number;
}

function readConsistentSnapshot(queue: QueueStoreAccess): Promise<ConsistentSnapshot | null> {
  return withNativeQueue(async () => {
    const [activeKey, positionMs] = await Promise.all([
      activeNativeTrackId(),
      currentPositionMsOrZero(),
    ]);
    const state = queue.getState();
    const current = state.currentTrack();
    if (!current || activeKey !== trackKey(current)) return null;
    return { state, positionMs };
  }).catch((err: unknown) => {
    warnPlayback('failed to read queue snapshot', {}, err);
    return null;
  });
}

type SaveFingerprint = readonly [
  PlayerQueueStore['tracks'],
  PlayerQueueStore['playOrder'],
  PlayerQueueStore['source'],
  PlayerQueueStore['currentIndex'],
  PlayerQueueStore['shuffled'],
  PlayerQueueStore['repeatMode'],
  number,
];

function fingerprintOf(s: PlayerQueueStore, positionMs: number): SaveFingerprint {
  return [s.tracks, s.playOrder, s.source, s.currentIndex, s.shuffled, s.repeatMode, positionMs];
}

function sameFingerprint(a: SaveFingerprint | null, b: SaveFingerprint): boolean {
  return a !== null && a.length === b.length && a.every((value, i) => Object.is(value, b[i]));
}

async function sendSave(s: PlayerQueueStore, positionMs: number): Promise<void> {
  await playbackPort().saveQueueState({
    ...savedQueueLists(s),
    positionMs,
    shuffled: s.shuffled,
    repeatMode: s.repeatMode,
    source: s.source,
  });
}

async function readSaveSnapshot(
  queue: QueueStoreAccess,
  isSkippable: IsSkippable,
): Promise<ConsistentSnapshot | null> {
  if (isSkippable(queue.getState())) return null;
  const epoch = currentSessionEpoch();
  const snapshot = await readConsistentSnapshot(queue);
  if (!snapshot || isSkippable(snapshot.state) || !isSameSession(epoch)) return null;
  return snapshot;
}

interface FingerprintRef {
  current: SaveFingerprint | null;
}

function isNewSighting(seen: FingerprintRef, queue: SaveFingerprint): boolean {
  if (sameFingerprint(seen.current, queue)) return false;
  seen.current = queue;
  return true;
}

function reportRejectedQueueOnce(
  err: unknown,
  state: PlayerQueueStore,
  reported: FingerprintRef,
): void {
  if (!(err instanceof QueueRejectedError)) return;
  if (!isNewSighting(reported, fingerprintOf(state, 0))) return;
  reportClientError(new Error(`queue save rejected: ${err.code}`), 'playback');
}

function handleSaveFailure(err: unknown, state: PlayerQueueStore, reported: FingerprintRef): false {
  warnPlayback('failed to save queue state', {}, err);
  recordQueueSaveFailure();
  reportRejectedQueueOnce(err, state, reported);
  return false;
}

function sendSaveReportingFailure(s: ConsistentSnapshot, seen: FingerprintRef): Promise<boolean> {
  return sendSave(s.state, s.positionMs).then(
    () => true,
    (err: unknown) => handleSaveFailure(err, s.state, seen),
  );
}

async function saveOnce(
  queue: QueueStoreAccess,
  isSkippable: IsSkippable,
  lastSaved: { current: SaveFingerprint | null },
  lastReported: FingerprintRef,
): Promise<void> {
  const snapshot = await readSaveSnapshot(queue, isSkippable);
  if (!snapshot) return;
  const fingerprint = fingerprintOf(snapshot.state, snapshot.positionMs);
  if (sameFingerprint(lastSaved.current, fingerprint)) return;
  if (await sendSaveReportingFailure(snapshot, lastReported)) lastSaved.current = fingerprint;
}

interface SingleFlightState {
  inFlight: Promise<void> | null;
  dirty: boolean;
}

type SaveWork = () => Promise<void>;

function drainWhileDirty(flight: SingleFlightState, work: SaveWork): Promise<void> {
  flight.dirty = false;
  return work().then(
    () => (flight.dirty ? drainWhileDirty(flight, work) : releaseFlight(flight)),
    (error: unknown) => {
      releaseFlight(flight);
      throw error;
    },
  );
}

function releaseFlight(flight: SingleFlightState): void {
  flight.inFlight = null;
}

function requestSingleFlight(flight: SingleFlightState, work: () => Promise<void>): Promise<void> {
  if (flight.inFlight) {
    flight.dirty = true;
    return flight.inFlight;
  }
  const running = drainWhileDirty(flight, work);
  flight.inFlight = running;
  return running;
}

function createSingleFlight(work: () => Promise<void>): () => Promise<void> {
  const flight: SingleFlightState = { inFlight: null, dirty: false };
  return () => requestSingleFlight(flight, work);
}

export function createQueueSaver(
  queue: QueueStoreAccess,
  isSkippable: IsSkippable,
): () => Promise<void> {
  const lastSaved: FingerprintRef = { current: null };
  const lastReported: FingerprintRef = { current: null };
  return createSingleFlight(() => saveOnce(queue, isSkippable, lastSaved, lastReported));
}
