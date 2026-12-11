import {
  API_ERROR_CODE_KINDS,
  API_ERROR_CODES,
  type ServerErrorKind,
} from '@shared/failure/core/apiErrorCodes.generated';

export { API_ERROR_CODES };

export type ApiErrorCode = (typeof API_ERROR_CODES)[number];

export function serverKindOf(code: ApiErrorCode): ServerErrorKind {
  return API_ERROR_CODE_KINDS[code];
}
