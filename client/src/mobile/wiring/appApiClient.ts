import {
  createApiClient,
  systemFetch,
  type ApiAuth,
  type ApiClient,
  type ApiDevice,
  type ApiSessionExpiry,
} from '@shared/apiClient';
import { apiBaseSource, resolveApiBase, type AppSurface, type BuildMode } from '@shared/apiConfig';
import { systemRandom } from '@shared/id';

export interface AppApiTarget {
  apiUrl: string | undefined;
  mode: BuildMode;
  surface: AppSurface;
  pageOrigin: string | null;
}

export interface AppApiSession {
  auth: ApiAuth;
  expiry: ApiSessionExpiry;
  device: ApiDevice;
}

export function createAppApiClient(target: AppApiTarget, session: AppApiSession): ApiClient {
  const { apiUrl, mode, surface, pageOrigin } = target;
  return createApiClient({
    baseUrl: resolveApiBase(apiBaseSource(apiUrl, mode, surface, pageOrigin)),
    fetch: systemFetch,
    random: systemRandom,
    auth: session.auth,
    expiry: session.expiry,
    device: session.device,
  });
}
