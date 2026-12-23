import type { RetryOutcome } from '@features/download/core/retry';
import type { DownloadsState } from '@features/download/core/shownDownloads';

export interface DownloadsService {
  readonly getState: () => DownloadsState;
  readonly subscribe: (listener: () => void) => () => void;
  connect(): () => void;
  retry(trackId: string): Promise<RetryOutcome>;
  dismiss(trackId: string): void;
  clearFailed(): void;
}
