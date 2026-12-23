import type { RetryOutcome } from '@features/download/core/retry';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { ApiError } from '@shared/failure';

export interface StreamRequest {
  readonly lastEventId: string;
  readonly signal: AbortSignal;
}

export type StreamOpening =
  | { readonly kind: 'open'; readonly chunks: AsyncIterable<string> }
  | { readonly kind: 'refused'; readonly error: ApiError; readonly waitMs: number };

export interface StreamOpener {
  open(request: StreamRequest): Promise<StreamOpening>;
}

export interface Scheduler {
  after(ms: number, run: () => void): () => void;
}

export interface DownloadLog {
  warn(message: string, ...details: readonly unknown[]): void;
}

export interface AcquisitionPort {
  retry(trackId: string): Promise<RetryOutcome>;
  status(trackId: string): Promise<TrackStatusReport>;
}

export interface LibraryFrame {
  readonly event: string;
  readonly data: Readonly<Record<string, unknown>>;
}

export interface DownloadsState {
  readonly items: readonly ShownDownload[];
  readonly interrupted: boolean;
}

export interface DownloadsService {
  readonly getState: () => DownloadsState;
  readonly subscribe: (listener: () => void) => () => void;
  connect(): () => void;
  retry(trackId: string): Promise<RetryOutcome>;
}
