import type { RetryRefusal, RowRefusal, TimedRefusal } from '@features/download/core/retry';
import {
  msToNextSecond,
  refusalOf,
  refusalText,
  refusalWords,
  refusedAt,
  spokenRefusal,
} from '@features/download/core/retry';
import { ApiError, NetworkFailure } from '@shared/failure';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const BAD_REQUEST = 400;
const NOT_FOUND = 404;
const UNAUTHORIZED = 401;
const CONFLICT = 409;
const TEAPOT = 418;
const TOO_MANY = 429;
const SERVER_ERROR = 500;
const UNAVAILABLE = 503;
const STATUSES = [UNAUTHORIZED, NOT_FOUND, TEAPOT, TOO_MANY, SERVER_ERROR, UNAVAILABLE];

describe('why the server refused a retry', () => {
  it.each<[number, string, RetryRefusal]>([
    [NOT_FOUND, 'catalog.track_not_found', 'not-found'],
    [BAD_REQUEST, 'catalog.invalid_track_id', 'server'],
    [CONFLICT, 'acquisition.retry_not_failed', 'not-failed'],
    [CONFLICT, 'acquisition.job_in_flight', 'already-running'],
    [TOO_MANY, 'acquisition.cooldown_active', 'cooling-down'],
    [TOO_MANY, 'acquisition.rate_limited', 'rate-limited'],
    [TOO_MANY, 'download.rate_limited', 'rate-limited'],
    [UNAVAILABLE, 'acquisition.shutting_down', 'paused'],
    [UNAVAILABLE, 'acquisition.paused', 'paused'],
    [UNAVAILABLE, 'service.unavailable', 'unavailable'],
  ])('reads %i %s, which the retry route sends, as %s', (status, code, refusal) => {
    expect(refusalOf(new ApiError(status, 'x', code))).toBe(refusal);
  });

  it.each<[string, RetryRefusal]>([
    ['download.retry_not_failed', 'not-failed'],
    ['download.job_in_flight', 'already-running'],
    ['download.cooldown_active', 'cooling-down'],
    ['auth.throttled', 'rate-limited'],
    ['download.shutting_down', 'paused'],
    ['download.paused', 'paused'],
    ['auth.unavailable', 'unavailable'],
  ])('reads the code %s as %s, whatever the status is', (code, refusal) => {
    for (const status of STATUSES) {
      expect(refusalOf(new ApiError(status, 'x', code))).toBe(refusal);
    }
  });

  it.each<[number, RetryRefusal]>([
    [UNAUTHORIZED, 'signed-out'],
    [NOT_FOUND, 'not-found'],
    [TOO_MANY, 'rate-limited'],
    [SERVER_ERROR, 'server'],
    [UNAVAILABLE, 'server'],
    [TEAPOT, 'server'],
  ])('reads a bare %i, with no code, as %s', (status, refusal) => {
    expect(refusalOf(new ApiError(status, 'x', undefined))).toBe(refusal);
  });

  it('reads a code it does not know by the status that came with it', () => {
    expect(refusalOf(new ApiError(UNAVAILABLE, 'x', 'brand.new_code'))).toBe('server');
    expect(refusalOf(new ApiError(NOT_FOUND, 'x', 'brand.new_code'))).toBe('not-found');
  });

  it('tells a dropped network from a slow server', () => {
    expect(refusalOf(new NetworkFailure('unreachable', 'x'))).toBe('offline');
    expect(refusalOf(new NetworkFailure('timeout', 'x'))).toBe('timeout');
  });
});

describe('how long the server asks to wait before the next retry', () => {
  const WAIT_MS = 45_000;
  const NOW = 1_000_000;

  function refusedWith(code: string | undefined, waitMs: number | undefined) {
    return refusalOf(new ApiError(TOO_MANY, 'x', code, undefined, { waitMs }));
  }

  it.each([
    ['the refusal acquisition.cooldown_active', 'acquisition.cooldown_active', 'cooling-down'],
    ['the refusal download.cooldown_active', 'download.cooldown_active', 'cooling-down'],
    ['the refusal acquisition.rate_limited', 'acquisition.rate_limited', 'rate-limited'],
    ['the refusal auth.throttled', 'auth.throttled', 'rate-limited'],
    ['a 429 with no code', undefined, 'rate-limited'],
  ])('comes with %s', (_what, code, kind) => {
    expect(refusedWith(code, WAIT_MS)).toEqual({ kind, waitMs: WAIT_MS });
  });

  it.each([
    ['no wait', undefined],
    ['a wait of 0', 0],
  ])('is left out when the server sends %s', (_what, waitMs) => {
    expect(refusedWith('download.cooldown_active', waitMs)).toBe('cooling-down');
  });

  it('is left out of a refusal that no wait can end', () => {
    expect(refusedWith('download.paused', WAIT_MS)).toBe('paused');
    expect(refusedWith('download.job_in_flight', WAIT_MS)).toBe('already-running');
  });

  it.each([
    { waitMs: 1, wait: '1 second' },
    { waitMs: 1_000, wait: '1 second' },
    { waitMs: 1_001, wait: '2 seconds' },
    { waitMs: 45_000, wait: '45 seconds' },
    { waitMs: 90_000, wait: '90 seconds' },
    { waitMs: 90_001, wait: '2 minutes' },
    { waitMs: 120_000, wait: '2 minutes' },
    { waitMs: 120_001, wait: '3 minutes' },
  ])('is said for $waitMs ms as $wait', ({ waitMs, wait }) => {
    expect(refusalText(refusedAt({ kind: 'cooling-down', waitMs }, NOW), NOW)).toBe(
      `This song was tried a moment ago. Retry in ${wait}.`,
    );
    expect(refusalText(refusedAt({ kind: 'rate-limited', waitMs }, NOW), NOW)).toBe(
      `Too many retries just now. Retry in ${wait}.`,
    );
  });
});

