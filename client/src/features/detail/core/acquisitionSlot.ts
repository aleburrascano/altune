import type { TrackId, TrackStatus } from '@shared/catalog';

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
  useTrackStatus: (trackId: TrackId | null) => TrackStatus | undefined;
  useTrackIdForIdentity: (identity: string | null) => TrackId | undefined;
  useRetry: (options: RetryOptions) => RetryRun;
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
