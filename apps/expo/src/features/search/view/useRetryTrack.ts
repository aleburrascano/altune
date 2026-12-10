import type { TrackId } from '@shared/catalog';
import { useAppMutation } from '@shared/query';
import type {
  RetryEntryPoint,
  RetryFailure,
  RetryMutateOptions,
  RetryRun,
} from '@features/search/core/acquisitionSlot';
import { failedStatus } from '@features/search/core/failedStatus';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { useDetailAcquisition, useDetailPort } from '@features/search/view/detail/Provider';

export type RetryTrack = RetryRun;

function useRetryMutation(entryPoint: RetryEntryPoint): RetryRun {
  const port = useDetailPort();
  const acquisition = useDetailAcquisition();
  function markPending(trackId: TrackId): Record<string, never> {
    acquisition.patchStatus(
      trackId,
      { acquisitionStatus: 'pending', failureMessage: null },
      'optimistic',
    );
    return {};
  }
  function markFailed(failure: RetryFailure, trackId: TrackId): void {
    warnRetryFailed(port, failure, trackId);
    acquisition.patchStatus(trackId, failedStatus(failure.message, failure.retryable));
  }
  const mutation = useAppMutation(
    acquisition.retryMutation({
      action: 'search.detail.retry',
      entryPoint,
      onMutate: markPending,
      onError: markFailed,
    }),
  );
  return {
    mutate: (trackId, mutateOptions) => mutation.mutate(trackId, mutateOptions),
    isPending: mutation.isPending,
  };
}

function warnRetryFailed(port: DetailPort, failure: RetryFailure, trackId: TrackId): void {
  port.warn('[detail] retry track failed', { trackId, error: failure.message });
}

export function useRetryTrack(entryPoint: RetryEntryPoint): RetryTrack {
  const acquisition = useDetailAcquisition();
  const mutation = useRetryMutation(entryPoint);
  function mutate(trackId: TrackId, options?: RetryMutateOptions): void {
    acquisition.recordRetryTapped(trackId, entryPoint);
    mutation.mutate(trackId, options);
  }
  return { mutate, isPending: mutation.isPending };
}
