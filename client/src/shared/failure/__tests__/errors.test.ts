import fc from 'fast-check';
import {
  ApiError,
  NetworkError,
  correlationIdOf,
  httpStatusOf,
  isAbort,
  isRetryable,
  isSessionFetchFailure,
  isNetworkError,
  kindOfStatus,
  HTTP_CLIENT_ERROR_STATUS,
  HTTP_SERVER_ERROR_STATUS,
  HTTP_TOO_MANY_REQUESTS,
} from '@shared/failure';

const SERVER_FAULT = HTTP_SERVER_ERROR_STATUS;
const JUST_BELOW_RATE_LIMIT = 428;
const JUST_ABOVE_RATE_LIMIT = 430;
const LAST_CLIENT_ERROR = 499;
const NOT_IMPLEMENTED = 501;
const SERVICE_UNAVAILABLE = 503;
const ARBITRARY_NUMBER = 42;
const BAD_GATEWAY = 502;
const UNAUTHORIZED = 401;
const SHORT_CHAIN = 3;
const CHAIN_WITHIN_CAP = 7;
const CHAIN_BEYOND_CAP = 20;

describe('isRetryable — consumed by the QueryClient predicate (retry: (n, error) => isRetryable(error) && n < 5)', () => {
  it('ApiError carries the "ApiError" discriminator alongside its status, the same way NetworkError carries "NetworkError"', () => {
    const error = new ApiError(SERVER_FAULT, 'x');
    expect(error).toMatchObject({ name: 'ApiError', status: 500 });
  });

  describe('ApiError status ladder', () => {
    it.each<[number, boolean]>([
      [HTTP_CLIENT_ERROR_STATUS, false],
      [JUST_BELOW_RATE_LIMIT, false],
      [HTTP_TOO_MANY_REQUESTS, true],
      [JUST_ABOVE_RATE_LIMIT, false],
      [LAST_CLIENT_ERROR, false],
      [SERVER_FAULT, true],
      [NOT_IMPLEMENTED, true],
      [SERVICE_UNAVAILABLE, true],
    ])('status %i -> retryable: %s', (status, expected) => {
      expect(isRetryable(new ApiError(status, 'x'))).toBe(expected);
    });
  });

  describe('NetworkError', () => {
    it.each<'timeout' | 'transport'>(['timeout', 'transport'])(
      'a NetworkError with failure "%s" is retryable',
      (failure) => {
        expect(isRetryable(new NetworkError(failure, 'x'))).toBe(true);
      },
    );
  });

  it('a bare Error (neither ApiError nor NetworkError) is not retryable', () => {
    expect(isRetryable(new Error('boom'))).toBe(false);
  });

  it.each([null, undefined, 'a string', ARBITRARY_NUMBER, {}])('%p is not retryable', (value) => {
    expect(isRetryable(value)).toBe(false);
  });

  describe('law: an ApiError is retryable iff its status is rate-limited or a server fault', () => {
    it('holds for any generated integer status', () => {
      fc.assert(
        fc.property(fc.integer(), (status) => {
          const kind = kindOfStatus(status);
          const expected = kind === 'rate-limited' || kind === 'server';
          expect(isRetryable(new ApiError(status, 'x'))).toBe(expected);
        }),
      );
    });
  });

  describe('law: a NetworkError is retryable regardless of which failure kind it carries', () => {
    it('holds for both failure kinds', () => {
      fc.assert(
        fc.property(fc.constantFrom<'timeout' | 'transport'>('timeout', 'transport'), (failure) => {
          expect(isRetryable(new NetworkError(failure, 'x'))).toBe(true);
        }),
      );
    });
  });
});

function chainOf(depth: number, tail: unknown): Error {
  let error = new Error('level 0', { cause: tail });
  for (let level = 1; level < depth; level += 1) {
    error = new Error(`level ${level}`, { cause: error });
  }
  return error;
}

