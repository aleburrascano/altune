export { createApiClient } from '@shared/apiClient/adapters/http/apiClient';
export { correlationIdOfReply } from '@shared/apiClient/adapters/http/correlation';
export type { ApiClientConfig, ApiClientParts } from '@shared/apiClient/adapters/http/apiClient';
export {
  flagOf,
  flagOrNull,
  listOf,
  listOrNone,
  numberOf,
  numberOrNull,
  oneOf,
  fieldsOf,
  textOf,
  textOrNull,
} from '@shared/apiClient/core/decode';
export type { Fields } from '@shared/apiClient/core/decode';
export type {
  AccessToken,
  ApiClient,
  ApiFetch,
  ApiHeaders,
  ApiQuery,
  ApiWriteMethod,
} from '@shared/apiClient/ports/apiClient';
