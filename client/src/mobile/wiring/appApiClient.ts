import { createApiClient, systemFetch, type ApiClient } from '@shared/apiClient';
import { apiBaseSource, resolveApiBase, type BuildMode } from '@shared/apiConfig';
import { systemRandom } from '@shared/id';

export function createAppApiClient(
  apiUrl: string | undefined,
  mode: BuildMode,
  pageOrigin: string | null,
): ApiClient {
  return createApiClient({
    baseUrl: resolveApiBase(apiBaseSource(apiUrl, mode, pageOrigin), mode),
    fetch: systemFetch,
    random: systemRandom,
  });
}
