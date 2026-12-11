import {
  beginSearchSubmitted,
  beginSigninSubmitted,
  buildFailureShown,
  buildResultsShown,
  buildScreenView,
  continueResultsShown,
  endSearchEnded,
  endSessionEstablished,
  idOf,
  type JourneyEnv,
  sessionOf,
} from '@generated/events.generated';
import { describe, expect, it } from 'vitest';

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
