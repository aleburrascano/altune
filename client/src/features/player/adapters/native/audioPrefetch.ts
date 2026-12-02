import { playbackPort } from '@features/player/core/playerRuntime';
import { File } from 'expo-file-system';

import { parseTrackId, type TrackId, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/player/core/queueTypes';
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
} from '@features/player/adapters/native/audioCache';
import {
  forgetSwap,
  swapUpcomingToLocal,
  type SwapOutcome,
} from '@features/player/adapters/native/nativeTrackSwap';
import { warnPlayback } from '@features/player/core/errors';
import {
  recordPrefetchOutcome,
  type PrefetchFailureStage as PrefetchStage,
} from '@features/player/core/playbackHealth';

const inflight = new Map<string, AbortController>();
const invalidatedInflight = new Set<string>();
const superseded = new WeakSet<AbortController>();

const VERSION_FORMAT = /^[A-Za-z0-9_-]{0,128}$/;

export function evictCached(trackId: TrackId): void {
  forgetSwap(trackId);
  if (inflight.has(trackId)) {
    invalidatedInflight.add(trackId);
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
    const abandon = (why: string): void => {
      abandonedAs = why;
      controller.abort();
    };
    const armStall = (): void => {
      clearTimeout(stallTimer);
      stallTimer = setTimeout(() => abandon('stalled'), PREFETCH_STALL_TIMEOUT_MS);
    };
    const onAbort = (): void => {
      clearTimeout(stallTimer);
      reject(new Error(`prefetch download aborted: ${abandonedAs}`));
    };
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

function upcomingLibraryTrack(
  queue: QueueStoreAccess,
  activeIndex: number,
): { track: PlaybackTrack; trackId: TrackId } | null {
  const track = orderedQueueTracks(queue.getState())[activeIndex + 1];
  if (!track || track.source.kind !== 'library') return null;
  const parsed = parseTrackId(track.source.trackId);
  return parsed.ok ? { track, trackId: parsed.value } : null;
}

function supersedeAllBut(trackId: TrackId | null): void {
  for (const [id, controller] of inflight) {
    if (id === trackId) continue;
    superseded.add(controller);
    controller.abort();
  }
}

export function discardPrefetchedAudio(): void {
  supersedeAllBut(null);
  evictAllCached();
}

function tracePrefetchFailure(stage: PrefetchStage, trackId: TrackId, error: unknown): void {
  warnPlayback('prefetch failed', { stage, trackId }, error);
  recordPrefetchOutcome(stage);
}

type ResolvedAudio = { url: string; version: string };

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

function isCancelled(trackId: TrackId, controller: AbortController): boolean {
  return controller.signal.aborted || invalidatedInflight.has(trackId);
}

async function resolveAudio(
  trackId: TrackId,
  controller: AbortController,
): Promise<ResolvedAudio | null> {
  const port = playbackPort();
  const [resolved] = await inStage('resolve', port.fetchAudioUrls([trackId]));
  if (!resolved || !VERSION_FORMAT.test(resolved.version)) return null;
  if (isCancelled(trackId, controller)) return null;
  return resolved;
}

function recordSwapOutcome(outcome: SwapOutcome): void {
  if (outcome === 'skipped') return;
  recordPrefetchOutcome(outcome === 'swapped' ? 'ok' : 'swap');
}

async function swapCachedHit(
  queue: QueueStoreAccess,
  next: PlaybackTrack,
  uri: string,
): Promise<void> {
  let outcome: SwapOutcome = 'skipped';
  try {
    outcome = await swapUpcomingToLocal(next, uri);
    evictAgainstLiveQueue(queue);
  } catch (err) {
    throw new StageFailure('swap', err);
  }
  recordSwapOutcome(outcome);
}

function downloadFailed(
  { trackId, controller }: ClaimedPrefetch,
  partial: File,
  err: unknown,
): null {
  if (!superseded.has(controller)) tracePrefetchFailure('download', trackId, err);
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

async function downloadAndSwap(claimed: ClaimedPrefetch, resolved: ResolvedAudio): Promise<void> {
  const { trackId, controller } = claimed;
  const partial = atStage('download', () => cacheFileFor(trackId, resolved, 'partial'));
  const downloaded = await atStage('download', () =>
    boundedDownload(resolved.url, partial, controller),
  ).catch((err: unknown) => downloadFailed(claimed, partial, err));
  if (!downloaded) return;
  if (isCancelled(trackId, controller)) return deleteQuietly(partial);
  await swapDownloaded(claimed.queue, trackId, moveIntoCache(trackId, resolved, partial));
}

function queueSnapshot(queue: QueueStoreAccess, trackId: TrackId) {
  const s = queue.getState();
  const ordered = orderedQueueTracks(s);
  const next = ordered[s.currentIndex + 1];
  const stillNext = next?.source.kind === 'library' && next.source.trackId === trackId;
  return { ordered, index: s.currentIndex, stillNext: stillNext ? next : undefined };
}

async function swapDownloaded(
  queue: QueueStoreAccess,
  trackId: TrackId,
  file: File,
): Promise<void> {
  let outcome: SwapOutcome = 'skipped';
  try {
    const q = queueSnapshot(queue, trackId);
    if (q.stillNext) outcome = await swapUpcomingToLocal(q.stillNext, file.uri);
    evict(q.ordered, q.index);
  } catch (err) {
    throw new StageFailure('swap', err);
  }
  recordSwapOutcome(outcome);
}

interface ClaimedPrefetch {
  queue: QueueStoreAccess;
  track: PlaybackTrack;
  trackId: TrackId;
  controller: AbortController;
}

async function runPrefetch(claimed: ClaimedPrefetch): Promise<void> {
  const { queue, track, trackId, controller } = claimed;
  const resolved = await resolveAudio(trackId, controller);
  if (!resolved) return;
  const existing = atStage('swap', () => findCached(trackId, resolved.version));
  if (existing) await swapCachedHit(queue, track, existing.uri);
  else await downloadAndSwap(claimed, resolved);
}

function wantedUpcoming(queue: QueueStoreAccess, activeIndex: number) {
  const upcoming = upcomingLibraryTrack(queue, activeIndex);
  supersedeAllBut(upcoming?.trackId ?? null);
  return upcoming && !inflight.has(upcoming.trackId) ? upcoming : null;
}

function claimUpcoming(queue: QueueStoreAccess, activeIndex: number): ClaimedPrefetch | null {
  const upcoming = wantedUpcoming(queue, activeIndex);
  if (!upcoming) return null;
  const controller = new AbortController();
  inflight.set(upcoming.trackId, controller);
  return { ...upcoming, queue, controller };
}

function traceStageFailure(trackId: TrackId, err: unknown): void {
  const failure = err instanceof StageFailure ? err : new StageFailure('resolve', err);
  tracePrefetchFailure(failure.stage, trackId, failure.cause);
}

function releaseInflight(trackId: TrackId): void {
  inflight.delete(trackId);
  if (invalidatedInflight.delete(trackId)) evictCachedFile(trackId);
}

async function settlePrefetch(claimed: ClaimedPrefetch): Promise<void> {
  try {
    await runPrefetch(claimed);
  } catch (err) {
    traceStageFailure(claimed.trackId, err);
  } finally {
    releaseInflight(claimed.trackId);
  }
}

export function prefetchNext(queue: QueueStoreAccess, activeIndex: number): Promise<void> {
  const claimed = claimUpcoming(queue, activeIndex);
  return claimed ? settlePrefetch(claimed) : Promise.resolve();
}