describe('a wait as time passes', () => {
  const NOW = 1_000_000;
  const SECOND_MS = 1_000;
  const WAIT_MS = 45_000;
  const waiting = { kind: 'cooling-down', waitMs: WAIT_MS, endsAt: NOW + WAIT_MS } as const;
  function inWords(wait: string): string {
    return `This song was tried a moment ago. Retry in ${wait}.`;
  }

  it.each([
    { after: 999, words: inWords('45 seconds') },
    { after: 1_000, words: inWords('44 seconds') },
    { after: 44_999, words: inWords('1 second') },
    { after: WAIT_MS, words: 'This song was tried a moment ago. You can retry now.' },
    { after: 3_600_000, words: 'This song was tried a moment ago. You can retry now.' },
  ])('reads "$words" $after ms after the answer', ({ after, words }) => {
    expect(refusalText(waiting, NOW + after)).toBe(words);
  });

  it('says that too many retries are over in words of its own', () => {
    const limited = { kind: 'rate-limited', waitMs: WAIT_MS, endsAt: NOW } as const;

    expect(refusalText(limited, NOW)).toBe('There were too many retries. You can retry now.');
  });

  it.each([
    { after: 0, words: inWords('45 seconds') },
    { after: 1_000, words: '' },
    { after: 44_999, words: '' },
    { after: WAIT_MS, words: 'You can retry now.' },
  ])('is spoken as "$words" $after ms after the answer', ({ after, words }) => {
    expect(spokenRefusal(waiting, NOW + after)).toBe(words);
  });

  it('changes its words once a second at most, and only then, for any wait up to 90 s', () => {
    const moments = fc
      .integer({ min: 1, max: 90_000 })
      .chain((waitMs) => fc.tuple(fc.constant(waitMs), fc.integer({ min: 0, max: waitMs - 1 })));
    fc.assert(
      fc.property(moments, fc.constantFrom('cooling-down', 'rate-limited'), readsEachSecond),
    );

    function readsEachSecond([waitMs, after]: [number, number], kind: TimedRefusal['kind']) {
      const refusal = refusedAt({ kind, waitMs }, NOW);
      const shown: string[] = [];
      let now = NOW + after;
      for (let ms = msToNextSecond(refusal, now); ms !== null; ms = msToNextSecond(refusal, now)) {
        const words = refusalText(refusal, now);
        expect(ms).toBeGreaterThan(0);
        expect(ms).toBeLessThanOrEqual(SECOND_MS);
        expect(refusalText(refusal, now + ms - 1)).toBe(words);
        shown.push(words);
        now += ms;
      }
      expect(now).toBe(NOW + waitMs);
      expect(new Set(shown).size).toBe(Math.ceil((waitMs - after) / SECOND_MS));
      expect(refusalText(refusal, now)).toContain('You can retry now.');
    }
  });
});

describe('why a retry was refused, in words', () => {
  it.each<[RowRefusal, string]>([
    ['already-running', 'This song is already downloading. You can follow it in your downloads.'],
    ['not-failed', 'This song is no longer marked as failed, so there is nothing to retry.'],
    ['cooling-down', 'This song was tried a moment ago. Wait a little, then retry.'],
    ['rate-limited', 'Too many retries just now. Wait a moment, then retry.'],
    ['paused', 'Downloads are paused right now. Retry later.'],
    ['unavailable', 'The service is unavailable right now. Retry in a moment.'],
    ['not-found', 'This song is no longer in your library. Save it again to get it.'],
    ['signed-out', 'Your session has ended. Sign in again, then retry.'],
    [
      'offline',
      'You seem to be offline, so the retry may not have been sent. Check the connection, then retry.',
    ],
    [
      'timeout',
      'That took too long, so the retry may or may not have started. Check your downloads before you retry again.',
    ],
    ['server', 'Something went wrong on our side. Retry in a moment.'],
    ['unknown', "Couldn't retry the download. Something went wrong. Try again."],
  ])('says for %s: %s', (refusal, words) => {
    expect(refusalText(refusal, 0)).toBe(words);
  });
});

describe('the words of a refusal for a screen that does not count', () => {
  it.each([
    [
      { kind: 'cooling-down', waitMs: 45_000 },
      'This song was tried a moment ago. Retry in 45 seconds.',
    ],
    ['not-failed', 'This song is no longer marked as failed, so there is nothing to retry.'],
  ] as const)('are those of the row at the moment of the refusal: %j', (refusal, words) => {
    expect(refusalWords(refusal)).toBe(words);
  });
});
