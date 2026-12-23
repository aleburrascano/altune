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
  readonly trackEnded: () => void;
}

interface Question {
  readonly deleted: Set<string>;
  hasMissedAnEnd: boolean;
}

export function createRunningList(deps: RunningListDeps): RunningList {
  const { store, acquisition, log, isOver, onListed } = deps;
  let open: Question | null = null;
  let hasMore = false;

  function ask(): void {
    open = { deleted: new Set(), hasMissedAnEnd: false };
    void read(open);
  }

  async function read(question: Question): Promise<void> {
    function isOutdated(): boolean {
      return isOver() || question !== open;
    }
    const shownWhenAsked = store.getState();
    try {
      const answer = await acquisition.running();
      if (isOutdated()) return;
      hasMore = answer.hasMore;
      const kept = answer.tracks.filter(({ trackId }) => !question.deleted.has(trackId));
      onListed(kept, shownWhenAsked);
      store.setHasMore(hasMore);
    } catch (error) {
      if (!isOutdated()) log.warn('[download] reading the running downloads failed', error);
    }
    if (isOutdated()) return;
    open = null;
    if (question.hasMissedAnEnd) trackEnded();
  }

  function trackEnded(): void {
    if (open !== null) open.hasMissedAnEnd = true;
    else if (hasMore) ask();
  }

  return {
    ask,
    trackDeleted: (trackId) => {
      open?.deleted.add(trackId);
    },
    trackEnded,
  };
}
