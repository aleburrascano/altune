import { eventReasonOf } from '@features/download/core/errorReason';
import type { AcquisitionFacts, EndReport } from '@features/download/core/statusReport';
import type { DownloadLog } from '@features/download/ports/downloadPorts';
import type { Journey, Telemetry } from '@shared/telemetry';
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
  ended(end: EndReport): void;
  stillRunning(): void;
}

export interface AcquisitionReporterDeps {
  readonly telemetry: Telemetry;
  readonly log: DownloadLog;
  readonly isOver: () => boolean;
}

export interface AcquisitionReporter {
  stateChanged(trackId: string, source: StateSource): (matches: boolean) => void;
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

export function createAcquisitionReporter(deps: AcquisitionReporterDeps): AcquisitionReporter {
  const { telemetry, log, isOver } = deps;
  const { journeys } = telemetry;

  function report<T>(trackId: string, send: () => T): T | undefined {
    if (isOver()) return undefined;
    try {
      return send();
    } catch (error) {
      log.warn(`[download] reporting the usage of track ${trackId} failed`, error);
      return undefined;
    }
  }

  function finish(
    journey: Journey<'track_save_requested' | 'retry_tapped'> | undefined,
    end: EndReport,
  ): void {
    if (journey === undefined) return;
    const failed = end.status === 'failed';
    recordEnded(
      telemetry,
      endAcquireFinished(journey, {
        playable: !failed,
        failed,
        failure_reason: failed ? eventReasonOf(end.reason) : null,
        queue_wait_ms: end.facts?.queueWaitMs ?? null,
      }),
    );
  }

  function playable(trackId: string, facts: AcquisitionFacts | null): void {
    const saved = journeys.take('track_save_requested', saveSubject(trackId, 'playable'));
    if (saved === undefined) return;
    recordEnded(telemetry, endTrackPlayable(saved, timingsOf(facts)));
  }

  return {
    stateChanged: (trackId, source) => {
      const changed = report(trackId, () =>
        beginServerStateChanged(telemetry.journeyEnv, { source }),
      );
      return (matches) => {
        if (changed === undefined) return;
        report(trackId, () => {
          telemetry.record(changed.event);
          recordEnded(
            telemetry,
            endStatusShown(changed.journey, { shown_matches_server: matches }),
          );
        });
      };
    },
    barNamed: (trackId) => {
      report(trackId, () => {
        const saved = journeys.take('track_save_requested', saveSubject(trackId, 'bar'));
        if (saved !== undefined) recordEnded(telemetry, endDownloadBarShowsTrackName(saved));
      });
    },
    settling: (trackId) => {
      const retried = journeys.take('retry_tapped', trackId);
      return {
        ended: (end) => {
          report(trackId, () => {
            if (end.status === 'ready') playable(trackId, end.facts);
            finish(journeys.take('track_save_requested', saveSubject(trackId, 'finished')), end);
            finish(retried, end);
          });
        },
        stillRunning: () => {
          report(trackId, () => {
            const latest = journeys.take('retry_tapped', trackId) ?? retried;
            if (latest !== undefined) journeys.hold(latest, trackId);
          });
        },
      };
    },
  };
}
