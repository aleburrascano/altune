import { useEffect, useState } from 'react';
import { apiFailureClassOf } from '@shared/failure';
import { useQueryClient, type QueryClient } from '@tanstack/react-query';
import { useAppMutation, libraryKeys, refetchWithoutEvent } from '@shared/query';
import type { FailureAlert } from '@shared/ui';
import { runBounded } from '@shared/concurrency';
import type { TrackId, TrackStatus } from '@shared/catalog';
import {
  useTrackCache,
  type TrackCache,
  type TrackCachePlacement,
  TRACK_CACHE_FAMILIES,
} from '@shared/events';
import {
  guardedMutationOptions,
  useSessionLifecycle,
  type SessionLifecycle,
} from '@shared/session';
import {
  useLibraryAcquisition,
  useLibraryOfflineSlot,
  useLibraryPort,
} from '@features/library/view/library/Provider';
import type { PinnedStore } from '@features/library/core/offlineTypes';
import type { LibraryPort } from '@features/library/ports/ports';
import {
  logTrackMutationFailure,
  failureLogFields,
  libraryFailureAlert,
  isTrackGoneAfterDelete,
  failureTail,
  type LibraryFailure,
  type LibraryWarn,
} from '@features/library/core/errors';
import type { LibraryAcquisition } from '@features/library/core/acquisitionSlot';

function deleteEndpoint(trackId: TrackId) {
  return `DELETE /v1/tracks/${trackId}`;
}

const BULK_DELETE_CONCURRENCY = 4;
const BULK_DELETE_DEADLINE_MS = 60_000;

interface DeleteTrackFailure {
  trackId: TrackId;
  error: unknown;
}

interface DeleteTracksResult {
  deleted: number;
  requested: number;
  failures: readonly DeleteTrackFailure[];
  skipped: number;
  cancelled: boolean;
}

type OnDeleted = (trackId: TrackId) => void;
type OnFailed = (index: number, failure: DeleteTrackFailure) => void;
type BatchRun = () => boolean;
interface Outcome {
  sent: number;
  failures: readonly DeleteTrackFailure[];
}
interface RunHandle {
  stopped: () => boolean;
  inStartingSession: () => boolean;
  finish: () => void;
}
type RemoveTrack = (trackId: TrackId) => Promise<void>;

function deleteOne(port: LibraryPort, trackId: TrackId): Promise<void> {
  return port.deleteTrack(trackId);
}

interface BulkItem {
  trackId: TrackId;
  index: number;
}
type BulkWorker = (item: BulkItem) => Promise<void>;

async function attemptDelete(remove: RemoveTrack, item: BulkItem) {
  try {
    await remove(item.trackId);
  } catch (error) {
    if (!isTrackGoneAfterDelete(error)) return { trackId: item.trackId, error };
  }
  return undefined;
}

function bulkWorker(remove: RemoveTrack, onDeleted: OnDeleted, onFailed: OnFailed) {
  return async (item: BulkItem): Promise<void> => {
    const failure = await attemptDelete(remove, item);
    if (failure) onFailed(item.index, failure);
    else onDeleted(item.trackId);
  };
}

async function deleteInBatches(items: readonly BulkItem[], proceed: BatchRun, worker: BulkWorker) {
  const { succeeded, failed } = await runBounded(items, BULK_DELETE_CONCURRENCY, worker, proceed);
  return succeeded.length + failed.length;
}

interface CleanupState {
  failed: boolean;
  warn: LibraryWarn;
}
function guardCleanup(state: CleanupState, trackId: TrackId, step: () => void): void {
  try {
    step();
  } catch (error) {
    state.failed = true;
    state.warn('[library] delete cleanup failed', { trackId, ...failureLogFields(error) });
  }
}

interface Caches {
  queryClient: QueryClient;
  trackCache: TrackCache;
}

function cleanupTrack(
  caches: Caches,
  acquisition: LibraryAcquisition,
  pinned: PinnedStore,
  state: CleanupState,
  trackId: TrackId,
): void {
  guardCleanup(state, trackId, () => forgetTrack(caches, acquisition, trackId));
  guardCleanup(state, trackId, () => pinned.getState().unpin(trackId));
}

function removeTrackEverywhere(
  caches: Caches,
  acquisition: LibraryAcquisition,
  pinned: PinnedStore,
  handle: RunHandle,
  state: CleanupState,
): OnDeleted {
  return (trackId) => {
    if (!handle.inStartingSession()) return;
    cleanupTrack(caches, acquisition, pinned, state, trackId);
  };
}

