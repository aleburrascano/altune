import type { RetryOutcome } from '@features/download/core/retry';
import { refusedAt } from '@features/download/core/retry';
import type { AcquisitionPort, DownloadLog } from '@features/download/ports/downloadPorts';
import type { DownloadsStore } from '@features/download/shell/downloadsStore';

export interface RetriesDeps {
  readonly store: DownloadsStore;
  readonly acquisition: AcquisitionPort;
  readonly now: () => number;
  readonly log: DownloadLog;
  readonly isOver: () => boolean;
  readonly onAccepted: () => void;
}

export interface Retries {
  readonly retry: (trackId: string) => Promise<RetryOutcome>;
}

export function createRetries(deps: RetriesDeps): Retries {
  const { store, acquisition, now, log, isOver, onAccepted } = deps;
  const waiting = new Map<string, Promise<RetryOutcome>>();

  async function ask(trackId: string): Promise<RetryOutcome> {
    try {
      return await acquisition.retry(trackId, isOver);
    } catch (error) {
      if (!isOver()) log.warn(`[download] retrying track ${trackId} broke`, error);
      return { kind: 'refused', refusal: 'unknown' };
    }
  }

  async function send(trackId: string): Promise<RetryOutcome> {
    const outcome = await ask(trackId);
    waiting.delete(trackId);
    if (isOver()) return outcome;
    if (outcome.kind === 'started') {
      store.send({ type: 'retried', trackId });
      onAccepted();
    } else {
      const refusal = refusedAt(outcome.refusal, now());
      store.send({ type: 'retryRefused', trackId, refusal });
    }
    return outcome;
  }

  return {
    retry: async (trackId) => {
      const running = waiting.get(trackId);
      if (running !== undefined) return running;
      store.send({ type: 'retrySent', trackId });
      const sent = send(trackId);
      waiting.set(trackId, sent);
      return sent;
    },
  };
}
