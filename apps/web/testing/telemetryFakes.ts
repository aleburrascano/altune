import type { ClientEvent, Telemetry } from '@shared/telemetry';
import type { WireEvent } from '@shared/telemetry/core/events';
import { createJourneyBook } from '@shared/telemetry/core/journeyBook';

export const SCREEN_VIEW_EVENT: WireEvent = {
  type: 'screen_view',
  event_id: 'e-1',
  client_occurred_at: '2026-12-10T08:00:00.000Z',
  payload: { route: '/search', session_id: 's-1' },
};

export const RESULTS_SHOWN_EVENT: WireEvent = {
  type: 'results_shown',
  event_id: 'e-2',
  client_occurred_at: '2026-12-10T08:00:01.000Z',
  search_id: 'search-1',
  payload: { results: [{ position: 0, provider: null }] },
};

export interface RecordingTelemetry {
  readonly telemetry: Telemetry;
  readonly events: ClientEvent[];
  readonly screenViews: string[];
  readonly errors: { readonly error: unknown; readonly source: string }[];
}

export function typesOf(events: readonly ClientEvent[]): string[] {
  return events.map((event) => event.type);
}

export function recordingTelemetry(nowMs: () => number = () => 0): RecordingTelemetry {
  const events: ClientEvent[] = [];
  const screenViews: string[] = [];
  const errors: { readonly error: unknown; readonly source: string }[] = [];
  const journeys = createJourneyBook();
  return {
    events,
    screenViews,
    errors,
    telemetry: {
      journeyEnv: {
        nowMs,
        newCorrelationId: () => `journey-${String(events.length + 1)}`,
      },
      journeys,
      record: (event) => events.push(event),
      recordScreenView: (route) => screenViews.push(route),
      reportClientError: (error, source) => errors.push({ error, source }),
      setOwner: () => undefined,
      signOut: () => undefined,
      flush: () => Promise.resolve(),
      dispose: () => undefined,
    },
  };
}

export function eventTypes(recorded: RecordingTelemetry): string[] {
  return recorded.events.map((event) => event.type);
}

export function performedActions(recorded: RecordingTelemetry): unknown[] {
  return recorded.events
    .filter((event) => event.type === 'action_performed')
    .map((event) => event.payload);
}
