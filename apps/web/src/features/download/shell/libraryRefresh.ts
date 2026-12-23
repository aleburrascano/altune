import type { DownloadLog } from '@features/download/ports/downloadPorts';
import type { Scheduler } from '@shared/lifetime';
import { startLifetime } from '@shared/lifetime';

const REFRESH_DELAY_MS = 300;

interface LibraryRefreshDeps {
  readonly scheduler?: Scheduler | undefined;
  readonly log: DownloadLog;
  readonly onLibraryChanged: () => void;
}

export interface LibraryRefresh {
  readonly ask: () => void;
  readonly cancel: () => void;
}

export function createLibraryRefresh(deps: LibraryRefreshDeps): LibraryRefresh {
  const life = startLifetime<'refresh'>(deps.scheduler);

  function refresh(): void {
    try {
      deps.onLibraryChanged();
    } catch (error) {
      deps.log.warn('[download] refreshing the library failed', error);
    }
  }

  return {
    ask: () => {
      if (!life.has('refresh')) life.after('refresh', REFRESH_DELAY_MS, refresh);
    },
    cancel: life.end,
  };
}
