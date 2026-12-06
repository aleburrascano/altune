import type { ApiClient } from '@shared/apiClient';
import {
  createHttpDetailPort,
  createHttpFavoritesPort,
  createHttpLibraryPort,
  createHttpSearchPort,
  createPlayerComingPort,
} from '@features/search';
import type { SearchPorts } from '@features/search';

export function createSearchPorts(client: ApiClient): SearchPorts {
  return {
    search: createHttpSearchPort(client),
    detail: createHttpDetailPort(client),
    favorites: createHttpFavoritesPort(client),
    library: createHttpLibraryPort(client),
    playback: createPlayerComingPort(),
  };
}