function resyncTrackCaches(queryClient: QueryClient): void {
  refetchWithoutEvent(
    queryClient,
    Object.values(TRACK_CACHE_FAMILIES).map(({ prefix }) => prefix),
  );
}

function summarizeRun(
  ids: readonly TrackId[],
  outcome: Outcome,
  cancelled: boolean,
): DeleteTracksResult {
  return {
    deleted: outcome.sent - outcome.failures.length,
    requested: ids.length,
    failures: outcome.failures,
    skipped: ids.length - outcome.sent,
    cancelled,
  };
}

interface TimedRun {
  run: BatchRun;
  done: () => void;
}

function openTimedRun(handle: RunHandle): TimedRun {
  let expired = false;
  const timer = setTimeout(() => (expired = true), BULK_DELETE_DEADLINE_MS);
  function stopped(): boolean {
    return handle.stopped() || !handle.inStartingSession();
  }
  function done(): void {
    clearTimeout(timer);
    handle.finish();
  }
  return { run: () => !stopped() && !expired, done };
}

async function runBulkDelete(
  caches: Caches,
  acquisition: LibraryAcquisition,
  pinned: PinnedStore,
  handle: RunHandle,
  trackIds: readonly TrackId[],
  port: LibraryPort,
): Promise<DeleteTracksResult> {
  const { run, done } = openTimedRun(handle);
  const cleanup: CleanupState = { failed: false, warn: port.warn };
  const onDeleted = removeTrackEverywhere(caches, acquisition, pinned, handle, cleanup);
  const failures: DeleteTrackFailure[] = [];
  const items = trackIds.map((trackId, index) => ({ trackId, index }));
  function onFailed(index: number, failure: DeleteTrackFailure): void {
    failures[index] = failure;
  }
  const worker = bulkWorker((id) => deleteOne(port, id), onDeleted, onFailed);
  const sent = await deleteInBatches(items, run, worker).finally(done);
  if (cleanup.failed && handle.inStartingSession()) {
    resyncTrackCaches(caches.queryClient);
  }
  return summarizeRun(trackIds, { sent, failures: failures.filter(Boolean) }, handle.stopped());
}

function createRunHandle(session: SessionLifecycle, stops: Set<() => void>): RunHandle {
  let stopped = false;
  const epoch = session.currentSessionEpoch();
  function stop(): void {
    stopped = true;
  }
  stops.add(stop);
  function inStartingSession(): boolean {
    return session.isSameSession(epoch);
  }
  return { stopped: () => stopped, inStartingSession, finish: () => stops.delete(stop) };
}

function useUnmountStop(session: SessionLifecycle): () => RunHandle {
  const [stops] = useState(() => new Set<() => void>());
  useEffect(() => {
    return () => stops.forEach((stop) => stop());
  }, [stops]);
  return () => createRunHandle(session, stops);
}

function logBulkFailure(warn: LibraryWarn) {
  return ({ trackId, error }: DeleteTrackFailure): void =>
    logTrackMutationFailure(warn, 'delete track', deleteEndpoint, trackId, error);
}

function dominantFailure(failures: readonly DeleteTrackFailure[]): LibraryFailure {
  const kinds = failures.map(({ error }) => apiFailureClassOf(error));
  return kinds.includes('auth') ? 'auth' : (kinds[0] ?? 'unknown');
}

function bulkFailureMessage(
  requested: number,
  deleted: number,
  failures: readonly DeleteTrackFailure[],
) {
  const tail = failureTail(dominantFailure(failures));
  return `${requested - deleted} of ${requested} tracks could not be removed. ${tail}`;
}

function bulkFailureAlert({ requested, deleted, failures }: DeleteTracksResult): FailureAlert {
  return {
    surface: 'library.delete_tracks',
    title: 'Delete failed',
    message: bulkFailureMessage(requested, deleted, failures),
  };
}

function reportBulkOutcome(port: LibraryPort, run: DeleteTracksResult) {
  const { deleted, requested, failures, cancelled } = run;
  failures.forEach(logBulkFailure(port.warn));
  if (cancelled || deleted === requested) return;
  port.showFailure(bulkFailureAlert(run));
}

const KEYS_A_FAILED_RUN_LEAVES_UNKNOWN = [
  libraryKeys.tracksPrefix,
  libraryKeys.albumsPrefix,
  libraryKeys.artistsPrefix,
  libraryKeys.summary,
  libraryKeys.lookupPrefix,
];

const LOGGED_TRACK_IDS = 20;
function logBulkRunFailure(warn: LibraryWarn, error: unknown, trackIds: readonly TrackId[]): void {
  warn('[library] bulk delete failed', {
    requested: trackIds.length,
    trackIds: trackIds.slice(0, LOGGED_TRACK_IDS),
    ...failureLogFields(error),
  });
}

