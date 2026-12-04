import type { UnreleasedSearchHit } from '@shared/catalog';
import { useQuery, type QueryFunctionContext } from '@tanstack/react-query';

import { discoveryKeys, STALE } from '@shared/query';

import { isSearchableQuery, normalizeQuery } from '@features/search/core/searchPaging';
import { useReportQueryFailure } from '@features/search/view/useReportQueryFailure';
import type { DiscoverPort } from '@features/search/ports/ports';
import { useDiscoverPort } from '@features/search/view/DiscoveryProvider';

const NO_HITS: UnreleasedSearchHit[] = [];

function unreleasedSearchOptions(trimmed: string, port: DiscoverPort) {
  return {
    queryKey: discoveryKeys.unreleasedSearch(trimmed),
    queryFn: ({ signal }: QueryFunctionContext) => port.searchUnreleasedTracks(trimmed, signal),
    enabled: isSearchableQuery(trimmed),
    staleTime: STALE.minute,
    retry: false,
  };
}

export function useUnreleasedSearch(committedQuery: string): readonly UnreleasedSearchHit[] {
  const trimmed = normalizeQuery(committedQuery);
  const options = unreleasedSearchOptions(trimmed, useDiscoverPort());
  const { data: response, error } = useQuery(options);
  useReportQueryFailure(error, 'unreleased_search');
  return response?.items ?? NO_HITS;
}
