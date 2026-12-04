import {
  retryAcquisitionMutation,
  type Acquisition,
  type AcquisitionPort,
} from '@features/acquisition';
import type { DetailAcquisition } from '@features/detail';
import type { SessionLifecycle } from '@shared/session';

export function detailAcquisition(
  acquisition: Acquisition,
  port: AcquisitionPort,
  session: SessionLifecycle,
): DetailAcquisition {
  function statuses() {
    return acquisition.trackStatus.getState();
  }
  return {
    subscribeStatuses: (listener) => acquisition.trackStatus.subscribe(() => listener()),
    retryMutation: (options) =>
      retryAcquisitionMutation(session, port, acquisition.telemetry, {
        action: options.action,
        entryPoint: options.entryPoint,
        onMutate: options.onMutate,
        onError: (failure, trackId) => options.onError(failure, trackId),
      }),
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
