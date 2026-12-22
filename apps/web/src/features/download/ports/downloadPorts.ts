import type { LifecycleState } from '@features/download/core/lifecycle';
import type { RetryOutcome } from '@features/download/core/retry';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { StreamState } from '@features/download/core/stream';

export interface StreamRequest {
  readonly lastEventId: string;
  readonly signal: AbortSignal;
}

export type StreamOpening =
  | { readonly kind: 'open'; readonly chunks: AsyncIterable<string> }
  | { readonly kind: 'refused'; readonly status: number; readonly retryAfter: string | null };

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

export interface DownloadsState {
  readonly lifecycle: LifecycleState;
  readonly reasons: Readonly<Record<string, string>>;
  readonly stream: StreamState;
}

export interface DownloadsService {
  readonly getState: () => DownloadsState;
  readonly subscribe: (listener: () => void) => () => void;
  connect(): () => void;
  retry(trackId: string): Promise<RetryOutcome>;
}
