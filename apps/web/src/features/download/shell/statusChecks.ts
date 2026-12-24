import type { AskedRow, OwedEvent } from '@features/download/core/owedAnswers';
import {
  EMPTY_OWED,
  isGapTaken,
  isStillAbout,
  needsRound,
  nextOwed,
  nextQuestion,
} from '@features/download/core/owedAnswers';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { DownloadLog } from '@features/download/ports/downloadPorts';
import type { DownloadsStore } from '@features/download/shell/downloadsStore';
import type { StatusQuestion } from '@features/download/shell/statusRequests';
import type { Scheduler } from '@shared/lifetime';
import { startLifetime } from '@shared/lifetime';

const ROUND_MS = 10_000;

interface StatusChecksDeps {
  readonly store: DownloadsStore;
  readonly scheduler?: Scheduler | undefined;
  readonly log: DownloadLog;
  readonly refreshLibrary: () => void;
  readonly onDue: () => void;
  readonly onAnswer: (trackId: string, report: TrackStatusReport) => void;
}

interface StatusChecks {
  readonly eventsLost: () => void;
  readonly streamDown: () => void;
  readonly streamLive: () => void;
  readonly rowsChanged: () => void;
  readonly next: () => StatusQuestion | null;
  readonly stop: () => void;
}

export function createStatusChecks(deps: StatusChecksDeps): StatusChecks {
  const { store, log } = deps;
  const life = startLifetime<'round'>(deps.scheduler);
  let owed = EMPTY_OWED;

  function planRound(): void {
    if (!needsRound(owed)) {
      life.stop('round');
      return;
    }
    if (life.has('round')) return;
    life.after('round', ROUND_MS, () => {
      tell({ type: 'roundDue' });
    });
  }

  function tell(event: OwedEvent): void {
    const before = owed;
    owed = nextOwed(before, event, store.getState());
    planRound();
    if (isGapTaken(before, owed)) deps.refreshLibrary();
    deps.onDue();
  }

  function questionAbout(asked: AskedRow): StatusQuestion {
    const { trackId } = asked;
    return {
      trackId,
      onAnswer: (report) => {
        if (isStillAbout(asked, store.getState())) deps.onAnswer(trackId, report);
        tell({ type: report.status === 'replacing' ? 'unsettled' : 'answered', trackId });
      },
      onError: (error) => {
        log.warn(`[download] polling the status of track ${trackId} failed`, error);
        tell({ type: 'unsettled', trackId });
      },
    };
  }

  return {
    eventsLost: () => {
      tell({ type: 'eventsLost' });
    },
    streamDown: () => {
      tell({ type: 'streamDown' });
    },
    streamLive: () => {
      tell({ type: 'streamLive' });
    },
    rowsChanged: () => {
      tell({ type: 'rowsChanged' });
    },
    next: () => {
      const asked = nextQuestion(owed, store.getState());
      if (asked === null) return null;
      owed = nextOwed(owed, { type: 'asked', trackId: asked.trackId }, store.getState());
      return questionAbout(asked);
    },
    stop: () => {
      tell({ type: 'signedOut' });
    },
  };
}
