import type { TrackId } from '@shared/catalog';
import type { Random } from '@shared/id';
import { equalJitterMs } from '@shared/timing';
import { fail, isRetryable, ok, type Result } from '@shared/failure';
import type { Telemetry } from '@shared/telemetry';

import type { PinnedFiles } from '@features/offline/adapters/storage/pinnedFiles';
import type { PinnedIndex } from '@features/offline/adapters/storage/pinnedIndex';
import { unsignedUrl } from '@features/offline/core/pinned/names';
import type { OfflinePort, ResolvedAudio } from '@features/offline/ports/ports';
import {
  type PinnedEntry,
  downloadingEntry,
  failedEntry,
  readyEntry,
  changeOf,
  type EntriesChange,
} from '@features/offline/core/pinned/entry';
import { warn } from '@shared/log';

interface QueueState {
  entries: Record<string, PinnedEntry>;
  lastChange?: EntriesChange | undefined;
  queue: readonly TrackId[];
  isWorking: boolean;
}

type Setter = (partial: Partial<QueueState> | ((s: QueueState) => Partial<QueueState>)) => void;
type Getter = () => QueueState;

export interface PinnedStorage {
  files: PinnedFiles;
  index: PinnedIndex;
}

type Stopped = () => boolean;

type DownloadTelemetry = Pick<Telemetry, 'recordEvent'>;

export async function runDownloadQueue(
  set: Setter,
  get: Getter,
  port: OfflinePort,
  random: Random,
  stopped: Stopped,
  storage: PinnedStorage,
  telemetry: DownloadTelemetry,
): Promise<void> {
  if (get().isWorking) return;
  set({ isWorking: true });
  try {
    await storage.files.withPinnedBytesCached(() =>
      drainQueue(set, get, port, random, stopped, storage, telemetry),
    );
  } finally {
    set({ isWorking: false });
    storage.index.flushIndex();
  }
}

async function drainQueue(
  set: Setter,
  get: Getter,
  port: OfflinePort,
  random: Random,
  stopped: Stopped,
  storage: PinnedStorage,
  telemetry: DownloadTelemetry,
): Promise<void> {
  for (;;) {
    const trackId = get().queue[0];
    if (trackId === undefined || stopped()) break;
    set((s) => ({ queue: s.queue.slice(1) }));
    await downloadOne(trackId, set, get, port, random, stopped, storage, telemetry);
  }
}

function markEntry(set: Setter, index: PinnedIndex, trackId: TrackId, entry: PinnedEntry): void {
  set((s) => {
    if (s.entries[trackId] === undefined) return {};
    const entries = { ...s.entries, [trackId]: entry };
    index.scheduleSaveIndex(entries);
    return { entries, lastChange: changeOf(entries, [trackId]) };
  });
}

function jobFor(
  trackId: TrackId,
  get: Getter,
  port: OfflinePort,
  random: Random,
  stopped: Stopped,
  storage: PinnedStorage,
  telemetry: DownloadTelemetry,
): DownloadJob {
  function isStillDownloading(): boolean {
    return !stopped() && get().entries[trackId]?.status === 'downloading';
  }
  return { trackId, isStillDownloading, port, random, stopped, storage, telemetry };
}

function settledEntry(trackId: TrackId, outcome: Attempt): PinnedEntry {
  return outcome.ok
    ? readyEntry(trackId, outcome.value.uri, outcome.value.version)
    : failedEntry(trackId);
}

async function settleDownload(set: Setter, job: DownloadJob): Promise<void> {
  const outcome = await downloadWithRetries(job);
  if (job.stopped()) return;
  if (!job.isStillDownloading()) {
    job.storage.files.deletePinned(job.trackId);
    return;
  }
  markEntry(set, job.storage.index, job.trackId, settledEntry(job.trackId, outcome));
}

