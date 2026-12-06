import { describe, expect, it } from 'vitest';
import { API_ERROR_CODES, kindOfCode, kindOfStatus } from '@shared/failure';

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

describe('kindOfStatus', () => {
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
    expect(kindOfStatus(status)).toBe(kind);
  });
});

describe('kindOfCode', () => {
  it('gives every server error code a kind without throwing', () => {
    for (const code of API_ERROR_CODES) expect(() => kindOfCode(code)).not.toThrow();
  });

  it.each([
    ['eventstream.too_many_streams', 'rate-limited'],
    ['request.too_large', 'limit-reached'],
    ['request.timeout', 'timeout'],
  ] as const)('gives %s the kind the server catalog assigns it: %s', (code, kind) => {
    expect(kindOfCode(code)).toBe(kind);
  });
});
