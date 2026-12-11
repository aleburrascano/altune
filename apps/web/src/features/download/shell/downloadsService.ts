import type { ServerFrame } from '@features/download/core/frames';
import type { RetryOutcome } from '@features/download/core/retry';
import { signalOf } from '@features/download/core/signals';
import type {
  AcquisitionPort,
  DownloadsService,
  Scheduler,
  StreamOpener,
} from '@features/download/ports/downloadPorts';
import { createDownloadsStore } from '@features/download/shell/downloadsStore';
import { startEventStream } from '@features/download/shell/eventStream';
import { warn } from '@shared/log';

const LIBRARY_REFRESH_DELAY_MS = 300;

export interface DownloadsServiceDeps {
  readonly opener: StreamOpener;
  readonly scheduler: Scheduler;
  readonly acquisition: AcquisitionPort;
  readonly random: () => number;
  readonly now: () => number;
  readonly onLibraryChanged: () => void;
}

export function createDownloadsService(deps: DownloadsServiceDeps): DownloadsService {
  const store = createDownloadsStore(deps.scheduler);
  const retrying = new Map<string, Promise<RetryOutcome>>();
  let cancelRefresh: (() => void) | null = null;

  function refreshLibrary(): void {
    if (cancelRefresh !== null) return;
    cancelRefresh = deps.scheduler.after(LIBRARY_REFRESH_DELAY_MS, () => {
      cancelRefresh = null;
      try {
        deps.onLibraryChanged();
      } catch (error) {
        warn('[download] refreshing the library failed', error);
      }
    });
  }

  function handle(frame: ServerFrame): void {
    const signal = signalOf(frame);
    if (!signal.recognised) warn(`[download] ignored an unknown ${frame.event} frame`, frame.id);
    if (signal.lifecycle !== null) store.send(signal.lifecycle);
    if (signal.libraryChanged) refreshLibrary();
  }

  function connect(): () => void {
    const stopStream = startEventStream({
      opener: deps.opener,
      scheduler: deps.scheduler,
      random: deps.random,
      now: deps.now,
      onFrame: handle,
      onState: (state) => {
        store.setStream(state);
      },
    });
    return () => {
      stopStream();
      cancelRefresh?.();
      cancelRefresh = null;
      store.reset();
    };
  }

  async function sendRetry(trackId: string): Promise<RetryOutcome> {
    try {
      const outcome = await deps.acquisition.retry(trackId);
      store.send({ type: outcome.kind === 'started' ? 'retried' : 'retryRefused', trackId });
      if (outcome.kind === 'started') refreshLibrary();
      return outcome;
    } finally {
      retrying.delete(trackId);
    }
  }

  function retry(trackId: string): Promise<RetryOutcome> {
    const running = retrying.get(trackId);
    if (running !== undefined) return running;
    const next = sendRetry(trackId);
    retrying.set(trackId, next);
    return next;
  }

  return {
    getState: () => store.getState(),
    subscribe: (listener) => store.subscribe(listener),
    connect,
    retry,
  };
}
