import { useQueryClient, type QueryClient, type UseMutationResult } from '@tanstack/react-query';
import { useRef } from 'react';

import { correlationIdOf, describeError, isRetryable } from '@shared/failure';
import { nowIso } from '@shared/timing';
import {
  type CreateTrackRequest,
  type DiscoveryResult,
  type TrackId,
  type TrackResponse,
  type WireTrackStatus,
  acquisitionOf,
  isFailed,
  isPending,
  isReady,
  toFailed,
  toReady,
  toTrackStatus,
} from '@shared/catalog';
import { useTrackCache, type TrackCache } from '@shared/events';
import { useAppMutation } from '@shared/query';
import { guardedMutationOptions, useSessionLifecycle } from '@shared/session';
import { useTelemetry, type Telemetry } from '@shared/telemetry';
import {
  type SaveFailure,
  optimisticTrack,
  optimisticTrackId,
  ownedRetryTrackId,
  saveControlInteractive,
  saveControlState,
  type SaveInput,
  type SaveState,
  toSaveInput,
} from '@features/search/core/saveTrack';
import { useDetailHandoff } from '@features/search/view/detail/useHandoff';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { useDetailAcquisition, useDetailPort } from '@features/search/view/detail/Provider';
import type { DetailAcquisition } from '@features/search/core/acquisitionSlot';
import { failedTrackStatus } from '@features/search/core/failedStatus';
import type { OwnedTrack } from '@features/search/core/ownedTrack';
import { useRetryTrack, type RetryTrack } from '@features/search/view/useRetryTrack';

interface SaveContext {
  optimisticId: TrackId;
  identity: string;
}

type SaveMutation = UseMutationResult<TrackResponse, Error, SaveInput, SaveContext>;

export interface SaveTrack {
  mutate: SaveMutation['mutate'];
  mutateAsync: SaveMutation['mutateAsync'];
  isPending: boolean;
  failure: SaveFailure | null;
}

const SAVE_ACTION = 'save this track';
const REMEMBERED_FAILURE_TITLE = "Couldn't save this track";

function saveFailure(error: Error | null, input: SaveInput | undefined): SaveFailure | null {
  if (error === null) return null;
  const failure: SaveFailure = {
    copy: describeError(error, SAVE_ACTION),
    isRetryable: isRetryable(error),
  };
  return input === undefined ? failure : { ...failure, trackId: optimisticTrackId(input) };
}

type Handoff = ReturnType<typeof useDetailHandoff>;

function sendSave(
  port: DetailPort,
  acquisition: DetailAcquisition,
  input: SaveInput,
): Promise<TrackResponse> {
  return port.createTrack(input.body).then((saved) => {
    acquisition.rememberDownloadMeta(saved.id, {
      title: saved.title,
      artist: saved.artist,
      artworkUrl: saved.artwork_url,
    });
    return saved;
  });
}

function markOptimistic(
  acquisition: DetailAcquisition,
  placeholder: TrackResponse,
  identity: string,
): void {
  acquisition.patchStatus(
    placeholder.id,
    { acquisitionStatus: 'pending', failureMessage: null },
    'optimistic',
  );
  acquisition.linkIdentity(identity, placeholder.id);
}

function placeOptimistic(
  queryClient: QueryClient,
  trackCache: TrackCache,
  acquisition: DetailAcquisition,
  input: SaveInput,
): SaveContext {
  const placeholder = optimisticTrack(input, nowIso());
  trackCache.upsertTrackInCaches(queryClient, placeholder);
  markOptimistic(acquisition, placeholder, input.identityKey);
  return { optimisticId: placeholder.id, identity: input.identityKey };
}

function libraryAddPayload(body: CreateTrackRequest, handoff: Handoff) {
  const signature = handoff?.tapped.result_signature;
  return {
    title: body.title,
    artist: body.artist,
    album: body.album,
    year: body.year,
    ...(signature != null && { result_signature: signature }),
  };
}

function recordLibraryAdd(
  { enqueueCritical }: Pick<Telemetry, 'enqueueCritical'>,
  body: CreateTrackRequest,
  handoff: Handoff,
): void {
  void enqueueCritical({
    type: 'library_add',
    search_id: handoff?.searchId ?? undefined,
    payload: libraryAddPayload(body, handoff),
  });
}

function withStatus(saved: TrackResponse, status: WireTrackStatus): TrackResponse {
  if (isPending(status.acquisitionStatus)) return saved;
  if (isReady(status.acquisitionStatus)) return { ...saved, ...toReady() };
  return { ...saved, ...toFailed(null, status.failureMessage) };
}

function adoptSaved(
  queryClient: QueryClient,
  trackCache: TrackCache,
  acquisition: DetailAcquisition,
  saved: TrackResponse,
  context: SaveContext,
): void {
  const status = acquisition.adoptResponseStatus(saved.id, toTrackStatus(acquisitionOf(saved)));
  trackCache.replaceTrackInCaches(queryClient, context.optimisticId, withStatus(saved, status));
  acquisition.removeStatus(context.optimisticId);
  acquisition.linkIdentity(context.identity, saved.id);
}

