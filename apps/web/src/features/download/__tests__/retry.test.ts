import type { RetryRefusal } from '@features/download/core/retry';
import { refusalOf, refusalText } from '@features/download/core/retry';
import { ApiError, NetworkFailure } from '@shared/failure';
import { describe, expect, it } from 'vitest';

const BAD_REQUEST = 400;
const NOT_FOUND = 404;
const CONFLICT = 409;
const TOO_MANY = 429;
const UNAVAILABLE = 503;
const THREE_DIGIT_NUMBER = /\b\d{3}\b/;

const ALL_REFUSALS: readonly RetryRefusal[] = [
  'already-running',
  'not-failed',
  'cooling-down',
  'rate-limited',
  'paused',
  'unavailable',
  'not-found',
  'signed-out',
  'offline',
  'timeout',
  'server',
  'unknown',
];

describe('refusalOf', () => {
  it('prefers the documented code over the bare status', () => {
    expect(refusalOf(new ApiError(CONFLICT, 'x', 'download.retry_not_failed'))).toBe('not-failed');
    expect(refusalOf(new ApiError(UNAVAILABLE, 'x', 'acquisition.paused'))).toBe('paused');
  });

  it.each<[number, string, RetryRefusal]>([
    [NOT_FOUND, 'catalog.track_not_found', 'not-found'],
    [BAD_REQUEST, 'catalog.invalid_track_id', 'unknown'],
    [CONFLICT, 'acquisition.retry_not_failed', 'not-failed'],
    [CONFLICT, 'acquisition.job_in_flight', 'already-running'],
    [TOO_MANY, 'acquisition.cooldown_active', 'cooling-down'],
    [TOO_MANY, 'acquisition.rate_limited', 'rate-limited'],
    [UNAVAILABLE, 'acquisition.shutting_down', 'paused'],
    [UNAVAILABLE, 'acquisition.paused', 'paused'],
    [UNAVAILABLE, 'service.unavailable', 'unavailable'],
  ])('reads %i %s, which the retry route sends, as %s', (status, code, refusal) => {
    expect(refusalOf(new ApiError(status, 'x', code))).toBe(refusal);
  });

  it('falls back to the status kind for a code it does not know', () => {
    expect(refusalOf(new ApiError(UNAVAILABLE, 'x', 'brand.new_code'))).toBe('server');
  });

  it('tells a dropped network from a slow server', () => {
    expect(refusalOf(new NetworkFailure('unreachable', 'x'))).toBe('offline');
    expect(refusalOf(new NetworkFailure('timeout', 'x'))).toBe('timeout');
  });

  it('calls anything else unknown', () => {
    expect(refusalOf(new Error('boom'))).toBe('unknown');
  });
});

describe('refusalText', () => {
  it.each(ALL_REFUSALS)('words %s in a sentence with no status number in it', (refusal) => {
    const text = refusalText(refusal);

    expect(text.endsWith('.')).toBe(true);
    expect(text).not.toMatch(THREE_DIGIT_NUMBER);
  });

  it('does not claim a timed-out or unreachable retry did or did not start', () => {
    expect(refusalText('timeout')).toContain('may or may not have started');
    expect(refusalText('offline')).toContain('may not have been sent');
  });
});
