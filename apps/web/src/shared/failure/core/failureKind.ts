import { serverKindOf, type ApiErrorCode } from '@shared/failure/core/apiErrorCodes';
import type { ServerErrorKind } from '@shared/failure/core/apiErrorCodes.generated';
import {
  HTTP_CLIENT_ERROR_STATUS,
  HTTP_CONFLICT,
  HTTP_FORBIDDEN,
  HTTP_GONE,
  HTTP_NOT_FOUND,
  HTTP_REQUEST_TIMEOUT,
  HTTP_SERVER_ERROR_STATUS,
  HTTP_TOO_MANY_REQUESTS,
  HTTP_UNAUTHORIZED,
} from '@shared/failure/core/httpStatus';

export type FailureKind =
  | 'offline'
  | 'timeout'
  | 'unauthorized'
  | 'not-found'
  | 'rate-limited'
  | 'conflict'
  | 'limit-reached'
  | 'server'
  | 'rejected'
  | 'unknown';

export function kindOfStatus(status: number): FailureKind {
  if (status === HTTP_UNAUTHORIZED || status === HTTP_FORBIDDEN) return 'unauthorized';
  if (status === HTTP_NOT_FOUND || status === HTTP_GONE) return 'not-found';
  if (status === HTTP_REQUEST_TIMEOUT) return 'timeout';
  if (status === HTTP_TOO_MANY_REQUESTS) return 'rate-limited';
  if (status === HTTP_CONFLICT) return 'conflict';
  if (status >= HTTP_SERVER_ERROR_STATUS) return 'server';
  if (status >= HTTP_CLIENT_ERROR_STATUS) return 'rejected';
  return 'unknown';
}

const FAILURE_KIND_OF_SERVER_KIND = {
  unauthenticated: 'unauthorized',
  forbidden: 'unauthorized',
  not_found: 'not-found',
  conflict: 'conflict',
  too_large: 'limit-reached',
  rate_limited: 'rate-limited',
  timeout: 'timeout',
  invalid: 'rejected',
  unprocessable: 'rejected',
  internal: 'server',
  upstream_failed: 'server',
  unavailable: 'server',
} as const satisfies Record<ServerErrorKind, FailureKind>;

export function kindOfCode(code: ApiErrorCode): FailureKind {
  return FAILURE_KIND_OF_SERVER_KIND[serverKindOf(code)];
}
