import TrackPlayer, { type AddTrack } from 'react-native-track-player';

import type { Fence } from '@features/playback/adapters/native/nativeQueueLock';
import type {
  NativeSession,
  RequestedTail,
} from '@features/playback/adapters/native/nativeSession';
import {
  activeNativeTrackId,
  nativeTrackBuilder,
} from '@features/playback/adapters/native/nativeTrack';
import type { LoadToken } from '@features/playback/core/loadToken';
import { warnPlayback } from '@features/playback/core/errors';
import { NATIVE_QUEUE_WINDOW } from '@features/playback/core/presignWindow';
import { trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/playback/core/queueTypes';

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

function takeRequestedTail(session: NativeSession): RequestedTail | null {
  const { tails } = session;
  const tail = tails.requested;
  tails.requested = null;
  return tail;
}

export function reorderUpcomingPresigned(
  session: NativeSession,
  queue: QueueStoreAccess,
  upcoming: readonly PlaybackTrack[],
): Promise<boolean> {
  const { tails, loadTokens } = session;
  tails.requested = { queue, upcoming, token: loadTokens.current() };
  tails.inFlight ??= Promise.resolve().then(() => rebuildRequestedTails(session));
  return tails.inFlight;
}

export async function reorderUpcomingNative(
  session: NativeSession,
  queue: QueueStoreAccess,
  upcoming: readonly PlaybackTrack[],
): Promise<void> {
  await reorderUpcomingPresigned(session, queue, upcoming);
}

async function drainRequestedTails(session: NativeSession): Promise<boolean> {
  let applied = false;
  for (let tail = takeRequestedTail(session); tail !== null; tail = takeRequestedTail(session)) {
    applied = await rebuildNativeTail(session, tail.queue, tail.upcoming, tail.token);
  }
  return applied;
}

async function rebuildRequestedTails(session: NativeSession): Promise<boolean> {
  const { tails } = session;
  try {
    return await drainRequestedTails(session);
  } finally {
    tails.requested = null;
    tails.inFlight = null;
  }
}

async function upcomingHeldNatively(fence: Fence): Promise<AddTrack[]> {
  fence();
  const [held, activeIndex] = await Promise.all([
    TrackPlayer.getQueue(),
    TrackPlayer.getActiveTrackIndex(),
  ]);
  if (activeIndex === undefined || !Array.isArray(held)) return Array.of<AddTrack>();
  return held.slice(activeIndex + 1);
}

async function restoreUpcoming(previous: readonly AddTrack[], fence: Fence): Promise<void> {
  fence();
  if (previous.length > 0)
    await TrackPlayer.add([...previous]).catch((error: unknown) => {
      warnPlayback('restoring upcoming tracks failed', { count: previous.length }, error);
    });
}

async function addWindow(
  window: readonly AddTrack[],
  previous: readonly AddTrack[],
  fence: Fence,
): Promise<boolean> {
  try {
    fence();
    if (window.length > 0) await TrackPlayer.add([...window]);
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
  window: readonly AddTrack[],
  token: LoadToken,
  fence: Fence,
): Promise<boolean> {
  const previous = await detachUpcoming(fence);
  if (!token.isStale()) return addWindow(window, previous, fence);
  await restoreUpcoming(previous, fence);
  return false;
}

interface TailInputs {
  upcoming: readonly PlaybackTrack[];
  keyAtCall: string | undefined;
  build: (track: PlaybackTrack) => AddTrack;
  presigned: boolean;
}

async function tailInputs(
  session: NativeSession,
  upcoming: readonly PlaybackTrack[],
): Promise<TailInputs> {
  const [keyAtCall, { build, presigned }] = await Promise.all([
    activeNativeTrackId(),
    nativeTrackBuilder(session, upcoming),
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
  if (token.isStale()) return false;
  const keyNow = await activeNativeTrackId();
  return token.isStale() ? false : applyTailOver(queue, { inputs, keyNow }, token, fence);
}

interface TailOver {
  inputs: TailInputs;
  keyNow: string | undefined;
}

async function applyTailOver(
  queue: QueueStoreAccess,
  { inputs, keyNow }: TailOver,
  token: LoadToken,
  fence: Fence,
): Promise<boolean> {
  await trimHistoryToStore(queue, keyNow, fence);
  return token.isStale()
    ? false
    : replaceUpcomingOrRestore(windowFor(queue, inputs, keyNow), token, fence);
}

export async function rebuildNativeTail(
  session: NativeSession,
  queue: QueueStoreAccess,
  upcoming: readonly PlaybackTrack[],
  token: LoadToken,
): Promise<boolean> {
  const { ensureSetup, queueLock } = session;
  await ensureSetup();
  const inputs = await tailInputs(session, upcoming);
  const applied = await queueLock.run((fence) => applyTailLocked(queue, inputs, token, fence));
  return applied && inputs.presigned;
}
