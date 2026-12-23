import type { LifecycleState, ListedTrack } from '@features/download/core/lifecycle';
import type { AcquisitionPort, DownloadLog } from '@features/download/ports/downloadPorts';
import type { DownloadsStore } from '@features/download/shell/downloadsStore';

interface RunningListDeps {
  readonly store: DownloadsStore;
  readonly acquisition: AcquisitionPort;
  readonly log: DownloadLog;
  readonly isOver: () => boolean;
  readonly onListed: (tracks: readonly ListedTrack[], shownWhenAsked: LifecycleState) => void;
}

interface RunningList {
  readonly ask: () => void;
  readonly trackDeleted: (trackId: string) => void;
}

export function createRunningList(deps: RunningListDeps): RunningList {
  const { store, acquisition, log, isOver, onListed } = deps;
  let deletedSinceAsked = new Set<string>();

  async function read(deleted: ReadonlySet<string>): Promise<void> {
    function isOutdated(): boolean {
      return isOver() || deleted !== deletedSinceAsked;
    }
    const shownWhenAsked = store.getState();
    try {
      const { tracks } = await acquisition.running();
      if (isOutdated()) return;
      const kept = tracks.filter(({ trackId }) => !deleted.has(trackId));
      onListed(kept, shownWhenAsked);
    } catch (error) {
      if (!isOutdated()) log.warn('[download] reading the running downloads failed', error);
    }
  }

  return {
    ask: () => {
      deletedSinceAsked = new Set();
      void read(deletedSinceAsked);
    },
    trackDeleted: (trackId) => {
      deletedSinceAsked.add(trackId);
    },
  };
}
