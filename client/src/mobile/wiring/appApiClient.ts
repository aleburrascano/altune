import { createApiClient, systemFetch, type ApiClient } from '@shared/apiClient';
import { apiBaseSource, resolveApiBase, type AppSurface, type BuildMode } from '@shared/apiConfig';
import { systemRandom } from '@shared/id';

export interface AppApiTarget {
  apiUrl: string | undefined;
  mode: BuildMode;
  surface: AppSurface;
  pageOrigin: string | null;
}

export function createAppApiClient(target: AppApiTarget): ApiClient {
  const { apiUrl, mode, surface, pageOrigin } = target;
  return createApiClient({
    baseUrl: resolveApiBase(apiBaseSource(apiUrl, mode, surface, pageOrigin)),
    fetch: systemFetch,
    random: systemRandom,
  });
}
