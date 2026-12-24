import type { AlbumPage } from '@features/search/core/albumPage';
import type { HitKind, HitSource } from '@features/search/core/hit';
import type { HitList } from '@features/search/core/listView';
import { anyAcquiring } from '@features/search/core/owned';
import type { SearchPage } from '@features/search/core/resultPage';
import { detailPath, sameSource } from '@features/search/core/routes';
import { isSearchableQuery } from '@features/search/core/searchQuery';
import { pendingPollInterval } from '@features/search/core/unreleased';
import type {
  DetailPort,
  EnrichmentLookup,
  EntityHint,
  FavoritesPort,
  LibraryFilter,
  SearchPort,
} from '@features/search/ports/searchPorts';
import type { Query, QueryClient } from '@tanstack/react-query';
import { infiniteQueryOptions, queryOptions } from '@tanstack/react-query';

const SEARCH_PAGE_SIZE = 20;
const LAST_SEARCH_OFFSET = 200;
const SUGGESTION_STALE_MS = 60_000;
const RESULTS_STALE_MS = 30_000;
const DETAIL_STALE_MS = 300_000;
const ACQUISITION_POLL_MS = 5_000;
const ENRICHMENT_STALE_MS = 86_400_000;
const NO_KINDS: readonly HitKind[] = [];
const TOP_MATCH_KINDS: readonly HitKind[] = ['artist', 'track'];
const SINGLE_RESOLVE_LIMIT = 20;

export const searchKeys = {
  all: ['search'],
  results: (q: string) => ['search', 'results', q],
  suggestions: (q: string) => ['search', 'suggestions', q],
  history: ['search', 'history'],
  unreleased: (q: string) => ['search', 'unreleased', q],
  favorites: ['search', 'favorites'],
  detail: ['search', 'detail'],
  resolve: (kind: HitKind, source: HitSource, q: string) => [
    'search',
    'detail',
    'resolve',
    kind,
    source.provider,
    source.externalId,
    q,
  ],
  albumTracks: (source: HitSource) => [
    'search',
    'detail',
    'album-tracks',
    source.provider,
    source.externalId,
  ],
  related: (source: HitSource) => [
    'search',
    'detail',
    'related',
    source.provider,
    source.externalId,
  ],
  artistPage: (source: HitSource) => [
    'search',
    'detail',
    'artist-page',
    source.provider,
    source.externalId,
  ],
  albumPage: (source: HitSource) => [
    'search',
    'detail',
    'album-page',
    source.provider,
    source.externalId,
  ],
  topMatch: (name: string) => ['search', 'top-match', name],
  enrichment: (need: 'release-facts' | 'credits', lookup: EnrichmentLookup) => [
    'search',
    'detail',
    'enrichment',
    need,
    lookup.kind,
    lookup.mbid ?? `${lookup.title}|${lookup.subtitle ?? ''}`,
  ],
  artistUnreleased: (source: HitSource) => [
    'search',
    'detail',
    'artist-unreleased',
    source.provider,
    source.externalId,
  ],
  library: (filter: LibraryFilter) => [
    'search',
    'detail',
    'library',
    filter.by,
    filter.identityKey,
  ],
} as const;

const ROW_LISTS = {
  catalogue: ['results', 'resolve', 'album-tracks', 'related', 'artist-content'],
  unreleased: ['unreleased', 'artist-unreleased'],
} as const;

export type RowSource = keyof typeof ROW_LISTS;

function listOf({ queryKey }: Pick<Query, 'queryKey'>): unknown {
  const [, list, detail] = queryKey;
  return list === 'detail' ? detail : list;
}

export async function trackChanged(queries: QueryClient, source: RowSource): Promise<void> {
  const lists: readonly unknown[] = ROW_LISTS[source];
  function showsRow(query: Pick<Query, 'queryKey'>): boolean {
    return lists.includes(listOf(query));
  }
  void queries.invalidateQueries({
    queryKey: searchKeys.all,
    predicate: (query) => !showsRow(query),
  });
  await queries.invalidateQueries({ queryKey: searchKeys.all, predicate: showsRow });
}

interface PageParam {
  readonly offset: number;
  readonly searchId: string | null;
}

const FIRST_PAGE: PageParam = { offset: 0, searchId: null };

function nextPageParam(last: SearchPage): PageParam | undefined {
  const offset = last.offset + last.results.length;
  if (!last.hasMore || last.results.length === 0 || offset > LAST_SEARCH_OFFSET) return undefined;
  return { offset, searchId: last.searchId };
}

function pollWhileAcquiring(pages: readonly SearchPage[] | undefined): number | false {
  if (pages === undefined) return false;
  return anyAcquiring(pages.flatMap((page) => page.results)) ? ACQUISITION_POLL_MS : false;
}

export function searchResultsOptions(port: SearchPort, q: string) {
  return infiniteQueryOptions({
    queryKey: searchKeys.results(q),
    queryFn: ({ pageParam, signal }) =>
      port.search(
        {
          q,
          offset: pageParam.offset,
          limit: SEARCH_PAGE_SIZE,
          searchId: pageParam.searchId,
          kinds: NO_KINDS,
        },
        signal,
      ),
    initialPageParam: FIRST_PAGE,
    getNextPageParam: nextPageParam,
    enabled: isSearchableQuery(q),
    staleTime: RESULTS_STALE_MS,
    refetchInterval: (query) => pollWhileAcquiring(query.state.data?.pages),
  });
}

