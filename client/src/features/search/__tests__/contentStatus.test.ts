import { ApiError, NetworkError, type ApiErrorCode } from '@shared/failure';

import {
  contentFailure,
  failFastOnSettledContentFailure,
} from '@features/search/core/contentStatus';

const NOT_FOUND = 404;
const BAD_GATEWAY = 502;
const SERVICE_UNAVAILABLE = 503;
const GATEWAY_TIMEOUT = 504;
const RETRY_LIMIT = 2;
const FAILURES_PAST_LIMIT = 3;
const MANY_FAILURES = 99;

describe('isSettledContentFailure', () => {
  it.each<[number, ApiErrorCode]>([
    [NOT_FOUND, 'discovery.content_unserved'],
    [GATEWAY_TIMEOUT, 'discovery.provider_timeout'],
    [SERVICE_UNAVAILABLE, 'discovery.provider_rate_limited'],
    [SERVICE_UNAVAILABLE, 'discovery.provider_circuit_open'],
    [BAD_GATEWAY, 'discovery.provider_error'],
  ])('is settled for %i %s', (status, code) => {
    expect(contentFailure(true, new ApiError(status, 'x', code), undefined)).toBe('settled');
  });

  it.each([
    ['a 5xx with an unrelated code', new ApiError(SERVICE_UNAVAILABLE, 'x', 'internal')],
    ['a 5xx without a code', new ApiError(SERVICE_UNAVAILABLE, 'x')],
    ['a network failure', new NetworkError('timeout', 'x')],
    ['a non-error value', 'boom'],
  ])('is not settled for %s', (_label, error) => {
    expect(contentFailure(true, error, undefined)).toBe('transient');
  });
});

describe('failFastOnSettledContentFailure', () => {
  const settled = new ApiError(SERVICE_UNAVAILABLE, 'x', 'discovery.provider_circuit_open');
  const other = new ApiError(SERVICE_UNAVAILABLE, 'x', 'internal');

  it('never retries a settled content failure, whatever the fallback', () => {
    expect(failFastOnSettledContentFailure(true)(0, settled)).toBe(false);
    expect(failFastOnSettledContentFailure(() => true)(0, settled)).toBe(false);
  });

  it('defers to a function fallback for other failures', () => {
    const fallback = jest.fn((count: number) => count < RETRY_LIMIT);

    expect(failFastOnSettledContentFailure(fallback)(1, other)).toBe(true);
    expect(failFastOnSettledContentFailure(fallback)(RETRY_LIMIT, other)).toBe(false);
    expect(fallback).toHaveBeenCalledWith(1, other);
  });

  it('reads boolean, number and unset fallbacks the way react-query does', () => {
    expect(failFastOnSettledContentFailure(false)(0, other)).toBe(false);
    expect(failFastOnSettledContentFailure(true)(MANY_FAILURES, other)).toBe(true);
    expect(failFastOnSettledContentFailure(1)(0, other)).toBe(true);
    expect(failFastOnSettledContentFailure(1)(1, other)).toBe(false);
    expect(failFastOnSettledContentFailure(undefined)(RETRY_LIMIT, other)).toBe(true);
    expect(failFastOnSettledContentFailure(undefined)(FAILURES_PAST_LIMIT, other)).toBe(false);
  });
});

describe('isContentError', () => {
  it('is an error when the query itself failed, whatever the response', () => {
    expect(contentFailure(true, undefined, undefined)).not.toBeNull();
    expect(contentFailure(true, undefined, { status: 'ok' })).not.toBeNull();
  });

  it.each(['timeout', 'rate_limited', 'circuit_open', 'error'] as const)(
    'treats a %s provider status as an error',
    (status) => {
      expect(contentFailure(false, undefined, { status })).not.toBeNull();
    },
  );

  it('is not an error for a healthy response', () => {
    expect(contentFailure(false, undefined, { status: 'ok' })).toBeNull();
  });

  it('is not an error before a response arrives', () => {
    expect(contentFailure(false, undefined, undefined)).toBeNull();
    expect(contentFailure(false, undefined, null)).toBeNull();
  });
});

describe('contentFailure', () => {
  it.each([
    ['unserved content', new ApiError(NOT_FOUND, 'x', 'discovery.content_unserved')],
    [
      'a settled provider failure',
      new ApiError(SERVICE_UNAVAILABLE, 'x', 'discovery.provider_circuit_open'),
    ],
  ])('is settled for %s', (_label, error) => {
    expect(contentFailure(true, error, undefined)).toBe('settled');
  });

  it.each([
    ['a dropped connection', new NetworkError('transport', 'x')],
    ['a 5xx without a discovery code', new ApiError(SERVICE_UNAVAILABLE, 'x', 'internal')],
  ])('is transient for %s', (_label, error) => {
    expect(contentFailure(true, error, undefined)).toBe('transient');
  });

  it.each(['timeout', 'rate_limited', 'circuit_open', 'error'] as const)(
    'is transient for a %s provider status on a successful response',
    (status) => {
      expect(contentFailure(false, null, { status })).toBe('transient');
    },
  );

  it('is null when nothing failed', () => {
    expect(contentFailure(false, null, { status: 'ok' })).toBeNull();
    expect(contentFailure(false, null, undefined)).toBeNull();
  });
});