function warnSaveFailed(port: DetailPort, error: Error, body: CreateTrackRequest): void {
  port.warn('[detail] save track failed', {
    title: body.title,
    artist: body.artist,
    error: error.message,
    retryable: isRetryable(error),
    corr_id: correlationIdOf(error),
  });
}

function markFailed(acquisition: DetailAcquisition, trackId: TrackId, error: Error): void {
  acquisition.patchStatus(trackId, failedTrackStatus(error), 'response');
}

interface TrackCaches {
  queryClient: QueryClient;
  trackCache: TrackCache;
}

function settleFailed(
  port: DetailPort,
  acquisition: DetailAcquisition,
  caches: TrackCaches,
  error: Error,
  body: CreateTrackRequest,
  context: SaveContext,
): void {
  warnSaveFailed(port, error, body);
  caches.trackCache.removeTrackFromCaches(caches.queryClient, context.optimisticId);
  markFailed(acquisition, context.optimisticId, error);
}

export function useSaveTrack(): SaveTrack {
  const queryClient = useQueryClient();
  const trackCache = useTrackCache();
  const handoff = useDetailHandoff();
  const port = useDetailPort();
  const acquisition = useDetailAcquisition();
  const session = useSessionLifecycle();
  const telemetry = useTelemetry();

  const mutation = useAppMutation({
    ...guardedMutationOptions<TrackResponse, SaveInput, SaveContext>(session, {
      mutationFn: (input) => sendSave(port, acquisition, input),
      onMutate: (input) => placeOptimistic(queryClient, trackCache, acquisition, input),
      onSuccess: (saved, input, context) => {
        adoptSaved(queryClient, trackCache, acquisition, saved, context);
        recordLibraryAdd(telemetry, input.body, handoff);
      },
      onError: (error, input, context) =>
        settleFailed(port, acquisition, { queryClient, trackCache }, error, input.body, context),
    }),
    action: 'search.detail.save_track',
    trackIdOf: optimisticTrackId,
  });

  return {
    mutate: mutation.mutate,
    mutateAsync: mutation.mutateAsync,
    isPending: mutation.isPending,
    failure: saveFailure(mutation.error, mutation.variables),
  };
}

export interface TrackSave {
  state: SaveState;
  failure: SaveFailure | null;
  onSave: () => void;
}

function failureState(failure: SaveFailure): Exclude<SaveState, 'disabled'> {
  return failure.isRetryable ? 'failed' : 'rejected';
}

function rememberedFailure(owned: OwnedTrack | null): SaveFailure | null {
  if (!isFailed(owned?.acquisitionStatus) || owned.failureMessage === null) {
    return null;
  }
  return {
    copy: { title: REMEMBERED_FAILURE_TITLE, body: owned.failureMessage },
    isRetryable: owned.retryable,
  };
}

interface SaveProgress {
  failure: SaveFailure | null;
  isPending: boolean;
}

function deriveState(save: SaveProgress, owned: OwnedTrack | null): SaveState {
  if (save.failure !== null) return failureState(save.failure);
  if (save.isPending) return 'saving';
  const remembered = rememberedFailure(owned);
  if (remembered !== null) return failureState(remembered);
  return saveControlState(owned);
}

interface SaveDeps {
  owned: OwnedTrack | null;
  track: DiscoveryResult;
  save: SaveTrack;
  retry: RetryTrack;
}

interface Release {
  onSettled: () => void;
}
type Guarded = (action: (release: Release) => void) => void;

function useLatch(): Guarded {
  const held = useRef(false);
  return (action) => {
    if (held.current) return;
    held.current = true;
    try {
      action({ onSettled: () => void (held.current = false) });
    } catch (error) {
      held.current = false;
      throw error;
    }
  };
}

function dispatchSave(deps: SaveDeps, release: Release): void {
  const retryId = ownedRetryTrackId(deps.owned);
  if (retryId !== null) deps.retry.mutate(retryId, release);
  else deps.save.mutate(toSaveInput(deps.track), release);
}

function buildOnSave(state: SaveState, deps: SaveDeps, guarded: Guarded): () => void {
  if (!saveControlInteractive(state)) return () => undefined;
  return () => guarded((release) => dispatchSave(deps, release));
}

export function useTrackSave(track: DiscoveryResult, owned: OwnedTrack | null): TrackSave {
  const guarded = useLatch();
  const save = useSaveTrack();
  const retry = useRetryTrack('detail');
  const canSave = (track.subtitle ?? '').length > 0;
  const state = canSave ? deriveState(save, owned) : 'disabled';
  const failure =
    save.failure ?? (state === 'failed' || state === 'rejected' ? rememberedFailure(owned) : null);
  const onSave = buildOnSave(state, { owned, track, save, retry }, guarded);
  return { state, failure, onSave };
}
