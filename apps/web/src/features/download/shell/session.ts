import type { ServerFrame } from '@features/download/core/frames';
import type { RetryOutcome } from '@features/download/core/retry';
import { signalOf } from '@features/download/core/signals';
import type {
  AcquisitionPort,
  DownloadLog,
  LibraryFrame,
} from '@features/download/ports/downloadPorts';
import { createAcquisitionReporter } from '@features/download/shell/acquisitionReporter';
import type { DownloadsStore } from '@features/download/shell/downloadsStore';
import type { LibraryRefresh } from '@features/download/shell/libraryRefresh';
import { createRetries } from '@features/download/shell/retries';
import { createRunningList } from '@features/download/shell/runningList';
import { createStatusChecks } from '@features/download/shell/statusChecks';
import { createStatusRequests } from '@features/download/shell/statusRequests';
import { createTrackChanges } from '@features/download/shell/trackChanges';
import type { Scheduler } from '@shared/lifetime';
import type { Telemetry } from '@shared/telemetry';

interface SessionDeps {
  readonly acquisition: AcquisitionPort;
  readonly scheduler?: Scheduler | undefined;
  readonly now: () => number;
  readonly log: DownloadLog;
  readonly onLibraryFrame: (frame: LibraryFrame) => boolean;
  readonly store: DownloadsStore;
  readonly telemetry: Telemetry;
  readonly refresh: LibraryRefresh;
}

export interface Session {
  readonly frameArrived: (frame: ServerFrame) => void;
  readonly eventsLost: () => void;
  readonly streamDown: () => void;
  readonly streamLive: () => void;
  readonly rowsChanged: () => void;
  readonly retry: (trackId: string) => Promise<RetryOutcome>;
  readonly stop: () => void;
}

export function createSession(deps: SessionDeps): Session {
  const { refresh, log } = deps;
  let isSignedOut = false;
  const requests = createStatusRequests({ ...deps, isOver, nextCheck: () => checks.next() });
  const changes = createTrackChanges({
    ...deps,
    reporter: createAcquisitionReporter({ ...deps, isOver }),
    askFirst: requests.askFirst,
    refreshLibrary,
    onDeleted: (trackId) => {
      running.trackDeleted(trackId);
    },
    onEnding: () => {
      running.trackEnding();
    },
  });
  const running = createRunningList({ ...deps, isOver, onListed: changes.listed });
  const checks = createStatusChecks({
    ...deps,
    refreshLibrary,
    onDue: requests.sendNext,
    onAnswer: changes.checked,
  });
  const retries = createRetries({
    ...deps,
    isOver,
    refreshLibrary,
  });

  function isOver(): boolean {
    return isSignedOut;
  }

  function refreshLibrary(): void {
    if (!isSignedOut) refresh.ask();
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
        checks.eventsLost();
        return;
      case 'library':
        if (!deps.onLibraryFrame(signal.frame)) refreshLibrary();
        return;
      case 'lifecycle':
        changes.live(signal.event);
        return;
    }
  }

  return {
    frameArrived,
    eventsLost: checks.eventsLost,
    streamDown: checks.streamDown,
    streamLive: () => {
      checks.streamLive();
      running.ask();
    },
    rowsChanged: checks.rowsChanged,
    retry: retries.retry,
    stop: () => {
      isSignedOut = true;
      checks.stop();
    },
  };
}
