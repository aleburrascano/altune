import {
  downloadPhaseLabelOf,
  retryAcquisitionMutation,
  type Acquisition,
  type AcquisitionPort,
} from '@features/acquisition';
import type { LibraryAcquisition } from '@features/library';
import type { SessionLifecycle } from '@shared/session';

export function libraryAcquisition(
  acquisition: Acquisition,
  port: AcquisitionPort,
  session: SessionLifecycle,
): LibraryAcquisition {
  function statuses() {
    return acquisition.trackStatus.getState();
  }
  return {
    retryMutation: (options) =>
      retryAcquisitionMutation(session, port, acquisition.telemetry, {
        action: options.action,
        entryPoint: options.entryPoint,
        mutationKey: options.mutationKey,
        onMutate: options.onMutate,
        onError: (failure, trackId, context) => options.onError(failure, trackId, context),
      }),
    subscribeDownloads: (listener) => acquisition.downloads.subscribe(() => listener()),
    downloadLabelOf: (trackId) =>
      downloadPhaseLabelOf(acquisition.downloads.getState().entries[trackId]?.phase),
    statusAtCallTime: (trackId) => statuses().statusOf(trackId),
    patchStatus: (trackId, status) => statuses().patch(trackId, status),
    removeStatus: (trackId) => statuses().remove(trackId),
    recordFailureShownOnce: acquisition.telemetry.failureShownOnce,
    recordRetryTapped: acquisition.telemetry.retryTapped,
    recordRetrySkipped: acquisition.telemetry.retrySkipped,
  };
}
