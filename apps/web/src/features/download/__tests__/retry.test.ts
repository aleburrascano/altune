import {
  choice,
  namedCases,
  REFUSALS,
  refusalNamed,
} from '@features/download/__tests__/sharedCases';
import type { TimedRefusal } from '@features/download/core/retry';
import {
  msToNextSecond,
  refusalOf,
  refusalText,
  refusalWords,
  refusedAt,
  spokenRefusal,
} from '@features/download/core/retry';
import { textOrNull } from '@shared/apiClient';
import { ApiError, NetworkFailure } from '@shared/failure';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const TOO_MANY = 429;
const KINDS = [
  'unauthorized',
  'not-found',
  'rate-limited',
  'timeout',
  'conflict',
  'rejected',
  'server',
  'offline',
  'no-answer',
] as const;
const STATUS_OF_KIND = {
  unauthorized: 401,
  'not-found': 404,
  'rate-limited': TOO_MANY,
  timeout: 408,
  conflict: 409,
  rejected: 418,
  server: 500,
} as const;

function refusedCall(kind: (typeof KINDS)[number], code: string | null) {
  switch (kind) {
    case 'offline':
      return new NetworkFailure('unreachable', 'x');
    case 'no-answer':
      return new NetworkFailure('timeout', 'x');
    case 'unauthorized':
    case 'not-found':
    case 'rate-limited':
    case 'timeout':
    case 'conflict':
    case 'rejected':
    case 'server':
      return new ApiError(STATUS_OF_KIND[kind], 'x', code ?? undefined);
  }
}

describe('why the server refused a retry: the cases shared with the Swift app', () => {
  const shapes = [['name', 'code', 'kind', 'refusal']];

  it.each(namedCases('refusal-codes.json', { shapes }))('%s', (_name, test) => {
    const call = refusedCall(choice(test.kind, KINDS, 'kind'), textOrNull(test.code, 'code'));

    expect(refusalOf(call)).toBe(refusalNamed(test.refusal));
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

describe('why a retry was refused, in words: the cases shared with the Swift app', () => {
  const rows = namedCases('refusal-codes.json', {
    key: 'words',
    shapes: [['name', 'refusal', 'words']],
  });

  it('has words for every refusal', () => {
    expect(rows.map(([, { refusal }]) => refusal).sort()).toEqual([...REFUSALS].sort());
  });

  it.each(rows)('%s', (_name, { refusal, words }) => {
    expect(refusalText(refusalNamed(refusal), 0)).toBe(words);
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
