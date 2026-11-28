import type {
  DiscoveryKind,
  DiscoverySearchHistoryResponse,
  DiscoverySearchResponse,
  DiscoverySuggestResponse,
} from '@shared/catalog';
import type { Favorite, FavoriteRef, FavoritesResponse } from '@features/discovery/core/favorites';
import type { UnreleasedSearchResponse } from '@features/discovery/core/unreleased';

interface SearchParams {
  q: string;
  kinds?: DiscoveryKind[];
  limit?: number;
  offset?: number;
  saveHistory?: boolean;
  searchId?: string;
}

interface SuggestParams {
  q: string;
  limit?: number;
}

interface SearchHistoryParams {
  limit?: number;
}

export interface DiscoverPort {
  searchDiscovery: (params: SearchParams, signal?: AbortSignal) => Promise<DiscoverySearchResponse>;
  suggestDiscovery: (
    params: SuggestParams,
    signal?: AbortSignal,
  ) => Promise<DiscoverySuggestResponse>;
  listSearchHistory: (
    params?: SearchHistoryParams,
    signal?: AbortSignal,
  ) => Promise<DiscoverySearchHistoryResponse>;
  recordSearchHistory: (query: string) => Promise<void>;
  searchUnreleasedTracks: (
    query: string,
    signal?: AbortSignal,
  ) => Promise<UnreleasedSearchResponse>;
}

interface ClearHistoryRetry {
  retry: (failureCount: number, error: Error) => boolean;
}

interface ClearHistoryState {
  mutate: () => void;
  error: Error | null;
}

export type UseClearHistory = (options: ClearHistoryRetry) => ClearHistoryState;

export interface FavoritesPort {
  listFavorites: (signal?: AbortSignal) => Promise<FavoritesResponse>;
  addFavorite: (ref: FavoriteRef) => Promise<Favorite>;
  removeFavorite: (ref: FavoriteRef) => Promise<void>;
}
