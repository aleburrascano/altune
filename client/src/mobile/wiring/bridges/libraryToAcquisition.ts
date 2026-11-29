import {
  useDownloadPhaseLabel,
  useRetryAcquisition,
  type Acquisition,
} from '@features/acquisition';
import type { LibraryAcquisition, LibraryRetryOptions } from '@features/library';

function useLibraryRetry<TContext extends object>(options: LibraryRetryOptions<TContext>) {
  return useRetryAcquisition({
    action: options.action,
    entryPoint: options.entryPoint,
    mutationKey: options.mutationKey,
    onMutate: options.onMutate,
    onError: (failure, trackId, context) => options.onError(failure, trackId, context),
  });
}

export function libraryAcquisition(acquisition: Acquisition): LibraryAcquisition {
  function statuses() {
    return acquisition.trackStatus.getState();
  }
  return {
    useRetry: useLibraryRetry,
    useDownloadPhaseLabel,
    statusAtCallTime: (trackId) => statuses().statusOf(trackId),
    patchStatus: (trackId, status) => statuses().patch(trackId, status),
    removeStatus: (trackId) => statuses().remove(trackId),
    recordFailureShownOnce: acquisition.telemetry.failureShownOnce,
    recordRetryTapped: acquisition.telemetry.retryTapped,
    recordRetrySkipped: acquisition.telemetry.retrySkipped,
  };
}
