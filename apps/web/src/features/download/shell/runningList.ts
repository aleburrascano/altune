import type { LifecycleState, ListedTrack } from '@features/download/core/lifecycle';
import { runningCount } from '@features/download/core/shownDownloads';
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
  readonly trackEnding: () => void;
}

interface Question {
  readonly shownWhenAsked: LifecycleState;
  readonly deleted: Set<string>;
  hasMissedAnEnd: boolean;
}

export function createRunningList(deps: RunningListDeps): RunningList {
  const { store, acquisition, log, isOver, onListed } = deps;
  let open: Question | null = null;
  let isLastListPartial = false;

  function askSince(shownWhenAsked: LifecycleState): void {
    open = { shownWhenAsked, deleted: new Set(), hasMissedAnEnd: false };
    void read(open);
  }

  function ask(): void {
    askSince(store.getState());
  }

  async function read(question: Question): Promise<void> {
    function isOutdated(): boolean {
      return isOver() || question !== open;
    }
    try {
      const { tracks, hasMore, total } = await acquisition.running();
      if (isOutdated()) return;
      const kept = tracks.filter(({ trackId }) => !question.deleted.has(trackId));
      onListed(kept, question.shownWhenAsked);
      const isPartial = hasMore && total !== null;
      isLastListPartial = isPartial;
      store.setHasMore(isPartial && runningCount(store.getState()) < total);
    } catch (error) {
      if (!isOutdated()) log.warn('[download] reading the running downloads failed', error);
    }
    if (isOutdated()) return;
    open = null;
    if (question.hasMissedAnEnd && isLastListPartial) askSince(question.shownWhenAsked);
  }

  return {
    ask,
    trackDeleted: (trackId) => {
      open?.deleted.add(trackId);
    },
    trackEnding: () => {
      if (open !== null) open.hasMissedAnEnd = true;
      else if (isLastListPartial) ask();
    },
  };
}