describe('correlationIdOf and httpStatusOf — follow the cause chain to the first transport error', () => {
  it('reads the transport error a wrapper carries as its cause', () => {
    const wrapped = new Error('wrapped', {
      cause: new ApiError(BAD_GATEWAY, 'x', undefined, 'corr-1'),
    });
    expect(correlationIdOf(wrapped)).toBe('corr-1');
    expect(httpStatusOf(wrapped)).toBe(BAD_GATEWAY);
  });

  it('stops at the first transport error, never reaching the one it was caused by', () => {
    const deeper = new ApiError(UNAUTHORIZED, 'deeper', undefined, 'corr-deep');
    const first = new NetworkError('transport', 'first', 'corr-first');
    first.cause = deeper;
    const wrapped = new Error('wrapped', { cause: first });

    expect(correlationIdOf(wrapped)).toBe('corr-first');
    expect(httpStatusOf(wrapped)).toBeUndefined();
  });

  it('gives nothing for an error with no transport error in its chain', () => {
    expect(correlationIdOf(chainOf(SHORT_CHAIN, new Error('plain')))).toBeUndefined();
    expect(httpStatusOf(chainOf(SHORT_CHAIN, 'not an error'))).toBeUndefined();
    expect(httpStatusOf(null)).toBeUndefined();
  });

  it('gives up on a chain deeper than the cap', () => {
    const apiError = new ApiError(SERVER_FAULT, 'x', undefined, 'corr-far');
    expect(correlationIdOf(chainOf(CHAIN_WITHIN_CAP, apiError))).toBe('corr-far');
    expect(correlationIdOf(chainOf(CHAIN_BEYOND_CAP, apiError))).toBeUndefined();
    expect(httpStatusOf(chainOf(CHAIN_BEYOND_CAP, apiError))).toBeUndefined();
  });

  it('ends on a chain that loops back on itself', () => {
    const loop = new Error('loop');
    loop.cause = new Error('inner', { cause: loop });
    expect(correlationIdOf(loop)).toBeUndefined();
  });
});

describe('isAbort', () => {
  it.each<[unknown, boolean]>([
    [null, false],
    [undefined, false],
    ['AbortError', false],
    [ARBITRARY_NUMBER, false],
    [{}, false],
    [{ name: 'Error' }, false],
    [{ name: 'abortError' }, false],
    [{ name: 'AbortError' }, true],
  ])('%p -> %s', (value, expected) => {
    expect(isAbort(value)).toBe(expected);
  });
});

describe('isSessionFetchFailure', () => {
  it.each<[unknown, boolean]>([
    [null, false],
    [undefined, false],
    ['AuthRetryableFetchError', false],
    [ARBITRARY_NUMBER, false],
    [{}, false],
    [{ name: 'AuthApiError' }, false],
    [{ name: 'AuthRetryableFetchError' }, true],
  ])('%p -> %s', (value, expected) => {
    expect(isSessionFetchFailure(value)).toBe(expected);
  });
});

describe('isNetworkError — classified by the type of the throw, not by its message', () => {
  it.each(['timeout', 'transport'] as const)(
    'a NetworkError of kind %s is a network error',
    (kind) => {
      expect(isNetworkError(new NetworkError(kind, 'the API is unreachable'))).toBe(true);
    },
  );

  it('a session-read fetch failure from the auth SDK is a network error', () => {
    expect(isNetworkError({ name: 'AuthRetryableFetchError', message: 'anything' })).toBe(true);
  });

  it.each(['Network request failed', 'Failed to fetch', 'Load failed'])(
    'the TypeError a runtime fetch throws for "%s" is a network error',
    (message) => {
      expect(isNetworkError(new TypeError(message))).toBe(true);
    },
  );
});

describe('isNetworkError — message text alone never makes a network error', () => {
  it.each([
    'a network error',
    'fetch failed',
    'request timeout',
    'connection refused',
    'Network request failed',
  ])('a plain Error saying "%s" is not one', (message) => {
    expect(isNetworkError(new Error(message))).toBe(false);
  });

  it('a TypeError that is a programming error is not one, even if it mentions fetch', () => {
    expect(isNetworkError(new TypeError('fetch is not a function'))).toBe(false);
    expect(
      isNetworkError(new TypeError("Cannot read properties of undefined (reading 'network')")),
    ).toBe(false);
  });

  it('an ApiError is a server response, never transport, whatever its path says', () => {
    expect(
      isNetworkError(new ApiError(SERVER_FAULT, 'API /v1/discovery/search?q=network returned 500')),
    ).toBe(false);
  });

  it('a message that changes after construction does not change the answer', () => {
    const err = new Error('boom');
    err.message = 'Failed to fetch';
    expect(isNetworkError(err)).toBe(false);
  });
});

describe('isNetworkError — adversarial catch-block payloads', () => {
  it.each<unknown>([
    'network',
    null,
    undefined,
    ARBITRARY_NUMBER,
    { message: 'timeout' },
    ['network'],
  ])('%p is not a network error', (value) => {
    expect(isNetworkError(value)).toBe(false);
  });
});
