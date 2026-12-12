import type { JourneyStep } from '@generated/events.generated';
import {
  beginResultsShown,
  beginTrackSaveRequested,
  continueResultsShown,
  Journey,
} from '@generated/events.generated';
import type { BuiltEvent, ClientEventType, StartedJourney } from '@shared/telemetry/core/events';
import type { ImpressionHit } from '@shared/telemetry/core/impressions';
import { impressionFields } from '@shared/telemetry/core/impressions';
import type { Telemetry } from '@shared/telemetry/ports/telemetry';

export function holdStarted(
  telemetry: Telemetry,
  started: StartedJourney<ClientEventType>,
  subject?: string,
): BuiltEvent {
  telemetry.journeys.hold(started.journey, subject);
  return started.event;
}

export function timeUntil<S extends ClientEventType>(
  journey: Journey<S>,
  step: JourneyStep<S>,
  until: Promise<void>,
): void {
  void journey.timed(step, () => until);
}

export function holdCopy(
  telemetry: Telemetry,
  started: StartedJourney<ClientEventType>,
  subject: string,
): void {
  telemetry.journeys.hold(
    new Journey(started.journey.start, telemetry.journeyEnv, started.journey.correlationId),
    subject,
  );
}

export type SaveBranch = 'bar' | 'playable' | 'finished' | 'row';

const SAVE_BRANCHES: readonly SaveBranch[] = ['bar', 'playable', 'finished', 'row'];

export function saveSubject(trackId: string, branch: SaveBranch): string {
  return `${trackId}#${branch}`;
}

export function holdSaveRequested(telemetry: Telemetry, trackId: string): BuiltEvent {
  const started = beginTrackSaveRequested(telemetry.journeyEnv);
  for (const branch of SAVE_BRANCHES) {
    telemetry.journeys.hold(
      new Journey(started.journey.start, telemetry.journeyEnv, started.journey.correlationId),
      saveSubject(trackId, branch),
    );
  }
  return started.event;
}

export function recordStarted(
  telemetry: Telemetry,
  started: StartedJourney<ClientEventType> | undefined,
  subject?: string,
): void {
  if (started === undefined) return;
  telemetry.record(holdStarted(telemetry, started, subject));
}

export function recordImpression(
  telemetry: Telemetry,
  searchId: string,
  query: string,
  hits: readonly ImpressionHit[],
): void {
  const fields = impressionFields(hits);
  const submitted = telemetry.journeys.take('search_submitted', query);
  const continued =
    submitted === undefined
      ? undefined
      : continueResultsShown(submitted, telemetry.journeyEnv, fields, searchId);
  recordStarted(
    telemetry,
    continued ?? beginResultsShown(telemetry.journeyEnv, fields, searchId),
    searchId,
  );
}

export function recordEnded(telemetry: Telemetry, event: BuiltEvent | undefined): void {
  if (event !== undefined) telemetry.record(event);
}
