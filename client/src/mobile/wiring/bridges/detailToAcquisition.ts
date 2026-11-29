import {
  useRetryAcquisition,
  useTrackIdForIdentity,
  useTrackStatus,
  type Acquisition,
} from '@features/acquisition';
import type { DetailAcquisition, DetailRetryOptions, DetailRetryRun } from '@features/detail';

function useDetailRetry(options: DetailRetryOptions): DetailRetryRun {
  const mutation = useRetryAcquisition({
    action: options.action,
    entryPoint: options.entryPoint,
    onMutate: options.onMutate,
    onError: (failure, trackId) => options.onError(failure, trackId),
  });
  return {
    mutate: (trackId, mutateOptions) => mutation.mutate(trackId, mutateOptions),
    isPending: mutation.isPending,
  };
}

export function detailAcquisition(acquisition: Acquisition): DetailAcquisition {
  function statuses() {
    return acquisition.trackStatus.getState();
  }
  return {
    useTrackStatus,
    useTrackIdForIdentity,
    useRetry: useDetailRetry,
    statusAtCallTime: (trackId) => statuses().statusOf(trackId),
    trackIdAtCallTime: (identity) => statuses().trackIdOf(identity),
    patchStatus: (trackId, status, source) => statuses().patch(trackId, status, source),
    adoptResponseStatus: (trackId, status) => statuses().adopt(trackId, status),
    removeStatus: (trackId) => statuses().remove(trackId),
    linkIdentity: (identity, trackId) => statuses().link(identity, trackId),
    rememberDownloadMeta: (trackId, meta) =>
      acquisition.downloads.getState().rememberMeta(trackId, meta),
    recordFailureShownOnce: acquisition.telemetry.failureShownOnce,
    recordRetryTapped: acquisition.telemetry.retryTapped,
  };
}
