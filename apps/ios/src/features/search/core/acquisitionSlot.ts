import type { TrackId, TrackStatus } from '@shared/catalog';
import type { AppMutationOptions } from '@shared/query';

export type RetryEntryPoint = 'detail' | 'album_row' | 'artist_row';

export interface RetryFailure {
  message: string;
  retryable: boolean;
}

export interface RetryOptions {
  action: string;
  entryPoint: RetryEntryPoint;
  onMutate: (trackId: TrackId) => Record<string, never>;
  onError: (failure: RetryFailure, trackId: TrackId) => void;
}

interface EpochStamp {
  epoch: number;
}

export type RetryEpochContext = Record<string, never> & EpochStamp;

export interface RetryMutateOptions {
  onSettled?: () => void;
}

export interface RetryRun {
  mutate: (trackId: TrackId, options?: RetryMutateOptions) => void;
  isPending: boolean;
}

export interface DownloadMeta {
  title: string;
  artist: string;
  artworkUrl: string | null;
}

export interface DetailAcquisition {
  subscribeStatuses: (listener: () => void) => () => void;
  retryMutation: (
    options: RetryOptions,
  ) => AppMutationOptions<void, Error, TrackId, RetryEpochContext>;
  statusAtCallTime: (trackId: TrackId | null) => TrackStatus | undefined;
  trackIdAtCallTime: (identity: string | null) => TrackId | undefined;
  patchStatus: (trackId: TrackId, status: TrackStatus, source?: 'optimistic' | 'response') => void;
  adoptResponseStatus: (trackId: TrackId, status: TrackStatus) => TrackStatus;
  removeStatus: (trackId: TrackId) => void;
  linkIdentity: (identity: string | null, trackId: TrackId) => void;
  rememberDownloadMeta: (trackId: TrackId, meta: DownloadMeta) => void;
  recordFailureShownOnce: (trackId: TrackId, message: string) => void;
  recordRetryTapped: (trackId: TrackId, entryPoint: RetryEntryPoint) => void;
}
