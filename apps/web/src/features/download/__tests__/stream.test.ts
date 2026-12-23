import { namedCases } from '@features/download/__tests__/sharedCases';
import type { Connection, ConnectionEvent } from '@features/download/core/stream';
import {
  FIRST_CONNECTION,
  hasLostEvents,
  nextConnection,
  reconnectDelayMs,
  waitAskedMs,
} from '@features/download/core/stream';
import { numberOf, textOrNull } from '@shared/apiClient';
import { waitMsOf } from '@shared/failure';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

describe('the wait before a reconnect: the cases shared with the Swift app', () => {
  const shapes = [['name', 'attempt', 'minimumMs', 'random', 'expectMs']];

  it.each(namedCases('stream.json', { key: 'reconnectDelay', shapes }))('%s', (_name, test) => {
    expect(
      reconnectDelayMs(
        numberOf(test.attempt, 'attempt'),
        numberOf(test.minimumMs, 'minimumMs'),
        numberOf(test.random, 'random'),
      ),
    ).toBe(numberOf(test.expectMs, 'expectMs'));
  });
});

describe('the wait before a reconnect, over every input', () => {
  const SHORTEST_MS = 1_000;
  const LONGEST_MS = 37_500;
  const FIVE_MINUTES_MS = 300_000;
  const attempts = fc.nat({ max: 200 });
  const anyRandom = fc.double({ min: 0, max: 1, maxExcluded: true, noNaN: true });

  it('stays between 1 s and 37.5 s when the server asks for no wait', () => {
    fc.assert(
      fc.property(attempts, anyRandom, (attempt, random) => {
        const wait = reconnectDelayMs(attempt, 0, random);

        expect(wait).toBeGreaterThanOrEqual(SHORTEST_MS);
        expect(wait).toBeLessThanOrEqual(LONGEST_MS);
      }),
    );
  });

  it('is never shorter than the server asks, and never longer than 37.5 s unless the server asks for more', () => {
    fc.assert(
      fc.property(
        attempts,
        fc.nat({ max: FIVE_MINUTES_MS }),
        anyRandom,
        (attempt, asked, random) => {
          const wait = reconnectDelayMs(attempt, asked, random);

          expect(wait).toBeGreaterThanOrEqual(asked);
          expect(wait).toBeLessThanOrEqual(Math.max(asked, LONGEST_MS));
        },
      ),
    );
  });

  it('reads any Retry-After as 0 to 5 minutes', () => {
    const seconds = fc.integer().map(String);
    const dates = fc.date({ noInvalidDate: true }).map((date) => date.toUTCString());

    fc.assert(
      fc.property(fc.oneof(fc.string(), seconds, dates), fc.nat(), (header, now) => {
        const wait = waitAskedMs(waitMsOf(header, now));

        expect(wait).toBeGreaterThanOrEqual(0);
        expect(wait).toBeLessThanOrEqual(FIVE_MINUTES_MS);
      }),
    );
  });
});

describe('the wait the server asks for: the cases shared with the Swift app', () => {
  const shapes = [['name', 'header', 'nowMs', 'expectMs']];

  it.each(namedCases('stream.json', { key: 'retryAfter', shapes }))('%s', (_name, test) => {
    const header = textOrNull(test.header, 'header');
    const asked = waitMsOf(header, numberOf(test.nowMs, 'nowMs'));

    expect(waitAskedMs(asked)).toBe(numberOf(test.expectMs, 'expectMs'));
  });
});

describe('whether events were lost for good', () => {
  it.each<[string, Connection, string, boolean]>([
    ['yes after a break with no event to resume from', { phase: 'opening', errors: 1 }, '', true],
    [
      'no after a break with an event to resume from',
      { phase: 'opening', errors: 1 },
      'evt-1',
      false,
    ],
    ['no on the first connection', FIRST_CONNECTION, '', false],
  ])('%s', (_what, opened, lastEventId, lost) => {
    expect(hasLostEvents(opened, lastEventId)).toBe(lost);
  });
});

describe('the state of the connection', () => {
  it.each<[string, readonly ConnectionEvent[], Connection]>([
    ['is live at the first bytes', ['heard'], { phase: 'live' }],
    ['counts each failure in a row', ['broke', 'due', 'broke'], { phase: 'waiting', errors: 2 }],
    [
      'keeps the count of failures when it opens again',
      ['broke', 'due'],
      { phase: 'opening', errors: 1 },
    ],
    [
      'counts afresh once it was live',
      ['broke', 'due', 'heard', 'broke'],
      { phase: 'waiting', errors: 1 },
    ],
    ['stays stopped whatever comes', ['stopped', 'heard', 'broke', 'due'], { phase: 'stopped' }],
  ])('%s', (_what, events, expected) => {
    expect(events.reduce(nextConnection, FIRST_CONNECTION)).toEqual(expected);
  });
});
