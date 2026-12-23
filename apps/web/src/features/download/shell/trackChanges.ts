import type {
  LifecycleEvent,
  LifecycleState,
  ListedTrack,
} from '@features/download/core/lifecycle';
import { rowOf } from '@features/download/core/lifecycle';
import { shownPhase } from '@features/download/core/shownDownloads';
import { changesLibrary } from '@features/download/core/signals';
import type { EndEvent, TrackStatusReport } from '@features/download/core/statusReport';
import {
  announcedEnd,
  checkedEvent,
  confirms,
  endOf,
  endsRun,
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

interface TrackChangesDeps {
  readonly store: DownloadsStore;
  readonly reporter: AcquisitionReporter;
  readonly askFirst: (question: StatusQuestion) => void;
  readonly refreshLibrary: () => void;
  readonly onDeleted: (trackId: string) => void;
  readonly onEnded: () => void;
  readonly log: DownloadLog;
}

interface TrackChanges {
  readonly listed: (tracks: readonly ListedTrack[], shownWhenAsked: LifecycleState) => void;
  readonly live: (event: LifecycleEvent) => void;
  readonly checked: (trackId: string, report: TrackStatusReport) => void;
}

export function createTrackChanges(deps: TrackChangesDeps): TrackChanges {
  const { store, reporter, askFirst, refreshLibrary, onDeleted, onEnded, log } = deps;

  function send(event: LifecycleEvent): boolean {
    const isTaken = store.send(event);
    if (isTaken && endsRun(event)) onEnded();
    return isTaken;
  }

  function apply(event: LifecycleEvent, source: StateSource): boolean {
    if (changesLibrary(event)) refreshLibrary();
    if (event.type === 'deleted') onDeleted(event.trackId);
    const expected = reportedPhase(event);
    if (expected === null || !('trackId' in event)) return send(event);
    const reportShown = reporter.stateChanged(event.trackId, source);
    if (!send(event)) return false;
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
    listed: (tracks, shownWhenAsked) => {
      if (!store.send({ type: 'listed', tracks, shownWhenAsked })) return;
      for (const { trackId } of tracks)
        if (rowOf(store.getState(), trackId) !== undefined) reporter.barNamed(trackId);
    },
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
