import type { RetryRefusal } from '@features/download/core/retry';
import { refusalOf, refusalText } from '@features/download/core/retry';
import { ApiError, NetworkFailure } from '@shared/failure';
import { describe, expect, it } from 'vitest';

const BAD_REQUEST = 400;
const NOT_FOUND = 404;
const UNAUTHORIZED = 401;
const CONFLICT = 409;
const TEAPOT = 418;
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
    [BAD_REQUEST, 'catalog.invalid_track_id', 'server'],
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

  it.each<[string, RetryRefusal]>([
    ['download.retry_not_failed', 'not-failed'],
    ['download.job_in_flight', 'already-running'],
    ['download.cooldown_active', 'cooling-down'],
    ['auth.throttled', 'rate-limited'],
    ['download.shutting_down', 'paused'],
    ['download.paused', 'paused'],
    ['auth.unavailable', 'unavailable'],
  ])('reads %s, which another route sends, as %s', (code, refusal) => {
    expect(refusalOf(new ApiError(CONFLICT, 'x', code))).toBe(refusal);
  });

  it.each<[number, RetryRefusal]>([
    [UNAUTHORIZED, 'signed-out'],
    [NOT_FOUND, 'not-found'],
    [TOO_MANY, 'rate-limited'],
    [UNAVAILABLE, 'server'],
    [TEAPOT, 'server'],
  ])('reads a bare %i, with no code, as %s', (status, refusal) => {
    expect(refusalOf(new ApiError(status, 'x', undefined))).toBe(refusal);
  });

  it('falls back to the status kind for a code it does not know', () => {
    expect(refusalOf(new ApiError(UNAVAILABLE, 'x', 'brand.new_code'))).toBe('server');
  });

  it('tells a dropped network from a slow server', () => {
    expect(refusalOf(new NetworkFailure('unreachable', 'x'))).toBe('offline');
    expect(refusalOf(new NetworkFailure('timeout', 'x'))).toBe('timeout');
  });
});

describe('why a retry was refused, in words', () => {
  it.each<[RetryRefusal, string]>([
    [
      'already-running',
      'This song is already being downloaded. Watch the downloads bar for progress.',
    ],
    ['not-failed', 'This song is no longer marked as failed, so there is nothing to retry.'],
    [
      'cooling-down',
      'This song was tried a moment ago and is cooling down. Wait a little, then retry.',
    ],
    ['rate-limited', 'Too many retries just now. Wait a moment, then retry.'],
    ['paused', 'Downloads are paused or restarting on the server. Retry later.'],
    ['unavailable', 'The service is unavailable right now. Retry in a moment.'],
    ['not-found', 'This song is no longer in your library.'],
    ['signed-out', 'Your session has ended. Sign in again, then retry.'],
    [
      'offline',
      'You seem to be offline, so the retry may not have been sent. Check the connection, then retry.',
    ],
    [
      'timeout',
      'The server took too long to answer, so the retry may or may not have started. Check the downloads bar before retrying again.',
    ],
    ['server', 'The server could not restart this download. Retry in a moment.'],
    ['unknown', "Couldn't retry the download. Something went wrong. Try again."],
  ])('says for %s: %s', (refusal, words) => {
    expect(refusalText(refusal)).toBe(words);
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
