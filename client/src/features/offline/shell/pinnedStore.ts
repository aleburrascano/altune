import { create } from 'zustand';
import { parseTrackId, type TrackId, type UserId } from '@shared/catalog';
import type { Telemetry } from '@shared/telemetry';

import { offlineDownloadsSupported } from '@features/offline/core/offlineSupport';
import type { Offline, OfflinePort } from '@features/offline/ports/ports';
import type { PinBatchResult, PinnedState, PinnedStore } from '@features/offline/core/pinnedState';
import { runDownloadQueue, type PinnedStorage } from '@features/offline/shell/pinnedDownloadWorker';
import {
  createPinnedFiles,
  type PinnedFiles,
} from '@features/offline/adapters/storage/pinnedFiles';
import {
  type PinnedEntry,
  changeOf,
  changedEntryIds,
  queuedEntry,
  readyEntry,
} from '@features/offline/core/pinnedEntry';
import {
  createPinnedIndex,
  type PinnedIndex,
} from '@features/offline/adapters/storage/pinnedIndex';
import type { FileStore } from '@shared/files';
import type { Random } from '@shared/id';
import { warn } from '@shared/log';
import type { Clock } from '@shared/timing';

function noEntries(): Record<string, PinnedEntry> {
  return {};
}

function readyWithFileOnDisk(
  files: PinnedFiles,
  entries: Record<string, PinnedEntry>,
): Record<string, PinnedEntry> {
  const kept: Record<string, PinnedEntry> = {};
  const onDisk = files.pinnedFilesByTrackId();
  if (onDisk === null) return kept;
  for (const [trackId, entry] of Object.entries(entries)) {
    if (entry.status === 'ready' && onDisk.has(trackId)) kept[trackId] = entry;
  }
  return kept;
}

function needsDownload(entry: PinnedEntry | undefined): boolean {
  return entry === undefined || entry.status === 'failed';
}

function recordedVersion(entry: PinnedEntry): string | undefined {
  return entry.status === 'ready' ? entry.version : undefined;
}

function refuseForStorage(count: number): void {
  warn(`[offline] refused to pin ${count} track(s): pinned storage is full`);
}

function awaitBatchSettled(
  store: PinnedStore,
  trackIds: readonly TrackId[],
): Promise<PinBatchResult> {
  return new Promise((resolve) => {
    const batch = new Set<string>(trackIds);
    const pending = new Set<string>();
    const failed = new Set<string>();
    const classify = (entries: Record<string, PinnedEntry>, id: string): void => {
      const status = entries[id]?.status;
      if (status === 'queued' || status === 'downloading') pending.add(id);
      else pending.delete(id);
      if (status === 'failed') failed.add(id);
      else failed.delete(id);
    };
    const settleIfDone = (): boolean => {
      if (pending.size > 0) return false;
      resolve({ requested: trackIds.length, failed: failed.size });
      return true;
    };
    const initial = store.getState().entries;
    for (const id of batch) classify(initial, id);
    if (settleIfDone()) return;
    const unsubscribe = store.subscribe((state, previous) => {
      if (state.entries === previous.entries) return;
      const changed = changedEntryIds(state.entries, state.lastChange);
      for (const id of changed ?? batch) {
        if (batch.has(id)) classify(state.entries, id);
      }
      if (settleIfDone()) unsubscribe();
    });
  });
}

const UNPIN_CHUNK = 64;
const UNPIN_DEADLINE_MS = 30_000;

interface UnpinRun {
  deleteFailed: readonly TrackId[];
  untried: number;
}

type UnpinSetter = (updater: (s: PinnedState) => Partial<PinnedState>) => void;

function withoutRemoved(
  entries: Record<string, PinnedEntry>,
  trackIds: readonly TrackId[],
  stillOnDisk: ReadonlySet<string>,
): Record<string, PinnedEntry> {
  const kept = { ...entries };
  for (const trackId of trackIds) {
    if (stillOnDisk.has(trackId) && kept[trackId]?.status === 'ready') continue;
    delete kept[trackId];
  }
  return kept;
}

function removeChunk(
  set: UnpinSetter,
  get: () => PinnedState,
  storage: PinnedStorage,
  chunk: readonly TrackId[],
) {
  const stillOnDisk = storage.files.deletePinnedMany(chunk);
  const entries = withoutRemoved(get().entries, chunk, stillOnDisk);
  storage.index.scheduleSaveIndex(entries);
  set((s) => ({
    entries,
    lastChange: changeOf(entries, chunk),
    queue: s.queue.filter((trackId) => entries[trackId] !== undefined),
  }));
  return chunk.filter((trackId) => entries[trackId] !== undefined);
}

