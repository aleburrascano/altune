import TrackPlayer, { type AddTrack } from 'react-native-track-player';

import { warnPlayback } from '@features/player/core/errors';
import { clamp } from '@shared/math';
import { msToSeconds } from '@features/player/core/time';
import { ensurePlayerSetup } from '@features/player/adapters/native/ensurePlayerSetup';
import {
  onNativeQueueTimeout,
  withNativeQueue,
  type Fence,
} from '@features/player/adapters/native/nativeQueueLock';
import {
  activeNativeTrackId,
  nativeTrackBuilder,
} from '@features/player/adapters/native/nativeTrack';
import {
  rebuildNativeTail,
  reorderUpcomingPresigned,
} from '@features/player/adapters/native/rebuildNativeTail';
import { forgetAllSwaps } from '@features/player/adapters/native/nativeTrackSwap';
import {
  claimLoad,
  currentLoadToken,
  isStale,
  type LoadToken,
} from '@features/player/core/loadToken';
import { beginNativeLoad, endNativeLoad } from '@features/player/adapters/native/nativeSyncGuard';
import {
  NATIVE_QUEUE_WINDOW,
  markPresignedFrom,
  extendPresignWindow,
} from '@features/player/core/presignWindow';
import { trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/player/core/queueTypes';

export interface LoadNativeTrackOptions {
  autoplay?: boolean;
  startPositionMs?: number;
}

export async function loadNativeTrack(
  track: PlaybackTrack,
  options: LoadNativeTrackOptions = {},
): Promise<void> {
  const { autoplay = true, startPositionMs = 0 } = options;

  const token = claimLoad();
  await ensurePlayerSetup();
  if (isStale(token)) return;
  await resetNative();
  if (isStale(token)) return;
  const { build } = await nativeTrackBuilder([track]);
  if (isStale(token)) return;

  await withNativeQueue(async () => {
    if (isStale(token)) return;
    await TrackPlayer.add(build(track));
    if (isStale(token)) return;
    if (startPositionMs > 0) {
      await TrackPlayer.seekTo(msToSeconds(startPositionMs));
      if (isStale(token)) return;
    }
    if (autoplay) {
      await TrackPlayer.play();
    }
  });
}

function resetNative(): Promise<void> {
  return withNativeQueue(clearNativeQueue);
}

export async function clearNativeQueue(): Promise<void> {
  await TrackPlayer.reset();
  forgetAllSwaps();
}

function tracksNativeHolds(
  tracks: readonly PlaybackTrack[],
  activeIndex: number,
): readonly PlaybackTrack[] {
  return tracks.slice(0, activeIndex + 1 + NATIVE_QUEUE_WINDOW);
}

async function rollbackUnlessStale(token: LoadToken, fence: Fence): Promise<void> {
  if (isStale(token)) return;
  fence();
  await clearNativeQueue().catch((err: unknown) => {
    warnPlayback('rollback could not clear the native queue', {}, err);
  });
}

async function addAllOrRollback(tracks: AddTrack[], token: LoadToken, fence: Fence): Promise<void> {
  try {
    await TrackPlayer.add(tracks);
  } catch (err) {
    await rollbackUnlessStale(token, fence);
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
  return !isStale(token);
}

async function seekToStart(ms: number, token: LoadToken, fence: Fence): Promise<boolean> {
  if (ms <= 0) return true;
  fence();
  await TrackPlayer.seekTo(msToSeconds(ms));
  return !isStale(token);
}

async function startAt(plan: StartPlan, fence: Fence): Promise<void> {
  if (!(await skipTo(plan.idx, plan.token, fence))) return;
  if (!(await seekToStart(plan.startPositionMs, plan.token, fence))) return;
  if (!plan.autoplay) return;
  fence();
  await TrackPlayer.play();
}

async function addAndStart(native: AddTrack[], plan: StartPlan, fence: Fence): Promise<void> {
  await addAllOrRollback(native, plan.token, fence);
  if (isStale(plan.token)) return;
  await startAt(plan, fence);
}

export async function loadNativeQueue(
  tracks: readonly PlaybackTrack[],
  startIndex: number,
  options: LoadNativeTrackOptions = {},
): Promise<void> {
  const { autoplay = true, startPositionMs = 0 } = options;

  const token = claimLoad();
  await ensurePlayerSetup();
  if (isStale(token)) return;
  await resetNative();
  if (tracks.length === 0) return;

  const idx = clamp(startIndex, 0, tracks.length - 1);
  const { build, presigned } = await nativeTrackBuilder(tracks.slice(idx), tracks);
  if (isStale(token)) return;

  markPresignedFrom(idx, presigned ? tracks.length - idx : 0);
  const plan: StartPlan = { idx, startPositionMs, autoplay, token };
  await withNativeQueue(async (fence) => {
    if (isStale(token)) return;
    const generation = beginNativeLoad(idx);
    try {
      await addAndStart(tracksNativeHolds(tracks, idx).map(build), plan, fence);
    } finally {
      endNativeLoad(generation);
    }
  });
}

export function refreshUpcomingPresign(
  queue: QueueStoreAccess,
  currentIndex: number,
): Promise<void> {
  return extendPresignWindow(queue, currentIndex, (upcoming) =>
    reorderUpcomingPresigned(queue, upcoming),
  );
}

function isInsideNativeWindow(queuePosition: number): boolean {
  return queuePosition <= NATIVE_QUEUE_WINDOW;
}

export async function appendNativeTrack(
  queue: QueueStoreAccess,
  track: PlaybackTrack,
): Promise<void> {
  const token = currentLoadToken();
  if (!isInsideNativeWindow(queue.getState().playOrder.length - 1)) return;
  const native = await resolveNative(track);
  await withNativeQueue(async () => {
    if (!isStale(token)) await TrackPlayer.add(native);
  });
}

export async function insertNativeTrackNext(
  queue: QueueStoreAccess,
  track: PlaybackTrack,
  position: number,
): Promise<void> {
  const token = currentLoadToken();
  const native = await resolveNative(track);
  await withNativeQueue(async (fence) => {
    if (isStale(token)) return;
    const held = await TrackPlayer.getQueue();
    const rebuiltFromStore =
      held.length >= queue.getState().playOrder.length && held[position]?.id === trackKey(track);
    if (rebuiltFromStore) return;
    fence();
    await TrackPlayer.add(native, position);
  });
}

let reconcileInFlight = false;

async function reconcileUpcomingFromStore(queue: QueueStoreAccess): Promise<void> {
  if (reconcileInFlight) return;
  const state = queue.getState();
  const ordered = orderedQueueTracks(state);
  if (ordered.length === 0) return;
  reconcileInFlight = true;
  try {
    if ((await activeNativeTrackId()) === undefined) return;
    await rebuildNativeTail(queue, ordered.slice(state.currentIndex + 1), currentLoadToken());
  } finally {
    reconcileInFlight = false;
  }
}

export function reconcileAfterQueueTimeouts(queue: QueueStoreAccess): () => void {
  return onNativeQueueTimeout(() => {
    reconcileUpcomingFromStore(queue).catch((err: unknown) => {
      warnPlayback('reconcile after queue timeout failed', {}, err);
    });
  });
}

async function resolveNative(track: PlaybackTrack): Promise<AddTrack> {
  await ensurePlayerSetup();
  const { build } = await nativeTrackBuilder([track]);
  return build(track);
}
