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

  function refusedWith(code: string | undefined, waitMs: number | undefined) {
    return refusalOf(new ApiError(TOO_MANY, 'x', code, undefined, { waitMs }));
  }

  it.each([
    ['acquisition.cooldown_active', 'cooling-down'],
    ['download.cooldown_active', 'cooling-down'],
    ['acquisition.rate_limited', 'rate-limited'],
    ['auth.throttled', 'rate-limited'],
    [undefined, 'rate-limited'],
  ])('comes with the refusal %s', (code, kind) => {
    expect(refusedWith(code, WAIT_MS)).toEqual({ kind, waitMs: WAIT_MS });
  });

  it.each([undefined, 0])('is left out when the server sends %s', (waitMs) => {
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
    expect(refusalText({ kind: 'cooling-down', waitMs })).toBe(
      `This song was tried a moment ago. Retry in ${wait}.`,
    );
    expect(refusalText({ kind: 'rate-limited', waitMs })).toBe(
      `Too many retries just now. Retry in ${wait}.`,
    );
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
