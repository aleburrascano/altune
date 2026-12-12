import { createSessionTelemetry } from '@features/account/shell/sessionTelemetry';
import { eventTypes, recordingTelemetry } from '@testing/telemetryFakes';
import { describe, expect, it } from 'vitest';

const STEPS = { readStoredMs: 4, refreshRequestMs: 5, persistMs: 6 };

function payloadOf(recorded: ReturnType<typeof recordingTelemetry>, type: string): unknown {
  return recorded.events.find((event) => event.type === type)?.payload;
}

describe('the events of the session lifecycle', () => {
  it('records app_opened on bind and ends it with session_resolved once restore is known', () => {
    const recorded = recordingTelemetry();
    const session = createSessionTelemetry(() => 0);

    session.observer.restored(true, STEPS);
    expect(eventTypes(recorded)).toEqual([]);
    session.bind(recorded.telemetry);

    expect(eventTypes(recorded)).toEqual(['app_opened', 'session_resolved']);
    expect(payloadOf(recorded, 'session_resolved')).toMatchObject({
      signed_in: true,
      read_stored_session_ms: 4,
      refresh_request_ms: 5,
      persist_session_ms: 6,
    });
  });

  it('reports a refresh from its start to its end with the trigger', () => {
    const recorded = recordingTelemetry();
    const session = createSessionTelemetry(() => 0);
    session.bind(recorded.telemetry);

    session.observer.refreshing('timer').succeeded({ requestMs: 7, persistMs: 2 });

    expect(eventTypes(recorded)).toEqual(['app_opened', 'refresh_started', 'refresh_done']);
    expect(payloadOf(recorded, 'refresh_done')).toMatchObject({
      refresh_request_ms: 7,
      persist_session_ms: 2,
      trigger: 'timer',
    });
  });

  it('reports a failed refresh and whether the session was kept', () => {
    const recorded = recordingTelemetry();
    const session = createSessionTelemetry(() => 0);
    session.bind(recorded.telemetry);

    session.observer.refreshing('resume').failed(true, true);

    expect(eventTypes(recorded)).toEqual([
      'app_opened',
      'refresh_started',
      'refresh_failed',
      'session_state',
    ]);
    expect(payloadOf(recorded, 'session_state')).toMatchObject({ session_kept: true });
  });
});
