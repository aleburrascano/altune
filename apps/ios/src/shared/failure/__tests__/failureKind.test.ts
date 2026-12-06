import {
  API_ERROR_CODES,
  ApiError,
  ContractError,
  NetworkError,
  apiFailureClassOf,
  failureKindOf,
  kindOfCode,
  kindOfStatus,
} from '@shared/failure';

const STATUS = {
  ok: 200,
  badRequest: 400,
  unauthorized: 401,
  forbidden: 403,
  notFound: 404,
  timeout: 408,
  conflict: 409,
  gone: 410,
  unprocessable: 422,
  tooManyRequests: 429,
  internal: 500,
  unavailable: 503,
} as const;

describe('failureKindOf', () => {
  it.each([
    [STATUS.unauthorized, 'unauthorized'],
    [STATUS.forbidden, 'unauthorized'],
    [STATUS.notFound, 'not-found'],
    [STATUS.gone, 'not-found'],
    [STATUS.timeout, 'timeout'],
    [STATUS.conflict, 'conflict'],
    [STATUS.tooManyRequests, 'rate-limited'],
    [STATUS.badRequest, 'rejected'],
    [STATUS.unprocessable, 'rejected'],
    [STATUS.internal, 'server'],
    [STATUS.unavailable, 'server'],
    [STATUS.ok, 'unknown'],
  ])('puts status %i in the %s kind', (status, kind) => {
    expect(failureKindOf(new ApiError(status, 'x'))).toBe(kind);
    expect(kindOfStatus(status)).toBe(kind);
  });

  it('gives every server error code a kind, never throwing for a known code', () => {
    for (const code of API_ERROR_CODES) expect(() => kindOfCode(code)).not.toThrow();
  });

  it.each([
    ['catalog.audio_orphaned', 'server'],
    ['discovery.provider_rate_limited', 'server'],
    ['eventstream.too_many_streams', 'rate-limited'],
    ['catalog.playlist_full', 'rejected'],
    ['request.too_large', 'limit-reached'],
    ['request.timeout', 'timeout'],
  ] as const)('gives %s the kind the server catalog assigns it: %s', (code, kind) => {
    expect(kindOfCode(code)).toBe(kind);
  });

  it('lets a known code decide over the status', () => {
    const error = new ApiError(STATUS.badRequest, 'x', 'auth.token_expired');
    expect(failureKindOf(error)).toBe('unauthorized');
  });

  it('falls back to the status for a code this build does not know, and keeps the raw code', () => {
    const error = new ApiError(STATUS.unavailable, 'x', undefined, undefined, {
      rawCode: 'brand.new_code',
    });
    expect(failureKindOf(error)).toBe('server');
    expect(error.rawCode).toBe('brand.new_code');
  });

  it('names a transport failure offline, a contract violation contract, anything else unknown', () => {
    expect(failureKindOf(new NetworkError('transport', 'x'))).toBe('offline');
    expect(failureKindOf(new ContractError('a', 'b'))).toBe('contract');
    expect(failureKindOf(new Error('x'))).toBe('unknown');
    expect(failureKindOf('boom')).toBe('unknown');
  });
});

describe('apiFailureClassOf — the one table every adapter maps to its own union', () => {
  it.each([
    [new NetworkError('timeout', 'timed out'), 'network'],
    [new NetworkError('transport', 'unreachable'), 'network'],
    [Object.assign(new Error('fetch failed'), { name: 'AuthRetryableFetchError' }), 'network'],
    [new ApiError(STATUS.unauthorized, 'unauthorized'), 'auth'],
    [new ApiError(STATUS.forbidden, 'forbidden'), 'auth'],
    [new ApiError(STATUS.notFound, 'not found'), 'not-found'],
    [new ApiError(STATUS.gone, 'gone'), 'not-found'],
    [new ApiError(STATUS.timeout, 'timeout'), 'server'],
    [new ApiError(STATUS.tooManyRequests, 'slow down'), 'server'],
    [new ApiError(STATUS.internal, 'internal'), 'server'],
    [new ApiError(STATUS.unavailable, 'unavailable'), 'server'],
    [new ContractError('GET /v1/tracks', 'bad shape'), 'server'],
    [new ApiError(STATUS.conflict, 'conflict'), 'unknown'],
    [new ApiError(STATUS.badRequest, 'bad request'), 'unknown'],
    [null, 'unknown'],
    ['boom', 'unknown'],
  ])('%p is classified as %s', (error, failureClass) => {
    expect(apiFailureClassOf(error)).toBe(failureClass);
  });

  it('never classifies by message text: a plain Error that mentions the network is unknown', () => {
    expect(apiFailureClassOf(new Error('Network request failed'))).toBe('unknown');
    expect(apiFailureClassOf(new Error('404 not found'))).toBe('unknown');
  });
});
