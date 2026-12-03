import type { DiscoveryApi, EnrichmentApi, FavoritesApi } from '@shared/apiClient';
import {
  toFavorite,
  toFavorites,
  toUnreleasedSearch,
} from '@features/discovery/adapters/http/mapping';
import type { DiscoverPort, FavoritesPort } from '@features/discovery/ports/ports';

interface DiscoverHttpDeps {
  discovery: DiscoveryApi;
  enrichment: Pick<EnrichmentApi, 'searchUnreleasedTracks'>;
}

export function createHttpDiscoverPort({ discovery, enrichment }: DiscoverHttpDeps): DiscoverPort {
  const { searchDiscovery, suggestDiscovery, listSearchHistory, recordSearchHistory } = discovery;
  const { searchUnreleasedTracks } = enrichment;
  return {
    searchDiscovery: (...args) => searchDiscovery(...args),
    suggestDiscovery: (...args) => suggestDiscovery(...args),
    listSearchHistory: (...args) => listSearchHistory(...args),
    recordSearchHistory: (...args) => recordSearchHistory(...args),
    searchUnreleasedTracks: async (...args) =>
      toUnreleasedSearch(await searchUnreleasedTracks(...args)),
  };
}

interface FavoritesPortDeps {
  favorites: FavoritesApi;
}

export function createHttpFavoritesPort({ favorites }: FavoritesPortDeps): FavoritesPort {
  const { listFavorites, addFavorite, removeFavorite } = favorites;
  return {
    listFavorites: async (...args) => toFavorites(await listFavorites(...args)),
    addFavorite: async (...args) => toFavorite(await addFavorite(...args)),
    removeFavorite: (...args) => removeFavorite(...args),
  };
}