function recoverFailedBulkRun(queryClient: QueryClient, port: LibraryPort) {
  return (error: Error, trackIds: readonly TrackId[]): void => {
    refetchWithoutEvent(queryClient, KEYS_A_FAILED_RUN_LEAVES_UNKNOWN);
    logBulkRunFailure(port.warn, error, trackIds);
    port.showFailure(deleteFailedAlert('library.delete_tracks', BULK_RUN_FAILED, error));
  };
}

const BULK_RUN_FAILED = 'Could not remove these tracks.';
const TRACK_DELETE_FAILED = 'Could not remove the track.';

function deleteFailedAlert(surface: string, lead: string, error: unknown): FailureAlert {
  return libraryFailureAlert(surface, 'Delete failed', lead, apiFailureClassOf(error));
}

export function useDeleteTracks() {
  const queryClient = useQueryClient();
  const trackCache = useTrackCache();
  const session = useSessionLifecycle();
  const startRun = useUnmountStop(session);
  const port = useLibraryPort();
  const { store: pinned } = useLibraryOfflineSlot();
  const acquisition = useLibraryAcquisition();
  return useAppMutation({
    ...guardedMutationOptions(session, {
      mutationFn: (trackIds: readonly TrackId[]) =>
        runBulkDelete({ queryClient, trackCache }, acquisition, pinned, startRun(), trackIds, port),
      onSuccess: (summary: DeleteTracksResult) => reportBulkOutcome(port, summary),
      onError: recoverFailedBulkRun(queryClient, port),
    }),
    action: 'library.delete_tracks',
  });
}

interface RemovedTrack {
  placements: readonly TrackCachePlacement[];
  status: TrackStatus | undefined;
}

function forgetTrack(
  { queryClient, trackCache }: Caches,
  acquisition: LibraryAcquisition,
  trackId: TrackId,
): void {
  trackCache.removeTrackFromCaches(queryClient, trackId);
  acquisition.removeStatus(trackId);
}

function removeOptimistically(caches: Caches, acquisition: LibraryAcquisition) {
  return (trackId: TrackId): RemovedTrack => {
    const placements = caches.trackCache.captureTrackPlacements(caches.queryClient, trackId);
    const status = acquisition.statusAtCallTime(trackId);
    forgetTrack(caches, acquisition, trackId);
    return { placements, status };
  };
}

function confirmRemoval(pinned: PinnedStore) {
  return (_deleted: unknown, trackId: TrackId): void => {
    pinned.getState().unpin(trackId);
  };
}

function putTrackBack(
  { queryClient, trackCache }: Caches,
  acquisition: LibraryAcquisition,
  trackId: TrackId,
  removed: RemovedTrack,
): void {
  trackCache.restoreTrackPlacements(queryClient, removed.placements);
  if (removed.status) acquisition.patchStatus(trackId, removed.status);
}

function undoFailedRemoval(
  caches: Caches,
  acquisition: LibraryAcquisition,
  pinned: PinnedStore,
  port: LibraryPort,
) {
  return (error: Error, trackId: TrackId, removed: RemovedTrack): void => {
    if (isTrackGoneAfterDelete(error)) return pinned.getState().unpin(trackId);
    logTrackMutationFailure(port.warn, 'delete track', deleteEndpoint, trackId, error);
    putTrackBack(caches, acquisition, trackId, removed);
    port.showFailure(deleteFailedAlert('library.delete_track', TRACK_DELETE_FAILED, error));
  };
}

function deleteTrackOptions(
  session: SessionLifecycle,
  caches: Caches,
  acquisition: LibraryAcquisition,
  pinned: PinnedStore,
  port: LibraryPort,
) {
  return guardedMutationOptions(session, {
    mutationFn: (trackId: TrackId) => deleteOne(port, trackId),
    onMutate: removeOptimistically(caches, acquisition),
    onSuccess: confirmRemoval(pinned),
    onError: undoFailedRemoval(caches, acquisition, pinned, port),
  });
}

export function useDeleteTrack() {
  const queryClient = useQueryClient();
  const trackCache = useTrackCache();
  const port = useLibraryPort();
  const { store: pinned } = useLibraryOfflineSlot();
  const acquisition = useLibraryAcquisition();
  const session = useSessionLifecycle();
  return useAppMutation({
    ...deleteTrackOptions(session, { queryClient, trackCache }, acquisition, pinned, port),
    action: 'library.delete_track',
    trackIdOf: (trackId: TrackId) => trackId,
  });
}
