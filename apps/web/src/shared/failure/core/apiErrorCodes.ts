import {
  API_ERROR_CODES,
  API_ERROR_CODE_KINDS,
  type ServerErrorKind,
} from '@shared/failure/core/apiErrorCodes.generated';

export { API_ERROR_CODES };
export type { ServerErrorKind };

export type ApiErrorCode = (typeof API_ERROR_CODES)[number];

export function serverKindOf(code: ApiErrorCode): ServerErrorKind {
  return API_ERROR_CODE_KINDS[code];
}
