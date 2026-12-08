import { describe, expect, it } from 'vitest';
import { ApiError, NetworkFailure } from '@shared/failure';
import { refusalOf, refusalText } from '@features/download/core/retry';
import type { RetryRefusal } from '@features/download/core/retry';

const CONFLICT = 409;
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
