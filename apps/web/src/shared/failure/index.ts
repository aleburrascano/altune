export type { ApiErrorCode } from '@shared/failure/core/apiErrorCodes';
export { API_ERROR_CODES } from '@shared/failure/core/apiErrorCodes';
export { API_ERROR, AUTH_ERROR } from '@shared/failure/core/apiErrorCodes.generated';
export type { FailureKind } from '@shared/failure/core/failureKind';
export { kindOfCode, kindOfStatus } from '@shared/failure/core/failureKind';
export {
  ApiError,
  ContractError,
  correlationIdOf,
  failureKindOf,
  isAbort,
  NetworkFailure,
} from '@shared/failure/core/failures';
export {
  HTTP_CLIENT_ERROR_STATUS,
  HTTP_REQUEST_TIMEOUT,
  HTTP_SERVER_ERROR_STATUS,
  HTTP_TOO_MANY_REQUESTS,
  HTTP_UNAUTHORIZED,
} from '@shared/failure/core/httpStatus';
export { waitMsOf } from '@shared/failure/core/retryAfter';
