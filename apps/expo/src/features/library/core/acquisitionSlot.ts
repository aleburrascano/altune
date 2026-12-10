import type { MutationKey } from '@tanstack/react-query';

import type { TrackId, TrackStatus } from '@shared/catalog';
import type { AppMutationOptions } from '@shared/query';
import type { LibraryFailure } from '@features/library/core/errors';

export type RetryEntryPoint = 'library_row' | 'playlist' | 'featuring';

export type RetrySkipReason = 'already_running' | 'unsafe_id';

export interface RetryFailure {
  kind: LibraryFailure;
  message: string;
  status?: number;
  code?: string;
  correlationId?: string;
}

export interface RetryOptions<TContext extends object> {
  action: string;
  entryPoint: RetryEntryPoint | undefined;
  mutationKey: MutationKey;
  onMutate: (trackId: TrackId) => TContext;
  onError: (failure: RetryFailure, trackId: TrackId, context: TContext) => void;
}

interface RetryEpoch {
  epoch: number;
}

export interface LibraryAcquisition {
  retryMutation: <TContext extends object>(
    options: RetryOptions<TContext>,
  ) => AppMutationOptions<void, Error, TrackId, TContext & RetryEpoch>;
  subscribeDownloads: (listener: () => void) => () => void;
  downloadLabelOf: (trackId: TrackId) => string | undefined;
  statusAtCallTime: (trackId: TrackId) => TrackStatus | undefined;
  patchStatus: (trackId: TrackId, status: TrackStatus) => void;
  removeStatus: (trackId: TrackId) => void;
  recordFailureShownOnce: (trackId: TrackId, message: string) => void;
  recordRetryTapped: (trackId: TrackId, entryPoint: RetryEntryPoint | undefined) => void;
  recordRetrySkipped: (
    trackId: TrackId,
    entryPoint: RetryEntryPoint | undefined,
    reason: RetrySkipReason,
  ) => void;
}