function yieldToThread(): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, 0));
}

async function removeInChunks(
  set: UnpinSetter,
  get: () => PinnedState,
  storage: PinnedStorage,
  trackIds: readonly TrackId[],
  now: Clock,
): Promise<UnpinRun> {
  const startedAt = now();
  const deleteFailed: TrackId[] = [];
  let tried = 0;
  for (let from = 0; from < trackIds.length; from += UNPIN_CHUNK) {
    if (now() - startedAt >= UNPIN_DEADLINE_MS) break;
    const chunk = trackIds.slice(from, from + UNPIN_CHUNK);
    deleteFailed.push(...removeChunk(set, get, storage, chunk));
    tried += chunk.length;
    await yieldToThread();
  }
  storage.index.flushIndex();
  return { deleteFailed, untried: trackIds.length - tried };
}

const LOGGED_TRACK_IDS = 20;

function warnDeleteFailed(requested: number, deleteFailed: readonly TrackId[]): void {
  warn(
    `[offline] ${deleteFailed.length} of ${requested} download(s) could not be removed: file delete failed`,
    { trackIds: deleteFailed.slice(0, LOGGED_TRACK_IDS) },
  );
}

function warnDeadlineStopped(requested: number, untried: number): void {
  warn(
    `[offline] unpin stopped by the ${UNPIN_DEADLINE_MS}ms deadline; ${untried} of ${requested} download(s) not tried`,
    { untried },
  );
}

function warnUnpinIncomplete(requested: number, run: UnpinRun): void {
  if (run.deleteFailed.length > 0) warnDeleteFailed(requested, run.deleteFailed);
  if (run.untried > 0) warnDeadlineStopped(requested, run.untried);
}

type SubscribeSignOut = (listener: () => void) => () => void;
type SubscribeIdentity = (listener: (userId: UserId | null) => void) => () => void;

export interface OfflineDeps {
  port: OfflinePort;
  now: Clock;
  random: Random;
  onSignOut: SubscribeSignOut;
  onIdentityChange: SubscribeIdentity;
  fileStore: FileStore;
  telemetry: Pick<Telemetry, 'recordEvent'>;
  files?: PinnedFiles;
  index?: PinnedIndex;
}

type StartQueue = (
  set: Parameters<typeof runDownloadQueue>[0],
  get: Parameters<typeof runDownloadQueue>[1],
) => void;

