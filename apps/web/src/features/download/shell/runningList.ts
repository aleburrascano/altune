import type { ListedTrack } from '@features/download/core/lifecycle';
import type { AcquisitionPort, DownloadLog } from '@features/download/ports/downloadPorts';

interface RunningListDeps {
  readonly acquisition: AcquisitionPort;
  readonly log: DownloadLog;
  readonly isOver: () => boolean;
  readonly onListed: (tracks: readonly ListedTrack[]) => void;
}

interface RunningList {
  readonly ask: () => void;
  readonly trackDeleted: (trackId: string) => void;
}

export function createRunningList(deps: RunningListDeps): RunningList {
  const { acquisition, log, isOver, onListed } = deps;
  let deletedSinceAsked = new Set<string>();

  async function read(deleted: ReadonlySet<string>): Promise<void> {
    function isOutdated(): boolean {
      return isOver() || deleted !== deletedSinceAsked;
    }
    try {
      const tracks = await acquisition.running();
      if (!isOutdated()) onListed(tracks.filter(({ trackId }) => !deleted.has(trackId)));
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
