import type { LifecycleEvent } from '@features/download/core/lifecycle';
import { rowOf } from '@features/download/core/lifecycle';
import { shownPhase } from '@features/download/core/shownDownloads';
import type { EndEvent, TrackStatusReport } from '@features/download/core/statusReport';
import {
  announcedEnd,
  checkedEvent,
  confirms,
  endOf,
  isEnd,
  reportedPhase,
} from '@features/download/core/statusReport';
import type { DownloadLog } from '@features/download/ports/downloadPorts';
import type {
  AcquisitionReporter,
  StateSource,
} from '@features/download/shell/acquisitionReporter';
import type { DownloadsStore } from '@features/download/shell/downloadsStore';
import type { ReadStatus } from '@features/download/shell/statusRequests';

export interface TrackChangesDeps {
  readonly store: DownloadsStore;
  readonly reporter: AcquisitionReporter;
  readonly status: ReadStatus;
  readonly log: DownloadLog;
}

export interface TrackChanges {
  live(event: LifecycleEvent): void;
  checked(trackId: string, report: TrackStatusReport): boolean;
  stop(): void;
}

export function createTrackChanges(deps: TrackChangesDeps): TrackChanges {
  const { store, reporter, status, log } = deps;
  let isStopped = false;

  function apply(event: LifecycleEvent, source: StateSource): boolean {
    const expected = reportedPhase(event);
    if (expected === null || event.type === 'signedOut') return store.send(event);
    const changed = reporter.stateChanged(source);
    if (!store.send(event)) return false;
    const row = rowOf(store.getState(), event.trackId);
    const shown = row === undefined ? undefined : shownPhase(row);
    reporter.stateShown(changed, confirms(shown, expected));
    return true;
  }

  function reportName(event: LifecycleEvent): void {
    if (event.type !== 'started' && event.type !== 'progressed') return;
    if (event.names.title !== null) reporter.barNamed(event.trackId);
  }

  async function confirmEnd(event: EndEvent): Promise<void> {
    const settling = reporter.settling(event.trackId);
    try {
      const end = endOf(await status(event.trackId), event);
      if (isStopped) return;
      if (end === null) settling.stillRunning();
      else settling.ended(end);
    } catch (error) {
      if (isStopped) return;
      log.warn(`[download] reading the status of track ${event.trackId} failed`, error);
      settling.ended(announcedEnd(event));
    }
  }

  return {
    live: (event) => {
      if (!apply(event, 'sse')) return;
      reportName(event);
      if (isEnd(event)) void confirmEnd(event);
    },
    checked: (trackId, report) => {
      const event = checkedEvent(trackId, report);
      if (event === null) return false;
      if (!apply(event, 'poll')) return true;
      if (report.status === 'ready' || report.status === 'failed')
        reporter.settling(trackId).ended(report);
      return true;
    },
    stop: () => {
      isStopped = true;
    },
  };
}
