import type { DownloadLog, Scheduler } from '@features/download/ports/downloadPorts';

const REFRESH_DELAY_MS = 300;

export interface LibraryRefreshDeps {
  readonly scheduler: Scheduler;
  readonly log: DownloadLog;
  readonly onLibraryChanged: () => void;
}

export interface LibraryRefresh {
  readonly ask: () => void;
  readonly cancel: () => void;
}

export function createLibraryRefresh(deps: LibraryRefreshDeps): LibraryRefresh {
  let cancelPlanned: (() => void) | null = null;

  function refresh(): void {
    cancelPlanned = null;
    try {
      deps.onLibraryChanged();
    } catch (error) {
      deps.log.warn('[download] refreshing the library failed', error);
    }
  }

  return {
    ask: () => {
      cancelPlanned ??= deps.scheduler.after(REFRESH_DELAY_MS, refresh);
    },
    cancel: () => {
      cancelPlanned?.();
      cancelPlanned = null;
    },
  };
}