export function suggestionsOptions(port: SearchPort, q: string) {
  return queryOptions({
    queryKey: searchKeys.suggestions(q),
    queryFn: ({ signal }) => port.suggest(q, signal),
    enabled: isSearchableQuery(q),
    staleTime: SUGGESTION_STALE_MS,
  });
}

export function historyOptions(port: SearchPort) {
  return queryOptions({
    queryKey: searchKeys.history,
    queryFn: ({ signal }) => port.listHistory(signal),
  });
}

export function searchHistoryChanged(queries: QueryClient): Promise<void> {
  return queries.invalidateQueries({ queryKey: searchKeys.history });
}

export function unreleasedSearchOptions(port: SearchPort, q: string) {
  return queryOptions({
    queryKey: searchKeys.unreleased(q),
    queryFn: ({ signal }) => port.searchUnreleased(q, signal),
    enabled: isSearchableQuery(q),
    staleTime: RESULTS_STALE_MS,
    retry: false,
  });
}

export function favoritesOptions(port: FavoritesPort) {
  return queryOptions({
    queryKey: searchKeys.favorites,
    queryFn: ({ signal }) => port.list(signal),
  });
}

export function resolveHitOptions(port: SearchPort, kind: HitKind, source: HitSource, q: string) {
  return queryOptions({
    queryKey: searchKeys.resolve(kind, source, q),
    queryFn: async ({ signal }) => {
      const page = await port.search(
        { q, offset: 0, limit: SINGLE_RESOLVE_LIMIT, searchId: null, kinds: [kind] },
        signal,
      );
      return page.results.find((hit) => hit.kind === kind && sameSource(hit, source)) ?? null;
    },
    enabled: isSearchableQuery(q),
    staleTime: DETAIL_STALE_MS,
  });
}

function pollList(list: HitList | undefined): number | false {
  if (list === undefined) return false;
  return anyAcquiring(list.items) ? ACQUISITION_POLL_MS : false;
}

export function albumTracksOptions(port: DetailPort, source: HitSource, hint: EntityHint) {
  return queryOptions({
    queryKey: searchKeys.albumTracks(source),
    queryFn: ({ signal }) => port.albumTracks(source, hint, signal),
    staleTime: DETAIL_STALE_MS,
    refetchInterval: (query) => pollList(query.state.data),
  });
}

export function relatedTracksOptions(port: DetailPort, source: HitSource) {
  return queryOptions({
    queryKey: searchKeys.related(source),
    queryFn: ({ signal }) => port.relatedTracks(source, signal),
    staleTime: DETAIL_STALE_MS,
  });
}

export function artistPageOptions(port: DetailPort, source: HitSource) {
  return queryOptions({
    queryKey: searchKeys.artistPage(source),
    queryFn: ({ signal }) => port.artistPage(source, signal),
    staleTime: DETAIL_STALE_MS,
  });
}

export function albumPageOptions(port: DetailPort, source: HitSource) {
  return queryOptions({
    queryKey: searchKeys.albumPage(source),
    queryFn: ({ signal }) => port.albumPage(source, signal),
    staleTime: DETAIL_STALE_MS,
    refetchInterval: (query) => pollPage(query.state.data),
  });
}

function pollPage(page: AlbumPage | null | undefined): number | false {
  if (page === undefined || page === null) return false;
  return anyAcquiring(page.tracks) ? ACQUISITION_POLL_MS : false;
}

export function artistUnreleasedOptions(
  port: DetailPort,
  source: HitSource,
  artistName: string,
  q: string,
) {
  return queryOptions({
    queryKey: [...searchKeys.artistUnreleased(source), q],
    queryFn: ({ signal }) => port.artistUnreleased(source, artistName, q, signal),
    staleTime: DETAIL_STALE_MS,
    retry: false,
    notifyOnChangeProps: ['data', 'dataUpdatedAt', 'isLoading', 'error', 'isError'],
    refetchInterval: (query) => pendingPollInterval(query.state.data, query.state.dataUpdateCount),
  });
}

export function enrichmentOptions(port: DetailPort, lookup: EnrichmentLookup) {
  return {
    releaseFacts: queryOptions({
      queryKey: searchKeys.enrichment('release-facts', lookup),
      queryFn: ({ signal }) => port.releaseFacts(lookup, signal),
      staleTime: ENRICHMENT_STALE_MS,
      retry: false,
    }),
    credits: queryOptions({
      queryKey: searchKeys.enrichment('credits', lookup),
      queryFn: ({ signal }) => port.credits(lookup, signal),
      staleTime: ENRICHMENT_STALE_MS,
      retry: false,
    }),
  };
}

export function topMatchOptions(port: SearchPort, name: string) {
  return queryOptions({
    queryKey: searchKeys.topMatch(name),
    queryFn: async ({ signal }) => {
      const page = await port.search(
        { q: name, offset: 0, limit: 1, searchId: null, kinds: TOP_MATCH_KINDS },
        signal,
      );
      const [first] = page.results;
      return first === undefined ? null : detailPath(first);
    },
    enabled: false,
    staleTime: DETAIL_STALE_MS,
  });
}

export function libraryTracksOptions(port: DetailPort, filter: LibraryFilter) {
  return queryOptions({
    queryKey: searchKeys.library(filter),
    queryFn: ({ signal }) => port.libraryTracks(filter, signal),
    staleTime: RESULTS_STALE_MS,
  });
}
