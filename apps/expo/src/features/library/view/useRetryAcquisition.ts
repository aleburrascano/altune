import { apiFailureClassOf } from '@shared/failure';
import {
  useMutationState,
  useQueryClient,
  type Mutation,
  type MutationCache,
  type MutationFilters,
  type UseMutationResult,
  type QueryClient,
} from '@tanstack/react-query';
import {
  type AcquisitionTransition,
  type TrackId,
  acquisitionOf,
  isPending,
  isSafeId,
  parseTrackId,
  toPending,
} from '@shared/catalog';
import { useAppMutation } from '@shared/query';
import { useTrackCache, type TrackCache } from '@shared/events';
import type { FailureAlert } from '@shared/ui';
import {
  guardedMutationOptions,
  useSessionLifecycle,
  type SessionLifecycle,
} from '@shared/session';
import { useLibraryAcquisition, useLibraryPort } from '@features/library/view/library/Provider';
import type { LibraryPort } from '@features/library/ports/ports';
import {
  trackNotFoundAlert,
  logTrackMutationFailure,
  libraryFailureAlert,
  type LibraryFailure,
  type LibraryWarn,
} from '@features/library/core/errors';
import type {
  LibraryAcquisition,
  RetryEntryPoint,
  RetryFailure,
  RetrySkipReason,
} from '@features/library/core/acquisitionSlot';
import { trackMutationKeys, type TrackMutationKey } from '@features/library/core/queryKeys';

export type TrackMutation<TData, TContext> = Omit<
  UseMutationResult<TData, Error, TrackId, TContext>,
  'mutate' | 'mutateAsync'
> & {
  mutate: (trackId: TrackId) => void;
  isInFlight: (trackId: TrackId) => boolean;
};

function pendingRunsOf(mutationKey: TrackMutationKey): MutationFilters {
  return { mutationKey, status: 'pending' };
}

function runTrackId(run: Mutation): TrackId | null {
  const { variables } = run.state;
  if (typeof variables !== 'string') return null;
  const parsed = parseTrackId(variables);
  return parsed.ok ? parsed.value : null;
}

function hasPendingRun(
  cache: MutationCache,
  mutationKey: TrackMutationKey,
  trackId: TrackId,
): boolean {
  return cache.findAll(pendingRunsOf(mutationKey)).some((run) => runTrackId(run) === trackId);
}

function useMutateUnlessPending(
  mutationKey: TrackMutationKey,
  mutate: (trackId: TrackId) => void,
): (trackId: TrackId) => void {
  const mutationCache = useQueryClient().getMutationCache();
  return (trackId) => {
    if (!hasPendingRun(mutationCache, mutationKey, trackId)) mutate(trackId);
  };
}

function useIsInFlight(mutationKey: TrackMutationKey): (trackId: TrackId) => boolean {
  const pendingIds = useMutationState({
    filters: pendingRunsOf(mutationKey),
    select: runTrackId,
  });
  const inFlight = new Set<TrackId | null>(pendingIds);
  return (trackId) => inFlight.has(trackId);
}

function useOneRunPerTrack<TData, TContext>(
  mutation: UseMutationResult<TData, Error, TrackId, TContext>,
  mutationKey: TrackMutationKey,
): TrackMutation<TData, TContext> {
  const { mutate, ...run } = mutation;
  const mutateOnce = useMutateUnlessPending(mutationKey, mutate);
  const isInFlight = useIsInFlight(mutationKey);
  return { ...run, mutate: mutateOnce, isInFlight };
}

interface ReacquireContext {
  epoch: number;
}

function reacquireEndpoint(trackId: TrackId) {
  return `POST /v1/tracks/${trackId}/reacquire`;
}

const REACQUIRE_FAILED = 'Could not start a re-acquisition. Your current audio is unchanged.';

interface Caches {
  queryClient: QueryClient;
  trackCache: TrackCache;
}

function markReacquirePending({ queryClient, trackCache }: Caches) {
  return (_started: unknown, trackId: TrackId): void => {
    trackCache.patchTrackInCaches(queryClient, trackId, toPending());
  };
}

function forgetMissingTrack(
  { queryClient, trackCache }: Caches,
  acquisition: LibraryAcquisition,
  port: LibraryPort,
  trackId: TrackId,
): void {
  trackCache.removeTrackFromCaches(queryClient, trackId);
  acquisition.removeStatus(trackId);
  port.showFailure(trackNotFoundAlert(trackId));
}

function reacquireFailedAlert(failure: LibraryFailure): FailureAlert {
  return libraryFailureAlert('library.reacquire', 'Re-acquire failed', REACQUIRE_FAILED, failure);
}

function reportFailedReacquire(caches: Caches, acquisition: LibraryAcquisition, port: LibraryPort) {
  return (error: Error, trackId: TrackId): void => {
    const failure = apiFailureClassOf(error);
    if (failure === 'not-found') return forgetMissingTrack(caches, acquisition, port, trackId);
    logTrackMutationFailure(port.warn, 're-acquire track', reacquireEndpoint, trackId, error);
    port.showFailure(reacquireFailedAlert(failure));
  };
}

function reacquireOptions(
  session: SessionLifecycle,
  caches: Caches,
  acquisition: LibraryAcquisition,
  port: LibraryPort,
) {
  return guardedMutationOptions(session, {
    mutationFn: (trackId: TrackId) => port.reacquireTrack(trackId),
    onSuccess: markReacquirePending(caches),
    onError: reportFailedReacquire(caches, acquisition, port),
  });
}