export function createOffline({
  port,
  now,
  random,
  onSignOut,
  onIdentityChange,
  fileStore,
  telemetry,
  files = createPinnedFiles(fileStore),
  index = createPinnedIndex(fileStore),
}: OfflineDeps): Offline {
  const storage: PinnedStorage = { files, index };
  let previousUserSurvivors: ReadonlySet<string> = new Set();
  let disposed = false;

  function isDisposed(): boolean {
    return disposed;
  }

  function startQueue(...[set, get]: Parameters<StartQueue>): void {
    if (offlineDownloadsSupported) {
      void runDownloadQueue(set, get, port, random, isDisposed, storage, telemetry);
    }
  }

  const pinnedStore: PinnedStore = create<PinnedState>((set, get) => ({
    entries: offlineDownloadsSupported ? index.loadIndex() : noEntries(),
    lastChange: undefined,
    queue: [],
    isWorking: false,
    lastUnpinAll: undefined,

    pin: (trackId) => {
      if (!needsDownload(get().entries[trackId])) return 'accepted';
      if (files.pinStorageFull()) {
        refuseForStorage(1);
        return 'storage-full';
      }
      set((s) => {
        const entries = { ...s.entries, [trackId]: queuedEntry(trackId) };
        index.saveIndex(entries);
        return {
          entries,
          lastChange: changeOf(entries, [trackId]),
          queue: [...s.queue, trackId],
          lastUnpinAll: undefined,
        };
      });
      startQueue(set, get);
      return 'accepted';
    },

    pinMany: (trackIds) => {
      const { entries } = get();
      const fresh = trackIds.filter((id) => needsDownload(entries[id]));
      if (fresh.length === 0) return Promise.resolve({ requested: 0, failed: 0 });
      if (files.pinStorageFull()) {
        refuseForStorage(fresh.length);
        return Promise.resolve({ requested: 0, failed: 0, refused: 'storage-full' });
      }
      set((s) => {
        const next = { ...s.entries };
        for (const id of fresh) next[id] = queuedEntry(id);
        index.saveIndex(next);
        return {
          entries: next,
          lastChange: changeOf(next, fresh),
          queue: [...s.queue, ...fresh],
          lastUnpinAll: undefined,
        };
      });
      const settled = awaitBatchSettled(pinnedStore, [...new Set(fresh)]);
      startQueue(set, get);
      return settled;
    },

    unpin: (trackId) => {
      const fileGone = files.deletePinned(trackId);
      const entry = get().entries[trackId];
      if (entry === undefined) return;
      if (!fileGone && entry.status === 'ready') return;
      set((s) => {
        const entries = { ...s.entries };
        delete entries[trackId];
        index.saveIndex(entries);
        return {
          entries,
          lastChange: changeOf(entries, [trackId]),
          queue: s.queue.filter((id) => id !== trackId),
        };
      });
    },

    unpinMany: async (trackIds) => {
      const ids = [...new Set(trackIds)];
      const run = await removeInChunks(set, get, storage, ids, now);
      const failed = run.deleteFailed.length + run.untried;
      warnUnpinIncomplete(ids.length, run);
      return { requested: ids.length, failed };
    },

    unpinAll: () => {
      const allRemoved = files.deleteAllPinned();
      const outcome = allRemoved ? 'all-removed' : 'partial';
      const survivors = allRemoved ? noEntries() : readyWithFileOnDisk(files, get().entries);
      index.saveIndex(survivors);
      set({ entries: survivors, queue: [], lastUnpinAll: outcome });
      return outcome;
    },

    reconcile: () => {
      const onDisk = files.pinnedFilesByTrackId();
      if (onDisk === null) return;
      const { entries, isWorking } = get();
      if (!isWorking) files.deleteAbandonedDownloads();
      const next: Record<string, PinnedEntry> = {};
      for (const [key, entry] of Object.entries(entries)) {
        const parsed = parseTrackId(key);
        if (!parsed.ok) continue;
        const trackId = parsed.value;
        const file = onDisk.get(trackId);
        if (file !== undefined) {
          next[trackId] = readyEntry(trackId, file.uri, recordedVersion(entry));
        } else if (entry.status === 'queued' || entry.status === 'downloading') {
          next[trackId] = queuedEntry(trackId);
        }
      }
      index.saveIndex(next);
      const requeue: TrackId[] = [];
      for (const e of Object.values(next)) {
        if (e.status === 'queued') requeue.push(e.trackId);
      }
      set({ entries: next, queue: requeue, lastUnpinAll: undefined });
      if (requeue.length > 0) startQueue(set, get);
    },
  }));

  const unsubscribeSignOut = onSignOut(() => {
    pinnedStore.getState().unpinAll();
    previousUserSurvivors = new Set();
    pinnedStore.setState({ lastUnpinAll: undefined });
  });

  function unpinPreviousOwnersDownloads(): 'survivors' | 'cleared' {
    const outcome = pinnedStore.getState().unpinAll();
    pinnedStore.setState({ lastUnpinAll: undefined });
    if (outcome !== 'partial') return 'cleared';
    previousUserSurvivors = new Set(Object.keys(pinnedStore.getState().entries));
    return 'survivors';
  }

  function claimPinnedDownloads(userId: UserId): void {
    const alreadyOwner = index.readOwner() === userId;
    if (!alreadyOwner && unpinPreviousOwnersDownloads() === 'survivors') return;
    previousUserSurvivors = new Set();
    if (!alreadyOwner) index.writeOwner(userId);
  }

  const unsubscribeIdentity = onIdentityChange((userId) => {
    if (userId !== null && offlineDownloadsSupported) claimPinnedDownloads(userId);
  });

  function versionDisagrees(localVersion?: string, expectedVersion?: string): boolean {
    return (
      expectedVersion !== undefined && expectedVersion !== '' && localVersion !== expectedVersion
    );
  }

  function resolvePinnedUri(trackId: TrackId, expectedVersion?: string): string | undefined {
    if (previousUserSurvivors.has(trackId)) return undefined;
    const entry = pinnedStore.getState().entries[trackId];
    if (entry?.status !== 'ready') return undefined;
    if (versionDisagrees(entry.version, expectedVersion)) {
      repinIfPinned(trackId);
      return undefined;
    }
    return entry.uri;
  }

  function repinIfPinned(trackId: TrackId): void {
    const store = pinnedStore.getState();
    if (store.entries[trackId] === undefined) return;
    store.unpin(trackId);
    store.pin(trackId);
  }

  function dispose(): void {
    disposed = true;
    unsubscribeSignOut();
    unsubscribeIdentity();
  }

  return {
    pinnedStore,
    supported: offlineDownloadsSupported,
    pinnedBytes: files.pinnedBytes,
    resolvePinnedUri,
    repinIfPinned,
    dispose,
  };
}
