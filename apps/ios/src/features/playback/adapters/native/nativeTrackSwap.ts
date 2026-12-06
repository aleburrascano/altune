import TrackPlayer, { type AddTrack, type Track } from 'react-native-track-player';

import { type TrackId, parseTrackKey, trackKey, type PlaybackTrack } from '@shared/catalog';

import {
  NativeQueueTimeoutError,
  type Fence,
} from '@features/playback/adapters/native/nativeQueueLock';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { activeNativeTrackId, toNativeTrack } from '@features/playback/adapters/native/nativeTrack';
import { reportLoadFailure } from '@features/playback/core/playbackErrorStore';
import { recordPresignFailed, recordPresignOk } from '@features/playback/core/playbackHealth';
import { warnPlayback } from '@features/playback/core/errors';

const LOAD_FAILED_MESSAGE = 'Could not load this track';

async function presignedUrlOrNull(
  session: NativeSession,
  trackId: TrackId,
): Promise<string | null> {
  const { port, stores } = session;
  try {
    const [resolved] = await port.fetchAudioUrls([trackId]);
    recordPresignOk(stores.health);
    return resolved?.url ?? null;
  } catch (err) {
    warnPlayback('presign failed', { trackIds: [trackId] }, err);
    recordPresignFailed(stores.health);
    return null;
  }
}

async function toStreamingNative(session: NativeSession, track: PlaybackTrack): Promise<AddTrack> {
  if (track.source.kind === 'preview') return toNativeTrack(session, track);
  const presignedUrl = await presignedUrlOrNull(session, track.source.trackId);
  if (presignedUrl !== null && presignedUrl !== '')
    return toNativeTrack(session, track, { streamUrl: presignedUrl });
  const { port } = session;
  return toNativeTrack(session, track, { headers: await port.audioRequestHeaders() });
}

async function loadAndPlay(native: AddTrack, fence: Fence): Promise<void> {
  fence();
  await TrackPlayer.load(native);
  try {
    fence();
  } catch (err) {
    throw new LoadedWithoutPlayError(err);
  }
  await TrackPlayer.play();
}

class LoadedWithoutPlayError extends Error {
  constructor(cause: unknown) {
    super('track loaded but the lock deadline passed before play', { cause });
  }
}

async function reloadActive(
  session: NativeSession,
  track: PlaybackTrack,
  native: AddTrack,
  fence: Fence,
): Promise<void> {
  const { stores } = session;
  try {
    await loadAndPlay(native, fence);
  } catch (err) {
    if (err instanceof NativeQueueTimeoutError) throw err;
    reportLoadFailure(stores, track, err, LOAD_FAILED_MESSAGE);
  }
}

export async function repairActiveToStreaming(
  session: NativeSession,
  track: PlaybackTrack,
): Promise<void> {
  const { loadTokens, queueLock, swaps } = session;
  const token = loadTokens.current();
  const native = await toStreamingNative(session, track);
  await queueLock.run(async (fence) => {
    if (token.isStale()) return;
    const activeKey = await activeNativeTrackId();
    if (activeKey !== undefined && activeKey !== trackKey(track)) return;
    fence();
    if (track.source.kind === 'library') swaps.forget(track.source.trackId);
    await reloadActive(session, track, native, fence);
  });
}

interface UpcomingSlot {
  index: number;
  entry: Track;
}

async function upcomingSlotOf(key: string, fence: Fence): Promise<UpcomingSlot | null> {
  const queue = await TrackPlayer.getQueue().catch((err: unknown): Track[] => {
    warnPlayback('could not read the native queue', {}, err);
    return [];
  });
  fence();
  const activeIndex = await TrackPlayer.getActiveTrackIndex().catch((err: unknown) => {
    warnPlayback('could not read the active track index', {}, err);
    return undefined;
  });
  const after = activeIndex ?? -1;
  const index = queue.findIndex((t, i) => i > after && t.id === key);
  const entry = queue[index];
  return entry == null ? null : { index, entry };
}

export type SwapOutcome = 'swapped' | 'streaming' | 'failed' | 'skipped';

export async function swapUpcomingToLocal(
  session: NativeSession,
  track: PlaybackTrack,
  uri: string,
): Promise<SwapOutcome> {
  const { queueLock } = session;
  return queueLock.run(async (fence): Promise<SwapOutcome> => {
    const slot = await upcomingSlotOf(trackKey(track), fence);
    if (slot === null) return 'skipped';

    fence();
    await TrackPlayer.remove(slot.index);
    return refillSlot(session, { slot, track, uri }, fence);
  });
}

interface Refill {
  slot: UpcomingSlot;
  track: PlaybackTrack;
  uri: string;
}

async function refillSlot(session: NativeSession, job: Refill, fence: Fence): Promise<SwapOutcome> {
  if (await refilledWithLocalFile(session, job, fence)) return 'swapped';
  return refillStreamingOrRestore(session, job, fence);
}

async function refillStreamingOrRestore(
  session: NativeSession,
  job: Refill,
  fence: Fence,
): Promise<SwapOutcome> {
  const { stores } = session;
  try {
    await refillStreaming(session, job, fence);
    return 'streaming';
  } catch (err) {
    await restoreSlot(job.slot, fence);
    reportLoadFailure(stores, job.track, err, LOAD_FAILED_MESSAGE);
    return 'failed';
  }
}

async function refillStreaming(
  session: NativeSession,
  { slot, track }: Refill,
  fence: Fence,
): Promise<void> {
  const native = await toStreamingNative(session, track);
  fence();
  await TrackPlayer.add(native, slot.index);
}

async function refilledWithLocalFile(
  session: NativeSession,
  { slot, track, uri }: Refill,
  fence: Fence,
): Promise<boolean> {
  const { swaps } = session;
  fence();
  try {
    await TrackPlayer.add(toNativeTrack(session, track, { streamUrl: uri }), slot.index);
  } catch (err) {
    warnPlayback('swap local add failed', { trackId: trackKey(track) }, err);
    return false;
  }
  if (track.source.kind === 'library') swaps.add(track.source.trackId);
  return true;
}

function warnRestoreFailed(entry: Track, err: unknown): void {
  warnPlayback('swap slot restore failed', { trackId: parseTrackKey(entry.id) }, err);
}

async function restoreSlot({ index, entry }: UpcomingSlot, fence: Fence): Promise<void> {
  fence();
  try {
    await TrackPlayer.add(entry, index);
  } catch (err) {
    warnRestoreFailed(entry, err);
  }
}
