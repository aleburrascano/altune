import type { TrackId } from '@shared/catalog';
import type { AcquisitionFailure } from '@features/download/core/errors';
import { unhandled } from '@shared/failure';
import type { EventPayload, Telemetry } from '@shared/telemetry';

const MAX_MESSAGE_LENGTH = 500;

function trimmedMessage(message: string): string {
  return message.length > MAX_MESSAGE_LENGTH ? `${message.slice(0, MAX_MESSAGE_LENGTH)}…` : message;
}

export type RetryEntryPoint =
  | 'library_row'
  | 'detail'
  | 'album_row'
  | 'artist_row'
  | 'playlist'
  | 'featuring';

export type RetrySkipReason = 'already_running' | 'unsafe_id' | 'signed_out';

interface FailedOutcome {
  kind: 'failed';
  status?: number;
  correlationId?: string;
}

export type RetryRequestOutcome =
  | { kind: 'sent' }
  | { kind: 'skipped'; reason: RetrySkipReason }
  | { kind: 'succeeded' }
  | FailedOutcome;

export type StatusChangeSource = 'optimistic' | 'response' | 'sse' | 'poll';

function entryPointPayload(entryPoint: RetryEntryPoint | undefined): EventPayload {
  return { ...(entryPoint === undefined ? undefined : { entry_point: entryPoint }) };
}

function failedPayload(status?: number, correlationId?: string): EventPayload {
  return {
    outcome: 'failed',
    ...(status === undefined ? undefined : { status }),
    ...(correlationId === undefined ? undefined : { correlation_id: correlationId }),
  };
}

function outcomePayload(outcome: RetryRequestOutcome): EventPayload {
  switch (outcome.kind) {
    case 'skipped':
      return { outcome: 'skipped', reason: outcome.reason };
    case 'failed':
      return failedPayload(outcome.status, outcome.correlationId);
    case 'sent':
    case 'succeeded':
      return { outcome: outcome.kind };
    default:
      return unhandled(outcome);
  }
}

export function retryFailureOutcome(failure: AcquisitionFailure): RetryRequestOutcome {
  const outcome: FailedOutcome = { kind: 'failed' };
  if (failure.status !== undefined) outcome.status = failure.status;
  if (failure.correlationId !== undefined) outcome.correlationId = failure.correlationId;
  return outcome;
}

export function createAcquisitionTelemetry({
  enqueueCritical,
}: Pick<Telemetry, 'enqueueCritical'>) {
  function recordAcquisitionUi(trackId: TrackId, action: string, payload: EventPayload): void {
    void enqueueCritical({
      type: 'download_ui',
      payload: { track_id: trackId, action, ...payload },
    });
  }

  const lastShownFailure = new Map<TrackId, string>();

  return {
    recordRetryTapped: (trackId: TrackId, entryPoint: RetryEntryPoint | undefined): void => {
      recordAcquisitionUi(trackId, 'retry_tapped', entryPointPayload(entryPoint));
    },
    recordRetryRequest: (
      trackId: TrackId,
      entryPoint: RetryEntryPoint | undefined,
      outcome: RetryRequestOutcome,
    ): void => {
      recordAcquisitionUi(trackId, 'retry_request', {
        ...entryPointPayload(entryPoint),
        ...outcomePayload(outcome),
      });
    },
    recordFailureShownOnce: (trackId: TrackId, message: string): void => {
      if (lastShownFailure.get(trackId) === message) return;
      lastShownFailure.set(trackId, message);
      recordAcquisitionUi(trackId, 'failure_shown', { message: trimmedMessage(message) });
    },
    recordStatusChanged: (
      trackId: TrackId,
      from: string | null,
      to: string,
      source: StatusChangeSource,
    ): void => {
      recordAcquisitionUi(trackId, 'status_changed', { from, to, source });
    },
  };
}

export type AcquisitionTelemetryRecorder = ReturnType<typeof createAcquisitionTelemetry>;
