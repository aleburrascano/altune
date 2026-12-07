import { createApiClient } from '@shared/apiClient';
import type { ApiClient, ApiFetch } from '@shared/apiClient';
import type { AuthSource } from '@shared/auth';

export async function accessTokenOf(source: AuthSource): Promise<string | null> {
  const { session } = await source.getSession();
  return session?.access_token ?? null;
}

export function createClient(origin: string, source: AuthSource, fetch: ApiFetch): ApiClient {
  return createApiClient({ baseUrl: origin }, { fetch, accessToken: () => accessTokenOf(source) });
}
