import TrackPlayer, { type AddTrack } from 'react-native-track-player';

import { ensurePlayerSetup } from '@features/player/adapters/native/ensurePlayerSetup';
import { withNativeQueue, type Fence } from '@features/player/adapters/native/nativeQueueLock';
import {
  activeNativeTrackId,
  nativeTrackBuilder,
} from '@features/player/adapters/native/nativeTrack';
import { currentLoadToken, isStale, type LoadToken } from '@features/player/core/loadToken';
import { warnPlayback } from '@features/player/core/errors';
import { NATIVE_QUEUE_WINDOW } from '@features/player/core/presignWindow';
import { trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/player/core/queueTypes';

function stillUpcoming(
  upcoming: readonly PlaybackTrack[],
  keyAtCall: string | undefined,
  keyNow: string | undefined,
): readonly PlaybackTrack[] {
  if (keyNow === undefined || keyNow === keyAtCall) return upcoming;
  const reached = upcoming.findIndex((t) => trackKey(t) === keyNow);
  return reached === -1 ? upcoming : upcoming.slice(reached + 1);
}

function livePositionOf(ordered: readonly PlaybackTrack[], cursor: number, key: string): number {
  const atCursor = ordered[cursor];
  if (atCursor !== undefined && trackKey(atCursor) === key) return cursor;
  return ordered.findIndex((t) => trackKey(t) === key);
}

function livePosition(queue: QueueStoreAccess, keyNow: string | undefined): number {
  if (keyNow === undefined) return -1;
  const state = queue.getState();
  return livePositionOf(orderedQueueTracks(state), state.currentIndex, keyNow);
}

function liveTailAfter(
  queue: QueueStoreAccess,
  keyNow: string | undefined,
): readonly PlaybackTrack[] | null {
  const position = livePosition(queue, keyNow);
  if (position === -1) return null;
  return orderedQueueTracks(queue.getState()).slice(position + 1);
}

async function trimHistoryToStore(
  queue: QueueStoreAccess,
  keyNow: string | undefined,
  fence: Fence,
): Promise<void> {
  const position = livePosition(queue, keyNow);
  if (position === -1) return;
  fence();
  const activeIndex = await TrackPlayer.getActiveTrackIndex();
  if (activeIndex === undefined || activeIndex <= position) return;
  fence();
  await TrackPlayer.remove(Array.from({ length: activeIndex - position }, (_, i) => i));
}

interface RequestedTail {
  queue: QueueStoreAccess;
  upcoming: readonly PlaybackTrack[];
  token: LoadToken;
}

let requestedTail: RequestedTail | null = null;
function takeRequestedTail(): RequestedTail | null {
  const tail = requestedTail;
  requestedTail = null;
  return tail;
}

let rebuildInFlight: Promise<boolean> | null = null;

export function reorderUpcomingPresigned(
  queue: QueueStoreAccess,
  upcoming: readonly PlaybackTrack[],
): Promise<boolean> {
  requestedTail = { queue, upcoming, token: currentLoadToken() };
  rebuildInFlight ??= Promise.resolve().then(rebuildRequestedTails);
  return rebuildInFlight;
}

export async function reorderUpcomingNative(
  queue: QueueStoreAccess,
  upcoming: readonly PlaybackTrack[],
): Promise<void> {
  await reorderUpcomingPresigned(queue, upcoming);
}

async function drainRequestedTails(): Promise<boolean> {
  let applied = false;
  for (let tail = takeRequestedTail(); tail !== null; tail = takeRequestedTail()) {
    applied = await rebuildNativeTail(tail.queue, tail.upcoming, tail.token);
  }
  return applied;
}

async function rebuildRequestedTails(): Promise<boolean> {
  try {
    return await drainRequestedTails();
  } finally {
    requestedTail = null;
    rebuildInFlight = null;
  }
}

async function upcomingHeldNatively(fence: Fence): Promise<AddTrack[]> {
  fence();
  const [held, activeIndex] = await Promise.all([
    TrackPlayer.getQueue(),
    TrackPlayer.getActiveTrackIndex(),
  ]);
  return activeIndex === undefined ? [] : (held ?? []).slice(activeIndex + 1);
}

async function restoreUpcoming(previous: AddTrack[], fence: Fence): Promise<void> {
  fence();
  if (previous.length > 0)
    await TrackPlayer.add(previous).catch((error: unknown) => {
      warnPlayback('restoring upcoming tracks failed', { count: previous.length }, error);
    });
}

async function addWindow(window: AddTrack[], previous: AddTrack[], fence: Fence): Promise<boolean> {
  try {
    fence();
    if (window.length > 0) await TrackPlayer.add(window);
    return true;
  } catch (err) {
    await restoreUpcoming(previous, fence);
    throw err;
  }
}

async function detachUpcoming(fence: Fence): Promise<AddTrack[]> {
  const previous = await upcomingHeldNatively(fence);
  fence();
  await TrackPlayer.removeUpcomingTracks();
  return previous;
}

async function replaceUpcomingOrRestore(
  window: AddTrack[],
  token: LoadToken,
  fence: Fence,
): Promise<boolean> {
  const previous = await detachUpcoming(fence);
  if (!isStale(token)) return addWindow(window, previous, fence);
  await restoreUpcoming(previous, fence);
  return false;
}

interface TailInputs {
  upcoming: readonly PlaybackTrack[];
  keyAtCall: string | undefined;
  build: (track: PlaybackTrack) => AddTrack;
  presigned: boolean;
}

async function tailInputs(upcoming: readonly PlaybackTrack[]): Promise<TailInputs> {
  const [keyAtCall, { build, presigned }] = await Promise.all([
    activeNativeTrackId(),
    nativeTrackBuilder(upcoming),
  ]);
  return { upcoming, keyAtCall, build, presigned };
}

function windowFor(
  queue: QueueStoreAccess,
  inputs: TailInputs,
  keyNow: string | undefined,
): AddTrack[] {
  const tail =
    liveTailAfter(queue, keyNow) ?? stillUpcoming(inputs.upcoming, inputs.keyAtCall, keyNow);
  return tail.slice(0, NATIVE_QUEUE_WINDOW).map(inputs.build);
}

async function applyTailLocked(
  queue: QueueStoreAccess,
  inputs: TailInputs,
  token: LoadToken,
  fence: Fence,
): Promise<boolean> {
  if (isStale(token)) return false;
  const keyNow = await activeNativeTrackId();
  if (isStale(token)) return false;
  await trimHistoryToStore(queue, keyNow, fence);
  if (isStale(token)) return false;
  return replaceUpcomingOrRestore(windowFor(queue, inputs, keyNow), token, fence);
}

export async function rebuildNativeTail(
  queue: QueueStoreAccess,
  upcoming: readonly PlaybackTrack[],
  token: LoadToken,
): Promise<boolean> {
  await ensurePlayerSetup();
  const inputs = await tailInputs(upcoming);
  const applied = await withNativeQueue((fence) => applyTailLocked(queue, inputs, token, fence));
  return applied && inputs.presigned;
}
