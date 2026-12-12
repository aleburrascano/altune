import {
  beginResultsShown,
  beginSearchSubmitted,
  beginSigninSubmitted,
  buildFailureShown,
  buildScreenView,
  continueResultsShown,
  endSearchEnded,
  endSessionEstablished,
  idOf,
  type JourneyEnv,
  sessionOf,
} from '@generated/events.generated';
import {
  catalogEvents,
  fieldsAt,
  flagAt,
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
  isOpenEvent,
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

describe('the event types: the event catalog', () => {
  it('has every event of the catalog', () => {
    expect([...EVENT_TYPES]).toEqual(catalogEvents().map((event) => textAt(event, 'name')));
  });
});

describe('which events go without a session: the cases shared with the Swift app', () => {
  it.each(namedCases('outbox.json', 'open'))('%s', (_name, row) => {
    const payload: Record<string, string> = {};
    if (typeof row.screen === 'string') payload.screen = row.screen;
    if (typeof row.area === 'string') payload.area = row.area;
    const event: ClientEvent = { type: typeOf(textAt(row, 'type')), payload };
    expect(isOpenEvent(event, flagAt(row, 'signedIn'))).toBe(flagAt(row, 'expectOpen'));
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

const STEP_MS = 30;
const SECOND_STEP_MS = 45;
const EXPLICIT_STEP_MS = 7;
const BEYOND_THE_LIMIT_MS = 90_000_000;
const STEP_LIMIT_MS = 86_400_000;

describe('the steps a journey times on the way to its end', () => {
  it('measures a step on the injected clock, returns what it ran, and sends it with the end event', () => {
    const clock = fakeEnv();
    const started = beginSigninSubmitted(clock.env);
    const answer = started.journey.timed('validate_form_ms', () => {
      clock.advance(STEP_MS);
      return 'valid';
    });
    clock.advance(SECOND_STEP_MS);
    expect(answer).toBe('valid');
    expect(endSessionEstablished(started.journey)?.payload).toEqual({
      validate_form_ms: STEP_MS,
      elapsed_ms: STEP_MS + SECOND_STEP_MS,
    });
  });

  it('times an async step until it settles, and still records one that threw', async () => {
    const clock = fakeEnv();
    const started = beginSigninSubmitted(clock.env);
    await started.journey.timed('token_request_ms', async () => {
      clock.advance(STEP_MS);
      await Promise.resolve();
    });
    expect(() =>
      started.journey.timed('persist_session_ms', () => {
        clock.advance(SECOND_STEP_MS);
        throw new Error('storage is full');
      }),
    ).toThrow('storage is full');
    expect(endSessionEstablished(started.journey)?.payload).toMatchObject({
      token_request_ms: STEP_MS,
      persist_session_ms: SECOND_STEP_MS,
    });
  });

  it('lets a field the caller names win over the timed step, and caps a step at its limit', () => {
    const clock = fakeEnv();
    const started = beginSigninSubmitted(clock.env);
    started.journey.timed('validate_form_ms', () => {
      clock.advance(BEYOND_THE_LIMIT_MS);
    });
    started.journey.timed('route_to_library_ms', () => {
      clock.advance(STEP_MS);
    });
    const ended = endSessionEstablished(started.journey, { route_to_library_ms: EXPLICIT_STEP_MS });
    expect(ended?.payload).toMatchObject({
      validate_form_ms: STEP_LIMIT_MS,
      route_to_library_ms: EXPLICIT_STEP_MS,
    });
  });

  it('keeps a timed step when the caller names the field as undefined', () => {
    const clock = fakeEnv();
    const started = beginSigninSubmitted(clock.env);
    started.journey.timed('validate_form_ms', () => {
      clock.advance(STEP_MS);
    });
    const ended = endSessionEstablished(started.journey, { validate_form_ms: undefined });
    expect(ended?.payload).toMatchObject({ validate_form_ms: STEP_MS });
  });
});

describe('an event that ends one journey and starts another', () => {
  it('sends one event with the first elapsed_ms, and the next journey keeps the correlation id', () => {
    const clock = fakeEnv();
    const search = beginSearchSubmitted(clock.env);
    clock.advance(FIRST_TICK_MS);
    const shown = continueResultsShown(search.journey, clock.env);
    const ended = shown && endSearchEnded(shown.journey);
    expect(shown?.event).toEqual({
      type: 'results_shown',
      correlation_id: 'journey-1',
      payload: { elapsed_ms: WHOLE_FIRST_TICK_MS },
    });
    expect(ended?.correlation_id).toBe('journey-1');
    expect(shown && endSearchEnded(shown.journey)).toBeUndefined();
  });

  it('sends nothing when the first journey already ended', () => {
    const clock = fakeEnv();
    const search = beginSearchSubmitted(clock.env);
    expect(continueResultsShown(search.journey, clock.env)).toBeDefined();
    expect(continueResultsShown(search.journey, clock.env)).toBeUndefined();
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
    const started = beginResultsShown(
      fakeEnv().env,
      { results: [{ provider: null, position: 0 }] },
      's-1',
    );

    expect(started.event).toEqual({
      type: 'results_shown',
      search_id: 's-1',
      correlation_id: 'journey-1',
      payload: { results: [{ provider: null, position: 0 }] },
    });
  });

  it('refuses an id with a character the server would refuse', () => {
    expect(() => idOf('track_id', 'a b')).toThrow(RangeError);
    expect(idOf('track_id', 'abc-1')).toBe('abc-1');
  });
});
