import type { LifecycleEvent } from '@features/download/core/lifecycle';
import { rowOf } from '@features/download/core/lifecycle';
import { shownPhase } from '@features/download/core/shownDownloads';
import { changesLibrary } from '@features/download/core/signals';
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
import type { StatusQuestion } from '@features/download/shell/statusRequests';

export interface TrackChangesDeps {
  readonly store: DownloadsStore;
  readonly reporter: AcquisitionReporter;
  readonly askFirst: (question: StatusQuestion) => void;
  readonly refreshLibrary: () => void;
  readonly log: DownloadLog;
}

export interface TrackChanges {
  readonly live: (event: LifecycleEvent) => void;
  readonly checked: (trackId: string, report: TrackStatusReport) => void;
}

export function createTrackChanges(deps: TrackChangesDeps): TrackChanges {
  const { store, reporter, askFirst, refreshLibrary, log } = deps;

  function apply(event: LifecycleEvent, source: StateSource): boolean {
    if (changesLibrary(event)) refreshLibrary();
    const expected = reportedPhase(event);
    if (expected === null || event.type === 'signedOut') return store.send(event);
    const reportShown = reporter.stateChanged(event.trackId, source);
    if (!store.send(event)) return false;
    const row = rowOf(store.getState(), event.trackId);
    const shown = row === undefined ? undefined : shownPhase(row);
    reportShown(confirms(shown, expected));
    return true;
  }

  function reportName(event: LifecycleEvent): void {
    if (event.type !== 'started' && event.type !== 'progressed') return;
    if (event.names.title !== null) reporter.barNamed(event.trackId);
  }

  function confirmEnd(event: EndEvent): void {
    const { trackId } = event;
    const settling = reporter.settling(trackId);
    askFirst({
      trackId,
      onAnswer: (report) => {
        const end = endOf(report, event);
        if (end === null) settling.stillRunning();
        else settling.ended(end);
      },
      onError: (error) => {
        log.warn(`[download] reading the status of track ${trackId} failed`, error);
        settling.ended(announcedEnd(event));
      },
    });
  }

  return {
    live: (event) => {
      if (!apply(event, 'sse')) return;
      reportName(event);
      if (isEnd(event)) confirmEnd(event);
    },
    checked: (trackId, report) => {
      const event = checkedEvent(trackId, report);
      if (event === null || !apply(event, 'poll')) return;
      if (report.status === 'ready' || report.status === 'failed')
        reporter.settling(trackId).ended(report);
    },
  };
}