async function downloadOne(
  trackId: TrackId,
  set: Setter,
  get: Getter,
  port: OfflinePort,
  random: Random,
  stopped: Stopped,
  storage: PinnedStorage,
  telemetry: DownloadTelemetry,
): Promise<void> {
  if (get().entries[trackId] === undefined) return;
  markEntry(set, storage.index, trackId, downloadingEntry(trackId));
  await settleDownload(set, jobFor(trackId, get, port, random, stopped, storage, telemetry));
}

const MAX_DOWNLOAD_ATTEMPTS = 3;
const DOWNLOAD_RETRY_BASE_MS = 2_000;

function downloadBackoffMs(retry: number, random: number): number {
  return equalJitterMs(DOWNLOAD_RETRY_BASE_MS, Infinity, retry - 1, random);
}

function retryDelayMs(error: unknown, attemptNumber: number, random: Random): number | null {
  if (attemptNumber >= MAX_DOWNLOAD_ATTEMPTS || !isRetryable(error)) return null;
  return downloadBackoffMs(attemptNumber, random());
}

function stillDownloadingAfter(ms: number, isStillDownloading: () => boolean): Promise<boolean> {
  return new Promise((resolve) => setTimeout(() => resolve(isStillDownloading()), ms));
}

interface DownloadedFile {
  uri: string;
  version: string;
}
interface FailedAttempt {
  error: unknown;
  url: string | undefined;
}
type Attempt = Result<DownloadedFile, FailedAttempt>;

function recordDownloadFailed(
  telemetry: DownloadTelemetry,
  trackId: TrackId,
  willRetry: boolean,
): void {
  telemetry
    .recordEvent({
      type: 'download_failed',
      payload: { track_id: trackId, will_retry: willRetry },
    })
    .catch((error: unknown) => {
      warn('[offline] recording download_failed event failed', error);
    });
}

function warnAttemptFailed(
  telemetry: DownloadTelemetry,
  trackId: TrackId,
  attempt: FailedAttempt,
  retryIn: number | null,
): void {
  const retry = retryIn === null ? '' : `, retrying in ${retryIn}ms`;
  recordDownloadFailed(telemetry, trackId, retryIn !== null);
  warn(`[offline] pinned download failed for track ${trackId}${retry}`, {
    url: unsignedUrl(attempt.url),
    error: attempt.error,
  });
}

interface DownloadJob {
  trackId: TrackId;
  isStillDownloading: () => boolean;
  port: OfflinePort;
  random: Random;
  stopped: Stopped;
  storage: PinnedStorage;
  telemetry: DownloadTelemetry;
}

async function downloadWithRetries(job: DownloadJob, attemptNumber = 1): Promise<Attempt> {
  const outcome = await attemptDownload(job);
  if (outcome.ok || job.stopped()) return outcome;
  const retryIn = retryDelayMs(outcome.error.error, attemptNumber, job.random);
  warnAttemptFailed(job.telemetry, job.trackId, outcome.error, retryIn);
  if (retryIn === null) return outcome;
  if (!(await stillDownloadingAfter(retryIn, job.isStillDownloading))) return outcome;
  return downloadWithRetries(job, attemptNumber + 1);
}

async function resolveSignedUrl(job: DownloadJob): Promise<ResolvedAudio> {
  if (job.storage.files.pinStorageFull()) throw new Error('pinned storage is full');
  const [resolved] = await job.port.fetchAudioUrls([job.trackId]);
  if (!resolved) throw new Error('no signed url');
  return resolved;
}

async function downloadResolved(job: DownloadJob, resolved: ResolvedAudio): Promise<Attempt> {
  const uri = await job.storage.files.downloadPinned(job.trackId, resolved.url);
  return ok({ uri, version: resolved.version });
}

async function attemptDownload(job: DownloadJob): Promise<Attempt> {
  let url: string | undefined;
  try {
    const resolved = await resolveSignedUrl(job);
    url = resolved.url;
    return await downloadResolved(job, resolved);
  } catch (error) {
    return fail({ error, url });
  }
}
