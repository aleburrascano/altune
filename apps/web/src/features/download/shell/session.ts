import type { ServerFrame } from '@features/download/core/frames';
import { rowOf, rowsOf } from '@features/download/core/lifecycle';
import type { RetryOutcome } from '@features/download/core/retry';
import { changesLibrary, signalOf } from '@features/download/core/signals';
import type {
  AcquisitionPort,
  DownloadLog,
  LibraryFrame,
  Scheduler,
} from '@features/download/ports/downloadPorts';
import type { AcquisitionReporter } from '@features/download/shell/acquisitionReporter';
import type { DownloadsStore } from '@features/download/shell/downloadsStore';
import type { LibraryRefresh } from '@features/download/shell/libraryRefresh';
import { createRetries } from '@features/download/shell/retries';
import { createStatusChecks } from '@features/download/shell/statusChecks';
import { createStatusRequests } from '@features/download/shell/statusRequests';
import { createTrackChanges } from '@features/download/shell/trackChanges';

export interface SessionDeps {
  readonly acquisition: AcquisitionPort;
  readonly scheduler: Scheduler;
  readonly log: DownloadLog;
  readonly onLibraryFrame: (frame: LibraryFrame) => boolean;
  readonly store: DownloadsStore;
  readonly reporter: AcquisitionReporter;
  readonly refresh: LibraryRefresh;
}

export interface Session {
  readonly frameArrived: (frame: ServerFrame) => void;
  readonly eventsLost: () => void;
  readonly streamDown: () => void;
  readonly streamLive: () => void;
  readonly retry: (trackId: string) => Promise<RetryOutcome>;
  readonly stop: () => void;
}

export function createSession(deps: SessionDeps): Session {
  const { store, refresh, log } = deps;
  let isSignedOut = false;
  const requests = createStatusRequests(deps.acquisition);
  const { status } = requests;
  const changes = createTrackChanges({ ...deps, isOver, status });
  const checks = createStatusChecks({
    ...deps,
    isOver,
    status,
    rows: () => rowsOf(store.getState()).map(([trackId, row]) => ({ trackId, row })),
    onAnswer: ({ trackId, row }, report) => {
      const isStale = rowOf(store.getState(), trackId) !== row;
      if (!isStale && changes.checked(trackId, report)) refresh.ask();
    },
  });
  const retries = createRetries({
    ...deps,
    isOver,
    onAccepted: (trackId) => {
      checks.retryAccepted(trackId);
      refresh.ask();
    },
  });

  function isOver(): boolean {
    return isSignedOut;
  }

  function eventsLost(): void {
    refresh.ask();
    checks.eventsLost();
  }

  function frameArrived(frame: ServerFrame): void {
    const signal = signalOf(frame);
    switch (signal.kind) {
      case 'unknown':
        log.warn(`[download] ignored an unknown ${frame.event} frame`, frame.id);
        return;
      case 'ignored':
        return;
      case 'eventsLost':
        eventsLost();
        return;
      case 'library':
        if (!deps.onLibraryFrame(signal.frame)) refresh.ask();
        return;
      case 'lifecycle':
        changes.live(signal.event);
        if (changesLibrary(signal.event)) refresh.ask();
        return;
    }
  }

  return {
    frameArrived,
    eventsLost,
    streamDown: checks.streamDown,
    streamLive: checks.streamLive,
    retry: retries.retry,
    stop: () => {
      isSignedOut = true;
      checks.stop();
      requests.stop();
    },
  };
}
