import {
  addFavorite,
  listFavorites,
  listSearchHistory,
  recordSearchHistory,
  removeFavorite,
  searchDiscovery,
  searchUnreleasedTracks,
  suggestDiscovery,
} from '@shared/apiClient';
import {
  toFavorite,
  toFavorites,
  toUnreleasedSearch,
} from '@features/discovery/adapters/http/mapping';
import type { DiscoverPort, FavoritesPort } from '@features/discovery/ports/ports';

export const httpDiscoverPort: DiscoverPort = {
  searchDiscovery: (...args) => searchDiscovery(...args),
  suggestDiscovery: (...args) => suggestDiscovery(...args),
  listSearchHistory: (...args) => listSearchHistory(...args),
  recordSearchHistory: (...args) => recordSearchHistory(...args),
  searchUnreleasedTracks: async (...args) =>
    toUnreleasedSearch(await searchUnreleasedTracks(...args)),
};

export const httpFavoritesPort: FavoritesPort = {
  listFavorites: async (...args) => toFavorites(await listFavorites(...args)),
  addFavorite: async (...args) => toFavorite(await addFavorite(...args)),
  removeFavorite: (...args) => removeFavorite(...args),
};
