import type { DownloadsService } from '@features/download/core/downloadsService';
import type {
  AcquisitionPort,
  DownloadLog,
  LibraryFrame,
  Scheduler,
  StreamOpener,
} from '@features/download/ports/downloadPorts';
import { createAcquisitionReporter } from '@features/download/shell/acquisitionReporter';
import { createCutOff } from '@features/download/shell/cutOff';
import { createDownloadsStore } from '@features/download/shell/downloadsStore';
import { startEventStream } from '@features/download/shell/eventStream';
import { createLibraryRefresh } from '@features/download/shell/libraryRefresh';
import type { Session } from '@features/download/shell/session';
import { createSession } from '@features/download/shell/session';
import type { Telemetry } from '@shared/telemetry';

export interface DownloadsServiceDeps {
  readonly opener: StreamOpener;
  readonly scheduler: Scheduler;
  readonly acquisition: AcquisitionPort;
  readonly random: () => number;
  readonly onLibraryChanged: () => void;
  readonly onLibraryFrame: (frame: LibraryFrame) => boolean;
  readonly telemetry: Telemetry;
  readonly log: DownloadLog;
}

export function createDownloadsService(deps: DownloadsServiceDeps): DownloadsService {
  const store = createDownloadsStore(deps.scheduler);
  const cutOff = createCutOff({ scheduler: deps.scheduler, onChange: store.setCutOff });
  const refresh = createLibraryRefresh(deps);
  const reporter = createAcquisitionReporter(deps.telemetry);
  const callers = new Set<symbol>();
  let session = newSession();
  let stopFollowing: (() => void) | null = null;
  store.subscribe(() => {
    session.rowsChanged();
  });

  function newSession(): Session {
    return createSession({ ...deps, store, reporter, refresh });
  }

  function follow(): () => void {
    const stopStream = startEventStream({
      ...deps,
      onFrame: session.frameArrived,
      onEventsLost: session.eventsLost,
      onLive: () => {
        session.streamLive();
        cutOff.streamLive();
      },
      onDown: () => {
        session.streamDown();
        cutOff.streamDown();
      },
    });
    return () => {
      stopStream();
      session.stop();
      refresh.cancel();
      session = newSession();
      cutOff.streamLive();
      store.reset();
    };
  }

  return {
    getState: store.getShown,
    subscribe: store.subscribe,
    retry: (trackId) => session.retry(trackId),
    connect: () => {
      const caller = Symbol('caller');
      callers.add(caller);
      stopFollowing ??= follow();
      return () => {
        callers.delete(caller);
        if (callers.size > 0) return;
        const stop = stopFollowing;
        stopFollowing = null;
        stop?.();
      };
    },
  };
}
