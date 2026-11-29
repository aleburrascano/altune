import {
  ApiError,
  ContractError,
  HTTP_SERVER_ERROR_STATUS,
  HTTP_UNAUTHORIZED,
  NetworkError,
  correlationIdOf,
  httpStatusOf,
} from '@shared/failure';
import { toAcquisitionFailure } from '@features/acquisition/adapters/http/mapping';

const CORRELATION_ID = 'corr-42';

describe('toAcquisitionFailure', () => {
  it('keeps the status and correlation id where the app-wide telemetry reads them', () => {
    const failure = toAcquisitionFailure(
      new ApiError(HTTP_SERVER_ERROR_STATUS, 'boom', undefined, CORRELATION_ID),
    );

    expect(httpStatusOf(failure)).toBe(HTTP_SERVER_ERROR_STATUS);
    expect(correlationIdOf(failure)).toBe(CORRELATION_ID);
  });

  it('keeps the stack of the request that failed', () => {
    const cause = new ApiError(HTTP_SERVER_ERROR_STATUS, 'boom');

    expect(toAcquisitionFailure(cause).stack).toBe(cause.stack);
  });

  it.each([
    [new NetworkError('transport', 'no connection'), 'network'],
    [new ContractError('/retry', 'bad shape'), 'server'],
    [new ApiError(HTTP_UNAUTHORIZED, 'no session'), 'auth'],
    [new Error('other'), 'unknown'],
  ])('names the kind of %p as %s', (error, kind) => {
    expect(toAcquisitionFailure(error).kind).toBe(kind);
  });
});
