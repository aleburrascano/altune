import { rowOf } from '@features/download/core/lifecycle';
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
  const latest = new Map<string, Promise<RetryOutcome>>();

  async function ask(trackId: string): Promise<RetryOutcome> {
    try {
      return await acquisition.retry(trackId, isOver);
    } catch (error) {
      if (!isOver()) log.warn(`[download] retrying track ${trackId} broke`, error);
      return { kind: 'refused', refusal: 'unknown' };
    }
  }

  function show(trackId: string, outcome: RetryOutcome): void {
    if (outcome.kind === 'started') store.send({ type: 'retried', trackId });
    else {
      const refusal = refusedAt(outcome.refusal, now());
      store.send({ type: 'retryRefused', trackId, refusal });
    }
  }

  async function send(trackId: string, isStillLatest: () => boolean): Promise<RetryOutcome> {
    const outcome = await ask(trackId);
    const isLatest = isStillLatest();
    if (isLatest) latest.delete(trackId);
    if (isOver()) return outcome;
    if (isLatest) show(trackId, outcome);
    if (outcome.kind === 'started') onAccepted();
    return outcome;
  }

  return {
    retry: async (trackId) => {
      const running = latest.get(trackId);
      const hasFailedSince = rowOf(store.getState(), trackId)?.phase === 'failed';
      if (running !== undefined && !hasFailedSince) return running;
      store.send({ type: 'retrySent', trackId });
      const sent: Promise<RetryOutcome> = send(trackId, () => latest.get(trackId) === sent);
      latest.set(trackId, sent);
      return sent;
    },
  };
}
