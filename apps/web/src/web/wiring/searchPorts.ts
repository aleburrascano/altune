import type { ApiClient } from '@shared/apiClient';
import type { Player } from '@features/playback';
import {
  createHttpDetailPort,
  createHttpFavoritesPort,
  createHttpLibraryPort,
  createHttpSearchPort,
} from '@features/search';
import type { SearchPorts } from '@features/search';
import { createSearchPlayback } from '@/web/wiring/playbackPorts';

export function createSearchPorts(client: ApiClient, player: Player): SearchPorts {
  return {
    search: createHttpSearchPort(client),
    detail: createHttpDetailPort(client),
    favorites: createHttpFavoritesPort(client),
    library: createHttpLibraryPort(client),
    playback: createSearchPlayback(player),
  };
}