function useReacquireMutation() {
  const queryClient = useQueryClient();
  const trackCache = useTrackCache();
  const port = useLibraryPort();
  const acquisition = useLibraryAcquisition();
  const session = useSessionLifecycle();
  return useAppMutation({
    action: 'library.reacquire',
    trackIdOf: (trackId: TrackId) => trackId,
    mutationKey: trackMutationKeys.reacquire,
    ...reacquireOptions(session, { queryClient, trackCache }, acquisition, port),
  });
}

export function useReacquireTrack(): TrackMutation<void, ReacquireContext> {
  return useOneRunPerTrack(useReacquireMutation(), trackMutationKeys.reacquire);
}

interface PriorAcquisition {
  prior: AcquisitionTransition | undefined;
}
type RetryContext = PriorAcquisition & { epoch: number };
type EntryPoint = RetryEntryPoint | undefined;
type InFlightCheck = (trackId: TrackId) => boolean;
type MutateFn = (trackId: TrackId) => void;

function retryEndpoint(trackId: TrackId) {
  return `POST /v1/tracks/${trackId}/retry`;
}

function markPending({ queryClient, trackCache }: Caches) {
  return (trackId: TrackId): PriorAcquisition => {
    const track = trackCache.getTrackFromCaches(queryClient, trackId);
    trackCache.patchTrackInCaches(queryClient, trackId, toPending());
    return { prior: track ? acquisitionOf(track) : undefined };
  };
}

function isStillPending({ queryClient, trackCache }: Caches, trackId: TrackId): boolean {
  return isPending(trackCache.getTrackFromCaches(queryClient, trackId)?.acquisition_status);
}

function restorePrior(caches: Caches, trackId: TrackId, { prior }: PriorAcquisition) {
  if (prior && isStillPending(caches, trackId)) {
    caches.trackCache.patchTrackInCaches(caches.queryClient, trackId, prior);
  }
}

function logRetryFailure(warn: LibraryWarn, trackId: TrackId, failure: RetryFailure): void {
  const fields: Record<string, unknown> = {
    trackId,
    endpoint: retryEndpoint(trackId).split('?')[0],
    failure: failure.kind,
  };
  if (failure.status !== undefined) fields['status'] = failure.status;
  if (failure.code !== undefined) fields['code'] = failure.code;
  if (failure.correlationId !== undefined) fields['corr_id'] = failure.correlationId;
  warn('[library] retry acquisition failed', fields);
}

function recoverFailedRetry(caches: Caches, acquisition: LibraryAcquisition, port: LibraryPort) {
  return (failure: RetryFailure, trackId: TrackId, context: PriorAcquisition): void => {
    if (failure.kind === 'not-found') return forgetMissingTrack(caches, acquisition, port, trackId);
    logRetryFailure(port.warn, trackId, failure);
    restorePrior(caches, trackId, context);
    port.showFailure(retryFailedAlert(failure.kind));
  };
}

function retryFailedAlert(failure: LibraryFailure): FailureAlert {
  return libraryFailureAlert(
    'library.retry',
    'Retry failed',
    'Could not restart acquisition.',
    failure,
  );
}

function skipReason(trackId: TrackId, isInFlight: InFlightCheck): RetrySkipReason | undefined {
  if (!isSafeId(trackId)) return 'unsafe_id';
  if (isInFlight(trackId)) return 'already_running';
  return undefined;
}

interface GuardedTapArgs {
  acquisition: LibraryAcquisition;
  trackId: TrackId;
  entryPoint: EntryPoint;
  isInFlight: InFlightCheck;
  mutate: MutateFn;
}

function guardedTap({
  acquisition,
  trackId,
  entryPoint,
  isInFlight,
  mutate,
}: GuardedTapArgs): void {
  acquisition.recordRetryTapped(trackId, entryPoint);
  const reason = skipReason(trackId, isInFlight);
  if (reason) return acquisition.recordRetrySkipped(trackId, entryPoint, reason);
  mutate(trackId);
}

function guardedMutate(
  acquisition: LibraryAcquisition,
  entryPoint: EntryPoint,
  run: TrackMutation<void, RetryContext>,
) {
  return (trackId: TrackId) =>
    guardedTap({
      acquisition,
      trackId,
      entryPoint,
      isInFlight: run.isInFlight,
      mutate: run.mutate,
    });
}

function useRetryRun(entryPoint: EntryPoint) {
  const caches: Caches = { queryClient: useQueryClient(), trackCache: useTrackCache() };
  const port = useLibraryPort();
  const acquisition = useLibraryAcquisition();
  const mutation = useAppMutation(
    acquisition.retryMutation({
      action: 'library.retry',
      entryPoint,
      mutationKey: trackMutationKeys.retryAcquisition,
      onMutate: markPending(caches),
      onError: recoverFailedRetry(caches, acquisition, port),
    }),
  );
  return useOneRunPerTrack(mutation, trackMutationKeys.retryAcquisition);
}

export function useRetryAcquisition(
  entryPoint?: RetryEntryPoint,
): TrackMutation<void, RetryContext> {
  const acquisition = useLibraryAcquisition();
  const run = useRetryRun(entryPoint);
  return { ...run, mutate: guardedMutate(acquisition, entryPoint, run) };
}
