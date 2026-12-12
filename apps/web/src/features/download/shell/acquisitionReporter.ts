import type {
  AcquisitionFacts,
  Outcome,
  TrackStatusReport,
} from '@features/download/core/statusReport';
import type { Journey, StartedJourney, Telemetry } from '@shared/telemetry';
import {
  ACQUIRE_FINISHED_FAILURE_REASON,
  beginServerStateChanged,
  endAcquireFinished,
  endDownloadBarShowsTrackName,
  endStatusShown,
  endTrackPlayable,
  enumOf,
  recordEnded,
  saveSubject,
} from '@shared/telemetry';

export type StateSource = 'sse' | 'poll';

export interface AcquisitionReporter {
  stateChanged(source: StateSource): StartedJourney<'server_state_changed'>;
  stateShown(changed: StartedJourney<'server_state_changed'>, matches: boolean): void;
  barNamed(trackId: string): void;
  settled(trackId: string, outcome: Outcome, report: TrackStatusReport | null): void;
}

function timingsOf(facts: AcquisitionFacts | null) {
  if (facts === null) return {};
  return {
    queue_wait_ms: facts.queueWaitMs,
    search_ms: facts.searchMs,
    select_ms: facts.selectMs,
    download_ms: facts.downloadMs,
    verify_ms: facts.verifyMs,
    tag_ms: facts.tagMs,
    store_ms: facts.storeMs,
    update_track_ms: facts.updateTrackMs,
  };
}

export function createAcquisitionReporter(telemetry: Telemetry): AcquisitionReporter {
  function finish(
    journey: Journey<'track_save_requested' | 'retry_tapped'> | undefined,
    outcome: Outcome,
    report: TrackStatusReport | null,
  ): void {
    if (journey === undefined) return;
    const failed = outcome === 'failed';
    recordEnded(
      telemetry,
      endAcquireFinished(journey, {
        playable: !failed,
        failed,
        failure_reason: failed
          ? (enumOf(ACQUIRE_FINISHED_FAILURE_REASON, report?.failureReason) ?? 'other')
          : null,
        queue_wait_ms: report?.facts?.queueWaitMs ?? null,
      }),
    );
  }

  return {
    stateChanged: (source) => {
      const changed = beginServerStateChanged(telemetry.journeyEnv, { source });
      telemetry.record(changed.event);
      return changed;
    },
    stateShown: (changed, matches) => {
      recordEnded(telemetry, endStatusShown(changed.journey, { shown_matches_server: matches }));
    },
    barNamed: (trackId) => {
      const saved = telemetry.journeys.take('track_save_requested', saveSubject(trackId, 'bar'));
      if (saved !== undefined) recordEnded(telemetry, endDownloadBarShowsTrackName(saved));
    },
    settled: (trackId, outcome, report) => {
      if (outcome === 'completed') {
        const playable = telemetry.journeys.take(
          'track_save_requested',
          saveSubject(trackId, 'playable'),
        );
        if (playable !== undefined) {
          recordEnded(telemetry, endTrackPlayable(playable, timingsOf(report?.facts ?? null)));
        }
      }
      finish(
        telemetry.journeys.take('track_save_requested', saveSubject(trackId, 'finished')),
        outcome,
        report,
      );
      finish(telemetry.journeys.take('retry_tapped', trackId), outcome, report);
    },
  };
}
