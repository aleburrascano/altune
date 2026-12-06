import { createApiClient } from '@shared/apiClient';
import type { ApiFetch } from '@shared/apiClient';
import type { AuthSource } from '@shared/auth';
import {
  createHttpDetailPort,
  createHttpFavoritesPort,
  createHttpLibraryPort,
  createHttpSearchPort,
  createPlayerComingPort,
} from '@features/search';
import type { SearchPorts } from '@features/search';

async function accessTokenOf(source: AuthSource): Promise<string | null> {
  const { session } = await source.getSession();
  return session?.access_token ?? null;
}

export function createSearchPorts(
  origin: string,
  source: AuthSource,
  fetch: ApiFetch,
): SearchPorts {
  const client = createApiClient(
    { baseUrl: origin },
    { fetch, accessToken: () => accessTokenOf(source) },
  );
  return {
    search: createHttpSearchPort(client),
    detail: createHttpDetailPort(client),
    favorites: createHttpFavoritesPort(client),
    library: createHttpLibraryPort(client),
    playback: createPlayerComingPort(),
  };
}
