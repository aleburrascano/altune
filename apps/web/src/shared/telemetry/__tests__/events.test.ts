import {
  beginSigninSubmitted,
  buildFailureShown,
  buildResultsShown,
  buildScreenView,
  endSessionEstablished,
  idOf,
  type JourneyEnv,
  sessionOf,
} from '@generated/events.generated';
import {
  catalogEvents,
  fieldsAt,
  flagAt,
  load,
  namedCases,
  numberAt,
  resolveRepeats,
  textAt,
} from '@shared/telemetry/__tests__/sharedCases';
import type {
  BuiltEvent,
  ClientEvent,
  ClientEventType,
  ScreenName,
} from '@shared/telemetry/core/events';
import {
  EVENT_TYPES,
  eventPath,
  screenOfRoute,
  screenViewEvent,
  toWire,
  WEB_SCREEN_ROUTES,
  withSession,
} from '@shared/telemetry/core/events';
import { makeSessionId, sessionRotates } from '@shared/telemetry/core/session';
import { describe, expect, expectTypeOf, it } from 'vitest';

const EARLY = 1_000;
const LATE = 2_000;
const LOW = 0.25;
const HIGH = 0.75;

function screenNamed(text: string): ScreenName {
  const found = WEB_SCREEN_ROUTES.map(screenOfRoute).find((name) => name === text);
  if (found === undefined) throw new Error(`unknown screen ${text}`);
  return found;
}

function typeOf(text: string): ClientEventType {
  const found = EVENT_TYPES.find((type) => type === text);
  if (found === undefined) throw new Error(`unknown event type ${text}`);
  return found;
}

describe('the event types and their routes: the event catalog', () => {
  const paths = fieldsAt(load('events.json'), 'paths');
  const events = catalogEvents();

  it('has every event of the catalog', () => {
    expect([...EVENT_TYPES]).toEqual(events.map((event) => textAt(event, 'name')));
  });

  it('sends each event to the path of its channel', () => {
    for (const event of events) {
      const channel = textAt(event, 'channel');
      expect(eventPath(typeOf(textAt(event, 'name')))).toBe(textAt(paths, channel));
    }
  });
});

describe('the request body of an event: the cases shared with the Swift app', () => {
  it.each(namedCases('events.json', 'wire'))('%s', (_name, row) => {
    const source = fieldsAt(row, 'event');
    const event: ClientEvent = { ...source, type: typeOf(textAt(source, 'type')) };
    const withId = withSession(event, textAt(row, 'sessionId'));
    const wire = toWire(withId, {
      event_id: textAt(row, 'eventId'),
      client_occurred_at: textAt(row, 'occurredAt'),
    });
    expect(wire).toEqual(row.expect);
  });
});

describe('what the outbox accepts: only what a generated builder returned', () => {
  it('refuses a plain event, and an event whose type was changed after it was built', () => {
    const built = buildScreenView();
    const retyped = { ...built, type: 'play_start' as const };
    expectTypeOf(built).toExtend<BuiltEvent>();
    expectTypeOf(retyped).not.toExtend<BuiltEvent>();
    expectTypeOf<ClientEvent>().not.toExtend<BuiltEvent>();
    expect(built.type).toBe('screen_view');
  });
});

describe('screenViewEvent: the cases shared with the Swift app', () => {
  it.each(namedCases('events.json', 'screenView'))('%s', (_name, row) => {
    expect(screenViewEvent(screenNamed(textAt(row, 'screen')))).toEqual(row.expect);
    expect(resolveRepeats(row.expect)).toEqual(row.expect);
  });
});

describe('when a session rotates: the cases shared with the Swift app', () => {
  it.each(namedCases('events.json', 'session'))('%s', (_name, row) => {
    expect(sessionRotates(numberAt(row, 'lastActivityMs'), numberAt(row, 'nowMs'))).toBe(
      flagAt(row, 'expectRotates'),
    );
  });
});

describe('makeSessionId', () => {
  it('differs by moment and by luck', () => {
    expect(makeSessionId(EARLY, LOW)).not.toBe(makeSessionId(LATE, LOW));
    expect(makeSessionId(EARLY, LOW)).not.toBe(makeSessionId(EARLY, HIGH));
  });
});

const FIRST_TICK_MS = 250.4;
const STEPPED_BACK_MS = -500;
const WHOLE_FIRST_TICK_MS = 250;
const START_MS = 1_000;

interface FakeEnv {
  readonly env: JourneyEnv;
  readonly advance: (ms: number) => void;
}

function fakeEnv(): FakeEnv {
  let now = START_MS;
  return {
    env: { nowMs: () => now, newCorrelationId: () => 'journey-1' },
    advance: (ms) => {
      now += ms;
    },
  };
}

describe('a journey from a start event to its end event', () => {
  it('carries one correlation id and measures elapsed_ms on the injected clock', () => {
    const clock = fakeEnv();
    const started = beginSigninSubmitted(clock.env);
    clock.advance(FIRST_TICK_MS);
    const ended = endSessionEstablished(started.journey, { token_request_ms: 80 });
    expect(started.event.correlation_id).toBe('journey-1');
    expect(ended).toEqual({
      type: 'session_established',
      correlation_id: 'journey-1',
      payload: { token_request_ms: 80, elapsed_ms: WHOLE_FIRST_TICK_MS },
    });
  });

  it('ends once, and a second end sends nothing', () => {
    const clock = fakeEnv();
    const started = beginSigninSubmitted(clock.env);
    expect(endSessionEstablished(started.journey)).toBeDefined();
    expect(endSessionEstablished(started.journey)).toBeUndefined();
  });

  it('never reports a negative elapsed_ms when the clock steps back', () => {
    const clock = fakeEnv();
    const started = beginSigninSubmitted(clock.env);
    clock.advance(STEPPED_BACK_MS);
    expect(endSessionEstablished(started.journey)?.payload).toEqual({ elapsed_ms: 0 });
  });
});

describe('the session marker', () => {
  it('says which events go without a session', () => {
    expect(sessionOf(beginSigninSubmitted(fakeEnv().env).event)).toBe('none');
    expect(sessionOf(buildScreenView())).toBe('required');
  });

  it('decides failure_shown by its area', () => {
    expect(sessionOf(buildFailureShown({ area: 'signin' }))).toBe('none');
    expect(sessionOf(buildFailureShown({ area: 'download' }))).toBe('required');
    expect(sessionOf(buildFailureShown())).toBe('required');
  });
});

describe('typed fields', () => {
  it('keeps an explicit null on the wire and drops an undefined field', () => {
    expect(buildResultsShown({ results: [{ provider: null, position: 0 }] }, 's-1')).toEqual({
      type: 'results_shown',
      search_id: 's-1',
      payload: { results: [{ provider: null, position: 0 }] },
    });
  });

  it('refuses an id with a character the server would refuse', () => {
    expect(() => idOf('track_id', 'a b')).toThrow(RangeError);
    expect(idOf('track_id', 'abc-1')).toBe('abc-1');
  });
});
