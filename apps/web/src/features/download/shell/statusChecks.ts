import type { Row } from '@features/download/core/lifecycle';
import { isRunningRow, isUnended } from '@features/download/core/lifecycle';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { DownloadLog, Scheduler } from '@features/download/ports/downloadPorts';
import type { ReadStatus } from '@features/download/shell/statusRequests';

const ROUND_MS = 10_000;

export interface AskedRow {
  readonly trackId: string;
  readonly row: Row;
}

export interface StatusChecksDeps {
  readonly status: ReadStatus;
  readonly scheduler: Scheduler;
  readonly log: DownloadLog;
  readonly isOver: () => boolean;
  readonly rows: () => readonly AskedRow[];
  readonly onAnswer: (asked: AskedRow, report: TrackStatusReport) => void;
}

export interface StatusChecks {
  readonly eventsLost: () => void;
  readonly retryAccepted: (trackId: string) => void;
  readonly streamDown: () => void;
  readonly streamLive: () => void;
  readonly stop: () => void;
}

export function createStatusChecks(deps: StatusChecksDeps): StatusChecks {
  const owed = new Set<string>();
  const asking = new Set<string>();
  let isDown = false;
  let cancelRound: (() => void) | null = null;

  function running(): readonly AskedRow[] {
    return deps.rows().filter((entry) => isRunningRow(entry.row));
  }

  function unended(): readonly string[] {
    return deps
      .rows()
      .filter((entry) => isUnended(entry.row))
      .map((entry) => entry.trackId);
  }

  function forgetEnded(): void {
    const kept = new Set(unended());
    owed.forEach((trackId) => {
      if (!kept.has(trackId)) owed.delete(trackId);
    });
  }

  async function isAnswered(entry: AskedRow): Promise<boolean> {
    try {
      const report = await deps.status(entry.trackId);
      if (!deps.isOver()) deps.onAnswer(entry, report);
      return true;
    } catch (error) {
      if (deps.isOver()) return false;
      deps.log.warn(`[download] polling the status of track ${entry.trackId} failed`, error);
      return false;
    }
  }

  async function ask(entry: AskedRow): Promise<void> {
    const { trackId } = entry;
    const wasOwed = owed.delete(trackId);
    asking.add(trackId);
    const answered = await isAnswered(entry);
    asking.delete(trackId);
    if (deps.isOver()) return;
    if (answered) askOwed(trackId);
    else if (wasOwed) owed.add(trackId);
    planRound();
  }

  function askEach(entries: readonly AskedRow[]): void {
    entries
      .filter((entry) => !asking.has(entry.trackId))
      .forEach((entry) => {
        void ask(entry);
      });
  }

  function owedRows(): readonly AskedRow[] {
    return running().filter((entry) => owed.has(entry.trackId));
  }

  function askOwed(trackId: string): void {
    askEach(owedRows().filter((entry) => entry.trackId === trackId));
  }

  function planRound(): void {
    forgetEnded();
    if (cancelRound !== null || !(isDown || owed.size > 0)) return;
    cancelRound = deps.scheduler.after(ROUND_MS, () => {
      cancelRound = null;
      askEach(isDown ? running() : owedRows());
      planRound();
    });
  }

  function cancelPlanned(): void {
    cancelRound?.();
    cancelRound = null;
  }

  return {
    eventsLost: () => {
      for (const trackId of unended()) owed.add(trackId);
      askEach(owedRows());
    },
    retryAccepted: askOwed,
    streamDown: () => {
      isDown = true;
      planRound();
    },
    streamLive: () => {
      isDown = false;
      forgetEnded();
      if (owed.size === 0) cancelPlanned();
    },
    stop: cancelPlanned,
  };
}
