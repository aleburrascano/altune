import type {
  DiscoveryKind,
  DiscoverySearchHistoryResponse,
  DiscoverySearchResponse,
  DiscoverySuggestResponse,
} from '@shared/catalog';
import type { AppMutationOptions } from '@shared/query';
import type { SessionFenced } from '@shared/session';
import type { Favorite, FavoriteRef, FavoritesResponse } from '@features/discovery/core/favorites';
import type { UnreleasedSearchResponse } from '@features/discovery/core/unreleased';

interface SearchParams {
  q: string;
  kinds?: readonly DiscoveryKind[];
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

type ClearHistoryContext = SessionFenced<{ previous: DiscoverySearchHistoryResponse | undefined }>;

export type ClearHistoryMutation = (
  options: ClearHistoryRetry,
) => AppMutationOptions<void, Error, void, ClearHistoryContext>;

export interface FavoritesPort {
  listFavorites: (signal?: AbortSignal) => Promise<FavoritesResponse>;
  addFavorite: (ref: FavoriteRef) => Promise<Favorite>;
  removeFavorite: (ref: FavoriteRef) => Promise<void>;
}
