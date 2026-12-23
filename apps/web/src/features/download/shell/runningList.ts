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

export function createRunningList(_deps: RunningListDeps): RunningList {
  return { ask: () => undefined, trackDeleted: () => undefined };
}
