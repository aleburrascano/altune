import { createApiClient, systemFetch, type ApiClient } from '@shared/apiClient';
import { resolveApiBase, type BuildMode } from '@shared/apiConfig';
import { systemRandom } from '@shared/id';

export function createAppApiClient(apiUrl: string | undefined, mode: BuildMode): ApiClient {
  return createApiClient({
    baseUrl: resolveApiBase(apiUrl, mode),
    fetch: systemFetch,
    random: systemRandom,
  });
}
