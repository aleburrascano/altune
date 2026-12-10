import TrackPlayer from 'react-native-track-player';

import { trackKey } from '@shared/catalog';
import type { Telemetry } from '@shared/telemetry';
import type { PlayerQueueStore, QueueStoreAccess } from '@features/playback/core/queueTypes';

import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { activeNativeTrackId } from '@features/playback/adapters/native/nativeTrack';
import type { IsSkippable } from '@features/playback/ports/ports';
import { recordQueueSaveFailure } from '@features/playback/core/playbackHealth';
import { savedQueueLists } from '@features/playback/core/queue/saveWindow';
import { QueueRejectedError, warnPlayback } from '@features/playback/core/errors';
import { progressSecondsToRoundedMs } from '@features/playback/core/time';

async function currentPositionMsOrZero(): Promise<number> {
  try {
    const progress = await TrackPlayer.getProgress();
    return progressSecondsToRoundedMs(progress.position);
  } catch (error) {
    warnPlayback('could not read the playback position', {}, error);
    return 0;
  }
}

interface ConsistentSnapshot {
  state: PlayerQueueStore;
  positionMs: number;
}

function readConsistentSnapshot(
  session: NativeSession,
  queue: QueueStoreAccess,
): Promise<ConsistentSnapshot | null> {
  const { queueLock } = session;
  return queueLock
    .run(async () => {
      const [activeKey, positionMs] = await Promise.all([
        activeNativeTrackId(),
        currentPositionMsOrZero(),
      ]);
      const state = queue.getState();
      const current = state.currentTrack();
      if (!current || activeKey !== trackKey(current)) return null;
      return { state, positionMs };
    })
    .catch((err: unknown) => {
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
  if (a === null) return false;
  for (const [i, value] of a.entries()) {
    if (!Object.is(value, b[i])) return false;
  }
  return true;
}

async function sendSave(
  session: NativeSession,
  s: PlayerQueueStore,
  positionMs: number,
): Promise<void> {
  const { port } = session;
  await port.saveQueueState({
    ...savedQueueLists(s),
    positionMs,
    shuffled: s.shuffled,
    repeatMode: s.repeatMode,
    source: s.source,
  });
}

async function readSaveSnapshot(
  session: NativeSession,
  queue: QueueStoreAccess,
  isSkippable: IsSkippable,
): Promise<ConsistentSnapshot | null> {
  if (isSkippable(queue.getState())) return null;
  const epoch = session.lifecycle.currentSessionEpoch();
  const snapshot = await readConsistentSnapshot(session, queue);
  if (!snapshot || isSkippable(snapshot.state) || !session.lifecycle.isSameSession(epoch)) {
    return null;
  }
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
  { reportClientError }: Pick<Telemetry, 'reportClientError'>,
  err: unknown,
  state: PlayerQueueStore,
  reported: FingerprintRef,
): void {
  if (!(err instanceof QueueRejectedError)) return;
  if (!isNewSighting(reported, fingerprintOf(state, 0))) return;
  reportClientError(new Error(`queue save rejected: ${err.code}`), 'playback');
}

function handleSaveFailure(
  session: NativeSession,
  err: unknown,
  state: PlayerQueueStore,
  reported: FingerprintRef,
): false {
  const { stores } = session;
  warnPlayback('failed to save queue state', {}, err);
  recordQueueSaveFailure(stores.health);
  reportRejectedQueueOnce(session.telemetry, err, state, reported);
  return false;
}

function sendSaveReportingFailure(
  session: NativeSession,
  s: ConsistentSnapshot,
  seen: FingerprintRef,
): Promise<boolean> {
  return sendSave(session, s.state, s.positionMs).then(
    () => true,
    (err: unknown) => handleSaveFailure(session, err, s.state, seen),
  );
}

async function saveOnce(
  session: NativeSession,
  queue: QueueStoreAccess,
  isSkippable: IsSkippable,
  lastSaved: FingerprintRef,
  lastReported: FingerprintRef,
): Promise<void> {
  const snapshot = await readSaveSnapshot(session, queue, isSkippable);
  if (!snapshot) return;
  const fingerprint = fingerprintOf(snapshot.state, snapshot.positionMs);
  if (sameFingerprint(lastSaved.current, fingerprint)) return;
  if (await sendSaveReportingFailure(session, snapshot, lastReported)) {
    lastSaved.current = fingerprint;
  }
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
  session: NativeSession,
  queue: QueueStoreAccess,
  isSkippable: IsSkippable,
): () => Promise<void> {
  const lastSaved: FingerprintRef = { current: null };
  const lastReported: FingerprintRef = { current: null };
  return createSingleFlight(() => saveOnce(session, queue, isSkippable, lastSaved, lastReported));
}
