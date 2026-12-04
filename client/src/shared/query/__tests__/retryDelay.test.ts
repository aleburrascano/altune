import fc from 'fast-check';

import { ApiError, NetworkError } from '@shared/failure';
import { createTransientRetryOptions } from '@shared/query';
import { transientRetryOptions } from '@testing/transientRetryOptions';

const RETRY_BACKOFF_BASE_MS = 1_000;
const RETRY_BACKOFF_CAP_MS = 30_000;

const ATTEMPTS_IN_A_SESSION = [0, 1, 2, 3, 4];
const DOUBLING = 2;
const ATTEMPTS_PAST_THE_CAP = 10;
const SAMPLES_PER_ATTEMPT = 20;
const A_MIDDLE_ATTEMPT = 3;

function retryDelayMs(failureCount: number, random: number): number {
  return createTransientRetryOptions({ random: () => random }).retryDelay(failureCount, undefined);
}

function scheduleForOneClient(): number[] {
  return ATTEMPTS_IN_A_SESSION.map((failureCount) =>
    transientRetryOptions.retryDelay(failureCount, undefined),
  );
}

describe('jitter: clients that fail together do not retry together', () => {
  it('spreads the wait for one attempt number across many values instead of one', () => {
    const waits = new Set(
      Array.from({ length: 100 }, () =>
        transientRetryOptions.retryDelay(A_MIDDLE_ATTEMPT, undefined),
      ),
    );

    expect(waits.size).toBeGreaterThan(1);
  });

  it('gives two clients different retry schedules for the same run of failures', () => {
    const [first, second] = [scheduleForOneClient(), scheduleForOneClient()];

    expect(first).not.toEqual(second);
  });
});

describe('law: retryDelayMs is exponential, jittered into [ceiling/2, ceiling], and capped', () => {
  it('starts at the base ceiling and doubles per failed attempt', () => {
    expect(retryDelayMs(0, 0)).toBe(RETRY_BACKOFF_BASE_MS / 2);
    expect(retryDelayMs(0, 1)).toBe(RETRY_BACKOFF_BASE_MS);
    expect(retryDelayMs(2, 1)).toBe(RETRY_BACKOFF_BASE_MS * 4);
  });

  it('treats a negative failure count as the first attempt', () => {
    expect(retryDelayMs(-1, 1)).toBe(RETRY_BACKOFF_BASE_MS);
  });

  it('never exceeds the cap however many attempts have failed', () => {
    for (const failureCount of [20, 31, 1000]) {
      expect(retryDelayMs(failureCount, 0)).toBe(RETRY_BACKOFF_CAP_MS / 2);
      expect(retryDelayMs(failureCount, 0.999999)).toBeLessThanOrEqual(RETRY_BACKOFF_CAP_MS);
    }
  });

  it('holds for any attempt number and any sample in [0, 1)', () => {
    fc.assert(
      fc.property(
        fc.integer({ min: -5, max: 60 }),
        fc.double({ min: 0, max: 1, maxExcluded: true, noNaN: true }),
        (failureCount, random) => {
          const ceiling = retryDelayMs(failureCount, 1);
          const nextCeiling = retryDelayMs(failureCount + 1, 1);

          const delay = retryDelayMs(failureCount, random);

          expect(delay).toBeGreaterThanOrEqual(ceiling / 2);
          expect(delay).toBeLessThanOrEqual(ceiling);
          expect(delay).toBeLessThanOrEqual(RETRY_BACKOFF_CAP_MS);
          if (failureCount >= 0) {
            expect(nextCeiling).toBe(Math.min(ceiling * DOUBLING, RETRY_BACKOFF_CAP_MS));
          } else {
            expect(ceiling).toBe(RETRY_BACKOFF_BASE_MS);
          }
        },
      ),
    );
  });
});

describe('the app-wide QueryClient retries on the jittered schedule', () => {
  it('waits within the jitter band of retryDelayMs for each failed attempt', () => {
    for (const failureCount of [...ATTEMPTS_IN_A_SESSION, ATTEMPTS_PAST_THE_CAP]) {
      for (let sample = 0; sample < SAMPLES_PER_ATTEMPT; sample += 1) {
        const delay = transientRetryOptions.retryDelay(failureCount, undefined);

        expect(delay).toBeGreaterThanOrEqual(retryDelayMs(failureCount, 0));
        expect(delay).toBeLessThanOrEqual(retryDelayMs(failureCount, 1));
      }
    }
  });
});

describe('the app-wide QueryClient retries only transient failures, at most five times', () => {
  const { retry } = transientRetryOptions;
  const transient = new NetworkError('transport', 'the API is unreachable');

  const RETRIES = 5;
  const NOT_FOUND = 404;

  it('retries a transient failure for the first five failed attempts', () => {
    expect(ATTEMPTS_IN_A_SESSION.map((failureCount) => retry(failureCount, transient))).toEqual(
      ATTEMPTS_IN_A_SESSION.map(() => true),
    );
    expect(ATTEMPTS_IN_A_SESSION).toHaveLength(RETRIES);
  });

  it('gives up on the fifth failure and after it', () => {
    expect(retry(RETRIES, transient)).toBe(false);
    expect(retry(RETRIES + 1, transient)).toBe(false);
  });

  it('never retries a failure that a retry cannot fix', () => {
    expect(retry(0, new ApiError(NOT_FOUND, 'not found'))).toBe(false);
    expect(retry(0, new Error('bug'))).toBe(false);
  });
});

const TOO_MANY_REQUESTS = 429;
const ASKED_MS = 4_000;
const AN_HOUR_MS = 3_600_000;
const FLOOR_MS = 1_000;
const SPREAD = 0.25;
const ALMOST_ONE = 0.999999;

function askedBy(retryAfterMs: number): ApiError {
  return new ApiError(TOO_MANY_REQUESTS, 'x', undefined, undefined, { retryAfterMs });
}

function delayWith(random: number, error: ApiError): number {
  return createTransientRetryOptions({ random: () => random }).retryDelay(0, error);
}

describe('a server-asked delay', () => {
  it('replaces the backoff and is never earlier than the server asked', () => {
    expect(delayWith(0, askedBy(ASKED_MS))).toBe(ASKED_MS);
  });

  it('spreads clients told the same delay over a quarter more, so they do not retry together', () => {
    const latest = delayWith(ALMOST_ONE, askedBy(ASKED_MS));

    expect(latest).toBeGreaterThan(ASKED_MS);
    expect(latest).toBeLessThanOrEqual(ASKED_MS * (1 + SPREAD));
  });

  it('never retries at once when the server asks for zero seconds', () => {
    expect(delayWith(0, askedBy(0))).toBe(FLOOR_MS);
  });

  it('is capped so a hostile header cannot park the client', () => {
    expect(delayWith(0, askedBy(AN_HOUR_MS))).toBe(RETRY_BACKOFF_CAP_MS);
    expect(delayWith(ALMOST_ONE, askedBy(AN_HOUR_MS))).toBeLessThanOrEqual(
      RETRY_BACKOFF_CAP_MS * (1 + SPREAD),
    );
  });
});
