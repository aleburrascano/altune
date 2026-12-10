import type { TrackId } from '@shared/catalog';
import type { TelemetryLog } from '@shared/telemetry/ports/telemetry';
import type { RecordEvent } from '@shared/telemetry/shell/recordEvent';

const MAX_TRIMMED_LENGTH = 300;
const HIGH_SURROGATE_START = 0xd800;
const HIGH_SURROGATE_END = 0xdbff;

function trimmed(value: string): string {
  if (value.length <= MAX_TRIMMED_LENGTH) return value;
  const cut = value.slice(0, MAX_TRIMMED_LENGTH);
  const lastUnit = cut.charCodeAt(MAX_TRIMMED_LENGTH - 1);
  const isHighSurrogate = lastUnit >= HIGH_SURROGATE_START && lastUnit <= HIGH_SURROGATE_END;
  return isHighSurrogate ? cut.slice(0, MAX_TRIMMED_LENGTH - 1) : cut;
}

export type UserActionOutcome = 'tapped' | 'succeeded' | 'failed';

export interface UserActionPayload {
  action: string;
  outcome: UserActionOutcome;
  trackId?: TrackId;
  status?: number;
  correlationId?: string;
  error?: string;
}

interface FailureShownPayload {
  surface: string;
  message: string;
  trackId?: TrackId;
}

interface UserTelemetryDeps {
  recordEvent: RecordEvent;
  log: TelemetryLog;
}

export function createUserTelemetry({ recordEvent, log }: UserTelemetryDeps) {
  function logFailure(error: unknown): void {
    log.warn('[telemetry] recording event failed', error);
  }

  function recordUserAction(payload: UserActionPayload): void {
    const { error, trackId, correlationId, ...rest } = payload;
    recordEvent({
      type: 'user_action',
      payload: {
        ...rest,
        ...(trackId !== undefined && { track_id: trackId }),
        ...(correlationId !== undefined && { correlation_id: correlationId }),
        ...(error !== undefined && { error: trimmed(error) }),
      },
    }).catch(logFailure);
  }

  function recordFailureShown({ trackId, ...payload }: FailureShownPayload): void {
    recordEvent({
      type: 'failure_shown',
      payload: {
        ...payload,
        message: trimmed(payload.message),
        ...(trackId !== undefined && { track_id: trackId }),
      },
    }).catch(logFailure);
  }

  return { recordUserAction, recordFailureShown };
}
