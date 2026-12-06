import { File } from 'expo-file-system';

import { parseTrackId, type TrackId, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/playback/core/queueTypes';
import { extFromUrl } from '@shared/files';
import {
  MAX_PREFETCH_FILE_BYTES,
  buildCacheFileName,
  buildPartialCacheFileName,
  cacheDir,
  evict,
  evictAllCached,
  evictCachedFile,
  findCached,
} from '@features/playback/adapters/native/audioCache';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import {
  swapUpcomingToLocal,
  type SwapOutcome,
} from '@features/playback/adapters/native/nativeTrackSwap';
import { warnPlayback } from '@features/playback/core/errors';
import {
  recordPrefetchOutcome,
  type PrefetchFailureStage as PrefetchStage,
} from '@features/playback/core/playbackHealth';

const VERSION_FORMAT = /^[A-Za-z0-9_-]{0,128}$/;

export function evictCached(session: NativeSession, trackId: TrackId): void {
  const { prefetch, swaps } = session;
  swaps.forget(trackId);
  if (prefetch.inflight.has(trackId)) {
    prefetch.invalidated.add(trackId);
    return;
  }
  evictCachedFile(trackId);
}

function evictAgainstLiveQueue(queue: QueueStoreAccess): void {
  const s = queue.getState();
  evict(orderedQueueTracks(s), s.currentIndex);
}

const PREFETCH_STALL_TIMEOUT_MS = 15_000;

function deleteQuietly(file: File): void {
  try {
    file.delete();
  } catch (err) {
    warnPlayback('failed to delete partial prefetch file', {}, err);
  }
}

function boundedDownload(url: string, dest: File, controller: AbortController): Promise<File> {
  const { signal } = controller;
  return new Promise<File>((resolve, reject) => {
    let stallTimer: ReturnType<typeof setTimeout> | undefined;
    let abandonedAs = 'superseded';
    function abandon(why: string): void {
      abandonedAs = why;
      controller.abort();
    }
    function armStall(): void {
      clearTimeout(stallTimer);
      stallTimer = setTimeout(() => abandon('stalled'), PREFETCH_STALL_TIMEOUT_MS);
    }
    function onAbort(): void {
      clearTimeout(stallTimer);
      reject(new Error(`prefetch download aborted: ${abandonedAs}`));
    }
    signal.addEventListener('abort', onAbort, { once: true });
    armStall();

    File.downloadFileAsync(url, dest, {
      idempotent: true,
      signal,
      onProgress: ({ bytesWritten, totalBytes }) => {
        if (Math.max(bytesWritten, totalBytes) > MAX_PREFETCH_FILE_BYTES) abandon('oversized');
        else armStall();
      },
    })
      .then(() => resolve(dest), reject)
      .finally(() => {
        clearTimeout(stallTimer);
        signal.removeEventListener('abort', onAbort);
        if (signal.aborted) deleteQuietly(dest);
      });
  });
}

interface UpcomingLibraryTrack {
  track: PlaybackTrack;
  trackId: TrackId;
}

function upcomingLibraryTrack(
  queue: QueueStoreAccess,
  activeIndex: number,
): UpcomingLibraryTrack | null {
  const track = orderedQueueTracks(queue.getState())[activeIndex + 1];
  if (!track || track.source.kind !== 'library') return null;
  const parsed = parseTrackId(track.source.trackId);
  return parsed.ok ? { track, trackId: parsed.value } : null;
}

function supersedeAllBut(session: NativeSession, trackId: TrackId | null): void {
  const { prefetch } = session;
  for (const [id, controller] of prefetch.inflight) {
    if (id === trackId) continue;
    prefetch.superseded.add(controller);
    controller.abort();
  }
}

export function discardPrefetchedAudio(session: NativeSession): void {
  supersedeAllBut(session, null);
  evictAllCached();
}

function tracePrefetchFailure(
  session: NativeSession,
  stage: PrefetchStage,
  trackId: TrackId,
  error: unknown,
): void {
  const { stores } = session;
  warnPlayback('prefetch failed', { stage, trackId }, error);
  recordPrefetchOutcome(stores.health, stage);
}

interface ResolvedAudio {
  url: string;
  version: string;
}

class StageFailure {
  constructor(
    readonly stage: PrefetchStage,
    readonly cause: unknown,
  ) {}
}

function inStage<T>(stage: PrefetchStage, work: Promise<T>): Promise<T> {
  return work.catch((err: unknown) => {
    throw new StageFailure(stage, err);
  });
}

function atStage<T>(stage: PrefetchStage, work: () => T): T {
  try {
    return work();
  } catch (err) {
    throw new StageFailure(stage, err);
  }
}

function isCancelled(
  session: NativeSession,
  trackId: TrackId,
  controller: AbortController,
): boolean {
  const { prefetch } = session;
  return controller.signal.aborted || prefetch.invalidated.has(trackId);
}

async function resolveAudio(
  session: NativeSession,
  trackId: TrackId,
  controller: AbortController,
): Promise<ResolvedAudio | null> {
  const { port } = session;
  const [resolved] = await inStage('resolve', port.fetchAudioUrls([trackId]));
  if (!resolved || !VERSION_FORMAT.test(resolved.version)) return null;
  if (isCancelled(session, trackId, controller)) return null;
  return resolved;
}

function recordSwapOutcome(session: NativeSession, outcome: SwapOutcome): void {
  const { stores } = session;
  if (outcome === 'skipped') return;
  recordPrefetchOutcome(stores.health, outcome === 'swapped' ? 'ok' : 'swap');
}

async function swapCachedHit(
  session: NativeSession,
  queue: QueueStoreAccess,
  next: PlaybackTrack,
  uri: string,
): Promise<void> {
  let outcome: SwapOutcome = 'skipped';
  try {
    outcome = await swapUpcomingToLocal(session, next, uri);
    evictAgainstLiveQueue(queue);
  } catch (err) {
    throw new StageFailure('swap', err);
  }
  recordSwapOutcome(session, outcome);
}

function downloadFailed(
  session: NativeSession,
  { trackId, controller }: ClaimedPrefetch,
  partial: File,
  err: unknown,
): null {
  const { prefetch } = session;
  if (!prefetch.superseded.has(controller)) tracePrefetchFailure(session, 'download', trackId, err);
  deleteQuietly(partial);
  return null;
}

function cacheFileFor(trackId: TrackId, resolved: ResolvedAudio, kind: 'final' | 'partial'): File {
  const build = kind === 'partial' ? buildPartialCacheFileName : buildCacheFileName;
  return new File(cacheDir(), build(trackId, resolved.version, extFromUrl(resolved.url)));
}

function moveIntoCache(trackId: TrackId, resolved: ResolvedAudio, partial: File): File {
  try {
    const file = cacheFileFor(trackId, resolved, 'final');
    partial.moveSync(file, { overwrite: true });
    return file;
  } catch (err) {
    deleteQuietly(partial);
    throw new StageFailure('download', err);
  }
}

async function downloadAndSwap(
  session: NativeSession,
  claimed: ClaimedPrefetch,
  resolved: ResolvedAudio,
): Promise<void> {
  const { trackId, controller } = claimed;
  const partial = atStage('download', () => cacheFileFor(trackId, resolved, 'partial'));
  const downloaded = await atStage('download', () =>
    boundedDownload(resolved.url, partial, controller),
  ).catch((err: unknown) => downloadFailed(session, claimed, partial, err));
  if (!downloaded) return;
  if (isCancelled(session, trackId, controller)) return deleteQuietly(partial);
  await swapDownloaded(session, claimed.queue, trackId, moveIntoCache(trackId, resolved, partial));
}

function queueSnapshot(queue: QueueStoreAccess, trackId: TrackId) {
  const s = queue.getState();
  const ordered = orderedQueueTracks(s);
  const next = ordered[s.currentIndex + 1];
  const stillNext = next?.source.kind === 'library' && next.source.trackId === trackId;
  return { ordered, index: s.currentIndex, stillNext: stillNext ? next : undefined };
}

async function swapDownloaded(
  session: NativeSession,
  queue: QueueStoreAccess,
  trackId: TrackId,
  file: File,
): Promise<void> {
  let outcome: SwapOutcome = 'skipped';
  try {
    const q = queueSnapshot(queue, trackId);
    if (q.stillNext) outcome = await swapUpcomingToLocal(session, q.stillNext, file.uri);
    evict(q.ordered, q.index);
  } catch (err) {
    throw new StageFailure('swap', err);
  }
  recordSwapOutcome(session, outcome);
}

interface ClaimedPrefetch {
  queue: QueueStoreAccess;
  track: PlaybackTrack;
  trackId: TrackId;
  controller: AbortController;
}

async function runPrefetch(session: NativeSession, claimed: ClaimedPrefetch): Promise<void> {
  const { queue, track, trackId, controller } = claimed;
  const resolved = await resolveAudio(session, trackId, controller);
  if (!resolved) return;
  const existing = atStage('swap', () => findCached(trackId, resolved.version));
  if (existing) await swapCachedHit(session, queue, track, existing.uri);
  else await downloadAndSwap(session, claimed, resolved);
}

function wantedUpcoming(session: NativeSession, queue: QueueStoreAccess, activeIndex: number) {
  const { prefetch } = session;
  const upcoming = upcomingLibraryTrack(queue, activeIndex);
  supersedeAllBut(session, upcoming?.trackId ?? null);
  return upcoming && !prefetch.inflight.has(upcoming.trackId) ? upcoming : null;
}

function claimUpcoming(
  session: NativeSession,
  queue: QueueStoreAccess,
  activeIndex: number,
): ClaimedPrefetch | null {
  const { prefetch } = session;
  const upcoming = wantedUpcoming(session, queue, activeIndex);
  if (!upcoming) return null;
  const controller = new AbortController();
  prefetch.inflight.set(upcoming.trackId, controller);
  return { ...upcoming, queue, controller };
}

function traceStageFailure(session: NativeSession, trackId: TrackId, err: unknown): void {
  const failure = err instanceof StageFailure ? err : new StageFailure('resolve', err);
  tracePrefetchFailure(session, failure.stage, trackId, failure.cause);
}

function releaseInflight(session: NativeSession, trackId: TrackId): void {
  const { prefetch } = session;
  prefetch.inflight.delete(trackId);
  if (prefetch.invalidated.delete(trackId)) evictCachedFile(trackId);
}

async function settlePrefetch(session: NativeSession, claimed: ClaimedPrefetch): Promise<void> {
  try {
    await runPrefetch(session, claimed);
  } catch (err) {
    traceStageFailure(session, claimed.trackId, err);
  } finally {
    releaseInflight(session, claimed.trackId);
  }
}

export function prefetchNext(
  session: NativeSession,
  queue: QueueStoreAccess,
  activeIndex: number,
): Promise<void> {
  const claimed = claimUpcoming(session, queue, activeIndex);
  return claimed ? settlePrefetch(session, claimed) : Promise.resolve();
}
