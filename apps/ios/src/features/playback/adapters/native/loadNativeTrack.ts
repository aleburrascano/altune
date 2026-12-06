import TrackPlayer, { type AddTrack } from 'react-native-track-player';

import { warnPlayback } from '@features/playback/core/errors';
import { clamp } from '@shared/math';
import { msToSeconds } from '@features/playback/core/time';
import type { Fence } from '@features/playback/adapters/native/nativeQueueLock';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import {
  activeNativeTrackId,
  nativeTrackBuilder,
} from '@features/playback/adapters/native/nativeTrack';
import {
  rebuildNativeTail,
  reorderUpcomingPresigned,
} from '@features/playback/adapters/native/rebuildNativeTail';
import type { LoadToken } from '@features/playback/core/loadToken';
import { NATIVE_QUEUE_WINDOW } from '@features/playback/core/presignWindow';
import { trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/playback/core/queueTypes';

export interface LoadNativeTrackOptions {
  autoplay?: boolean;
  startPositionMs?: number;
}

export async function loadNativeTrack(
  session: NativeSession,
  track: PlaybackTrack,
  options: LoadNativeTrackOptions = {},
): Promise<void> {
  const { autoplay = true, startPositionMs = 0 } = options;
  const { loadTokens, ensureSetup, queueLock } = session;

  const token = loadTokens.claim();
  await ensureSetup();
  if (token.isStale()) return;
  await resetNative(session);
  if (token.isStale()) return;
  const { build, isPinned } = await nativeTrackBuilder(session, [track]);
  if (token.isStale()) return;
  session.playStart.noteLocal(isPinned(track));

  await queueLock.run(async () => {
    if (token.isStale()) return;
    await TrackPlayer.add(build(track));
    if (token.isStale()) return;
    if (startPositionMs > 0) {
      await TrackPlayer.seekTo(msToSeconds(startPositionMs));
      if (token.isStale()) return;
    }
    if (autoplay) {
      await TrackPlayer.play();
    }
  });
}

function resetNative(session: NativeSession): Promise<void> {
  const { queueLock } = session;
  return queueLock.run(() => clearNativeQueue(session));
}

export async function clearNativeQueue(session: NativeSession): Promise<void> {
  const { swaps } = session;
  await TrackPlayer.reset();
  swaps.clear();
}

function tracksNativeHolds(
  tracks: readonly PlaybackTrack[],
  activeIndex: number,
): readonly PlaybackTrack[] {
  return tracks.slice(0, activeIndex + 1 + NATIVE_QUEUE_WINDOW);
}

async function rollbackUnlessStale(
  session: NativeSession,
  token: LoadToken,
  fence: Fence,
): Promise<void> {
  if (token.isStale()) return;
  fence();
  await clearNativeQueue(session).catch((err: unknown) => {
    warnPlayback('rollback could not clear the native queue', {}, err);
  });
}

async function addAllOrRollback(
  session: NativeSession,
  tracks: readonly AddTrack[],
  token: LoadToken,
  fence: Fence,
): Promise<void> {
  try {
    await TrackPlayer.add([...tracks]);
  } catch (err) {
    await rollbackUnlessStale(session, token, fence);
    throw err;
  }
}

interface StartPlan {
  idx: number;
  startPositionMs: number;
  autoplay: boolean;
  token: LoadToken;
}

async function skipTo(idx: number, token: LoadToken, fence: Fence): Promise<boolean> {
  if (idx <= 0) return true;
  fence();
  await TrackPlayer.skip(idx);
  return !token.isStale();
}

async function seekToStart(ms: number, token: LoadToken, fence: Fence): Promise<boolean> {
  if (ms <= 0) return true;
  fence();
  await TrackPlayer.seekTo(msToSeconds(ms));
  return !token.isStale();
}

async function startAt(plan: StartPlan, fence: Fence): Promise<void> {
  if (!(await skipTo(plan.idx, plan.token, fence))) return;
  if (!(await seekToStart(plan.startPositionMs, plan.token, fence))) return;
  if (!plan.autoplay) return;
  fence();
  await TrackPlayer.play();
}

async function addAndStart(
  session: NativeSession,
  native: readonly AddTrack[],
  plan: StartPlan,
  fence: Fence,
): Promise<void> {
  await addAllOrRollback(session, native, plan.token, fence);
  if (plan.token.isStale()) return;
  await startAt(plan, fence);
}

export async function loadNativeQueue(
  session: NativeSession,
  tracks: readonly PlaybackTrack[],
  startIndex: number,
  options: LoadNativeTrackOptions = {},
): Promise<void> {
  const { autoplay = true, startPositionMs = 0 } = options;
  const { loadTokens, ensureSetup, presignWindow, queueLock, syncGuard } = session;

  const token = loadTokens.claim();
  await ensureSetup();
  if (token.isStale()) return;
  await resetNative(session);
  if (tracks.length === 0) return;

  const idx = clamp(startIndex, 0, tracks.length - 1);
  const { build, isPinned, presigned } = await nativeTrackBuilder(
    session,
    tracks.slice(idx),
    tracks,
  );
  if (token.isStale()) return;
  const started = tracks[idx];
  if (started) session.playStart.noteLocal(isPinned(started));

  presignWindow.markPresignedFrom(idx, presigned ? tracks.length - idx : 0);
  const plan: StartPlan = { idx, startPositionMs, autoplay, token };
  await queueLock.run(async (fence) => {
    if (token.isStale()) return;
    const generation = syncGuard.beginNativeLoad(idx);
    try {
      await addAndStart(session, tracksNativeHolds(tracks, idx).map(build), plan, fence);
    } finally {
      syncGuard.endNativeLoad(generation);
    }
  });
}

export function refreshUpcomingPresign(
  session: NativeSession,
  queue: QueueStoreAccess,
  currentIndex: number,
): Promise<void> {
  const { presignWindow } = session;
  return presignWindow.extend(queue, currentIndex, (upcoming) =>
    reorderUpcomingPresigned(session, queue, upcoming),
  );
}

function isInsideNativeWindow(queuePosition: number): boolean {
  return queuePosition <= NATIVE_QUEUE_WINDOW;
}

export async function appendNativeTrack(
  session: NativeSession,
  queue: QueueStoreAccess,
  track: PlaybackTrack,
): Promise<void> {
  const { loadTokens, queueLock } = session;
  const token = loadTokens.current();
  if (!isInsideNativeWindow(queue.getState().playOrder.length - 1)) return;
  const native = await resolveNative(session, track);
  await queueLock.run(async () => {
    if (!token.isStale()) await TrackPlayer.add(native);
  });
}

export async function insertNativeTrackNext(
  session: NativeSession,
  queue: QueueStoreAccess,
  track: PlaybackTrack,
  position: number,
): Promise<void> {
  const { loadTokens, queueLock } = session;
  const token = loadTokens.current();
  const native = await resolveNative(session, track);
  await queueLock.run(async (fence) => {
    if (token.isStale()) return;
    const held = await TrackPlayer.getQueue();
    const rebuiltFromStore =
      held.length >= queue.getState().playOrder.length && held[position]?.id === trackKey(track);
    if (rebuiltFromStore) return;
    fence();
    await TrackPlayer.add(native, position);
  });
}

async function reconcileUpcomingFromStore(
  session: NativeSession,
  queue: QueueStoreAccess,
): Promise<void> {
  const { reconcile, loadTokens } = session;
  if (reconcile.inFlight) return;
  const state = queue.getState();
  const ordered = orderedQueueTracks(state);
  if (ordered.length === 0) return;
  reconcile.inFlight = true;
  try {
    if ((await activeNativeTrackId()) === undefined) return;
    await rebuildNativeTail(
      session,
      queue,
      ordered.slice(state.currentIndex + 1),
      loadTokens.current(),
    );
  } finally {
    reconcile.inFlight = false;
  }
}

export function reconcileAfterQueueTimeouts(
  session: NativeSession,
  queue: QueueStoreAccess,
): () => void {
  const { queueLock } = session;
  return queueLock.onTimeout(() => {
    reconcileUpcomingFromStore(session, queue).catch((err: unknown) => {
      warnPlayback('reconcile after queue timeout failed', {}, err);
    });
  });
}

async function resolveNative(session: NativeSession, track: PlaybackTrack): Promise<AddTrack> {
  const { ensureSetup } = session;
  await ensureSetup();
  const { build } = await nativeTrackBuilder(session, [track]);
  return build(track);
}
