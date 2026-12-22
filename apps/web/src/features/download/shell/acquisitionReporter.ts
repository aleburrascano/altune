import { eventReasonOf } from '@features/download/core/failureReason';
import type {
  AcquisitionFacts,
  Outcome,
  TrackStatusReport,
} from '@features/download/core/statusReport';
import type { Journey, StartedJourney, Telemetry } from '@shared/telemetry';
import {
  beginServerStateChanged,
  endAcquireFinished,
  endDownloadBarShowsTrackName,
  endStatusShown,
  endTrackPlayable,
  recordEnded,
  saveSubject,
} from '@shared/telemetry';

export type StateSource = 'sse' | 'poll';

interface Settling {
  ended(outcome: Outcome, report: TrackStatusReport | null): void;
  stillRunning(): void;
}

export interface AcquisitionReporter {
  stateChanged(source: StateSource): StartedJourney<'server_state_changed'>;
  stateShown(changed: StartedJourney<'server_state_changed'>, matches: boolean): void;
  barNamed(trackId: string): void;
  settling(trackId: string): Settling;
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
        failure_reason: failed ? eventReasonOf(report?.failureReason ?? null) : null,
        queue_wait_ms: report?.facts?.queueWaitMs ?? null,
      }),
    );
  }

  function playable(trackId: string, report: TrackStatusReport | null): void {
    const saved = telemetry.journeys.take('track_save_requested', saveSubject(trackId, 'playable'));
    if (saved === undefined) return;
    recordEnded(telemetry, endTrackPlayable(saved, timingsOf(report?.facts ?? null)));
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
    settling: (trackId) => {
      const { journeys } = telemetry;
      const retried = journeys.take('retry_tapped', trackId);
      return {
        ended: (outcome, report) => {
          if (outcome === 'completed') playable(trackId, report);
          const saved = journeys.take('track_save_requested', saveSubject(trackId, 'finished'));
          finish(saved, outcome, report);
          finish(retried, outcome, report);
        },
        stillRunning: () => {
          const latest = journeys.take('retry_tapped', trackId) ?? retried;
          if (latest !== undefined) journeys.hold(latest, trackId);
        },
      };
    },
  };
}
